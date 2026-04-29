package models

type LoginRequest struct {
	Login    string `json:"login" binding:"required" example:"admin"`
	Password string `json:"password" binding:"required" example:"admin"`
}

// LoginResponse представляет ответ при успешном входе
type LoginResponse struct {
	Token       string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RedirectURL string `json:"redirect_url" example:"/"`
	Login       string `json:"login" example:"admin"`
	IsAdmin     bool   `json:"is_admin" example:"true"`
	ProfileID   int    `json:"profile_id" example:"1"`
	Message     string `json:"message" example:"Вход выполнен успешно"`
}

// RegisterResponse представляет ответ при успешной регистрации
type RegisterResponse struct {
	Token       string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RedirectURL string `json:"redirect_url" example:"/"`
	Login       string `json:"login" example:"testuser"`
	IsAdmin     bool   `json:"is_admin" example:"false"`
	ProfileID   int    `json:"profile_id" example:"2"`
	Message     string `json:"message" example:"Регистрация успешна"`
}

// ErrorResponse представляет ответ с ошибкой
type ErrorResponse struct {
	Error string `json:"error" example:"Неверный логин или пароль"`
}

// LogoutResponse представляет ответ при выходе
type LogoutResponse struct {
	Message     string `json:"message" example:"Выход выполнен успешно"`
	RedirectURL string `json:"redirect_url" example:"/"`
}