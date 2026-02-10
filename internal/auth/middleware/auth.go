package middleware

import (
	"log"
	"net/http"
	"shareinfo/internal/auth/services"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(authService *services.AuthService) gin.HandlerFunc {

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		log.Println(authHeader)
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := authService.ParseToken(tokenStr)
		if err != nil || !token.Valid {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		
		claims, ok := token.Claims.(jwt.MapClaims)
        if !ok {
            c.AbortWithStatus(http.StatusUnauthorized)
            return 
        }
		
		userIDRaw := claims["user_id"]
		var userID int

		switch v := userIDRaw.(type) {
		case float64:
			userID = int(v)
		case string:
			id, err := strconv.Atoi(v)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Некорректный user_id в токене"})
				return
			}
			userID = id
		default:
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Некорректный тип user_id"})
			return
		}
		log.Println(userID)
		c.Set("user_id", userID)
		c.Next()
	}
}