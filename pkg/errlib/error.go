package errlib

import (
	"net/http"
)

// AppError представляет ошибку приложения с HTTP-кодом и структурированной информацией
type AppError struct {
	HttpStatusCode int    `json:"httpStatusCode"`
	Message        string `json:"message"`        // Текст ошибки для отображения клиенту
	DevMessage     string `json:"devMessage"`     // Внутренняя ошибка - Не для прод среды!
	Code           string `json:"code,omitempty"` // Код ошибки

	ValidationError []ValidationError `json:"validationErrors,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) SetMsg(msg string) {
	e.Message = msg
}

// devMsgFromErr для упрощения передачи ошибки в качестве не обязательного аргумента в фабричных методах
func devMsgFromErr(err ...error) string {
	if len(err) == 0 || err[0] == nil {
		return ""
	}

	return err[0].Error()
}

// ValidationError содержит детали ошибки валидации поля
type ValidationError struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Field   string   `json:"field"`
	Args    []string `json:"args"`
}

// Фабричные методы для создания ошибок

func NewBadRequestError(message string, err ...error) *AppError {
	if message == "" {
		message = "Некорректные данные запроса"
	}

	return &AppError{
		Code:           "BAD_REQUEST_ERROR",
		Message:        message,
		DevMessage:     devMsgFromErr(err...),
		HttpStatusCode: http.StatusBadRequest,
	}
}

func NewValidationError(details []ValidationError, err ...error) *AppError {
	return &AppError{
		Code:            "VALIDATION_ERROR",
		Message:         "Некорректные данные запроса",
		DevMessage:      devMsgFromErr(err...),
		HttpStatusCode:  http.StatusBadRequest,
		ValidationError: details,
	}
}

func NewNotFoundError(err ...error) *AppError {
	return &AppError{
		Code:           "NOT_FOUND",
		Message:        "Данные не найдены",
		DevMessage:     devMsgFromErr(err...),
		HttpStatusCode: http.StatusNotFound,
	}
}

func NewUnauthorizedError(err ...error) *AppError {
	return &AppError{
		Code:           "UNAUTHORIZED",
		Message:        "Требуется авторизация",
		DevMessage:     devMsgFromErr(err...),
		HttpStatusCode: http.StatusUnauthorized,
	}
}

func NewForbiddenError(err ...error) *AppError {
	return &AppError{
		Code:           "FORBIDDEN",
		Message:        "Доступ запрещен",
		DevMessage:     devMsgFromErr(err...),
		HttpStatusCode: http.StatusForbidden,
	}
}

func NewBusinessError(code, message string, err ...error) *AppError {
	return &AppError{
		Code:           code,
		Message:        message,
		DevMessage:     devMsgFromErr(err...),
		HttpStatusCode: http.StatusUnprocessableEntity,
	}
}

func NewInternalError(err error) *AppError {
	var devMsg string
	if err != nil {
		devMsg = err.Error()
	}

	return &AppError{
		Code:           "INTERNAL_ERROR",
		Message:        "Что-то пошло не так",
		DevMessage:     devMsg,
		HttpStatusCode: http.StatusInternalServerError,
	}
}
