package ports

import "github.com/gin-gonic/gin"

type IAuthController interface {
	Me(c *gin.Context)
	ExchangeAccessToken(c *gin.Context)
	Logout(c *gin.Context)
}
