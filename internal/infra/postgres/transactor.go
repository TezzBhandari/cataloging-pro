package postgres

import (
	"context"

	ports "github.com/TejendraSinghBhandari/loksewa/internal/ports/postgres"
	"gorm.io/gorm"
)

type txKey struct{}

type GORMTransactor struct {
	*Postgres
}

func WithGORMTransactor(db *Postgres) ports.ITransactor {
	return &GORMTransactor{Postgres: db}
}

func (t *GORMTransactor) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return t.Client.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txKey{}, &Postgres{Client: tx})
		return fn(txCtx)
	})
}

// GetTxFromContext extracts the *gorm.DB transaction from context if it exists.
// This is used by repositories to pick up the active transaction.
func GetTxFromContext(ctx context.Context, fallback *Postgres) *Postgres {
	if tx, ok := ctx.Value(txKey{}).(*Postgres); ok {
		return tx
	}
	return fallback
}
