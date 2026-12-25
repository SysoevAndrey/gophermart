package balance

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SysoevAndrey/gophermart/internal/handler/middleware"
	"github.com/SysoevAndrey/gophermart/internal/handler/middleware/authtest"
	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type storageMock struct {
	balances     map[int]model.Balance
	transactions map[int][]model.Transaction
	err          error
}

type transaction struct {
	tType model.TransactionType
	diff  model.Amount
}

func (s *storageMock) GetBalance(ctx context.Context, userID int) (*model.Balance, error) {
	if s.err != nil {
		return nil, s.err
	}

	balance, found := s.balances[userID]
	if !found {
		return nil, model.ErrNotFound
	}

	return &balance, nil
}

func (s *storageMock) Withdraw(
	ctx context.Context,
	order string,
	sum model.Amount,
	userID int,
) error {
	if s.err != nil {
		return s.err
	}

	balance, found := s.balances[userID]
	if !found {
		return model.ErrNotFound
	}

	balance.Current -= sum
	balance.Withdrawn += sum

	s.balances[userID] = balance

	return nil
}

func (s *storageMock) GetWithdrawals(ctx context.Context, userID int) ([]model.Transaction, error) {
	if s.err != nil {
		return nil, s.err
	}

	transactions, found := s.transactions[userID]
	if !found {
		return []model.Transaction{}, nil
	}

	var withdrawals []model.Transaction
	for _, t := range transactions {
		if t.Type == model.TransactionTypeWithdrawal {
			withdrawals = append(withdrawals, t)
		}
	}

	return withdrawals, nil
}

func TestHandler_GetBalance(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode int
		wantBody bool
	}{
		{
			name:     "returns balance to user",
			wantCode: http.StatusOK,
			wantBody: true,
		},
		{
			name:     "returns 500 on storage error",
			err:      errors.New("failed to get balance"),
			wantCode: http.StatusInternalServerError,
		},
	}

	gin.SetMode(gin.TestMode)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			authtest.Authorize(req, 42)

			s := storageMock{
				balances: map[int]model.Balance{
					42: {
						UserID:    42,
						Current:   50050,
						Withdrawn: 4200,
					},
				},
				transactions: map[int][]model.Transaction{},
				err:          tt.err,
			}

			p := authtest.NewParser()

			h := NewHandler(&s)

			r := gin.New()
			r.Use(middleware.Auth(p))
			r.GET("/", h.GetBalance)

			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)

			if tt.wantBody {
				assert.JSONEq(t, `{"current": 500.5, "withdrawn": 42}`, rec.Body.String())
			}
		})
	}
}

func TestHandler_Withdraw(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		err         error
		wantCode    int
		wantBalance *model.Balance
	}{
		{
			name:        "returns 200 on successful transaction",
			body:        `{"order": "2377225624", "sum": 17.03}`,
			wantCode:    http.StatusOK,
			wantBalance: &model.Balance{Current: 48347, Withdrawn: 5903},
		},
		{
			name:     "returns 400 on invalid body",
			body:     `{"order: "2377225624"; "sum": k8s}`,
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "returns 422 on invalid order number",
			body:     `{"order": "2377225620", "sum": 17}`,
			wantCode: http.StatusUnprocessableEntity,
		},
		{
			name:     "returns 422 on invalid sum value",
			body:     `{"order": "2377225624", "sum": -17}`,
			wantCode: http.StatusUnprocessableEntity,
		},
		{
			name:     "returns 402 on insufficient funds error",
			body:     `{"order": "2377225624", "sum": 1024}`,
			err:      model.ErrInsufficientFunds,
			wantCode: http.StatusPaymentRequired,
		},
		{
			name:     "returns 409 on order duplication",
			body:     `{"order": "2377225624", "sum": 17}`,
			err:      model.ErrConflict,
			wantCode: http.StatusConflict,
		},
		{
			name:     "returns 500 on storage error",
			body:     `{"order": "2377225624", "sum": 17}`,
			err:      errors.New("failed to withdraw"),
			wantCode: http.StatusInternalServerError,
		},
	}

	gin.SetMode(gin.TestMode)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := strings.NewReader(tt.body)

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", body)
			authtest.Authorize(req, 42)

			s := storageMock{
				balances: map[int]model.Balance{
					42: {
						UserID:    42,
						Current:   50050,
						Withdrawn: 4200,
					},
				},
				transactions: map[int][]model.Transaction{},
				err:          tt.err,
			}

			p := authtest.NewParser()

			h := NewHandler(&s)

			r := gin.New()
			r.Use(middleware.Auth(p))
			r.POST("/", h.Withdraw)

			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)

			if tt.wantBalance != nil {
				assert.Equal(t, tt.wantBalance.Current, s.balances[42].Current)
				assert.Equal(t, tt.wantBalance.Withdrawn, s.balances[42].Withdrawn)
			}
		})
	}
}

func TestHandler_GetWithdrawals(t *testing.T) {
	tests := []struct {
		name     string
		seed     bool
		err      error
		wantCode int
		wantBody bool
	}{
		{
			name:     "returns 200 with user withdrawals",
			seed:     true,
			wantCode: http.StatusOK,
			wantBody: true,
		},
		{
			name:     "returns 204 when no withdrawals found",
			wantCode: http.StatusNoContent,
		},
		{
			name:     "returns 500 on storage error",
			err:      errors.New("failed to get withdrawals"),
			wantCode: http.StatusInternalServerError,
		},
	}

	gin.SetMode(gin.TestMode)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			authtest.Authorize(req, 42)

			s := storageMock{
				balances: map[int]model.Balance{
					42: {
						UserID:    42,
						Current:   50050,
						Withdrawn: 4200,
					},
				},
				transactions: map[int][]model.Transaction{},
				err:          tt.err,
			}

			if tt.seed {
				s.transactions = map[int][]model.Transaction{
					42: {
						{
							OrderNumber: "5555555555554444",
							Type:        model.TransactionTypeWithdrawal,
							Diff:        2068,
							ProcessedAt: time.Date(2026, time.December, 25, 20, 18, 0, 0, time.UTC),
						},
						{
							OrderNumber: "4012888888881881",
							Type:        model.TransactionTypeWithdrawal,
							Diff:        2132,
							ProcessedAt: time.Date(2026, time.December, 25, 20, 16, 0, 0, time.UTC),
						},
						{
							OrderNumber: "4111111111111111",
							Type:        model.TransactionTypeAccrual,
							Diff:        54250,
							ProcessedAt: time.Date(2026, time.December, 25, 20, 12, 0, 0, time.UTC),
						},
					},
				}
			}

			p := authtest.NewParser()

			h := NewHandler(&s)

			r := gin.New()
			r.Use(middleware.Auth(p))
			r.GET("/", h.GetWithdrawals)

			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)

			if tt.wantBody {
				assert.JSONEq(
					t,
					`[
						{
							"order": "5555555555554444",
							"sum": 20.68,
							"processed_at": "2026-12-25T20:18:00Z"
						},
						{
							"order": "4012888888881881",
							"sum": 21.32,
							"processed_at": "2026-12-25T20:16:00Z"
						}
					]`,
					rec.Body.String(),
				)
			}
		})
	}
}
