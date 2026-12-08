package main

import (
	"context"
	"log"
	"os"

	"github.com/factory-payroll/backend/internal/auth"
	"github.com/factory-payroll/backend/internal/config"
	"github.com/factory-payroll/backend/internal/database"
)

func main() {
	username := os.Getenv("ADMIN_USERNAME")
	password := os.Getenv("ADMIN_PASSWORD")
	if username == "" || password == "" {
		log.Fatal("ADMIN_USERNAME and ADMIN_PASSWORD environment variables are required")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()
	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	hash, err := auth.HashPassword(password)
	if err != nil {
		log.Fatalf("hash password: %v", err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO users (username, password_hash, role, is_active)
		VALUES ($1, $2, 'SUPER_ADMIN', TRUE)
		ON CONFLICT (username) DO UPDATE SET password_hash = EXCLUDED.password_hash, updated_at = NOW()
	`, username, hash)
	if err != nil {
		log.Fatalf("upsert super admin: %v", err)
	}

	log.Printf("SUPER_ADMIN %q is ready", username)
}
