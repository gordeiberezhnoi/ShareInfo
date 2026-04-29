package handlers

import (
	"log"
	"net/http"
	"shareinfo/internal/auth/services"
	"shareinfo/internal/users/models"
	"shareinfo/internal/users/repository"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// RegisterUser godoc
// @Summary      Регистрация нового пользователя
// @Description  Создание нового аккаунта пользователя
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input  body      models.RegisterInput  true  "Данные для регистрации"
// @Success      200    {object}  models.RegisterResponse
// @Failure      400    {object}  models.ErrorResponse
// @Failure      500    {object}  models.ErrorResponse
// @Router       /auth/register [post]
func RegisterUser(repo *repository.UserRepository, authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input models.RegisterInput
		var user models.User

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные"})
			return
		}

		if exists, err := repo.ExistsByLogin(input.Login); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке логина"})
			return
		} else if exists {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Логин уже существует"})
			return
		}

		if exists, err := repo.ExistsByEmail(input.Email); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке email"})
			return
		} else if exists {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email уже существует"})
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Println("Ошибка хэширования пароля:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при создании пользователя"})
			return
		}

		user.Login = input.Login
		user.Email = input.Email
		user.Password = string(hashedPassword)
		user.Name = input.Name
		user.Surname = input.Surname

		if err := repo.Create(&user); err != nil {
			log.Println("Ошибка создания пользователя:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать пользователя"})
			return
		}

		// Генерация токена
		tokenString, err := authService.GenerateToken(&user)
		if err != nil {
			log.Println("Ошибка генерации токена:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать токен"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"token":        tokenString,
			"redirect_url": "/",
			"login":        user.Login,
			"is_admin":     user.IsAdmin,
			"profile_id":   user.ID,
			"message":      "Регистрация успешна",
		})
	}
}

// Login godoc
// @Summary      Вход в систему
// @Description  Аутентификация пользователя по логину/email/телефону и паролю
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credentials  body      models.LoginRequest  true  "Логин и пароль"
// @Success      200          {object}  models.LoginResponse
// @Failure      400          {object}  models.ErrorResponse
// @Failure      401          {object}  models.ErrorResponse
// @Router       /auth/login [post]
func Login(repo *repository.UserRepository, authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var loginData struct {
			Login    string `json:"login" binding:"required"`
			Password string `json:"password" binding:"required"`
		}

		if err := c.ShouldBindJSON(&loginData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Логин и пароль обязательны"})
			return
		}

		user, err := repo.FindByCredentials(loginData.Login)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверный логин или пароль"})
			return
		}

		if !repository.CheckPassword(loginData.Password, user.Password) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Неверный логин или пароль"})
			return
		}

		tokenString, err := authService.GenerateToken(user)
		if err != nil {
			log.Println("Ошибка генерации токена:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось создать токен"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"token":        tokenString,
			"redirect_url": "/",
			"login":        user.Login,
			"is_admin":     user.IsAdmin,
			"profile_id":   user.ID,
			"message":      "Вход выполнен успешно",
		})
	}
}

// Logout godoc
// @Summary      Выход из системы
// @Description  Завершение сессии пользователя
// @Tags         auth
// @Produce      json
// @Success      200  {object}  models.LogoutResponse
// @Router       /auth/logout [post]
func Logout() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message":      "Выход выполнен успешно",
			"redirect_url": "/",
		})
	}
}