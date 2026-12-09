package main

import (
	"log"

	"github.com/noorulhkhan/multi-tenant-user-management/internal/config"
	"github.com/noorulhkhan/multi-tenant-user-management/internal/database"
	"github.com/noorulhkhan/multi-tenant-user-management/internal/httpapi"
)

func main() {
	// Load application configuration.
	cfg := config.Load()

	// Connect to PostgreSQL.
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	// IMPORTANT:
	// Schema is managed through SQL migrations.
	// Do not invoke GORM AutoMigrate here.

	// Initialize Gin router.
	router := httpapi.NewRouter(db, cfg)

	addr := cfg.HTTPAddr
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("Starting API server on %s", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("API server failed: %v", err)
	}
}
