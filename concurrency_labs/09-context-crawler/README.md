# Lab 09 — Structured Context Crawler

## Background

Web crawlers, batch API aggregators, and microservice fan-out endpoints all face the same core challenge: fetch many independent resources concurrently **without** overwhelming downstream services, letting one hung request block the batch, or leaking goroutines when the caller gives up.

Go's answer is **structured concurrency** built from standard library primitives: `context.Context` for deadlines and cancellation propagation, a bounded semaphore (or fixed worker pool) for backpressure, and `sync.WaitGroup` to guarantee every spawned goroutine finishes before the function returns.

## Concurrency Concepts

- **Bounded fan-out (semaphore / worker pool)**: `sem := make(chan struct{}, maxConcurrency)` caps in-flight work so 10,000 URLs never spawn 10,000 simultaneous network connections.
- **Per-request deadlines (`context.WithTimeout`)**: Each URL derives a child context from the parent `ctx`. Always `defer cancel()` on every child context so Go's internal timer is released immediately when the fetch finishes early.
- **Error isolation**: Unlike `errgroup.WithContext` (which cancels siblings on the first error), a crawler records each URL's error in its own `FetchResult` and lets healthy siblings complete.
- **Leak-free parent cancellation**: Selecting on `<-ctx.Done()` while acquiring the semaphore stops scheduling remaining URLs immediately, and calling `wg.Wait()` before returning guarantees no orphaned goroutines outlive `Crawl`.

## Your Task

Open [crawler.go](crawler.go) and implement:

```go
func Crawl(
    ctx context.Context,
    urls []string,
    maxConcurrency int,
    perURLTimeout time.Duration,
    fetch FetchFunc,
) map[string]FetchResult
```

Requirements:
1. Return an empty, non-nil `map[string]FetchResult` if `urls` is empty.
2. Allow at most `maxConcurrency` calls to `fetch` in flight at once (treat `maxConcurrency <= 0` as `1`).
3. When `perURLTimeout > 0`, give each URL its own `context.WithTimeout(ctx, perURLTimeout)` and always call its `cancel()` function.
4. Record each URL's `(Body, Err)` in the returned map without aborting sibling URLs on failure or timeout.
5. When the parent `ctx` is canceled, stop starting remaining URLs and wait for all in-flight fetches to exit (`wg.Wait()`) before returning.

## Running

- In VS Code: open any file in this directory and press **`Cmd+Shift+B`**.
- From the terminal (recommended — runs with Go's race detector):
  ```sh
  go run -race ./concurrency_labs/09-context-crawler
  ```
- Compare against the reference solution:
  ```sh
  go run -race -tags solution ./concurrency_labs/09-context-crawler
  ```

## Discussion

- **Semaphore-before-`go` vs. spawn-all-then-acquire**: Acquiring `sem <- struct{}{}` *before* launching `go func(...)` keeps both in-flight calls **and** live goroutine count bounded to `maxConcurrency`, and avoids creating goroutines for URLs that will never run after cancellation.
- **Go's random `select` gotcha**: When both `<-ctx.Done()` and `sem <- struct{}{}` are ready at the same time, Go's `select` chooses pseudo-randomly. Checking `ctx.Err() != nil` before and/or right after acquiring `sem` guarantees an already-canceled context never launches extra work.
- **Why `wg.Wait()` on cancellation?**: Returning early without waiting for in-flight goroutines leaves background fetches mutating `results` (a data race under `-race`) and leaks goroutines.

## Stretch Goals

1. **Deduplicate URLs**: If `urls` contains duplicates, fetch each distinct URL only once.
2. **Per-host rate limiting**: Combine this lab with Lab 07 (`TokenBucket`) so you cap concurrency globally *and* respect a per-domain RPS budget.
3. **Retry with backoff**: Retry transient errors up to `k` times using exponential backoff that respects `fetchCtx.Done()`.
