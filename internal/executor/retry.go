package executor

import (
	"fmt"
	"time"
)

// RetryConfig holds retry configuration
type RetryConfig struct {
	Retryable  bool
	MaxRetries int
}

// Retry executes a function with retry logic
func Retry(fn func() error, config RetryConfig) error {
	if !config.Retryable {
		return fn()
	}

	var lastErr error
	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err
			if attempt < config.MaxRetries {
				// TODO: Add exponential backoff
				time.Sleep(time.Second * time.Duration(attempt+1))
			}
		}
	}

	return fmt.Errorf("max retries exceeded: %w", lastErr)
}
