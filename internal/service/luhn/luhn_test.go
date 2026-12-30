package luhn

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name  string
		value []byte
		want  bool
	}{
		{name: "returns true for valid sequence", value: []byte("12345678903"), want: true},
		{name: "returns false for invalid sequence", value: []byte("12345678902"), want: false},
		{name: "returns false for short sequence", value: []byte("0"), want: false},
		{name: "returns false for non numeric sequence", value: []byte("12345678903\n"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid := IsValid(tt.value)
			assert.Equal(t, tt.want, valid)
		})
	}
}

func Test_parseASCIIDigit(t *testing.T) {
	type want struct {
		value  int
		parsed bool
	}

	tests := []struct {
		name string
		b    byte
		want want
	}{
		{name: "parses digit", b: '7', want: want{7, true}},
		{name: "doesn't parse letter", b: 'a', want: want{0, false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, parsed := parseASCIIDigit(tt.b)
			assert.Equal(t, tt.want.value, value)
			assert.Equal(t, tt.want.parsed, parsed)
		})
	}
}
