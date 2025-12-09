package auth

import (
	"net/http"
	"nextturn-backend/internal/config"
	"nextturn-backend/pkg/response"
	"nextturn-backend/pkg/utils"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	service AuthService
	cfg     config.Config
}

func NewAuthHandler(s AuthService, cfg config.Config) *AuthHandler {
	return &AuthHandler{s, cfg}
}

type RegisterDTO struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type LoginDTO struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(c echo.Context) error {
	req := new(RegisterDTO)

	if err := utils.ParseRequest(c, &req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request")
	}

	err := h.service.Register(req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		return response.Error(c, http.StatusBadRequest, err.Error())
	}

	user, _ := h.service.Login(req.Email, req.Password)
	access, _ := GenerateAccessToken(user.ID, user.Role, h.cfg)
	refresh, _ := GenerateRefreshToken(user.ID, h.cfg)

	return response.Success(c, "Registration Successful", map[string]interface{}{
		"access_token":  access,
		"refresh_token": refresh,
		"user":          user,
	})
}

func (h *AuthHandler) Login(c echo.Context) error {
	req := new(LoginDTO)

	if err := utils.ParseRequest(c, &req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request")
	}

	user, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		return response.Error(c, http.StatusUnauthorized, "invalid email/password")
	}

	access, _ := GenerateAccessToken(user.ID, user.Role, h.cfg)
	refresh, _ := GenerateRefreshToken(user.ID, h.cfg)

	return response.Success(c, "Login Successful", map[string]interface{}{
		"access_token":  access,
		"refresh_token": refresh,
		"user":          user,
	})
}

type RefreshDTO struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) RefreshToken(c echo.Context) error {
	req := new(RefreshDTO)
	if err := utils.ParseRequest(c, &req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request")
	}

	token, err := jwt.Parse(req.RefreshToken, func(t *jwt.Token) (interface{}, error) {
		return []byte(h.cfg.JWTSecret), nil
	})

	if err != nil || !token.Valid {
		return response.Error(c, http.StatusUnauthorized, "invalid refresh token")
	}

	claims := token.Claims.(jwt.MapClaims)
	userID := uint(claims["id"].(float64))

	// new access token
	access, _ := GenerateAccessToken(userID, "user", h.cfg)

	return response.Success(c, "Token refreshed", map[string]interface{}{
		"access_token": access,
	})
}
