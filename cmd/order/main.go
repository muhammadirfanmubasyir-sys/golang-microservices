package main

import (
	"context"
	"net/http"
	"time"

	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/config"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/database"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/discovery"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/logging"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/orders"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = logging.New()
	db, err := database.Open(config.DatabaseURL())
	if err != nil {
		log.Fatal().Err(err).Msg("connect to database")
	}
	if err := db.AutoMigrate(&orders.Order{}); err != nil {
		log.Fatal().Err(err).Msg("migrate order database")
	}
	services := discovery.NewClient(config.Env("DISCOVERY_URL", "http://localhost:8081"), config.JWTSecret(), "order")
	if err := services.Register(context.Background(), "order", config.Env("SERVICE_URL", "http://localhost:8084")); err != nil {
		log.Fatal().Err(err).Msg("register order with discovery")
	}
	server := &http.Server{
		Addr:              ":" + config.Env("PORT", "8080"),
		Handler:           orders.Router(db, config.JWTSecret(), services),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Info().Msg("order service listening")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("order service stopped")
	}
}
