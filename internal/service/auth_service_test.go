package service

import (
	"context"
	"testing"
	"time"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/errs"
	"portfolio-rebalancer/internal/model"
	"portfolio-rebalancer/test/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthService_Signup(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	passwordManager := new(mocks.MockPasswordManager)
	jwtManager := new(mocks.MockJWTManager)

	svc := NewAuthService(userRepo, passwordManager, jwtManager, time.Minute).(*authService)

	req := dto.SignupRequest{
		Email:    "test@example.com",
		Password: "Password@123",
	}

	passwordManager.On("Hash", req.Password).Return("hashed", nil)
	userRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.User")).Run(func(args mock.Arguments) {
		u := args.Get(1).(*model.User)
		u.ID = "user-1"
	}).Return(nil)
	jwtManager.On("GenerateToken", "user-1", req.Email, time.Minute).Return("token", nil)

	resp, err := svc.Signup(context.Background(), req)

	assert.NoError(t, err)
	assert.Equal(t, "token", resp.AccessToken)
	assert.Equal(t, "user-1", resp.UserID)
	assert.Equal(t, req.Email, resp.Email)

	passwordManager.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	jwtManager.AssertExpectations(t)
}

func TestAuthService_Login_Success(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	passwordManager := new(mocks.MockPasswordManager)
	jwtManager := new(mocks.MockJWTManager)

	svc := NewAuthService(userRepo, passwordManager, jwtManager, time.Minute).(*authService)

	req := dto.LoginRequest{
		Email:    "test@example.com",
		Password: "Password@123",
	}

	user := &model.User{
		ID:           "user-1",
		Email:        req.Email,
		PasswordHash: "hashed",
	}

	userRepo.On("GetByEmail", mock.Anything, req.Email).Return(user, nil)
	passwordManager.On("Compare", "hashed", req.Password).Return(nil)
	jwtManager.On("GenerateToken", user.ID, user.Email, time.Minute).Return("token", nil)

	resp, err := svc.Login(context.Background(), req)

	assert.NoError(t, err)
	assert.Equal(t, "token", resp.AccessToken)
	assert.Equal(t, user.ID, resp.UserID)
	assert.Equal(t, user.Email, resp.Email)

	userRepo.AssertExpectations(t)
	passwordManager.AssertExpectations(t)
	jwtManager.AssertExpectations(t)
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	passwordManager := new(mocks.MockPasswordManager)
	jwtManager := new(mocks.MockJWTManager)

	svc := NewAuthService(userRepo, passwordManager, jwtManager, time.Minute).(*authService)

	req := dto.LoginRequest{
		Email:    "test@example.com",
		Password: "Password@123",
	}

	userRepo.On("GetByEmail", mock.Anything, req.Email).Return((*model.User)(nil), errs.ErrUserNotFound)

	resp, err := svc.Login(context.Background(), req)

	assert.Nil(t, resp)
	assert.ErrorIs(t, err, errs.ErrInvalidCredentials)

	userRepo.AssertExpectations(t)
}

func TestAuthService_Login_InvalidPassword(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	passwordManager := new(mocks.MockPasswordManager)
	jwtManager := new(mocks.MockJWTManager)

	svc := NewAuthService(userRepo, passwordManager, jwtManager, time.Minute).(*authService)

	req := dto.LoginRequest{
		Email:    "test@example.com",
		Password: "Password@123",
	}

	user := &model.User{
		ID:           "user-1",
		Email:        req.Email,
		PasswordHash: "hashed",
	}

	userRepo.On("GetByEmail", mock.Anything, req.Email).Return(user, nil)
	passwordManager.On("Compare", "hashed", req.Password).Return(assert.AnError)

	resp, err := svc.Login(context.Background(), req)

	assert.Nil(t, resp)
	assert.ErrorIs(t, err, errs.ErrInvalidCredentials)

	userRepo.AssertExpectations(t)
	passwordManager.AssertExpectations(t)
}

func TestAuthService_Signup_HashError(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	passwordManager := new(mocks.MockPasswordManager)
	jwtManager := new(mocks.MockJWTManager)

	svc := NewAuthService(userRepo, passwordManager, jwtManager, time.Minute).(*authService)

	req := dto.SignupRequest{
		Email:    "test@example.com",
		Password: "Password@123",
	}

	passwordManager.On("Hash", req.Password).Return("", assert.AnError)

	resp, err := svc.Signup(context.Background(), req)

	assert.Nil(t, resp)
	assert.Error(t, err)

	passwordManager.AssertExpectations(t)
}
