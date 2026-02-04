package models

import "time"

type Notification struct {
	ID             int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ProfileID      int       `gorm:"column:id_profile;not null" json:"profile_id"`
	Type           string    `gorm:"column:type;not null" json:"type"` // post_expiring, new_comment
	Message        string    `gorm:"column:message;not null" json:"message"`
	PostID         *int      `gorm:"column:post_id" json:"post_id,omitempty"`                 // Ссылка на пост
	CommentPreview *string   `gorm:"column:comment_preview" json:"comment_preview,omitempty"` // Предпросмотр комментария
	IsRead         bool      `gorm:"column:is_read;default:false" json:"is_read"`
	CreatedAt      time.Time `gorm:"column:created_at;not null" json:"created_at"`

	PostTitle string `gorm:"column:post_title;->" json:"post_title,omitempty"`
	PostLink  string `gorm:"column:post_link;->" json:"post_link,omitempty"`
}

func (Notification) TableName() string {
	return "Notification"
}