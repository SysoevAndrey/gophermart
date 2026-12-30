package authtest

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/SysoevAndrey/gophermart/internal/model"
)

type Parser struct{}

func NewParser() Parser {
	return Parser{}
}

func (p Parser) Parse(tokenString string) (int, error) {
	chunks := strings.Split(tokenString, ".")

	if len(chunks) != 2 {
		return 0, errors.New("invalid token")
	}

	userID, err := strconv.Atoi(chunks[0])
	if err != nil {
		return 0, err
	}

	if chunks[1] == "signed_token" {
		return userID, nil
	}

	return 0, model.ErrInvalidValue
}

func Authorize(request *http.Request, userID int) {
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %d.signed_token", userID))
}
