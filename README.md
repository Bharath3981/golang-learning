# golang-learning

My hands-on path to learning Go, written for someone who already knows how to program.

- **[PLAN.md](PLAN.md)** — the 8-week schedule, key ideas per week, and resources.
- **[exercises/](exercises)** — one folder per topic. Each has stub functions and a test suite. Make the tests pass.
- **[docs/](docs/README.md)** — the deep guide: fundamentals, how Go is built (compiler, linker, what it's written in), the runtime (scheduler, GC, memory), data structure internals, memory model, generics, cross-compilation.
- **[projects/](projects)** — three capstone specs: a CLI tool, a REST API, and a concurrent worker.

## How to use this repo

```sh
go version                                # 1.24 or newer
go test ./...                             # everything fails at first: that's the to-do list
go test ./exercises/01-basics/ -v         # work one folder at a time
go test -race ./exercises/08-concurrency/ # always use -race for concurrent code
go vet ./...                              # keep this clean too
```

Work on a branch per week (`week-1`, `week-2`, ...) if you'd like to keep `main` as the pristine starting point, or just commit your solutions directly to track progress.

## Layout

```
exercises/
  01-basics                Sum, MinMax, Divide, FizzBuzz, defer
  02-structs-methods       receivers, constructors, encapsulation, embedding
  03-slices-maps-strings   slice aliasing, maps as sets, runes
  04-interfaces            implicit interfaces, Stringer, io.Writer
  05-errors                %w wrapping, sentinel errors, errors.Is / errors.As
  06-generics              Map/Filter/Reduce, Stack[T], Set[T]
  07-testing               YOU write the tests: table-driven, bench, fuzz (find the bug!)
  08-concurrency           pipelines, fan-in, worker pool, mutex
  09-context               cancellation, timeouts, retry, first-of-N
  10-http                  net/http routing, JSON, httptest
projects/
  01-cli-tool              gostat: wc/grep-style CLI
  02-rest-api              bookmarks JSON API with graceful shutdown
  03-concurrent-worker     linkcheck: rate-limited concurrent URL checker
```
