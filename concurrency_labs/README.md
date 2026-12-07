# Go Concurrency Labs

A graded 10-lab hands-on curriculum taking you from **data races and mutexes**
through **channels, `sync.Cond`, worker pools, HTTP long-polling, rate limiting,
single-flight caching, structured `context` crawling, and deadlock avoidance** —
all using the **Go standard library only** (zero external dependencies).

Each lab gives you:
- **`README.md`** — background, Go concurrency concepts, task spec, discussion, and stretch goals.
- **`<topic>.go`** (`//go:build !solution`) — starter file with rich docstrings and `panic("TODO")` stubs.
- **`main.go`** — concurrent stress-test driver that hammers your code with goroutines.
- **`solution.go`** (`//go:build solution`) — reference Go solution to compare against after trying it yourself.

## How to work through these

1. Open a lab directory and read its `README.md`.
2. Implement the `panic("TODO")` stubs in the starter `.go` file.
3. Run the stress-test driver in VS Code by pressing **`Cmd+Shift+B`** (or run from the terminal with Go's **race detector** enabled):
   ```sh
   go run -race ./concurrency_labs/01-race-conditions
   ```
4. Compare with the reference solution or run it against the exact same stress driver using `-tags solution`:
   ```sh
   go run -race -tags solution ./concurrency_labs/01-race-conditions
   ```
5. Re-run with `-race` multiple times — Go's built-in race detector catches data races even when a test happens to produce the right number.

## The curriculum

| # | Lab | Core Go concepts | Level |
|---|-----|------------------|-------|
| 01 | [01-race-conditions](01-race-conditions/README.md) | Data races, `sync.Mutex`, `sync/atomic.Int64`, `-race` detector | Basic |
| 02 | [02-producer-consumer](02-producer-consumer/README.md) | Bounded buffer, `sync.Cond` (`for` not `if`), backpressure, graceful `Close` | Basic |
| 03 | [03-event-signaling](03-event-signaling/README.md) | One-shot `Latch[T]` (`close(ch)`), `Broadcaster[T]` fan-out, `context` timeouts | Basic→Intermediate |
| 04 | [04-reader-writer-lock](04-reader-writer-lock/README.md) | Writer-preferring `RWLock` via `sync.Cond`, exclusivity vs starvation | Intermediate |
| 05 | [05-worker-pool](05-worker-pool/README.md) | Goroutine pool, `Future[T]`, panic isolation, `close(ch)` + `WaitGroup` shutdown | Intermediate |
| 06 | [06-long-polling-server](06-long-polling-server/README.md) | `net/http` long polling, per-request `chan` mailbox, `r.Context()` disconnect | Intermediate→Advanced |
| 07 | [07-rate-limiter](07-rate-limiter/README.md) | Monotonic `TokenBucket` (`Wait(ctx)`), buffered-channel semaphore `ConcurrencyLimiter` | Advanced |
| 08 | [08-single-flight-cache](08-single-flight-cache/README.md) | Generic TTL cache, thundering herd prevention, per-key in-flight coalescing | Advanced |
| 09 | [09-context-crawler](09-context-crawler/README.md) | Structured concurrency, `context.WithTimeout`, bounded fan-out, leak-free cancellation | Advanced |
| 10 | [10-dining-philosophers](10-dining-philosophers/README.md) | Deadlock watchdog, lock ordering (resource hierarchy), `chan struct{}` arbitrator | Advanced |

## A mental model to carry through all of them

Every concurrency bug is one of a few shapes:

- **Data race / lost update** — two goroutines touch shared state without synchronization (01, 04, 08). Always test with `-race`.
- **Lost wakeup / missed signal** — signaling before a waiter is ready, or sharing a single gate across multiple waiters (03, 06).
- **Goroutine leak** — a goroutine blocked forever on a channel send/receive after timeout or cancellation (05, 06, 09).
- **Deadlock** — goroutines wait on each other in a cycle (10).
- **Starvation / resource exhaustion** — unbounded queues/goroutines, or readers starving writers (02, 04, 05, 07).

For each lab, ask: *which of these can happen here, what invariant am I protecting, and how does every goroutine exit?*
