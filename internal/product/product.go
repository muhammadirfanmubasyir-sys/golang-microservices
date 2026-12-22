package product

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/auth"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type Product struct {
	SKU       string  `json:"sku" gorm:"primaryKey"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	CreatedAt int64   `json:"created_at" gorm:"autoCreateTime:milli"`
	UpdatedAt int64   `json:"updated_at" gorm:"autoUpdateTime:milli"`
}

func Router(db *gorm.DB, secret string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	internal := router.Group("/", auth.Require(secret, "service", ""))
	internal.GET("/products", func(c *gin.Context) {
		var products []Product
		if err := db.Order("sku").Find(&products).Error; err != nil {
			log.Error().Err(err).Msg("load products")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load products"})
			return
		}
		c.JSON(http.StatusOK, products)
	})
	internal.GET("/products/:sku", func(c *gin.Context) {
		var product Product
		if err := db.First(&product, "sku = ?", c.Param("sku")).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
				return
			}
			log.Error().Err(err).Msg("load product")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load product"})
			return
		}
		c.JSON(http.StatusOK, product)
	})
	return router
}
