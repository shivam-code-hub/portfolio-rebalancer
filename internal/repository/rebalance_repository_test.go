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

type fakeTx struct {
	queryRowFn func(ctx context.Context, sql string, args ...any) Row
	queryFn    func(ctx context.Context, sql string, args ...any) (Rows, error)
	execFn     func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	commitFn   func(ctx context.Context) error
	rollbackFn func(ctx context.Context) error
}

func (f *fakeTx) QueryRow(ctx context.Context, sql string, args ...any) Row {
	if f.queryRowFn != nil {
		return f.queryRowFn(ctx, sql, args...)
	}
	return fakeRow{
		scanFn: func(dest ...any) error { return nil },
	}
}

func (f *fakeTx) Query(ctx context.Context, sql string, args ...any) (Rows, error) {
	if f.queryFn != nil {
		return f.queryFn(ctx, sql, args...)
	}
	return &fakeRows{}, nil
}

func (f *fakeTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if f.execFn != nil {
		return f.execFn(ctx, sql, args...)
	}
	return pgconn.CommandTag{}, nil
}

func (f *fakeTx) Commit(ctx context.Context) error {
	if f.commitFn != nil {
		return f.commitFn(ctx)
	}
	return nil
}

func (f *fakeTx) Rollback(ctx context.Context) error {
	if f.rollbackFn != nil {
		return f.rollbackFn(ctx)
	}
	return nil
}

type fakeRows struct {
	idx    int
	values [][]any
	errFn  error
}

func (r *fakeRows) Next() bool {
	return r.idx < len(r.values)
}

func (r *fakeRows) Scan(dest ...any) error {
	row := r.values[r.idx]

	for i := range dest {
		switch d := dest[i].(type) {
		case *string:
			*d = row[i].(string)
		case *model.RebalanceAction:
			*d = row[i].(model.RebalanceAction)
		case *float64:
			*d = row[i].(float64)
		case *time.Time:
			*d = row[i].(time.Time)
		}
	}

	r.idx++
	return nil
}

func (r *fakeRows) Close() {}

func (r *fakeRows) Err() error {
	return r.errFn
}

func TestRebalanceRepository_CreateJob(t *testing.T) {
	now := time.Now().UTC()
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		assert.Contains(t, sql, "INSERT INTO rebalance_jobs")
		assert.Len(t, args, 4)
		assert.Equal(t, "request-1", args[0])
		assert.Equal(t, "user-1", args[1])
		assert.Equal(t, model.RebalanceJobPending, args[2])
		assert.Equal(t, "", args[3])

		return fakeRow{
			scanFn: func(dest ...any) error {
				*(dest[0].(*string)) = "job-1"
				*(dest[1].(*time.Time)) = now
				*(dest[2].(*time.Time)) = now
				return nil
			},
		}
	}

	repo := NewRebalanceRepository(db)

	job := &model.RebalanceJob{
		RequestID:   "request-1",
		UserID:      "user-1",
		Status:      model.RebalanceJobPending,
		ErrorReason: "",
	}

	err := repo.CreateJob(context.Background(), job)

	assert.NoError(t, err)
	assert.Equal(t, "job-1", job.ID)
	assert.Equal(t, now, job.CreatedAt)
	assert.Equal(t, now, job.UpdatedAt)
}

func TestRebalanceRepository_UpdateJobStatus(t *testing.T) {
	called := false
	db := &fakeDB{}
	db.execFn = func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
		called = true
		assert.Contains(t, sql, "UPDATE rebalance_jobs")
		assert.Equal(t, "request-1", args[0])
		assert.Equal(t, model.RebalanceJobCompleted, args[1])
		assert.Equal(t, "", args[2])
		return pgconn.NewCommandTag("UPDATE 1"), nil
	}

	repo := NewRebalanceRepository(db)

	err := repo.UpdateJobStatus(
		context.Background(),
		"request-1",
		model.RebalanceJobCompleted,
		"",
	)

	assert.NoError(t, err)
	assert.True(t, called)
}

func TestRebalanceRepository_UpdateJobStatus_NotFound(t *testing.T) {
	called := false
	db := &fakeDB{}
	db.execFn = func(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
		called = true
		assert.Contains(t, sql, "UPDATE rebalance_jobs")
		assert.Equal(t, "request-1", args[0])
		assert.Equal(t, model.RebalanceJobCompleted, args[1])
		assert.Equal(t, "", args[2])
		return pgconn.CommandTag{}, nil
	}

	repo := NewRebalanceRepository(db)

	err := repo.UpdateJobStatus(
		context.Background(),
		"request-1",
		model.RebalanceJobCompleted,
		"",
	)

	assert.ErrorIs(t, err, errs.ErrRebalanceJobNotFound)
	assert.True(t, called)
}

func TestRebalanceRepository_GetJobByRequestID(t *testing.T) {
	now := time.Now().UTC()
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		assert.Contains(t, sql, "FROM rebalance_jobs")
		assert.Equal(t, "request-1", args[0])

		return fakeRow{
			scanFn: func(dest ...any) error {
				*(dest[0].(*string)) = "job-1"
				*(dest[1].(*string)) = "request-1"
				*(dest[2].(*string)) = "user-1"
				*(dest[3].(*model.RebalanceJobStatus)) = model.RebalanceJobCompleted
				*(dest[4].(*string)) = ""
				*(dest[5].(*time.Time)) = now
				*(dest[6].(*time.Time)) = now
				return nil
			},
		}
	}

	repo := NewRebalanceRepository(db)

	job, err := repo.GetJobByRequestID(context.Background(), "request-1")

	assert.NoError(t, err)
	assert.NotNil(t, job)
	assert.Equal(t, "job-1", job.ID)
	assert.Equal(t, "request-1", job.RequestID)
	assert.Equal(t, "user-1", job.UserID)
	assert.Equal(t, model.RebalanceJobCompleted, job.Status)
	assert.Equal(t, "", job.ErrorReason)
	assert.Equal(t, now, job.CreatedAt)
	assert.Equal(t, now, job.UpdatedAt)
}

func TestRebalanceRepository_GetJobByRequestID_NotFound(t *testing.T) {
	db := &fakeDB{}
	db.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		return fakeRow{
			scanFn: func(dest ...any) error {
				return pgx.ErrNoRows
			},
		}
	}

	repo := NewRebalanceRepository(db)

	job, err := repo.GetJobByRequestID(context.Background(), "missing-request")

	assert.Nil(t, job)
	assert.ErrorIs(t, err, errs.ErrRebalanceJobNotFound)
}

func TestRebalanceRepository_CreateTransactions(t *testing.T) {
	tx := &fakeTx{}
	beginCalled := false
	commitCalled := false
	rollbackCalled := false
	queryRowCount := 0
	now := time.Now().UTC()

	tx.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		queryRowCount++
		assert.Contains(t, sql, "INSERT INTO rebalance_transactions")
		assert.Len(t, args, 5)
		assert.Equal(t, "user-1", args[0])
		assert.Equal(t, "request-1", args[1])

		return fakeRow{
			scanFn: func(dest ...any) error {
				*(dest[0].(*string)) = "tx-id"
				*(dest[1].(*time.Time)) = now
				return nil
			},
		}
	}

	tx.commitFn = func(ctx context.Context) error {
		commitCalled = true
		return nil
	}

	tx.rollbackFn = func(ctx context.Context) error {
		rollbackCalled = true
		return nil
	}

	db := &fakeDB{}
	db.beginFn = func(ctx context.Context) (Tx, error) {
		beginCalled = true
		return tx, nil
	}

	repo := NewRebalanceRepository(db)

	transactions := []model.RebalanceTransaction{
		{
			UserID:           "user-1",
			RequestID:        "request-1",
			Action:           model.RebalanceActionSell,
			Asset:            "stocks",
			RebalancePercent: 10.5,
		},
		{
			UserID:           "user-1",
			RequestID:        "request-1",
			Action:           model.RebalanceActionBuy,
			Asset:            "bonds",
			RebalancePercent: 10.5,
		},
	}

	err := repo.CreateTransactions(context.Background(), transactions)

	assert.NoError(t, err)
	assert.True(t, beginCalled)
	assert.True(t, commitCalled)
	assert.Equal(t, 2, queryRowCount)
	assert.Equal(t, "tx-id", transactions[0].ID)
	assert.Equal(t, now, transactions[0].CreatedAt)
	assert.True(t, rollbackCalled)
}

func TestRebalanceRepository_CreateTransactions_QueryRowError(t *testing.T) {
	tx := &fakeTx{}
	commitCalled := false
	rollbackCalled := false

	tx.queryRowFn = func(ctx context.Context, sql string, args ...any) Row {
		return fakeRow{
			scanFn: func(dest ...any) error {
				return assert.AnError
			},
		}
	}

	tx.commitFn = func(ctx context.Context) error {
		commitCalled = true
		return nil
	}

	tx.rollbackFn = func(ctx context.Context) error {
		rollbackCalled = true
		return nil
	}

	db := &fakeDB{}
	db.beginFn = func(ctx context.Context) (Tx, error) {
		return tx, nil
	}

	repo := NewRebalanceRepository(db)

	transactions := []model.RebalanceTransaction{
		{
			UserID:           "user-1",
			RequestID:        "request-1",
			Action:           model.RebalanceActionSell,
			Asset:            "stocks",
			RebalancePercent: 10.5,
		},
	}

	err := repo.CreateTransactions(context.Background(), transactions)

	assert.Error(t, err)
	assert.False(t, commitCalled)
	assert.True(t, rollbackCalled)
}

func TestRebalanceRepository_GetTransactionsByUserID(t *testing.T) {
	now := time.Now().UTC()
	db := &fakeDB{}
	db.queryFn = func(ctx context.Context, sql string, args ...any) (Rows, error) {
		assert.Contains(t, sql, "FROM rebalance_transactions")
		assert.Equal(t, "user-1", args[0])

		return &fakeRows{
			values: [][]any{
				{"tx-1", "user-1", "request-1", model.RebalanceActionSell, "stocks", 10.5, now},
				{"tx-2", "user-1", "request-1", model.RebalanceActionBuy, "bonds", 5.25, now},
			},
		}, nil
	}

	repo := NewRebalanceRepository(db)

	transactions, err := repo.GetTransactionsByUserID(context.Background(), "user-1")

	assert.NoError(t, err)
	assert.Len(t, transactions, 2)
	assert.Equal(t, "tx-1", transactions[0].ID)
	assert.Equal(t, "user-1", transactions[0].UserID)
	assert.Equal(t, "request-1", transactions[0].RequestID)
	assert.Equal(t, model.RebalanceActionSell, transactions[0].Action)
	assert.Equal(t, "stocks", transactions[0].Asset)
	assert.Equal(t, 10.5, transactions[0].RebalancePercent)
	assert.Equal(t, "tx-2", transactions[1].ID)
	assert.Equal(t, model.RebalanceActionBuy, transactions[1].Action)
	assert.Equal(t, "bonds", transactions[1].Asset)
	assert.Equal(t, 5.25, transactions[1].RebalancePercent)
}

func TestRebalanceRepository_GetTransactionsByUserID_Empty(t *testing.T) {
	db := &fakeDB{}
	db.queryFn = func(ctx context.Context, sql string, args ...any) (Rows, error) {
		return &fakeRows{values: [][]any{}}, nil
	}

	repo := NewRebalanceRepository(db)

	transactions, err := repo.GetTransactionsByUserID(context.Background(), "user-1")

	assert.NoError(t, err)
	assert.Len(t, transactions, 0)
}
