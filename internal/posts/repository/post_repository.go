package repository

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"shareinfo/internal/posts/models"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PostRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}



func (r *PostRepository) Create(post *models.Post) error {
	return r.db.Create(post).Error
}

func (r *PostRepository) Update(post *models.Post) error {
	return r.db.Save(post).Error
}

func (r *PostRepository) UpdateFields(postID int, updates map[string]interface{}) error {
	err := r.db.Model(&models.Post{}).Where("id = ?", postID).Updates(updates).Error
	if err != nil {
		log.Printf("[UpdateFields] Ошибка: %v", err)
	} else {
		log.Printf("[UpdateFields] Успешно")
	}
	return err
}

func (r *PostRepository) Delete(post *models.Post) error {
	now := time.Now()
	return r.db.Model(&models.Post{}).Where("id = ?", post.ID).Update("deleted_at", now).Error
}

func (r *PostRepository) FindByID(id int) (*models.Post, error) {
	var post models.Post
	err := r.db.Where("id = ? AND deleted_at IS NULL", id).First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *PostRepository) FindByLink(link string) (*models.Post, error) {
	var post models.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".*, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("LEFT JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Post\".link = ? AND \"Post\".deleted_at IS NULL", link).
		First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *PostRepository) FindByUsernameAndLink(username, link string) (*models.Post, error) {
	var post models.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".*, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("INNER JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Profile\".login = ? AND \"Post\".link = ? AND \"Post\".deleted_at IS NULL", username, link).
		First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *PostRepository) GetPublicPosts(limit, offset int) ([]models.Post, error) {
	var posts []models.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".*, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("LEFT JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Post\".is_private = ? AND \"Post\".deleted_at IS NULL", false).
		Order("\"Post\".created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error
	return posts, err
}

func (r *PostRepository) GetUserPosts(userID, limit, offset int) ([]models.Post, error) {
	var posts []models.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".*, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("LEFT JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Post\".id_user = ? AND \"Post\".deleted_at IS NULL", userID).
		Order("\"Post\".created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error
	return posts, err
}

func GenerateAccessToken() (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const tokenLength = 8

	bytes := make([]byte, tokenLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	for i := 0; i < tokenLength; i++ {
		bytes[i] = charset[int(bytes[i])%len(charset)]
	}

	return string(bytes), nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (r *PostRepository) CreatePostToken(postID int, lifePeriod int) (string, error) {
	token, err := GenerateAccessToken()
	if err != nil {
		return "", err
	}

	tokenHash := HashToken(token)

	postToken := models.PostToken{
		PostID:     postID,
		TokenHash:  tokenHash,
		LifePeriod: lifePeriod,
	}

	if err := r.db.Create(&postToken).Error; err != nil {
		return "", err
	}

	return token, nil
}

func (r *PostRepository) VerifyPostToken(postID int, token string) (bool, error) {
	tokenHash := HashToken(token)

	var postToken models.PostToken
	err := r.db.Where("id_post = ? AND token_hash = ? AND deleted_at IS NULL", postID, tokenHash).
		First(&postToken).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Printf("[VerifyPostToken] Токен не найден в базе данных")
			return false, nil
		}
		log.Printf("[VerifyPostToken] Ошибка базы данных: %v", err)
		return false, err
	}

	log.Printf("[VerifyPostToken] Найден токен: CreatedAt=%v, LifePeriod=%d hours", postToken.CreatedAt, postToken.LifePeriod)
	expiresAt := postToken.CreatedAt.Add(time.Duration(postToken.LifePeriod) * time.Hour)
	log.Printf("[VerifyPostToken] ExpiresAt=%v, Now=%v", expiresAt, time.Now())

	if time.Now().After(expiresAt) {
		log.Printf("[VerifyPostToken] Token истек")
		return false, nil
	}

	log.Printf("[VerifyPostToken] Token действителен")
	return true, nil
}

func (r *PostRepository) DeletePostToken(postID int) error {
	now := time.Now()
	return r.db.Model(&models.PostToken{}).
		Where("id_post = ?", postID).
		Update("deleted_at", now).Error
}

func (r *PostRepository) RegeneratePostToken(postID int, lifePeriod int) (string, error) {
	log.Printf("[RegeneratePostToken] START: postID=%d, lifePeriod=%d", postID, lifePeriod)

	if err := r.DeletePostToken(postID); err != nil {
		log.Printf("[RegeneratePostToken] Ошибка удаления старого токена: %v", err)
		return "", err
	}
	log.Printf("[RegeneratePostToken] Старый токен удален")

	newToken, err := r.CreatePostToken(postID, lifePeriod)
	if err != nil {
		log.Printf("[RegeneratePostToken] Ошибка создания нового токена: %v", err)
		return "", err
	}

	log.Printf("[RegeneratePostToken] Новый токен создан")
	return newToken, nil
}


