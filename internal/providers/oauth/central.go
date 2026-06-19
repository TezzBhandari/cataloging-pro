package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/TejendraSinghBhandari/loksewa/internal/config"
	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	ports "github.com/TejendraSinghBhandari/loksewa/internal/ports/oauth"
	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

type CentralProvider struct {
	cfg         oauth2.Config
	userInfoURL string
}

func NewCentralProvider(cfg config.CentralAuthConfig) ports.IOAuthProvider {
	return &CentralProvider{
		cfg: oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			Scopes:       cfg.Scopes,
			RedirectURL:  cfg.RedirectURL,
			Endpoint: oauth2.Endpoint{
				AuthURL:  cfg.AuthorizeURL,
				TokenURL: cfg.TokenURL,
			},
		},
		userInfoURL: cfg.UserInfoURL,
	}
}

func (p *CentralProvider) Name() model.OAuthProvider { return model.CENTRAL }

func (p *CentralProvider) GetAuthURL(state string) string {
	return p.cfg.AuthCodeURL(state)
}

func (p *CentralProvider) ExchangeToken(ctx context.Context, code string) (*oauth2.Token, error) {
	token, err := p.cfg.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("central: code exchange failed: %w", err)
	}
	return token, nil
}

func NewHTTPClient() *http.Client {
	transport := &http.Transport{
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}

	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}
}

func (p *CentralProvider) GetUserInfo(ctx context.Context, token *oauth2.Token) (*ports.OAuthUserInfo, error) {
	log := logger.Get()

	client := NewHTTPClient()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		p.userInfoURL,
		nil,
	)
	if err != nil {
		log.Error(ctx, "failed to create http request", zap.Error(err))
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token.AccessToken))

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("central: userinfo returned %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("central: reading body: %w", err)
	}

	var payload struct {
		Sub           string   `json:"sub"`
		Email         string   `json:"email"`
		Firstname     string   `json:"firstname"`
		Lastname      string   `json:"lastname"`
		EmailVerified bool     `json:"email_verified"`
		TenantID      string   `json:"tenantId"`
		Role          string   `json:"role"`
		AppScope      []string `json:"appScope"`
		SchemaName    string   `json:"schemaName"`
	}
	if err = json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("central: parsing userinfo: %w", err)
	}

	return &ports.OAuthUserInfo{
		ProviderUserID: payload.Sub,
		Email:          payload.Email,
		Firstname:      payload.Firstname,
		Lastname:       payload.Lastname,
		EmailVerified:  payload.EmailVerified,
		TenantID:       payload.TenantID,
		Role:           payload.Role,
		SchemaName:     payload.SchemaName,
		AppScope:       payload.AppScope,
	}, nil
}
