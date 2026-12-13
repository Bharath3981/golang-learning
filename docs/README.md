# Go: fundamentals and what happens under the hood

A guide for an experienced programmer learning Go. It goes from "what does the
language look like" down to "what does the runtime do when I write `go f()`".

Facts are checked against the Go release notes and Go blog as of **Go 1.27**
(released August 2026). Where something changed recently, the version is named,
so you can tell what applies to an older toolchain.

## Reading order

| # | Doc | What you get |
|---|-----|--------------|
| 1 | [Language fundamentals](01-fundamentals.md) | The language itself, tuned for someone who already knows C/Java/Python/JS. The design choices and why. |
| 2 | [What Go is built with, and how `go build` works](02-toolchain-and-build.md) | What Go is written in (Go itself, a little assembly, C in the past), the compiler pipeline (parse, type-check, IR, SSA, machine code), the linker, the build cache, modules, cgo. |
| 3 | [The runtime: goroutines and the scheduler](03-runtime-scheduler.md) | The G/M/P scheduler, goroutine stacks, preemption, system calls, the network poller, how channels and `select` are implemented. |
| 4 | [Memory: allocation, escape analysis, garbage collection](04-memory-and-gc.md) | Stack vs heap, escape analysis, the allocator, the concurrent tri-color GC and the Green Tea collector (default since 1.26), tuning with `GOGC` / `GOMEMLIMIT`. |
| 5 | [Data structure internals](05-data-structures.md) | What strings, slices, maps (Swiss tables since 1.24), interfaces, closures, `defer` and `panic` look like in memory. |
| 6 | [The memory model and concurrency rules](06-memory-model.md) | "Happens-before", what a data race really is in Go, and which operations synchronize. |
| 7 | [How generics are implemented](07-generics.md) | GC-shape stenciling with dictionaries, and what that means for performance. |
| 8 | [Cross-compilation, binaries and tools to look inside](08-cross-compilation-and-tools.md) | `GOOS`/`GOARCH`, static binaries, what is inside a Go executable, and the tools (`-gcflags=-m`, `go tool objdump`, pprof, trace, `GODEBUG`) to watch all of the above happen. |

## The one-page mental model

```
  your .go files
       |
       v
  +------------------- go command (go build / run / test) -------------------+
  |  resolve modules (go.mod, go.sum, module cache, proxy)                    |
  |  build package graph, check build cache (content hashes)                  |
  |                                                                           |
  |   cmd/compile  (written in Go)              cmd/asm (for .s files)        |
  |   parse -> type check -> IR -> inline/escape -> walk -> SSA -> machine code|
  |        \___________ one .a archive per package _____________/             |
  |                              |                                            |
  |                        cmd/link (written in Go)                           |
  +------------------------------|--------------------------------------------+
                                 v
              ONE native executable (ELF / Mach-O / PE / wasm)
           +-----------------------------------------------------+
           |  your code (machine code)                           |
           |  standard library code you use                      |
           |  the Go RUNTIME (written in Go + a little assembly): |
           |    scheduler (G/M/P), goroutine stacks              |
           |    memory allocator + garbage collector             |
           |    network poller (epoll / kqueue / IOCP)           |
           |    maps, channels, select, defer/panic, reflection  |
           +-----------------------------------------------------+
                                 |
                          OS kernel (system calls)
```

There is **no virtual machine and no interpreter**. `go build` produces real
machine code, and the "runtime" is just a library of Go code that is linked into
every binary, much like the C runtime is linked into a C program, only bigger.

## How to use these docs with the exercises

- Read doc 1 alongside weeks 1 to 3 of [PLAN.md](../PLAN.md).
- Read doc 5 when you hit `exercises/03-slices-maps-strings` and `04-interfaces`.
- Read docs 3, 4 and 6 before `exercises/08-concurrency`.
- Read doc 7 with `exercises/06-generics`.
- Docs 2 and 8 can be read any time; try the commands in them on this repo.

## Primary sources (worth bookmarking)

- The language spec: <https://go.dev/ref/spec>
- The memory model: <https://go.dev/ref/mem>
- Release notes per version: <https://go.dev/doc/devel/release>
- Compiler overview: `src/cmd/compile/README.md` in the Go source tree
- Runtime source: `src/runtime/` (start with `proc.go`, `chan.go`, `malloc.go`, `mgc.go`)
- GC guide: <https://go.dev/doc/gc-guide>
- Go blog posts used here: Swiss tables (<https://go.dev/blog/swisstable>),
  Green Tea GC (<https://go.dev/blog/greenteagc>)
