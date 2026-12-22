package gateway

import (
	"bytes"
	"crypto/subtle"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/auth"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/discovery"
	"github.com/rs/zerolog/log"
)

type Handler struct {
	secret   string
	apiKey   string
	services *discovery.Client
	http     *http.Client
}

func Router(secret, apiKey string, services *discovery.Client) *gin.Engine {
	handler := &Handler{
		secret:   secret,
		apiKey:   apiKey,
		services: services,
		http:     &http.Client{Timeout: 10 * time.Second},
	}
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	userAuth := auth.Require(secret, "user", "")
	api := router.Group("/api")
	api.POST("/auth/token", handler.issueToken)
	api.GET("/products", userAuth, handler.proxy("product", "/products"))
	api.GET("/products/:sku", userAuth, func(c *gin.Context) {
		handler.proxy("product", "/products/"+url.PathEscape(c.Param("sku")))(c)
	})
	api.POST("/orders", userAuth, handler.proxy("order", "/orders"))
	api.GET("/orders/:id", userAuth, func(c *gin.Context) {
		handler.proxy("order", "/orders/"+url.PathEscape(c.Param("id")))(c)
	})
	return router
}

func (h *Handler) issueToken(c *gin.Context) {
	providedKey := c.GetHeader("X-API-Key")
	if providedKey == "" || subtle.ConstantTimeCompare([]byte(providedKey), []byte(h.apiKey)) != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
		return
	}
	var request struct {
		UserID string `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || len(request.UserID) > 128 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a user_id of at most 128 characters is required"})
		return
	}
	token, err := auth.NewToken(h.secret, "user", request.UserID, time.Hour)
	if err != nil {
		log.Error().Err(err).Msg("issue user token")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not issue token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "token_type": "Bearer", "expires_in": 3600})
}

func (h *Handler) proxy(service, path string) gin.HandlerFunc {
	return func(c *gin.Context) {
		baseURL, err := h.services.Resolve(c.Request.Context(), service)
		if err != nil {
			log.Error().Err(err).Str("service", service).Msg("resolve upstream service")
			c.JSON(http.StatusBadGateway, gin.H{"error": "upstream service unavailable"})
			return
		}
		var body []byte
		if c.Request.Body != nil {
			body, err = io.ReadAll(io.LimitReader(c.Request.Body, (1<<20)+1))
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "could not read request"})
				return
			}
			if len(body) > 1<<20 {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body too large"})
				return
			}
		}
		target := strings.TrimRight(baseURL, "/") + path
		req, err := http.NewRequestWithContext(c.Request.Context(), c.Request.Method, target, bytes.NewReader(body))
		if err != nil {
			log.Error().Err(err).Str("service", service).Msg("create upstream request")
			c.JSON(http.StatusBadGateway, gin.H{"error": "could not contact upstream service"})
			return
		}
		token, err := auth.NewToken(h.secret, "service", "api-gateway", time.Minute)
		if err != nil {
			log.Error().Err(err).Msg("sign internal request")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not authenticate upstream request"})
			return
		}
		req.Header.Set("Authorization", "Bearer "+token)
		if contentType := c.GetHeader("Content-Type"); contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		req.Header.Set("X-User-ID", c.GetString("userID"))

		resp, err := h.http.Do(req)
		if err != nil {
			log.Error().Err(err).Str("service", service).Msg("call upstream service")
			c.JSON(http.StatusBadGateway, gin.H{"error": "upstream service unavailable"})
			return
		}
		defer resp.Body.Close()
		responseBody, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
		if err != nil {
			log.Error().Err(err).Str("service", service).Msg("read upstream response")
			c.JSON(http.StatusBadGateway, gin.H{"error": "invalid upstream response"})
			return
		}
		if len(responseBody) > 1<<20 {
			c.JSON(http.StatusBadGateway, gin.H{"error": "upstream response too large"})
			return
		}
		responseType := resp.Header.Get("Content-Type")
		if responseType == "" {
			responseType = "application/json"
		}
		c.Data(resp.StatusCode, responseType, responseBody)
	}
}
