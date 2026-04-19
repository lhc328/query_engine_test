package model

import "errors"

var (
	ErrEngineNotSupported = errors.New("engine not supported")
	ErrInvalidRequest     = errors.New("invalid request")
	ErrQueryFailed        = errors.New("query failed")
	ErrConnectionFailed   = errors.New("connection failed")
	ErrTimeout            = errors.New("query timeout")
)

// APIError 统一 API 错误
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewAPIError(code, message string) *APIError {
	return &APIError{
		Code:    code,
		Message: message,
	}
}
