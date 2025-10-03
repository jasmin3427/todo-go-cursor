package main

import (
	"context"
	"os"

	"cursor-sample/config"
	"cursor-sample/internal/database"
	"cursor-sample/internal/logger"

	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	if err := logger.Init(); err != nil {
		os.Exit(1)
	}
	defer logger.Sync()

	cfg := config.Load()

	// Create database client
	client, err := database.NewClient(database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		Database: cfg.Database.Database,
	})
	if err != nil {
		zap.L().Fatal("Failed to create database client", zap.Error(err))
	}
	defer client.Close()

	// Run migrations
	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		zap.L().Fatal("Failed to create schema", zap.Error(err))
	}

	zap.L().Info("Database migration completed successfully!")
}
