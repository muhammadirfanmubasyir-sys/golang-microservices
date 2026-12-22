package main

import (
	"net/http"
	"time"

	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/config"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/discovery"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/logging"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = logging.New()
	router := discovery.NewRegistry().Router(config.JWTSecret())
	server := &http.Server{
		Addr:              ":" + config.Env("PORT", "8080"),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Info().Msg("server-discovery listening")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("server-discovery stopped")
	}
}
