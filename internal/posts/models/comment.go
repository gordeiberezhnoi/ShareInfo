package models

import "time"

type Comment struct {
	ID        int        `gorm:"column:id_comment;primaryKey;autoIncrement" json:"id"`
	PostID    int        `gorm:"column:id_post;not null" json:"post_id"`
	ProfileID *int       `gorm:"column:id_profile" json:"profile_id,omitempty"` 
	GuestName string     `gorm:"column:guest_name" json:"guest_name,omitempty"` 
	Content   string     `gorm:"column:content;size:500;not null" json:"content"`
	PhotoLink string     `gorm:"column:photo_link" json:"photo_link,omitempty"`
	CreatedAt time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	ExpiresAt *time.Time `gorm:"column:expires_at" json:"expires_at,omitempty"` 

	PostTitle     string `gorm:"->;column:post_title" json:"post_title,omitempty"`
	PostLink      string `gorm:"->;column:post_link" json:"post_link,omitempty"`
	PostIsPrivate bool   `gorm:"->;column:post_is_private" json:"post_is_private,omitempty"`
	PostUsername  string `gorm:"->;column:post_username" json:"post_username,omitempty"`

	AuthorName string `gorm:"->;column:author_name" json:"author_name,omitempty"`
}

func (Comment) TableName() string {
	return "Comment"
}


type CreateCommentInput struct {
	GuestName string `json:"guest_name"` 
	Content   string `json:"content" binding:"required"`
	Photo     string `json:"photo"` 
}