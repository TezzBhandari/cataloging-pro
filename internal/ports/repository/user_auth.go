package ports

import (
	"context"

	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	"github.com/google/uuid"
)

type IUserAuthRepository interface {
	Save(ctx context.Context, userAuth *model.UserAuth) error
	SavePasswordAuth(ctx context.Context, userID uuid.UUID, password string, authType model.AuthType) error
	Get(ctx context.Context, userID uuid.UUID) (*model.UserAuth, error)
	UpdateLastUsed(ctx context.Context, userID uuid.UUID) error
	DeactivateUser(ctx context.Context, userID uuid.UUID) error
}
