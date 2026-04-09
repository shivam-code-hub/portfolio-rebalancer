package repository

import (
	"context"

	"portfolio-rebalancer/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, userID string) (*model.User, error)
}

type PortfolioRepository interface {
	Create(ctx context.Context, portfolio *model.Portfolio) error
	GetByUserID(ctx context.Context, userID string) (*model.Portfolio, error)
}

type RebalanceRepository interface {
	CreateSnapshot(ctx context.Context, snapshot *model.PortfolioSnapshot) error
	CreateJob(ctx context.Context, job *model.RebalanceJob) error
	UpdateJobStatus(ctx context.Context, requestID string, status model.RebalanceJobStatus, errorReason string) error
	GetJobByRequestID(ctx context.Context, requestID string) (*model.RebalanceJob, error)
	CreateTransactions(ctx context.Context, transactions []model.RebalanceTransaction) error
	GetTransactionsByUserID(ctx context.Context, userID string) ([]model.RebalanceTransaction, error)
	GetTransactionsByRequestID(ctx context.Context, requestID string) ([]model.RebalanceTransaction, error)
}
