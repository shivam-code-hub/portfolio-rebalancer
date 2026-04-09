package model

import "time"

type RebalanceAction string
type RebalanceJobStatus string

const (
	RebalanceActionBuy  RebalanceAction = "BUY"
	RebalanceActionSell RebalanceAction = "SELL"

	RebalanceJobPending    RebalanceJobStatus = "PENDING"
	RebalanceJobProcessing RebalanceJobStatus = "PROCESSING"
	RebalanceJobCompleted  RebalanceJobStatus = "COMPLETED"
	RebalanceJobFailed     RebalanceJobStatus = "FAILED"
)

type RebalanceTransaction struct {
	ID               string          `json:"id" db:"id"`
	UserID           string          `json:"user_id" db:"user_id"`
	RequestID        string          `json:"request_id" db:"request_id"`
	Action           RebalanceAction `json:"action" db:"action"`
	Asset            string          `json:"asset" db:"asset"`
	RebalancePercent float64         `json:"rebalance_percent" db:"rebalance_percent"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
}

type RebalanceJob struct {
	ID          string             `json:"id" db:"id"`
	RequestID   string             `json:"request_id" db:"request_id"`
	UserID      string             `json:"user_id" db:"user_id"`
	Status      RebalanceJobStatus `json:"status" db:"status"`
	ErrorReason string             `json:"error_reason,omitempty" db:"error_reason"`
	CreatedAt   time.Time          `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" db:"updated_at"`
}
