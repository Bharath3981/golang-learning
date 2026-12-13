# Week 1 — Basics & tooling

Implement the TODOs in `basics.go`, then:

```sh
go test ./exercises/01-basics/ -v
go vet ./exercises/01-basics/
```

| Function | Idiom it practises |
|----------|--------------------|
| `Sum` | variadic params (`...int`) |
| `MinMax` | multiple + named returns, the `ok` convention |
| `Divide` | returning `error` as the last value, sentinel errors |
| `FizzBuzz` | `for`, tagless `switch`, `strconv` |
| `Grade` | `switch` with no fallthrough |
| `DeferOrder` | `defer` LIFO order, deferred closures modifying named results |

**Also try:** `go doc strconv.Itoa`, `go build -o /tmp/x .` on a `main` package, and `gofmt -d` on a badly formatted file.

Reference: [Go by Example](https://gobyexample.com/) — Functions, Multiple Return Values, Variadic Functions, Switch, Defer.
