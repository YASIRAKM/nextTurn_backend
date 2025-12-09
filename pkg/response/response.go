package response

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

// Success returns success JSON response
func Success(c echo.Context, message string, data interface{}) error {
	res := Response{
		Success: true,
		Message: message,
		Data:    data,
	}
	return c.JSON(http.StatusOK, res)
}

// Error returns error JSON response
func Error(c echo.Context, status int, err interface{}) error {
	res := Response{
		Success: false,
		Message: "error",
		Error:   err,
	}
	return c.JSON(status, res)
}

// Created returns 201 created response
func Created(c echo.Context, message string, data interface{}) error {
	res := Response{
		Success: true,
		Message: message,
		Data:    data,
	}
	return c.JSON(http.StatusCreated, res)
}
