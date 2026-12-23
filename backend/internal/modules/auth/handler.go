package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type authHandler struct {
	service AuthService
}

// NewAuthHandler creates a new authHandler backed by the provided AuthService.
func NewAuthHandler(service AuthService) *authHandler {
	return &authHandler{service: service}
}

// SignIn handles POST sign-in requests by validating the JSON body (SignInRequest),
// authenticating through the AuthService, and returning 200 with the session payload,
// 400 for invalid input, or 401 when authentication fails.
func (h *authHandler) SignIn(c *gin.Context) {
	var req SignInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Username and password are required",
			"error":   err.Error(),
		})
		return
	}

	res, err := h.service.SignIn(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": err.Error(),
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Signed in successfully",
		"data":    res,
	})
}

// Profile handles GET /me requests by extracting user_id from the Gin context and
// the Bearer token from the Authorization header, then delegating to AuthService.GetProfile.
// If profile retrieval fails, it falls back to returning 200 with user_id and role from context.
func (h *authHandler) Profile(c *gin.Context) {
	userId := c.GetString("user_id")
	authHeader := c.GetHeader("Authorization")
	parts := strings.Split(authHeader, " ")
	token := ""
	if len(parts) == 2 {
		token = parts[1]
	}

	profile, err := h.service.GetProfile(userId, token)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"user_id": userId,
				"role":    c.GetString("role"),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    profile,
	})
}

