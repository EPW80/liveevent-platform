package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/liveevent-platform/payment/internal/config"
	"github.com/liveevent-platform/payment/internal/handlers"
	"github.com/liveevent-platform/shared/middleware"
)

// SetupRouter sets up the Payment Service routes
func SetupRouter(cfg *config.Config) *mux.Router {
	router := mux.NewRouter()

	// Apply global middleware
	router.Use(middleware.ErrorHandlingMiddleware())
	router.Use(middleware.RequestLoggingMiddleware())
	router.Use(middleware.CORS)

	// Health check
	healthHandler := handlers.NewHealthHandler()
	router.HandleFunc("/health", healthHandler.Check).Methods("GET")

	// API routes
	api := router.PathPrefix("/api").Subrouter()

	// Payment endpoints
	api.HandleFunc("/payments", notImplementedHandler).Methods("GET", "POST")
	api.HandleFunc("/payments/{id}", notImplementedHandler).Methods("GET")
	api.HandleFunc("/payments/{id}/refund", notImplementedHandler).Methods("POST")

	// Order endpoints
	api.HandleFunc("/orders", notImplementedHandler).Methods("GET", "POST")
	api.HandleFunc("/orders/{id}", notImplementedHandler).Methods("GET", "PUT")
	api.HandleFunc("/orders/{id}/cancel", notImplementedHandler).Methods("POST")

	// Webhook endpoint
	api.HandleFunc("/webhooks/stripe", notImplementedHandler).Methods("POST")

	return router
}

func notImplementedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"error": "Not implemented yet"}`))
}
