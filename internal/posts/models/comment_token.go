package models

import "time"

type CommentToken struct {
	ID         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CommentID  int        `gorm:"column:id_comment;not null" json:"comment_id"`
	TokenHash  string     `gorm:"column:token_hash;not null" json:"-"` 
	CreatedAt  time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	DeletedAt  *time.Time `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
	LifePeriod int        `gorm:"column:life_period;not null" json:"life_period"` 
}

func (CommentToken) TableName() string {
	return "Comment_token"
}