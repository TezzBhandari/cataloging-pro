package ports

import (
	"context"
	"github.com/google/uuid"

	"github.com/TejendraSinghBhandari/loksewa/internal/model"
)

type IOAuthRepository interface {
	Save(ctx context.Context, identity *model.OAuthIdentity) error
	FindByProvider(ctx context.Context, provider model.OAuthProvider, providerId string) (*model.OAuthIdentity, error)
	Update(ctx context.Context, provider model.OAuthProvider, providerId string, identity *model.OAuthIdentity) error
	FindByUserID(ctx context.Context, userID uuid.UUID) (*model.OAuthIdentity, error)
}
