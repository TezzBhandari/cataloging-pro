package middleware

import (
	"fmt"
	"runtime/debug"

	"github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/TejendraSinghBhandari/loksewa/internal/framework"
	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"github.com/gin-gonic/gin"
)

// GlobalRecoverMiddleware captures and logs stack traces for debugging
func GlobalRecoverMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Log the error and stack trace
				ctx := c.Request.Context()
				logger.Get().Error(ctx, fmt.Sprintf("Panic recovered: %s\nStack trace: %s", err, debug.Stack()))

				// Respond with an internal server error
				appErr := errors.InternalServerError("StackTraceMiddleware", fmt.Errorf("something went wrong: %v", err))
				framework.WriteErrResponse(c, appErr)
				c.Abort()
			}
		}()

		c.Next()
	}
}
