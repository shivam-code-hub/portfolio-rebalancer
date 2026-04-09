package mocks

import (
	"context"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/model"

	"github.com/stretchr/testify/mock"
)

type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Signup(ctx context.Context, req dto.SignupRequest) (*dto.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.AuthResponse), args.Error(1)
}

func (m *MockAuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.AuthResponse), args.Error(1)
}

type MockPortfolioService struct {
	mock.Mock
}

func (m *MockPortfolioService) CreatePortfolio(ctx context.Context, req dto.CreatePortfolioRequest) (*dto.PortfolioResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PortfolioResponse), args.Error(1)
}

func (m *MockPortfolioService) GetPortfolioByUserID(ctx context.Context, userID string) (*dto.PortfolioResponse, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PortfolioResponse), args.Error(1)
}

type MockRebalanceService struct {
	mock.Mock
}

func (m *MockRebalanceService) Rebalance(ctx context.Context, req dto.RebalanceRequest) ([]dto.RebalanceTransactionResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]dto.RebalanceTransactionResponse), args.Error(1)
}

func (m *MockRebalanceService) CreateAsyncJob(ctx context.Context, req dto.RebalanceRequest) (*dto.RebalanceAsyncResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.RebalanceAsyncResponse), args.Error(1)
}

func (m *MockRebalanceService) GetTransactionsByUserID(ctx context.Context, userID string) ([]dto.RebalanceTransactionResponse, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]dto.RebalanceTransactionResponse), args.Error(1)
}

func (m *MockRebalanceService) GetJobByRequestIDForUser(ctx context.Context, userID string, requestID string) (*dto.RebalanceJobResponse, error) {
	args := m.Called(ctx, userID, requestID)

	var resp *dto.RebalanceJobResponse
	if r := args.Get(0); r != nil {
		resp = r.(*dto.RebalanceJobResponse)
	}

	return resp, args.Error(1)
}

func (m *MockRebalanceService) GetJobByRequestID(ctx context.Context, requestID string) (*dto.RebalanceJobResponse, error) {
	args := m.Called(ctx, requestID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.RebalanceJobResponse), args.Error(1)
}

func (m *MockRebalanceService) ProcessRebalance(ctx context.Context, userID string, requestID string, newAllocation model.AllocationMap) ([]model.RebalanceTransaction, error) {
	args := m.Called(ctx, userID, requestID, newAllocation)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.RebalanceTransaction), args.Error(1)
}
