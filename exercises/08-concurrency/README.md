# Week 6 — Concurrency

Implement `concurrency.go`, then check it compiles and vets cleanly:

```sh
go build ./exercises/08-concurrency/
go vet ./exercises/08-concurrency/
```

When you call this code from a `main` package, run it with `go run -race` to catch data races.

| Function | Pattern |
|----------|---------|
| `ParallelSum` | fan-out / fan-in with a WaitGroup or results channel |
| `Generate`, `Square` | pipeline stages; the **sender closes** |
| `Merge` | fan-in; closing the output only after all inputs are drained |
| `WorkerPool` | bounded concurrency: N workers reading from a jobs channel |
| `SafeCounter` | `sync.Mutex` protecting a map (maps aren't goroutine-safe) |

Questions to answer for every goroutine you start: **who stops it, and when?** A goroutine blocked forever on a send is a leak.

**Stretch:** rewrite `WorkerPool` with `golang.org/x/sync/errgroup` and `g.SetLimit(n)`; add cancellation so the first error stops the rest (that's next week's topic).

Read: Tour of Go — Concurrency; [Pipelines and cancellation](https://go.dev/blog/pipelines).
