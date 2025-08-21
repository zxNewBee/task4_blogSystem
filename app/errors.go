package app

import (
	"errors"

	"gorm.io/gorm"
)

type AppError struct {
	StatusCode int
	Message    string
	Err        error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func NewBadRequest(message string) *AppError {
	return &AppError{StatusCode: 400, Message: message}
}

func NewUnauthorized(message string) *AppError {
	return &AppError{StatusCode: 401, Message: message}
}

func NewForbidden(message string) *AppError {
	return &AppError{StatusCode: 403, Message: message}
}

func NewNotFound(message string) *AppError {
	return &AppError{StatusCode: 404, Message: message}
}

func NewInternal(message string, err error) *AppError {
	return &AppError{StatusCode: 500, Message: message, Err: err}
}

func FromError(err error) *AppError {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return NewNotFound("资源不存在")
	}
	return NewInternal("服务器内部错误", err)
}
