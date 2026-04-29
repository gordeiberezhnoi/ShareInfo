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

	// Поля для JOIN (не в БД, только для чтения)
	AuthorName string `gorm:"->;column:author_name" json:"author_name,omitempty"`
	Username   string `gorm:"->;column:username" json:"username,omitempty"`
}

func (Post) TableName() string {
	return "Post"
}

func (p *Post) GetArchiveDate() *time.Time {
	if p.LifePeriod == nil || p.DeletedAt != nil {
		return nil
	}

	archiveDate := p.CreatedAt.Add(time.Duration(*p.LifePeriod) * time.Hour)


	if archiveDate.Second() > 0 || archiveDate.Nanosecond() > 0 {
		archiveDate = archiveDate.Truncate(time.Minute).Add(time.Minute)
	}

	return &archiveDate
}

func (p *Post) GetArchiveDateFormatted() *string {
	archiveDate := p.GetArchiveDate()
	if archiveDate == nil {
		return nil
	}

	formatted := archiveDate.Format("2006-01-02T15:04:05")
	return &formatted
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

type PostResponse struct {
	Post
	ArchiveDate *string `json:"archive_date,omitempty"`
}

func (p *Post) ToResponse() PostResponse {
	return PostResponse{
		Post:        *p,
		ArchiveDate: p.GetArchiveDateFormatted(),
	}
}

func ToResponseList(posts []Post) []PostResponse {
	responses := make([]PostResponse, len(posts))
	for i, post := range posts {
		responses[i] = post.ToResponse()
	}
	return responses
}
