package middleware

import (
	"fmt"
	"time"

	logger "github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"github.com/gin-gonic/gin"
)

func APILogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()
		c.Next()
		duration := time.Since(t)
		statusCode := c.Writer.Status()
		bytesWritten := c.Writer.Size()

		ctx := c.Request.Context()
		logger.Get().Info(ctx, fmt.Sprintf(
			"Method: %s | Endpoint: %s | Status: %d | Time taken: %d ms | Response size: %d bytes",
			c.Request.Method,
			c.Request.URL.Path,
			statusCode,
			duration.Microseconds(),
			bytesWritten,
		))
	}
}
