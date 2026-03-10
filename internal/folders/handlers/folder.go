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

		// Логирование для отладки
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

