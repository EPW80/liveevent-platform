package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/liveevent-platform/shared/middleware"
	"github.com/liveevent-platform/ticketing/internal/config"
	"github.com/liveevent-platform/ticketing/internal/handlers"
)

// SetupRouter sets up the Ticketing Service routes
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

	// Events endpoints
	api.HandleFunc("/events", notImplementedHandler).Methods("GET", "POST")
	api.HandleFunc("/events/{id}", notImplementedHandler).Methods("GET", "PUT", "DELETE")

	// Tickets endpoints
	api.HandleFunc("/tickets", notImplementedHandler).Methods("GET", "POST")
	api.HandleFunc("/tickets/{id}", notImplementedHandler).Methods("GET", "PUT", "DELETE")
	api.HandleFunc("/tickets/{id}/reserve", notImplementedHandler).Methods("POST")
	api.HandleFunc("/tickets/{id}/cancel", notImplementedHandler).Methods("POST")

	return router
}

func notImplementedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"error": "Not implemented yet"}`))
}
