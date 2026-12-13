# 2. What Go is built with, and how `go build` works

## 2.1 What is Go implemented in?

Short answer: **Go is written in Go.** The compiler (`cmd/compile`), assembler
(`cmd/asm`), linker (`cmd/link`), the `go` command, the standard library and the
runtime are all Go code, plus a small amount of hand-written assembly. There is
no C or C++ in the toolchain or runtime today, and Go programs do not need a C
library at run time (on Linux).

### History

```
2007-2009  Designed at Google. First compilers (6g/8g/5g for amd64/386/arm)
           written in C, derived from Ken Thompson's Plan 9 C toolchain.
           Runtime also largely C, with some assembly.
2009       gccgo: a second, independent compiler. Its front end is written in
           C++ and plugs into GCC. (Still exists; mostly lags gc.)
2012       Go 1.0. Toolchain still C.
2014       Go 1.4: most of the runtime converted from C to Go
           (needed so the GC could know exactly where pointers are).
2015       Go 1.5: the compiler and linker are now Go. They were translated
           mechanically from the C sources (a tool called c2go), then cleaned
           up by hand. The C compiler was removed. Go is "self-hosted".
2016       Go 1.7: new SSA-based back end (amd64 first, all arches by 1.8+).
2017+      Concurrent GC improvements, register-based calling convention
           (Go 1.17, amd64), generics (1.18), PGO (1.21), ...
```

"Self-hosted" raises the chicken-and-egg question: to build Go from source you
need an existing Go compiler (the **bootstrap toolchain**). The `src/make.bash`
script uses an older Go release to build `cmd/dist`, which builds the new
toolchain, which then rebuilds itself. The required bootstrap version moves
forward over time (for example Go 1.24 required Go 1.22.6 or newer); the release
notes for each version say which.

### Where assembly is still used

Go has its own assembler with a Plan 9-style syntax (`.s` files, pseudo-registers
`FP`, `SB`, `SP`). It's used where Go code can't express something:

- **Runtime core**: switching goroutine stacks (`runtime·gogo`, `mcall`,
  `systemstack`), the very first instructions of a program (`rt0_go`), signal
  trampolines, raw system call entry on some OSes.
- **Atomics** and memory barriers (`internal/runtime/atomic`).
- **Hot loops** like `memmove`, `memclr`, `bytes.IndexByte`, string compare.
- **Crypto and math**: AES, SHA, big-number arithmetic, using CPU instructions
  like AES-NI.

You can write assembly in your own packages too (rare; `go tool asm`).

### "Under the hood" with the OS

```
Linux:   the runtime makes raw system calls itself (SYSCALL instruction).
         No libc needed. Pure-Go binaries are fully static.
macOS:   since Go 1.11, calls go through libSystem (Apple only supports
         the dynamic system library as a stable ABI). Binaries are still
         self-contained apart from that system library.
Windows: calls go through kernel32.dll / ntdll.dll etc., loaded at startup.
OpenBSD, Solaris/illumos: also call through libc, for the same ABI reasons.
```

### Where C *does* appear: cgo

`cgo` is the bridge for calling C from Go (and Go from C):

```go
package main

/*
#include <math.h>
*/
import "C"
import "fmt"

func main() { fmt.Println(C.sqrt(2)) }
```

- `import "C"` with a preceding comment of C code turns on cgo. The `go` command
  runs `cmd/cgo` to generate Go and C glue, compiles the C part with your system
  C compiler (gcc/clang), and links everything with the system linker.
- A cgo call is not a normal function call: the goroutine must switch to the
  OS thread's own stack (C can't run on a small growable Go stack), and the
  scheduler is told the thread may block. Go 1.26 cut that fixed overhead by
  about 30%, but it is still far more than a Go call, so avoid calling C in tight
  loops.
- C memory is not managed by the GC, and there are strict rules about passing Go
  pointers to C (`cmd/cgo` docs, "Passing pointers").
- Set `CGO_ENABLED=0` to forbid cgo; you then get a pure-Go, statically linked
  binary. The `net` and `os/user` packages have pure-Go fallbacks for this.
- cgo is **on by default** for native builds when a C compiler is found, and
  **off by default** when cross-compiling.

Summary of "what technologies sit under Go":

| Layer | Implemented in |
|-------|----------------|
| `go` command, compiler, assembler, linker | Go |
| Standard library | Go, plus assembly for hot paths and crypto |
| Runtime (scheduler, GC, allocator, maps, channels) | Go, plus a small amount of assembly |
| gccgo (alternative compiler) | C++ front end + GCC back end |
| Talking to C libraries | cgo + your system C compiler and linker |
| Talking to the OS | raw syscalls (Linux) or the system's libc/DLLs |

---

## 2.2 The `go` command: from `go build` to a binary

`go build` is a build system, not just a compiler driver. Run `go build -x` on
this repo to see every command it runs.

```
go build ./cmd/app
   |
   1. Load: read go.mod, resolve the module graph (minimal version selection),
   |        find every imported package, read build tags and //go: directives
   2. Plan:  build an "action graph": compile each package, then link main
   |        packages. Independent packages run in parallel.
   3. Cache: for each action, hash all its inputs (source files, flags,
   |        compiler version, GOOS/GOARCH, hashes of dependencies' export data).
   |        If $GOCACHE already has the output for that hash, reuse it.
   4. Run:  compile -> package archive (.a) containing object code + "export
   |        data" (the type information importers need)
   5. Link: cmd/link combines main's archive and all dependencies into one
            executable
```

Useful knobs:

```sh
go env GOCACHE GOMODCACHE GOPATH GOROOT GOOS GOARCH  # where things live
go build -x       # print commands
go build -a       # ignore cache, rebuild everything
go build -n       # print commands without running
go clean -cache   # empty the build cache
go list -deps ./... # the package graph
go build -gcflags='-m' ./...   # pass flags to the compiler (here: escape analysis report)
go build -ldflags='-s -w -X main.version=1.2.3'  # linker: strip symbols/DWARF, set a string var
```

Because the cache is keyed on **content**, not timestamps, rebuilding after
touching a file without changing it is instant, and `go test` reuses cached test
results when nothing relevant changed (`(cached)` in the output).

### Modules in one diagram

```
go.mod                       go.sum
  module path                  cryptographic hashes of every module
  go 1.24  <- language version  version you depend on (checked against
  require deps                  the checksum database sum.golang.org)
       |
       v
  GOPROXY (default https://proxy.golang.org,direct)
       |
       v
  $GOMODCACHE (read-only copies of downloaded module versions)
```

- **Minimal version selection (MVS):** Go picks, for each module, the *highest
  of the minimum versions* anyone asked for. No SAT solver, no lock file beyond
  go.mod itself. The result is reproducible without "latest" surprises.
- The `go` line sets the language semantics (e.g. 1.22+ per-iteration loop
  variables). The `toolchain` line (1.21+) can make the `go` command download
  and run a newer toolchain automatically.
- `go.work` lets you develop several modules together.

---

## 2.3 Inside the compiler (`cmd/compile`)

The compiler turns one *package* at a time into object code. It's described in
`src/cmd/compile/README.md`; the stages are:

```
 .go files
    |
 (1) PARSE              cmd/compile/internal/syntax
    |   tokenize + build a syntax tree for each file
    v
 (2) TYPE CHECK         cmd/compile/internal/types2   (same algorithm as go/types)
    |   resolve names, compute types, check assignability, constants,
    |   instantiate generics, report errors
    v
 (3) BUILD IR           cmd/compile/internal/noder   ("unified IR")
    |   convert to the compiler's own IR; also the format written as
    |   export data, so importers and inlining across packages can read it
    v
 (4) MIDDLE END         ir, inline, devirtualize, escape, deadlocals...
    |   - dead code elimination
    |   - devirtualization (interface call -> direct call when type is known,
    |     also guided by PGO profiles)
    |   - inlining (small functions copied into callers; budget-based)
    |   - ESCAPE ANALYSIS: decide stack vs heap for every variable  (doc 4)
    v
 (5) WALK / ORDER       cmd/compile/internal/walk
    |   - fix evaluation order, introduce temporaries
    |   - desugar: m[k] -> runtime map calls, range loops, string concat,
    |     switch -> binary search or jump tables, channel ops -> runtime calls
    v
 (6) GENERIC SSA        cmd/compile/internal/ssa, ssagen
    |   Static Single Assignment form: every value assigned exactly once.
    |   ~50 machine-independent passes: dead code, common subexpression
    |   elimination, nil-check elimination, bounds-check elimination (prove),
    |   intrinsics (math/bits, atomics become single instructions), ...
    v
 (7) LOWER + MACHINE SSA
    |   rewrite generic ops into arch ops (amd64, arm64, riscv64, ...)
    |   using rule files (_gen/*.rules), register allocation,
    |   stack frame layout, scheduling
    v
 (8) EMIT               cmd/internal/obj  (the assembler back end)
    |   produce instructions, encode them, record relocations,
    |   PC tables (line numbers, stack maps for GC, unwind info)
    v
 package archive (.a): object code + export data
```

See the SSA for yourself, as an HTML page showing every pass:

```sh
GOSSAFUNC=Sum go build ./exercises/01-basics/   # writes ssa.html
go build -gcflags='-S' ./exercises/01-basics/   # print assembly
go build -gcflags='-m=2' ./...                   # inlining + escape decisions
```

A few compiler behaviors worth knowing:

- **Register ABI.** Since Go 1.17 (amd64) and 1.18 (arm64 and others), function
  arguments and results go in registers (`ABIInternal`). Assembly functions use
  the older stack-based `ABI0`, and wrappers bridge the two.
- **Stack-growth check.** Almost every function starts with a few instructions
  that compare the stack pointer with a limit and call `runtime.morestack` if the
  stack must grow. That is how goroutines can start with tiny stacks (doc 3).
- **Bounds checks** are inserted for every index unless the compiler can prove
  them unnecessary. `-gcflags=-d=ssa/check_bce` shows the ones that remain.
- **PGO** (profile-guided optimization, GA in 1.21): put a CPU profile at
  `default.pgo` next to your `main` package and the compiler inlines and
  devirtualizes hot paths more aggressively. Typically a 2 to 14% gain.
- The compiler is fast because of the language design: no headers, imports
  read compact export data instead of re-parsing source, no circular imports,
  unused imports are errors, and the grammar needs no symbol table to parse.

## 2.4 The linker (`cmd/link`)

```
main.a + every dependency's .a + runtime.a
     |
     |  1. load symbols, starting from main.main and runtime entry points
     |  2. dead code elimination: keep only what is reachable
     |     (methods reachable only via reflection are handled conservatively)
     |  3. lay out text (code), rodata, data, bss sections
     |  4. apply relocations (fix up addresses)
     |  5. generate runtime metadata:
     |       pclntab     PC -> function, file:line, stack maps (needed for
     |                   stack traces, panics, GC stack scanning, profiling)
     |       type info   for reflection, interfaces, GC pointer bitmaps
     |       moduledata  ties it all together for the runtime
     |       buildinfo   module versions, VCS revision (`go version -m bin`)
     |       DWARF       debug info (DWARF 5 since Go 1.25), unless -w
     |  6. write ELF (Linux), Mach-O (macOS), PE (Windows), or wasm
     v
 executable
```

- **Internal linking** (Go's own linker does everything) is the default for
  pure-Go programs. **External linking** hands the final step to the system
  linker (`ld`, via gcc/clang); it's used when cgo code needs it, or with
  `-ldflags=-linkmode=external`.
- Build modes: `-buildmode=exe` (default), `pie` (the default on some platforms,
  such as Windows, Android and macOS on Apple silicon), `c-archive` / `c-shared` (call Go from C),
  `plugin` (Linux/macOS only, rarely a good idea).

## 2.5 What happens when the binary starts

```
OS loads executable, jumps to entry  _rt0_amd64_linux  (assembly)
  -> runtime·rt0_go         set up g0 (the bootstrap goroutine) and m0 (main thread),
                            TLS, check CPU features
  -> runtime·schedinit      init allocator, GC, GOMAXPROCS Ps, parse GODEBUG,
                            args, env
  -> newproc(runtime.main)  create the first real goroutine
  -> mstart                 start scheduling on this thread
       runtime.main:
         start sysmon thread (doc 3)
         run package init() functions in dependency order
         start the GC background workers
         call main.main()
         when main.main returns: os.Exit(0)  -- other goroutines are NOT waited for
```

That last line is why `main` returning kills all your goroutines; use a
`sync.WaitGroup` or channels to wait for them.

Next: [the runtime: goroutines and the scheduler](03-runtime-scheduler.md).
