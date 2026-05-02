package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleError(c *gin.Context, err error) {
	var appErr *AppError

	if errors.As(err, &appErr) {
		c.JSON(appErr.Status, appErr)
		return
	}

	c.JSON(500, gin.H{
		"code":    "internal_error",
		"message": err.Error(),
	})
}

type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func ErrNotFound(entity string) *AppError {
	return &AppError{
		Code:    "not_found",
		Message: entity + " not found",
		Status:  http.StatusNotFound,
	}
}

func ErrForbidden() *AppError {
	return &AppError{
		Code:    "forbidden",
		Message: "forbidden",
		Status:  http.StatusForbidden,
	}
}

func ErrBadRequest(msg string) *AppError {
	return &AppError{
		Code:    "bad_request",
		Message: msg,
		Status:  http.StatusBadRequest,
	}
}

func ErrUnAuth() *AppError {
	return &AppError{
		Code:    "unauthorized",
		Message: "unauthorized",
		Status:  http.StatusUnauthorized,
	}
}

func ErrGeocodeAddressNotFound() *AppError {
	return &AppError{
		Code:    "geocode_not_found",
		Message: "адрес не найден",
		Status:  http.StatusBadRequest,
	}
}

func ErrGeocodeUnavailable() *AppError {
	return &AppError{
		Code:    "geocode_unavailable",
		Message: "геокодирование временно недоступно",
		Status:  http.StatusServiceUnavailable,
	}
}
