package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManager_Parse(t *testing.T) {
	tests := []struct {
		name      string
		tokenFunc func(t *testing.T) string
		want      int
		wantErr   error
	}{
		{
			name: "parses valid token",
			tokenFunc: func(t *testing.T) string {
				m := NewManager("secret")
				token, err := m.Build(42)
				require.NoError(t, err)
				return token
			},
			want: 42,
		},
		{
			name: "throws error on failed sign check",
			tokenFunc: func(t *testing.T) string {
				m := NewManager("old_secret")
				id, err := m.Build(42)
				require.NoError(t, err)
				return id
			},
			wantErr: jwt.ErrSignatureInvalid,
		},
		{
			name: "throws error on random string",
			tokenFunc: func(t *testing.T) string {
				return "x23ajh58xljhr453"
			},
			wantErr: jwt.ErrTokenMalformed,
		},
		{
			name: "throws error on expired key",
			tokenFunc: func(t *testing.T) string {
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
					RegisteredClaims: jwt.RegisteredClaims{
						ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * -1)),
					},
					UserID: 42,
				})

				tokenString, err := token.SignedString([]byte("secret"))
				require.NoError(t, err)

				return tokenString
			},
			wantErr: jwt.ErrTokenExpired,
		},
		{
			name: "throws error on different sigh algorithm",
			tokenFunc: func(t *testing.T) string {
				token := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{
					RegisteredClaims: jwt.RegisteredClaims{
						ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
					},
					UserID: 42,
				})

				tokenString, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
				require.NoError(t, err)

				return tokenString
			},
			wantErr: jwt.ErrTokenUnverifiable,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenString := tt.tokenFunc(t)

			m := NewManager("secret")
			id, err := m.Parse(tokenString)

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, id)
		})
	}
}
