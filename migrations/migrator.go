package migrator

import (
	"database/sql"
	"embed"
	"fmt"
	"github.com/pressly/goose/v3"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

//go:embed ../db/migrations/*.sql
var embeddedMigrations embed.FS

type Migrator struct {
	logger *zap.Logger
}

func NewMigrator(logger *zap.Logger) *Migrator {
	return &Migrator{
		logger: logger,
	}
}

func (m *Migrator) Up(db *sql.DB) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set dialect: %w", err)
	}
	goose.SetBaseFS(embeddedMigrations)

	dir := "../db/migrations"
	m.logger.Info("running_migrations", zap.String("dir", dir))
	if err := goose.Up(db, dir); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	m.logger.Info("migrations_complete")
	return nil
}

func Module() fx.Option {
	return fx.Provide(NewMigrator)
}
