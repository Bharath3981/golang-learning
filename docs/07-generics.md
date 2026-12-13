# 7. How generics are implemented

Generics arrived in **Go 1.18** (2022) after a decade of design work. Later
releases filled in gaps: better type inference (1.21), generic type aliases
(1.24), self-referential type parameter lists (1.26), and **generic methods**
(1.27: a method may declare its own type parameters, though interface methods
still can't, and a generic method can't satisfy an interface method).

## 7.1 The language side in one screen

```go
// Constraints are interfaces that describe a TYPE SET.
type Ordered interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
    ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
    ~float32 | ~float64 | ~string
}   // (use cmp.Ordered from the standard library)

func Max[T cmp.Ordered](a, b T) T { if a > b { return a }; return b }

type Stack[T any] struct{ items []T }
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

Max(3, 7)              // T inferred as int
Max[float64](3, 7.5)   // explicit
```

- `~int` means "any type whose underlying type is int" (so `type Celsius int`
  qualifies).
- `comparable` allows `==` and `!=`.
- Operators are allowed only if every type in the constraint's type set
  supports them.

## 7.2 Three ways a compiler can implement generics

```
 1. Full monomorphization (C++ templates, Rust):
    one copy of the code per type argument.
    + fastest code       - slow compiles, big binaries

 2. Boxing / type erasure (Java):
    one copy, everything is a pointer to a boxed object.
    + small, fast compile - allocations, indirection, no primitives

 3. Go: "GC shape stenciling with dictionaries"  <- a hybrid
```

## 7.3 GC shape stenciling with dictionaries

The **GC shape** of a type is how it looks to the allocator and garbage
collector: its size, alignment and where its pointers are. The compiler makes
**one copy of the function per GC shape** (a "stencil"), and passes a hidden
**dictionary** argument with the per-type details.

```
 Max[int](a, b)       -> Max[go.shape.int](dict_for_int, a, b)
 Max[Celsius](a, b)   -> Max[go.shape.int](dict_for_Celsius, a, b)   same code!
 Max[string](a, b)    -> Max[go.shape.string](dict_for_string, a, b)

 ALL pointer types share ONE shape:
 F[*User], F[*Order], F[*bytes.Buffer]  -> F[go.shape.*uint8](dict, ...)

 dictionary (built at compile time, read-only):
 +--------------------------------------------+
 | the actual type arguments' type descriptors |  (for reflection, conversions
 | itabs needed (e.g. for calling T's methods  |   to interfaces, new(T), ...)
 |   or converting T to an interface)          |
 | sub-dictionaries for generic calls inside   |
 +--------------------------------------------+
```

You can see stencils in symbol names, profiles and stack traces as
`go.shape.int`, `go.shape.*uint8` and so on.

## 7.4 Performance consequences

- Generic code on **value types** of distinct shapes (`int`, `float64`,
  `string`) is usually as fast as hand-written code: each shape gets its own
  machine code, and operators like `+` and `<` compile to real instructions.
- Calling a **method on a type parameter** (`v.String()` where
  `T interface{ String() string }`) goes through the dictionary's itab: an
  indirect call, like an interface call. For pointer types that all share one
  shape, this is the common case.
- So a generic function taking `T fmt.Stringer` is *not* automatically faster
  than one taking an `fmt.Stringer` interface. Sometimes it's slower because of
  the extra dictionary lookups. Inlining and devirtualization can remove the
  cost when the compiler sees the concrete type.
- Good uses: containers and algorithms (`slices`, `maps`, `sync.Map`-like
  wrappers, `atomic.Pointer[T]`), removing `any` + type assertions, and avoiding
  code duplication. If you mainly want dynamic behavior, an interface is still
  the idiomatic tool.

```go
// Inspect what the compiler made:
//   go build -gcflags=-S ./exercises/06-generics 2>&1 | grep 'go.shape'
```

## 7.5 Iterators (Go 1.23) build on generics

```go
// iter.Seq[V] is just: func(yield func(V) bool)
func Count(n int) iter.Seq[int] {
    return func(yield func(int) bool) {
        for i := range n {
            if !yield(i) { return }     // consumer broke out of the loop
        }
    }
}

for v := range Count(3) { fmt.Println(v) }   // range-over-func
```

The compiler rewrites the loop body into a closure passed as `yield`, and
inlining usually flattens the whole thing into a plain loop. `slices.All`,
`maps.Keys`, `slices.Sorted(maps.Keys(m))` all use this.

Next: [cross-compilation, binaries and tools](08-cross-compilation-and-tools.md).
