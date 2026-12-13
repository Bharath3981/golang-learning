# Week 2 — Structs, methods, composition

Implement the TODOs in `structs.go` and run `go test ./exercises/02-structs-methods/ -v`.

- `Rectangle.Scale` is deliberately broken: it has a **value receiver**, so it mutates a copy. Fix it.
- `Account` hides `balance` (lowercase = unexported). Other packages can't touch it directly.
- `Dog` **embeds** `Animal`. That's composition with method promotion, not inheritance:
  `Animal.Describe` has no idea it's inside a `Dog`.

**Think about:** when would you return `Account` (a value) instead of `*Account` from the constructor? What happens if you mix value and pointer receivers on one type?

Reference: Tour of Go — Methods; Go by Example — Structs, Methods, Struct Embedding.
