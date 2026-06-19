package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	stdErrors "errors"
	appErrors "github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/TejendraSinghBhandari/loksewa/internal/infra/postgres"
	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	ports "github.com/TejendraSinghBhandari/loksewa/internal/ports/repository"
	"gorm.io/gorm"
)

type OAuthRepository struct {
	*postgres.Postgres
}

func WithOAuthRepository(pg *postgres.Postgres) ports.IOAuthRepository {
	return &OAuthRepository{
		Postgres: pg,
	}
}

func (oar *OAuthRepository) db(ctx context.Context) *postgres.Postgres {
	return postgres.GetTxFromContext(ctx, oar.Postgres)

}

func (ur *OAuthRepository) Save(ctx context.Context, user *model.OAuthIdentity) error {
	err := postgres.G[model.OAuthIdentity](ur.db(ctx)).Create(ctx, user)
	if err != nil {
		if IsUniqueConstraintError(err, []string{"oauth_providers_provider_provider_user_id_key"}) {
			return appErrors.ErrIdentityAlreadyExists
		}
		return fmt.Errorf("failed to save OAuth identity: %v", err)
	}
	return nil
}

func (oar *OAuthRepository) Update(ctx context.Context, provider model.OAuthProvider, providerId string, identity *model.OAuthIdentity) error {
	rows, err := postgres.G[model.OAuthIdentity](oar.db(ctx)).Where("provider = ? AND provider_user_id = ?", provider, providerId).Updates(ctx, *identity)
	if rows == 0 && err == nil {
		return appErrors.ErrIdentityNotFound
	}
	return err
}

func (oar *OAuthRepository) FindByProvider(ctx context.Context, provider model.OAuthProvider, providerId string) (*model.OAuthIdentity, error) {
	identity, err := postgres.G[model.OAuthIdentity](oar.db(ctx)).
		Where("provider = ? AND provider_user_id = ?", provider, providerId).
		First(ctx)
	if err != nil {
		return nil, err
	}
	return &identity, nil
}

func (oar *OAuthRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*model.OAuthIdentity, error) {
	identity, err := postgres.G[model.OAuthIdentity](oar.db(ctx)).
		Where("provider_user_id = ?", userID).
		First(ctx)
	if err != nil {
		if stdErrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, appErrors.ErrIdentityNotFound
		}
		return nil, err
	}
	return &identity, nil
}
