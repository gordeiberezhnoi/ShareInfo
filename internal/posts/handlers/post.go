package handlers

import (
	"fmt"
	"log"
	"net/http"
	"shareinfo/internal/posts/models"
	"shareinfo/internal/posts/repository"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CreatePost godoc
// @Summary      Создать пост
// @Description  Создать новый пост (авторизованный пользователь или гость). Гости могут создавать только приватные посты.
// @Description  Поддерживает загрузку до 3 файлов (изображения/документы, макс 10MB каждый)
// @Tags         posts
// @Accept       mpfd
// @Produce      json
// @Param        title        formData  string  true   "Заголовок поста"
// @Param        content      formData  string  true   "Содержимое поста"
// @Param        guest_name   formData  string  false  "Имя гостя (обязательно для неавторизованных)"
// @Param        is_private   formData  string  false  "Приватный пост (true/false, для гостей всегда true)"
// @Param        life_period  formData  string  false  "Срок жизни в часах (по умолчанию: 168 для гостей, NULL для авторизованных)"
// @Param        file1        formData  file    false  "Файл 1 (изображение/документ)"
// @Param        file2        formData  file    false  "Файл 2 (изображение/документ)"
// @Param        file3        formData  file    false  "Файл 3 (изображение/документ)"
// @Success      201          {object}  map[string]interface{}  "message, post_id, post_link, is_private, access_token, token_expires_in_hours, warning, username"
// @Failure      400          {object}  map[string]string
// @Failure      500          {object}  map[string]string
// @Security     BearerAuth
// @Router       /posts [post]
func CreatePost(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		title := c.PostForm("title")
		content := c.PostForm("content")
		guestName := c.PostForm("guest_name")
		isPrivateStr := c.PostForm("is_private")
		lifePeriodStr := c.PostForm("life_period")

		isPrivate := isPrivateStr == "true"

		var lifePeriodPtr *int
		if lifePeriodStr != "" {
			lifePeriod, err := strconv.Atoi(lifePeriodStr)
			if err == nil && lifePeriod > 0 {
				lifePeriodPtr = &lifePeriod
			}
		}

		link, err := repo.GenerateUniqueLink()
		if err != nil {
			log.Println("Ошибка генерации ссылки:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать пост"})
			return
		}

		post := models.Post{
			Title:      title,
			Content:    content,
			Link:       link,
			LifePeriod: lifePeriodPtr,
		}

		userIDVal, exists := c.Get("user_id")
		var accessToken string
		var lifePeriod int

		if exists {
			userID, ok := userIDVal.(int)
			if !ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
				return
			}
			post.UserID = &userID
			post.IsPrivate = isPrivate 

		} else {
			if guestName == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите имя"})
				return
			}
			post.GuestName = guestName
			post.IsPrivate = true 

			if lifePeriodPtr == nil {
				defaultLifePeriod := 168
				lifePeriodPtr = &defaultLifePeriod
				post.LifePeriod = lifePeriodPtr
			}
		}

		for i := 1; i <= 3; i++ {
			fieldName := fmt.Sprintf("file%d", i)
			fileHeader, err := c.FormFile(fieldName)

			if err != nil {
				continue
			}

			filePath, err := repository.UploadFile(fileHeader, "posts")
			if err != nil {
				log.Printf("Ошибка загрузки файла %d: %v", i, err)
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Файл %d: %s", i, err.Error())})
				return
			}

			switch i {
			case 1:
				post.Photo1Link = filePath
			case 2:
				post.Photo2Link = filePath
			case 3:
				post.Photo3Link = filePath
			}
		}

		if err := repo.Create(&post); err != nil {
			log.Println("Ошибка создания поста:", err)
			repository.DeleteFile(post.Photo1Link)
			repository.DeleteFile(post.Photo2Link)
			repository.DeleteFile(post.Photo3Link)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать пост"})
			return
		}

		var username string
		if exists && !post.IsPrivate {
			fullPost, err := repo.FindByLink(link)
			if err == nil && fullPost.Username != "" {
				username = fullPost.Username
			}
		}

		if post.IsPrivate {
			if !exists {
				lifePeriod = 168
				if lifePeriodPtr != nil && *lifePeriodPtr > 0 {
					lifePeriod = *lifePeriodPtr
				}
			} else {
				
				if lifePeriodPtr != nil && *lifePeriodPtr > 0 {
					lifePeriod = *lifePeriodPtr
				} else {
					lifePeriod = 8760 
				}
			}

			accessToken, err = repo.CreatePostToken(post.ID, lifePeriod)
			if err != nil {
				log.Println("Ошибка генерации токена:", err)
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":     "Пост создан, но токен не сгенерирован",
					"post_link": link,
				})
				return
			}
		}

		response := gin.H{
			"message":    "Пост успешно создан",
			"post_id":    post.ID,
			"post_link":  link,
			"is_private": post.IsPrivate,
		}

		if username != "" {
			response["username"] = username
		}

		if accessToken != "" {
			response["access_token"] = accessToken
			response["token_expires_in_hours"] = lifePeriod
			response["warning"] = "Сохраните токен! Он нужен для редактирования/удаления поста"
		}

		c.JSON(http.StatusCreated, response)
	}
}

func GetPublicPosts(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		if limit > 100 {
			limit = 100
		}

		posts, err := repo.GetPublicPosts(limit, offset)
		if err != nil {
			log.Println("Ошибка получения постов:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить посты"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"posts":  models.ToResponseList(posts),
			"count":  len(posts),
			"limit":  limit,
			"offset": offset,
		})
	}
}

func GetMyPosts(repo *repository.PostRepository) gin.HandlerFunc {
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

		posts, err := repo.GetUserPosts(userID, limit, offset)
		if err != nil {
			log.Println("Ошибка получения постов:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить посты"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"posts":  models.ToResponseList(posts),
			"count":  len(posts),
			"limit":  limit,
			"offset": offset,
		})
	}
}

func GetPostByLink(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")

		authHeader := c.GetHeader("Authorization")
		log.Printf("GetPostByLink: Authorization header = '%s'", authHeader)

		post, err := repo.FindByLink(link)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		isOwner := false
		userIDVal, exists := c.Get("user_id")

		log.Printf("GetPostByLink: link=%s, post.UserID=%v, userIDVal=%v, exists=%v",
			link, post.UserID, userIDVal, exists)

		if exists && post.UserID != nil {
			userID, ok := userIDVal.(int)
			log.Printf("GetPostByLink: userID=%d, ok=%v, *post.UserID=%d", userID, ok, *post.UserID)
			if ok && userID == *post.UserID {
				isOwner = true
			}
		}

		log.Printf("GetPostByLink: isOwner=%v", isOwner)

		c.JSON(http.StatusOK, gin.H{
			"post":     post.ToResponse(),
			"is_owner": isOwner,
		})
	}
}

func GetPostByUsernameAndLink(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")
		link := c.Param("link")

		post, err := repo.FindByUsernameAndLink(username, link)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		isOwner := false
		userIDVal, exists := c.Get("user_id")

		if exists && post.UserID != nil {
			userID, ok := userIDVal.(int)
			if ok && userID == *post.UserID {
				isOwner = true
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"post":     post.ToResponse(),
			"is_owner": isOwner,
		})
	}
}

func UpdatePost(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")

		post, err := repo.FindByLink(link)
		if err != nil {
			log.Printf("[UpdatePost] Ошибка: Пост не найден, link=%s, err=%v", link, err)
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}
		log.Printf("[UpdatePost] Пост найден: ID=%d, UserID=%v", post.ID, post.UserID)

		hasAccess := false

		userIDVal, exists := c.Get("user_id")
		log.Printf("[UpdatePost] Проверка авторизации: exists=%v, userIDVal=%v", exists, userIDVal)
		if exists && post.UserID != nil {
			userID, ok := userIDVal.(int)
			if ok && userID == *post.UserID {
				hasAccess = true
				log.Printf("[UpdatePost] Успешная авторизация по JWT: userID=%d", userID)
			}
		}

		if !hasAccess {
			accessToken := c.GetHeader("X-Access-Token")
			log.Printf("[UpdatePost] Проверка токена доступа: token=%s", accessToken)
			if accessToken == "" {
				log.Printf("[UpdatePost] Ошибка: нет токена доступа")
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется токен доступа или авторизация"})
				return
			}

			valid, err := repo.VerifyPostToken(post.ID, accessToken)
			if err != nil {
				log.Printf("[UpdatePost] Ошибка проверки токена, err=%v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки токена"})
				return
			}

			if !valid {
				log.Printf("[UpdatePost] Ошибка: Неверный или истекший токен")
				c.JSON(http.StatusForbidden, gin.H{"error": "Неверный или истекший токен"})
				return
			}
			hasAccess = true
			log.Printf("[UpdatePost] Доступ предоставлен по токену")
		}

		if !hasAccess {
			log.Printf("[UpdatePost] Ошибка: дсотуп запрещён")
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен"})
			return
		}

		title := c.PostForm("title")
		content := c.PostForm("content")
		isPrivateStr := c.PostForm("is_private")
		log.Printf("[UpdatePost] Form data: title=%s, content=%s, isPrivate=%s", title, content, isPrivateStr)

		if title != "" {
			post.Title = title
		}
		if content != "" {
			post.Content = content
		}
		if isPrivateStr != "" {
			isPrivate := isPrivateStr == "true"
			post.IsPrivate = isPrivate
		}

		deletedFiles := make(map[int]bool)
		for i := 1; i <= 3; i++ {
			deleteField := fmt.Sprintf("delete_file%d", i)
			if c.PostForm(deleteField) == "true" {
				var oldFilePath string
				switch i {
				case 1:
					oldFilePath = post.Photo1Link
					post.Photo1Link = ""
				case 2:
					oldFilePath = post.Photo2Link
					post.Photo2Link = ""
				case 3:
					oldFilePath = post.Photo3Link
					post.Photo3Link = ""
				}
				log.Printf("[UpdatePost] Удалён файл %d: %s", i, oldFilePath)
				repository.DeleteFile(oldFilePath)
				deletedFiles[i] = true
			}
		}

		for i := 1; i <= 3; i++ {
			fieldName := fmt.Sprintf("file%d", i)
			fileHeader, err := c.FormFile(fieldName)

			if err != nil {
				continue
			}

			if !deletedFiles[i] {
				var oldFilePath string
				switch i {
				case 1:
					oldFilePath = post.Photo1Link
				case 2:
					oldFilePath = post.Photo2Link
				case 3:
					oldFilePath = post.Photo3Link
				}
				if oldFilePath != "" {
					log.Printf("[UpdatePost] Удаление старого файла %d: %s", i, oldFilePath)
					repository.DeleteFile(oldFilePath)
				}
			}

			filePath, err := repository.UploadFile(fileHeader, "posts")
			if err != nil {
				log.Printf("[UpdatePost] Ошибка загрузки для файла %d: %v", i, err)
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Файл %d: %s", i, err.Error())})
				return
			}

			switch i {
			case 1:
				post.Photo1Link = filePath
			case 2:
				post.Photo2Link = filePath
			case 3:
				post.Photo3Link = filePath
			}
		}

		updates := map[string]interface{}{
			"title":       post.Title,
			"content":     post.Content,
			"is_private":  post.IsPrivate,
			"photo1_link": post.Photo1Link,
			"photo2_link": post.Photo2Link,
			"photo3_link": post.Photo3Link,
		}
		log.Printf("[UpdatePost] Обновлено: %+v", updates)

		if err := repo.UpdateFields(post.ID, updates); err != nil {
			log.Printf("[UpdatePost] Ошибка обновления базы данных: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось обновить пост"})
			return
		}

		log.Printf("[UpdatePost] Пост обновлен успешно, ID=%d", post.ID)
		c.JSON(http.StatusOK, gin.H{
			"message": "Пост обновлен",
			"post":    post,
		})
	}
}

func DeletePost(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")

		post, err := repo.FindByLink(link)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		hasAccess := false

		userIDVal, exists := c.Get("user_id")
		if exists && post.UserID != nil {
			userID, ok := userIDVal.(int)
			if ok && userID == *post.UserID {
				hasAccess = true
			}
		}

		if !hasAccess {
			accessToken := c.GetHeader("X-Access-Token")
			if accessToken == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется токен доступа или авторизация"})
				return
			}

			valid, err := repo.VerifyPostToken(post.ID, accessToken)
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

		if err := repo.DeletePermanently(post.ID); err != nil {
			log.Println("Ошибка удаления поста:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить пост"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Пост удален навсегда"})
	}
}

func VerifyPostToken(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")
		var input struct {
			AccessToken string `json:"access_token" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Токен не указан"})
			return
		}

		post, err := repo.FindByLink(link)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		valid, err := repo.VerifyPostToken(post.ID, input.AccessToken)
		if err != nil {
			log.Println("Ошибка проверки токена:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки токена"})
			return
		}

		if !valid {
			c.JSON(http.StatusForbidden, gin.H{
				"valid":   false,
				"message": "Токен неверный или истек",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"valid":   true,
			"message": "Токен действителен",
		})
	}
}

func ArchivePost(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")

		post, err := repo.FindByLink(link)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		hasAccess := false

		userIDVal, exists := c.Get("user_id")
		if exists && post.UserID != nil {
			userID, ok := userIDVal.(int)
			if ok && userID == *post.UserID {
				hasAccess = true
			}
		}

		if !hasAccess {
			accessToken := c.GetHeader("X-Access-Token")
			if accessToken == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется токен доступа или авторизация"})
				return
			}

			valid, err := repo.VerifyPostToken(post.ID, accessToken)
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

		if err := repo.Delete(post); err != nil {
			log.Println("Ошибка архивации поста:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось заархивировать пост"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Пост заархивирован"})
	}
}

func ActivatePost(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")
		var input struct {
			LifePeriod *int `json:"life_period"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные"})
			return
		}

		post, err := repo.FindByLinkIncludingArchived(link)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется авторизация"})
			return
		}

		userID, ok := userIDVal.(int)
		if !ok || post.UserID == nil || userID != *post.UserID {
			c.JSON(http.StatusForbidden, gin.H{"error": "Только владелец может активировать пост"})
			return
		}

		newLink, err := repo.GenerateUniqueLink()
		if err != nil {
			log.Println("Ошибка генерации новой ссылки:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сгенерировать ссылку"})
			return
		}

		now := time.Now()
		lifePeriodValue := 0
		if input.LifePeriod != nil {
			lifePeriodValue = *input.LifePeriod
		}
		log.Printf("[ActivatePost] Настоящее время: %v, Период жизни поста: %d hours", now, lifePeriodValue)

		updates := map[string]interface{}{
			"link":        newLink,
			"deleted_at":  nil,
			"created_at":  now,
			"life_period": input.LifePeriod,
		}

		if err := repo.UpdateFields(post.ID, updates); err != nil {
			log.Println("Ошибка активации поста:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось активировать пост"})
			return
		}

		post.Link = newLink
		post.DeletedAt = nil
		post.CreatedAt = now
		post.LifePeriod = input.LifePeriod

		archiveDate := post.GetArchiveDate()
		if archiveDate != nil {
			log.Printf("[ActivatePost] Вычисленная дата архивации: %v", *archiveDate)
		}

		var newToken string
		if post.IsPrivate && input.LifePeriod != nil {

			repo.DeletePostToken(post.ID)

			token, err := repo.CreatePostToken(post.ID, *input.LifePeriod)
			if err != nil {
				log.Println("Ошибка создания нового токена:", err)
			} else {
				newToken = token
			}
		}

		response := gin.H{
			"message":  "Пост активирован",
			"new_link": newLink,
		}

		if newToken != "" {
			response["new_token"] = newToken
		}

		c.JSON(http.StatusOK, response)
	}
}

func DeletePostPermanently(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")

		post, err := repo.FindByLinkIncludingArchived(link)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется авторизация"})
			return
		}

		userID, ok := userIDVal.(int)
		if !ok || post.UserID == nil || userID != *post.UserID {
			c.JSON(http.StatusForbidden, gin.H{"error": "Только владелец может удалить пост"})
			return
		}

		repository.DeleteFile(post.Photo1Link)
		repository.DeleteFile(post.Photo2Link)
		repository.DeleteFile(post.Photo3Link)

		if err := repo.DeletePermanently(post.ID); err != nil {
			log.Println("Ошибка удаления поста:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить пост"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Пост удален навсегда"})
	}
}

func GetMyArchivedPosts(repo *repository.PostRepository) gin.HandlerFunc {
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

		posts, err := repo.GetUserArchivedPosts(userID, limit, offset)
		if err != nil {
			log.Println("Ошибка получения архивированных постов:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить посты"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"posts":  models.ToResponseList(posts),
			"count":  len(posts),
			"limit":  limit,
			"offset": offset,
		})
	}
}

func RegeneratePostToken(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		link := c.Param("link")

		userIDVal, exists := c.Get("user_id")
		if !exists {
			log.Printf("[RegeneratePostToken] Ошибка авторизации")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Требуется авторизация"})
			return
		}

		userID, ok := userIDVal.(int)
		if !ok {
			log.Printf("[RegeneratePostToken] Некорректный тип user_id")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
			return
		}

		post, err := repo.FindByLink(link)
		if err != nil {
			log.Printf("[RegeneratePostToken] Ошибка: Пост не найден, link=%s", link)
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		if post.UserID == nil || *post.UserID != userID {
			log.Printf("[RegeneratePostToken] Ошибка: Пользователь %d не являетсявладельцем поста %d", userID, post.ID)
			c.JSON(http.StatusForbidden, gin.H{"error": "Только владелец может перегенерировать токен"})
			return
		}

		if !post.IsPrivate {
			log.Printf("[RegeneratePostToken] Ошибка: Пост %d является публичным", post.ID)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Публичный пост не имеет токена доступа"})
			return
		}

		lifePeriod := 720 
		if post.LifePeriod != nil {
			lifePeriod = *post.LifePeriod
		}

		newToken, err := repo.RegeneratePostToken(post.ID, lifePeriod)
		if err != nil {
			log.Printf("[RegeneratePostToken] Ошибка при регенерации токена: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось перегенерировать токен"})
			return
		}

		log.Printf("[RegeneratePostToken] Токен успешно регенерирован для поста %d", post.ID)
		c.JSON(http.StatusOK, gin.H{
			"message":                "Токен успешно перегенерирован",
			"new_token":              newToken,
			"token_expires_in_hours": lifePeriod,
			"warning":                "Сохраните новый токен! Старый токен больше не действителен",
		})
	}
}

func GetPublicPostsByUsername(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")

		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		if limit > 100 {
			limit = 100
		}

		posts, err := repo.GetPublicPostsByUsername(username, limit, offset)
		if err != nil {
			log.Println("Ошибка при получении публичных постов:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить посты"})
			return
		}

		var publicPosts []models.Post
		for _, post := range posts {
			if !post.IsPrivate {
				publicPosts = append(publicPosts, post)
			} 
		}

		responses := models.ToResponseList(publicPosts)
		c.JSON(http.StatusOK, gin.H{
			"posts": responses,
			"count": len(responses),
		})
	}
}

func GetAllPostsByUsername(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")

		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		if limit > 200 {
			limit = 200
		}

		posts, err := repo.GetAllPostsByUsername(username, limit, offset)
		if err != nil {
			log.Println("Ошибка при получении всех постов", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить посты"})
			return
		}

		responses := models.ToResponseList(posts)
		c.JSON(http.StatusOK, gin.H{
			"posts": responses,
			"count": len(responses),
		})
	}
}
