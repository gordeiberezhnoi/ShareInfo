package models

import "time"

type PostToken struct {
	ID         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	PostID     int        `gorm:"column:id_post;not null" json:"post_id"`
	TokenHash  string     `gorm:"column:token_hash;not null" json:"-"` 
	CreatedAt  time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	DeletedAt  *time.Time `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
	LifePeriod int        `gorm:"column:life_period;not null" json:"life_period"` 
}

func (PostToken) TableName() string {
	return "Post_token"
}
