package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/liveevent-platform/notification/internal/config"
	"github.com/liveevent-platform/notification/internal/routes"
	"github.com/liveevent-platform/shared/logger"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logger.InitGlobal(logger.Config{
		Level:       "info",
		Service:     "notification-service",
		Environment: cfg.Base.Environment,
		PrettyPrint: cfg.Base.IsDevelopment(),
	})

	logger.WithFields(map[string]interface{}{
		"port":        cfg.Base.Port,
		"environment": cfg.Base.Environment,
	}).Info("Starting Notification Service")

	// Setup router
	router := routes.SetupRouter(cfg)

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
		logger.WithField("port", cfg.Base.Port).Info("Notification Service listening")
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
