package httpx

import (
	"errors"
	"net/http"
	"strings"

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
		"message": "Ошибка сервера. Попробуйте повторить позже.",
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

var notFoundLabels = map[string]string{
	"club":         "Клуб не найден",
	"branch":       "Филиал не найден",
	"tournament":   "Турнир не найден",
	"announcement": "Объявление не найдено",
	"application":  "Заявка не найдена",
	"sponsor":      "Спонсор не найден",
	"invitation":   "Приглашение не найдено",
	"user":         "Пользователь не найден",
	"notification": "Уведомление не найдено",
	"bracket":      "Сетка не найдена",
}

func ErrNotFound(entity string) *AppError {
	msg, ok := notFoundLabels[entity]
	if !ok {
		msg = "Запрошенные данные не найдены"
	}
	return &AppError{
		Code:    "not_found",
		Message: msg,
		Status:  http.StatusNotFound,
	}
}

func ErrForbidden() *AppError {
	return &AppError{
		Code:    "forbidden",
		Message: "Недостаточно прав для выполнения этого действия",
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
		Message: "Требуется авторизация",
		Status:  http.StatusUnauthorized,
	}
}

func ErrGeocodeAddressNotFound() *AppError {
	return &AppError{
		Code:    "geocode_not_found",
		Message: "Адрес не найден",
		Status:  http.StatusBadRequest,
	}
}

func ErrGeocodeUnavailable() *AppError {
	return &AppError{
		Code:    "geocode_unavailable",
		Message: "Геокодирование временно недоступно",
		Status:  http.StatusServiceUnavailable,
	}
}

func LocalizeBindError(err error) string {
	if err == nil {
		return "Проверьте заполнение полей формы."
	}
	msg := err.Error()
	lower := strings.ToLower(msg)

	if strings.Contains(lower, "invalid character") ||
		strings.Contains(lower, "unexpected end of json") ||
		strings.Contains(lower, "cannot unmarshal") {
		return "Некорректный формат данных."
	}
	if strings.Contains(msg, "failed on the 'required' tag") {
		return "Заполните все обязательные поля."
	}
	if strings.Contains(msg, "failed on the 'email' tag") {
		return "Укажите корректный email."
	}
	if strings.Contains(msg, "failed on the 'min' tag") {
		return "Значение слишком короткое."
	}
	if strings.Contains(msg, "failed on the 'max' tag") {
		return "Значение слишком длинное."
	}
	if strings.Contains(msg, "failed on the 'gte' tag") ||
		strings.Contains(msg, "failed on the 'gt' tag") {
		return "Значение должно быть больше или равно нулю."
	}
	if strings.Contains(msg, "Field validation for") {
		return "Проверьте заполнение полей формы."
	}

	return "Проверьте заполнение полей формы."
}
