package service

import (
	"context"
	"time"

	"portfolio-rebalancer/internal/auth"
	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/model"
	"portfolio-rebalancer/internal/repository"
)

type AuthService interface {
	Signup(ctx context.Context, req dto.SignupRequest) (*dto.AuthResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
}

type authService struct {
	userRepo        repository.UserRepository
	passwordManager auth.PasswordManager
	jwtManager      auth.JWTManager
	tokenTTL        time.Duration
}

func NewAuthService(
	userRepo repository.UserRepository,
	passwordManager auth.PasswordManager,
	jwtManager auth.JWTManager,
	tokenTTL time.Duration,
) AuthService {
	return &authService{
		userRepo:        userRepo,
		passwordManager: passwordManager,
		jwtManager:      jwtManager,
		tokenTTL:        tokenTTL,
	}
}

func (s *authService) Signup(ctx context.Context, req dto.SignupRequest) (*dto.AuthResponse, error) {
	hashedPassword, err := s.passwordManager.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	token, err := s.jwtManager.GenerateToken(user.ID, user.Email, s.tokenTTL)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		AccessToken: token,
		UserID:      user.ID,
		Email:       user.Email,
	}, nil
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if err == errs.ErrUserNotFound {
			return nil, errs.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := s.passwordManager.Compare(user.PasswordHash, req.Password); err != nil {
		return nil, errs.ErrInvalidCredentials
	}

	token, err := s.jwtManager.GenerateToken(user.ID, user.Email, s.tokenTTL)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		AccessToken: token,
		UserID:      user.ID,
		Email:       user.Email,
	}, nil
}
