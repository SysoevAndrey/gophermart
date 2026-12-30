package accrual

import (
	"context"
	"testing"

	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type clientMock struct {
	orders map[string]*Order
}

func (c *clientMock) GetOrder(ctx context.Context, number string) (*Order, error) {
	return c.orders[number], nil
}

type storageMock struct {
	orders   []model.Order
	statuses map[string]model.OrderStatus
	accruals map[string]*model.Amount
}

func (s *storageMock) GetPendingOrders(ctx context.Context) ([]model.Order, error) {
	return s.orders, nil
}

func (s *storageMock) SetOrderProcessing(ctx context.Context, order model.Order) error {
	s.statuses[order.Number] = model.OrderStatusProcessing
	return nil
}

func (s *storageMock) SetOrderInvalid(ctx context.Context, order model.Order) error {
	s.statuses[order.Number] = model.OrderStatusInvalid
	return nil
}

func (s *storageMock) SetOrderProcessed(ctx context.Context, order model.Order, accrual *model.Amount) error {
	s.statuses[order.Number] = model.OrderStatusProcessed
	s.accruals[order.Number] = accrual
	return nil
}

func TestPoller_processPendingOrders(t *testing.T) {
	tests := []struct {
		name           string
		storageStatus  model.OrderStatus
		serviceStatus  OrderStatus
		serviceAccrual *model.Amount
		wantStatus     model.OrderStatus
		wantAccrual    *model.Amount
	}{
		{
			name:          "NEW + REGISTERED = NEW",
			storageStatus: model.OrderStatusNew,
			serviceStatus: OrderStatusRegistered,
			wantStatus:    model.OrderStatusNew,
		},
		{
			name:          "NEW + PROCESSING = PROCESSING",
			storageStatus: model.OrderStatusNew,
			serviceStatus: OrderStatusProcessing,
			wantStatus:    model.OrderStatusProcessing,
		},
		{
			name:          "PROCESSING + PROCESSING = PROCESSING",
			storageStatus: model.OrderStatusProcessing,
			serviceStatus: OrderStatusProcessing,
			wantStatus:    model.OrderStatusProcessing,
		},
		{
			name:          "NEW + INVALID = INVALID",
			storageStatus: model.OrderStatusNew,
			serviceStatus: OrderStatusInvalid,
			wantStatus:    model.OrderStatusInvalid,
		},
		{
			name:          "PROCESSING + PROCESSED = PROCESSED",
			storageStatus: model.OrderStatusProcessing,
			serviceStatus: OrderStatusProcessed,
			wantStatus:    model.OrderStatusProcessed,
		},
		{
			name:           "PROCESSING + PROCESSED (accrual) = PROCESSED",
			storageStatus:  model.OrderStatusProcessing,
			serviceStatus:  OrderStatusProcessed,
			serviceAccrual: new(model.Amount(72998)),
			wantStatus:     model.OrderStatusProcessed,
			wantAccrual:    new(model.Amount(72998)),
		},
		{
			name:          "PROCESSING + REGISTERED = PROCESSING",
			storageStatus: model.OrderStatusProcessing,
			serviceStatus: OrderStatusRegistered,
			wantStatus:    model.OrderStatusProcessing,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := model.Order{
				Number: "12345678903",
				Status: tt.storageStatus,
			}

			client := clientMock{orders: map[string]*Order{
				order.Number: {
					Status:  tt.serviceStatus,
					Accrual: tt.serviceAccrual,
				}},
			}
			storage := storageMock{
				orders:   []model.Order{order},
				statuses: map[string]model.OrderStatus{order.Number: order.Status},
				accruals: map[string]*model.Amount{},
			}
			poller := NewPoller(&client, &storage)

			err := poller.processPendingOrders(t.Context())
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, storage.statuses[order.Number])
			assert.Equal(t, tt.wantAccrual, storage.accruals[order.Number])
		})
	}
}
