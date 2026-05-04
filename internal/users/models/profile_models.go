package models

type ErrorResponse struct {
	Error string `json:"error" example:"Ошибка"`
}

type UpdateProfileSwagger struct {
	Login       string `json:"login" example:"newusername"`
	Email       string `json:"email" example:"newemail@example.com"`
	PhoneNumber string `json:"phone_number" example:"+79991234567"`
	Name        string `json:"name" example:"Иван"`
	Surname     string `json:"surname" example:"Иванов"`
	Description string `json:"description" example:"Новое описание"`
	City        string `json:"city" example:"Санкт-Петербург"`
	Workplace   string `json:"workplace" example:"ООО Новая компания"`
	Birthdate   string `json:"birthdate" example:"2000-01-15"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required" example:"oldpassword123"`
	NewPassword string `json:"new_password" binding:"required,min=6" example:"newpassword123"`
}
