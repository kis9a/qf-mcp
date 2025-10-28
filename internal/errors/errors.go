// Package errors defines structured error codes and types for qf-mcp.
package errors

import "fmt"

type ErrorCode int

const (
	// Connection errors (1000-1999)
	ErrNeovimNotConnected  ErrorCode = 1001
	ErrHookSystemNotAvailable ErrorCode = 1002
	ErrInvalidAddress      ErrorCode = 1003
	ErrConnectionFailed    ErrorCode = 1004

	// Input validation errors (2000-2999)
	ErrInvalidInput ErrorCode = 2001

	// Security/permission errors (4000-4999)
	ErrCommandNotAllowed ErrorCode = 4001 // Whitelisted command violation

	// Timeout errors (5000-5999)
	ErrTimeout ErrorCode = 5001

	// General errors
	ErrUnknown ErrorCode = 9999
)

// QFMCPError represents a structured error with error code and context
type QFMCPError struct {
	Code    ErrorCode
	Message string
	Cause   error
}

func (e *QFMCPError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *QFMCPError) Unwrap() error {
	return e.Cause
}

func New(code ErrorCode, message string, cause error) *QFMCPError {
	return &QFMCPError{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

// Newf creates a new QFMCPError with formatted message
func Newf(code ErrorCode, cause error, format string, args ...interface{}) *QFMCPError {
	return &QFMCPError{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
		Cause:   cause,
	}
}
