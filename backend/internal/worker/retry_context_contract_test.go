package worker

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRunWithRetryStopsWhenContextCancelledDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	attempts := 0
	done := make(chan error, 1)
	go func() {
		done <- RunWithRetry(ctx, RetryPolicy{Attempts: 3, BaseDelay: 200 * time.Millisecond, MaxDelay: 200 * time.Millisecond}, func(context.Context) error {
			attempts++
			if attempts == 1 {
				close(started)
			}
			return errors.New("temporary")
		})
	}()
	<-started
	cancelledAt := time.Now()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error=%v", err)
		}
		if elapsed := time.Since(cancelledAt); elapsed > 100*time.Millisecond {
			t.Fatalf("cancellation took %s", elapsed)
		}
	case <-time.After(time.Second):
		t.Fatal("retry did not stop after cancellation")
	}
	if attempts != 1 {
		t.Fatalf("attempts=%d", attempts)
	}
}
