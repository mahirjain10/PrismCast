package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mahirjain10/PrismCast/pkg/postgres"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/config"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/handlers"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/repository"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/router"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/service"
)

type App struct {
	config   config.Config
	PgClient *pgxpool.Pool
}

func NewApp(pgClient *pgxpool.Pool, config config.Config) *App {
	return &App{PgClient: pgClient, config: config}
}

func main() {
	ginRouter := gin.Default()

	ctx := context.Background()
	config := config.LoadEnv()
	// postgres://username:password@host:port/database?sslmode=disable
	dbUrl := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable", config.DBUser, config.DBPassword, config.DBHost, config.DBPort, config.DBName)
	postgresPool, err := postgres.InitPostgres(ctx, dbUrl)
	if err != nil {
		log.Println("couldnt connect to postgres db ", err)
	}
	app := NewApp(postgresPool, config)
	// Passing the postgres pool connection
	authRepo := repository.NewAuthRepo(postgresPool)
	// Passing the auth repo
	authService := service.NewAuthService(authRepo)

	authHandler := handlers.NewAuthHandler(authService)
	router.Router(ginRouter, authHandler)

	fmt.Printf("API GATEWAY running on raw: %q\n", app.config.AppPort)
	addr := app.config.AppPort
	ginRouter.Run(addr)
}
