package concurrency

import (
	"errors"
	"runtime"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestParallelSum(t *testing.T) {
	nums := make([]int, 1000)
	want := 0
	for i := range nums {
		nums[i] = i
		want += i
	}
	for _, parts := range []int{0, 1, 3, 7, 1000, 5000} {
		if got := ParallelSum(nums, parts); got != want {
			t.Errorf("ParallelSum(parts=%d) = %d, want %d", parts, got, want)
		}
	}
}

func collect(t *testing.T, ch <-chan int) []int {
	t.Helper()
	if ch == nil {
		t.Fatal("got a nil channel")
	}
	var out []int
	timeout := time.After(2 * time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, v)
		case <-timeout:
			t.Fatal("timed out: is the channel ever closed?")
		}
	}
}

func TestPipeline(t *testing.T) {
	got := collect(t, Square(Square(Generate(1, 2, 3))))
	if want := []int{1, 16, 81}; !slices.Equal(got, want) {
		t.Errorf("pipeline = %v, want %v", got, want)
	}
}

func TestMerge(t *testing.T) {
	got := collect(t, Merge(Generate(1, 2), Generate(3), Generate(4, 5, 6)))
	sort.Ints(got)
	if want := []int{1, 2, 3, 4, 5, 6}; !slices.Equal(got, want) {
		t.Errorf("Merge = %v, want %v", got, want)
	}
}

func TestWorkerPool(t *testing.T) {
	jobs := []string{"a", "bb", "ccc", "dddd", "bad", "eeeee"}
	var active, peak int32
	process := func(s string) (int, error) {
		n := atomic.AddInt32(&active, 1)
		for {
			p := atomic.LoadInt32(&peak)
			if n <= p || atomic.CompareAndSwapInt32(&peak, p, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		if s == "bad" {
			return 0, errors.New("boom")
		}
		return len(s), nil
	}
	start := time.Now()
	results := WorkerPool(jobs, 3, process)
	if len(results) != len(jobs) {
		t.Fatalf("got %d results, want %d", len(results), len(jobs))
	}
	seen := map[string]bool{}
	for _, r := range results {
		if seen[r.Input] {
			t.Errorf("job %q processed twice", r.Input)
		}
		seen[r.Input] = true
		if r.Input == "bad" {
			if r.Err == nil {
				t.Error("expected error for job bad")
			}
		} else if r.Output != len(r.Input) || r.Err != nil {
			t.Errorf("result %+v is wrong", r)
		}
	}
	if peak > 3 {
		t.Errorf("peak concurrency %d exceeds 3 workers", peak)
	}
	if peak < 2 || time.Since(start) > 100*time.Millisecond {
		t.Errorf("jobs don't seem to run in parallel (peak %d, took %v)", peak, time.Since(start))
	}
}

func TestSafeCounter(t *testing.T) {
	var c SafeCounter
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Inc("k")
				runtime.Gosched()
			}
		}()
	}
	wg.Wait()
	if got := c.Value("k"); got != 10000 {
		t.Errorf("Value = %d, want 10000", got)
	}
}
