package dto

import "portfolio-rebalancer/internal/model"

type CreatePortfolioRequest struct {
	UserID     string              `json:"user_id" binding:"required,uuid"`
	Allocation model.AllocationMap `json:"allocation" binding:"required"`
}

type PortfolioResponse struct {
	ID         string              `json:"id"`
	UserID     string              `json:"user_id"`
	Allocation model.AllocationMap `json:"allocation"`
	CreatedAt  string              `json:"created_at"`
	UpdatedAt  string              `json:"updated_at"`
}
