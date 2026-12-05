package inventory

import (
	"context"
	"errors"
	"time"
)

var ErrUnavailable = errors.New("warehouse unavailable")

// FakeChecker simulates network latency and honours cancellation.
type FakeChecker struct {
	Delay  time.Duration
	PerWH  int
	FailOn string // warehouse name that returns ErrUnavailable
}

func (f FakeChecker) Stock(ctx context.Context, warehouse, _ string) (int, error) {
	select {
	case <-time.After(f.Delay):
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	if warehouse == f.FailOn {
		return 0, ErrUnavailable
	}
	return f.PerWH, nil
}
