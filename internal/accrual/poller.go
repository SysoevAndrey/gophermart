package accrual

import (
	"context"
	"errors"
	"time"

	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/SysoevAndrey/gophermart/internal/model"
	"go.uber.org/zap"
)

const pollInterval = 5 * time.Second

type Poller struct {
	client  OrderGetter
	storage Storage
}

func NewPoller(client OrderGetter, storage Storage) *Poller {
	return &Poller{
		client:  client,
		storage: storage,
	}
}

type OrderGetter interface {
	GetOrder(ctx context.Context, number string) (*Order, error)
}

type Storage interface {
	GetPendingOrders(ctx context.Context) ([]model.Order, error)
	SetOrderProcessing(ctx context.Context, order model.Order) error
	SetOrderInvalid(ctx context.Context, order model.Order) error
	SetOrderProcessed(ctx context.Context, order model.Order, accrual *model.Amount) error
}

func (p *Poller) Run(ctx context.Context) {
	timer := time.NewTimer(0)

	for {
		select {
		case <-timer.C:
			timeout := pollInterval

			err := p.processPendingOrders(ctx)
			if rateLimitErr, ok := errors.AsType[*RateLimitError](err); ok {
				timeout = rateLimitErr.Timeout
			}

			timer.Reset(timeout)
		case <-ctx.Done():
			return
		}
	}
}

func (p *Poller) processPendingOrders(ctx context.Context) error {
	orders, err := p.storage.GetPendingOrders(ctx)
	if err != nil {
		return err
	}

	for _, order := range orders {
		if err := ctx.Err(); err != nil {
			return err
		}

		fetchedOrder, err := p.client.GetOrder(ctx, order.Number)
		if rateLimitErr, ok := errors.AsType[*RateLimitError](err); ok {
			logger.Log.Info("reached rate limit", zap.Duration("timeout", rateLimitErr.Timeout))
			return err
		}
		if errors.Is(err, model.ErrNotFound) {
			logger.Log.Info("order is not registered in accrual service", zap.String("number", order.Number))
			continue
		}
		if err != nil {
			logger.Log.Error(
				"failed to get order accrual",
				zap.Error(err),
				zap.String("number", order.Number),
			)
			continue
		}

		currentStatus, valid := fetchedOrder.MapStatus()
		if !valid {
			logger.Log.Warn("found unknown order status", zap.String("status", string(fetchedOrder.Status)))
			continue
		}

		if order.Status == currentStatus {
			continue
		}

		switch currentStatus {
		case model.OrderStatusNew:
			logger.Log.Warn("attempting reset status to new for processing order", zap.String("number", order.Number))
		case model.OrderStatusProcessing:
			err = p.storage.SetOrderProcessing(ctx, order)
		case model.OrderStatusInvalid:
			err = p.storage.SetOrderInvalid(ctx, order)
		case model.OrderStatusProcessed:
			err = p.storage.SetOrderProcessed(ctx, order, fetchedOrder.Accrual)
		}

		if err != nil {
			logger.Log.Error(
				"failed to update order status",
				zap.Error(err),
				zap.String("number", order.Number),
				zap.String("target_status", string(currentStatus)),
			)
		}
	}

	return nil
}
