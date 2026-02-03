package models

import "time"

type User struct {
	ID          int       `gorm:"column:id;primaryKey;not null" json:"id"`
	Login       string    `gorm:"column:login;not null" json:"login"`
	Password    string    `gorm:"column:hash_password;not null" json:"-"`
	PhoneNumber string    `gorm:"column:phone_number" json:"phone_number"`
	Email       string    `gorm:"column:email;not null;unique" json:"email"`
	Name        string    `gorm:"column:name;not null" json:"name"`
	Surname     string    `gorm:"column:surname;not null" json:"surname"`
	Description string    `gorm:"column:description" json:"description"`
	PhotoLink   string    `gorm:"column:photo_link" json:"photo_link"`
	Birthdate   time.Time `gorm:"column:birthdate" json:"birthdate"`
	City        string    `gorm:"column:city" json:"city"`
	Workplace   string    `gorm:"column:workplace" json:"workplace"`
	IsAdmin     bool      `gorm:"column:is_admin;default:false" json:"is_admin"`
	CreatedAt   time.Time `gorm:"column:created_at;not null" json:"created_at"`
}

func (User) TableName() string {
	return "Profile"
}
