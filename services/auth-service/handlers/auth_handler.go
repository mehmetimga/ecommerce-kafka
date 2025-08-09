package handlers

import (
	"net/http"
	"strings"

	"github.com/ecommerce/auth-service/services"
	"github.com/ecommerce/shared/types"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req types.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	response, err := h.authService.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, types.ErrorResponse("AUTH_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(response))
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req types.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		if strings.Contains(err.Error(), "already registered") {
			c.JSON(http.StatusConflict, types.ErrorResponse("DUPLICATE_ERROR", err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to register user"))
		return
	}

	c.JSON(http.StatusCreated, types.SuccessResponse(user))
}

func (h *AuthHandler) ValidateToken(c *gin.Context) {
	token := extractToken(c)
	if token == "" {
		c.JSON(http.StatusUnauthorized, types.ErrorResponse("AUTH_ERROR", "Token required"))
		return
	}

	claims, err := h.authService.ValidateToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, types.ErrorResponse("AUTH_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"valid":  true,
		"claims": claims,
	}))
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	token := extractToken(c)
	if token == "" {
		c.JSON(http.StatusUnauthorized, types.ErrorResponse("AUTH_ERROR", "Token required"))
		return
	}

	response, err := h.authService.RefreshToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, types.ErrorResponse("AUTH_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(response))
}

func (h *AuthHandler) Logout(c *gin.Context) {
	token := extractToken(c)
	if token == "" {
		c.JSON(http.StatusUnauthorized, types.ErrorResponse("AUTH_ERROR", "Token required"))
		return
	}

	claims, err := h.authService.ValidateToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, types.ErrorResponse("AUTH_ERROR", err.Error()))
		return
	}

	if err := h.authService.Logout(claims.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to logout"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message": "Logged out successfully",
	}))
}

func extractToken(c *gin.Context) string {
	bearerToken := c.GetHeader("Authorization")
	if len(strings.Split(bearerToken, " ")) == 2 {
		return strings.Split(bearerToken, " ")[1]
	}
	return ""
}