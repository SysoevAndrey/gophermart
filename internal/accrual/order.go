package accrual

import (
	"github.com/SysoevAndrey/gophermart/internal/model"
)

type Order struct {
	Number  string        `json:"order"`
	Status  OrderStatus   `json:"status"`
	Accrual *model.Amount `json:"accrual"`
}

type OrderStatus string

const (
	OrderStatusRegistered OrderStatus = "REGISTERED"
	OrderStatusInvalid    OrderStatus = "INVALID"
	OrderStatusProcessing OrderStatus = "PROCESSING"
	OrderStatusProcessed  OrderStatus = "PROCESSED"
)

func (o Order) MapStatus() (model.OrderStatus, bool) {
	switch o.Status {
	case OrderStatusRegistered:
		return model.OrderStatusNew, true
	case OrderStatusProcessing:
		return model.OrderStatusProcessing, true
	case OrderStatusInvalid:
		return model.OrderStatusInvalid, true
	case OrderStatusProcessed:
		return model.OrderStatusProcessed, true
	default:
		return "", false
	}
}
