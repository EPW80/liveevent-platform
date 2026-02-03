package routes

import (
	"github.com/gorilla/mux"
	"github.com/liveevent-platform/api-gateway/internal/config"
	"github.com/liveevent-platform/api-gateway/internal/handlers"
	"github.com/liveevent-platform/shared/middleware"
	"github.com/liveevent-platform/shared/logger"
)

// SetupRouter sets up the API Gateway routes
func SetupRouter(cfg *config.Config) *mux.Router {
	router := mux.NewRouter()

	// Apply global middleware
	router.Use(middleware.ErrorHandlingMiddleware())
	router.Use(middleware.RequestLoggingMiddleware())
	router.Use(middleware.CORS)

	// Health check
	healthHandler := handlers.NewHealthHandler()
	router.HandleFunc("/health", healthHandler.Check).Methods("GET")

	// Setup service proxies
	setupServiceProxies(router, cfg)

	return router
}

func setupServiceProxies(router *mux.Router, cfg *config.Config) {
	// User Service
	if userProxy, err := handlers.NewProxyHandler(cfg.UserServiceURL); err == nil {
		router.PathPrefix("/api/users").Handler(userProxy)
		router.PathPrefix("/api/auth").Handler(userProxy)
	} else {
		logger.WithError(err).Error("Failed to create user service proxy")
	}

	// Ticketing Service
	if ticketingProxy, err := handlers.NewProxyHandler(cfg.TicketingServiceURL); err == nil {
		router.PathPrefix("/api/events").Handler(ticketingProxy)
		router.PathPrefix("/api/tickets").Handler(ticketingProxy)
	} else {
		logger.WithError(err).Error("Failed to create ticketing service proxy")
	}

	// Payment Service
	if paymentProxy, err := handlers.NewProxyHandler(cfg.PaymentServiceURL); err == nil {
		router.PathPrefix("/api/payments").Handler(paymentProxy)
		router.PathPrefix("/api/orders").Handler(paymentProxy)
	} else {
		logger.WithError(err).Error("Failed to create payment service proxy")
	}

	// Notification Service
	if notificationProxy, err := handlers.NewProxyHandler(cfg.NotificationServiceURL); err == nil {
		router.PathPrefix("/api/notifications").Handler(notificationProxy)
	} else {
		logger.WithError(err).Error("Failed to create notification service proxy")
	}

	// Analytics Service
	if analyticsProxy, err := handlers.NewProxyHandler(cfg.AnalyticsServiceURL); err == nil {
		router.PathPrefix("/api/analytics").Handler(analyticsProxy)
	} else {
		logger.WithError(err).Error("Failed to create analytics service proxy")
	}
}
