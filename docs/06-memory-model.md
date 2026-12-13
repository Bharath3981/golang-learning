# 6. The memory model and concurrency rules

The Go memory model (<https://go.dev/ref/mem>, revised in Go 1.19) answers one
question: *when is a goroutine guaranteed to see a write made by another
goroutine?* CPUs reorder memory operations and compilers reorder instructions,
so "it ran earlier in wall-clock time" means nothing without synchronization.

## 6.1 The headline rule

> If you have a data race, your program is wrong. If you don't, it behaves as if
> all goroutines were interleaved on a single CPU.

This is called **DRF-SC**: data-race-free programs get sequentially consistent
behavior. A **data race** is two accesses to the same memory location from
different goroutines, at least one a write, not ordered by happens-before and
not both atomic.

## 6.2 Happens-before

Within one goroutine, statements happen in program order. Between goroutines,
order exists only through these **synchronizing operations**:

```
 Goroutine creation    the `go` statement happens before the new goroutine starts
 Goroutine exit        NOT synchronized with anything by itself (use WaitGroup etc.)

 Channels
   a send happens before the matching receive completes
   close(c) happens before a receive that returns because c is closed
   unbuffered: a receive happens before the matching send COMPLETES
   buffered, cap C: the k-th receive happens before the (k+C)-th send completes
                    (this is what makes a buffered channel a counting semaphore)

 sync.Mutex / RWMutex  Unlock #n happens before Lock #n+1 returns
 sync.Once             f() returning happens before any once.Do(f) returns
 sync.WaitGroup        Done() happens before the Wait() it unblocks returns
 sync/atomic           all atomic ops behave as if in one sequentially
                       consistent order (like Java volatile / C++ seq_cst)
 package init          init of imported packages happens before the importer's
                       init; all init happens before main.main starts
```

Picture:

```
 G1                               G2
 data = 42
 ready <- true   --- send ---->   <-ready        (receive completes after send)
                                  print(data)    guaranteed to print 42
```

Without the channel, G2 might see `ready == true` and still see `data == 0`, on
real hardware.

## 6.3 Classic broken patterns

```go
// BROKEN: busy-wait on a plain variable
var done bool
go func() { work(); done = true }()
for !done {}          // may loop forever: the compiler may hoist the read

// BROKEN: double-checked locking without atomics
if instance == nil {  // racy read
    mu.Lock()
    if instance == nil { instance = newThing() }
    mu.Unlock()
}
// FIX: sync.Once, or sync.OnceValue (1.21)
var getThing = sync.OnceValue(newThing)
```

## 6.4 What a race can actually do in Go

Go is gentler than C/C++: a race on a single machine word (an `int`, a pointer)
can only observe some value that was actually written; it's not "undefined
behavior" that lets the compiler do anything.

But Go has **multi-word values**: strings (2 words), slices (3), interfaces (2).
A racy read can see a *torn* value, e.g. a slice's new pointer with the old
length, or an interface's new type with the old data pointer. That can read out
of bounds or call a method on the wrong type: **real memory corruption, in a
memory-safe language**. Never ship known races.

## 6.5 The race detector

```sh
go test -race ./...
go run -race .
go build -race   # instrumented binary, for staging/canary environments
```

It instruments every memory access (ThreadSanitizer-based runtime) and reports
races that **actually happen** during the run, with both stack traces. No false
positives, but it can only catch races your tests exercise. Overhead is roughly
2 to 20x CPU and 5 to 10x memory, so it's for tests and staging, not production.
It needs cgo on most platforms (and supports linux/riscv64 since Go 1.26).

## 6.6 Choosing a tool

| Need | Use |
|------|-----|
| Hand off data / ownership to another goroutine | channel |
| Signal "done" or cancellation to many goroutines | `close(ch)` or `context.Context` |
| Wait for N goroutines | `sync.WaitGroup` (`wg.Go(f)` since 1.25), or `errgroup` |
| Protect shared state | `sync.Mutex` (keep critical sections short) |
| Mostly-read shared state | `sync.RWMutex`, or an `atomic.Pointer[T]` to an immutable snapshot |
| Counters, flags | `atomic.Int64`, `atomic.Bool` (typed atomics, 1.19) |
| Lazy init | `sync.Once`, `sync.OnceValue`, `sync.OnceFunc` |
| Limit concurrency | buffered channel as semaphore, or `golang.org/x/sync/semaphore` |

Next: [how generics are implemented](07-generics.md).
