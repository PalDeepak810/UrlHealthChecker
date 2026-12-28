# URL Health Checker

A lightweight, concurrent URL health-checking service written in Go using only the standard library. It monitors target endpoints on a recurring schedule using a fixed-size worker pool, per-request context timeouts, and graceful shutdown.

## Features

- **Concurrent Worker Pool:** Limits simultaneous HTTP requests with a configurable pool of workers reading from buffered `jobs` and `resultsCh` channels, coordinated with `sync.WaitGroup`.
- **Context-Aware Timeouts:** Uses `http.NewRequestWithContext` and `context.WithTimeout` with a shared `*http.Client` to prevent slow or hung endpoints from stalling a check cycle.
- **In-Process Scheduler:** Executes an immediate check on startup and repeats on a configurable interval using `time.NewTicker`.
- **Graceful Shutdown:** Listens for `os.Interrupt` and `syscall.SIGTERM` via `signal.NotifyContext`, cancelling in-flight requests and stopping the ticker cleanly on exit.
- **Offline Unit Tests:** Verifies `200 OK`, `404 Not Found`, timeout cancellation, and worker-pool collection locally using `net/http/httptest`.
- **Benchmarked & Profiled:** Includes Go benchmarks and `pprof` memory profiling insights.

## Project Structure

```text
UrlHealthChecker/
├── go.mod        # Module definition (urlhealthchecker)
├── main.go       # checkURL, checkAll worker pool, scheduler & shutdown
└── main_test.go  # httptest unit tests and BenchmarkCheckAll
```

## Getting Started

### Prerequisites

- Go 1.22+ (Go 1.24+ if using `for b.Loop()` in benchmarks)

### Run the Monitor

```bash
go run .
```

Press `Ctrl+C` to trigger a graceful shutdown.

### Run Tests

```bash
go test -v ./...
```

### Run Benchmarks & Memory Profile

```bash
go test -bench=. -benchmem -run=^$ -memprofile=mem.out
go tool pprof -top mem.out
```

*(Note: On Windows, running `go test -race` requires `CGO_ENABLED=1` and a C compiler such as MinGW-w64 `gcc` in `PATH`.)*

## Benchmark & Profiling Summary

Baseline benchmark run against a local `httptest.NewServer` (8 URLs, 3 workers, Go on `windows/amd64`):

```text
BenchmarkCheckAll-8    2488    453384 ns/op    67769 B/op    589 allocs/op
```

Findings from `go tool pprof -top mem.out` (`169.20MB` total `alloc_space`):

- **`checkAll` overhead is minimal:** `urlhealthchecker.checkAll` accounted for only **3.50 MB (2.07% flat)**.
- **Connection dialing dominated allocations:** `net/http.(*Transport).dialConn` accounted for **56.17 MB (33.20% cum)**, accompanied by `bufio.NewWriterSize` (**14.83%**) and `bufio.NewReaderSize` (**12.76%**).
- **Root cause:** Go's default `http.Transport` limits `MaxIdleConnsPerHost` to `2`. With 3+ concurrent workers hitting the same host, extra connections get closed and re-dialed between iterations.

## Roadmap

- Tune `http.Transport` (`MaxIdleConnsPerHost`) and drain `resp.Body` before closing for consistent keep-alive reuse.
- Add CLI flags or file-based configuration for URLs, worker count, timeout, and interval.
- Export `Result.Err` and support JSON output.
- Track `UP ↔ DOWN` state transitions to avoid duplicate alerts.
- Expose a REST API backed by PostgreSQL to support a control-plane dashboard (e.g., Spring Boot + React).