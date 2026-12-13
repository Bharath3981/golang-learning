# Capstone 1 — `gostat`: a file statistics CLI (Week 5)

Build a command-line tool that behaves like a mix of `wc` and `grep`.

```sh
gostat [flags] [file ...]        # reads stdin when no files are given
  -l          count lines
  -w          count words
  -c          count bytes
  -m PATTERN  only count lines matching a regexp
  -top N      print the N most frequent words
  -json       output JSON instead of a table
```

## Requirements
- Use the standard `flag` package (no third-party CLI libs yet).
- Core logic takes an `io.Reader`, not a filename, so it's testable without files.
- Stream with `bufio.Scanner`; don't read whole files into memory.
- Errors go to stderr; exit code `1` on errors, `2` on bad usage.
- Multiple files print a row each plus a `total` row.
- Table-driven tests for the counting logic, plus at least one test for `-json` output.

## Suggested layout
```
projects/01-cli-tool/
  cmd/gostat/main.go     # flag parsing, wiring, os.Exit
  stats/stats.go         # func Count(r io.Reader, opts Options) (Result, error)
  stats/stats_test.go
```

## Stretch
- Process files concurrently (one goroutine per file) while keeping output order stable.
- Add `-r` to walk directories with `filepath.WalkDir`.
- Cross-compile: `GOOS=windows GOARCH=amd64 go build ./cmd/gostat`.
