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

func (s *DBStorage) GetPendingOrders(ctx context.Context) ([]model.Order, error) {
	query := `
		SELECT id, user_id, number, status, uploaded_at
		FROM orders
		WHERE status IN ($1, $2)
	`

	var orders []model.Order
	err := s.db.SelectContext(ctx, &orders, query, model.OrderStatusNew, model.OrderStatusProcessing)
	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (s *DBStorage) SetOrderProcessing(ctx context.Context, order model.Order) error {
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2 AND status = $3
	`

	_, err := s.db.ExecContext(ctx, query, model.OrderStatusProcessing, order.ID, model.OrderStatusNew)
	if err != nil {
		return err
	}

	return nil
}

func (s *DBStorage) SetOrderInvalid(ctx context.Context, order model.Order) error {
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2 AND status IN ($3, $4)
	`

	_, err := s.db.ExecContext(
		ctx,
		query,
		model.OrderStatusInvalid, order.ID, model.OrderStatusNew, model.OrderStatusProcessing,
	)
	if err != nil {
		return err
	}

	return nil
}

func (s *DBStorage) SetOrderProcessed(ctx context.Context, order model.Order, accrual *model.Amount) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	updateOrderQuery := `
		UPDATE orders
		SET status = $1
		WHERE id = $2 AND status NOT IN ($1, $3)
	`

	res, err := tx.ExecContext(
		ctx,
		updateOrderQuery,
		model.OrderStatusProcessed, order.ID, model.OrderStatusInvalid,
	)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return nil
	}

	if accrual != nil {
		createTransactionQuery := `
			INSERT INTO transactions (user_id, order_number, diff, type)
			VALUES ($1, $2, $3, $4)
		`

		_, err = tx.ExecContext(
			ctx, createTransactionQuery,
			order.UserID, order.Number, accrual, model.TransactionTypeAccrual,
		)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return model.ErrConflict
		}
		if err != nil {
			return err
		}

		updateBalanceQuery := `
		UPDATE balances
		SET current = current + $1
		WHERE user_id = $2
	`

		_, err = tx.ExecContext(ctx, updateBalanceQuery, accrual, order.UserID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
