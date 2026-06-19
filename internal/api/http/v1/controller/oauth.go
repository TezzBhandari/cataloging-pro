package controller

import (
	"net/http"

	"github.com/TejendraSinghBhandari/loksewa/internal/config"
	"github.com/TejendraSinghBhandari/loksewa/internal/dto"
	"github.com/TejendraSinghBhandari/loksewa/internal/framework"
	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	controller "github.com/TejendraSinghBhandari/loksewa/internal/ports/controller"
	svc "github.com/TejendraSinghBhandari/loksewa/internal/ports/service"

	"github.com/gin-gonic/gin"
)

type OAuthController struct {
	oauthSvc svc.IOAuthService
}

func WithOAuthController(oas svc.IOAuthService) controller.IOAuthController {
	return &OAuthController{
		oauthSvc: oas,
	}
}

// @Summary Initiate OAuth login
// @Description Initiates the OAuth login flow by redirecting to the provider's authorization page
// @Tags auth
// @Accept json
// @Produce json
// @Param provider path string true "OAuth Provider (e.g., central)"
// @Success 302 {string} string "Redirect to provider"
// @Failure 400 {object} framework.APIErrResponse
// @Failure 500 {object} framework.APIErrResponse
// @Router /auth/oauth/{provider} [get]
func (oc *OAuthController) Initiate(c *gin.Context) {
	provider := c.Param("provider")
	ctx := c.Request.Context()
	ip := c.ClientIP()
	ua := c.GetHeader("User-Agent")
	authUrl, err := oc.oauthSvc.Initiate(ctx, model.OAuthProvider(provider), ip, ua)
	if err != nil {
		framework.WriteErrResponse(c, err)
		return
	}

	framework.WriteSuccessResponse(c, http.StatusOK, "redirect", map[string]string{
		"redirectTo": authUrl,
	})
}

// @Summary OAuth Callback
// @Description Handles the callback from OAuth provider and exchanges the authorization code for tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param provider path string true "OAuth Provider (e.g., central)"
// @Param code query string true "Authorization code from provider"
// @Param state query string true "State parameter for CSRF protection"
// @Success 200 {object} framework.APISuccessResponse{data=dto.AuthTokens}
// @Failure 400 {object} framework.APIErrResponse
// @Failure 500 {object} framework.APIErrResponse
// @Router /auth/oauth/callback/{provider} [get]
func (oc *OAuthController) Callback(c *gin.Context) {
	provider := c.Param("provider")
	ocr := &dto.OAuthCallbackRequest{}
	if err := c.ShouldBindBodyWithJSON(ocr); err != nil {
		framework.WriteErrResponse(c, err)
		return
	}

	ctx := c.Request.Context()
	ocr.IP = c.ClientIP()
	ocr.UserAgent = c.GetHeader("User-Agent")

	token, err := oc.oauthSvc.Callback(ctx, model.OAuthProvider(provider), ocr)
	if err != nil {
		framework.WriteErrResponse(c, err)
		return
	}

	secure := c.Request.TLS != nil
	sameSite := http.SameSiteLaxMode
	if secure {
		sameSite = http.SameSiteNoneMode
	}
	cookie := &http.Cookie{
		Name:     config.GetRefreshCookieName(),
		Value:    token.RefreshToken,
		Path:     "/",
		Domain:   "",
		MaxAge:   30 * 24 * 60 * 60,
		Secure:   secure,
		HttpOnly: true,
		SameSite: sameSite,
	}
	http.SetCookie(c.Writer, cookie)
	framework.WriteSuccessResponse(c, http.StatusOK, "successfully logged in", token)
}
