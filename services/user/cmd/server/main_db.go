package main

import (
	"context"
	"fmt"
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
	"go.uber.org/zap"
)

// Example main function demonstrating PostgreSQL integration
func mainWithDB() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	if err := logger.Initialize("user-service", cfg.Base.IsDevelopment()); err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}
	defer logger.Sync()

	logger.Info("Starting User Service with PostgreSQL",
		zap.String("port", cfg.Base.Port),
		zap.String("environment", cfg.Base.Environment),
	)

	// Initialize database connection
	dbConfig := config.LoadDatabaseConfig()
	db, err := database.NewPostgresConnection(dbConfig, logger.GetLogger())
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Initialize repositories
	userRepository := userRepo.NewUserRepository(db)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userRepository)
	healthHandler := handlers.NewHealthHandler()

	// Setup router
	router := mux.NewRouter()

	// Apply global middleware
	router.Use(middleware.Recovery)
	router.Use(middleware.Logger)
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
		logger.Info("User Service listening", zap.String("port", cfg.Base.Port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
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
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}
