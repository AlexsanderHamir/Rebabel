package executor

import (
	"context"
	"fmt"
	"time"
)

// WithTimeout executes a function with a timeout
func WithTimeout(timeout time.Duration, fn func() error) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- fn()
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return fmt.Errorf("execution timeout after %v", timeout)
	}
}
