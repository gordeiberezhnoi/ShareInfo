package handlers

import (
	"log"
	"net/http"
	"shareinfo/internal/notifications/hub"
	"shareinfo/internal/posts/models"
	"shareinfo/internal/posts/repository"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetComments(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")
		post, err := repo.FindByLink(link)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		comments, err := repo.GetCommentsByPostID(post.ID)
		if err != nil {
			log.Println("Ошибка получения комментариев:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить комментарии"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"comments": comments,
			"count":    len(comments),
		})
	}
}

func CreateComment(postRepo *repository.PostRepository, notificationRepo interface{}, notificationHub *hub.NotificationHub) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")
		content := c.PostForm("content")
		guestName := c.PostForm("guest_name")

		if content == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Содержимое комментария обязательно"})
			return
		}

		post, err := postRepo.FindByLink(link)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		comment := models.Comment{
			PostID:  post.ID,
			Content: content,
		}

		file, err := c.FormFile("file")
		if err == nil {
			filePath, err := repository.UploadFile(file, "comments")
			if err != nil {
				log.Printf("[CreateComment] Ошибка загрузки файла: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось загрузить файл"})
				return
			}
			comment.PhotoLink = filePath
		}

		if post.LifePeriod != nil && *post.LifePeriod > 0 {
			postExpiresAt := post.CreatedAt.Add(time.Duration(*post.LifePeriod) * time.Hour)
			comment.ExpiresAt = &postExpiresAt
		}
		userIDVal, exists := c.Get("user_id")
		var commentToken string
		var lifePeriod int
		var commenterID *int
		var commenterName string

		if exists {
			userID, ok := userIDVal.(int)
			if !ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
				return
			}
			comment.ProfileID = &userID
			commenterID = &userID
			commenter, err := postRepo.GetUserByID(userID)
			if err != nil {
				commenterName = "Пользователь" 
			} else {
				commenterName = commenter.Name
				if commenterName == "" {
					commenterName = commenter.Login
				}
			}
		} else {
			if guestName == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите имя"})
				return
			}

			comment.GuestName = guestName
			commenterName = guestName

			if post.LifePeriod != nil && *post.LifePeriod > 0 {

				elapsed := time.Since(post.CreatedAt).Hours()
				remaining := float64(*post.LifePeriod) - elapsed
				if remaining > 0 {
					lifePeriod = int(remaining) + 1
				} else {
					lifePeriod = 1
				}
			} else {
				lifePeriod = 24
			}
		}

		if err := postRepo.CreateComment(&comment); err != nil {
			log.Println("Ошибка создания комметария:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать комментарий"})
			return
		}

		if !exists {
			commentToken, err = postRepo.CreateCommentToken(comment.ID, lifePeriod)
			if err != nil {
				log.Println("Ошибка создания токена комметария:", err)
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":      "Комментарий создан, но токен не сгенерирован",
					"comment_id": comment.ID,
				})
				return
			}
		}

		if post.UserID != nil && (commenterID == nil || *commenterID != *post.UserID) {
			if notifRepo, ok := notificationRepo.(interface {
				CreateNewCommentNotification(postOwnerID, postID int, postTitle, commenterName, commentContent string) error
			}); ok {
				postTitle := post.Title
				if postTitle == "" {
					postTitle = "Без заголовка"
				}
				if err := notifRepo.CreateNewCommentNotification(*post.UserID, post.ID, postTitle, commenterName, content); err != nil {
					log.Printf("[CreateComment] Ошибка создания уведомления: %v", err)
				} else {
					notificationHub.Broadcast(*post.UserID, map[string]interface{}{
						"type":            "new_comment",
						"message":         commenterName + " оставил(а) комментарий к вашему посту",
						"post_id":         post.ID,
						"post_title":      postTitle,
						"commenter_name":  commenterName,
						"comment_preview": content,
					})
					log.Printf("[CreateComment] SSE увеодомление отправлено userID=%d", *post.UserID)
				}
			}
		}

		response := gin.H{
			"message": "Комментарий добавлен",
			"comment": comment,
		}

		if commentToken != "" {
			response["access_token"] = commentToken
			response["token_expires_in_hours"] = lifePeriod
			response["warning"] = "Сохраните токен! Он нужен для редактирования/удаления комментария"
		}

		c.JSON(http.StatusCreated, response)
	}
}

func UpdateComment(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		commentIDStr := c.Param("id")
		commentID, err := strconv.Atoi(commentIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID комментария"})
			return
		}

		
		content := c.PostForm("content")
		removeFile := c.PostForm("remove_file") 

		if content == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Содержимое комментария обязательно"})
			return
		}

		comment, err := repo.FindCommentByID(commentID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Комментарий не найден"})
			return
		}

		hasAccess := false

		userIDVal, exists := c.Get("user_id")
		if exists && comment.ProfileID != nil {
			userID, ok := userIDVal.(int)
			if ok && userID == *comment.ProfileID {
				hasAccess = true
			}
		}

		if !hasAccess {
			accessToken := c.GetHeader("X-Access-Token")
			if accessToken == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется токен доступа или авторизация"})
				return
			}

			valid, err := repo.VerifyCommentToken(comment.ID, accessToken)
			if err != nil {
				log.Println("Ошибка проверки токена:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки токена"})
				return
			}

			if !valid {
				c.JSON(http.StatusForbidden, gin.H{"error": "Неверный или истекший токен"})
				return
			}
			hasAccess = true
		}

		if !hasAccess {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен"})
			return
		}
		updates := map[string]interface{}{
			"content": content,
		}

		if removeFile == "true" {
			if comment.PhotoLink != "" {
				repository.DeleteFile(comment.PhotoLink)
			}
			updates["photo_link"] = ""
		} else {

			file, err := c.FormFile("file")
			if err == nil {
				if comment.PhotoLink != "" {
					repository.DeleteFile(comment.PhotoLink)
				}

				filePath, err := repository.UploadFile(file, "comments")
				if err != nil {
					log.Printf("[UpdateComment] Ошибка загрузки файла: %v", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось загрузить файл"})
					return
				}
				updates["photo_link"] = filePath
			}
		}

		if err := repo.UpdateCommentFields(comment.ID, updates); err != nil {
			log.Println("Ошибка обновления комментария:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось обновить комментарий"})
			return
		}

		comment.Content = content
		if photoLink, ok := updates["photo_link"].(string); ok {
			comment.PhotoLink = photoLink
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Комментарий обновлен",
			"comment": comment,
		})
	}
}

func DeleteComment(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		commentIDStr := c.Param("id")
		commentID, err := strconv.Atoi(commentIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID комментария"})
			return
		}

		comment, err := repo.FindCommentByID(commentID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Комментарий не найден"})
			return
		}

		post, err := repo.FindByID(comment.PostID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		hasAccess := false

		userIDVal, exists := c.Get("user_id")
		if exists && comment.ProfileID != nil {
			userID, ok := userIDVal.(int)
			if ok && userID == *comment.ProfileID {

				hasAccess = true
			}
		}

		if !hasAccess && exists {
			userID, ok := userIDVal.(int)
			if ok && post.UserID != nil && *post.UserID == userID {

				hasAccess = true
			}
		}

		if !hasAccess {
			accessToken := c.GetHeader("X-Access-Token")
			if accessToken == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется токен доступа или авторизация"})
				return
			}

			valid, err := repo.VerifyCommentToken(comment.ID, accessToken)
			if err != nil {
				log.Println("Ошибка проверки токена:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки токена"})
				return
			}

			if valid {
				hasAccess = true
			} else {
				validPostToken, err := repo.VerifyPostToken(post.ID, accessToken)
				if err != nil {
					log.Println("Ошибка проверки токена поста:", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки токена"})
					return
				}

				if validPostToken {
			
					hasAccess = true
				}
			}

			if !hasAccess {
				c.JSON(http.StatusForbidden, gin.H{"error": "Неверный или истекший токен"})
				return
			}
		}

		if !hasAccess {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен"})
			return
		}

		if err := repo.DeleteComment(comment); err != nil {
			log.Println("Ошибка удаления комментария:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить комментарий"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Комментарий удален"})
	}
}

func GetMyComments(repo *repository.PostRepository) gin.HandlerFunc {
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

		comments, err := repo.GetUserComments(userID, limit, offset)
		if err != nil {
			log.Println("Ошибка получения комментариев:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить комментарии"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"comments": comments,
			"count":    len(comments),
		})
	}
}
