package handlers

import (
	"fmt"
	"log"
	"net/http"
	postRepository "shareinfo/internal/posts/repository"
	"shareinfo/internal/users/models"
	"shareinfo/internal/users/repository"
	"time"

	"github.com/gin-gonic/gin"
)

// GetProfile godoc
// @Summary      Получить профиль пользователя
// @Description  Получить свой профиль (без username) или публичный профиль другого пользователя (с username)
// @Tags         profile
// @Produce      json
// @Param        username  path      string  false  "Логин пользователя (для публичного профиля)"
// @Success      200       {object}  models.User
// @Failure      400       {object}  models.ErrorResponse
// @Failure      403       {object}  models.ErrorResponse  "Доступ к профилю админа запрещен"
// @Failure      404       {object}  models.ErrorResponse
// @Security     BearerAuth
// @Router       /profile [get]
// @Router       /users/{username} [get]
func GetProfile(repo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		usernameParam := c.Param("username")

		if exists && usernameParam == "" {
			userID, ok := userIDVal.(int)
			if !ok {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
				return
			}

			profile, err := repo.FindByID(userID)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
				return
			}
			c.JSON(http.StatusOK, profile)
			return
		}

		if usernameParam == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Логин не указан"})
			return
		}

		if usernameParam == "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен"})
			return
		}

		profile, err := repo.FindByCredentials(usernameParam)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
			return
		}

		log.Printf("[GetProfile] Найден профиль: login=%s, email='%s', phone='%s'",
			profile.Login, profile.Email, profile.PhoneNumber)

		isAdmin := false
		log.Printf("[GetProfile] Проверка статуса админа: exists=%v", exists)
		if exists {
			userID, ok := userIDVal.(int)
			log.Printf("[GetProfile] userID=%v, ok=%v", userID, ok)
			if ok {
				currentUser, err := repo.FindByID(userID)
				if err != nil {
					log.Printf("[GetProfile] Ошибка при поиске текущего пользователя: %v", err)
				} else {
					log.Printf("[GetProfile] Текущий пользователь: id=%d, login=%s, is_admin=%v",
						currentUser.ID, currentUser.Login, currentUser.IsAdmin)
					if currentUser.IsAdmin {
						isAdmin = true
						log.Printf("[GetProfile] Админ %d просмотривает профиль пользователя %s", userID, usernameParam)
					}
				}
			}
		}

		if !isAdmin {
			log.Printf("[GetProfile] Не админ просматривает профиль пользователя %s ", usernameParam)
			profile.Email = ""
			profile.PhoneNumber = ""
		} else {
			log.Printf("[GetProfile] просмотривает профиль пользователя %s, показываются данные (email: %s, phone: %s)",
				usernameParam, profile.Email, profile.PhoneNumber)
		}

		log.Printf("[GetProfile] Отправка ответа: login=%s, email='%s', phone='%s', is_admin=%v",
			profile.Login, profile.Email, profile.PhoneNumber, isAdmin)
		c.JSON(http.StatusOK, profile)
	}
}

// UpdateProfile godoc
// @Summary      Обновить профиль
// @Description  Обновить данные своего профиля (поддерживает JSON и multipart/form-data)
// @Tags         profile
// @Accept       json
// @Accept       mpfd
// @Produce      json
// @Param        profile  body      models.UpdateProfileSwagger  false  "Данные профиля (JSON)"
// @Success      200      {object}  map[string]interface{}  "message, profile"
// @Failure      400      {object}  models.ErrorResponse
// @Failure      401      {object}  models.ErrorResponse
// @Failure      500      {object}  models.ErrorResponse
// @Security     BearerAuth
// @Router       /profile [put]
func UpdateProfile(repo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
			return
		}

		userID, ok := userIDVal.(int)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
			return
		}

		profile, err := repo.FindByID(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Пользователь не найден"})
			return
		}

		contentType := c.GetHeader("Content-Type")
		log.Printf("[UpdateProfile] Content-Type: %s", contentType)
		log.Printf("[UpdateProfile] Request method: %s", c.Request.Method)

		err = c.Request.ParseMultipartForm(10 << 20) 
		if err == nil {

			name := c.PostForm("name")
			surname := c.PostForm("surname")
			email := c.PostForm("email")
			phoneNumber := c.PostForm("phone_number")
			birthdateStr := c.PostForm("birthdate")

			log.Printf("[UpdateProfile] Form data: name=%s, surname=%s, email=%s, phone=%s, birthdate=%s",
				name, surname, email, phoneNumber, birthdateStr)

			if name != "" {
				profile.Name = name
			}

			if surname != "" {
				profile.Surname = surname
			}

			if email != "" && email != profile.Email {
				if exists, err := repo.ExistsByEmail(email); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке email"})
					return
				} else if exists {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Email уже существует"})
					return
				}
				profile.Email = email
			}

			if phoneNumber != "" && phoneNumber != profile.PhoneNumber {
				if exists, err := repo.ExistsByPhone(phoneNumber); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке телефона"})
					return
				} else if exists {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Номер телефона уже существует"})
					return
				}
				profile.PhoneNumber = phoneNumber
			}

			if birthdateStr != "" {
				birthdate, err := time.Parse("2006-01-02", birthdateStr)
				if err != nil {
					log.Printf("[UpdateProfile] Ошибка преобразования birthdate: %v", err)
				} else {
					profile.Birthdate = birthdate
				}
			}

			file, header, err := c.Request.FormFile("photo")
			if err == nil && file != nil {
				defer file.Close()
				log.Printf("[UpdateProfile] Загрузка фото: %s", header.Filename)

				photoLink, err := postRepository.UploadFile(header, "avatars")
				if err != nil {
					log.Printf("[UpdateProfile] Ошибка загрузки фото: %v", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Не удалось загрузить фото: %s", err.Error())})
					return
				}
				profile.PhotoLink = photoLink
				log.Printf("[UpdateProfile] Фото загружено: %s", photoLink)
			} else if err != nil && err != http.ErrMissingFile {
				log.Printf("[UpdateProfile] Ошибка получения фала фото: %v", err)
			}

		} else {

			log.Printf("[UpdateProfile] Ошибка парсинга через multipart: %v, попытка через JSON", err)

			var input models.UpdateInput
			if err := c.ShouldBindJSON(&input); err != nil {
				log.Printf("[UpdateProfile] Ошибка биндинга JSON: %v", err)
				c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные"})
				return
			}

			log.Printf("[UpdateProfile] JSON data: login='%s', name='%s', email='%s', phone='%s'",
				input.Login, input.Name, input.Email, input.PhoneNumber)

			if input.Login != "" && input.Login != profile.Login {
				if exists, err := repo.ExistsByLogin(input.Login); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке логина"})
					return
				} else if exists {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Логин уже существует"})
					return
				}
				profile.Login = input.Login
			}

			if input.Email != "" && input.Email != profile.Email {
				if exists, err := repo.ExistsByEmail(input.Email); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке email"})
					return
				} else if exists {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Email уже существует"})
					return
				}
				profile.Email = input.Email
			}

			if input.PhoneNumber != "" && input.PhoneNumber != profile.PhoneNumber {
				if exists, err := repo.ExistsByPhone(input.PhoneNumber); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка при проверке телефона"})
					return
				} else if exists {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Номер телефона уже существует"})
					return
				}
				profile.PhoneNumber = input.PhoneNumber
			}

			if input.Name != "" {
				profile.Name = input.Name
			}
			if input.Surname != "" {
				profile.Surname = input.Surname
			}
			if input.Description != "" {
				profile.Description = input.Description
			}
			if input.City != "" {
				profile.City = input.City
			}
			if input.Workplace != "" {
				profile.Workplace = input.Workplace
			}
			if !input.Birthdate.IsZero() {
				profile.Birthdate = input.Birthdate
			}

			if input.Photo != nil {
				photoLink, err := postRepository.UploadFile(input.Photo, "avatars")
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Не удалось загрузить фото: %s", err.Error())})
					return
				}
				profile.PhotoLink = photoLink
			}
		}

		if err := repo.Update(profile); err != nil {
			log.Printf("[UpdateProfile] Ошибка обновления профиля: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось обновить профиль"})
			return
		}

		log.Printf("[UpdateProfile] Профиль успешно обновлён для пользователя %d", userID)
		c.JSON(http.StatusOK, gin.H{
			"message": "Профиль обновлен",
			"profile": profile,
		})
	}
}

// DeleteProfile godoc
// @Summary      Удалить профиль
// @Description  Удалить свой профиль навсегда
// @Tags         profile
// @Produce      json
// @Success      200  {object}  map[string]string  "message"
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Security     BearerAuth
// @Router       /profile [delete]
func DeleteProfile(repo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
			return
		}

		userID, ok := userIDVal.(int)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
			return
		}

		profile, err := repo.FindByID(userID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
			return
		}

		if err := repo.Delete(profile); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить профиль"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Профиль удалён"})
	}
}

// ChangePassword godoc
// @Summary      Сменить пароль
// @Description  Изменить пароль своего аккаунта
// @Tags         profile
// @Accept       json
// @Produce      json
// @Param        passwords  body      models.ChangePasswordRequest  true  "Старый и новый пароль"
// @Success      200        {object}  map[string]string  "message"
// @Failure      400        {object}  models.ErrorResponse
// @Failure      401        {object}  models.ErrorResponse
// @Failure      404        {object}  models.ErrorResponse
// @Failure      500        {object}  models.ErrorResponse
// @Security     BearerAuth
// @Router       /profile/change-password [post]
func ChangePassword(repo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			OldPassword string `json:"old_password" binding:"required"`
			NewPassword string `json:"new_password" binding:"required,min=6"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные. Пароль должен быть минимум 6 символов"})
			return
		}

		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Не авторизован"})
			return
		}

		userID, ok := userIDVal.(int)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Некорректный тип user_id"})
			return
		}

		user, err := repo.FindUserByID(userID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
			return
		}

		if !repo.CheckPassword(user.Password, input.OldPassword) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный старый пароль"})
			return
		}

		hashedPassword, err := repo.HashPassword(input.NewPassword)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка хеширования пароля"})
			return
		}

		if err := repo.UpdatePassword(userID, hashedPassword); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось обновить пароль"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Пароль успешно изменен"})
	}
}
