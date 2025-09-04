package db

import (
	"fmt"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"subService/config"
	"subService/migrations"
)

type Database struct {
	gorm   *gorm.DB
	logger *zap.Logger
}

func NewDatabase(cfg *config.Config, logger *zap.Logger, opt struct {
	fx.In
	Migrator migrations.Runner `optional:"true"`
}) (*Database, error) {
	logger.Info("connecting to database", zap.String("dsn", cfg.DbUrl))
	gdb, err := gorm.Open(postgres.Open(cfg.DbUrl), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database connection: %w", err)
	}

	if opt.Migrator != nil {
		if err := opt.Migrator.Up(sqlDB); err != nil {
			logger.Error("failed to run migrations", zap.Error(err))
			return nil, fmt.Errorf("failed to run migrations: %w", err)
		}
		logger.Info("database migrations completed")
	} else {
		logger.Warn("db_migrator missing", zap.String("hint", "wire migrations.Module()"))
	}

	logger.Info("connected to database", zap.String("dsn", cfg.DbUrl))

	return &Database{
		gorm:   gdb,
		logger: logger,
	}, nil

}

func (d *Database) Gorm() *gorm.DB {
	return d.gorm
}

func (d *Database) Ping() error {
	sqlDB, err := d.gorm.DB()
	if err != nil {
		return fmt.Errorf("failed ping function: %w", err)
	}
	return sqlDB.Ping()
}

func (d *Database) Close() error {
	sqlDB, err := d.gorm.DB()
	if err != nil {
		return fmt.Errorf("failed to close db conn: %w", err)
	}
	return sqlDB.Close()
}

func Provide() fx.Option {
	return fx.Options(
		fx.Provide(NewDatabase),
		fx.Provide(func(db *Database) *gorm.DB { return db.gorm }),
	)
}
