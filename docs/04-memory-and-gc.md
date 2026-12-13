# 4. Memory: allocation, escape analysis, garbage collection

Go is garbage-collected, but it is not "everything is on the heap" like Java or
Python. The compiler puts as much as it can on goroutine stacks, which cost
nothing to free. Only what *escapes* goes to the heap, and only the heap is
garbage-collected.

## 4.1 Stack or heap? Escape analysis

You never choose. `new(T)`, `&T{}` and `make` can all end up on the stack. The
compiler's **escape analysis** (`cmd/compile/internal/escape`) decides: if it can
prove a value isn't referenced after the function returns, and its size is known
and not too large, it goes on the stack.

```go
type point struct{ x, y int }

func sum() int {
    p := &point{1, 2}      // does not escape: stays on the stack
    return p.x + p.y
}

func newPoint() *point {
    p := point{1, 2}
    return &p              // escapes: returned pointer outlives the frame -> heap
}

func store(m map[string]*point) {
    p := &point{}          // escapes: stored somewhere that outlives the call
    m["a"] = p
}

func iface() {
    x := 42
    fmt.Println(x)         // x escapes: converted to `any` and passed to a
}                          // function the compiler can't see through
```

Common reasons something escapes:

- returning a pointer to it, or storing a pointer into the heap (maps, globals,
  fields of escaping structs, channels);
- capturing it in a closure that escapes (e.g. a goroutine);
- converting it to an interface that is passed to code the compiler can't see
  through (`fmt.Println` is the classic);
- size unknown at compile time (`make([]byte, n)` with a large or unknown `n`;
  though Go 1.25/1.26 put more variable-sized slice backing stores on the stack);
- too big for the stack (large arrays).

See the decisions:

```sh
go build -gcflags='-m' ./exercises/02-structs-methods/
# output looks like this (illustrative lines, yours will differ):
# ./structs.go:12:9: &Account{...} escapes to heap
# ./structs.go:30:6: moved to heap: buf
# ./structs.go:41:13: x does not escape
```

Inlining matters here: once `newPoint` is inlined into its caller, the pointer
may no longer escape there. That's one reason small constructors cost nothing.

## 4.2 The heap allocator

The allocator descends from Google's TCMalloc. The key idea: **size classes** and
**per-P caches**, so most allocations need no lock.

```
 object size         how it's allocated
 ---------------------------------------------------------------
 < 16 B, no pointers  "tiny allocator": several tiny objects packed into
                      one 16 B block (e.g. small strings)
 <= 32 KiB            rounded up to one of ~68 size classes
                      (8, 16, 24, 32, 48, 64, 80, 96, 112, 128, ... 32768)
 > 32 KiB             "large object": its own span straight from the heap

 per-P (no lock)          per size class (locked)          global (locked)
 +-----------+            +-------------------+            +---------------+
 |  mcache   |  empty?    |    mcentral       |  empty?    |    mheap      |
 | one span  | ---------> | partial / full    | ---------> | page allocator|
 | per class |  get span  | span lists        |  get pages | arenas (64 MiB|
 +-----------+            +-------------------+            | on 64-bit)    |
                                                           +-------+-------+
                                                                   | mmap
                                                                  OS
```

- A **span** (`mspan`) is a run of 8 KiB pages holding objects of a single size
  class. Each span class also records "has pointers" vs "noscan"; noscan spans
  (e.g. `[]byte`) never need to be scanned by the GC, which is a big win.
- Allocating a small object is usually: find the next free slot in the P's
  cached span using its allocation bitmap. A few nanoseconds.
- Go 1.27 adds **size-specialized allocation** for small (<80 byte) objects, up to
  30% cheaper for those, ~1% overall.
- On 64-bit platforms the heap base address is randomized at startup since
  Go 1.26 (a hardening measure).
- Freed memory is returned to the OS gradually by a background **scavenger**
  (`madvise`), so RSS may lag behind heap size.

## 4.3 The garbage collector: concurrent tri-color mark and sweep

Properties of Go's GC:

| Property | Go | Why |
|----------|----|-----|
| Tracing (not ref counting) | yes | handles cycles, no per-assignment cost |
| Concurrent | yes, mostly runs alongside your goroutines | short pauses (typically well under 1 ms) |
| Generational | **no** | escape analysis already keeps many short-lived values off the heap |
| Moving / compacting | **no** | objects never move, which keeps cgo and `unsafe` simpler; size classes limit fragmentation |
| Precise | yes | the compiler records exactly which words are pointers (stack maps, type bitmaps) |

### Tri-color marking

```
 WHITE = not yet seen (garbage if still white at the end)
 GREY  = seen, but its pointers not yet scanned
 BLACK = seen and fully scanned

 start: roots (globals, every goroutine's stack, registers) -> GREY

   while there are grey objects:
       take one, scan its pointer fields:
           each white object it points to -> GREY
       mark it BLACK

 end: everything still WHITE is unreachable -> free it during sweep

 invariant: a BLACK object never points to a WHITE object
```

Because your goroutines (the "mutator") keep changing pointers while marking
runs, the compiler inserts a **write barrier** on pointer writes to the heap,
enabled only while marking is active. Go uses a *hybrid* barrier (since 1.8):
when you overwrite a pointer, both the old target and the new target are shaded
grey. That keeps the invariant without having to rescan stacks at the end.

### One GC cycle

```
 heap reaches the target (see GOGC)
  |
  | 1. SWEEP TERMINATION   stop-the-world (tens of µs): finish any leftover
  |                        sweeping, turn on the write barrier
  | 2. MARK (concurrent)   background mark workers use ~25% of GOMAXPROCS CPU;
  |                        goroutines that allocate fast are made to help
  |                        ("mark assist"), so they can't outrun the GC;
  |                        stacks are scanned one goroutine at a time
  | 3. MARK TERMINATION    stop-the-world (short): finish marking, turn off
  |                        the write barrier, compute next heap target
  | 4. SWEEP (concurrent)  free white objects lazily: spans are swept in the
  v                        background or on demand when allocating
```

### Green Tea: the default marker since Go 1.26

The classic mark phase above processes **one object at a time**, chasing
pointers all over memory (a "graph flood"). On modern CPUs that means constant
cache misses, so most mark time was spent waiting on memory.

Green Tea (experiment in 1.25, **default in 1.26**) changes the unit of work for
small objects to **whole 8 KiB pages (spans)**:

```
 classic:  work list = stack of OBJECTS      -> jump to object, scan, jump...
 Green Tea: work list = FIFO queue of PAGES
            each page tracks 2 bits per object: "seen" and "scanned"
            when a pointer into a page is found: set "seen" bit, enqueue the page
            (if not already queued)
            when the page is dequeued: scan ALL objects that are seen but not
            scanned, in memory order
```

Waiting in the queue lets more objects on the same page accumulate, so one visit
scans several objects with good locality. On newer x86 CPUs (with AVX-512) Go
1.26 also uses vector instructions to process a page's metadata. The Go team
reports 10 to 40% less GC CPU overhead for GC-heavy programs. You can opt out
with `GOEXPERIMENT=nogreenteagc` while that option exists. The ideas in this
section (tri-color, write barrier, concurrent phases) are unchanged.

## 4.4 Tuning: GOGC and GOMEMLIMIT

```
GOGC=100 (default): start the next cycle when the heap has grown 100% over
                    the live heap after the last GC.

   live heap after GC = 50 MiB  ->  next GC at ~100 MiB (plus stacks and globals)

GOGC=200   fewer GCs, more memory          GOGC=50  more GCs, less memory
GOGC=off   no GC (unless GOMEMLIMIT is reached)

GOMEMLIMIT=1GiB (Go 1.19+): a SOFT limit on total Go memory. As the process
   approaches it, the GC runs more often regardless of GOGC.
   Typical container setting: GOMEMLIMIT ~ 90% of the container memory limit,
   leaving GOGC at 100 (or off, carefully).
```

Both can also be set at run time with `debug.SetGCPercent` and
`debug.SetMemoryLimit`. Read the official guide, which has interactive graphs:
<https://go.dev/doc/gc-guide>.

Seeing the GC work:

```sh
GODEBUG=gctrace=1 ./app
# gc 12 @3.104s 2%: 0.021+1.2+0.035 ms clock, ... 48->49->24 MB, 49 MB goal, 8 P
#   2%: total CPU spent in GC so far
#   0.021+1.2+0.035: STW sweep-termination + concurrent mark + STW mark-termination
#   48->49->24 MB: heap at start -> at end of mark -> live heap
```

## 4.5 Practical rules that fall out of this

1. **Allocation rate drives GC cost.** Fewer heap allocations = less GC work.
   Measure with `go test -bench . -benchmem` (`allocs/op`) and the heap profile.
2. **Pointer-free data is cheaper.** `[]int64` or `[]byte` is never scanned.
   A `[]*Thing` with a million entries is a million pointers to trace.
3. **Preallocate** slices and maps when you know the size: `make([]T, 0, n)`.
4. Reuse buffers with `sync.Pool` in hot paths (and measure first).
5. Returning a small struct by value is often cheaper than returning a pointer,
   because the pointer forces a heap allocation.
6. Holding a small sub-slice of a huge array keeps the whole array alive. Copy
   what you need (`slices.Clone`, `strings.Clone`).
7. Finalizers are a last resort. Prefer `runtime.AddCleanup` (1.24) for
   resource cleanup tied to GC, and explicit `Close` methods above all. The
   `weak` package (1.24) gives weak pointers for caches.

Next: [data structure internals](05-data-structures.md).
