package ctx

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestSleepContext(t *testing.T) {
	if err := SleepContext(context.Background(), 10*time.Millisecond); err != nil {
		t.Errorf("uncancelled sleep returned %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(10 * time.Millisecond); cancel() }()
	start := time.Now()
	err := SleepContext(ctx, time.Second)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Error("SleepContext did not return early on cancel")
	}
}

func TestWithTimeout(t *testing.T) {
	err := WithTimeout(context.Background(), 20*time.Millisecond, func(ctx context.Context) error {
		return SleepContext(ctx, time.Second)
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want DeadlineExceeded", err)
	}
	err = WithTimeout(context.Background(), time.Second, func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			return errors.New("no deadline set on ctx")
		}
		return nil
	})
	if err != nil {
		t.Errorf("fast fn err = %v", err)
	}
}

func TestRetry(t *testing.T) {
	var calls int32
	err := Retry(context.Background(), 5, time.Millisecond, func() error {
		if atomic.AddInt32(&calls, 1) < 3 {
			return errors.New("flaky")
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Errorf("Retry = %v after %d calls, want nil after 3", err, calls)
	}

	boom := errors.New("boom")
	calls = 0
	if err := Retry(context.Background(), 3, time.Millisecond, func() error { atomic.AddInt32(&calls, 1); return boom }); !errors.Is(err, boom) || calls != 3 {
		t.Errorf("Retry always-fail = %v after %d calls", err, calls)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = Retry(ctx, 100, 50*time.Millisecond, func() error { return boom })
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 500*time.Millisecond {
		t.Errorf("Retry with expiring ctx = %v after %v", err, time.Since(start))
	}
}

func TestFirstOf(t *testing.T) {
	var cancelled int32
	slow := func(ctx context.Context) (string, error) {
		if err := SleepContext(ctx, time.Second); err != nil {
			atomic.AddInt32(&cancelled, 1)
			return "", err
		}
		return "slow", nil
	}
	fast := func(ctx context.Context) (string, error) {
		SleepContext(ctx, 10*time.Millisecond)
		return "fast", nil
	}
	failing := func(ctx context.Context) (string, error) { return "", errors.New("nope") }

	start := time.Now()
	got, err := FirstOf(context.Background(), slow, failing, fast, slow)
	if err != nil || got != "fast" {
		t.Errorf("FirstOf = %q, %v, want fast", got, err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Error("FirstOf waited for the slow functions")
	}
	time.Sleep(50 * time.Millisecond)
	if atomic.LoadInt32(&cancelled) != 2 {
		t.Errorf("%d slow fns saw cancellation, want 2", cancelled)
	}

	if _, err := FirstOf(context.Background(), failing, failing); err == nil {
		t.Error("FirstOf with all failures returned nil error")
	}
}
