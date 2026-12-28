// Package errors carries the one error type the API knows how to render.
// Services return it; the HTTP layer maps it to a status and a JSON body.
package errors

import (
	"errors"
	"fmt"
	"net/http"
)

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
	cause   error
}

func (e *Error) Error() string { return e.Message }

func (e *Error) Unwrap() error { return e.cause }

func New(status int, code, message string) *Error {
	return &Error{Code: code, Message: message, Status: status}
}

func BadRequest(code, message string) *Error {
	return New(http.StatusBadRequest, code, message)
}

func Unauthorized(code, message string) *Error {
	return New(http.StatusUnauthorized, code, message)
}

func Forbidden(code, message string) *Error {
	return New(http.StatusForbidden, code, message)
}

func NotFound(code, message string) *Error {
	return New(http.StatusNotFound, code, message)
}

func Conflict(code, message string) *Error {
	return New(http.StatusConflict, code, message)
}

func TooManyRequests(code, message string) *Error {
	return New(http.StatusTooManyRequests, code, message)
}

func BadGateway(code, message string) *Error {
	return New(http.StatusBadGateway, code, message)
}

// Internal wraps an infrastructure failure; the message stays generic because the
// cause is logged, never returned.
func Internal(err error) *Error {
	return &Error{
		Code:    "internal",
		Message: "Something went wrong on the server.",
		Status:  http.StatusInternalServerError,
		cause:   err,
	}
}

// Wrap attaches an underlying cause to a typed error without changing what the client
// sees.
func Wrap(err *Error, cause error) *Error {
	clone := *err
	clone.cause = cause
	return &clone
}

// From returns the typed error an err carries, or an Internal error wrapping it.
func From(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	if err == nil {
		return Internal(fmt.Errorf("nil error"))
	}
	return Internal(err)
}
