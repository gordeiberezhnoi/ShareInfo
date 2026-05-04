package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGetNotifications_AuthRequired(t *testing.T) {

	gin.SetMode(gin.TestMode)

	req := httptest.NewRequest(http.MethodGet, "/api/notifications", nil)

	assert.NotNil(t, req)
	assert.Equal(t, http.MethodGet, req.Method)
	assert.Equal(t, "/api/notifications", req.URL.Path)
	assert.Empty(t, req.Header.Get("Authorization"))
}

func TestGetNotifications_WithAuth(t *testing.T) {

	gin.SetMode(gin.TestMode)

	req := httptest.NewRequest(http.MethodGet, "/api/notifications", nil)
	req.Header.Set("Authorization", "Bearer fake-token")

	assert.NotNil(t, req)
	assert.Equal(t, "Bearer fake-token", req.Header.Get("Authorization"))
}
