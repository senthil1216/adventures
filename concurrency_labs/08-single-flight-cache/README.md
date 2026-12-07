# Lab 08: Single-Flight TTL Cache

## Background

A naive TTL cache protected by a `sync.Mutex` fails in production in one of two ways:

1. **Lock held across I/O**: If you keep `mu` locked while calling `loader()`, every cache miss blocks *all* other keys (and even cache hits!) behind slow network or database calls.
2. **Thundering herd (cache stampede)**: If you release `mu` before calling `loader()`, then when a popular key expires while 100 goroutines request it simultaneously, all 100 see a cache miss and hammer the database with 100 identical queries at once.

**Single-flight request coalescing** (the exact pattern behind `golang.org/x/sync/singleflight`) solves both: track an `inflight` map of active loads keyed by `K`. Only the first goroutine to miss runs `loader()` (with `mu` unlocked); every other goroutine requesting the same key attaches to the in-flight call and blocks until it finishes, sharing the single result.

## Concurrency Concepts

- **Per-key in-flight coalescing**: Keep two maps under one short-lived `sync.Mutex`: `entries map[K]cacheEntry[V]` for fresh values and `inflight map[K]*inflightCall[V]` for active loads.
- **Release lock before I/O**: Hold `c.mu` only for map lookups/updates — never while executing `loader()`. Distinct keys therefore load in parallel.
- **Broadcast via `close(call.done)`**: A `chan struct{}` closed by the leader wakes *all* waiting goroutines simultaneously. Per the Go Memory Model, `close(call.done)` *happens-before* every receive `<-call.done` returns, so writing `call.val` and `call.err` before closing guarantees race-free visibility with zero extra locking.
- **Error propagation without negative caching**: On error, waiters receive the shared error, `delete(c.inflight, key)` cleans up the flight, and nothing is written to `entries` so the next caller retries.
- **Panic safety**: Cleaning up `inflight[key]` and closing `call.done` inside a `defer` ensures a panicking `loader()` never deadlocks waiters or permanently poisons a key.

## Your Task

Implement `SingleFlightCache[K comparable, V any]` in [`cache.go`](cache.go):

- `NewSingleFlightCache[K comparable, V any](ttl time.Duration) *SingleFlightCache[K, V]`
- `Get(key K, loader func() (V, error)) (V, error)`:
  - Fresh cache hit (`time.Now().Before(entry.expiresAt)`) → return cached value without invoking `loader`.
  - Miss (absent or expired) → invoke `loader` **at most once** per key even under heavy concurrency; concurrent callers wait on the in-flight call and share `(val, err)`.
  - Never hold `c.mu` while `loader()` executes so distinct keys load concurrently.
  - Errors propagate to all waiters of the failing flight and are **not** cached.

## Running

Press **`Cmd+Shift+B`** in VS Code, or run from the repository root:

```sh
# Run the stress tests against your implementation (with the race detector)
go run -race ./concurrency_labs/08-single-flight-cache

# Run the exact same stress tests against the reference solution
go run -race -tags solution ./concurrency_labs/08-single-flight-cache
```

## Discussion

- **Why `close(done)` instead of `sync.WaitGroup`?** Both work cleanly! `chan struct{}` has an extra superpower: if you later add `GetContext(ctx, key, loader)`, a waiter can `select` on `<-call.done` and `<-ctx.Done()` to give up waiting without aborting the leader's load for other waiters.
- **Order of operations on completion**: Notice that the leader writes `call.val`/`call.err`, acquires `c.mu` to store the entry and `delete(c.inflight, key)`, releases `c.mu`, and closes `call.done`. Deleting from `inflight` *before* waking waiters ensures that if a waiter immediately retries after an error, it starts a fresh load instead of re-attaching to the dead `inflightCall`.
- **What about `sync.RWMutex`?** Upgrading `mu` to `sync.RWMutex` lets read-heavy cache hits proceed in parallel on the fast path, falling back to a write lock only on a miss (re-checking `entries` and `inflight` after acquiring the write lock — classic double-checked locking).

## Stretch Goals

1. **Context-aware waiting (`GetContext`)**: Allow individual waiters to cancel via `ctx.Done()` while letting the leader finish (or canceling the leader only when *all* waiters have canceled).
2. **Stale-while-revalidate**: When an entry is slightly expired, immediately return the stale value while triggering a single background refresh via the same `inflight` map.
3. **Bounded memory + eviction**: Add a maximum entry count with LRU eviction or periodic expired-entry sweeping so high-cardinality keys cannot exhaust RAM.
