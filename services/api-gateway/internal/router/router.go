package router

import (
	"github.com/gin-gonic/gin"
	"github.com/mahirjain10/PrismCast/services/api-gateway/internal/handlers"
)

func Router(router *gin.Engine, authHandler *handlers.AuthHandler) {
	v1 := router.Group("api/v1")
	v1.POST("/register", authHandler.Register())
	v1.POST("/login", authHandler.Login())
}
