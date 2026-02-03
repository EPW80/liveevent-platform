package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/liveevent-platform/analytics/internal/config"
	"github.com/liveevent-platform/analytics/internal/handlers"
	"github.com/liveevent-platform/shared/middleware"
)

// SetupRouter sets up the Analytics Service routes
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

	// Analytics endpoints
	api.HandleFunc("/analytics/events", notImplementedHandler).Methods("GET")
	api.HandleFunc("/analytics/events/{id}", notImplementedHandler).Methods("GET")
	api.HandleFunc("/analytics/users", notImplementedHandler).Methods("GET")
	api.HandleFunc("/analytics/revenue", notImplementedHandler).Methods("GET")
	api.HandleFunc("/analytics/tickets", notImplementedHandler).Methods("GET")

	// Event tracking endpoint
	api.HandleFunc("/analytics/track", notImplementedHandler).Methods("POST")

	// Dashboard endpoints
	api.HandleFunc("/analytics/dashboard/summary", notImplementedHandler).Methods("GET")
	api.HandleFunc("/analytics/dashboard/trends", notImplementedHandler).Methods("GET")

	return router
}

func notImplementedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"error": "Not implemented yet"}`))
}
