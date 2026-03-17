package repository

import (
	"log"
	"shareinfo/internal/notifications/models"
	"time"

	"gorm.io/gorm"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}


func (r *NotificationRepository) Create(notification *models.Notification) error {
	return r.db.Create(notification).Error
}


func (r *NotificationRepository) GetUserNotifications(userID int, limit, offset int) ([]models.Notification, error) {
	var notifications []models.Notification

	err := r.db.Table("\"Notification\"").
		Select(`"Notification".id, 
				"Notification".id_profile, 
				"Notification".type, 
				"Notification".message, 
				"Notification".post_id, 
				"Notification".comment_preview, 
				"Notification".is_read, 
				"Notification".created_at,
				"Post".title as post_title, 
				"Post".link as post_link`).
		Joins("LEFT JOIN \"Post\" ON \"Notification\".post_id = \"Post\".id").
		Where("\"Notification\".id_profile = ?", userID).
		Order("\"Notification\".created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error

	return notifications, err
}


func (r *NotificationRepository) GetUnreadCount(userID int) (int64, error) {
	var count int64
	err := r.db.Model(&models.Notification{}).
		Where("id_profile = ? AND is_read = ?", userID, false).
		Count(&count).Error
	return count, err
}


func (r *NotificationRepository) MarkAsRead(notificationID int) error {
	return r.db.Model(&models.Notification{}).
		Where("id = ?", notificationID).
		Update("is_read", true).Error
}


func (r *NotificationRepository) MarkAllAsRead(userID int) error {
	return r.db.Model(&models.Notification{}).
		Where("id_profile = ? AND is_read = ?", userID, false).
		Update("is_read", true).Error
}


func (r *NotificationRepository) Delete(notificationID int) error {
	return r.db.Delete(&models.Notification{}, notificationID).Error
}


func (r *NotificationRepository) CreatePostExpiringNotification(userID, postID int, postTitle string, expiresAt time.Time) error {

	var existingNotification models.Notification
	err := r.db.Where("id_profile = ? AND post_id = ? AND type = ? AND is_read = ?",
		userID, postID, "post_expiring", false).
		First(&existingNotification).Error

	if err == nil {
		
		log.Printf("[CreatePostExpiringNotification] Уведомление уже существует для поста %d (user %d)", postID, userID)
		return nil
	}

	
	notification := &models.Notification{
		ProfileID: userID,
		Type:      "post_expiring",
		Message:   "Ваш пост \"" + postTitle + "\" скоро будет архивирован",
		PostID:    &postID,
		IsRead:    false,
		CreatedAt: time.Now(),
	}

	return r.Create(notification)
}


func (r *NotificationRepository) CreateNewCommentNotification(postOwnerID, postID int, postTitle, commenterName, commentContent string) error {
	
	preview := commentContent
	if len(preview) > 100 {
		
		runes := []rune(preview)
		if len(runes) > 100 {
			preview = string(runes[:100]) + "..."
		}
	}

	notification := &models.Notification{
		ProfileID:      postOwnerID,
		Type:           "new_comment",
		Message:        commenterName + " оставил(а) комментарий к вашему посту",
		PostID:         &postID,
		CommentPreview: &preview,
		IsRead:         false,
		CreatedAt:      time.Now(),
	}

	return r.Create(notification)
}


func (r *NotificationRepository) GetPostsExpiringIn(duration time.Duration) ([]struct {
	ID        int
	UserID    int
	Title     string
	ExpiresAt time.Time
}, error) {
	var posts []struct {
		ID        int
		UserID    int
		Title     string
		ExpiresAt time.Time
	}

	now := time.Now()
	shortPostsEnd := now.Add(30 * time.Minute) 
	longPostsEnd := now.Add(1 * time.Hour)     

	log.Printf("[GetPostsExpiringIn] Поиск постов, которые скоро истекут (срок жизни <= 2ч: 30min, срок жизни > 2ч: 1h)")

	err := r.db.Raw(`
		-- Короткие посты (life_period <= 2 часа) - уведомление за 30 минут
		SELECT 
			id,
			id_user as user_id,
			title,
			created_at + (life_period || ' hours')::INTERVAL as expires_at
		FROM "Post"
		WHERE deleted_at IS NULL 
			AND life_period IS NOT NULL
			AND life_period <= 2
			AND id_user IS NOT NULL
			AND created_at + (life_period || ' hours')::INTERVAL BETWEEN ? AND ?
		
		UNION
		
		-- Длинные посты (life_period > 2 часа) - уведомление за 1 час
		SELECT 
			id,
			id_user as user_id,
			title,
			created_at + (life_period || ' hours')::INTERVAL as expires_at
		FROM "Post"
		WHERE deleted_at IS NULL 
			AND life_period IS NOT NULL
			AND life_period > 2
			AND id_user IS NOT NULL
			AND created_at + (life_period || ' hours')::INTERVAL BETWEEN ? AND ?
	`, now, shortPostsEnd, now, longPostsEnd).Scan(&posts).Error

	if err != nil {
		log.Printf("[GetPostsExpiringIn] Ошибка: %v", err)
		return posts, err
	}

	log.Printf("[GetPostsExpiringIn] Найден %d постов всего", len(posts))
	for _, post := range posts {
		log.Printf("[GetPostsExpiringIn] Пост %d: %s, срок жизни %s",
			post.ID, post.Title, post.ExpiresAt.Format("2006-01-02 15:04:05"))
	}

	return posts, err
}

func (r *NotificationRepository) GetShortPostsExpiringIn(duration time.Duration) ([]struct {
	ID        int
	UserID    int
	Title     string
	ExpiresAt time.Time
}, error) {
	return r.GetPostsExpiringIn(duration)
}

func (r *NotificationRepository) CleanupOldNotifications() (int64, error) {
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	result := r.db.Where("created_at < ?", thirtyDaysAgo).Delete(&models.Notification{})

	if result.Error != nil {
		return 0, result.Error
	}

	if result.RowsAffected > 0 {
		log.Printf("[NotificationCleanup] Удалено %d старых уведомлений", result.RowsAffected)
	}

	return result.RowsAffected, nil
}