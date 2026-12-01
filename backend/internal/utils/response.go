package utils

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AppError struct {
	Code    int
	Message string
	Details any
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(code int, message string, details ...any) *AppError {
	var d any
	if len(details) > 0 {
		d = details[0]
	}
	return &AppError{
		Code:    code,
		Message: message,
		Details: d,
	}
}

type APIResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
	Error   *Error `json:"error,omitempty"`
}

type Error struct {
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func JSONSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, APIResponse{
		Success: true,
		Data:    data,
	})
}

func JSONSuccessWithMeta(c *gin.Context, status int, data any, meta any) {
	c.JSON(status, APIResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

func JSONError(c *gin.Context, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Code, APIResponse{
			Success: false,
			Error: &Error{
				Message: appErr.Message,
				Details: appErr.Details,
			},
		})
		return
	}

	c.JSON(http.StatusInternalServerError, APIResponse{
		Success: false,
		Error: &Error{
			Message: "internal server error",
		},
	})
}
