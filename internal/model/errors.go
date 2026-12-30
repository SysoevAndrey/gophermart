package model

import "errors"

var (
	ErrInvalidValue      = errors.New("invalid value")
	ErrNotFound          = errors.New("entity was not found")
	ErrConflict          = errors.New("entity already exists")
	ErrInsufficientFunds = errors.New("insufficient funds")
)
