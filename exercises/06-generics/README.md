# Week 5a — Generics

Implement `generics.go`, run `go test ./exercises/06-generics/ -v`.

- Type parameters go in square brackets: `func Map[T, U any](...)`.
- Constraints are interfaces: `any`, `comparable` (usable as map key / with `==`), `cmp.Ordered` (supports `<`).
- You can write your own: `type Number interface{ ~int | ~int64 | ~float64 }` (`~` means "any type whose underlying type is").
- Methods can't declare *new* type params, only use the type's ones (`func (s *Stack[T]) Push(v T)`).

**Idiom check:** Go generics are for containers and algorithms. If a plain interface does the job, prefer the interface. Before writing your own `Map`/`Filter`, check the `slices` and `maps` packages.

Read: [Tutorial: Getting started with generics](https://go.dev/doc/tutorial/generics).
