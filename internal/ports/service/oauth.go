package ports

import (
	"context"

	"github.com/TejendraSinghBhandari/loksewa/internal/dto"
	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	"golang.org/x/oauth2"
)

// OAuthService defines the interface for oauth services.
type IOAuthService interface {
	Initiate(ctx context.Context, provider model.OAuthProvider, ip, ua string) (string, error)
	Callback(ctx context.Context, provider model.OAuthProvider, ocr *dto.OAuthCallbackRequest) (*oauth2.Token, error)
}
