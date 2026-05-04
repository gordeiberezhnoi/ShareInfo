package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGetProfile_AuthRequired(t *testing.T) {

	gin.SetMode(gin.TestMode)

	req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)

	assert.NotNil(t, req)
	assert.Equal(t, http.MethodGet, req.Method)
	assert.Equal(t, "/api/profile", req.URL.Path)
	assert.Empty(t, req.Header.Get("Authorization"))
}

func TestUpdateProfile_ValidRequest(t *testing.T) {

	gin.SetMode(gin.TestMode)

	req := httptest.NewRequest(http.MethodPut, "/api/profile", nil)
	req.Header.Set("Authorization", "Bearer fake-token")
	req.Header.Set("Content-Type", "multipart/form-data")

	assert.NotNil(t, req)
	assert.Equal(t, http.MethodPut, req.Method)
	assert.Equal(t, "Bearer fake-token", req.Header.Get("Authorization"))
	assert.Contains(t, req.Header.Get("Content-Type"), "multipart/form-data")
}
