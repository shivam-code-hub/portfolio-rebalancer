package repository

import (
	"context"
	"errors"

	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type rebalanceRepository struct {
	db DBTX
}

func NewRebalanceRepository(db DBTX) RebalanceRepository {
	return &rebalanceRepository{db: db}
}

func (r *rebalanceRepository) CreateSnapshot(ctx context.Context, snapshot *model.PortfolioSnapshot) error {
	query := `
		INSERT INTO portfolio_snapshots (user_id, request_id, new_allocation)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	return r.db.QueryRow(ctx, query, snapshot.UserID, snapshot.RequestID, snapshot.NewAllocation).Scan(
		&snapshot.ID,
		&snapshot.CreatedAt,
	)
}

func (r *rebalanceRepository) CreateJob(ctx context.Context, job *model.RebalanceJob) error {
	query := `
		INSERT INTO rebalance_jobs (request_id, user_id, status, error_reason)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query, job.RequestID, job.UserID, job.Status, job.ErrorReason).Scan(
		&job.ID,
		&job.CreatedAt,
		&job.UpdatedAt,
	)

	if err != nil {
		// Convert PostgreSQL duplicate key error to domain error
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			// 23505 = unique_violation (duplicate key)
			return errs.ErrRebalanceJobAlreadyExists
		}
		return err
	}

	return nil
}

func (r *rebalanceRepository) UpdateJobStatus(ctx context.Context, requestID string, status model.RebalanceJobStatus, errorReason string) error {
	query := `
		UPDATE rebalance_jobs
		SET status = $2,
		    error_reason = $3,
		    updated_at = NOW()
		WHERE request_id = $1
	`

	cmd, err := r.db.Exec(ctx, query, requestID, status, errorReason)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errs.ErrRebalanceJobNotFound
	}

	return nil
}

func (r *rebalanceRepository) GetJobByRequestID(ctx context.Context, requestID string) (*model.RebalanceJob, error) {
	query := `
		SELECT id, request_id, user_id, status, error_reason, created_at, updated_at
		FROM rebalance_jobs
		WHERE request_id = $1
	`

	var job model.RebalanceJob
	err := r.db.QueryRow(ctx, query, requestID).Scan(
		&job.ID,
		&job.RequestID,
		&job.UserID,
		&job.Status,
		&job.ErrorReason,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrRebalanceJobNotFound
		}
		return nil, err
	}

	return &job, nil
}

func (r *rebalanceRepository) CreateTransactions(ctx context.Context, transactions []model.RebalanceTransaction) error {
	if len(transactions) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO rebalance_transactions (user_id, request_id, action, asset, rebalance_percent)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	for i := range transactions {
		err := tx.QueryRow(
			ctx,
			query,
			transactions[i].UserID,
			transactions[i].RequestID,
			transactions[i].Action,
			transactions[i].Asset,
			transactions[i].RebalancePercent,
		).Scan(
			&transactions[i].ID,
			&transactions[i].CreatedAt,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *rebalanceRepository) GetTransactionsByRequestID(ctx context.Context, requestID string) ([]model.RebalanceTransaction, error) {
	query := `
		SELECT id, user_id, request_id, action, asset, rebalance_percent, created_at
		FROM rebalance_transactions
		WHERE request_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, requestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]model.RebalanceTransaction, 0)
	for rows.Next() {
		var tx model.RebalanceTransaction
		if err := rows.Scan(
			&tx.ID,
			&tx.UserID,
			&tx.RequestID,
			&tx.Action,
			&tx.Asset,
			&tx.RebalancePercent,
			&tx.CreatedAt,
		); err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}

func (r *rebalanceRepository) GetTransactionsByUserID(ctx context.Context, userID string) ([]model.RebalanceTransaction, error) {
	query := `
		SELECT id, user_id, request_id, action, asset, rebalance_percent, created_at
		FROM rebalance_transactions
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]model.RebalanceTransaction, 0)
	for rows.Next() {
		var tx model.RebalanceTransaction
		if err := rows.Scan(
			&tx.ID,
			&tx.UserID,
			&tx.RequestID,
			&tx.Action,
			&tx.Asset,
			&tx.RebalancePercent,
			&tx.CreatedAt,
		); err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}
