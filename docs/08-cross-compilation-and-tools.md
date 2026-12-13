# 8. Cross-compilation, binaries and tools to look inside

## 8.1 Cross-compiling is two environment variables

Because the compiler, assembler and linker are all Go programs that contain
back ends for every supported target, and the runtime talks to the OS directly,
building for another platform needs no extra toolchain:

```sh
GOOS=linux   GOARCH=amd64 go build -o app-linux-amd64 .
GOOS=linux   GOARCH=arm64 go build -o app-linux-arm64 .   # AWS Graviton, Raspberry Pi 4/5
GOOS=darwin  GOARCH=arm64 go build -o app-macos .          # Apple silicon
GOOS=windows GOARCH=amd64 go build -o app.exe .
GOOS=js      GOARCH=wasm  go build -o app.wasm .           # browser
GOOS=wasip1  GOARCH=wasm  go build -o app.wasm .           # WASI runtimes

go tool dist list          # every supported GOOS/GOARCH pair
```

Per-architecture tuning variables pick the minimum CPU level, e.g.
`GOAMD64=v1|v2|v3|v4` (v3 assumes AVX2 and friends), `GOARM64=v8.0..`,
`GOARM=5|6|7`.

The catch is **cgo**: C code needs a C cross-compiler for the target.
Cross-compiling turns cgo off by default (`CGO_ENABLED=0`), which is what you
want for most services. If you need cgo, set `CC` to a cross compiler (e.g.
`zig cc -target ...` is a popular trick).

**Build constraints** pick files per platform:

```go
//go:build linux && amd64
```

or by filename: `poll_linux.go`, `asm_arm64.s`, `foo_windows_test.go`.

Platform notes for current releases: Go 1.27 requires macOS 13 Ventura or newer;
Go 1.26 removed the 32-bit windows/arm port.

## 8.2 What's inside a Go binary

```
 $ go build -o hello . && ls -lh hello     # hello world: around 2 MB
 $ go version -m hello                     # embedded build info
 hello: go1.27.x
     path    example.com/hello
     mod     example.com/hello  (devel)
     build   GOOS=linux
     build   GOARCH=amd64
     build   vcs.revision=...
```

```
 +-------------------------------+
 | .text   machine code: your    |
 |         code + std lib + the  |
 |         runtime (a large part |
 |         of a small binary)    |
 | .rodata constants, strings,   |
 |         type descriptors      |
 | .gopclntab  PC -> func/line   |  <- why stack traces need no debug info
 |         tables, stack maps    |
 | .data / .bss  globals         |
 | .go.buildinfo  module info    |
 | DWARF   debug info (-w drops) |
 | symtab  (-s drops)            |
 +-------------------------------+
```

- **Pure Go on Linux = fully static**, no shared libraries: `ldd app` says
  "not a dynamic executable". Copy it into a `FROM scratch` container and it
  runs (add CA certificates and tzdata if you use TLS or time zones, or embed
  tzdata with `import _ "time/tzdata"`).
- Shrink: `go build -ldflags='-s -w'` removes the symbol table and DWARF
  (stack traces still work, because they use pclntab).
- `go build -trimpath` removes local file paths for reproducible builds. Go
  toolchain builds are reproducible: same inputs give bit-identical outputs.
- `//go:embed` puts files (templates, static assets) into the binary.

## 8.3 Tools to watch the internals happen

### Compiler

```sh
go build -gcflags='-m' ./...          # escape analysis + inlining decisions
go build -gcflags='-m=2' ./...        # with reasons
go build -gcflags='-S' ./pkg          # assembly output
GOSSAFUNC=FuncName go build ./pkg     # ssa.html: every SSA pass, side by side
go build -gcflags='-d=ssa/check_bce' ./pkg   # bounds checks that remain
go tool objdump -s 'main\.main' ./app # disassemble a built binary
go tool nm ./app | grep ' T main'     # symbols
```

### Runtime

```sh
GODEBUG=gctrace=1 ./app               # one line per GC cycle (doc 4)
GODEBUG=schedtrace=1000 ./app         # scheduler state each second (doc 3)
GODEBUG=inittrace=1 ./app             # time spent in each package's init
GOTRACEBACK=all ./app                 # all goroutines' stacks on a crash
                                      # (also: single, system, crash)
```

Send `SIGQUIT` (Ctrl-\\) to a running Go program and it prints every goroutine's
stack: the quickest way to debug a hang.

### Profiling and tracing

```go
import _ "net/http/pprof"   // registers /debug/pprof/* on the default mux
go http.ListenAndServe("localhost:6060", nil)
```

```sh
go test -bench . -benchmem -cpuprofile cpu.out -memprofile mem.out ./pkg
go tool pprof -http=:8080 cpu.out     # flame graph is the default view (1.26+)
go tool pprof http://localhost:6060/debug/pprof/heap
curl -o trace.out 'http://localhost:6060/debug/pprof/trace?seconds=5'
go tool trace trace.out               # timeline of goroutines, Ps, GC, syscalls
```

Profiles: `profile` (CPU), `heap`, `allocs`, `goroutine`, `block`, `mutex`,
`goroutineleak` (1.27), `threadcreate`. Save a production CPU profile as
`default.pgo` for PGO builds (doc 2).

### A suggested exploration exercise

On this repo, once `exercises/08-concurrency` passes:

1. `go test -race ./exercises/08-concurrency/` and read any report end to end.
2. `go build -gcflags='-m' ./exercises/...` and find three values that escape.
   Change one so it doesn't, and confirm with `-benchmem`.
3. Write a benchmark that appends to a slice without preallocation, then with
   `make([]T, 0, n)`, and compare `allocs/op`.
4. Run `go test -trace trace.out` on the worker pool and open it with
   `go tool trace` to watch goroutines move between Ps.
5. Build `projects/` binaries for three `GOOS/GOARCH` pairs and compare sizes
   with and without `-ldflags='-s -w'`.

Back to the [index](README.md).
