package repository

import (
	"context"

	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/models"
)

// Auth Respository
type AuthRepository interface {
	CreateUser(ctx context.Context, registerUser *models.RegisterUserReq) error
	GetUser(ctx context.Context, email string) (*models.User, error)
}
