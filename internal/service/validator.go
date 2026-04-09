package service

import (
	"math"
	"strings"

	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/model"
)

const allocationTolerance = 0.0001

func validateAllocation(allocation model.AllocationMap) error {
	if len(allocation) == 0 {
		return errs.ErrInvalidAllocation
	}

	var total float64
	for asset, percent := range allocation {
		if strings.TrimSpace(asset) == "" {
			return errs.ErrInvalidAllocation
		}
		if percent < 0 {
			return errs.ErrInvalidAllocation
		}
		if percent > 100 {
			return errs.ErrInvalidAllocation
		}
		total += percent
	}

	if math.Abs(total-100) > allocationTolerance {
		return errs.ErrInvalidAllocation
	}

	return nil
}
