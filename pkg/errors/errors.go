package errors

import (
	"errors"
	"fmt"
)

// AppError represents an application error with context
type AppError struct {
	Code    string                 // Error code for API responses
	Message string                 // User-friendly message
	Err     error                  // Wrapped underlying error
	Context map[string]interface{} // Additional context
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithContext adds context information
func (e *AppError) WithContext(key string, value interface{}) *AppError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// Error codes
const (
	ErrCodeDatabase     = "DATABASE_ERROR"
	ErrCodeMQTT         = "MQTT_ERROR"
	ErrCodeConfig       = "CONFIG_ERROR"
	ErrCodeValidation   = "VALIDATION_ERROR"
	ErrCodeInternal     = "INTERNAL_ERROR"
	ErrCodeConnection   = "CONNECTION_ERROR"
	ErrCodeTimeout      = "TIMEOUT_ERROR"
	ErrCodeDataParsing  = "DATA_PARSING_ERROR"
	ErrCodeNotFound     = "NOT_FOUND"
	ErrCodeUnauthorized = "UNAUTHORIZED"
)

// Predefined errors
var (
	ErrDatabaseConnection = &AppError{
		Code:    ErrCodeDatabase,
		Message: "Failed to connect to database",
	}
	ErrMQTTConnection = &AppError{
		Code:    ErrCodeMQTT,
		Message: "Failed to connect to MQTT broker",
	}
	ErrInvalidConfig = &AppError{
		Code:    ErrCodeConfig,
		Message: "Invalid configuration",
	}
	ErrDataParsing = &AppError{
		Code:    ErrCodeDataParsing,
		Message: "Failed to parse incoming data",
	}
)

// New creates a new application error
func New(code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// Wrap wraps an error with a new code and message
func Wrap(err error, code, message string) *AppError {
	if err == nil {
		return New(code, message)
	}

	// If already an AppError, enhance it
	var appErr *AppError
	if errors.As(err, &appErr) {
		appErr.Code = code
		appErr.Message = message
		return appErr
	}

	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Is checks if an error matches a code
func Is(err error, code string) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}
	return false
}
