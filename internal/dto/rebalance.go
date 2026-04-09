package dto

import "portfolio-rebalancer/internal/model"

type RebalanceRequest struct {
	UserID        string              `json:"user_id" binding:"required,uuid"`
	NewAllocation model.AllocationMap `json:"new_allocation" binding:"required"`
}

type RebalanceAsyncResponse struct {
	RequestID string `json:"request_id"`
	Status    string `json:"status"`
}

type RebalanceTransactionResponse struct {
	ID               string  `json:"id"`
	UserID           string  `json:"user_id"`
	RequestID        string  `json:"request_id"`
	Action           string  `json:"action"`
	Asset            string  `json:"asset"`
	RebalancePercent float64 `json:"rebalance_percent"`
	CreatedAt        string  `json:"created_at"`
}

type RebalanceJobResponse struct {
	RequestID   string `json:"request_id"`
	UserID      string `json:"user_id"`
	Status      string `json:"status"`
	ErrorReason string `json:"error_reason,omitempty"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}
