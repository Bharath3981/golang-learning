# Week 1 — Basics & tooling

Implement the TODOs in `basics.go`, then:

```sh
go build ./exercises/01-basics/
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

## Examples (read and run these first)

Small programs to read, run, change and run again. Do them in order.
Each file explains itself in comments and ends with "Try this" ideas.

Run one from the repo root, naming the file:

```bash
go run ./exercises/01-basics/01-hello.go
```

| File | Topic |
|------|-------|
| `01-hello.go` | first program, printing |
| `02-variables.go` | `var`, `:=`, zero values |
| `03-types.go` | numbers, text, bool, `Printf`, conversion |
| `04-constants.go` | `const`, `iota` |
| `05-if-else.go` | decisions |
| `06-loops.go` | all forms of `for` |
| `07-switch.go` | choosing among many |
| `08-functions.go` | parameters, multiple and named returns |
| `09-variadic-closures.go` | `...`, functions as values |
| `10-errors.go` | `error`, `errors.Is`, `strconv` |
| `11-defer.go` | delayed calls |
| `12-slices.go` | arrays and slices |
| `13-maps.go` | key/value pairs |
| `14-pointers.go` | `&` and `*` |
| `15-input.go` | reading from the keyboard |

Each file starts with `//go:build ignore`. Keep that line: every example has its
own `main` function, and the line stops Go from compiling them all together with
each other and with `basics.go`. You can still run any one of them by name.
This also means `go build ./...` and `go vet ./...` skip these files.
