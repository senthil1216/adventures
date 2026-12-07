# Lab 07: Rate Limiter vs Concurrency Limiter

## Background

Production services use two distinct kinds of throttling that are frequently confused:

- **Rate limiting** bounds *how many operations start per unit of time* (e.g., 100 requests/second with bursts up to 10). It protects downstream quotas, APIs, and billing budgets regardless of how fast each call finishes.
- **Concurrency limiting** bounds *how many operations are in flight at the same instant* (e.g., at most 5 simultaneous database queries). It protects memory, connection pools, and CPU saturation regardless of request rate.

A single fast request (1ms) consumes almost no concurrency but still counts against a rate limit. A single slow request (10s) consumes almost no rate but holds a concurrency slot for the entire 10 seconds.

## Concurrency Concepts

- **Lazy token bucket refill**: Instead of spawning a background ticker goroutine that leaks unless explicitly closed, compute refilled tokens on demand inside `Allow`/`Wait` using `time.Since(lastRefill)` (which uses Go's embedded **monotonic clock**, immune to NTP wall-clock jumps).
- **Never sleep while holding a mutex**: In `Wait(ctx, n)`, compute the required sleep duration under `tb.mu`, **unlock**, sleep in a `select` between `time.NewTimer` and `ctx.Done()`, and re-check in a loop. Holding the lock while sleeping would serialize every other caller and prevent `Allow` from inspecting the bucket.
- **Timer hygiene**: Always stop `time.NewTimer` when `ctx.Done()` fires so unused timers don't linger in the runtime timer heap.
- **Buffered-channel semaphore**: In Go, `make(chan struct{}, maxConcurrent)` is the idiomatic counting semaphore — sending `struct{}{}` acquires a slot (blocking when full), receiving frees a slot, and `select` with `default` or `ctx.Done()` gives non-blocking `TryAcquire` and cancelable `Acquire` for free.
- **Deterministic pre-cancellation**: Because Go's `select` chooses pseudo-randomly when multiple cases are ready, checking `ctx.Err() != nil` before `select` ensures an already-canceled context never accidentally acquires a slot or consumes tokens.

## Your Task

Implement both limiters in [`limiter.go`](limiter.go):

1. **`TokenBucket`**
   - `NewTokenBucket(ratePerSec, capacity float64) *TokenBucket` — starts full at `capacity` tokens.
   - `Allow(n float64) bool` — non-blocking; lazily refills from `time.Since(lastRefill)` (capped at `capacity`), consumes `n` tokens if available.
   - `Wait(ctx context.Context, n float64) error` — waits until `n` tokens are available or `ctx.Done()` fires, releasing the lock while sleeping with `time.NewTimer` + `select`.

2. **`ConcurrencyLimiter`**
   - `NewConcurrencyLimiter(maxConcurrent int) *ConcurrencyLimiter` — backed by `make(chan struct{}, maxConcurrent)`.
   - `Acquire(ctx context.Context) error` — acquires a slot or returns `ctx.Err()` if canceled.
   - `TryAcquire() bool` — non-blocking acquire using `select` + `default`.
   - `Release()` — frees a slot (panics if called without a matching acquire).

## Running

Press **`Cmd+Shift+B`** in VS Code, or run from the repository root:

```sh
# Run the stress tests against your implementation (with the race detector)
go run -race ./concurrency_labs/07-rate-limiter

# Run the exact same stress tests against the reference solution
go run -race -tags solution ./concurrency_labs/07-rate-limiter
```

## Discussion

- **Why loop after waking from `timer.C` in `Wait`?** When many goroutines wait on an empty bucket, several may wake up near the same millisecond. Only the first to re-acquire `tb.mu` gets the freshly refilled token; the rest must re-check `tb.tokens >= n` and sleep for their remaining deficit.
- **Token reservation vs retry-sleep**: Our `Wait` recomputes deficit after waking. An alternative (used by `golang.org/x/time/rate`) lets `tb.tokens` go temporarily negative to *reserve* future tokens upfront under the mutex so each waiter sleeps exactly once — at the cost of having to *refund* reserved tokens if `ctx` cancels before the wait completes.
- **Why `struct{}` for the semaphore channel?** `struct{}` occupies 0 bytes of memory, making `make(chan struct{}, N)` purely a synchronization counter with zero payload overhead.

## Stretch Goals

1. **Reservation-based `Wait`**: Refactor `TokenBucket.Wait` to reserve future tokens (allowing negative debt up to a waiter's future slot) and refund the reservation on `ctx.Done()`, eliminating thundering-herd wakeups among waiters.
2. **Weighted semaphore**: Extend `ConcurrencyLimiter` to support `AcquireN(ctx, weight int)` without starving large requests behind a stream of small ones.
3. **Per-key rate limiting**: Wrap `TokenBucket` in a map keyed by client IP/user ID with idle bucket eviction so memory stays bounded.
