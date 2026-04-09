package repository

import (
	"context"
	"errors"

	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type portfolioRepository struct {
	db DBTX
}

func NewPortfolioRepository(db DBTX) PortfolioRepository {
	return &portfolioRepository{db: db}
}

func (r *portfolioRepository) Create(ctx context.Context, portfolio *model.Portfolio) error {
	query := `
        INSERT INTO portfolios (user_id, allocation)
        VALUES ($1, $2)
        RETURNING id, created_at, updated_at
    `

	err := r.db.QueryRow(ctx, query, portfolio.UserID, portfolio.Allocation).Scan(
		&portfolio.ID,
		&portfolio.CreatedAt,
		&portfolio.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return errs.ErrPortfolioExists
		}

		return err
	}

	return nil
}

func (r *portfolioRepository) GetByUserID(ctx context.Context, userID string) (*model.Portfolio, error) {
	query := `
        SELECT id, user_id, allocation, created_at, updated_at
        FROM portfolios
        WHERE user_id = $1
    `

	var portfolio model.Portfolio
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&portfolio.ID,
		&portfolio.UserID,
		&portfolio.Allocation,
		&portfolio.CreatedAt,
		&portfolio.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrPortfolioNotFound
		}
		return nil, err
	}

	return &portfolio, nil
}
