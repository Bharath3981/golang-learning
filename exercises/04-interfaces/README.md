# Week 4a — Interfaces

Implement `interfaces.go`, run `go test ./exercises/04-interfaces/ -v`.

- There is no `implements` keyword. Adding `Area()` and `Perimeter()` to `Circle` is all it takes.
- `var _ Shape = Circle{}` is the idiomatic **compile-time** check that a type satisfies an interface.
- `fmt.Stringer` (one method: `String() string`) controls how `fmt` prints your type.
- `CountingWriter` shows the decorator pattern with `io.Writer`. Small interfaces compose beautifully.

**Rule of thumb:** "Accept interfaces, return structs." Define the interface in the package that *uses* it, and keep it as small as possible.
