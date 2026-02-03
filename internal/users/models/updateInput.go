package models

import (
	"mime/multipart"
	"time"
)

type UpdateInput struct {
	Login       string                `json:"login" binding:"omitempty,min=3,max=30,alphanum"`
	Email       string                `json:"email" binding:"omitempty,email"`
	PhoneNumber string                `json:"phone_number" binding:"omitempty,max=25"`
	Name        string                `json:"name" binding:"omitempty,min=2,max=50"`
	Surname     string                `json:"surname" binding:"omitempty,min=2,max=50"`
	Description string                `json:"description" binding:"omitempty,max=500"`
	Birthdate   time.Time             `json:"birthdate"`
	Photo       *multipart.FileHeader `form:"photo"`
	City        string                `json:"city" binding:"omitempty,max=100"`
	Workplace   string                `json:"workplace" binding:"omitempty,max=200"`
}
