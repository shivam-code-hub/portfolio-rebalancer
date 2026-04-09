package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/model"
	"portfolio-rebalancer/internal/queue"
	"portfolio-rebalancer/internal/repository"
)

const timeLayout = time.RFC3339

type RebalanceService interface {
	Rebalance(ctx context.Context, req dto.RebalanceRequest) ([]dto.RebalanceTransactionResponse, error)
	CreateAsyncJob(ctx context.Context, req dto.RebalanceRequest) (*dto.RebalanceAsyncResponse, error)
	GetTransactionsByUserID(ctx context.Context, userID string) ([]dto.RebalanceTransactionResponse, error)
	GetJobByRequestID(ctx context.Context, requestID string) (*dto.RebalanceJobResponse, error)
	GetJobByRequestIDForUser(ctx context.Context, userID string, requestID string) (*dto.RebalanceJobResponse, error)
	ProcessRebalance(ctx context.Context, userID string, requestID string, newAllocation model.AllocationMap) ([]model.RebalanceTransaction, error)
}

type rebalanceService struct {
	portfolioRepo      repository.PortfolioRepository
	rebalanceRepo      repository.RebalanceRepository
	rebalancePublisher queue.RebalancePublisher
}

func NewRebalanceService(
	portfolioRepo repository.PortfolioRepository,
	rebalanceRepo repository.RebalanceRepository,
	rebalancePublisher queue.RebalancePublisher,
) RebalanceService {
	return &rebalanceService{
		portfolioRepo:      portfolioRepo,
		rebalanceRepo:      rebalanceRepo,
		rebalancePublisher: rebalancePublisher,
	}
}

func (s *rebalanceService) Rebalance(ctx context.Context, req dto.RebalanceRequest) ([]dto.RebalanceTransactionResponse, error) {
	if err := validateAllocation(req.NewAllocation); err != nil {
		return nil, err
	}

	requestID := uuid.NewString()
	transactions, err := s.ProcessRebalance(ctx, req.UserID, requestID, req.NewAllocation)
	if err != nil {
		return nil, err
	}

	resp := make([]dto.RebalanceTransactionResponse, 0, len(transactions))
	for _, tx := range transactions {
		resp = append(resp, dto.RebalanceTransactionResponse{
			ID:               tx.ID,
			UserID:           tx.UserID,
			RequestID:        tx.RequestID,
			Action:           string(tx.Action),
			Asset:            tx.Asset,
			RebalancePercent: tx.RebalancePercent,
			CreatedAt:        tx.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	return resp, nil
}

func (s *rebalanceService) CreateAsyncJob(ctx context.Context, req dto.RebalanceRequest) (*dto.RebalanceAsyncResponse, error) {
	if err := validateAllocation(req.NewAllocation); err != nil {
		return nil, err
	}

	if _, err := s.portfolioRepo.GetByUserID(ctx, req.UserID); err != nil {
		return nil, err
	}

	requestID := uuid.NewString()

	job := &model.RebalanceJob{
		RequestID:   requestID,
		UserID:      req.UserID,
		Status:      model.RebalanceJobPending,
		ErrorReason: "",
	}
	if err := s.rebalanceRepo.CreateJob(ctx, job); err != nil {
		return nil, err
	}

	snapshot := &model.PortfolioSnapshot{
		UserID:        req.UserID,
		RequestID:     requestID,
		NewAllocation: req.NewAllocation,
	}
	if err := s.rebalanceRepo.CreateSnapshot(ctx, snapshot); err != nil {
		return nil, err
	}

	if s.rebalancePublisher != nil {
		err := s.rebalancePublisher.Publish(ctx, queue.RebalanceRequestedEvent{
			RequestID:     requestID,
			UserID:        req.UserID,
			NewAllocation: req.NewAllocation,
		})
		if err != nil {
			_ = s.rebalanceRepo.UpdateJobStatus(ctx, requestID, model.RebalanceJobFailed, err.Error())
			return nil, err
		}
	}

	return &dto.RebalanceAsyncResponse{
		RequestID: requestID,
		Status:    string(model.RebalanceJobPending),
	}, nil
}

func (s *rebalanceService) GetTransactionsByUserID(ctx context.Context, userID string) ([]dto.RebalanceTransactionResponse, error) {
	txs, err := s.rebalanceRepo.GetTransactionsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	resp := make([]dto.RebalanceTransactionResponse, 0, len(txs))
	for _, tx := range txs {
		resp = append(resp, dto.RebalanceTransactionResponse{
			ID:               tx.ID,
			UserID:           tx.UserID,
			RequestID:        tx.RequestID,
			Action:           string(tx.Action),
			Asset:            tx.Asset,
			RebalancePercent: tx.RebalancePercent,
			CreatedAt:        tx.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	return resp, nil
}

func (s *rebalanceService) GetJobByRequestID(ctx context.Context, requestID string) (*dto.RebalanceJobResponse, error) {
	job, err := s.rebalanceRepo.GetJobByRequestID(ctx, requestID)
	if err != nil {
		return nil, err
	}

	return &dto.RebalanceJobResponse{
		RequestID:   job.RequestID,
		UserID:      job.UserID,
		Status:      string(job.Status),
		ErrorReason: job.ErrorReason,
		CreatedAt:   job.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   job.UpdatedAt.UTC().Format(time.RFC3339),
	}, nil
}

func (s *rebalanceService) GetJobByRequestIDForUser(ctx context.Context, userID string, requestID string) (*dto.RebalanceJobResponse, error) {
	job, err := s.rebalanceRepo.GetJobByRequestID(ctx, requestID)
	if err != nil {
		return nil, err
	}

	if job.UserID != userID {
		return nil, errs.ErrRebalanceJobNotFound
	}

	return &dto.RebalanceJobResponse{
		RequestID:   job.RequestID,
		UserID:      job.UserID,
		Status:      string(job.Status),
		ErrorReason: job.ErrorReason,
		CreatedAt:   job.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   job.UpdatedAt.UTC().Format(time.RFC3339),
	}, nil
}

func (s *rebalanceService) ProcessRebalance(ctx context.Context, userID string, requestID string, newAllocation model.AllocationMap) ([]model.RebalanceTransaction, error) {
	if err := validateAllocation(newAllocation); err != nil {
		return nil, err
	}

	portfolio, err := s.portfolioRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Try to create the job record.
	// - Sync path:  no pre-existing record → INSERT succeeds, then create snapshot below.
	// - Async path: CreateAsyncJob already inserted a PENDING record → INSERT returns
	//               ErrRebalanceJobAlreadyExists, so we inspect the current status and
	//               decide whether to proceed (idempotency guard).
	job := &model.RebalanceJob{
		RequestID:   requestID,
		UserID:      userID,
		Status:      model.RebalanceJobProcessing,
		ErrorReason: "",
	}
	newJob := true
	if err := s.rebalanceRepo.CreateJob(ctx, job); err != nil {
		if !errors.Is(err, errs.ErrRebalanceJobAlreadyExists) {
			return nil, err
		}
		newJob = false

		// Idempotency: check what state the job is already in.
		existing, fetchErr := s.rebalanceRepo.GetJobByRequestID(ctx, requestID)
		if fetchErr != nil {
			return nil, fetchErr
		}

		switch existing.Status {
		case model.RebalanceJobCompleted:
			// Already processed successfully — return the saved transactions.
			return s.rebalanceRepo.GetTransactionsByRequestID(ctx, requestID)
		case model.RebalanceJobPending, model.RebalanceJobProcessing:
			// PENDING (async pre-created) or PROCESSING (redelivered in-flight message):
			// advance to PROCESSING so status is accurate while we work.
			if updateErr := s.rebalanceRepo.UpdateJobStatus(ctx, requestID, model.RebalanceJobProcessing, ""); updateErr != nil {
				return nil, updateErr
			}
		default:
			// FAILED or unknown — allow a retry by advancing to PROCESSING.
			if updateErr := s.rebalanceRepo.UpdateJobStatus(ctx, requestID, model.RebalanceJobProcessing, ""); updateErr != nil {
				return nil, updateErr
			}
		}
	}

	if newJob {
		// Sync path: no pre-existing snapshot, create it now.
		snapshot := &model.PortfolioSnapshot{
			UserID:        userID,
			RequestID:     requestID,
			NewAllocation: newAllocation,
		}
		if err := s.rebalanceRepo.CreateSnapshot(ctx, snapshot); err != nil {
			_ = s.rebalanceRepo.UpdateJobStatus(ctx, requestID, model.RebalanceJobFailed, err.Error())
			return nil, err
		}
	}

	transactions := calculateRebalanceTransactions(userID, requestID, portfolio.Allocation, newAllocation)

	if err := s.rebalanceRepo.CreateTransactions(ctx, transactions); err != nil {
		_ = s.rebalanceRepo.UpdateJobStatus(ctx, requestID, model.RebalanceJobFailed, err.Error())
		return nil, err
	}

	if err := s.rebalanceRepo.UpdateJobStatus(ctx, requestID, model.RebalanceJobCompleted, ""); err != nil {
		return nil, err
	}

	return transactions, nil
}

func calculateRebalanceTransactions(
	userID string,
	requestID string,
	target model.AllocationMap,
	current model.AllocationMap,
) []model.RebalanceTransaction {
	allAssetsMap := map[string]struct{}{}
	for asset := range target {
		allAssetsMap[asset] = struct{}{}
	}
	for asset := range current {
		allAssetsMap[asset] = struct{}{}
	}

	allAssets := make([]string, 0, len(allAssetsMap))
	for asset := range allAssetsMap {
		allAssets = append(allAssets, asset)
	}
	sort.Strings(allAssets)

	transactions := make([]model.RebalanceTransaction, 0)
	for _, asset := range allAssets {
		targetPercent := target[asset]
		currentPercent := current[asset]
		diff := targetPercent - currentPercent

		if diff > allocationTolerance {
			transactions = append(transactions, model.RebalanceTransaction{
				UserID:           userID,
				RequestID:        requestID,
				Action:           model.RebalanceActionBuy,
				Asset:            asset,
				RebalancePercent: diff,
			})
			continue
		}

		if diff < -allocationTolerance {
			transactions = append(transactions, model.RebalanceTransaction{
				UserID:           userID,
				RequestID:        requestID,
				Action:           model.RebalanceActionSell,
				Asset:            asset,
				RebalancePercent: -diff,
			})
		}
	}

	return transactions
}
