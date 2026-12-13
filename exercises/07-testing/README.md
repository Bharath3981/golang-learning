# Week 5b — Testing (you write the tests)

`slugify.go` is already implemented — **and buggy**. Write tests in `slugify_test.go` until you find and fix the bug.

1. **Table-driven test** with `t.Run(tc.name, ...)` subtests. Cover punctuation, repeated separators, leading/trailing junk, digits, empty string, and non-ASCII (`"Café Déjà Vu"`).
2. **Example test**: `func ExampleSlugify() { fmt.Println(Slugify("Go Is Fun")) // Output: go-is-fun }`. It runs as a test *and* shows up in `go doc`.
3. **Benchmark**: `func BenchmarkSlugify(b *testing.B)` using `for b.Loop() { ... }` (Go 1.24+). Run with `go test -bench=. -benchmem ./exercises/07-testing/`.
4. **Fuzz test**: `func FuzzSlugify(f *testing.F)`. Assert *properties* that must always hold: result never starts/ends with `-`, never contains `--`, and `Slugify(Slugify(x)) == Slugify(x)`. Run with `go test -fuzz=FuzzSlugify -fuzztime=20s ./exercises/07-testing/`.
5. Check coverage: `go test -cover ./exercises/07-testing/` (and `-coverprofile=c.out` + `go tool cover -html=c.out`).

Read: [Go Wiki: TableDrivenTests](https://go.dev/wiki/TableDrivenTests), [Tutorial: Fuzzing](https://go.dev/doc/tutorial/fuzz).
