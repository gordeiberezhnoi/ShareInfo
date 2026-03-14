package handlers

import (
	"log"
	"net/http"
	"shareinfo/internal/folders/models"
	"shareinfo/internal/folders/repository"
	postsModels "shareinfo/internal/posts/models"
	postsRepository "shareinfo/internal/posts/repository"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetFolders(repo *repository.FolderRepository) gin.HandlerFunc {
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

		folders, err := repo.GetUserFolders(userID)
		if err != nil {
			log.Println("Ошибка получения папок:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить папки"})
			return
		}

		log.Printf("GetFolders: userID=%d, число папок=%d", userID, len(folders))
		for i, folder := range folders {
			log.Printf("  Folder[%d]: ID=%d, Name=%s, Username=%s, IsPrivate=%v",
				i, folder.ID, folder.Name, folder.Username, folder.IsPrivate)
		}

		c.JSON(http.StatusOK, gin.H{
			"folders": folders,
			"count":   len(folders),
		})
	}
}

func CreateFolder(repo *repository.FolderRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input models.CreateFolderInput

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные"})
			return
		}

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

		isUnique, err := repo.IsFolderNameUnique(userID, input.Name, 0)
		if err != nil {
			log.Println("Ошибка проверка уникальности имени папки:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки имени"})
			return
		}

		if !isUnique {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Папка с таким именем уже существует"})
			return
		}

		folder := models.Folder{
			UserID:    userID,
			Name:      input.Name,
			IsPrivate: input.IsPrivate,
		}

		if err := repo.Create(&folder); err != nil {
			log.Println("Ошибка создания папки:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать папку"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Папка создана",
			"folder":  folder,
		})
	}
}

func GetFolderByUserAndName(folderRepo *repository.FolderRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")
		folderName := c.Param("folder_name")

		folder, err := folderRepo.FindByUserAndName(username, folderName)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Папка не найдена"})
			return
		}

		userIDVal, exists := c.Get("user_id")
		isOwner := false

		if exists {
			userID, ok := userIDVal.(int)
			if ok && userID == folder.UserID {
				isOwner = true
			}
		}

		if folder.IsPrivate && !isOwner {
			c.JSON(http.StatusForbidden, gin.H{"error": "Папка приватная"})
			return
		}

		var posts []postsModels.Post
		if isOwner {
			
			posts, err = folderRepo.GetFolderPosts(folder.ID)
		} else {
			
			posts, err = folderRepo.GetPublicFolderPosts(folder.ID)
		}

		if err != nil {
			log.Println("Ошибка получения постов в папке:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить посты"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"folder": folder,
			"posts":  posts,
			"count":  len(posts),
		})
	}
}

func GetPrivateFolderByName(folderRepo *repository.FolderRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		folderName := c.Param("folder_name")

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

		user, err := folderRepo.GetUserByID(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Пользователь не найден"})
			return
		}

		folder, err := folderRepo.FindByUserAndName(user.Username, folderName)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Папка не найдена"})
			return
		}

		if folder.UserID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен"})
			return
		}

		posts, err := folderRepo.GetFolderPosts(folder.ID)
		if err != nil {
			log.Println("Ошибка получения постов в папке:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить посты"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"folder": folder,
			"posts":  posts,
			"count":  len(posts),
		})
	}
}

func UpdateFolder(repo *repository.FolderRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		folderIDStr := c.Param("id")
		folderID, err := strconv.Atoi(folderIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID папки"})
			return
		}

		var input models.UpdateFolderInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные"})
			return
		}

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

		isOwner, err := repo.CheckFolderOwnership(folderID, userID)
		if err != nil {
			log.Println("Ошибка проверки доступа:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки доступа"})
			return
		}

		if !isOwner {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен"})
			return
		}

		folder, err := repo.FindByID(folderID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Папка не найдена"})
			return
		}

		// Если меняется имя, проверяем уникальность
		if input.Name != "" && input.Name != folder.Name {
			isUnique, err := repo.IsFolderNameUnique(userID, input.Name, folderID)
			if err != nil {
				log.Println("Ошибка проверка уникальности имени папки:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки имени"})
				return
			}

			if !isUnique {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Папка с таким именем уже существует"})
				return
			}

			folder.Name = input.Name
		}
		// Обновляем поля (безопасно)
		updates := make(map[string]interface{})
		if input.Name != "" {
			updates["name"] = input.Name
			folder.Name = input.Name
		}
		if input.IsPrivate != nil {
			updates["is_private"] = *input.IsPrivate
			folder.IsPrivate = *input.IsPrivate
		}

		if len(updates) > 0 {
			if err := repo.UpdateFields(folderID, updates); err != nil {
				log.Println("Ошибка обновления папки:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось обновить папку"})
				return
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Папка обновлена",
			"folder":  folder,
		})
	}
}

func DeleteFolder(repo *repository.FolderRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		folderIDStr := c.Param("id")
		folderID, err := strconv.Atoi(folderIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID папки"})
			return
		}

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

		isOwner, err := repo.CheckFolderOwnership(folderID, userID)
		if err != nil {
			log.Println("Ошибка проверки доступа:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки доступа"})
			return
		}

		if !isOwner {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен"})
			return
		}

		folder, err := repo.FindByID(folderID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Папка не найдена"})
			return
		}

		if err := repo.Delete(folder); err != nil {
			log.Println("Ошибка удаления папки:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить папку"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Папка удалена"})
	}
}

func AddPostToFolder(folderRepo *repository.FolderRepository, postRepo *postsRepository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		folderIDStr := c.Param("id")
		folderID, err := strconv.Atoi(folderIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID папки"})
			return
		}

		postIDStr := c.Param("post_id")
		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID поста"})
			return
		}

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

		isOwner, err := folderRepo.CheckFolderOwnership(folderID, userID)
		if err != nil || !isOwner {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ к папке запрещен"})
			return
		}

		inFolder, err := folderRepo.IsPostInFolder(folderID, postID)
		if err != nil {
			log.Println("Ошибка проверки наличия постов в папке:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки"})
			return
		}

		if inFolder {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Пост уже в папке"})
			return
		}

		if err := folderRepo.AddPostToFolder(folderID, postID); err != nil {
			log.Println("Ошибка добавления поста в папку:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось добавить пост"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Пост добавлен в папку"})
	}
}

func RemovePostFromFolder(repo *repository.FolderRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		folderIDStr := c.Param("id")
		folderID, err := strconv.Atoi(folderIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID папки"})
			return
		}

		postIDStr := c.Param("post_id")
		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID поста"})
			return
		}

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

		isOwner, err := repo.CheckFolderOwnership(folderID, userID)
		if err != nil || !isOwner {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен"})
			return
		}

		if err := repo.RemovePostFromFolder(folderID, postID); err != nil {
			log.Println("Ошибка удаления поста из папки:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось убрать пост"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Пост убран из папки"})
	}
}
