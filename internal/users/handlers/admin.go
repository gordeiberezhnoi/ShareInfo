package handlers

import (
	"log"
	"net/http"
	"strconv"

	"shareinfo/internal/posts/repository"
	userRepo "shareinfo/internal/users/repository"

	"github.com/gin-gonic/gin"
)


func GetAllUsers(repo *userRepo.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		if limit > 500 {
			limit = 500
		}

		users, err := repo.GetAllUsers(limit, offset)
		if err != nil {
			log.Println("[Admin] Error getting all users:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить пользователей"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"users":  users,
			"count":  len(users),
			"limit":  limit,
			"offset": offset,
		})
	}
}

func AdminDeleteUser(repo *userRepo.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID пользователя"})
			return
		}

		adminIDVal, _ := c.Get("user_id")
		adminID := adminIDVal.(int)

		user, err := repo.FindByID(userID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
			return
		}

		if userID == adminID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Нельзя удалить самого себя"})
			return
		}

		if err := repo.Delete(user); err != nil {
			log.Printf("[Admin] Error deleting user %d: %v", userID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить пользователя"})
			return
		}

		log.Printf("[Admin] User %d deleted user %d (%s)", adminID, userID, user.Login)
		c.JSON(http.StatusOK, gin.H{"message": "Пользователь удален"})
	}
}

func GetAllPosts(repo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		if limit > 500 {
			limit = 500
		}

		posts, err := repo.GetAllPostsForAdmin(limit, offset)
		if err != nil {
			log.Println("[Admin] Error getting all posts:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось получить посты"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"posts":  posts,
			"count":  len(posts),
			"limit":  limit,
			"offset": offset,
		})
	}
}

func AdminDeletePost(postRepo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		postID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID поста"})
			return
		}

		adminIDVal, _ := c.Get("user_id")
		adminID := adminIDVal.(int)

		post, err := postRepo.FindByID(postID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пост не найден"})
			return
		}

		repository.DeleteFile(post.Photo1Link)
		repository.DeleteFile(post.Photo2Link)
		repository.DeleteFile(post.Photo3Link)

		if err := postRepo.DeletePermanently(postID); err != nil {
			log.Printf("[Admin] Error deleting post %d: %v", postID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить пост"})
			return
		}

		log.Printf("[Admin] User %d deleted post %d", adminID, postID)
		c.JSON(http.StatusOK, gin.H{"message": "Пост удален"})
	}
}


func AdminDeleteComment(postRepo *repository.PostRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		commentID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID комментария"})
			return
		}

		adminIDVal, _ := c.Get("user_id")
		adminID := adminIDVal.(int)

		comment, err := postRepo.FindCommentByID(commentID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Комментарий не найден"})
			return
		}

		if err := postRepo.DeleteComment(comment); err != nil {
			log.Printf("[Admin] Error deleting comment %d: %v", commentID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить комментарий"})
			return
		}

		log.Printf("[Admin] User %d deleted comment %d", adminID, commentID)
		c.JSON(http.StatusOK, gin.H{"message": "Комментарий удален"})
	}
}
