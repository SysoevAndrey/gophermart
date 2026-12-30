package accrual

import (
	"fmt"
	"time"
)

type RateLimitError struct {
	Timeout time.Duration
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("too many requests. retry after: %s", e.Timeout)
}
