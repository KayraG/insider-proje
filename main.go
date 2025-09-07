package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"insider-project/internal/config"
	"insider-project/internal/database"
	"insider-project/internal/repository"
	"insider-project/internal/server"
	"insider-project/internal/services"
	"insider-project/pkg/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger := logger.New(cfg.LogLevel)

	// Initialize database
	db, err := database.New(cfg.Database)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// Run migrations (skip if using Docker with init-db.sql)
	// Uncomment the following lines if running without Docker or if you want to run migrations in Go
	// if err := database.Migrate(db.DB); err != nil {
	// 	logger.Fatal().Err(err).Msg("Failed to run migrations")
	// }

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)
	transactionRepo := repository.NewTransactionRepository(db.DB)
	balanceRepo := repository.NewBalanceRepository(db.DB)
	auditRepo := repository.NewAuditLogRepository(db.DB)

	// Initialize services
	userService := services.NewUserService(userRepo, logger)
	transactionService := services.NewTransactionService(transactionRepo, balanceRepo, auditRepo, logger)
	balanceService := services.NewBalanceService(balanceRepo, auditRepo, logger)

	// Initialize HTTP server
	srv := server.New(cfg, logger, userService, transactionService, balanceService)

	// Start server in a goroutine
	go func() {
		logger.Info().Str("port", cfg.Server.Port).Msg("Starting server")
		if err := srv.Start(); err != nil {
			logger.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info().Msg("Shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	logger.Info().Msg("Server exited")
}
