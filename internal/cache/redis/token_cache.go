package cache

import (
	"context"
	"fmt"
	"time"

	infra "github.com/TejendraSinghBhandari/loksewa/internal/infra/redis"
	ports "github.com/TejendraSinghBhandari/loksewa/internal/ports/cache"
)

const token_key_prefix = "oauth_state:"

type TokenCache struct {
	*infra.Redis
}

func WithTokenCache(rc *infra.Redis) ports.ITokenCache {
	return &TokenCache{
		Redis: rc,
	}
}

func (tc *TokenCache) SetOAuthStateToken(ctx context.Context, state string) error {
	key := token_key_prefix + state
	err := tc.Client.Set(ctx, key, state, time.Duration(24*60*60)*time.Second).Err()
	if err != nil {
		return fmt.Errorf("token_cache: set oauth state: %w", err)
	}
	return nil
}

func (tc *TokenCache) GetOAuthStateToken(ctx context.Context, state string) (string, error) {
	key := token_key_prefix + state
	data, err := tc.Client.GetDel(ctx, key).Bytes()
	if err != nil {
		return "", fmt.Errorf("token_cache: get oauth state: %w", err)
	}
	return string(data), nil
}
