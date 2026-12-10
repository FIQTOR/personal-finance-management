package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/personal-finance-management/backend/internal/config"
	"github.com/personal-finance-management/backend/internal/database"
	"github.com/personal-finance-management/backend/internal/router"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	r := router.Setup(db, cfg)
	log.Printf("🚀 Go backend listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
