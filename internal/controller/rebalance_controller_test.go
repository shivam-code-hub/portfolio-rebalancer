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

func TestRebalanceController_Rebalance(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(mocks.MockRebalanceService)
	controller := NewRebalanceController(mockService)

	reqBody := dto.RebalanceRequest{
		UserID: testUserID,
		NewAllocation: model.AllocationMap{
			"stocks": 70,
			"bonds":  20,
			"gold":   10,
		},
	}

	respBody := []dto.RebalanceTransactionResponse{
		{
			UserID:           testUserID,
			RequestID:        "req-1",
			Action:           "SELL",
			Asset:            "stocks",
			RebalancePercent: 10,
		},
		{
			UserID:           testUserID,
			RequestID:        "req-1",
			Action:           "BUY",
			Asset:            "bonds",
			RebalancePercent: 10,
		},
	}

	mockService.On("Rebalance", mock.Anything, reqBody).Return(respBody, nil)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, testUserID)
		c.Next()
	})
	router.POST("/rebalance", controller.Rebalance)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/rebalance", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestRebalanceController_CreateAsyncJob(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(mocks.MockRebalanceService)
	controller := NewRebalanceController(mockService)

	reqBody := dto.RebalanceRequest{
		UserID: testUserID,
		NewAllocation: model.AllocationMap{
			"stocks": 70,
			"bonds":  20,
			"gold":   10,
		},
	}

	respBody := &dto.RebalanceAsyncResponse{
		RequestID: "req-1",
		Status:    "PENDING",
	}

	mockService.On("CreateAsyncJob", mock.Anything, reqBody).Return(respBody, nil)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, testUserID)
		c.Next()
	})
	router.POST("/rebalance/async", controller.CreateAsyncJob)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/rebalance/async", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusAccepted, w.Code)
	mockService.AssertExpectations(t)
}

func TestRebalanceController_GetTransactionsByUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(mocks.MockRebalanceService)
	controller := NewRebalanceController(mockService)

	respBody := []dto.RebalanceTransactionResponse{
		{
			UserID:           testUserID,
			RequestID:        "req-1",
			Action:           "SELL",
			Asset:            "stocks",
			RebalancePercent: 10,
		},
	}

	mockService.On("GetTransactionsByUserID", mock.Anything, testUserID).Return(respBody, nil)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, testUserID)
		c.Next()
	})
	router.GET("/rebalance/:userId/transactions", controller.GetTransactionsByUserID)

	req, _ := http.NewRequest(http.MethodGet, "/rebalance/"+testUserID+"/transactions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}

func TestRebalanceController_GetJobByRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockService := new(mocks.MockRebalanceService)
	controller := NewRebalanceController(mockService)

	respBody := &dto.RebalanceJobResponse{
		RequestID: "req-1",
		UserID:    testUserID,
		Status:    "COMPLETED",
	}

	mockService.On("GetJobByRequestIDForUser", mock.Anything, testUserID, "req-1").Return(respBody, nil)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserIDKey, testUserID)
		c.Next()
	})
	router.GET("/jobs/:requestId", controller.GetJobByRequestID)

	req, _ := http.NewRequest(http.MethodGet, "/jobs/req-1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockService.AssertExpectations(t)
}
