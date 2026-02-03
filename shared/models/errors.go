package models

import (
	"errors"
	"fmt"
	"net/http"
)

// Common error types
var (
	ErrNotFound          = errors.New("resource not found")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrBadRequest        = errors.New("bad request")
	ErrConflict          = errors.New("resource conflict")
	ErrInternalServer    = errors.New("internal server error")
	ErrServiceUnavailable = errors.New("service unavailable")
	ErrValidation        = errors.New("validation error")
	ErrDatabase          = errors.New("database error")
	ErrNotImplemented    = errors.New("not implemented")
)

// AppError represents an application error with HTTP status code
type AppError struct {
	Err        error                  `json:"-"`
	Message    string                 `json:"message"`
	Code       int                    `json:"code"`
	Details    map[string]interface{} `json:"details,omitempty"`
	StatusCode int                    `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap returns the wrapped error
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError creates a new application error
func NewAppError(message string, statusCode int, err error) *AppError {
	return &AppError{
		Err:        err,
		Message:    message,
		Code:       statusCode,
		StatusCode: statusCode,
		Details:    make(map[string]interface{}),
	}
}

// WithDetails adds details to the error
func (e *AppError) WithDetails(key string, value interface{}) *AppError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// Common error constructors

// NewNotFoundError creates a 404 error
func NewNotFoundError(resource string) *AppError {
	return NewAppError(
		fmt.Sprintf("%s not found", resource),
		http.StatusNotFound,
		ErrNotFound,
	)
}

// NewUnauthorizedError creates a 401 error
func NewUnauthorizedError(message string) *AppError {
	if message == "" {
		message = "unauthorized"
	}
	return NewAppError(message, http.StatusUnauthorized, ErrUnauthorized)
}

// NewForbiddenError creates a 403 error
func NewForbiddenError(message string) *AppError {
	if message == "" {
		message = "forbidden"
	}
	return NewAppError(message, http.StatusForbidden, ErrForbidden)
}

// NewBadRequestError creates a 400 error
func NewBadRequestError(message string) *AppError {
	if message == "" {
		message = "bad request"
	}
	return NewAppError(message, http.StatusBadRequest, ErrBadRequest)
}

// NewValidationError creates a 400 validation error
func NewValidationError(message string) *AppError {
	if message == "" {
		message = "validation failed"
	}
	return NewAppError(message, http.StatusBadRequest, ErrValidation)
}

// NewConflictError creates a 409 error
func NewConflictError(message string) *AppError {
	if message == "" {
		message = "resource conflict"
	}
	return NewAppError(message, http.StatusConflict, ErrConflict)
}

// NewInternalServerError creates a 500 error
func NewInternalServerError(message string, err error) *AppError {
	if message == "" {
		message = "internal server error"
	}
	return NewAppError(message, http.StatusInternalServerError, err)
}

// NewServiceUnavailableError creates a 503 error
func NewServiceUnavailableError(message string) *AppError {
	if message == "" {
		message = "service unavailable"
	}
	return NewAppError(message, http.StatusServiceUnavailable, ErrServiceUnavailable)
}

// NewNotImplementedError creates a 501 error
func NewNotImplementedError() *AppError {
	return NewAppError("not implemented yet", http.StatusNotImplemented, ErrNotImplemented)
}

// ValidationErrors represents a collection of validation errors
type ValidationErrors struct {
	Errors map[string][]string `json:"errors"`
}

// NewValidationErrors creates a new validation errors collection
func NewValidationErrors() *ValidationErrors {
	return &ValidationErrors{
		Errors: make(map[string][]string),
	}
}

// Add adds a validation error for a field
func (ve *ValidationErrors) Add(field, message string) {
	if ve.Errors == nil {
		ve.Errors = make(map[string][]string)
	}
	ve.Errors[field] = append(ve.Errors[field], message)
}

// HasErrors returns true if there are any errors
func (ve *ValidationErrors) HasErrors() bool {
	return len(ve.Errors) > 0
}

// Error implements the error interface
func (ve *ValidationErrors) Error() string {
	return "validation errors occurred"
}

// ToAppError converts validation errors to an AppError
func (ve *ValidationErrors) ToAppError() *AppError {
	err := NewValidationError("validation failed")
	for field, messages := range ve.Errors {
		err.WithDetails(field, messages)
	}
	return err
}
