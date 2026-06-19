package router

import (
	"github.com/TejendraSinghBhandari/loksewa/internal/api/http/v1/middleware"
	controllerPorts "github.com/TejendraSinghBhandari/loksewa/internal/ports/controller"
	routerPorts "github.com/TejendraSinghBhandari/loksewa/internal/ports/router"
	"github.com/gin-gonic/gin"
)

type AuthRouter struct {
	authController controllerPorts.IAuthController
	authMiddleware middleware.IAuthMiddleware
}

func WithAuthRouter(ac controllerPorts.IAuthController, am middleware.IAuthMiddleware) routerPorts.IRouter {
	return &AuthRouter{
		authController: ac,
		authMiddleware: am,
	}
}

func (a *AuthRouter) Register(r *gin.RouterGroup) {
	authGroup := r.Group("/auth")
	authGroup.GET("/me", a.authMiddleware.JWTAuth(), a.authController.Me)
	authGroup.POST("/refresh-token", a.authController.ExchangeAccessToken)
	authGroup.POST("/logout", a.authMiddleware.JWTAuth(), a.authController.Logout)
}
