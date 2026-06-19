package middleware

import (
	"crypto/rand"
	"encoding/base64"
	stdErrors "errors"
	"strings"

	appErrors "github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/TejendraSinghBhandari/loksewa/internal/framework"
	tokenCache "github.com/TejendraSinghBhandari/loksewa/internal/ports/cache"
	"github.com/TejendraSinghBhandari/loksewa/internal/ports/service"
	"github.com/TejendraSinghBhandari/loksewa/internal/providers/central"
	utils "github.com/TejendraSinghBhandari/loksewa/internal/utils/jwt"
	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type IAuthMiddleware interface {
	JWTAuth() gin.HandlerFunc
}

type AuthMiddleware struct {
	authService  ports.IAuthService
	tokenCache   tokenCache.ITokenCache
	jwksProvider *central.JWKSProvider
}

func WithAuthMiddleware(as ports.IAuthService, tc tokenCache.ITokenCache, jp *central.JWKSProvider) IAuthMiddleware {
	return &AuthMiddleware{
		authService:  as,
		tokenCache:   tc,
		jwksProvider: jp,
	}
}

func (am *AuthMiddleware) JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		log := logger.Get()
		ctx := c.Request.Context()

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.Error(ctx, "Authorization header is missing")
			framework.WriteErrResponse(c, appErrors.UnauthorizedError("MiddleWare.Auth", "unauthorized", stdErrors.New("authorization header is required")))
			c.Abort()
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			log.Error(ctx, "Bearer token is missing")
			framework.WriteErrResponse(c, appErrors.UnauthorizedError("MiddleWare.Auth", "unauthorized", stdErrors.New("Bearer token is required")))
			c.Abort()
			return
		}

		claims, err := utils.ValidateAccessToken(token, am.jwksProvider.GetKey)
		if err != nil {
			log.Error(ctx, "invalid token", zap.Error(err))
			framework.WriteErrResponse(c, appErrors.UnauthorizedError("MiddleWare.Auth", "unauthorized", stdErrors.New("invalid token")))
			c.Abort()
			return
		}

		c.Set("userId", claims.Subject)
		c.Next()
	}
}

func generateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
