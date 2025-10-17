package errors

import (
	stderrors "errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrorType represents the type of error
type ErrorType int

const (
	// Unknown represents an unknown error
	Unknown ErrorType = iota
	// NotFound represents a not found error
	NotFound
	// InvalidArgument represents an invalid argument error
	InvalidArgument
	// AlreadyExists represents an already exists error
	AlreadyExists
	// Internal represents an internal error
	Internal
	// Unauthenticated represents an unauthenticated error
	Unauthenticated
	// PermissionDenied represents a permission denied error
	PermissionDenied
	// ResourceExhausted represents a resource exhausted error
	ResourceExhausted
)

// AppError represents an application error
type AppError struct {
	Type    ErrorType
	Message string
	Cause   error
}

// Error returns the error message
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Cause
}

// ErrorType returns the string representation of the error type
func (e *AppError) ErrorType() string {
	switch e.Type {
	case NotFound:
		return "not_found"
	case InvalidArgument:
		return "invalid_argument"
	case AlreadyExists:
		return "already_exists"
	case Internal:
		return "internal"
	case Unauthenticated:
		return "unauthenticated"
	case PermissionDenied:
		return "permission_denied"
	case ResourceExhausted:
		return "resource_exhausted"
	default:
		return "unknown"
	}
}

// New creates a new error with the given type and message
func New(errType ErrorType, message string) error {
	return &AppError{
		Type:    errType,
		Message: message,
	}
}

// Newf creates a new error with the given type and formatted message
func Newf(errType ErrorType, format string, args ...interface{}) error {
	return &AppError{
		Type:    errType,
		Message: fmt.Sprintf(format, args...),
	}
}

// Wrap wraps an error with additional context
func Wrap(err error, errType ErrorType, message string) error {
	if err == nil {
		return nil
	}
	return &AppError{
		Type:    errType,
		Message: message,
		Cause:   err,
	}
}

// Wrapf wraps an error with additional context and formatted message
func Wrapf(err error, errType ErrorType, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return &AppError{
		Type:    errType,
		Message: fmt.Sprintf(format, args...),
		Cause:   err,
	}
}

// ToGRPCStatus converts an error to a gRPC status
func ToGRPCStatus(err error) error {
	if err == nil {
		return nil
	}

	var appErr *AppError
	if As(err, &appErr) {
		var code codes.Code
		switch appErr.Type {
		case NotFound:
			code = codes.NotFound
		case InvalidArgument:
			code = codes.InvalidArgument
		case AlreadyExists:
			code = codes.AlreadyExists
		case Unauthenticated:
			code = codes.Unauthenticated
		case PermissionDenied:
			code = codes.PermissionDenied
		case ResourceExhausted:
			code = codes.ResourceExhausted
		case Internal:
			code = codes.Internal
		default:
			code = codes.Unknown
		}
		return status.Error(code, appErr.Error())
	}
	return status.Error(codes.Unknown, err.Error())
}

// Helper functions for checking error types

// IsNotFound returns true if the error is a NotFound error
func IsNotFound(err error) bool {
	var appErr *AppError
	return As(err, &appErr) && appErr.Type == NotFound
}

// IsInvalidArgument returns true if the error is an InvalidArgument error
func IsInvalidArgument(err error) bool {
	var appErr *AppError
	return As(err, &appErr) && appErr.Type == InvalidArgument
}

// IsAlreadyExists returns true if the error is an AlreadyExists error
func IsAlreadyExists(err error) bool {
	var appErr *AppError
	return As(err, &appErr) && appErr.Type == AlreadyExists
}

// IsInternal returns true if the error is an Internal error
func IsInternal(err error) bool {
	var appErr *AppError
	return As(err, &appErr) && appErr.Type == Internal
}

// IsUnauthenticated returns true if the error is an Unauthenticated error
func IsUnauthenticated(err error) bool {
	var appErr *AppError
	return As(err, &appErr) && appErr.Type == Unauthenticated
}

// IsPermissionDenied returns true if the error is a PermissionDenied error
func IsPermissionDenied(err error) bool {
	var appErr *AppError
	return As(err, &appErr) && appErr.Type == PermissionDenied
}

// IsResourceExhausted returns true if the error is a ResourceExhausted error
func IsResourceExhausted(err error) bool {
	var appErr *AppError
	return As(err, &appErr) && appErr.Type == ResourceExhausted
}

// As is a wrapper around errors.As
func As(err error, target interface{}) bool {
	return stderrors.As(err, target)
}