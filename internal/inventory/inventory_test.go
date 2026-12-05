package inventory

import (
	"context"
	"errors"
	"testing"
	"time"
)

var warehouses = []string{"noida", "mumbai", "bengaluru"}

func TestTotal(t *testing.T) {
	tests := []struct {
		name      string
		checker   FakeChecker
		timeout   time.Duration
		wantTotal int
		wantErr   error
	}{
		{"all succeed", FakeChecker{Delay: 10 * time.Millisecond, PerWH: 5}, time.Second, 15, nil},
		{"one fails", FakeChecker{Delay: 10 * time.Millisecond, PerWH: 5, FailOn: "mumbai"}, time.Second, 0, ErrUnavailable},
		{"too slow", FakeChecker{Delay: 500 * time.Millisecond, PerWH: 5}, 50 * time.Millisecond, 0, context.DeadlineExceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := NewService(tc.checker, warehouses, tc.timeout)
			got, err := svc.Total(t.Context(), "p1")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.wantTotal {
				t.Errorf("total = %d, want %d", got, tc.wantTotal)
			}
		})
	}
}

// Proves calls run concurrently: 3 × 100ms sequential would be ≥300ms.
func TestTotalIsConcurrent(t *testing.T) {
	svc := NewService(FakeChecker{Delay: 100 * time.Millisecond, PerWH: 1}, warehouses, time.Second)
	start := time.Now()
	if _, err := svc.Total(t.Context(), "p1"); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Errorf("took %v; calls are not running concurrently", elapsed)
	}
}
