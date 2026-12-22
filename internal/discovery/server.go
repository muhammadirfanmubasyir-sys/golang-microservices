package discovery

import (
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/auth"
)

type Registry struct {
	mu       sync.RWMutex
	services map[string]string
}

func NewRegistry() *Registry {
	return &Registry{services: make(map[string]string)}
}

func (r *Registry) Router(secret string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	internal := router.Group("/", auth.Require(secret, "service", ""))
	internal.POST("/services", r.register)
	internal.GET("/services/:name", r.lookup)
	return router
}

func (r *Registry) register(c *gin.Context) {
	var request struct {
		Name string `json:"name" binding:"required"`
		URL  string `json:"url" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and url are required"})
		return
	}
	parsed, err := url.ParseRequestURI(request.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" ||
		strings.ContainsAny(request.Name, "/\\ ") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service name or URL"})
		return
	}
	r.mu.Lock()
	r.services[request.Name] = strings.TrimRight(request.URL, "/")
	r.mu.Unlock()
	c.JSON(http.StatusCreated, gin.H{"registered": request.Name})
}

func (r *Registry) lookup(c *gin.Context) {
	r.mu.RLock()
	endpoint, exists := r.services[c.Param("name")]
	r.mu.RUnlock()
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": endpoint})
}
