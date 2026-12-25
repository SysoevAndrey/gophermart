package repository

import (
	"context"
	"errors"

	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *DBStorage) CreateOrder(ctx context.Context, number string, userID int) (*model.Order, error) {
	query := `
		INSERT INTO orders (user_id, number)
		VALUES ($1, $2)
		RETURNING id, user_id, number, status, uploaded_at
	`

	var order model.Order
	err := s.db.GetContext(ctx, &order, query, userID, number)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return nil, model.ErrConflict
	}
	if err != nil {
		return nil, err
	}

	return &order, nil
}

func (s *DBStorage) GetOrder(ctx context.Context, number string) (*model.Order, error) {
	query := `
		SELECT id, user_id, number, status, uploaded_at
		FROM orders
		WHERE number = $1
	`

	var order model.Order
	err := s.db.GetContext(ctx, &order, query, number)
	if err != nil {
		return nil, err
	}

	return &order, nil
}

func (s *DBStorage) GetOrders(ctx context.Context, userID int) ([]model.Order, error) {
	query := `
		SELECT o.id, o.user_id, o.number, o.status, t.diff AS accrual , o.uploaded_at
		FROM orders o
		LEFT JOIN transactions t 
		ON o.number = t.order_number AND t.type = $2
		WHERE o.user_id = $1
		ORDER BY o.uploaded_at DESC
	`

	var orders []model.Order
	err := s.db.SelectContext(ctx, &orders, query, userID, model.TransactionTypeAccrual)
	if err != nil {
		return nil, err
	}

	return orders, nil
}
