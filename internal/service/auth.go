package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/TejendraSinghBhandari/loksewa/internal/dto"
	appErrors "github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	repositoryPorts "github.com/TejendraSinghBhandari/loksewa/internal/ports/repository"
	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AuthService struct {
	oauthRepository  repositoryPorts.IOAuthRepository
	client           *http.Client
	centralTokenURL  string
	centralLogoutURL string
	centralClientID  string
	centralSecret    string
}

func NewAuthService(
	oar repositoryPorts.IOAuthRepository,
	client *http.Client,
	centralTokenURL, centralLogoutURL, centralClientID, centralSecret string,
) *AuthService {
	return &AuthService{
		oauthRepository:  oar,
		client:           client,
		centralTokenURL:  centralTokenURL,
		centralLogoutURL: centralLogoutURL,
		centralClientID:  centralClientID,
		centralSecret:    centralSecret,
	}
}

func (s *AuthService) Me(ctx context.Context, userId uuid.UUID) (*model.OAuthIdentity, error) {
	log := logger.Get()
	identity, err := s.oauthRepository.FindByUserID(ctx, userId)
	if err != nil {
		if err.Error() == "record not found" {
			return nil, appErrors.UnauthorizedError("AuthService.Me", "unauthorized", err)
		}
		log.Error(ctx, "Error retrieving current identity information", zap.String("identityId", userId.String()), zap.Error(err))
		return nil, appErrors.InternalServerError("authService.Me", err)
	}
	return identity, nil
}

func (s *AuthService) RefreshAccessToken(ctx context.Context, rawRefreshToken string) (*dto.AuthTokens, error) {
	log := logger.Get()

	data := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {rawRefreshToken},
		"client_id":     {s.centralClientID},
		"client_secret": {s.centralSecret},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.centralTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, appErrors.InternalServerError("AuthService.RefreshAccessToken", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		log.Error(ctx, "failed to call central token endpoint", zap.Error(err))
		return nil, appErrors.InternalServerError("AuthService.RefreshAccessToken", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, appErrors.InternalServerError("AuthService.RefreshAccessToken", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Warn(ctx, "central token refresh failed",
			zap.Int("status", resp.StatusCode),
			zap.String("body", string(body)),
		)
		return nil, appErrors.UnauthorizedError("AuthService.RefreshAccessToken", "invalid refresh token", fmt.Errorf("central returned %d", resp.StatusCode))
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		log.Error(ctx, "failed to parse central token response", zap.Error(err))
		return nil, appErrors.InternalServerError("AuthService.RefreshAccessToken", err)
	}

	log.Info(ctx, "token refresh successful",
		zap.String(logger.FieldEvent, "token_refresh"),
		zap.String(logger.FieldStatus, "success"),
	)

	return &dto.AuthTokens{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, accessToken string) error {
	log := logger.Get()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.centralLogoutURL, nil)
	if err != nil {
		return appErrors.InternalServerError("AuthService.Logout", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := s.client.Do(req)
	if err != nil {
		log.Error(ctx, "failed to call central logout endpoint", zap.Error(err))
		return appErrors.InternalServerError("AuthService.Logout", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		log.Warn(ctx, "central logout failed",
			zap.Int("status", resp.StatusCode),
			zap.String("body", string(body)),
		)
		return appErrors.UnauthorizedError("AuthService.Logout", "logout failed", fmt.Errorf("central returned %d", resp.StatusCode))
	}

	log.Info(ctx, "logout successful",
		zap.String(logger.FieldEvent, "logout"),
		zap.String(logger.FieldStatus, "success"),
	)

	return nil
}
