package config

import (
	sharedConfig "github.com/liveevent-platform/shared/config"
)

// Config holds all configuration for the Notification Service
type Config struct {
	Base *sharedConfig.BaseConfig

	// Email Configuration
	SendGridAPIKey string
	EmailFrom      string
	EmailFromName  string

	// SMS Configuration
	TwilioAccountSID  string
	TwilioAuthToken   string
	TwilioPhoneNumber string

	// Queue Configuration
	RedisURL  string
	QueueName string
}

// Load loads the configuration from environment variables
func Load() *Config {
	sharedConfig.LoadEnv("")

	return &Config{
		Base:              sharedConfig.LoadBaseConfig("notification-service"),
		SendGridAPIKey:    sharedConfig.GetEnv("SENDGRID_API_KEY", ""),
		EmailFrom:         sharedConfig.GetEnv("EMAIL_FROM", "noreply@liveevent.com"),
		EmailFromName:     sharedConfig.GetEnv("EMAIL_FROM_NAME", "LiveEvent Platform"),
		TwilioAccountSID:  sharedConfig.GetEnv("TWILIO_ACCOUNT_SID", ""),
		TwilioAuthToken:   sharedConfig.GetEnv("TWILIO_AUTH_TOKEN", ""),
		TwilioPhoneNumber: sharedConfig.GetEnv("TWILIO_PHONE_NUMBER", ""),
		RedisURL:          sharedConfig.GetEnv("REDIS_URL", "redis://localhost:6379"),
		QueueName:         sharedConfig.GetEnv("QUEUE_NAME", "notifications"),
	}
}
