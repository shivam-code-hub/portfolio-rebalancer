package errs

import "errors"

var (
	ErrInvalidRequest            = errors.New("invalid request")
	ErrUnauthorized              = errors.New("unauthorized")
	ErrInvalidCredentials        = errors.New("invalid credentials")
	ErrUserAlreadyExists         = errors.New("user already exists")
	ErrUserNotFound              = errors.New("user not found")
	ErrPortfolioExists           = errors.New("portfolio already exists")
	ErrPortfolioNotFound         = errors.New("portfolio not found")
	ErrInvalidAllocation         = errors.New("invalid allocation")
	ErrRebalanceJobNotFound      = errors.New("rebalance job not found")
	ErrRebalanceJobAlreadyExists = errors.New("rebalance job already exists")
	ErrInternal                  = errors.New("internal server error")
)
