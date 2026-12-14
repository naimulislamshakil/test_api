// Package apperror defines safe public application errors and their HTTP mapping.
package apperror

import (
	"errors"
	"fmt"
	"net/http"
)

type Kind string

const (
	InvalidRequest       Kind = "invalid_request"
	Validation           Kind = "validation"
	Unauthorized         Kind = "unauthorized"
	Forbidden            Kind = "forbidden"
	NotFound             Kind = "not_found"
	MethodNotAllowed     Kind = "method_not_allowed"
	Conflict             Kind = "conflict"
	PayloadTooLarge      Kind = "payload_too_large"
	UnsupportedMediaType Kind = "unsupported_media_type"
	RateLimited          Kind = "rate_limited"
	Unavailable          Kind = "service_unavailable"
	Internal             Kind = "internal"
)

type Error struct {
	Kind    Kind
	Code    string
	Message string
	Details []FieldError
	Cause   error
}
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Code, e.Cause)
	}
	return e.Code
}
func (e *Error) Unwrap() error { return e.Cause }
func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}
func Wrap(kind Kind, code, message string, cause error) *Error {
	return &Error{Kind: kind, Code: code, Message: message, Cause: cause}
}

func From(err error) *Error {
	if err == nil {
		return nil
	}
	var ae *Error
	if errors.As(err, &ae) {
		return ae
	}
	return Wrap(Internal, "INTERNAL_ERROR", "An unexpected internal error occurred", err)
}

func (e *Error) Status() int {
	switch e.Kind {
	case InvalidRequest, Validation:
		return http.StatusBadRequest
	case Unauthorized:
		return http.StatusUnauthorized
	case Forbidden:
		return http.StatusForbidden
	case NotFound:
		return http.StatusNotFound
	case MethodNotAllowed:
		return http.StatusMethodNotAllowed
	case Conflict:
		return http.StatusConflict
	case PayloadTooLarge:
		return http.StatusRequestEntityTooLarge
	case UnsupportedMediaType:
		return http.StatusUnsupportedMediaType
	case RateLimited:
		return http.StatusTooManyRequests
	case Unavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func ValidationError(details ...FieldError) *Error {
	e := New(Validation, "VALIDATION_FAILED", "Request validation failed")
	e.Details = details
	return e
}
