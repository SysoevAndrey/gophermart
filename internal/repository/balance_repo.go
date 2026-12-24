package repository

import (
	"context"

	"github.com/SysoevAndrey/gophermart/internal/model"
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
