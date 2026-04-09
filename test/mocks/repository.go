package mocks

import (
	"context"

	"portfolio-rebalancer/internal/model"

	"github.com/stretchr/testify/mock"
)

type MockPortfolioRepository struct {
	mock.Mock
}

func (m *MockPortfolioRepository) Create(ctx context.Context, portfolio *model.Portfolio) error {
	args := m.Called(ctx, portfolio)
	return args.Error(0)
}

func (m *MockPortfolioRepository) GetByUserID(ctx context.Context, userID string) (*model.Portfolio, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Portfolio), args.Error(1)
}

type MockRebalanceRepository struct {
	mock.Mock
}

func (m *MockRebalanceRepository) CreateSnapshot(ctx context.Context, snapshot *model.PortfolioSnapshot) error {
	args := m.Called(ctx, snapshot)
	return args.Error(0)
}

func (m *MockRebalanceRepository) CreateJob(ctx context.Context, job *model.RebalanceJob) error {
	args := m.Called(ctx, job)
	return args.Error(0)
}

func (m *MockRebalanceRepository) UpdateJobStatus(ctx context.Context, requestID string, status model.RebalanceJobStatus, errorReason string) error {
	args := m.Called(ctx, requestID, status, errorReason)
	return args.Error(0)
}

func (m *MockRebalanceRepository) GetJobByRequestID(ctx context.Context, requestID string) (*model.RebalanceJob, error) {
	args := m.Called(ctx, requestID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.RebalanceJob), args.Error(1)
}

func (m *MockRebalanceRepository) CreateTransactions(ctx context.Context, txs []model.RebalanceTransaction) error {
	args := m.Called(ctx, txs)
	return args.Error(0)
}

func (m *MockRebalanceRepository) GetTransactionsByUserID(ctx context.Context, userID string) ([]model.RebalanceTransaction, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.RebalanceTransaction), args.Error(1)
}

func (m *MockRebalanceRepository) GetTransactionsByRequestID(ctx context.Context, requestID string) ([]model.RebalanceTransaction, error) {
	args := m.Called(ctx, requestID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.RebalanceTransaction), args.Error(1)
}
