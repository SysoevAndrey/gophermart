package orders

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/SysoevAndrey/gophermart/internal/handler/middleware"
	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type storageMock struct {
	storageErrors
	orders map[string]int
}

type storageErrors struct {
	createOrderErr error
	getOrderErr    error
	getOrdersErr   error
}

func (s *storageMock) CreateOrder(ctx context.Context, number string, userID int) (*model.Order, error) {
	if s.createOrderErr != nil {
		return nil, s.createOrderErr
	}

	if _, exists := s.orders[number]; exists {
		return nil, model.ErrConflict
	}

	s.orders[number] = userID
	return &model.Order{
		UserID: userID,
		Number: number,
	}, nil
}

func (s *storageMock) GetOrder(ctx context.Context, number string) (*model.Order, error) {
	if s.getOrderErr != nil {
		return nil, s.getOrderErr
	}

	return &model.Order{
		UserID: s.orders[number],
		Number: number,
	}, nil
}

func (s *storageMock) GetOrders(ctx context.Context, userID int) ([]model.Order, error) {
	if s.getOrdersErr != nil {
		return nil, s.getOrdersErr
	}

	var orders []model.Order
	for number, id := range s.orders {
		if id == userID {
			orders = append(orders, model.Order{UserID: userID, Number: number})
		}
	}

	return orders, nil
}

type parser struct{}

func (p parser) Parse(tokenString string) (int, error) {
	chunks := strings.Split(tokenString, ".")

	userID, err := strconv.Atoi(chunks[0])
	if err != nil {
		return 0, err
	}

	if chunks[1] == "signed_token" {
		return userID, nil
	}

	return 0, model.ErrInvalidValue
}

func TestHandler_CreateOrder(t *testing.T) {
	tests := []struct {
		name          string
		number        string
		userID        int
		orders        map[string]int
		storageErrors storageErrors
		wantCode      int
	}{
		{
			name:     "creates new order",
			number:   "12345678903",
			userID:   42,
			wantCode: http.StatusAccepted,
		},
		{
			name:     "returns 200 on second create for same user",
			number:   "12345678903",
			userID:   42,
			orders:   map[string]int{"12345678903": 42},
			wantCode: http.StatusOK,
		},
		{
			name:     "returns 409 on second create different user",
			number:   "12345678903",
			userID:   17,
			orders:   map[string]int{"12345678903": 42},
			wantCode: http.StatusConflict,
		},
		{
			name:     "returns 422 on invalid order number",
			number:   "",
			userID:   42,
			wantCode: http.StatusUnprocessableEntity,
		},
		{
			name:          "returns 500 on create order error",
			number:        "12345678903",
			userID:        42,
			storageErrors: storageErrors{createOrderErr: errors.New("failed to create order")},
			wantCode:      http.StatusInternalServerError,
		},
		{
			name:          "returns 500 on get order error",
			number:        "12345678903",
			userID:        42,
			orders:        map[string]int{"12345678903": 42},
			storageErrors: storageErrors{getOrderErr: errors.New("failed to get order")},
			wantCode:      http.StatusInternalServerError,
		},
	}

	gin.SetMode(gin.TestMode)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := strings.NewReader(tt.number)

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", body)
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %d.signed_token", tt.userID))

			s := storageMock{
				storageErrors: tt.storageErrors,
				orders:        map[string]int{},
			}
			if len(tt.orders) > 0 {
				s.orders = tt.orders
			}

			p := parser{}

			h := NewHandler(&s)

			r := gin.New()
			r.POST("/", middleware.Auth(p), h.CreateOrder)

			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)
		})
	}
}

func TestHandler_GetOrders(t *testing.T) {
	type want struct {
		code     int
		included map[string]struct{}
		excluded map[string]struct{}
	}

	tests := []struct {
		name          string
		userID        int
		orders        map[string]int
		storageErrors storageErrors
		want          want
	}{
		{
			name:   "returns 200 with user orders",
			userID: 42,
			orders: map[string]int{
				"12345678903":      42,
				"4111111111111111": 17,
				"12345674":         42,
			},
			want: want{
				code: http.StatusOK,
				included: map[string]struct{}{
					"12345678903": {},
					"12345674":    {},
				},
				excluded: map[string]struct{}{
					"4111111111111111": {},
				},
			},
		},
		{
			name:   "returns 204 when no orders found",
			userID: 42,
			want:   want{code: http.StatusNoContent},
		},
		{
			name:          "returns 500 on get orders error",
			userID:        42,
			storageErrors: storageErrors{getOrdersErr: errors.New("failed to get orders")},
			want:          want{code: http.StatusInternalServerError},
		},
	}

	gin.SetMode(gin.TestMode)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %d.signed_token", tt.userID))

			s := storageMock{
				storageErrors: tt.storageErrors,
				orders:        map[string]int{},
			}
			if len(tt.orders) > 0 {
				s.orders = tt.orders
			}

			p := parser{}

			h := NewHandler(&s)

			r := gin.New()
			r.GET("/", middleware.Auth(p), h.GetOrders)

			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.want.code, rec.Code)

			for number := range tt.want.included {
				assert.Contains(t, rec.Body.String(), number)
			}
			for number := range tt.want.excluded {
				assert.NotContains(t, rec.Body.String(), number)
			}
		})
	}
}
