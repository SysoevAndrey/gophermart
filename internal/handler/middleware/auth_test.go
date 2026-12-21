package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type parser struct{}

func (p parser) Parse(tokenString string) (int, error) {
	if tokenString == "signed_token" {
		return 42, nil
	}

	return 0, model.ErrInvalidValue
}

func TestAuth(t *testing.T) {
	type want struct {
		calls  int
		status int
		id     int
	}

	tests := []struct {
		name         string
		setupRequest func(r *http.Request)
		want         want
	}{
		{
			name: "checks Authorization header",
			setupRequest: func(r *http.Request) {
				r.Header.Set("Authorization", "Bearer signed_token")
			},
			want: want{
				calls:  1,
				status: http.StatusOK,
				id:     42,
			},
		},
		{
			name: "throws 401 on missing Authorization header",
			want: want{
				calls:  0,
				status: http.StatusUnauthorized,
			},
		},
		{
			name: "throws 401 on Authorization header type mismatch",
			setupRequest: func(r *http.Request) {
				r.Header.Set("Authorization", "Basic signed_token")
			},
			want: want{
				calls:  0,
				status: http.StatusUnauthorized,
			},
		},
		{
			name: "throws 401 on missing Authorization header value",
			setupRequest: func(r *http.Request) {
				r.Header.Set("Authorization", "Bearer   ")
			},
			want: want{
				calls:  0,
				status: http.StatusUnauthorized,
			},
		},
		{
			name: "throws 401 on parser error",
			setupRequest: func(r *http.Request) {
				r.Header.Set("Authorization", "Bearer invalid_token")
			},
			want: want{
				calls:  0,
				status: http.StatusUnauthorized,
			},
		},
	}

	gin.SetMode(gin.TestMode)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)

			if tt.setupRequest != nil {
				tt.setupRequest(req)
			}

			p := parser{}

			r := gin.New()
			r.Use(Auth(p))

			calls := 0
			r.GET("/", func(ctx *gin.Context) {
				calls++
				id, found := UserID(ctx)
				assert.True(t, found)
				assert.Equal(t, tt.want.id, id)

				ctx.Status(http.StatusOK)
			})

			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.want.calls, calls)
			assert.Equal(t, tt.want.status, rec.Code)
		})
	}
}
