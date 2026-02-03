package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/liveevent-platform/user/internal/config"
	"github.com/liveevent-platform/user/internal/handlers"
	"github.com/liveevent-platform/shared/middleware"
)

// SetupRouter sets up the User Service routes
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

	// Auth endpoints
	api.HandleFunc("/auth/register", notImplementedHandler).Methods("POST")
	api.HandleFunc("/auth/login", notImplementedHandler).Methods("POST")
	api.HandleFunc("/auth/logout", notImplementedHandler).Methods("POST")
	api.HandleFunc("/auth/refresh", notImplementedHandler).Methods("POST")

	// User endpoints
	api.HandleFunc("/users", notImplementedHandler).Methods("GET")
	api.HandleFunc("/users/{id}", notImplementedHandler).Methods("GET", "PUT", "DELETE")
	api.HandleFunc("/users/{id}/profile", notImplementedHandler).Methods("GET", "PUT")

	return router
}

func notImplementedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"error": "Not implemented yet"}`))
}
