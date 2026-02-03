package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/liveevent-platform/notification/internal/config"
	"github.com/liveevent-platform/notification/internal/handlers"
	"github.com/liveevent-platform/shared/middleware"
)

// SetupRouter sets up the Notification Service routes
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

	// Notification endpoints
	api.HandleFunc("/notifications/email", notImplementedHandler).Methods("POST")
	api.HandleFunc("/notifications/sms", notImplementedHandler).Methods("POST")
	api.HandleFunc("/notifications/push", notImplementedHandler).Methods("POST")
	api.HandleFunc("/notifications/{id}", notImplementedHandler).Methods("GET")
	api.HandleFunc("/notifications/user/{userId}", notImplementedHandler).Methods("GET")

	return router
}

func notImplementedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"error": "Not implemented yet"}`))
}
