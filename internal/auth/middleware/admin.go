package middleware

import (
	"log"
	"net/http"
	"shareinfo/internal/users/repository"

	"github.com/gin-gonic/gin"
)

func AdminMiddleware(userRepo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			log.Println("[AdminMiddleware] Ошибка: user_id не найден в контексте")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
			c.Abort()
			return
		}

		userID, ok := userIDVal.(int)
		if !ok {
			log.Println("[AdminMiddleware] Ошибка: Некорректный тип user_id")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
			c.Abort()
			return
		}
		user, err := userRepo.FindByID(userID)
		if err != nil {
			log.Printf("[AdminMiddleware] Ошибка: Пользователь %d не найден: %v", userID, err)
			c.JSON(http.StatusForbidden, gin.H{"error": "Пользователь не найден"})
			c.Abort()
			return
		}

		if !user.IsAdmin {
			log.Printf("[AdminMiddleware] Ошибка: Пользователь %d не администратор", userID)
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен. Требуются права администратора"})
			c.Abort()
			return
		}

		log.Printf("[AdminMiddleware] Успешно: Пользователю %d (админ) предоставлен доступ", userID)
		c.Next()
	}
}
