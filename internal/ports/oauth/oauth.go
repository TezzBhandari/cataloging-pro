package ports

import (
	"context"

	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	"golang.org/x/oauth2"
)

type OAuthUserInfo struct {
	ProviderUserID string
	Email          string
	Firstname      string
	Lastname       string
	EmailVerified  bool
	TenantID       string
	Role           string
	SchemaName     string
	AppScope       []string
}

// IOAuthProvider abstracts a single external OAuth2 identity provider.
// Adding a new provider (Goolge, Facebook, etc.) requires only a new struct
// implementing this interface
type IOAuthProvider interface {
	// GetAuthURL builds the authorization URL to redirect the user to.
	// codeChallenge is the PKCE S256 challenge derived from the code verifier.
	GetAuthURL(state string) string

	// ExchangeCode trades the authorization code (+ PKCE verifier) for OAuth tokens.
	ExchangeToken(ctx context.Context, code string) (*oauth2.Token, error)

	// GetUserInfo fetches the authenticated user's profile from the provider.
	GetUserInfo(ctx context.Context, token *oauth2.Token) (*OAuthUserInfo, error)

	// returns the name of the provider
	Name() model.OAuthProvider
}
