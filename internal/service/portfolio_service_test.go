package service

import (
	"context"
	"testing"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/model"
	"portfolio-rebalancer/test/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestPortfolioService_CreatePortfolio_Success(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	portfolioRepo := new(mocks.MockPortfolioRepository)

	svc := NewPortfolioService(userRepo, portfolioRepo).(*portfolioService)

	req := dto.CreatePortfolioRequest{
		UserID: "user-1",
		Allocation: model.AllocationMap{
			"stocks": 60,
			"bonds":  30,
			"gold":   10,
		},
	}

	userRepo.On("GetByID", mock.Anything, req.UserID).Return(&model.User{ID: req.UserID}, nil)
	portfolioRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.Portfolio")).Run(func(args mock.Arguments) {
		p := args.Get(1).(*model.Portfolio)
		p.ID = "portfolio-1"
	}).Return(nil)

	resp, err := svc.CreatePortfolio(context.Background(), req)

	assert.NoError(t, err)
	assert.Equal(t, "portfolio-1", resp.ID)
	assert.Equal(t, req.UserID, resp.UserID)
	assert.Equal(t, req.Allocation, resp.Allocation)

	userRepo.AssertExpectations(t)
	portfolioRepo.AssertExpectations(t)
}

func TestPortfolioService_CreatePortfolio_InvalidAllocation(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	portfolioRepo := new(mocks.MockPortfolioRepository)

	svc := NewPortfolioService(userRepo, portfolioRepo).(*portfolioService)

	req := dto.CreatePortfolioRequest{
		UserID: "user-1",
		Allocation: model.AllocationMap{
			"stocks": 70,
			"bonds":  20,
		},
	}

	resp, err := svc.CreatePortfolio(context.Background(), req)

	assert.Nil(t, resp)
	assert.ErrorIs(t, err, errs.ErrInvalidAllocation)
}

func TestPortfolioService_GetPortfolioByUserID(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	portfolioRepo := new(mocks.MockPortfolioRepository)

	svc := NewPortfolioService(userRepo, portfolioRepo).(*portfolioService)

	portfolio := &model.Portfolio{
		ID:     "portfolio-1",
		UserID: "user-1",
		Allocation: model.AllocationMap{
			"stocks": 60,
			"bonds":  30,
			"gold":   10,
		},
	}

	portfolioRepo.On("GetByUserID", mock.Anything, "user-1").Return(portfolio, nil)

	resp, err := svc.GetPortfolioByUserID(context.Background(), "user-1")

	assert.NoError(t, err)
	assert.Equal(t, "portfolio-1", resp.ID)
	assert.Equal(t, "user-1", resp.UserID)
	assert.Equal(t, portfolio.Allocation, resp.Allocation)

	portfolioRepo.AssertExpectations(t)
}
