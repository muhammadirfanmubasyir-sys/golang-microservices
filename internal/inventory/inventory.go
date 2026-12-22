package inventory

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/auth"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/discovery"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Stock struct {
	SKU       string `json:"sku" gorm:"primaryKey"`
	Quantity  int    `json:"quantity"`
	UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime:milli"`
}

func Router(db *gorm.DB, secret string, services *discovery.Client) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	internal := router.Group("/", auth.Require(secret, "service", ""))
	internal.GET("/inventory/:sku", func(c *gin.Context) {
		var stock Stock
		if err := db.First(&stock, "sku = ?", c.Param("sku")).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "inventory item not found"})
				return
			}
			log.Error().Err(err).Msg("load inventory")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load inventory"})
			return
		}
		c.JSON(http.StatusOK, stock)
	})
	internal.POST("/inventory/reservations", auth.Require(secret, "service", "order"), func(c *gin.Context) {
		var request struct {
			SKU      string `json:"sku" binding:"required"`
			Quantity int    `json:"quantity" binding:"required,gt=0"`
		}
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "sku and a positive quantity are required"})
			return
		}
		if err := verifyProduct(c, services, secret, request.SKU); err != nil {
			if err != errProductNotFound {
				log.Error().Err(err).Msg("verify product before reservation")
			}
			status, message := http.StatusBadGateway, "could not verify product"
			if err == errProductNotFound {
				status, message = http.StatusNotFound, "product not found"
			}
			c.JSON(status, gin.H{"error": message})
			return
		}

		var stock Stock
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&stock, "sku = ?", request.SKU).Error; err != nil {
				return err
			}
			if stock.Quantity < request.Quantity {
				return errInsufficientStock
			}
			stock.Quantity -= request.Quantity
			return tx.Save(&stock).Error
		})
		switch err {
		case nil:
			c.JSON(http.StatusOK, gin.H{"sku": request.SKU, "reserved": request.Quantity})
		case errInsufficientStock:
			c.JSON(http.StatusConflict, gin.H{"error": "insufficient stock"})
		case gorm.ErrRecordNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "inventory item not found"})
		default:
			log.Error().Err(err).Msg("reserve inventory")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not reserve inventory"})
		}
	})
	return router
}

var (
	errProductNotFound   = errors.New("product not found")
	errInsufficientStock = errors.New("insufficient stock")
	errUpstreamProduct   = errors.New("product service returned an unexpected status")
)

func verifyProduct(c *gin.Context, services *discovery.Client, secret, sku string) error {
	baseURL, err := services.Resolve(c.Request.Context(), "product")
	if err != nil {
		return err
	}
	target := baseURL + "/products/" + url.PathEscape(sku)
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	token, err := auth.NewToken(secret, "service", "inventory", time.Minute)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return errProductNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return errUpstreamProduct
	}
	return nil
}
