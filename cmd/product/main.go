package main

import (
	"context"
	"net/http"
	"time"

	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/config"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/database"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/discovery"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/logging"
	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/product"
	"github.com/rs/zerolog/log"
)

func main() {
	log.Logger = logging.New()
	db, err := database.Open(config.DatabaseURL())
	if err != nil {
		log.Fatal().Err(err).Msg("connect to database")
	}
	if err := db.AutoMigrate(&product.Product{}); err != nil {
		log.Fatal().Err(err).Msg("migrate product database")
	}
	seed := []product.Product{
		{SKU: "coffee", Name: "Coffee", Price: 12.50},
		{SKU: "tea", Name: "Tea", Price: 8.00},
		{SKU: "mug", Name: "Mug", Price: 15.00},
	}
	for _, item := range seed {
		if err := db.FirstOrCreate(&item, product.Product{SKU: item.SKU}).Error; err != nil {
			log.Fatal().Err(err).Str("sku", item.SKU).Msg("seed product")
		}
	}

	client := discovery.NewClient(config.Env("DISCOVERY_URL", "http://localhost:8081"), config.JWTSecret(), "product")
	if err := client.Register(context.Background(), "product", config.Env("SERVICE_URL", "http://localhost:8082")); err != nil {
		log.Fatal().Err(err).Msg("register product with discovery")
	}
	server := &http.Server{
		Addr:              ":" + config.Env("PORT", "8080"),
		Handler:           product.Router(db, config.JWTSecret()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Info().Msg("product service listening")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("product service stopped")
	}
}
