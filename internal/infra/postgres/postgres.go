package postgres

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/TejendraSinghBhandari/loksewa/internal/config"
	appLogger "github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

type Postgres struct {
	Client *gorm.DB
}

func NewPostgres(pdc *config.PostgresqlDatabaseConfig) (*Postgres, error) {
	var err error
	ctx := context.TODO()
	appLogger.Get().Info(ctx, pdc.PostgresUrl)
	gLogger := gormLogger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		gormLogger.Config{
			SlowThreshold:             time.Second,     // Slow SQL threshold
			LogLevel:                  gormLogger.Info, // Log level
			IgnoreRecordNotFoundError: true,            // Ignore ErrRecordNotFound error for appLogger
			ParameterizedQueries:      true,            // Don't include params in the SQL log
			Colorful:                  true,            // Enable color
		},
	)
	db, err := gorm.Open(postgres.Open(pdc.PostgresUrl), &gorm.Config{
		PrepareStmt: true,
		Logger:      gLogger,
	})

	if err != nil {
		// appLogger.Get().Error(ctx, fmt.Sprintf("failed to initialize database connection, error %s", err.Error()))
		return nil, err
	}

	return &Postgres{
		Client: db,
	}, nil
}

func (p *Postgres) CloseDB() error {
	if p.Client == nil {
		return nil
	}
	ctx := context.TODO()
	sqlDB, err := p.Client.DB()
	if err != nil {
		appLogger.Get().Error(ctx, fmt.Sprintf("Failed to get underlying sql.DB for closing: %v", err))
		return err
	}
	if err := sqlDB.Close(); err != nil {
		appLogger.Get().Error(ctx, fmt.Sprintf("Failed to close database connection: %v", err))
		return err
	}
	appLogger.Get().Info(ctx, "Database connection closed")
	return nil
}

func (p *Postgres) HealthCheck() error {
	if p.Client == nil {
		return fmt.Errorf("database not initialized")
	}

	sqlDB, err := p.Client.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	return nil
}

// G returns a type-safe generic Interface[T] from a Postgres wrapper.
// This allows repositories to perform type-safe operations without directly referencing gorm.DB.
func G[T any](pg *Postgres) gorm.Interface[T] {
	return gorm.G[T](pg.Client)
}
