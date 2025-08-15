package middleware

import (
	"net/http"
	"strings"

	"b/internal/services"
	"b/internal/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(authService *services.AuthService) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            utils.ErrorResponse(c, http.StatusUnauthorized, "Authorization header required")
            c.Abort()
            return
        }

        bearerToken := strings.Split(authHeader, " ")
        if len(bearerToken) != 2 || bearerToken[0] != "Bearer" {
            utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid authorization header format")
            c.Abort()
            return
        }

        user, err := authService.ValidateToken(bearerToken[1])
        if err != nil {
            utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid token")
            c.Abort()
            return
        }

        c.Set("user", user)
        c.Next()
    }
}
