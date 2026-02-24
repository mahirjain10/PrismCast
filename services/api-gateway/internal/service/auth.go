package service

import (
	"context"
	"fmt"

	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/domain"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/models"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// Dont use pointer as interfaces are already a reference type
type AuthService struct {
	repo repository.AuthRepository
}

func NewAuthService(repo repository.AuthRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (authService *AuthService) RegisterUser(ctx context.Context, registerRequest *models.RegisterUserReq) error {
	user, err := authService.repo.GetUser(ctx, registerRequest.Email)
	if err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(registerRequest.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	registerRequest.Password = string(hash)
	if user != nil {
		return domain.ErrUserAlreadyRegistered
	}
	err = authService.repo.CreateUser(ctx, registerRequest)
	if err != nil {
		return fmt.Errorf("register user failed: %w", err)
	}
	return nil
}

func (authService *AuthService) LoginUser(ctx context.Context, loginRequest *models.RegisterUserReq) (*models.User, error) {
	user, err := authService.repo.GetUser(ctx, loginRequest.Email)
	// Encountered error
	if err != nil {
		return nil, err
	}
	// No User Found
	if user == nil {
		return nil, domain.ErrUserNotFound
	}
	// Compare the password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginRequest.Password))
	if err != nil {
		return nil, domain.ErrPasswordMismatch
	}
	return user, nil
}
