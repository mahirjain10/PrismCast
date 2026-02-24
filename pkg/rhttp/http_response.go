package rhttp

import (
	"github.com/gin-gonic/gin"
)

func SendResponse(c *gin.Context, statusCode int, message string, data map[string]any, error error) {
	c.JSON(statusCode, gin.H{
		"statusCode": statusCode,
		"message":    message,
		"data":       data,
		"error":      error,
	})
}
