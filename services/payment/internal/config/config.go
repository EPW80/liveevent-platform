package config

import (
	"time"

	sharedConfig "github.com/liveevent-platform/shared/config"
)

// Config holds all configuration for the Payment Service
type Config struct {
	Base *sharedConfig.BaseConfig

	// Database
	MongoDBURI   string
	DatabaseName string

	// Stripe Configuration
	StripeSecretKey      string
	StripePublishableKey string
	StripeWebhookSecret  string

	// Payment Configuration
	Currency       string
	PaymentTimeout time.Duration
}

// Load loads the configuration from environment variables
func Load() *Config {
	sharedConfig.LoadEnv("")

	return &Config{
		Base:                 sharedConfig.LoadBaseConfig("payment-service"),
		MongoDBURI:           sharedConfig.GetEnv("MONGODB_URI", "mongodb://localhost:27017"),
		DatabaseName:         sharedConfig.GetEnv("DATABASE_NAME", "liveevent_payments"),
		StripeSecretKey:      sharedConfig.GetEnv("STRIPE_SECRET_KEY", ""),
		StripePublishableKey: sharedConfig.GetEnv("STRIPE_PUBLISHABLE_KEY", ""),
		StripeWebhookSecret:  sharedConfig.GetEnv("STRIPE_WEBHOOK_SECRET", ""),
		Currency:             sharedConfig.GetEnv("CURRENCY", "USD"),
		PaymentTimeout:       10 * time.Minute,
	}
}
