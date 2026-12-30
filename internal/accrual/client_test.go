package accrual

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_GetOrder(t *testing.T) {
	type response struct {
		code    int
		body    string
		headers map[string]string
	}

	tests := []struct {
		name        string
		response    response
		wantAccrual *model.Amount
		checkErr    func(t *testing.T, err error)
	}{
		{
			name: "returns processed order with amount",
			response: response{
				code: http.StatusOK,
				body: `{"order":"12345678903","status":"PROCESSED","accrual":729.98}`,
			},
			wantAccrual: new(model.Amount(72998)),
		},
		{
			name: "returns processed order without amount",
			response: response{
				code: http.StatusOK,
				body: `{"order":"12345678903","status":"PROCESSED"}`,
			},
		},
		{
			name: "returns ErrNotFound for 204",
			response: response{
				code: http.StatusNoContent,
			},
			checkErr: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, model.ErrNotFound)
			},
		},
		{
			name: "returns RateLimitError with timeout",
			response: response{
				code:    http.StatusTooManyRequests,
				headers: map[string]string{"Retry-After": "120"},
			},
			checkErr: func(t *testing.T, err error) {
				var rl *RateLimitError
				require.ErrorAs(t, err, &rl)
				assert.Equal(t, 120*time.Second, rl.Timeout)
			},
		},
		{
			name: "returns RateLimitError with default timeout",
			response: response{
				code: http.StatusTooManyRequests,
			},
			checkErr: func(t *testing.T, err error) {
				var rl *RateLimitError
				require.ErrorAs(t, err, &rl)
				assert.Equal(t, 60*time.Second, rl.Timeout)
			},
		},
		{
			name: "returns error on broken json",
			response: response{
				code: http.StatusOK,
				body: `{"order;"12345678903","status":"PROCESSED",}`,
			},
			checkErr: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		{
			name: "returns error on 500",
			response: response{
				code: http.StatusInternalServerError,
			},
			checkErr: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				for k, v := range tt.response.headers {
					w.Header().Set(k, v)
				}
				w.WriteHeader(tt.response.code)
				w.Write([]byte(tt.response.body))
			}))
			defer ts.Close()

			client := NewClient(ts.URL, time.Second)
			order, err := client.GetOrder(t.Context(), "12345678903")

			if tt.checkErr != nil {
				tt.checkErr(t, err)
			} else {
				require.NoError(t, err)
				require.NotNil(t, order)
				assert.Equal(t, tt.wantAccrual, order.Accrual)
			}
		})
	}
}
