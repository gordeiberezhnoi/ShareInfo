package middleware

import (
	"log"
	"shareinfo/internal/auth/services"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func OptionalAuthMiddleware(authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		log.Println("OptionalAuthMiddleware: authHeader =", authHeader)

		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			tokenPreview := tokenString
			if len(tokenString) > 20 {
				tokenPreview = tokenString[:20] + "..."
			}
			log.Println("OptionalAuthMiddleware: tokenString =", tokenPreview)

			token, err := authService.ParseToken(tokenString)
			if err != nil {
				log.Println("OptionalAuthMiddleware: ParseToken error:", err)
			} else if token.Valid {
				log.Println("OptionalAuthMiddleware: token is valid")
				// Токен валидный - извлекаем user_id
				if claims, ok := token.Claims.(jwt.MapClaims); ok {
					log.Println("OptionalAuthMiddleware: claims =", claims)
					if userID, ok := claims["user_id"].(float64); ok {
						log.Println("OptionalAuthMiddleware: установка user_id =", int(userID))
						c.Set("user_id", int(userID))
					} else {
						log.Println("OptionalAuthMiddleware: user_id не найден в claims or неправильного типа")
					}
				} else {
					log.Println("OptionalAuthMiddleware: Некорректный тип claims")
				}
			} else {
				log.Println("OptionalAuthMiddleware: токен недействителен")
			}
		} else {
			log.Println("OptionalAuthMiddleware: токен не найден")
		}

		c.Next()
	}
}
