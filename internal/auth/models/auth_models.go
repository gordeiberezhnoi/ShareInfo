package models

// LoginRequest представляет данные для входа
type LoginRequest struct {
	Login    string `json:"login" binding:"required" example:"admin"`
	Password string `json:"password" binding:"required" example:"admin"`
}
