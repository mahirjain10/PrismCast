package postgres

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InitPostgres(parentCtx context.Context, dbUrl string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(parentCtx, 30*time.Second)
	defer cancel()
	conn, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		return nil, fmt.Errorf("error while connecting to db: %v", err)
	}
	if err = conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("error while pinging db: %v", err)
	}
	log.Println("Connected to DB successfully")
	return conn, nil
}
