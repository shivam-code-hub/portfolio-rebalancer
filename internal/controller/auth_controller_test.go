package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/test/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthController_Signup(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(mocks.MockAuthService)
	controller := NewAuthController(mockService)

	reqBody := dto.SignupRequest{
		Email:    "test@example.com",
		Password: "Password@123",
	}

	respBody := &dto.AuthResponse{
		UserID:      "user-1",
		Email:       "test@example.com",
		AccessToken: "token",
	}

	mockService.On("Signup", mock.Anything, reqBody).Return(respBody, nil)

	router := gin.New()
	router.POST("/auth/signup", controller.Signup)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/auth/signup", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}

func TestAuthController_Login(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(mocks.MockAuthService)
	controller := NewAuthController(mockService)

	reqBody := dto.LoginRequest{
		Email:    "test@example.com",
		Password: "Password@123",
	}

	respBody := &dto.AuthResponse{
		UserID:      "user-1",
		Email:       "test@example.com",
		AccessToken: "token",
	}

	mockService.On("Login", mock.Anything, reqBody).Return(respBody, nil)

	router := gin.New()
	router.POST("/auth/login", controller.Login)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}
