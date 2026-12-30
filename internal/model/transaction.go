package model

import "time"

type Transaction struct {
	ID          int             `db:"id"`
	UserID      int             `db:"user_id"`
	OrderNumber string          `db:"order_number"`
	Diff        Amount          `db:"diff"`
	Type        TransactionType `db:"type"`
	ProcessedAt time.Time       `db:"processed_at"`
}

type TransactionType string

const (
	TransactionTypeAccrual    TransactionType = "accrual"
	TransactionTypeWithdrawal TransactionType = "withdrawal"
)

type TransactionRequestPayload struct {
	Order string `json:"order" binding:"required"`
	Sum   Amount `json:"sum"`
}

type TransactionResponsePayload struct {
	Order       string    `json:"order"`
	Sum         Amount    `json:"sum"`
	ProcessedAt time.Time `json:"processed_at"`
}
