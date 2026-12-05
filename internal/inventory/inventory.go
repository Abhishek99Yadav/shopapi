package inventory

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

// Checker queries one warehouse. Real impl = HTTP/gRPC call; tests use a fake.
type Checker interface {
	Stock(ctx context.Context, warehouse, productID string) (int, error)
}

type Service struct {
	checker    Checker
	warehouses []string
	timeout    time.Duration
}

func NewService(c Checker, warehouses []string, timeout time.Duration) *Service {
	return &Service{checker: c, warehouses: warehouses, timeout: timeout}
}

// Total fans out to every warehouse concurrently.
// First error cancels the rest; whole call is bounded by s.timeout.
func (s *Service) Total(ctx context.Context, productID string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(4) // max concurrent calls

	counts := make([]int, len(s.warehouses)) // each goroutine writes its own index: no lock needed
	for i, wh := range s.warehouses {
		g.Go(func() error {
			n, err := s.checker.Stock(ctx, wh, productID)
			if err != nil {
				return fmt.Errorf("warehouse %s: %w", wh, err)
			}
			counts[i] = n
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return 0, err
	}

	total := 0
	for _, n := range counts {
		total += n
	}
	return total, nil
}
