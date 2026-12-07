# Lab 04: Reader-Writer Lock (`RWLock`)

## Background

A `sync.Mutex` serializes *every* access to shared state, even when 95% of operations are read-only. A **reader-writer lock** allows:

- **Shared access (`RLock` / `RUnlock`):** any number of readers may hold the lock simultaneously as long as no writer is active.
- **Exclusive access (`Lock` / `Unlock`):** at most one writer may hold the lock, and only when zero readers are active.

A naive reader-writer lock only checks `if writerActive` in `RLock()`. Under a steady stream of overlapping readers, the active reader count never drops to zero and waiting writers **starve indefinitely**. Go's standard `sync.RWMutex` solves this by blocking newly arriving readers as soon as a writer is waiting — a **writer-preferring** design.

## Concurrency Concepts

- **Shared vs. exclusive invariants:**
  - Never `(activeWriters > 0 && activeReaders > 0)`.
  - Never `(activeWriters > 1)`.
  - Readers *can* overlap (`maxConcurrentReaders > 1`).
- **Writer preference via `writersWaiting`:** A writer increments `writersWaiting` *before* sleeping in `cond.Wait()`. Any new reader arriving while `writersWaiting > 0` must wait instead of barging ahead of the queued writer. Once currently active readers finish (`readers == 0`), the waiting writer gets the lock next.
- **Always loop around `sync.Cond.Wait()`:** Waiters must re-check their condition in a `for` loop (not `if`) because `Broadcast()` wakes *all* waiting goroutines — both readers and writers — and another goroutine may claim the lock before a woken goroutine re-acquires `mu`.
- **Why `Broadcast()` instead of `Signal()`:** Both readers and writers wait on the same `sync.Cond`. Calling `Signal()` wakes only one arbitrary waiter:
  - On `RUnlock()` (when `readers == 0`), `Signal()` could wake a reader that immediately goes back to sleep because `writersWaiting > 0`, leaving the waiting writer asleep forever (**deadlock**).
  - On `Unlock()` (when `writersWaiting == 0`), `Signal()` would wake only one reader instead of letting all queued readers proceed concurrently.

## Your Task

Implement a **writer-preferring** `RWLock` built from `sync.Mutex` and `sync.Cond` in [rwlock.go](rwlock.go):

- `NewRWLock() *RWLock` — allocates an `RWLock` and initializes its `sync.Cond` bound to its `sync.Mutex`.
- `RLock()` — waits in a `for` loop while `writerActive || writersWaiting > 0`, then increments `readers`.
- `RUnlock()` — decrements `readers`; when `readers == 0`, calls `cond.Broadcast()`.
- `Lock()` — increments `writersWaiting` before waiting, loops while `writerActive || readers > 0`, then decrements `writersWaiting` and sets `writerActive = true`.
- `Unlock()` — sets `writerActive = false` and calls `cond.Broadcast()`.

## Running

Press **`Cmd+Shift+B`** in VS Code, or run from the repository root:

```sh
# Run your implementation with the race detector
go run -race ./concurrency_labs/04-reader-writer-lock

# Run the reference solution against the same stress tests
go run -race -tags solution ./concurrency_labs/04-reader-writer-lock
```

## Discussion

- **How Go's `sync.RWMutex` does it faster:** Instead of funneling every `RLock`/`RUnlock` through a `sync.Mutex` + `sync.Cond`, Go's standard `sync.RWMutex` uses an atomic `readerCount` (subtracting `rwmutexMaxReaders` when a writer arrives to make `readerCount` negative and block new readers) plus runtime semaphores — avoiding lock contention on the read-only fast path.
- **The flip side — reader starvation:** A pure writer-preferring lock guarantees writers aren't starved by continuous readers, but a continuous stream of writers *can* starve waiting readers. Fair (phase-alternating or FIFO) RW locks trade a bit of throughput to bound wait times for both sides.
- **Re-entrancy hazard:** Calling `RLock()` recursively from a goroutine that already holds `RLock()` deadlocks in a writer-preferring lock (and in Go's `sync.RWMutex`!) if a writer arrives between the first and second `RLock()`.

## Stretch Goals

1. **Try-locks:** Add non-blocking `TryRLock() bool` and `TryLock() bool` methods.
2. **Fairness / alternating phases:** Prevent writer streams from starving readers by tracking a generation or alternating between reader and writer turns on `Unlock()`.
3. **Lock downgrade:** Add `Downgrade()` that atomically converts an active writer lock into a reader lock without letting another writer slip in between.
