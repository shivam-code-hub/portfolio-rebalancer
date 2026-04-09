package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/middleware"
	"portfolio-rebalancer/internal/model"
	"portfolio-rebalancer/test/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

const testUserID = "550e8400-e29b-41d4-a716-446655440000"

func TestPortfolioController_CreatePortfolio(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(mocks.MockPortfolioService)
	controller := NewPortfolioController(mockService)

	reqBody := dto.CreatePortfolioRequest{
		UserID: testUserID,
		Allocation: model.AllocationMap{
			"stocks": 60,
			"bonds":  30,
			"gold":   10,
		},
	}

	respBody := &dto.PortfolioResponse{
		ID:         "portfolio-1",
		UserID:     testUserID,
		Allocation: reqBody.Allocation,
	}

	mockService.On("CreatePortfolio", mock.Anything, reqBody).Return(respBody, nil)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, testUserID)
		c.Next()
	})
	router.POST("/portfolio", controller.CreatePortfolio)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/portfolio", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}

func TestPortfolioController_GetPortfolioByUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(mocks.MockPortfolioService)
	controller := NewPortfolioController(mockService)

	respBody := &dto.PortfolioResponse{
		ID:     "portfolio-1",
		UserID: testUserID,
		Allocation: model.AllocationMap{
			"stocks": 60,
			"bonds":  30,
			"gold":   10,
		},
	}

	mockService.On("GetPortfolioByUserID", mock.Anything, testUserID).Return(respBody, nil)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, testUserID)
		c.Next()
	})
	router.GET("/portfolio/:userId", controller.GetPortfolioByUserID)

	req, _ := http.NewRequest(http.MethodGet, "/portfolio/"+testUserID, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}
