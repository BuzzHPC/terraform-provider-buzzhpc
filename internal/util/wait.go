package util

import (
	"context"
	"fmt"
	"time"
)

// WaitForCondition polls checkFn until it returns (true, nil) or the context is
// cancelled. checkFn should return (done, err). If err is non-nil the wait
// aborts immediately.
func WaitForCondition(ctx context.Context, interval, timeout time.Duration, checkFn func() (bool, error)) error {
	deadline := time.Now().Add(timeout)
	for {
		done, err := checkFn()
		if err != nil {
			return err
		}
		if done {
			return nil
		}

		if time.Now().After(deadline) {
			return fmt.Errorf("timed out after %s", timeout)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}
