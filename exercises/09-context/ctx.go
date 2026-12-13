// Package ctx covers Week 7: context.Context for cancellation and deadlines.
package ctx

import (
	"context"
	"time"
)

// SleepContext waits for d, or returns ctx.Err() early if ctx is done.
// Hint: select on time.After(d) (or a time.Timer) and ctx.Done().
func SleepContext(ctx context.Context, d time.Duration) error {
	// TODO
	return nil
}

// WithTimeout runs fn with a child context that expires after d.
// It returns fn's error. fn is expected to respect ctx.
// Remember: always `defer cancel()`.
func WithTimeout(ctx context.Context, d time.Duration, fn func(context.Context) error) error {
	// TODO
	return nil
}

// Retry calls fn up to `attempts` times, waiting `delay` between failures.
// It returns nil on the first success, or the last error. If ctx is
// cancelled while waiting, it returns ctx.Err() immediately.
func Retry(ctx context.Context, attempts int, delay time.Duration, fn func() error) error {
	// TODO
	return nil
}

// FirstOf runs every fn concurrently and returns the first successful
// result. As soon as one succeeds, the context passed to the others is
// cancelled. If all fail, return any one of the errors.
func FirstOf(ctx context.Context, fns ...func(context.Context) (string, error)) (string, error) {
	// TODO
	return "", nil
}
