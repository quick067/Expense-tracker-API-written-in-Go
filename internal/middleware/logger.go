package middleware

import (
	"expense-tracker/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func LoggerMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		responseStatus := c.Writer.Status()
		requestMethod := c.Request.Method
		URLpath := c.Request.URL.Path

		logger.Log.Info(
			"Incoming request:",
			zap.Int("status", responseStatus),
			zap.String("method", requestMethod),
			zap.String("path", URLpath),
			zap.Duration("duration", duration))
	})
}
