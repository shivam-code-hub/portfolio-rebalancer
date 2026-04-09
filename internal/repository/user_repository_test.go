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

type fakeRow struct {
	scanFn func(dest ...any) error
}

func (r fakeRow) Scan(dest ...any) error {
	return r.scanFn(dest...)
}

type fakeDB struct {
	queryRowFn func(ctx context.Context, sql string, args ...any) Row
	queryFn    func(ctx context.Context, sql string, args ...any) (Rows, error)
	execFn     func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	beginFn    func(ctx context.Context) (Tx, error)
}

func (f *fakeDB) QueryRow(ctx context.Context, sql string, args ...any) Row {
	return f.queryRowFn(ctx, sql, args...)
}

func (f *fakeDB) Query(ctx context.Context, sql string, args ...any) (Rows, error) {
	return f.queryFn(ctx, sql, args...)
}

func (f *fakeDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if f.execFn != nil {
		return f.execFn(ctx, sql, args...)
	}
	return pgconn.CommandTag{}, nil
}

func (f *fakeDB) Begin(ctx context.Context) (Tx, error) {
	return f.beginFn(ctx)
}

func TestUserRepository_Create(t *testing.T) {
	now := time.Now().UTC()
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		assert.Contains(t, sql, "INSERT INTO users")
		assert.Len(t, args, 2)
		assert.Equal(t, "test@example.com", args[0])
		assert.Equal(t, "hashed-password", args[1])
		return fakeRow{
			scanFn: func(dest ...any) error {
				*(dest[0].(*string)) = "550e8400-e29b-41d4-a716-446655440000"
				*(dest[1].(*time.Time)) = now
				*(dest[2].(*time.Time)) = now
				return nil
			},
		}
	}

	repo := NewUserRepository(db)

	user := &model.User{
		Email:        "test@example.com",
		PasswordHash: "hashed-password",
	}

	err := repo.Create(context.Background(), user)

	assert.NoError(t, err)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", user.ID)
}

func TestUserRepository_Create_Duplicate(t *testing.T) {
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		return fakeRow{
			scanFn: func(dest ...any) error {
				return &pgconn.PgError{Code: "23505"}
			},
		}
	}

	repo := NewUserRepository(db)

	user := &model.User{
		Email:        "test@example.com",
		PasswordHash: "hashed-password",
	}

	err := repo.Create(context.Background(), user)

	assert.ErrorIs(t, err, errs.ErrUserAlreadyExists)
}

func TestUserRepository_GetByEmail(t *testing.T) {
	now := time.Now().UTC()
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		assert.Contains(t, sql, "FROM users")
		assert.Equal(t, "test@example.com", args[0])
		return fakeRow{
			scanFn: func(dest ...any) error {
				*(dest[0].(*string)) = "550e8400-e29b-41d4-a716-446655440000"
				*(dest[1].(*string)) = "test@example.com"
				*(dest[2].(*string)) = "hashed-password"
				*(dest[3].(*time.Time)) = now
				*(dest[4].(*time.Time)) = now
				return nil
			},
		}
	}

	repo := NewUserRepository(db)

	user, err := repo.GetByEmail(context.Background(), "test@example.com")

	assert.NoError(t, err)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "hashed-password", user.PasswordHash)
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		return fakeRow{
			scanFn: func(dest ...any) error {
				return pgx.ErrNoRows
			},
		}
	}

	repo := NewUserRepository(db)

	user, err := repo.GetByEmail(context.Background(), "missing@example.com")

	assert.Nil(t, user)
	assert.ErrorIs(t, err, errs.ErrUserNotFound)
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		return fakeRow{
			scanFn: func(dest ...any) error {
				return pgx.ErrNoRows
			},
		}
	}

	repo := NewUserRepository(db)

	user, err := repo.GetByID(context.Background(), "missing-id")

	assert.Nil(t, user)
	assert.ErrorIs(t, err, errs.ErrUserNotFound)
}
