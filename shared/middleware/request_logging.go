package middleware

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/liveevent-platform/shared/logger"
)

// RequestIDKey is the context key for request ID
const RequestIDKey = logger.RequestIDKey

// RequestLoggingMiddleware creates middleware for logging HTTP requests
func RequestLoggingMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Generate request ID
			requestID := uuid.New().String()

			// Add request ID to context
			ctx := r.Context()
			ctx = logger.WithValue(ctx, RequestIDKey, requestID)

			// Create response writer wrapper to capture status code
			rw := &responseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			// Set request ID header
			rw.Header().Set("X-Request-ID", requestID)

			// Call next handler
			next.ServeHTTP(rw, r.WithContext(ctx))

			// Log request
			duration := time.Since(start)
			log := logger.GetLogger().WithContext(ctx)

			fields := map[string]interface{}{
				"method":      r.Method,
				"path":        r.URL.Path,
				"query":       r.URL.RawQuery,
				"status":      rw.statusCode,
				"duration_ms": duration.Milliseconds(),
				"ip":          getClientIP(r),
				"user_agent":  r.UserAgent(),
			}

			if rw.statusCode >= 500 {
				log.WithFields(fields).Error("HTTP request completed with server error")
			} else if rw.statusCode >= 400 {
				log.WithFields(fields).Warn("HTTP request completed with client error")
			} else {
				log.WithFields(fields).Info("HTTP request completed")
			}
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	if !rw.written {
		rw.statusCode = code
		rw.written = true
	}
	rw.ResponseWriter.WriteHeader(code)
}

// Write ensures WriteHeader is called
func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.written {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.ResponseWriter.Write(b)
}
