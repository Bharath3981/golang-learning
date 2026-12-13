# Go Learning Plan (for experienced programmers)

This plan assumes you already know how to program. It skips "what is a loop"
and spends your time on the things that are *different* in Go: its type
system, error handling, slices, interfaces, concurrency, and the tooling.

**Pace:** 8 weeks at roughly 5–7 hours/week. Compress or stretch freely.
**Method:** read a little, then go straight to the exercises. Every exercise
folder has stub functions and a test file. You're done with a folder when
`go test ./exercises/<folder>/...` passes and `go vet ./...` is clean.

---

## Week 0 — Setup (1 hour)

- Install the latest stable Go from <https://go.dev/dl/> and check `go version`.
- Editor: VS Code + the official **Go** extension (installs `gopls`), or GoLand.
- Turn on format-on-save (`gofmt`/`goimports`). In Go, formatting is not a debate.
- Clone this repo and run `go test ./...` — everything should *fail*. That's your to-do list.

## Week 1 — Toolchain, packages, and the basic type system

**Read:** [A Tour of Go](https://go.dev/tour/) — *Basics* section (fast for you, ~1–2 h).
**Key ideas coming from other languages:**
- One binary toolchain: `go run`, `go build`, `go test`, `go vet`, `go fmt`, `go mod`.
- Packages = directories. Exported names start with an **Uppercase** letter; there's no `public`/`private`.
- Zero values: every type has a usable default (`0`, `""`, `nil`, empty struct). No "undefined".
- `:=` declares and infers; `var` for zero-value or package-level declarations.
- Only one loop (`for`), `switch` without fallthrough, `defer` for cleanup.
- Multiple return values — the foundation of Go's error handling.

**Exercises:** [`exercises/01-basics`](exercises/01-basics)

## Week 2 — Structs, methods, and composition (not inheritance)

**Read:** Tour of Go — *Methods and interfaces* (first half); [Effective Go: Methods](https://go.dev/doc/effective_go#methods).
**Key ideas:**
- Structs + methods replace classes. No constructors — use `NewThing(...)` functions by convention.
- **Pointer vs value receivers**: use pointer receivers when the method mutates or the struct is large; be consistent per type.
- **Embedding** gives you composition with promoted methods. It is not inheritance (no virtual dispatch to the outer type).
- Struct tags (`json:"name"`) for metadata.

**Exercises:** [`exercises/02-structs-methods`](exercises/02-structs-methods)

## Week 3 — Slices, maps, and strings

**Read:** [Go Slices: usage and internals](https://go.dev/blog/slices-intro); [Strings, bytes, runes](https://go.dev/blog/strings); the `slices` and `maps` packages.
**Key ideas:**
- Arrays are values with fixed size; **slices** are a (pointer, len, cap) view over an array.
- `append` may or may not reallocate — two slices can share memory. This is the #1 source of surprising bugs.
- Maps are reference-like, unordered, and **not safe for concurrent writes**.
- Strings are immutable byte sequences (UTF-8). `range` over a string yields **runes**, not bytes.

**Exercises:** [`exercises/03-slices-maps-strings`](exercises/03-slices-maps-strings)

## Week 4 — Interfaces and errors

**Read:** [Effective Go: Interfaces](https://go.dev/doc/effective_go#interfaces); [Errors are values](https://go.dev/blog/errors-are-values); [Working with errors in Go 1.13+](https://go.dev/blog/go1.13-errors).
**Key ideas:**
- Interfaces are satisfied **implicitly** — no `implements`. Keep them small (`io.Reader` has one method).
- "Accept interfaces, return structs." Define interfaces where they're *consumed*, not where they're implemented.
- Errors are plain values. `if err != nil { return fmt.Errorf("doing x: %w", err) }` is the idiom.
- Sentinel errors (`var ErrNotFound = errors.New(...)`), custom error types, `errors.Is` / `errors.As`.
- `panic` is for programmer bugs, not control flow.

**Exercises:** [`exercises/04-interfaces`](exercises/04-interfaces), [`exercises/05-errors`](exercises/05-errors)

## Week 5 — Generics, testing, and tooling

**Read:** [Tutorial: Generics](https://go.dev/doc/tutorial/generics); [`testing` package docs](https://pkg.go.dev/testing); [Go Wiki: Table-driven tests](https://go.dev/wiki/TableDrivenTests).
**Key ideas:**
- Type parameters with constraints (`any`, `comparable`, `cmp.Ordered`, custom unions). Use generics for containers and algorithms, not everywhere.
- **Table-driven tests** and `t.Run` subtests are the standard style.
- Benchmarks (`func BenchmarkX(b *testing.B)`), examples (`func ExampleX()`), fuzzing (`func FuzzX(f *testing.F)`).
- `go test -race`, `go test -cover`, `go vet`, and optionally `staticcheck` / `golangci-lint`.

**Exercises:** [`exercises/06-generics`](exercises/06-generics), [`exercises/07-testing`](exercises/07-testing)
**Start capstone 1:** [`projects/01-cli-tool`](projects/01-cli-tool)

## Week 6 — Concurrency: goroutines, channels, sync

**Read:** Tour of Go — *Concurrency*; [Go Concurrency Patterns: Pipelines](https://go.dev/blog/pipelines); [Share memory by communicating](https://go.dev/blog/codelab-share).
**Key ideas:**
- Goroutines are cheap (KBs). The hard part is knowing **when each one stops**.
- Unbuffered channels synchronize; buffered channels decouple. The sender closes, never the receiver.
- `select` for multiplexing and timeouts.
- `sync.WaitGroup`, `sync.Mutex`, `sync.Once`, and `errgroup` (`golang.org/x/sync/errgroup`).
- Always run concurrent code with `go test -race`.

**Exercises:** [`exercises/08-concurrency`](exercises/08-concurrency)

## Week 7 — context, I/O, and net/http

**Read:** [Go Concurrency Patterns: Context](https://go.dev/blog/context); [`net/http`](https://pkg.go.dev/net/http) (note the method + path patterns in `http.ServeMux`, Go 1.22+); [`log/slog`](https://pkg.go.dev/log/slog).
**Key ideas:**
- `context.Context` is the first parameter of anything that does I/O or may be cancelled. Never store it in a struct.
- `io.Reader` / `io.Writer` composition: files, network, buffers, gzip all plug together.
- The standard library HTTP server is production-grade; you often don't need a framework.
- `encoding/json`, `httptest` for handler tests.

**Exercises:** [`exercises/09-context`](exercises/09-context), [`exercises/10-http`](exercises/10-http)
**Start capstone 2:** [`projects/02-rest-api`](projects/02-rest-api)

## Week 8 — Capstone 3 and idiomatic polish

- Build [`projects/03-concurrent-worker`](projects/03-concurrent-worker).
- Read [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and fix anything in your capstones that violates it.
- Read [Google Go Style Guide — Decisions](https://google.github.io/styleguide/go/decisions) for deeper idiom questions.
- Run `go vet ./...`, `go test -race ./...`, and a linter on everything.

---

## Capstone projects

| # | Project | What it exercises |
|---|---------|-------------------|
| 1 | [`cli-tool`](projects/01-cli-tool) — a `wc`/`grep`-style file stats CLI | flags, `os`, `bufio`, `io.Reader`, errors, exit codes, tests |
| 2 | [`rest-api`](projects/02-rest-api) — a TODO/bookmarks JSON API | `net/http`, routing, JSON, interfaces for storage, `httptest`, `context`, graceful shutdown |
| 3 | [`concurrent-worker`](projects/03-concurrent-worker) — a concurrent URL checker / job pool | goroutines, channels, worker pools, rate limiting, cancellation, `-race` |

## Gotchas checklist (come back to this)

- [ ] `append` to a sub-slice can overwrite the parent's data.
- [ ] A `nil` pointer stored in an interface makes the interface **non-nil**.
- [ ] Loop variables are per-iteration since Go 1.22 (old blog posts may say otherwise).
- [ ] Writing to a `nil` map panics; reading from one is fine.
- [ ] Unrecovered panic in *any* goroutine kills the whole program.
- [ ] A goroutine blocked forever on a channel is a leak — every goroutine needs an exit path.
- [ ] `defer` runs at function end, not block end — careful in loops.
- [ ] `for i, v := range s` copies `v`; mutate via `s[i]`.

## Resources

**Core (read these)**
- [A Tour of Go](https://go.dev/tour/) — interactive intro
- [Effective Go](https://go.dev/doc/effective_go) — the idioms
- [Go by Example](https://gobyexample.com/) — quick, copy-able snippets per topic
- [The Go Blog](https://go.dev/blog/) — deep dives on slices, errors, context, generics
- [Standard library docs](https://pkg.go.dev/std)

**Going deeper**
- *Learning Go* (2nd ed.) — Jon Bodner. Best book for people coming from other languages.
- *The Go Programming Language* — Donovan & Kernighan. Classic, thorough.
- *100 Go Mistakes and How to Avoid Them* — Teiva Harsanyi. Great after week 4.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)

## Progress log

| Week | Topic | Done | Notes |
|------|-------|------|-------|
| 0 | Setup | [ ] | |
| 1 | Basics & tooling | [ ] | |
| 2 | Structs & methods | [ ] | |
| 3 | Slices, maps, strings | [ ] | |
| 4 | Interfaces & errors | [ ] | |
| 5 | Generics & testing | [ ] | |
| 6 | Concurrency | [ ] | |
| 7 | context & HTTP | [ ] | |
| 8 | Capstone 3 & polish | [ ] | |
