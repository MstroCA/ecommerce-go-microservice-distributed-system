package apperrors

import (
	"errors"
	"fmt"
	"net/http"
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code int, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func NewWithDetail(code int, message, detail string, err error) *AppError {
	return &AppError{Code: code, Message: message, Detail: detail, Err: err}
}

func ErrNotFound(resource string) *AppError {
	return New(http.StatusNotFound, fmt.Sprintf("%s not found", resource), nil)
}

func ErrAlreadyExists(resource string) *AppError {
	return New(http.StatusConflict, fmt.Sprintf("%s already exists", resource), nil)
}

func ErrBadRequest(msg string) *AppError {
	return New(http.StatusBadRequest, msg, nil)
}

func ErrUnauthorized(msg string) *AppError {
	return New(http.StatusUnauthorized, msg, nil)
}

func ErrForbidden(msg string) *AppError {
	return New(http.StatusForbidden, msg, nil)
}

func ErrInternal(err error) *AppError {
	return New(http.StatusInternalServerError, "internal server error", err)
}

func ErrValidation(msg string) *AppError {
	return New(http.StatusUnprocessableEntity, msg, nil)
}

func IsNotFound(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr) && appErr.Code == http.StatusNotFound
}

func IsConflict(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr) && appErr.Code == http.StatusConflict
}

func IsUnauthorized(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr) && appErr.Code == http.StatusUnauthorized
}
