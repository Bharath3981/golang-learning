# 1. Language fundamentals

Go was designed at Google (Robert Griesemer, Rob Pike, Ken Thompson; announced
2009, Go 1.0 in March 2012) for large codebases built by many people. Its
priorities, in order: fast builds, simple and readable code, easy concurrency,
and good-enough performance with a garbage collector. Almost every "why does Go
do it this way?" answer comes back to one of those.

Go 1.0 came with a **compatibility promise**: code that compiled under Go 1.0
still compiles today. New features are added carefully (generics took until
1.18), and the `go` line in `go.mod` controls which language version your module
gets.

---

## 1.1 Programs, packages, modules

```
module   = a versioned unit you publish (has go.mod)  e.g. github.com/Bharath3981/golang-learning
package  = a directory of .go files, all with the same `package x` line
file     = belongs to exactly one package
```

```go
package main            // "main" + func main() = an executable

import (
    "fmt"               // standard library
    "github.com/Bharath3981/golang-learning/exercises/01-basics" // path = module path + dir
)

func main() {
    fmt.Println("hello")
}
```

- **Visibility is by capitalization.** `Sum` is exported from its package, `sum`
  is not. There is no `public`/`private`/`protected`, and the unit of privacy is
  the *package*, not the type.
- **Unused imports and unused local variables are compile errors.** This keeps
  dependency graphs honest and builds fast.
- **No circular imports.** The package graph must be a DAG, which is one reason
  the compiler can build packages in parallel and cache them.
- `internal/` directories can only be imported from inside the parent tree.
- Each package can have `init()` functions. They run once, after all package
  variables are initialized, in dependency order, before `main`.

## 1.2 Types and zero values

| Kind | Examples | Zero value |
|------|----------|------------|
| Booleans | `bool` | `false` |
| Integers | `int`, `int8..int64`, `uint..uint64`, `uintptr`, `byte` (=uint8), `rune` (=int32) | `0` |
| Floats / complex | `float32`, `float64`, `complex64`, `complex128` | `0` |
| Strings | `string` (immutable bytes, usually UTF-8) | `""` |
| Composite | arrays `[4]int`, structs | every field/element zero |
| Reference-like | pointers, slices, maps, channels, funcs, interfaces | `nil` |

Every variable is initialized; there is no "uninitialized memory" in safe Go.
Good Go types are designed so the zero value is useful (`var mu sync.Mutex`,
`var buf bytes.Buffer`, `var sb strings.Builder` all work without a constructor).

`int` and `uint` are 64-bit on 64-bit platforms. There are **no implicit numeric
conversions**: `var x int32 = 1; var y int64 = x` is an error; write `int64(x)`.

**Untyped constants** are an exception: `const big = 1 << 100` is fine at
compile time; constants are arbitrary precision until you assign them to a typed
variable.

```go
var a int           // zero value 0
b := 42             // short declaration, type inferred (only inside functions)
var c, d = 1, "x"
const Pi = 3.14159  // untyped float constant

type Celsius float64     // a NEW named type, not an alias
type MyInt = int         // an alias (same type)
```

## 1.3 Control flow

- Only one loop keyword: `for`. `for i := 0; i < n; i++ {}`, `for cond {}`,
  `for {}`, and `for i, v := range x {}`.
- `range` works on slices, arrays, strings (yields runes), maps, channels,
  integers (`for i := range 10`, since 1.22) and iterator functions
  (`for v := range seq`, since 1.23, see `iter.Seq`).
- **Since Go 1.22 each loop iteration has its own loop variable**, so capturing
  `i` in a closure or goroutine inside a loop is safe. Older code copied
  `i := i` to get this; you will still see that in older codebases.
- `if` and `switch` can have an init statement: `if err := f(); err != nil {}`.
- `switch` cases do not fall through (use `fallthrough` explicitly), can match
  multiple values, and `switch {}` with no tag is a clean if/else chain.
- `goto`, `break label`, `continue label` exist.

## 1.4 Functions

```go
func divide(a, b float64) (float64, error) {   // multiple results
    if b == 0 {
        return 0, errors.New("divide by zero")
    }
    return a / b, nil
}

func sum(nums ...int) int { ... }               // variadic: nums is []int
sum(xs...)                                       // spread a slice

add := func(x int) int { return x + n }          // closures capture variables by reference
```

- Functions are first-class values. Closures capture *variables*, not values.
- All arguments are **passed by value** (copied). "Reference behavior" from
  slices, maps, channels and pointers is because the value being copied is a
  small header that points at shared data (see [doc 5](05-data-structures.md)).
- No overloading, no default arguments, no keyword arguments. Use option
  structs or functional options instead.

## 1.5 Structs, methods, embedding (composition, not inheritance)

```go
type Point struct{ X, Y float64 }

func (p Point) Dist() float64 { return math.Hypot(p.X, p.Y) } // value receiver: gets a copy
func (p *Point) Scale(k float64) { p.X *= k; p.Y *= k }       // pointer receiver: can mutate

type Named struct {
    Point          // embedded: fields and methods are promoted
    Name string
}

n := Named{Point{3, 4}, "a"}
n.Scale(2)         // promoted; really n.Point.Scale(2)
```

- Methods can be declared on any named type you define in the package, not just
  structs (`func (c Celsius) String() string`).
- **Embedding is not inheritance.** There's no virtual dispatch to the outer
  type: if `Point`'s methods call `p.Dist()`, they get `Point.Dist`, never an
  "override" on `Named`.
- Method sets: a value of type `T` has methods with receiver `T`; a `*T` has
  both `T` and `*T` methods. This matters for which types satisfy an interface.
- Go 1.27 allows methods to have their own type parameters (generic methods);
  see [doc 7](07-generics.md).

## 1.6 Interfaces (implicit, structural)

```go
type Stringer interface{ String() string }

func (p Point) String() string { return fmt.Sprintf("(%g,%g)", p.X, p.Y) }

var s fmt.Stringer = Point{1, 2}   // no "implements" keyword: it just fits
```

- A type satisfies an interface by having the methods. The type's author doesn't
  need to know the interface exists. This lets you define small interfaces where
  they are *used* ("accept interfaces, return structs").
- `any` is `interface{}`: every type satisfies it.
- Type assertions: `v, ok := x.(Point)`. Type switches: `switch v := x.(type) {}`.
- An interface value is a pair (type, value). An interface holding a nil
  `*Point` is **not** `== nil`. This is the most famous Go gotcha; [doc 5](05-data-structures.md#55-interfaces)
  shows why from the memory layout.

## 1.7 Errors are values

```go
f, err := os.Open(name)
if err != nil {
    return fmt.Errorf("open config %q: %w", name, err)   // %w wraps
}
defer f.Close()

if errors.Is(err, fs.ErrNotExist) { ... }      // matches through the wrap chain
var pe *fs.PathError
if errors.As(err, &pe) { ... }                 // extract a typed error
```

- `error` is just `interface{ Error() string }`.
- No exceptions. `panic` exists for programmer errors and truly unrecoverable
  states; `recover` in a deferred function can stop one (used at boundaries like
  HTTP handlers). How they work: [doc 5](05-data-structures.md#57-defer-panic-and-recover).

## 1.8 defer

```go
mu.Lock()
defer mu.Unlock()     // runs when the function returns, even on panic
```

Deferred calls run last-in, first-out. Arguments are evaluated when the `defer`
statement runs, not when the call happens. Deferred closures can read and
change named results.

## 1.9 Collections

- **Arrays** `[N]T` are values; the length is part of the type. Rarely used directly.
- **Slices** `[]T` are views onto an array: pointer, length, capacity. `append`
  may reallocate. Two slices can share memory, which is the source of most slice
  bugs. Use `slices` package helpers (`slices.Sort`, `slices.Contains`, ...).
- **Maps** `map[K]V` are hash tables. Iteration order is deliberately randomized.
  Reading a missing key returns the zero value; use `v, ok := m[k]`. Not safe for
  concurrent writes. Use the `maps` package for helpers.
- **Strings** are immutable byte sequences. `len(s)` is bytes, not characters.
  `for i, r := range s` decodes UTF-8 runes. Use `strings.Builder` to build.

Built-ins: `len`, `cap`, `append`, `copy`, `delete`, `clear` (1.21), `min`/`max`
(1.21), `make`, `new` (since 1.26 `new(expr)` also works, e.g. `new(42)` gives an
`*int` pointing at 42), `panic`, `recover`, `close`.

## 1.10 Concurrency primitives

```go
go worker(jobs, results)        // start a goroutine: cheap, ~2 KiB initial stack

ch := make(chan int)            // unbuffered: send waits for a receiver
bc := make(chan int, 16)        // buffered

select {
case v := <-ch:
case bc <- 1:
case <-ctx.Done():
    return ctx.Err()
default:                        // makes select non-blocking
}
```

Slogan: *"Don't communicate by sharing memory; share memory by communicating."*
Use channels to transfer ownership and signal; use `sync.Mutex`, `sync.WaitGroup`
(and `wg.Go(f)`, 1.25), `sync.Once`, `sync/atomic` when a lock is simpler. Use
`context.Context` for cancellation and deadlines across API boundaries. Always
run concurrent code with `-race` while developing.

How it really works: [doc 3](03-runtime-scheduler.md) (scheduler, channels) and
[doc 6](06-memory-model.md) (what is and is not synchronized).

## 1.11 Generics (since 1.18)

```go
func Map[T, U any](xs []T, f func(T) U) []U {
    out := make([]U, 0, len(xs))
    for _, x := range xs {
        out = append(out, f(x))
    }
    return out
}

type Number interface{ ~int | ~int64 | ~float64 }   // a constraint (type set)

func Sum[N Number](xs []N) N { var s N; for _, x := range xs { s += x }; return s }
```

Implementation details and performance trade-offs: [doc 7](07-generics.md).

## 1.12 What Go deliberately leaves out

| Missing | Why / what to use instead |
|---------|---------------------------|
| Classes, inheritance | structs + methods + embedding + interfaces |
| Exceptions | `error` values; `panic` only for bugs |
| Implicit conversions | explicit `T(x)`; avoids silent bugs |
| Operator / function overloading | one name, one meaning |
| Ternary `?:` | `if`/`else` |
| Pointer arithmetic | only via `unsafe` |
| Manual memory management | garbage collector + escape analysis |
| Macros, annotations | `go generate`, struct tags, code generation |

## 1.13 The tools you use daily

```sh
go run .                  # compile to a temp dir and run
go build ./...            # compile everything (only main packages produce binaries)
go run -race .           # run with the race detector
go vet ./...              # static checks
gofmt -w . / go fmt ./... # canonical formatting (not optional, culturally)
go mod tidy               # sync go.mod/go.sum with imports
go doc fmt.Printf         # docs in the terminal
go fix ./...              # "modernizers" that update old idioms (revamped in 1.26)
```

Next: [what Go is built with, and how `go build` works](02-toolchain-and-build.md).
