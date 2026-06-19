package controller

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/TejendraSinghBhandari/loksewa/internal/config"
	appErrors "github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/TejendraSinghBhandari/loksewa/internal/framework"
	controllerPorts "github.com/TejendraSinghBhandari/loksewa/internal/ports/controller"
	servicePorts "github.com/TejendraSinghBhandari/loksewa/internal/ports/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthController struct {
	authService servicePorts.IAuthService
}

func WithAuthController(ac servicePorts.IAuthService) controllerPorts.IAuthController {
	return &AuthController{
		authService: ac,
	}
}

func (a *AuthController) Me(ctx *gin.Context) {
	userIdStr := ctx.GetString("userId")
	userId, err := uuid.Parse(userIdStr)
	if err != nil {
		framework.WriteErrResponse(ctx, appErrors.UnauthorizedError("AuthController.Me", "unauthorized", err))
		return
	}
	identity, err := a.authService.Me(ctx, userId)
	if err != nil {
		framework.WriteErrResponse(ctx, err)
		return
	}

	framework.WriteSuccessResponse(ctx, http.StatusOK, "User information retrieved successfully", identity)
}

func (a *AuthController) ExchangeAccessToken(ctx *gin.Context) {
	refreshToken, err := ctx.Cookie(config.GetRefreshCookieName())
	if err != nil || refreshToken == "" {
		framework.WriteErrResponse(ctx, appErrors.UnauthorizedError("AuthController.ExchangeAccessToken", "unauthorized", fmt.Errorf("refresh token not found")))
		return
	}

	tokens, err := a.authService.RefreshAccessToken(ctx.Request.Context(), refreshToken)
	if err != nil {
		framework.WriteErrResponse(ctx, err)
		return
	}

	cookieName := config.GetRefreshCookieName()
	cookieDomain := config.GetCookieDomain()
	cookieSecure := false
	if config.GetCookieSecure() == "true" {
		cookieSecure = true
	}
	maxAge := 3600
	if v := config.GetRefreshTokenExpirySeconds(); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			maxAge = n
		}
	}
	ctx.SetCookie(cookieName, tokens.RefreshToken, maxAge, "/", cookieDomain, cookieSecure, true)

	framework.WriteSuccessResponse(ctx, http.StatusOK, "Access token refreshed successfully", map[string]string{
		"accessToken": tokens.AccessToken,
	})
}

func (a *AuthController) Logout(ctx *gin.Context) {
	authHeader := ctx.GetHeader("Authorization")
	accessToken := ""
	if authHeader != "" {
		accessToken = strings.TrimPrefix(authHeader, "Bearer ")
	}

	if accessToken == "" {
		framework.WriteErrResponse(ctx, appErrors.UnauthorizedError("AuthController.Logout", "unauthorized", fmt.Errorf("access token not found")))
		return
	}

	if err := a.authService.Logout(ctx.Request.Context(), accessToken); err != nil {
		framework.WriteErrResponse(ctx, err)
		return
	}

	cookieName := config.GetRefreshCookieName()
	cookieDomain := config.GetCookieDomain()
	cookieSecure := config.GetCookieSecure() == "true"
	ctx.SetCookie(cookieName, "", -1, "/", cookieDomain, cookieSecure, true)

	framework.WriteSuccessResponse(ctx, http.StatusOK, "Logged out successfully", nil)
}
