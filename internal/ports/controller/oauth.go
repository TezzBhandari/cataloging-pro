package ports

import "github.com/gin-gonic/gin"

type IOAuthController interface {
	Initiate(c *gin.Context)
	Callback(c *gin.Context)
}
