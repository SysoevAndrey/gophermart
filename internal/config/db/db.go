package db

import (
	"context"
	"database/sql"
	"errors"

	"github.com/SysoevAndrey/gophermart/internal/config"
	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/SysoevAndrey/gophermart/migrations"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

func New(ctx context.Context) (*sqlx.DB, error) {
	db, err := sqlx.ConnectContext(ctx, "pgx", config.Config.DatabaseURI)
	if err != nil {
		return nil, err
	}

	if err = runMigrations(db.DB); err != nil {
		return nil, err
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	srcDriver, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}

	dbDriver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return err
	}

	m, err := migrate.NewWithInstance("iofs", srcDriver, "postgres", dbDriver)
	if err != nil {
		return err
	}

	err = m.Up()
	if errors.Is(err, migrate.ErrNoChange) {
		logger.Log.Info("skipping migrations", zap.String("reason", "no new migrations found"))
		return nil
	}

	return err
}
