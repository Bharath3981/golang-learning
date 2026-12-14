// Package concurrency covers Week 6: goroutines, channels, select,
// sync.WaitGroup, sync.Mutex, and worker pools.
//
// Run any program that uses this package with the race detector:
//
//	go run -race ./path/to/your/main
package concurrency

import "sync"

// ParallelSum splits nums into `parts` chunks, sums each chunk in its own
// goroutine, and combines the results. parts < 1 is treated as 1.
// Hint: a buffered results channel OR a WaitGroup + per-goroutine slot.
func ParallelSum(nums []int, parts int) int {
	// TODO
	return 0
}

// Generate returns a channel that emits each of nums and is then closed.
// (The goroutine that sends is the one that closes.)
func Generate(nums ...int) <-chan int {
	// TODO
	return nil
}

// Square reads from in, emits each value squared, and closes its output
// when in is closed. Generate -> Square -> Square forms a pipeline.
func Square(in <-chan int) <-chan int {
	// TODO
	return nil
}

// Merge fans in several channels into one. The output closes once ALL
// inputs are closed. Hint: one goroutine per input + a WaitGroup, and a
// separate goroutine that waits and then closes the output.
func Merge(chans ...<-chan int) <-chan int {
	// TODO
	return nil
}

// Result is the outcome of processing one job.
type Result struct {
	Input  string
	Output int
	Err    error
}

// WorkerPool processes every job with process(), using exactly `workers`
// goroutines, and returns all results (any order). No job may be lost or
// processed twice.
func WorkerPool(jobs []string, workers int, process func(string) (int, error)) []Result {
	// TODO
	return nil
}

// SafeCounter can be incremented from many goroutines at once.
type SafeCounter struct {
	mu     sync.Mutex
	counts map[string]int
}

// Inc increments the count for key. The zero value must be usable, so
// lazily create the map.
func (c *SafeCounter) Inc(key string) {
	// TODO
}

// Value returns the count for key.
func (c *SafeCounter) Value(key string) int {
	// TODO
	return 0
}
