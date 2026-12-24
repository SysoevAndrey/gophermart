package balance

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SysoevAndrey/gophermart/internal/handler/middleware"
	"github.com/SysoevAndrey/gophermart/internal/handler/middleware/authtest"
	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type storageMock struct {
	balances map[int]model.Balance
	err      error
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
				err: tt.err,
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
