package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *DBStorage) CreateUser(ctx context.Context, user model.User) (*model.User, error) {
	query := `
		INSERT INTO users (login, password_hash)
		VALUES ($1, $2)
		RETURNING id, login, password_hash
	`

	var createdUser model.User
	err := s.db.GetContext(ctx, &createdUser, query, user.Login, user.PasswordHash)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return nil, model.ErrConflict
	}
	if err != nil {
		return nil, err
	}

	return &createdUser, nil
}

func (s *DBStorage) GetUser(ctx context.Context, login string) (*model.User, error) {
	query := `
		SELECT id, login, password_hash
		FROM users
		WHERE login = $1
	`

	var user model.User
	err := s.db.GetContext(ctx, &user, query, login)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}
