# Capstone 3 — `linkcheck`: a concurrent link checker (Week 8)

Given a list of URLs (file or stdin), check each one concurrently and report status codes, latency, and failures.

```sh
linkcheck -workers 10 -timeout 5s -rate 20 urls.txt
```

## Requirements
- A **worker pool** of `-workers` goroutines reading jobs from a channel.
- Per-request timeout via `context.WithTimeout` and `http.NewRequestWithContext`.
- Global rate limit of `-rate` requests/second (`time.Ticker`, or `golang.org/x/time/rate`).
- Ctrl-C cancels everything cleanly: in-flight requests abort, no goroutine leaks, partial results are still printed.
- Retry transient failures (5xx, timeouts) up to 2 times with backoff.
- Summary at the end: total, OK, failed, p50/p95 latency.
- Tests use `httptest.NewServer` to fake slow/failing endpoints. Run with `-race`.

## Suggested layout
```
projects/03-concurrent-worker/
  cmd/linkcheck/main.go
  checker/checker.go        # func Run(ctx, urls <-chan string, cfg Config) <-chan Result
  checker/checker_test.go
```

## Stretch
- **Crawl mode**: fetch HTML, extract links (`golang.org/x/net/html`), follow same-host links to depth N, deduplicating with a concurrency-safe visited set.
- Use `errgroup.WithContext` and compare with your hand-rolled pool.
- Profile it: `go test -cpuprofile`, `go tool pprof`, and expose `net/http/pprof` while it runs.
