package utils

import (
	"encoding/json"
	"errors"

	"github.com/labstack/echo/v4"
)

type EncryptedPayload struct {
	Payload string `json:"payload" form:"payload"`
}

func ParseRequest(c echo.Context, target interface{}) error {

	// Step 1: Bind JSON or Form (auto-detects content type)
	if err := c.Bind(target); err != nil {
		return errors.New("invalid request format")
	}

	// Step 2: Check if payload exists
	// Create temp struct to read payload without overwriting target
	var ep EncryptedPayload
	if err := c.Bind(&ep); err == nil && ep.Payload != "" {

		// Step 3: Decrypt payload
		decryptedData, err := DecryptPayload(ep.Payload)
		if err != nil {
			return errors.New("invalid encrypted payload")
		}

		// Step 4: Apply decrypted JSON on top of target
		if err := json.Unmarshal([]byte(decryptedData), target); err != nil {
			return errors.New("cannot parse decrypted payload")
		}
	}

	return nil
}
