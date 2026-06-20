package domain

import "net/http"

type AppError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}
func NewNotFoundError(msg string) error {
	return &AppError{Code: http.StatusNotFound, Message: msg}
}
func NewBadRequestError(msg string) error {
	return &AppError{Code: http.StatusBadRequest, Message: msg}
}
func NewInternalServerError(msg string) error {
	return &AppError{Code: http.StatusInternalServerError, Message: msg}
}