package queue

import "portfolio-rebalancer/internal/model"

type RebalanceRequestedEvent struct {
	RequestID     string              `json:"request_id"`
	UserID        string              `json:"user_id"`
	NewAllocation model.AllocationMap `json:"new_allocation"`
}
