package errors

import (
	"fmt"
	"net/http"
)

type AppError struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Details  string `json:"details,omitempty"`
	HTTPCode int    `json:"-"`
}

func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(code, message string) *AppError {
	return &AppError{
		Code:     code,
		Message:  message,
		HTTPCode: http.StatusInternalServerError,
	}
}

func NewWithDetails(code, message, details string) *AppError {
	return &AppError{
		Code:     code,
		Message:  message,
		Details:  details,
		HTTPCode: http.StatusInternalServerError,
	}
}

func NewWithHTTPCode(code, message string, httpCode int) *AppError {
	return &AppError{
		Code:     code,
		Message:  message,
		HTTPCode: httpCode,
	}
}

// Domain Error Types
var (
	ErrNotFound         = New("NOT_FOUND", "Resource not found")
	ErrInvalidInput     = NewWithHTTPCode("INVALID_INPUT", "Invalid input provided", http.StatusBadRequest)
	ErrUnauthorized     = NewWithHTTPCode("UNAUTHORIZED", "Unauthorized access", http.StatusUnauthorized)
	ErrForbidden        = NewWithHTTPCode("FORBIDDEN", "Access forbidden", http.StatusForbidden)
	ErrConflict         = NewWithHTTPCode("CONFLICT", "Resource conflict", http.StatusConflict)
	ErrValidationFailed = NewWithHTTPCode("VALIDATION_FAILED", "Validation failed", http.StatusBadRequest)
	ErrDatabaseError    = New("DATABASE_ERROR", "Database operation failed")
	ErrCacheError       = New("CACHE_ERROR", "Cache operation failed")
	ErrExternalService  = New("EXTERNAL_SERVICE_ERROR", "External service error")
)

// Business Logic Errors
var (
	ErrMemberNotFound         = NewWithHTTPCode("MEMBER_NOT_FOUND", "Member not found", http.StatusNotFound)
	ErrTrainingNotFound       = NewWithHTTPCode("TRAINING_NOT_FOUND", "Training not found", http.StatusNotFound)
	ErrScheduleNotFound       = NewWithHTTPCode("SCHEDULE_NOT_FOUND", "Schedule not found", http.StatusNotFound)
	ErrInsufficientBalance    = NewWithHTTPCode("INSUFFICIENT_BALANCE", "Insufficient balance", http.StatusBadRequest)
	ErrTrainingAlreadyComplete = NewWithHTTPCode("TRAINING_COMPLETE", "Training already completed", http.StatusBadRequest)
	ErrScheduleConflict       = NewWithHTTPCode("SCHEDULE_CONFLICT", "Schedule conflict detected", http.StatusConflict)
)

func NotFound(resource string) *AppError {
	return &AppError{
		Code:     "NOT_FOUND",
		Message:  fmt.Sprintf("%s not found", resource),
		HTTPCode: http.StatusNotFound,
	}
}

func InvalidInput(field string) *AppError {
	return &AppError{
		Code:     "INVALID_INPUT",
		Message:  fmt.Sprintf("Invalid input for field: %s", field),
		HTTPCode: http.StatusBadRequest,
	}
}

func DatabaseError(operation string, err error) *AppError {
	return &AppError{
		Code:     "DATABASE_ERROR",
		Message:  fmt.Sprintf("Database %s operation failed", operation),
		Details:  err.Error(),
		HTTPCode: http.StatusInternalServerError,
	}
}

func ValidationError(field string, reason string) *AppError {
	return &AppError{
		Code:     "VALIDATION_ERROR",
		Message:  fmt.Sprintf("Validation failed for field '%s': %s", field, reason),
		HTTPCode: http.StatusBadRequest,
	}
}