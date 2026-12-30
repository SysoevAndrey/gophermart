package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type storageMock struct {
	users map[string]string
	err   error
}

func (s *storageMock) CreateUser(ctx context.Context, user model.User) (*model.User, error) {
	if s.err != nil {
		return nil, s.err
	}

	s.users[user.Login] = user.PasswordHash
	return &model.User{
		ID:           42,
		Login:        user.Login,
		PasswordHash: user.PasswordHash,
	}, nil
}

func (s *storageMock) GetUser(ctx context.Context, login string) (*model.User, error) {
	if s.err != nil {
		return nil, s.err
	}

	passwordHash, found := s.users[login]
	if !found {
		return nil, model.ErrNotFound
	}

	return &model.User{
		ID:           42,
		Login:        login,
		PasswordHash: passwordHash,
	}, nil
}

type hashMock struct {
	err error
}

func (h *hashMock) HashPassword(password string) (string, error) {
	if h.err != nil {
		return "", h.err
	}
	return password + "_hashed", nil
}

func (h *hashMock) CheckPassword(password, hash string) bool {
	if h.err != nil {
		return false
	}
	return password+"_hashed" == hash
}

type tokenMock struct {
	err error
}

func (t *tokenMock) Build(id int) (string, error) {
	if t.err != nil {
		return "", t.err
	}
	return strconv.Itoa(id) + "_access_token", nil
}

func TestHandler_Register(t *testing.T) {
	type want struct {
		status int
		token  string
	}

	tests := []struct {
		name       string
		body       string
		storageErr error
		hashErr    error
		tokenErr   error
		want       want
	}{
		{
			name: "creates user, returns access token",
			want: want{status: http.StatusOK, token: "42_access_token"},
		},
		{
			name: "returns 400 on invalid json",
			body: `{"login: "test_user", password": ""qwerty",}`,
			want: want{status: http.StatusBadRequest},
		},
		{
			name: "returns 400 on empty login",
			body: `{"login": "", "password": "qwerty"}`,
			want: want{status: http.StatusBadRequest},
		},
		{
			name: "returns 400 on empty password",
			body: `{"login": "test_user", "password": ""}`,
			want: want{status: http.StatusBadRequest},
		},
		{
			name:       "returns 409 on conflict",
			storageErr: model.ErrConflict,
			want:       want{status: http.StatusConflict},
		},
		{
			name:    "returns 500 on hasher error",
			hashErr: errors.New("unexpected error"),
			want:    want{status: http.StatusInternalServerError},
		},
		{
			name:       "returns 500 on storage error",
			storageErr: errors.New("unexpected error"),
			want:       want{status: http.StatusInternalServerError},
		},
		{
			name:     "returns 500 on token error",
			tokenErr: errors.New("unexpected error"),
			want:     want{status: http.StatusInternalServerError},
		},
	}

	gin.SetMode(gin.TestMode)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"login": "test_user", "password": "qwerty"}`
			if len(tt.body) > 0 {
				body = tt.body
			}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

			sm := storageMock{err: tt.storageErr, users: map[string]string{}}
			tm := tokenMock{err: tt.tokenErr}
			hm := hashMock{err: tt.hashErr}

			h := NewHandler(&sm, &tm, &hm)

			r := gin.New()
			r.POST("/", h.Register)

			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.want.status, rec.Code)

			if len(tt.want.token) > 0 {
				var body model.UserAuthResponsePayload
				err := json.NewDecoder(rec.Body).Decode(&body)
				require.NoError(t, err)

				assert.Equal(t, tt.want.token, body.AccessToken)
				assert.Equal(t, "Bearer", body.TokenType)

				passwordHash, found := sm.users["test_user"]
				require.True(t, found)
				assert.Equal(t, "qwerty_hashed", passwordHash)

				header := rec.Header().Get("Authorization")
				assert.Equal(t, "Bearer "+tt.want.token, header)
			}
		})
	}
}

func TestHandler_Login(t *testing.T) {
	type want struct {
		status int
		token  string
	}

	tests := []struct {
		name       string
		body       string
		storageErr error
		tokenErr   error
		want       want
	}{
		{
			name: "authenticates user, returns access token",
			want: want{status: http.StatusOK, token: "42_access_token"},
		},
		{
			name: "returns 400 on invalid json",
			body: `{"login: "test_user", password": ""qwerty",}`,
			want: want{status: http.StatusBadRequest},
		},
		{
			name: "returns 400 on empty login",
			body: `{"login": "", "password": "qwerty"}`,
			want: want{status: http.StatusBadRequest},
		},
		{
			name: "returns 400 on empty password",
			body: `{"login": "test_user", "password": ""}`,
			want: want{status: http.StatusBadRequest},
		},
		{
			name: "returns 401 on missing user login",
			body: `{"login": "test_user_2", "password": "qwerty"}`,
			want: want{status: http.StatusUnauthorized},
		},
		{
			name: "returns 401 on invalid password",
			body: `{"login": "test_user", "password": "123456"}`,
			want: want{status: http.StatusUnauthorized},
		},
		{
			name:       "returns 500 on storage error",
			storageErr: errors.New("unexpected error"),
			want:       want{status: http.StatusInternalServerError},
		},
		{
			name:     "returns 500 on token error",
			tokenErr: errors.New("unexpected error"),
			want:     want{status: http.StatusInternalServerError},
		},
	}

	gin.SetMode(gin.TestMode)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"login": "test_user", "password": "qwerty"}`
			if len(tt.body) > 0 {
				body = tt.body
			}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

			sm := storageMock{err: tt.storageErr, users: map[string]string{"test_user": "qwerty_hashed"}}
			tm := tokenMock{err: tt.tokenErr}
			hm := hashMock{}

			h := NewHandler(&sm, &tm, &hm)

			r := gin.New()
			r.POST("/", h.Login)

			r.ServeHTTP(rec, req)

			assert.Equal(t, tt.want.status, rec.Code)

			if len(tt.want.token) > 0 {
				var body model.UserAuthResponsePayload
				err := json.NewDecoder(rec.Body).Decode(&body)
				require.NoError(t, err)

				assert.Equal(t, tt.want.token, body.AccessToken)
				assert.Equal(t, "Bearer", body.TokenType)

				header := rec.Header().Get("Authorization")
				assert.Equal(t, "Bearer "+tt.want.token, header)
			}
		})
	}
}
