package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/discovery"
)

func TestTokenEndpointUsesAPIPrefix(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := Router("test-secret", "test-key", discovery.NewClient("http://discovery", "test-secret", "api-gateway"))

	request := httptest.NewRequest(http.MethodPost, "/api/auth/token", strings.NewReader(`{"user_id":"demo"}`))
	request.Header.Set("X-API-Key", "test-key")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("POST /api/auth/token returned %d, want %d", response.Code, http.StatusOK)
	}

	request = httptest.NewRequest(http.MethodPost, "/auth/token", strings.NewReader(`{"user_id":"demo"}`))
	request.Header.Set("X-API-Key", "test-key")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("POST /auth/token returned %d, want %d", response.Code, http.StatusNotFound)
	}
}
