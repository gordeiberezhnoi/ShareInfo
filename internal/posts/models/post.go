package models

import "time"

type Post struct {
	ID         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID     *int       `gorm:"column:id_user" json:"user_id,omitempty"`
	ProfileID  *int       `gorm:"column:id_user" json:"profile_id,omitempty"` // Алиас для user_id (для совместимости с frontend)
	GuestName  string     `gorm:"column:guest_name" json:"guest_name,omitempty"`
	Title      string     `gorm:"column:title;size:200" json:"title,omitempty"`
	Photo1Link string     `gorm:"column:photo1_link" json:"photo1_link,omitempty"`
	Photo2Link string     `gorm:"column:photo2_link" json:"photo2_link,omitempty"`
	Photo3Link string     `gorm:"column:photo3_link" json:"photo3_link,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	DeletedAt  *time.Time `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
	LifePeriod *int       `gorm:"column:life_period" json:"life_period,omitempty"`
	Content    string     `gorm:"column:content;size:3000" json:"content"`
	Link       string     `gorm:"column:link;not null;unique" json:"link"`
	IsPrivate  bool       `gorm:"column:is_private;not null" json:"is_private"`


}

func (Post) TableName() string {
	return "Post"
}

type CreatePostInput struct {
	GuestName  string   `json:"guest_name"`
	Title      string   `json:"title"`
	Content    string   `json:"content" binding:"required"`
	IsPrivate  bool     `json:"is_private"`
	LifePeriod *int     `json:"life_period"`
	Photos     []string `json:"photos"`
}

type UpdatePostInput struct {
	Title     string `json:"title"`
	Content   string `json:"content"`
	IsPrivate *bool  `json:"is_private"`
}