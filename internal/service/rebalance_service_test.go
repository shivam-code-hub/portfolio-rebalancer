package service

import (
	"context"
	"testing"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/model"
	"portfolio-rebalancer/test/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRebalanceService_Rebalance(t *testing.T) {
	portfolioRepo := new(mocks.MockPortfolioRepository)
	rebalanceRepo := new(mocks.MockRebalanceRepository)
	svc := NewRebalanceService(portfolioRepo, rebalanceRepo, nil).(*rebalanceService)

	req := dto.RebalanceRequest{
		UserID: "user-1",
		NewAllocation: model.AllocationMap{
			"stocks": 70,
			"bonds":  20,
			"gold":   10,
		},
	}

	portfolioRepo.On("GetByUserID", mock.Anything, req.UserID).Return(&model.Portfolio{
		UserID: req.UserID,
		Allocation: model.AllocationMap{
			"stocks": 60,
			"bonds":  30,
			"gold":   10,
		},
	}, nil)

	rebalanceRepo.On("CreateSnapshot", mock.Anything, mock.AnythingOfType("*model.PortfolioSnapshot")).Return(nil)
	rebalanceRepo.On("CreateJob", mock.Anything, mock.AnythingOfType("*model.RebalanceJob")).Return(nil)
	rebalanceRepo.On("CreateTransactions", mock.Anything, mock.AnythingOfType("[]model.RebalanceTransaction")).Return(nil)
	rebalanceRepo.On("UpdateJobStatus", mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("model.RebalanceJobStatus"), mock.AnythingOfType("string")).Return(nil)

	resp, err := svc.Rebalance(context.Background(), req)

	assert.NoError(t, err)
	assert.Len(t, resp, 2)

	actions := map[string]string{}
	for _, tx := range resp {
		actions[tx.Asset] = tx.Action
	}

	assert.Equal(t, "SELL", actions["stocks"])
	assert.Equal(t, "BUY", actions["bonds"])

	portfolioRepo.AssertExpectations(t)
	rebalanceRepo.AssertExpectations(t)
}

func TestRebalanceService_CreateAsyncJob(t *testing.T) {
	portfolioRepo := new(mocks.MockPortfolioRepository)
	rebalanceRepo := new(mocks.MockRebalanceRepository)
	publisher := new(mocks.MockRebalancePublisher)

	svc := NewRebalanceService(portfolioRepo, rebalanceRepo, publisher).(*rebalanceService)

	req := dto.RebalanceRequest{
		UserID: "user-1",
		NewAllocation: model.AllocationMap{
			"stocks": 70,
			"bonds":  20,
			"gold":   10,
		},
	}

	portfolioRepo.On("GetByUserID", mock.Anything, req.UserID).Return(&model.Portfolio{
		UserID: req.UserID,
		Allocation: model.AllocationMap{
			"stocks": 60,
			"bonds":  30,
			"gold":   10,
		},
	}, nil)

	rebalanceRepo.On("CreateJob", mock.Anything, mock.AnythingOfType("*model.RebalanceJob")).Return(nil)
	rebalanceRepo.On("CreateSnapshot", mock.Anything, mock.AnythingOfType("*model.PortfolioSnapshot")).Return(nil)
	publisher.On("Publish", mock.Anything, mock.Anything).Return(nil)

	resp, err := svc.CreateAsyncJob(context.Background(), req)

	assert.NoError(t, err)
	assert.NotEmpty(t, resp.RequestID)
	assert.Equal(t, "PENDING", resp.Status)

	portfolioRepo.AssertExpectations(t)
	rebalanceRepo.AssertExpectations(t)
	publisher.AssertExpectations(t)
}

func TestRebalanceService_GetJobByRequestID(t *testing.T) {
	portfolioRepo := new(mocks.MockPortfolioRepository)
	rebalanceRepo := new(mocks.MockRebalanceRepository)
	svc := NewRebalanceService(portfolioRepo, rebalanceRepo, nil).(*rebalanceService)

	rebalanceRepo.On("GetJobByRequestID", mock.Anything, "req-1").Return(&model.RebalanceJob{
		RequestID:   "req-1",
		UserID:      "user-1",
		Status:      model.RebalanceJobCompleted,
		ErrorReason: "",
	}, nil)

	resp, err := svc.GetJobByRequestID(context.Background(), "req-1")

	assert.NoError(t, err)
	assert.Equal(t, "req-1", resp.RequestID)
	assert.Equal(t, "user-1", resp.UserID)
	assert.Equal(t, "COMPLETED", resp.Status)

	rebalanceRepo.AssertExpectations(t)
}
