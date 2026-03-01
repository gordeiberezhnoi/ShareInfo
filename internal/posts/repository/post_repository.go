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

func (r *PostRepository) CreateComment(comment *models.Comment) error {
	return r.db.Create(comment).Error
}

func (r *PostRepository) GetCommentsByPostID(postID int) ([]models.Comment, error) {
	var comments []models.Comment
	err := r.db.Table("\"Comment\"").
		Select("\"Comment\".*, \"Profile\".name as author_name").
		Joins("LEFT JOIN \"Profile\" ON \"Comment\".id_profile = \"Profile\".id").
		Where("\"Comment\".id_post = ?", postID).
		Order("\"Comment\".created_at ASC").
		Find(&comments).Error
	return comments, err
}

func (r *PostRepository) GetUserComments(userID int, limit, offset int) ([]models.Comment, error) {
	var comments []models.Comment
	err := r.db.Table("\"Comment\"").
		Select("\"Comment\".*, \"Post\".title as post_title, \"Post\".link as post_link, \"Post\".is_private as post_is_private, \"Profile\".login as post_username").
		Joins("INNER JOIN \"Post\" ON \"Comment\".id_post = \"Post\".id").
		Joins("LEFT JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Comment\".id_profile = ? AND \"Post\".deleted_at IS NULL", userID).
		Order("\"Comment\".created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&comments).Error
	return comments, err
}

func (r *PostRepository) FindCommentByID(id int) (*models.Comment, error) {
	var comment models.Comment
	err := r.db.Where("id_comment = ?", id).First(&comment).Error
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

func (r *PostRepository) UpdateComment(comment *models.Comment) error {
	return r.db.Save(comment).Error
}

func (r *PostRepository) UpdateCommentFields(commentID int, updates map[string]interface{}) error {
	return r.db.Model(&models.Comment{}).Where("id_comment = ?", commentID).Updates(updates).Error
}

func (r *PostRepository) DeleteComment(comment *models.Comment) error {
	return r.db.Delete(comment).Error
}

func (r *PostRepository) CreateCommentToken(commentID int, lifePeriod int) (string, error) {
	token, err := GenerateAccessToken()
	if err != nil {
		return "", err
	}

	tokenHash := HashToken(token)

	commentToken := models.CommentToken{
		CommentID:  commentID,
		TokenHash:  tokenHash,
		LifePeriod: lifePeriod,
	}

	if err := r.db.Create(&commentToken).Error; err != nil {
		return "", err
	}

	return token, nil
}

func (r *PostRepository) VerifyCommentToken(commentID int, token string) (bool, error) {
	tokenHash := HashToken(token)

	var commentToken models.CommentToken
	err := r.db.Where("id_comment = ? AND token_hash = ? AND deleted_at IS NULL", commentID, tokenHash).
		First(&commentToken).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}

	expiresAt := commentToken.CreatedAt.Add(time.Duration(commentToken.LifePeriod) * time.Hour)
	if time.Now().After(expiresAt) {
		return false, nil
	}

	return true, nil
}

func (r *PostRepository) GenerateUniqueLink() (string, error) {
	maxAttempts := 10
	for i := 0; i < maxAttempts; i++ {
		bytes := make([]byte, 8)
		if _, err := rand.Read(bytes); err != nil {
			return "", err
		}
		link := hex.EncodeToString(bytes)
		var count int64
		r.db.Model(&models.Post{}).Where("link = ?", link).Count(&count)
		if count == 0 {
			return link, nil
		}
	}
	return "", fmt.Errorf("не удалось сгенерировать уникальную ссылку")
}

func (r *PostRepository) CheckPostOwnership(postID int, userID int) (bool, error) {
	var post models.Post
	err := r.db.Where("id = ? AND id_user = ?", postID, userID).First(&post).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}


func (r *PostRepository) ArchiveExpiredPosts() (int64, error) {
	result := r.db.Exec(`
		UPDATE "Post" 
		SET deleted_at = NOW() 
		WHERE deleted_at IS NULL 
		  AND life_period IS NOT NULL
		  AND date_trunc('minute', created_at) + (life_period * INTERVAL '1 hour') + 
		      CASE 
		          WHEN EXTRACT(SECOND FROM created_at) > 0 THEN INTERVAL '1 minute'
		          ELSE INTERVAL '0 minute'
		      END <= NOW()
	`)

	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}

func (r *PostRepository) FindByLinkIncludingArchived(link string) (*models.Post, error) {
	var post models.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".*, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("LEFT JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Post\".link = ?", link).
		First(&post).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *PostRepository) GetUserArchivedPosts(userID, limit, offset int) ([]models.Post, error) {
	var posts []models.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".*, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("LEFT JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Post\".id_user = ? AND \"Post\".deleted_at IS NOT NULL", userID).
		Order("\"Post\".deleted_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error
	return posts, err
}

func (r *PostRepository) DeletePermanently(postID int) error {
	return r.db.Unscoped().Delete(&models.Post{}, postID).Error
}


func UploadFile(fileHeader *multipart.FileHeader, fileType string) (string, error) {

	const maxFileSize = 20 * 1024 * 1024 
	if fileHeader.Size > maxFileSize {
		return "", fmt.Errorf("файл слишком большой (максимум 20MB)")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExtensions := map[string]bool{

		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,

		".pdf":  true,
		".doc":  true,
		".docx": true,
		".xls":  true,
		".xlsx": true,
		".ppt":  true,
		".pptx": true,
		".txt":  true,

		".zip": true,
		".rar": true,
	}

	if !allowedExtensions[ext] {
		return "", fmt.Errorf("недопустимый тип файла (разрешены: изображения, документы, архивы)")
	}

	file, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		return "", err
	}

	mimeType := http.DetectContentType(buffer)

	allowedMimeTypes := map[string]bool{

		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,

		"application/pdf":    true,
		"application/msword": true,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
		"application/vnd.ms-excel": true,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         true,
		"application/vnd.ms-powerpoint":                                             true,
		"application/vnd.openxmlformats-officedocument.presentationml.presentation": true,
		"text/plain": true,

		"application/zip":              true,
		"application/x-rar-compressed": true,
		"application/x-zip-compressed": true,
		"application/octet-stream":     true, 
	}

	if !allowedMimeTypes[mimeType] {
		return "", fmt.Errorf("недопустимый MIME-тип файла: %s", mimeType)
	}

	file.Seek(0, 0)

	uploadDir := filepath.Join("./uploads", fileType)


	err = os.MkdirAll(uploadDir, os.ModePerm)
	if err != nil {
		return "", err
	}

	originalName := strings.TrimSuffix(fileHeader.Filename, ext)


	reg := regexp.MustCompile(`[^a-zA-Z0-9а-яА-ЯёЁ\-_]`)
	safeName := reg.ReplaceAllString(originalName, "_")

	if len(safeName) > 50 {
		runes := []rune(safeName)
		if len(runes) > 50 {
			safeName = string(runes[:50])
		}
	}

	randomBytes := make([]byte, 3) 
	rand.Read(randomBytes)
	shortHash := hex.EncodeToString(randomBytes)

	filename := fmt.Sprintf("%s_%s%s", safeName, shortHash, ext)
	localFilePath := filepath.Join(uploadDir, filename)

	outFile, err := os.Create(localFilePath)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, file)
	if err != nil {
		return "", err
	}

	dbPath := strings.ReplaceAll(localFilePath, "\\", "/")
	dbPath = strings.TrimPrefix(dbPath, "./")

	return dbPath, nil
}

func DeleteFile(filePath string) error {
	if filePath == "" {
		return nil
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil 
	}

	return os.Remove(filePath)
}

func GetFileType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	imageExts := []string{".jpg", ".jpeg", ".png", ".gif"}
	for _, imgExt := range imageExts {
		if ext == imgExt {
			return "image"
		}
	}

	docExts := []string{".pdf", ".doc", ".docx", ".txt"}
	for _, docExt := range docExts {
		if ext == docExt {
			return "document"
		}
	}

	tableExts := []string{".xls", ".xlsx"}
	for _, tableExt := range tableExts {
		if ext == tableExt {
			return "spreadsheet"
		}
	}

	presentationExts := []string{".ppt", ".pptx"}
	for _, presExt := range presentationExts {
		if ext == presExt {
			return "presentation"
		}
	}

	archiveExts := []string{".zip", ".rar"}
	for _, archExt := range archiveExts {
		if ext == archExt {
			return "archive"
		}
	}

	return "file"
}

func (r *PostRepository) GetAllPostsForAdmin(limit, offset int) ([]models.Post, error) {
	var posts []models.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".*, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("LEFT JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Post\".deleted_at IS NULL").
		Order("\"Post\".created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error
	return posts, err
}


func (r *PostRepository) GetPublicPostsByUsername(username string, limit, offset int) ([]models.Post, error) {
	var posts []models.Post

	log.Printf("[GetPublicPostsByUsername] Получение публичных постов профиля: %s", username)

	err := r.db.Table("\"Post\"").
		Select("\"Post\".*, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("INNER JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Profile\".login = ?", username).
		Where("\"Post\".is_private IS NOT TRUE"). // Изменено: более явная проверка
		Where("\"Post\".deleted_at IS NULL").
		Order("\"Post\".created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error

	log.Printf("[GetPublicPostsByUsername] Найдено %d posts", len(posts))
	for i, post := range posts {
		log.Printf("[GetPublicPostsByUsername] Post %d: ID=%d, Title=%s, IsPrivate=%v", i+1, post.ID, post.Title, post.IsPrivate)
	}

	return posts, err
}


func (r *PostRepository) GetAllPostsByUsername(username string, limit, offset int) ([]models.Post, error) {
	var posts []models.Post
	err := r.db.Table("\"Post\"").
		Select("\"Post\".*, \"Profile\".name as author_name, \"Profile\".login as username").
		Joins("INNER JOIN \"Profile\" ON \"Post\".id_user = \"Profile\".id").
		Where("\"Profile\".login = ? AND \"Post\".deleted_at IS NULL", username).
		Order("\"Post\".created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error
	return posts, err
}


func (r *PostRepository) GetUserByID(userID int) (*struct {
	Name  string
	Login string
}, error) {
	var user struct {
		Name  string
		Login string
	}
	err := r.db.Table("\"Profile\"").
		Select("name, login").
		Where("id = ?", userID).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
