package main

import (
	"log"
	"os"

	"github.com/noorulhkhan/multi-tenant-user-management/internal/config"
	"github.com/noorulhkhan/multi-tenant-user-management/internal/database"
	"github.com/noorulhkhan/multi-tenant-user-management/internal/httpapi"
)

func main() {
	cfg := config.Load()
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("migration: %v", err)
	}
	r := httpapi.NewRouter(db, cfg)
	addr := cfg.HTTPAddr
	if addr == "" {
		addr = ":8080"
	}
	if err := r.Run(addr); err != nil {
		log.Printf("server stopped: %v", err)
		os.Exit(1)
	}
}
