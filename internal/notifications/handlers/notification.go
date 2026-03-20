package handlers

import (
	"fmt"
	"log"
	"net/http"
	"shareinfo/internal/notifications/hub"
	"shareinfo/internal/notifications/repository"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetNotifications(repo *repository.NotificationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
			return
		}

		userID, ok := userIDVal.(int)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
			return
		}

		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		if limit > 100 {
			limit = 100
		}

		notifications, err := repo.GetUserNotifications(userID, limit, offset)
		if err != nil {
			log.Printf("[GetNotifications] Ошибка: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить уведомления"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"notifications": notifications,
			"count":         len(notifications),
		})
	}
}

func GetUnreadCount(repo *repository.NotificationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
			return
		}

		userID, ok := userIDVal.(int)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
			return
		}

		count, err := repo.GetUnreadCount(userID)
		if err != nil {
			log.Printf("[GetUnreadCount] Ошибка: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить количество"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"unread_count": count})
	}
}

func MarkAsRead(repo *repository.NotificationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
			return
		}

		notificationID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID уведомления"})
			return
		}

		if err := repo.MarkAsRead(notificationID); err != nil {
			log.Printf("[MarkAsRead] Ошибка: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось отметить уведомление"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Уведомление отмечено как прочитанное"})
	}
}

func MarkAllAsRead(repo *repository.NotificationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
			return
		}

		userID, ok := userIDVal.(int)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
			return
		}

		if err := repo.MarkAllAsRead(userID); err != nil {
			log.Printf("[MarkAllAsRead] Ошибка: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось отметить уведомления"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Все уведомления отмечены как прочитанные"})
	}
}

func DeleteNotification(repo *repository.NotificationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
			return
		}

		notificationID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID уведомления"})
			return
		}

		if err := repo.Delete(notificationID); err != nil {
			log.Printf("[DeleteNotification] Ошибка: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить уведомление"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Уведомление удалено"})
	}
}

func StreamNotifications(notificationHub *hub.NotificationHub, authService interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {

		tokenString := c.Query("token")
		if tokenString == "" {

			tokenString = c.GetHeader("Authorization")
			if tokenString != "" && len(tokenString) > 7 && tokenString[:7] == "Bearer " {
				tokenString = tokenString[7:]
			}
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Токен не предоставлен"})
			return
		}

		type AuthService interface {
			ValidateToken(tokenString string) (int, error)
		}

		authSvc, ok := authService.(AuthService)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка сервиса авторизации"})
			return
		}

		userID, err := authSvc.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверный токен"})
			return
		}

		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no") 

		client := &hub.Client{
			UserID: userID,
			Send:   make(chan []byte, 256),
		}

		notificationHub.Register(client)
		defer notificationHub.Unregister(client)

		log.Printf("[SSE] Клиент подключен: userID=%d", userID)

		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case message, ok := <-client.Send:
				if !ok {
					log.Printf("[SSE] Канал клиента закрыт: userID=%d", userID)
					return
				}

				c.Writer.Write([]byte(fmt.Sprintf("data: %s\n\n", message)))
				c.Writer.Flush()

			case <-ticker.C:

				c.Writer.Write([]byte(": heartbeat\n\n"))
				c.Writer.Flush()

			case <-c.Request.Context().Done():
				log.Printf("[SSE] Клиент отключен: userID=%d", userID)
				return
			}
		}
	}
}