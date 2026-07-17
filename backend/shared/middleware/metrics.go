package middleware

import (
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	totalRequests   atomic.Int64
	activeRequests  atomic.Int64
	startupTime     = time.Now()
)

func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		totalRequests.Add(1)
		activeRequests.Add(1)
		start := time.Now()

		c.Next()

		duration := time.Since(start)
		activeRequests.Add(-1)

		c.Set("request_duration", duration)
		c.Set("response_status", c.Writer.Status())
	}
}

func GetMetricsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"uptime_seconds":  time.Since(startupTime).Seconds(),
			"total_requests":  totalRequests.Load(),
			"active_requests": activeRequests.Load(),
			"startup_time":    startupTime.Format(time.RFC3339),
		})
	}
}
