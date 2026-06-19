package ports

import "context"

type ITokenCache interface {
	SetOAuthStateToken(ctx context.Context, state string) error
	GetOAuthStateToken(ctx context.Context, state string) (string, error)
}
