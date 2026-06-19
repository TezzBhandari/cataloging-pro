package ports

import "github.com/gin-gonic/gin"

// Every router should implement this interface
type IRouter interface {
	Register(r *gin.RouterGroup)
}
