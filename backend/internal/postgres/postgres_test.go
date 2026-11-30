package postgres

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPingWithRetry(t *testing.T) {
	errDown := errors.New("down")
	tests := []struct {
		name      string
		canceled  bool
		failures  int
		wantErr   error
		wantCalls int
		minCalls  int
	}{
		{name: "retry then success", failures: 2, wantCalls: 3},
		{name: "budget spent", failures: 1000, wantErr: context.DeadlineExceeded, minCalls: 2},
		{name: "ctx done", canceled: true, failures: 1000, wantErr: context.Canceled, wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			if tt.canceled {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			calls := 0
			ping := func(context.Context) error {
				calls++
				if calls <= tt.failures {
					return errDown
				}
				return nil
			}
			checkPingErr(t, pingWithRetry(ctx, ping, 100*time.Millisecond, time.Millisecond), tt.wantErr, errDown)
			if tt.wantCalls != 0 && calls != tt.wantCalls {
				t.Fatalf("calls = %d, want %d", calls, tt.wantCalls)
			}
			if calls < tt.minCalls {
				t.Fatalf("calls = %d, want at least %d", calls, tt.minCalls)
			}
		})
	}
}

// checkPingErr fails t unless err is nil for a nil want, or wraps both want and the last ping error.
func checkPingErr(t *testing.T, err, want, last error) {
	t.Helper()
	if want == nil {
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		return
	}
	if !errors.Is(err, want) || !errors.Is(err, last) {
		t.Fatalf("err = %v, want %v and %v", err, want, last)
	}
}
