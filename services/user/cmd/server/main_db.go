//go:build ignore
// +build ignore

// This file demonstrates PostgreSQL integration for the user service.
// It is excluded from normal builds. To use it, rename mainWithDB to main
// and remove the build tags, or run: go run -tags=ignore main_db.go

package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/liveevent-platform/shared/database"
	"github.com/liveevent-platform/shared/logger"
	"github.com/liveevent-platform/shared/middleware"
	"github.com/liveevent-platform/user/internal/config"
	"github.com/liveevent-platform/user/internal/handlers"
	userRepo "github.com/liveevent-platform/user/internal/repository/postgres"
)

// Example main function demonstrating PostgreSQL integration
func mainWithDB() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logger.InitGlobal(logger.Config{
		Level:       "info",
		Service:     "user-service",
		Environment: cfg.Base.Environment,
		PrettyPrint: cfg.Base.IsDevelopment(),
	})

	logger.GetLogger().WithFields(map[string]interface{}{
		"port":        cfg.Base.Port,
		"environment": cfg.Base.Environment,
	}).Info("Starting User Service with PostgreSQL")

	// Initialize database connection
	ctx := context.Background()
	dbConfig := config.LoadDatabaseConfig()
	pgxDB, err := database.NewPgxConnection(ctx, dbConfig)
	if err != nil {
		logger.GetLogger().WithError(err).Fatal("Failed to connect to database")
	}
	defer pgxDB.Close()
	db := database.NewDB(pgxDB)

	// Initialize repositories
	userRepository := userRepo.NewUserRepository(db)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userRepository)
	healthHandler := handlers.NewHealthHandler()

	// Setup router
	router := mux.NewRouter()

	// Apply global middleware
	router.Use(middleware.ErrorHandlingMiddleware())
	router.Use(middleware.RequestLoggingMiddleware())
	router.Use(middleware.CORS)

	// Health check
	router.HandleFunc("/health", healthHandler.Check).Methods("GET")

	// API routes
	api := router.PathPrefix("/api").Subrouter()

	// Auth endpoints
	api.HandleFunc("/auth/register", authHandler.Register).Methods("POST")
	api.HandleFunc("/auth/login", authHandler.Login).Methods("POST")

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Base.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.WithField("port", cfg.Base.Port).Info("User Service listening")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("Server failed to start")
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.WithError(err).Fatal("Server forced to shutdown")
	}

	logger.Info("Server exited")
}
