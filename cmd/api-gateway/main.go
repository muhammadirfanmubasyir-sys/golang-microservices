package main

import (
	"net/http"
	"time"

	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/config"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/discovery"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/gateway"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/logging"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = logging.New()
	secret := config.JWTSecret()
	services := discovery.NewClient(config.Env("DISCOVERY_URL", "http://localhost:8081"), secret, "api-gateway")
	server := &http.Server{
		Addr:              ":" + config.Env("PORT", "8080"),
		Handler:           gateway.Router(secret, config.Env("AUTH_API_KEY", "demo-auth-key"), services),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Info().Msg("api-gateway listening")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("api-gateway stopped")
	}
}
