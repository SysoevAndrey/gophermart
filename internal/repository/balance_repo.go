package repository

import (
	"context"
	"errors"

	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *DBStorage) GetBalance(ctx context.Context, userID int) (*model.Balance, error) {
	query := `
		SELECT user_id, current, withdrawn
		FROM balances
		WHERE user_id = $1
	`

	var balance model.Balance
	err := s.db.GetContext(ctx, &balance, query, userID)
	if err != nil {
		return nil, err
	}

	return &balance, nil
}

func (s *DBStorage) Withdraw(
	ctx context.Context,
	order string,
	sum model.Amount,
	userID int,
) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	getBalanceQuery := `
		SELECT user_id, current, withdrawn
		FROM balances
		WHERE user_id = $1
		FOR UPDATE
	`

	var balance model.Balance
	err = tx.GetContext(ctx, &balance, getBalanceQuery, userID)
	if err != nil {
		return err
	}

	if balance.Current < sum {
		return model.ErrInsufficientFunds
	}

	updateBalanceQuery := `
		UPDATE balances
		SET current = current - $1, withdrawn = withdrawn + $1
		WHERE user_id = $2
	`

	_, err = tx.ExecContext(ctx, updateBalanceQuery, sum, userID)
	if err != nil {
		return err
	}

	createTransactionQuery := `
		INSERT INTO transactions (user_id, order_number, diff, type)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, order_number, diff, type, processed_at
	`

	_, err = tx.ExecContext(
		ctx, createTransactionQuery,
		userID, order, sum, model.TransactionTypeWithdrawal,
	)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return model.ErrConflict
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s *DBStorage) GetWithdrawals(ctx context.Context, userID int) ([]model.Transaction, error) {
	query := `
		SELECT id, user_id, order_number, diff, type, processed_at
		FROM transactions
		WHERE user_id = $1 AND type = $2
		ORDER BY processed_at DESC
	`

	var withdrawals []model.Transaction
	err := s.db.SelectContext(ctx, &withdrawals, query, userID, model.TransactionTypeWithdrawal)
	if err != nil {
		return nil, err
	}

	return withdrawals, nil
}
