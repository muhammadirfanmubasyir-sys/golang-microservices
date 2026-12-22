package main

import (
	"context"
	"net/http"
	"time"

	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/config"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/database"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/discovery"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/inventory"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/logging"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = logging.New()
	db, err := database.Open(config.DatabaseURL())
	if err != nil {
		log.Fatal().Err(err).Msg("connect to database")
	}
	if err := db.AutoMigrate(&inventory.Stock{}); err != nil {
		log.Fatal().Err(err).Msg("migrate inventory database")
	}
	seed := []inventory.Stock{
		{SKU: "coffee", Quantity: 100},
		{SKU: "tea", Quantity: 100},
		{SKU: "mug", Quantity: 50},
	}
	for _, item := range seed {
		if err := db.FirstOrCreate(&item, inventory.Stock{SKU: item.SKU}).Error; err != nil {
			log.Fatal().Err(err).Str("sku", item.SKU).Msg("seed inventory")
		}
	}

	services := discovery.NewClient(config.Env("DISCOVERY_URL", "http://localhost:8081"), config.JWTSecret(), "inventory")
	if err := services.Register(context.Background(), "inventory", config.Env("SERVICE_URL", "http://localhost:8083")); err != nil {
		log.Fatal().Err(err).Msg("register inventory with discovery")
	}
	server := &http.Server{
		Addr:              ":" + config.Env("PORT", "8080"),
		Handler:           inventory.Router(db, config.JWTSecret(), services),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Info().Msg("inventory service listening")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("inventory service stopped")
	}
}
