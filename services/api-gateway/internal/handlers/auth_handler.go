package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mahirjain10/PrismCast/pkg/rhttp"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/domain"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/models"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (authHandler *AuthHandler) Register() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var user models.RegisterUserReq
		if err := c.BindJSON(&user); err != nil {
			rhttp.SendResponse(c, http.StatusBadRequest, "error parsing json", nil, nil)
			return
		}
		if err := authHandler.authService.RegisterUser(ctx, &user); err != nil {
			if errors.Is(err, domain.ErrUserAlreadyRegistered) {
				rhttp.SendResponse(c, http.StatusBadRequest, err.Error(), nil, nil)
				return
			} else {
				log.Printf("register: %v", err)
				rhttp.SendResponse(c, http.StatusInternalServerError, "internal server error", nil, nil)
				return
			}
		}
		rhttp.SendResponse(c, http.StatusCreated, "user created", nil, nil)
	}
}

func (authHandler *AuthHandler) Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var user models.RegisterUserReq
		if err := c.BindJSON(&user); err != nil {
			rhttp.SendResponse(c, http.StatusBadRequest, "error parsing json", nil, nil)
			return
		}
		if _, err := authHandler.authService.LoginUser(ctx, &user); err != nil {
			if errors.Is(err, domain.ErrUserNotFound) {
				rhttp.SendResponse(c, http.StatusNotFound, err.Error(), nil, nil)
				return
			} else if errors.Is(err, domain.ErrPasswordMismatch) {
				rhttp.SendResponse(c, http.StatusBadRequest, err.Error(), nil, nil)
				return
			} else {
				rhttp.SendResponse(c, http.StatusInternalServerError, "internal server error", nil, nil)
				return
			}
		}
		rhttp.SendResponse(c, http.StatusOK, "login succesfull", nil, nil)
	}
}
