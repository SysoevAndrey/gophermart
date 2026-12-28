package accrual

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/SysoevAndrey/gophermart/internal/model"
)

type Client struct {
	client http.Client
	host   string
}

func NewClient(host string, timeout time.Duration) *Client {
	return &Client{
		client: http.Client{Timeout: timeout},
		host:   host,
	}
}

func (c *Client) GetOrder(ctx context.Context, number string) (*Order, error) {
	path := fmt.Sprintf("/api/orders/%s", number)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.host+path, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, model.ErrNotFound
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		timeoutRaw := resp.Header.Get("Retry-After")
		seconds, err := strconv.Atoi(timeoutRaw)
		if err != nil {
			seconds = 60
		}

		duration := time.Duration(seconds) * time.Second
		return nil, &RateLimitError{Timeout: duration}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get order: %d", resp.StatusCode)
	}

	var order Order
	if err := json.NewDecoder(resp.Body).Decode(&order); err != nil {
		return nil, err
	}

	return &order, nil
}
