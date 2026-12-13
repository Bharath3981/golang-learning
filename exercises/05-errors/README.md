# Week 4b — Errors

Implement `errors.go`, run `go test ./exercises/05-errors/ -v`.

Go has no exceptions. Errors are ordinary values returned as the last result:

```go
user, err := store.Get(id)
if err != nil {
    return fmt.Errorf("loading profile: %w", err) // add context, keep the chain
}
```

- `%w` wraps; `errors.Is(err, ErrNotFound)` walks the chain looking for a sentinel.
- `errors.As(err, &target)` walks the chain looking for a *type* and gives you its fields.
- Never compare `err.Error()` strings.
- Add context at each layer, but don't log *and* return the same error.

Read: [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors).
