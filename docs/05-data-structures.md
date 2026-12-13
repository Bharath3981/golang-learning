# 5. Data structure internals

Sizes below are for 64-bit platforms (8-byte words). The runtime definitions
live in `src/runtime` (`string.go`, `slice.go`, `runtime2.go`, `iface.go`) and
`src/internal/runtime/maps`.

## 5.1 Structs and alignment

A struct is laid out in declaration order, with padding so each field is
aligned to its own size. There are no hidden headers or vtables.

```go
type bad struct {   // 24 bytes        type good struct {  // 16 bytes
    a bool          // 1 + 7 pad           b int64         // 8
    b int64         // 8                   a bool          // 1
    c bool          // 1 + 7 pad           c bool          // 1 + 6 pad
}                                      }
```

`unsafe.Sizeof`, `unsafe.Alignof`, `unsafe.Offsetof` show this.
`struct{}` has size 0; `map[string]struct{}` is the idiomatic set and
`chan struct{}` a pure signal. All zero-size allocations share one address
(`runtime.zerobase`).

## 5.2 Strings

```
 s := "héllo"

 string header (16 B)            bytes (read-only, often in the binary's rodata)
 +-----------+-----+             +---+---+---+---+---+---+
 | ptr  ---------->|------------>| h | 0xC3 0xA9 | l | l | o |
 +-----------+-----+             +---+---+---+---+---+---+
 | len = 6         |              'é' is 2 bytes in UTF-8
 +-----------------+
```

- Immutable. Assigning or passing a string copies 16 bytes, never the data.
- Substrings `s[1:3]` share the bytes (no copy). `strings.Clone` copies.
- `len(s)` is bytes. `s[i]` is a byte. `for i, r := range s` decodes UTF-8 into
  `rune`s (int32 code points); invalid bytes become `U+FFFD`.
- `[]byte(s)` and `string(b)` normally copy (because one side is mutable),
  but the compiler avoids the copy in safe cases, e.g. `m[string(b)]` map
  lookups, `string(b) == "x"` comparisons, and `for range []byte(s)`.
- `s += x` in a loop is quadratic; use `strings.Builder` (it grows a `[]byte`
  and converts to a string at the end without copying).

## 5.3 Slices

```
 arr := [6]int{0,1,2,3,4,5}
 s   := arr[1:3]          // len 2, cap 5

 slice header (24 B)
 +------+-----+-----+
 | ptr  | len | cap |
 +--|---+--2--+--5--+
    v
 arr: [0][1][2][3][4][5]
          \___/          <- visible through s (len)
          \____________/ <- reachable by append without reallocating (cap)
```

`append(s, v)`:

```
 if len < cap: write v at s[len], return header with len+1   (SAME backing array!)
 else:         growslice: allocate a bigger array, copy, write v
               new capacity (Go 1.18+):
                 small slices (cap < 256): double
                 larger: grow by about (cap + 3*256)/4 each step, i.e. a smooth
                         transition from 2x toward 1.25x
                 then round UP to the allocator's size class (doc 4)
```

The aliasing bug every Go programmer hits once:

```go
a := make([]int, 3, 10)
b := append(a, 1)      // fits in cap: b shares a's array
c := append(a, 2)      // ALSO writes index 3 of the same array
fmt.Println(b[3])      // 2, not 1
```

Rules of thumb: always use the result of `append` (`s = append(s, v)`); when you
hand out a sub-slice you don't want extended into your data, use a full slice
expression `s[lo:hi:hi]` to cap it; use `slices.Clone` to get an independent copy.

`nil` slice (`ptr=nil, len=0, cap=0`) and empty slice `[]int{}` behave the same
for `len`, `append` and `range`; they differ only in `== nil` and JSON encoding
(`null` vs `[]`).

## 5.4 Maps (Swiss tables since Go 1.24)

A map variable is a pointer to a runtime map header, which is why maps act like
references and why a nil map can be read but not written.

Go 1.24 replaced the old bucket-and-overflow-chain design with **Swiss tables**,
an open-addressing hash table design from Google's Abseil C++ library, adapted
for Go:

```
 map header
   |
   v
 directory: table selected by the top bits of the hash ("extendible hashing")
   +---------+---------+---------+---------+
   | table 0 | table 1 | table 1 | table 2 |   (several directory entries can
   +----|----+----|----+---------+----|----+    point at the same table)
        v         v                   v
      table: up to 1024 entries, an array of GROUPS

 group (8 slots):
 +--------------------------------------------------------------+
 | control word: 8 bytes, one per slot                          |
 |   each byte = EMPTY | DELETED | h2 (7 low bits of the hash)  |
 +--------------------------------------------------------------+
 | slot0: key,value | slot1: key,value | ... | slot7: key,value |
 +--------------------------------------------------------------+

 hash(key) = 64 bits  ->  h1 = upper 57 bits (where to start probing)
                          h2 = lower 7 bits  (stored in the control byte)

 lookup(k):
   pick table from the hash's top bits
   probe groups starting at h1:
     compare h2 against all 8 control bytes AT ONCE (SIMD on amd64,
     word tricks elsewhere) -> candidate slots (1/128 false-match rate)
     compare full keys only for candidates
     an EMPTY slot in the group means the key is absent: stop
```

- Tables grow independently. When a table fills (load factor 7/8), it doubles,
  or **splits** into two once it reaches 1024 entries, so a single insert never
  copies more than 1024 entries (the old design could pause for incremental
  "evacuation" over many operations instead).
- The Go blog reports map operations up to 60% faster in microbenchmarks and
  ~1.5% geometric-mean CPU improvement in full applications.
- Iteration order is randomized on purpose (a random starting point), so code
  can't come to rely on it. Use `slices.Sorted(maps.Keys(m))` for a stable order.
- Deleting during `range` is allowed. Entries added during `range` may or may
  not be visited.
- **Not safe for concurrent use.** The runtime detects some concurrent writes
  and crashes with `fatal error: concurrent map writes` (not a recoverable
  panic). Use a mutex, or `sync.Map` for mostly-read or disjoint-key workloads.
- Map elements are not addressable (`&m[k]` is illegal) because entries move
  when the table grows. That's why `m[k].field = 1` doesn't compile for struct
  values; store pointers or reassign the whole value.
- Keys must be comparable (`==`). Floats work but `NaN != NaN`, so NaN keys can
  be inserted but never found again.
- `clear(m)` (1.21) empties a map but keeps its memory; maps never shrink, so
  replace a large map that got small with a new one to give memory back.

## 5.5 Interfaces

Two runtime representations, both two words (16 B):

```
 empty interface (any)                non-empty interface (io.Reader, error, ...)
 eface                                iface
 +---------+---------+                +---------+---------+
 | _type   | data    |                | tab     | data    |
 +----|----+----|----+                +----|----+----|----+
      v         v                          v         v
  type info   the value                  itab       the value
  (size, kind,  (pointer to it)         +---------------------------+
   hash, GC                             | inter: *interfacetype     |
   bitmap, ...)                         | _type: concrete *_type    |
                                        | hash (copy, for type sw.) |
                                        | fun[0]: (*File).Read      | <- method table,
                                        | fun[1]: ...               |    sorted by name
                                        +---------------------------+
```

- **Dynamic dispatch**: `r.Read(p)` loads `tab.fun[i]` and calls it with `data`
  as the receiver. That's one or two memory loads plus an indirect call, the
  same cost as a C++ virtual call. But it blocks inlining unless the compiler
  can devirtualize (it can when the concrete type is known, and PGO helps).
- **itabs** are built by the compiler when the conversion is known statically,
  otherwise at run time on first use (e.g. a type assertion to an interface)
  and cached in a global hash table.
- The `data` word is always a pointer. Storing a non-pointer value (an `int`, a
  struct) in an interface usually **allocates a heap copy**. The runtime avoids
  this for zero-size values, single-byte values, and small integers (0 to 255,
  via a static table), and the compiler avoids it for constants.
- **The nil interface gotcha, explained:**

```go
func find() error {
    var p *MyErr = nil
    return p            // iface{tab: itab(*MyErr, error), data: nil}
}
err := find()
err != nil              // TRUE: tab is non-nil. Only {nil, nil} == nil.
```

Return a literal `nil` for "no error", never a typed nil pointer.

- **Type assertions** `x.(T)` compare `_type` pointers (one comparison for a
  concrete type). `x.(io.Reader)` needs an itab lookup. Type switches use the
  cached hash to jump quickly.
- Comparing two interfaces compares types, then values; it **panics** if the
  dynamic type isn't comparable (e.g. a slice inside `any`).

## 5.6 Functions, closures and method values

A func value is a pointer to a **closure object** whose first word is the code
pointer; captured variables follow:

```go
func counter() func() int {
    n := 0
    return func() int { n++; return n }
}
```

```
 func value ---> +--------------------+
                 | fn: counter.func1  |   code
                 | &n  (or n itself)  |   captured variables
                 +--------------------+
 n escapes to the heap here because the closure outlives counter().
 Calls pass the closure pointer in a context register (DX on amd64).
```

A method value `f := obj.Method` creates a closure binding `obj` (copied if the
receiver is a value). A method expression `T.Method` is a plain function
taking the receiver as its first argument.

## 5.7 defer, panic and recover

**defer** has three implementations, chosen by the compiler:

```
 1. OPEN-CODED (Go 1.14+, the common case): no runtime record at all.
    The compiler sets a bit per defer in a small bitmask as each defer
    statement runs, and at every return inlines the deferred calls in
    reverse order, checking the bits. Cost ~ a normal function call.
    Used when the function has at most 8 defers, none in a loop, and
    returns * defers is small.

 2. STACK-ALLOCATED record (Go 1.13+): a _defer struct in the frame,
    linked into the goroutine's defer list. Used e.g. for defers that
    run once but can't be open-coded.

 3. HEAP-ALLOCATED record: for defers in loops (unknown count).
```

So "defer is slow" advice from before 2020 is obsolete; use it freely for
`Unlock` and `Close`.

**panic**:

```
 panic(v)
   create a _panic record on the goroutine
   run deferred calls of the current function, then its caller's, ... (unwind)
     if a deferred function calls recover():
         recover returns v, the panic stops, and the function that deferred
         that call returns normally to its caller (with its named results as
         set at that point)
   no recover all the way up?
     print "panic: v" + goroutine stack traces, exit with status 2
     (a panic in ANY goroutine kills the whole program)
```

- `recover` only works when called **directly** by a deferred function; called
  anywhere else it returns nil.
- Each goroutine has its own defer chain, so you can't recover another
  goroutine's panic. Long-lived goroutines in servers often start with
  `defer func() { if r := recover(); r != nil { log... } }()`.
- Some failures are **fatal errors**, not panics, and can't be recovered:
  concurrent map writes, out of memory, deadlock ("all goroutines are asleep"),
  stack overflow.
- Runtime errors (nil dereference, index out of range, divide by zero) are
  panics with a `runtime.Error` value. A nil dereference is detected by the
  hardware (a SIGSEGV on a page that is never mapped), and the signal handler
  turns it into a panic; the compiler adds explicit nil checks only where the
  fault might not happen naturally (e.g. a large offset).

## 5.8 Reflection

`reflect.TypeOf(x)` simply returns the `_type` pointer from the eface;
`reflect.ValueOf(x)` keeps type + data pointer + flags. Everything reflection
knows comes from type descriptors the compiler emits into the binary (doc 2,
linker). It's powerful (it's how `encoding/json` works) but slow compared with
direct code and defeats dead-code elimination for methods, so libraries
increasingly use generics or code generation instead.

Next: [the memory model and concurrency rules](06-memory-model.md).
