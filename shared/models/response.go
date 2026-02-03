package models

import (
	"encoding/json"
	"net/http"
)

// APIResponse is a generic API response structure
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// ErrorInfo represents error information in API responses
type ErrorInfo struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// Meta contains metadata for API responses
type Meta struct {
	RequestID  string      `json:"request_id,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
	Timestamp  string      `json:"timestamp,omitempty"`
}

// Pagination contains pagination metadata
type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
	TotalItems int64 `json:"total_items"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// RespondWithJSON sends a JSON response
func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// If encoding fails, log it but don't try to send another response
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

// RespondWithSuccess sends a successful JSON response
func RespondWithSuccess(w http.ResponseWriter, code int, data interface{}) {
	response := APIResponse{
		Success: true,
		Data:    data,
	}
	RespondWithJSON(w, code, response)
}

// RespondWithError sends an error JSON response
func RespondWithError(w http.ResponseWriter, code int, message string) {
	response := APIResponse{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	}
	RespondWithJSON(w, code, response)
}

// RespondWithAppError sends an error response from an AppError
func RespondWithAppError(w http.ResponseWriter, appErr *AppError) {
	response := APIResponse{
		Success: false,
		Error: &ErrorInfo{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		},
	}
	RespondWithJSON(w, appErr.StatusCode, response)
}

// RespondWithValidationErrors sends validation errors
func RespondWithValidationErrors(w http.ResponseWriter, validationErrors *ValidationErrors) {
	response := APIResponse{
		Success: false,
		Error: &ErrorInfo{
			Code:    http.StatusBadRequest,
			Message: "validation failed",
			Details: map[string]interface{}{
				"validation_errors": validationErrors.Errors,
			},
		},
	}
	RespondWithJSON(w, http.StatusBadRequest, response)
}

// RespondWithPagination sends a paginated response
func RespondWithPagination(w http.ResponseWriter, data interface{}, pagination *Pagination) {
	response := APIResponse{
		Success: true,
		Data:    data,
		Meta: &Meta{
			Pagination: pagination,
		},
	}
	RespondWithJSON(w, http.StatusOK, response)
}

// NewPagination creates pagination metadata
func NewPagination(page, pageSize int, totalItems int64) *Pagination {
	totalPages := int((totalItems + int64(pageSize) - 1) / int64(pageSize))
	if totalPages < 1 {
		totalPages = 1
	}

	return &Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		TotalItems: totalItems,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}

// StandardResponses contains common response messages
var StandardResponses = struct {
	Created             string
	Updated             string
	Deleted             string
	Success             string
	InvalidRequest      string
	Unauthorized        string
	Forbidden           string
	NotFound            string
	Conflict            string
	InternalServerError string
	ServiceUnavailable  string
}{
	Created:             "Resource created successfully",
	Updated:             "Resource updated successfully",
	Deleted:             "Resource deleted successfully",
	Success:             "Operation completed successfully",
	InvalidRequest:      "Invalid request",
	Unauthorized:        "Unauthorized access",
	Forbidden:           "Access forbidden",
	NotFound:            "Resource not found",
	Conflict:            "Resource conflict",
	InternalServerError: "Internal server error",
	ServiceUnavailable:  "Service unavailable",
}
