package orders

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/auth"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/discovery"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type Order struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    string    `json:"user_id" gorm:"index;not null"`
	SKU       string    `json:"sku" gorm:"not null"`
	Quantity  int       `json:"quantity" gorm:"not null"`
	Status    string    `json:"status" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Handler struct {
	db       *gorm.DB
	secret   string
	services *discovery.Client
	http     *http.Client
}

func Router(db *gorm.DB, secret string, services *discovery.Client) *gin.Engine {
	handler := &Handler{db: db, secret: secret, services: services, http: &http.Client{Timeout: 10 * time.Second}}
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	internal := router.Group("/", auth.Require(secret, "service", "api-gateway"))
	internal.POST("/orders", handler.create)
	internal.GET("/orders/:id", handler.get)
	return router
}

func (h *Handler) create(c *gin.Context) {
	var request struct {
		SKU      string `json:"sku" binding:"required"`
		Quantity int    `json:"quantity" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "sku and a positive quantity are required"})
		return
	}
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authenticated user"})
		return
	}
	order := Order{UserID: userID, SKU: request.SKU, Quantity: request.Quantity, Status: "pending"}
	if err := h.db.Create(&order).Error; err != nil {
		log.Error().Err(err).Msg("create order")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create order"})
		return
	}

	status, body, contentType, err := h.reserve(c.Request.Context(), request.SKU, request.Quantity)
	if err != nil {
		if updateErr := h.db.Model(&order).Update("status", "failed").Error; updateErr != nil {
			log.Error().Err(updateErr).Uint("order_id", order.ID).Msg("mark order failed")
		}
		log.Error().Err(err).Uint("order_id", order.ID).Msg("reserve inventory")
		c.JSON(http.StatusBadGateway, gin.H{"error": "inventory service unavailable", "order_id": order.ID})
		return
	}
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		orderStatus := "failed"
		if status == http.StatusConflict || status == http.StatusNotFound {
			orderStatus = "rejected"
		}
		if err := h.db.Model(&order).Update("status", orderStatus).Error; err != nil {
			log.Error().Err(err).Uint("order_id", order.ID).Msg("update rejected order")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update order"})
			return
		}
		c.Data(status, contentType, body)
		return
	}
	if err := h.db.Model(&order).Update("status", "confirmed").Error; err != nil {
		log.Error().Err(err).Uint("order_id", order.ID).Msg("confirm order")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inventory reserved but order confirmation failed", "order_id": order.ID})
		return
	}
	order.Status = "confirmed"
	c.JSON(http.StatusCreated, order)
}

func (h *Handler) get(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	var order Order
	if err := h.db.First(&order, "id = ? AND user_id = ?", c.Param("id"), userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		log.Error().Err(err).Msg("load order")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load order"})
		return
	}
	c.JSON(http.StatusOK, order)
}

func (h *Handler) reserve(ctx context.Context, sku string, quantity int) (int, []byte, string, error) {
	baseURL, err := h.services.Resolve(ctx, "inventory")
	if err != nil {
		return 0, nil, "", err
	}
	body, err := json.Marshal(map[string]any{"sku": sku, "quantity": quantity})
	if err != nil {
		return 0, nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/inventory/reservations", bytes.NewReader(body))
	if err != nil {
		return 0, nil, "", err
	}
	token, err := auth.NewToken(h.secret, "service", "order", time.Minute)
	if err != nil {
		return 0, nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.http.Do(req)
	if err != nil {
		return 0, nil, "", err
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, nil, "", err
	}
	contentType := resp.Header.Get("Content-Type")
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/json"
	}
	return resp.StatusCode, responseBody, contentType, nil
}
