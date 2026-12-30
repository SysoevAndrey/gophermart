package model

type Balance struct {
	UserID    int    `json:"-" db:"user_id"`
	Current   Amount `json:"current" db:"current"`
	Withdrawn Amount `json:"withdrawn" db:"withdrawn"`
}
