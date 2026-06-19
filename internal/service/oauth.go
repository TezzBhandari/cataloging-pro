package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/TejendraSinghBhandari/loksewa/internal/dto"
	appErrors "github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	"golang.org/x/oauth2"
	"gorm.io/gorm"

	tokenCache "github.com/TejendraSinghBhandari/loksewa/internal/ports/cache"
	oauth "github.com/TejendraSinghBhandari/loksewa/internal/ports/oauth"
	dbPorts "github.com/TejendraSinghBhandari/loksewa/internal/ports/postgres"
	repository "github.com/TejendraSinghBhandari/loksewa/internal/ports/repository"
	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type OAuthService struct {
	oauthRepository repository.IOAuthRepository
	oauthProviders  map[model.OAuthProvider]oauth.IOAuthProvider
	tokenCache      tokenCache.ITokenCache
	transactor      dbPorts.ITransactor
}

func WithOAuthService(tc tokenCache.ITokenCache, oar repository.IOAuthRepository, tr dbPorts.ITransactor, providers []oauth.IOAuthProvider) *OAuthService {
	pm := map[model.OAuthProvider]oauth.IOAuthProvider{}
	for _, p := range providers {
		pm[p.Name()] = p
	}
	return &OAuthService{
		tokenCache:      tc,
		oauthProviders:  pm,
		oauthRepository: oar,
		transactor:      tr,
	}
}

func (s *OAuthService) Initiate(ctx context.Context, provider model.OAuthProvider, ip, ua string) (string, error) {
	log := logger.Get().With(
		zap.String("Component", "OAuthService"),
		zap.String("method", "initiate"),
		zap.String(logger.FieldEvent, "oauth_initiate"),
		zap.String(logger.FieldProvider, string(provider)),
		zap.String(logger.FieldIP, ip),
		zap.String(logger.FieldUserAgent, ua),
	)
	log.Info(ctx, "oauth login initiated")

	state, err := generateRandomID()
	if err != nil {
		log.Error(ctx, "failed to generate state token", zap.Error(err))
		return "", appErrors.InternalServerError("OAuthService.Initiate", fmt.Errorf("oauth_service: failed to generate state token: %w", err))
	}

	err = s.tokenCache.SetOAuthStateToken(ctx, state)
	if err != nil {
		log.Error(ctx, "failed to store state token in cache", zap.Error(err), zap.String("state_token_preview", state[:8]))
		return "", appErrors.InternalServerError("OAuthService.Initiate", err)
	}

	authUrl := s.oauthProviders[provider].GetAuthURL(state)
	return authUrl, nil
}

func (s *OAuthService) Callback(ctx context.Context, provider model.OAuthProvider, ocr *dto.OAuthCallbackRequest) (*oauth2.Token, error) {
	log := logger.Get().With(
		zap.String("Component", "OAuthService"),
		zap.String("method", "callback"),
		zap.String(logger.FieldProvider, string(provider)),
		zap.String(logger.FieldIP, ocr.IP),
		zap.String(logger.FieldUserAgent, ocr.UserAgent),
	)
	log.Info(ctx, "handling oauth callback")

	_, err := s.tokenCache.GetOAuthStateToken(ctx, ocr.State)
	if err != nil {
		log.Warn(ctx, "oauth state validation failed - potential CSRF or expired session",
			zap.String(logger.FieldEvent, "oauth_state_invalid"),
			zap.Error(err),
		)
		return nil, appErrors.BadRequestError("OAuthService.Callback", "invalid or expired oauth state", fmt.Errorf("invalid or expired oauth state: %w", err))
	}

	oauthProvider := s.oauthProviders[provider]

	token, err := oauthProvider.ExchangeToken(ctx, ocr.AuthorizationCode)
	if err != nil {
		log.Error(ctx, "oauth token exchange failed",
			zap.String(logger.FieldEvent, "oauth_exchange_error"),
			zap.Error(err),
		)
		return nil, appErrors.BadRequestError("OAuthService.Callback", "", err)
	}

	userInfo, err := oauthProvider.GetUserInfo(ctx, token)
	if err != nil {
		log.Error(ctx, "oauth get user profile failed", zap.String(logger.FieldEvent, "oauth_profile_error"), zap.Error(err))
		return nil, appErrors.InternalServerError("OAuthService.Callback", err)
	}

	identity, err := s.upsertIdentity(ctx, provider, userInfo)
	if err != nil {
		log.Error(ctx, "resolve identity error issue", zap.Error(err))
		return nil, err
	}

	if identity != nil {
		log.Info(ctx, "OAuth login successful",
			zap.String(logger.FieldEvent, "user_oauth_login"),
			zap.String(logger.FieldStatus, "success"),
			zap.String(logger.FieldProvider, string(provider)),
			zap.String(logger.FieldUserID, identity.ID.String()),
		)
	} else {
		log.Info(ctx, "OAuth login successful",
			zap.String(logger.FieldEvent, "user_oauth_login"),
			zap.String(logger.FieldStatus, "success"),
			zap.String(logger.FieldProvider, string(provider)),
		)
	}

	return token, nil
}

func (s *OAuthService) upsertIdentity(ctx context.Context, provider model.OAuthProvider, userInfo *oauth.OAuthUserInfo) (*model.OAuthIdentity, error) {
	identity, err := s.oauthRepository.FindByProvider(ctx, provider, userInfo.ProviderUserID)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		now := time.Now().UTC()
		newIdentity := &model.OAuthIdentity{
			ID:             uuid.New(),
			ProviderUserID: userInfo.ProviderUserID,
			Provider:       provider,
			Email:          userInfo.Email,
			Firstname:      userInfo.Firstname,
			Lastname:       userInfo.Lastname,
			EmailVerified:  userInfo.EmailVerified,
			SchemaName:     userInfo.SchemaName,
			TenantID:       userInfo.TenantID,
			Role:           userInfo.Role,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		err = s.oauthRepository.Save(ctx, newIdentity)
		if err != nil {
			return nil, err
		}

		return newIdentity, nil
	}

	updateFields := &model.OAuthIdentity{
		Email:         userInfo.Email,
		Firstname:     userInfo.Firstname,
		Lastname:      userInfo.Lastname,
		EmailVerified: userInfo.EmailVerified,
		SchemaName:    userInfo.SchemaName,
		TenantID:      userInfo.TenantID,
		Role:          userInfo.Role,
		UpdatedAt:     time.Now().UTC(),
	}
	err = s.oauthRepository.Update(ctx, provider, userInfo.ProviderUserID, updateFields)
	if err != nil {
		return nil, err
	}

	return identity, nil
}

func generateRandomID() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
