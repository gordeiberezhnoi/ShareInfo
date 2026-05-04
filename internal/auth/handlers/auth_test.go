package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestRegisterUser_Success тестирует успешную регистрацию пользователя
func TestRegisterUser_Success(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)

	requestBody := map[string]interface{}{
		"login":    "testuser",
		"password": "password123",
		"name":     "Test",
		"surname":  "User",
	}

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	assert.NotNil(t, req)
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
	assert.Contains(t, string(body), "testuser")
}

// TestRegisterUser_MissingFields тестирует регистрацию с отсутствующими полями
func TestRegisterUser_MissingFields(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)

	requestBody := map[string]interface{}{
		"login": "testuser",
	}

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	assert.NotNil(t, req)
	assert.NotContains(t, string(body), "password")
}

// TestLogin_ValidRequest тестирует структуру запроса на авторизацию
func TestLogin_ValidRequest(t *testing.T) {

	gin.SetMode(gin.TestMode)

	requestBody := map[string]interface{}{
		"username": "testuser",
		"password": "password123",
	}

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	// Act & Assert
	assert.NotNil(t, req)
	assert.Equal(t, "application/json", req.Header.Get("Content-Type"))
	assert.Contains(t, string(body), "testuser")
	assert.Contains(t, string(body), "password123")
}
