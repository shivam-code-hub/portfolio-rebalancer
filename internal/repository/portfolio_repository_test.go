package repository

import (
	"context"
	"testing"
	"time"

	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
)

func TestPortfolioRepository_Create(t *testing.T) {
	now := time.Now().UTC()
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		assert.Contains(t, sql, "INSERT INTO portfolios")
		assert.Len(t, args, 2)
		assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", args[0])

		allocation, ok := args[1].(model.AllocationMap)
		assert.True(t, ok)
		assert.Equal(t, 60.0, allocation["stocks"])
		assert.Equal(t, 30.0, allocation["bonds"])
		assert.Equal(t, 10.0, allocation["gold"])

		return fakeRow{
			scanFn: func(dest ...any) error {
				*(dest[0].(*string)) = "portfolio-1"
				*(dest[1].(*time.Time)) = now
				*(dest[2].(*time.Time)) = now
				return nil
			},
		}
	}

	repo := NewPortfolioRepository(db)

	portfolio := &model.Portfolio{
		UserID: "550e8400-e29b-41d4-a716-446655440000",
		Allocation: model.AllocationMap{
			"stocks": 60,
			"bonds":  30,
			"gold":   10,
		},
	}

	err := repo.Create(context.Background(), portfolio)

	assert.NoError(t, err)
	assert.Equal(t, "portfolio-1", portfolio.ID)
	assert.Equal(t, now, portfolio.CreatedAt)
	assert.Equal(t, now, portfolio.UpdatedAt)
}

func TestPortfolioRepository_Create_Duplicate(t *testing.T) {
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		return fakeRow{
			scanFn: func(dest ...any) error {
				return &pgconn.PgError{Code: "23505"}
			},
		}
	}

	repo := NewPortfolioRepository(db)

	portfolio := &model.Portfolio{
		UserID: "550e8400-e29b-41d4-a716-446655440000",
		Allocation: model.AllocationMap{
			"stocks": 60,
			"bonds":  30,
			"gold":   10,
		},
	}

	err := repo.Create(context.Background(), portfolio)

	assert.ErrorIs(t, err, errs.ErrPortfolioExists)
}

func TestPortfolioRepository_GetByUserID(t *testing.T) {
	now := time.Now().UTC()
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		assert.Contains(t, sql, "FROM portfolios")
		assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", args[0])

		return fakeRow{
			scanFn: func(dest ...any) error {
				*(dest[0].(*string)) = "portfolio-1"
				*(dest[1].(*string)) = "550e8400-e29b-41d4-a716-446655440000"
				*(dest[2].(*model.AllocationMap)) = model.AllocationMap{
					"stocks": 60,
					"bonds":  30,
					"gold":   10,
				}
				*(dest[3].(*time.Time)) = now
				*(dest[4].(*time.Time)) = now
				return nil
			},
		}
	}

	repo := NewPortfolioRepository(db)

	portfolio, err := repo.GetByUserID(context.Background(), "550e8400-e29b-41d4-a716-446655440000")

	assert.NoError(t, err)
	assert.NotNil(t, portfolio)
	assert.Equal(t, "portfolio-1", portfolio.ID)
	assert.Equal(t, 60.0, portfolio.Allocation["stocks"])
	assert.Equal(t, 30.0, portfolio.Allocation["bonds"])
	assert.Equal(t, 10.0, portfolio.Allocation["gold"])
}

func TestPortfolioRepository_GetByUserID_NotFound(t *testing.T) {
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		return fakeRow{
			scanFn: func(dest ...any) error {
				return pgx.ErrNoRows
			},
		}
	}

	repo := NewPortfolioRepository(db)

	portfolio, err := repo.GetByUserID(context.Background(), "550e8400-e29b-41d4-a716-446655440000")

	assert.Nil(t, portfolio)
	assert.ErrorIs(t, err, errs.ErrPortfolioNotFound)
}
