package hash

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBcrypt(t *testing.T) {
	password := "qwerty123"

	var b Bcrypt

	firstHash, err := b.HashPassword(password)
	require.NoError(t, err)

	secondHash, err := b.HashPassword(password)
	require.NoError(t, err)

	assert.NotEqual(t, firstHash, secondHash)

	assert.True(t, b.CheckPassword(password, firstHash))
	assert.True(t, b.CheckPassword(password, secondHash))

	invalidPassword := "123qwerty"
	assert.False(t, b.CheckPassword(invalidPassword, firstHash))
}
