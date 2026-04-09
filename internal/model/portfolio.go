package model

import "time"

type Portfolio struct {
	ID         string        `json:"id" db:"id"`
	UserID     string        `json:"user_id" db:"user_id"`
	Allocation AllocationMap `json:"allocation" db:"allocation"`
	CreatedAt  time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at" db:"updated_at"`
}

type PortfolioSnapshot struct {
	ID            string        `json:"id" db:"id"`
	UserID        string        `json:"user_id" db:"user_id"`
	NewAllocation AllocationMap `json:"new_allocation" db:"new_allocation"`
	RequestID     string        `json:"request_id" db:"request_id"`
	CreatedAt     time.Time     `json:"created_at" db:"created_at"`
}
