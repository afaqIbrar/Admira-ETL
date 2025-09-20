package main

import (
	"admira-etl/internal/config"
	"admira-etl/internal/server"
	"admira-etl/internal/storage"
	"admira-etl/internal/transformer"
	"log"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize storage
	store := storage.NewMemoryStorage()

	// Initialize transformer
	transformer := transformer.New(store)

	// Initialize and start server
	srv := server.New(cfg, store, transformer)
	
	log.Printf("Starting server on %s:%s", cfg.Host, cfg.Port)
	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
