# Week 3 — Slices, maps, strings

Implement `collections.go`, run `go test ./exercises/03-slices-maps-strings/ -v`.

Before starting, read [Go Slices: usage and internals](https://go.dev/blog/slices-intro). Then:

- **`AppendSafe`** is the important one. A slice is `(pointer, len, cap)`. If `cap > len`, `append` writes into the *shared* backing array, so two appends to the same base clobber each other. Fix it with `slices.Clone`, a full slice expression `base[:len(base):len(base)]`, or `make`+`copy`.
- Maps: iteration order is random on purpose. Never rely on it.
- Strings are bytes; `range s` yields `(byteIndex, rune)`. `len(s)` is bytes.

**Explore:** the `slices` and `maps` standard packages (`slices.Sort`, `slices.Contains`, `maps.Keys`...). They replace a lot of hand-written loops.
