package middleware

import (
	"fmt"
	"net/http"
	"nextturn-backend/pkg/utils"

	"github.com/labstack/echo/v4"
)

func DecryptPayload(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		payload := c.FormValue("payload")
		if payload != "" {
			decrypted, err := utils.DecryptPayload(payload)
			if err != nil {
				return c.JSON(http.StatusBadRequest, map[string]string{
					"message": "Invalid encrypted payload",
				})
			}
			c.Set("decrypted_payload", decrypted) // store in context
		}
		return next(c)
	}
}

// RequestLogger logs method + path
func RequestLogger(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		fmt.Printf("[Request] %s %s\n", c.Request().Method, c.Request().URL.Path)
		return next(c)
	}
}
