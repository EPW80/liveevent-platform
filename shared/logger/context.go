package logger

import (
	"context"
)

// WithValue adds a value to the context (helper function)
func WithValue(ctx context.Context, key ContextKey, value interface{}) context.Context {
	return context.WithValue(ctx, key, value)
}

// GetValue retrieves a value from the context
func GetValue(ctx context.Context, key ContextKey) interface{} {
	return ctx.Value(key)
}

// GetStringValue retrieves a string value from the context
func GetStringValue(ctx context.Context, key ContextKey) string {
	if val, ok := ctx.Value(key).(string); ok {
		return val
	}
	return ""
}
