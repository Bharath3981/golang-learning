# Week 7a — context

Implement `ctx.go`, run `go test -race ./exercises/09-context/ -v`.

- `ctx context.Context` is the **first parameter** of anything that blocks, does I/O, or can be cancelled.
- Never store a context in a struct; pass it down the call chain.
- `context.WithCancel` / `WithTimeout` / `WithDeadline` return a `cancel` func. Always `defer cancel()` to avoid leaks.
- Check `<-ctx.Done()` inside `select`; report `ctx.Err()` (`context.Canceled` or `context.DeadlineExceeded`).
- `FirstOf` must not leak goroutines: the losers still need somewhere to send (a buffered channel sized `len(fns)` is the simplest fix).

Read: [Go Concurrency Patterns: Context](https://go.dev/blog/context).
