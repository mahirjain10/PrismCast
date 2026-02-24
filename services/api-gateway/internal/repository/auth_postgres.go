package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/models"
)

type authRepo struct {
	pgPool *pgxpool.Pool
}

func NewAuthRepo(pgPool *pgxpool.Pool) *authRepo {
	return &authRepo{pgPool: pgPool}
}

// Repository talks with database
func (authRepo *authRepo) CreateUser(ctx context.Context, registerUser *models.RegisterUserReq) error {
	sqlCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	const query = `INSERT INTO users (email, password) VALUES ($1,$2) `
	commandTag, err := authRepo.pgPool.Exec(sqlCtx, query, registerUser.Email, registerUser.Password)
	if err != nil {
		log.Println("create user: ", err)
		return err
	}

	if commandTag.RowsAffected() != 1 {
		return fmt.Errorf("unexpected rows affected: %d", commandTag.RowsAffected())
	}

	return nil
}

// Return pointer
func (authRepo *authRepo) GetUser(ctx context.Context, email string) (*models.User, error) {
	sqlCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var user models.User
	const query = `SELECT id, email, password, created_at, updated_at FROM users WHERE email = $1`
	err := authRepo.pgPool.QueryRow(sqlCtx, query, email).Scan(&user.ID, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		log.Println("get user: ", err)
		return nil, err
	}

	return &user, nil
}
