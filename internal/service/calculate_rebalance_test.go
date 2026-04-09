package service

import (
	"testing"

	"portfolio-rebalancer/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// helper: build a map of asset → transaction from a slice so tests can assert on individual assets without caring about slice order.
func txMap(txs []model.RebalanceTransaction) map[string]model.RebalanceTransaction {
	m := make(map[string]model.RebalanceTransaction, len(txs))
	for _, tx := range txs {
		m[tx.Asset] = tx
	}
	return m
}

func TestCalculateRebalanceTransactions_TypicalRebalance(t *testing.T) {
	// stocks drifted up 10%, bonds drifted down 10%, gold unchanged.
	// Expected: SELL 10% stocks, BUY 10% bonds, no transaction for gold.
	target := model.AllocationMap{"stocks": 60, "bonds": 30, "gold": 10}
	current := model.AllocationMap{"stocks": 70, "bonds": 20, "gold": 10}

	txs := calculateRebalanceTransactions("u1", "r1", target, current)

	require.Len(t, txs, 2)
	m := txMap(txs)

	assert.Equal(t, model.RebalanceActionSell, m["stocks"].Action)
	assert.Equal(t, 10.0, m["stocks"].RebalancePercent)

	assert.Equal(t, model.RebalanceActionBuy, m["bonds"].Action)
	assert.Equal(t, 10.0, m["bonds"].RebalancePercent)

	_, goldPresent := m["gold"]
	assert.False(t, goldPresent, "no transaction expected when delta is zero")
}

func TestCalculateRebalanceTransactions_AlreadyBalanced(t *testing.T) {
	// current equals target exactly — nothing to do.
	allocation := model.AllocationMap{"stocks": 60, "bonds": 30, "gold": 10}

	txs := calculateRebalanceTransactions("u1", "r1", allocation, allocation)

	assert.Empty(t, txs, "no transactions expected when portfolio is already at target")
}

func TestCalculateRebalanceTransactions_AssetOnlyInTarget(t *testing.T) {
	// "crypto" is in the target but absent from current (treated as 0%).
	// The portfolio needs to BUY 20% crypto, funded by selling 20% stocks.
	target := model.AllocationMap{"stocks": 80, "crypto": 20}
	current := model.AllocationMap{"stocks": 100}

	txs := calculateRebalanceTransactions("u1", "r1", target, current)

	require.Len(t, txs, 2)
	m := txMap(txs)

	assert.Equal(t, model.RebalanceActionBuy, m["crypto"].Action)
	assert.Equal(t, 20.0, m["crypto"].RebalancePercent)

	assert.Equal(t, model.RebalanceActionSell, m["stocks"].Action)
	assert.Equal(t, 20.0, m["stocks"].RebalancePercent)
}

func TestCalculateRebalanceTransactions_AssetOnlyInCurrent(t *testing.T) {
	// "crypto" exists in current but not in the original target.
	// The full current percentage should be sold.
	target := model.AllocationMap{"stocks": 100}
	current := model.AllocationMap{"stocks": 80, "crypto": 20}

	txs := calculateRebalanceTransactions("u1", "r1", target, current)

	require.Len(t, txs, 2)
	m := txMap(txs)

	assert.Equal(t, model.RebalanceActionSell, m["crypto"].Action)
	assert.Equal(t, 20.0, m["crypto"].RebalancePercent)

	assert.Equal(t, model.RebalanceActionBuy, m["stocks"].Action)
	assert.Equal(t, 20.0, m["stocks"].RebalancePercent)
}

func TestCalculateRebalanceTransactions_WithinToleranceNoTransaction(t *testing.T) {
	// Delta of 0.00005 is below the allocationTolerance (0.0001) — should be skipped.
	target := model.AllocationMap{"stocks": 60.00005, "bonds": 39.99995}
	current := model.AllocationMap{"stocks": 60, "bonds": 40}

	txs := calculateRebalanceTransactions("u1", "r1", target, current)

	assert.Empty(t, txs, "deltas within tolerance should not produce transactions")
}

func TestCalculateRebalanceTransactions_ExactlyAtToleranceBoundary(t *testing.T) {
	// IEEE 754 means 60.0001 - 60.0 does not produce exactly 0.0001; the
	// computed diff is ~0.00010000000000331966, which is strictly greater than
	// allocationTolerance (0.0001), so transactions ARE generated.
	// This test documents that real boundary behaviour rather than asserting
	// an idealised "exactly equal → skip" rule that floating-point arithmetic
	// cannot guarantee.
	target := model.AllocationMap{"stocks": 60.0001, "bonds": 39.9999}
	current := model.AllocationMap{"stocks": 60, "bonds": 40}

	txs := calculateRebalanceTransactions("u1", "r1", target, current)

	require.Len(t, txs, 2, "float64 subtraction lifts the delta just above tolerance, so both assets produce transactions")
	m := txMap(txs)
	assert.Equal(t, model.RebalanceActionBuy, m["stocks"].Action)
	assert.Equal(t, model.RebalanceActionSell, m["bonds"].Action)
}

func TestCalculateRebalanceTransactions_JustAboveTolerance(t *testing.T) {
	// Delta of 0.00011 is just above allocationTolerance — should generate transactions.
	target := model.AllocationMap{"stocks": 60.00011, "bonds": 39.99989}
	current := model.AllocationMap{"stocks": 60, "bonds": 40}

	txs := calculateRebalanceTransactions("u1", "r1", target, current)

	require.Len(t, txs, 2)
	m := txMap(txs)

	assert.Equal(t, model.RebalanceActionBuy, m["stocks"].Action)
	assert.Equal(t, model.RebalanceActionSell, m["bonds"].Action)
}

func TestCalculateRebalanceTransactions_MultipleAssets(t *testing.T) {
	// Five-asset portfolio with mixed buy/sell/no-op across all assets.
	target := model.AllocationMap{
		"stocks":      40,
		"bonds":       30,
		"gold":        15,
		"realestate":  10,
		"commodities": 5,
	}
	current := model.AllocationMap{
		"stocks":      50, // drifted +10 → SELL 10
		"bonds":       25, // drifted -5  → BUY 5
		"gold":        15, // unchanged   → none
		"realestate":  5,  // drifted -5  → BUY 5
		"commodities": 5,  // unchanged   → none
	}

	txs := calculateRebalanceTransactions("u1", "r1", target, current)

	require.Len(t, txs, 3)
	m := txMap(txs)

	assert.Equal(t, model.RebalanceActionSell, m["stocks"].Action)
	assert.InDelta(t, 10.0, m["stocks"].RebalancePercent, 0.0001)

	assert.Equal(t, model.RebalanceActionBuy, m["bonds"].Action)
	assert.InDelta(t, 5.0, m["bonds"].RebalancePercent, 0.0001)

	assert.Equal(t, model.RebalanceActionBuy, m["realestate"].Action)
	assert.InDelta(t, 5.0, m["realestate"].RebalancePercent, 0.0001)

	_, goldPresent := m["gold"]
	assert.False(t, goldPresent)
	_, commPresent := m["commodities"]
	assert.False(t, commPresent)
}

func TestCalculateRebalanceTransactions_FieldsPopulatedCorrectly(t *testing.T) {
	// Verify that userID and requestID are threaded into every transaction record.
	target := model.AllocationMap{"stocks": 60, "bonds": 40}
	current := model.AllocationMap{"stocks": 70, "bonds": 30}

	txs := calculateRebalanceTransactions("user-abc", "req-xyz", target, current)

	for _, tx := range txs {
		assert.Equal(t, "user-abc", tx.UserID)
		assert.Equal(t, "req-xyz", tx.RequestID)
		assert.NotEmpty(t, tx.Asset)
		assert.NotZero(t, tx.RebalancePercent)
	}
}

func TestCalculateRebalanceTransactions_RebalancePercentIsAlwaysPositive(t *testing.T) {
	// SELL transactions must store a positive percentage (the magnitude of the delta),
	// not a negative value.
	target := model.AllocationMap{"stocks": 50, "bonds": 50}
	current := model.AllocationMap{"stocks": 80, "bonds": 20}

	txs := calculateRebalanceTransactions("u1", "r1", target, current)

	for _, tx := range txs {
		assert.Greater(t, tx.RebalancePercent, 0.0,
			"RebalancePercent must always be positive regardless of action direction")
	}
}
