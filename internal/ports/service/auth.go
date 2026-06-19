package ports

import (
	"context"

	"github.com/TejendraSinghBhandari/loksewa/internal/dto"
	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	"github.com/google/uuid"
)

// AuthService defines the interface for authentication services.
type IAuthService interface {
	Me(ctx context.Context, identityID uuid.UUID) (*model.OAuthIdentity, error)
	RefreshAccessToken(ctx context.Context, rawRefreshToken string) (*dto.AuthTokens, error)
	Logout(ctx context.Context, accessToken string) error
}
