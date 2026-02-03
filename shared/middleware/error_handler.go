package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/liveevent-platform/shared/logger"
	"github.com/liveevent-platform/shared/models"
)

// ErrorHandlingMiddleware creates middleware for global error handling
func ErrorHandlingMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log := logger.GetLogger().WithContext(r.Context())

					// Log the panic with stack trace
					log.WithFields(map[string]interface{}{
						"error":      err,
						"stack":      string(debug.Stack()),
						"method":     r.Method,
						"path":       r.URL.Path,
						"request_id": r.Header.Get("X-Request-ID"),
					}).Error("Panic recovered")

					// Send error response
					models.RespondWithError(w, http.StatusInternalServerError, "internal server error")
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// NotFoundHandler creates a custom 404 handler
func NotFoundHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		models.RespondWithError(w, http.StatusNotFound, "endpoint not found")
	}
}

// MethodNotAllowedHandler creates a custom 405 handler
func MethodNotAllowedHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		models.RespondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
