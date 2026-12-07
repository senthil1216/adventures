# Lab 03: Event Signaling (`Latch` & `Broadcaster`)

## Background

In concurrent Go programs, goroutines frequently need to wait for an event produced by another goroutine:

- **One-shot readiness ("did initialization finish?")** — many goroutines wait for a single result (e.g., config loaded, leader elected, shutdown triggered), and latecomers who arrive *after* the event must not hang forever.
- **Multi-event fan-out ("tell every subscriber about every new item")** — multiple independent consumers each want to observe every published value in order from the moment they subscribe, without missing updates or blocking the publisher.

A classic concurrency trap is **edge-triggered signaling** (like pulsing a flag or resetting an event gate): if a waiter arrives slightly late or two events happen back-to-back, wakeups are lost and goroutines hang forever.

## Concurrency Concepts

- **Level-triggered one-shot broadcast via `close(ch)`:** Receiving from a closed channel never blocks and immediately succeeds for *every* current and future receiver. Paired with `sync.Once`, `close(ch)` gives a rock-solid, lock-free broadcast latch where writing the payload *happens-before* `close(ch)`, which *happens-before* any `<-ch` receive.
- **No lost wakeups with cursor-based fan-out:** Instead of trying to "push" directly to waiting goroutines (which drops events if a subscriber is busy), `Broadcaster[T]` stores published values in an append-only slice and gives each `Subscriber[T]` its own read cursor.
- **Why per-generation channels beat `sync.Cond` when you need `context.Context`:**
  `sync.Cond.Wait()` cannot be used inside a `select` statement, so you cannot cleanly cancel or time out a `cond.Wait()` with `ctx.Done()`. The iconic Go alternative is a **per-generation notification channel**:
  - Keep a `notify chan struct{}` protected by `mu`.
  - On `Publish(val)`: lock `mu`, append `val`, `close(b.notify)` (waking *all* current waiters), replace `b.notify = make(chan struct{})` for the next generation, and unlock `mu`.
  - On `Wait(ctx, sub)`: lock `mu`; if `sub.cursor < len(b.values)`, advance cursor and return the value; otherwise snapshot `ch := b.notify`, unlock `mu`, and `select` on `<-ch` and `<-ctx.Done()`.
  Because `ch` is captured *under the lock*, even if `Publish` runs the nanosecond after `Unlock()`, it closes that exact `ch`, so `<-ch` wakes immediately — zero lost wakeups and native `context` cancellation!

## Your Task

Implement the `panic("TODO")` stubs in [signal_bus.go](signal_bus.go):

1. **`Latch[T any]`** — one-shot generic value latch:
   - `NewLatch[T any]() *Latch[T]` — initializes a new unset latch.
   - `Set(val T) bool` — latches `val` and wakes all current and future waiters on the first call, returning `true`. Subsequent calls are no-ops returning `false`.
   - `IsSet() bool` — non-blocking check returning whether the latch has been set.
   - `Wait(ctx context.Context) (T, error)` — blocks until the latch is set (returning `(val, nil)`) or `ctx.Done()` fires (returning `(zero, ctx.Err())`). Late callers immediately observe the latched value.

2. **`Broadcaster[T any]`** & **`Subscriber[T any]`** — ordered fan-out stream:
   - `NewBroadcaster[T any]() *Broadcaster[T]` — initializes a new broadcaster.
   - `Subscribe() *Subscriber[T]` — snapshots the subscriber's cursor under lock to the current `len(values)` so it receives all *future* published values in order.
   - `Publish(val T)` — appends `val` and wakes all waiting subscribers without blocking.
   - `Wait(ctx context.Context, sub *Subscriber[T]) (T, error)` — blocks until `values[sub.cursor]` exists (advancing `sub.cursor` and returning `(val, nil)`) or `ctx.Done()` fires (returning `(zero, ctx.Err())` **without** advancing `sub.cursor`).

## Running

Press **`Cmd+Shift+B`** in VS Code, or run from the repository root:

```sh
# Run your implementation with the race detector
go run -race ./concurrency_labs/03-event-signaling

# Run the reference solution against the same stress tests
go run -race -tags solution ./concurrency_labs/03-event-signaling
```

## Discussion

- **Happens-before guarantee in `Latch`:** Why doesn't `Wait` need a mutex to read `l.val` after `<-l.done`? In the Go memory model, `l.val = val` happens-before `close(l.done)`, and `close(l.done)` happens-before receiving the zero value from `l.done`. Because `sync.Once` ensures `l.val` is only written once before `close(l.done)`, every reader observes the completed write without a data race.
- **Select fairness when both cases are ready:** If `l.done` is already closed *and* `ctx` is already canceled, Go's `select` chooses pseudo-randomly between ready cases. Checking `<-l.done` in a fast-path non-blocking `select` before the blocking `select` ensures an already-latched value always wins.
- **Unbounded history trade-off:** `Broadcaster[T]` keeps every published value in `values` so slow subscribers never miss an item. In long-running services, unbounded slices grow forever — production brokers either bound retention (ring buffer / drop-slow-consumer) or compact prefixes once all active subscribers advance past them.

## Stretch Goals

1. **Unsubscribe & compaction:** Add `Unsubscribe(sub)` and track the minimum cursor across active subscribers so `Broadcaster` can trim old values from the front of the slice without growing unboundedly.
2. **Closeable broadcaster:** Add `Close()` to `Broadcaster[T]` so subscribers still drain any remaining buffered values and then receive a sentinel `ErrClosed` error.
3. **Replay window:** Add `SubscribeLast(n int)` that starts the subscriber `n` items behind the latest published value (clamped to `0`).
