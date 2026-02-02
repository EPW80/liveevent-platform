package config

import (
	sharedConfig "github.com/liveevent-platform/shared/config"
)

// Config holds all configuration for the API Gateway
type Config struct {
	Base *sharedConfig.BaseConfig

	// Service URLs
	UserServiceURL         string
	TicketingServiceURL    string
	PaymentServiceURL      string
	NotificationServiceURL string
	AnalyticsServiceURL    string

	// JWT Configuration
	JWTSecret     string
	JWTExpiration string

	// CORS
	CORSAllowedOrigins string
}

// Load loads the configuration from environment variables
func Load() *Config {
	sharedConfig.LoadEnv("")

	return &Config{
		Base:                   sharedConfig.LoadBaseConfig("api-gateway"),
		UserServiceURL:         sharedConfig.GetEnv("USER_SERVICE_URL", "http://localhost:8081"),
		TicketingServiceURL:    sharedConfig.GetEnv("TICKETING_SERVICE_URL", "http://localhost:8082"),
		PaymentServiceURL:      sharedConfig.GetEnv("PAYMENT_SERVICE_URL", "http://localhost:8083"),
		NotificationServiceURL: sharedConfig.GetEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8084"),
		AnalyticsServiceURL:    sharedConfig.GetEnv("ANALYTICS_SERVICE_URL", "http://localhost:8085"),
		JWTSecret:              sharedConfig.GetEnv("JWT_SECRET", "your-secret-key"),
		JWTExpiration:          sharedConfig.GetEnv("JWT_EXPIRATION", "24h"),
		CORSAllowedOrigins:     sharedConfig.GetEnv("CORS_ALLOWED_ORIGINS", "*"),
	}
}
