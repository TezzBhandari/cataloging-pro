package ports

import "context"

type ITransactor interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}
