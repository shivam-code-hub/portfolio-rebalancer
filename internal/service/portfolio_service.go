package service

import (
	"context"
	"time"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/model"
	"portfolio-rebalancer/internal/repository"
)

type PortfolioService interface {
	CreatePortfolio(ctx context.Context, req dto.CreatePortfolioRequest) (*dto.PortfolioResponse, error)
	GetPortfolioByUserID(ctx context.Context, userID string) (*dto.PortfolioResponse, error)
}

type portfolioService struct {
	userRepo      repository.UserRepository
	portfolioRepo repository.PortfolioRepository
}

func NewPortfolioService(
	userRepo repository.UserRepository,
	portfolioRepo repository.PortfolioRepository,
) PortfolioService {
	return &portfolioService{
		userRepo:      userRepo,
		portfolioRepo: portfolioRepo,
	}
}

func (s *portfolioService) CreatePortfolio(ctx context.Context, req dto.CreatePortfolioRequest) (*dto.PortfolioResponse, error) {
	if err := validateAllocation(req.Allocation); err != nil {
		return nil, err
	}

	if _, err := s.userRepo.GetByID(ctx, req.UserID); err != nil {
		return nil, err
	}

	portfolio := &model.Portfolio{
		UserID:     req.UserID,
		Allocation: req.Allocation,
	}

	if err := s.portfolioRepo.Create(ctx, portfolio); err != nil {
		return nil, err
	}

	return &dto.PortfolioResponse{
		ID:         portfolio.ID,
		UserID:     portfolio.UserID,
		Allocation: portfolio.Allocation,
		CreatedAt:  portfolio.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:  portfolio.UpdatedAt.UTC().Format(time.RFC3339),
	}, nil
}

func (s *portfolioService) GetPortfolioByUserID(ctx context.Context, userID string) (*dto.PortfolioResponse, error) {
	portfolio, err := s.portfolioRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &dto.PortfolioResponse{
		ID:         portfolio.ID,
		UserID:     portfolio.UserID,
		Allocation: portfolio.Allocation,
		CreatedAt:  portfolio.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:  portfolio.UpdatedAt.UTC().Format(time.RFC3339),
	}, nil
}
