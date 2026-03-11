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


