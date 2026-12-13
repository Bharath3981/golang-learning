# 3. The runtime: goroutines and the scheduler

The Go runtime is a library linked into every binary (`src/runtime`). It does
the jobs an OS and a VM would do elsewhere: it schedules goroutines onto threads,
grows their stacks, multiplexes network I/O, allocates memory and collects
garbage. This doc covers scheduling, stacks, I/O and channels. Memory is in
[doc 4](04-memory-and-gc.md).

## 3.1 Why goroutines are cheap

| | OS thread | Goroutine |
|--|-----------|-----------|
| Initial stack | typically 1 to 8 MiB, fixed, reserved up front | 2 KiB, grows and shrinks |
| Creation | system call, kernel structures | a runtime function call, ~a few hundred ns |
| Context switch | kernel, saves all registers, TLB effects | user space, saves a handful of registers |
| Scheduled by | OS kernel | Go runtime |
| Practical count | thousands | hundreds of thousands to millions |

A goroutine is just a struct (`runtime.g`) plus a stack. The runtime runs many
goroutines on a few OS threads ("M:N scheduling").

## 3.2 The G / M / P model

```
 G = goroutine         (runtime.g)   stack, saved PC/SP, status, ...
 M = machine           (runtime.m)   an OS thread
 P = processor         (runtime.p)   a scheduling context + resources:
                                     local run queue, mcache (allocator),
                                     timers, ... There are exactly GOMAXPROCS Ps.

 An M must hold a P to run Go code.

                        global run queue (mutex-protected)
                        [G][G][G]...
                              ^   checked every 61st schedule, and when local is empty
          +-------------------+--------------------+
          |                                        |
   +------+------+                          +------+------+
   |     P0      |                          |     P1      |
   | runnext: G  |                          | runnext: -  |
   | local runq  |   <---- work stealing ---| local runq  |
   | [G][G][G]   |       (steal half)       | []          |
   +------+------+                          +------+------+
          |                                        |
         M0 (thread) running G                    M1 (thread) running G
          |                                        |
   ======================= OS kernel ==============================
          |
         M2 (thread) blocked in a syscall, no P       sysmon (thread, no P)
```

- `GOMAXPROCS` defaults to the number of CPUs. **Since Go 1.25, on Linux it also
  respects the container's cgroup CPU limit** (e.g. a Kubernetes CPU limit of 2
  on a 64-core node gives `GOMAXPROCS=2`), and the runtime updates it if the
  limit changes. Setting `GOMAXPROCS` yourself turns this off.
- Each P has a local run queue of up to 256 goroutines plus a `runnext` slot.
  A goroutine just created by `go f()` goes into `runnext`, so a
  producer/consumer pair tends to run back-to-back on the same P (good for cache).
- When a P's queue is empty, its M looks in this order: local queue, global queue,
  the network poller, then **steals half** of another P's queue. Ms that are
  looking for work are "spinning"; the runtime limits how many spin to avoid
  burning CPU.
- Ms are created as needed (e.g. when others are blocked in syscalls). There is a
  default limit of 10,000 threads (`debug.SetMaxThreads`); hitting it crashes the
  program, which usually means many goroutines are stuck in blocking syscalls or cgo.

### What `go f(x)` does

```
go f(x)
  -> compiler emits runtime.newproc(f, args...)
       get a g from the P's free list (or allocate a new one with a fresh stack)
       copy args, set g.sched.pc = f, return address = goexit
       put g into P.runnext (previous runnext is pushed to the local queue)
       if there are idle Ps, wake an M to come and steal work
```

When `f` returns it "returns" into `runtime.goexit`, which cleans up and puts the
`g` back on a free list for reuse.

## 3.3 When does a goroutine stop running?

Goroutines are switched at these points:

1. **Blocking operations**: channel send/receive, `select`, `sync.Mutex` wait,
   `time.Sleep`, network I/O. The goroutine is "parked" (status `_Gwaiting`),
   and the M picks the next runnable G. No OS thread is blocked.
2. **System calls**: see 3.4.
3. **Preemption**: a background thread called `sysmon` notices a goroutine that
   has run for more than ~10 ms and asks it to yield.
   - *Cooperative*: the stack-growth check at each function entry doubles as a
     preemption check (the runtime poisons the stack limit).
   - *Asynchronous* (since **Go 1.14**): for tight loops with no function calls,
     the runtime sends the thread a signal (`SIGURG` on Unix) and the signal
     handler moves the goroutine to a safe point. Before 1.14, `for {}` could
     freeze the GC and other goroutines.
4. `runtime.Gosched()` yields explicitly (rarely needed).

A goroutine switch only saves a few registers (SP, PC, a context register) in
`g.sched`, and the assembly function `runtime·gogo` restores another `g`'s.
This is why switching costs tens of nanoseconds.

### sysmon

A dedicated OS thread that runs without a P, waking every 20 µs to 10 ms
(backing off when idle). It:

- preempts long-running goroutines,
- retakes Ps from threads stuck in system calls,
- polls the network if nobody has for 10 ms,
- triggers a forced GC if none has run for 2 minutes,
- returns unused memory to the OS (via the scavenger).

## 3.4 System calls and the "handoff"

```
 G1 on M0 with P0 calls read() on a file (blocking syscall)
   entersyscall: P0 is marked "in syscall" but stays attached to M0
   |
   |  syscall returns quickly (most of them)?  -> carry on, no cost
   |
   |  still blocked after ~20 µs?  sysmon retakes P0 and hands it
   |  to another M (M3, new or idle) so other goroutines keep running
   v
 exitsyscall: G1 tries to get P0 back, or any idle P; if none, G1 goes to
 the global run queue and M0 goes to sleep.
```

So blocking syscalls cost a thread but never block the other Ps.
`runtime.LockOSThread` pins a goroutine to its thread (needed for some C
libraries, GUI toolkits, or per-thread OS state like Linux namespaces).

## 3.5 The network poller: blocking code, non-blocking I/O

Network code in Go looks blocking:

```go
n, err := conn.Read(buf)   // looks like it blocks
```

Underneath, every socket is set to **non-blocking** mode and registered with the
OS's readiness API: `epoll` (Linux), `kqueue` (macOS, BSD), `IOCP` (Windows),
event ports (Solaris/illumos).

```
conn.Read
  -> syscall read() returns EAGAIN (no data yet)
  -> runtime parks the goroutine on that fd's pollDesc   (no thread blocked)
  ...
  scheduler (when idle, in findRunnable) or sysmon calls netpoll():
     epoll_wait -> fd is readable -> mark its goroutine runnable
  -> goroutine wakes and calls read() again, which now succeeds
```

That gives you the readability of thread-per-connection code with the
scalability of an event loop: a server with 100k idle connections has 100k
parked goroutines and a handful of threads. Deadlines (`SetReadDeadline`) are
timers attached to the same pollDesc. Regular files on disk can't use epoll on
Linux, so file I/O uses the blocking syscall path from 3.4.

## 3.6 Goroutine stacks: small, contiguous, growable

```
 goroutine starts with a 2 KiB stack   (since Go 1.19 the runtime may start
                                         with a larger size based on the average
                                         stack usage it has observed)

 every function prologue:
     if SP - framesize < g.stackguard0 { call runtime.morestack }

 morestack -> newstack:
     allocate a new stack 2x the size
     copy the old stack into it
     adjust every pointer that points into the old stack
       (possible because the compiler records exactly where pointers are:
        the stack maps in pclntab)
     free the old stack, continue

 during GC, a stack using less than 1/4 of its size is shrunk by half
```

- Before Go 1.3 stacks were "segmented" (linked chunks), which caused a "hot
  split" problem where a call at a chunk boundary in a loop allocated and freed
  repeatedly. Copying stacks fixed that.
- Max stack size is 1 GB on 64-bit (`debug.SetMaxStack`). Infinite recursion
  ends with `goroutine stack exceeds 1000000000-byte limit`.
- **Consequence**: the address of a stack variable can change. That's fine in
  Go because the runtime fixes up pointers, but it's why you may not keep Go
  pointers in C memory, and why `uintptr` arithmetic on stack addresses is unsafe.
- Runtime internals and signal handlers run on special stacks: each M has a
  `g0` with a large, fixed system stack, and a signal stack `gsignal`.

## 3.7 Channels under the hood

`make(chan T, n)` allocates a `runtime.hchan` on the heap:

```go
type hchan struct {
    qcount   uint           // items currently in the buffer
    dataqsiz uint           // buffer capacity (n)
    buf      unsafe.Pointer // ring buffer of n elements
    elemsize uint16
    closed   uint32
    elemtype *_type
    sendx    uint           // ring buffer write index
    recvx    uint           // ring buffer read index
    recvq    waitq          // goroutines blocked receiving (list of sudog)
    sendq    waitq          // goroutines blocked sending
    lock     mutex          // one lock protects all of the above
}
```

```
 buffered channel, cap 4, 2 items:

   buf:  [ a ][ b ][   ][   ]       recvq: (empty)
           ^recvx    ^sendx          sendq: (empty)

 send(c, v):
   lock
   1. a receiver is waiting in recvq?  -> copy v DIRECTLY onto that receiver's
      stack, mark it runnable. (Skips the buffer: one copy, no extra trip.)
   2. room in buf?                      -> copy into buf[sendx], sendx++
   3. otherwise                         -> wrap self in a sudog, enqueue on sendq,
                                           unlock, park (gopark)
 receive is symmetric. If a sender is waiting on a full buffered channel, the
 receiver takes buf[recvx] and moves the sender's value into the freed slot,
 keeping FIFO order.

 close(c): set closed, wake ALL waiting receivers (they get zero values) and
           all waiting senders (they panic: "send on closed channel").
```

Properties that follow from this:

- An unbuffered channel always hands the value directly from one goroutine to
  another; that's why a send on it is a synchronization point
  ([doc 6](06-memory-model.md)).
- Channel ops take a lock. For a hot counter, `sync/atomic` or a `sync.Mutex`
  is cheaper. Channels are for coordination and ownership transfer, not as a
  general-purpose concurrent queue under heavy contention.
- A nil channel blocks forever on send and receive; that's useful in `select`
  to disable a case.
- Timer channels (`time.After`, `time.NewTimer`) became unbuffered/synchronous
  in Go 1.23, and Go 1.27 removed the GODEBUG to go back. Unreferenced timers are
  garbage-collected even if not stopped.

### `select`

```
selectgo(cases):
  1. shuffle the cases into a random poll order   (fairness: no case starves)
  2. sort the channels by address into a lock order and lock them all
     (fixed order prevents deadlock between two selects)
  3. pass 1: in poll order, is any case ready right now? do it, unlock, return
  4. no case ready and there's a default? unlock, return default
  5. pass 2: enqueue a sudog on EVERY channel's wait queue, park
  6. woken by one channel: dequeue from all the others, return that case
```

The random order is why `select` with two ready cases picks one at random. A
`select` with a single case plus `default` is compiled into a simple non-blocking
channel op, not a call to `selectgo`.

## 3.8 Mutexes, WaitGroups and friends

- `sync.Mutex` spins briefly, then parks the goroutine on a runtime semaphore
  (`sema.go`), a hash table of waiters keyed by address. After a waiter has
  waited more than 1 ms the mutex enters **starvation mode** and hands
  ownership directly to the waiter at the front, so latency stays bounded.
- `sync.WaitGroup`, `sync.Cond`, `sync.Once` and `sync.RWMutex` are built on
  atomics plus the same semaphore.
- `sync.Pool` keeps per-P caches of objects; the GC clears it in two steps
  (a victim cache), so pooled objects survive at most two GC cycles unused.

## 3.9 Leaks and debugging

- A goroutine blocked forever (e.g. sending on a channel nobody reads) is a
  **leak**: its stack and everything it references stay alive. Go 1.27 made the
  `goroutineleak` profile generally available (`runtime/pprof`, and
  `/debug/pprof/goroutineleak` via `net/http/pprof`); it uses GC reachability to
  find goroutines blocked on objects nobody else can reach.
- `GODEBUG=schedtrace=1000` prints scheduler state every second; add
  `scheddetail=1` for per-G/M/P detail.
- `go tool trace` shows every goroutine's life on a timeline ([doc 8](08-cross-compilation-and-tools.md)).

Next: [memory: allocation, escape analysis, garbage collection](04-memory-and-gc.md).
