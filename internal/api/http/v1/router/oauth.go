package router

import (
	"github.com/TejendraSinghBhandari/loksewa/internal/api/http/v1/middleware"
	controllerPorts "github.com/TejendraSinghBhandari/loksewa/internal/ports/controller"
	routerPorts "github.com/TejendraSinghBhandari/loksewa/internal/ports/router"
	"github.com/gin-gonic/gin"
)

type OAuthRouter struct {
	oauth          controllerPorts.IOAuthController
	authMiddleware middleware.IAuthMiddleware
}

func WithOAuthRouter(ac controllerPorts.IOAuthController, am middleware.IAuthMiddleware) routerPorts.IRouter {
	return &OAuthRouter{
		oauth:          ac,
		authMiddleware: am,
	}
}

func (a *OAuthRouter) Register(r *gin.RouterGroup) {
	authGroup := r.Group("/auth/oauth")
	authGroup.POST("/:provider", a.oauth.Initiate)
	authGroup.POST("/callback/:provider/", a.oauth.Callback)
}
