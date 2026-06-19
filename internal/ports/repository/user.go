package ports

import (
	"context"

	"github.com/TejendraSinghBhandari/loksewa/internal/dto"
	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	"github.com/google/uuid"
)

type IUserRepository interface {
	Save(ctx context.Context, user *model.User) error
	List(ctx context.Context, user *dto.UserFilter) ([]*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUserByUserID(ctx context.Context, userID uuid.UUID) (*model.User, error)
	UpdateLastLogin(ctx context.Context, userId uuid.UUID) error
	Get(ctx context.Context, userId uuid.UUID) (*model.User, error)
	GetAuth(ctx context.Context, email string) (*model.User, error)
	Update(ctx context.Context, userId uuid.UUID, user *model.User) error
	Delete(ctx context.Context, userId uuid.UUID) error
}
