# Lab 01: Race Conditions, Mutexes, and Atomics

## Background

Go has **no GIL** (Global Interpreter Lock). The Go runtime multiplexes goroutines onto real OS threads across all CPU cores (`GOMAXPROCS`), meaning two goroutines routinely execute the exact same line of code on different cores at the exact same nanosecond.

A simple `c.val++` looks like one step in Go source code, but at the machine level it is three separate operations:

1. **LOAD** `c.val` from memory into a CPU register
2. **ADD** `1` to the register
3. **STORE** the register back to memory

When two goroutines run `c.val++` concurrently without synchronization, both can load `42`, both add `1`, and both store `43` — silently **losing an update**:

```go
// RacyCounter has NO synchronization — do not write code like this!
type RacyCounter struct {
	val int64
}

func (c *RacyCounter) Increment() { c.val++ }
func (c *RacyCounter) Value() int64 { return c.val }
```

Even worse, under the [Go Memory Model](https://go.dev/ref/mem), an unsynchronized read concurrent with a write is a **data race**: the compiler and CPU are free to reorder or cache loads, so an unlocked `Value()` can read stale or torn values — and Go's `-race` detector will rightly flag it.

## Concurrency Concepts

- **Data race**: two goroutines access the same memory location concurrently, at least one access is a write, and there is no happens-before synchronization ordering them.
- **`sync.Mutex`**: provides mutual exclusion around a **critical section** (`mu.Lock()` / `defer mu.Unlock()`). Every read and write to protected state — including `Value()` — must hold the lock.
- **`sync/atomic.Int64`**: provides lock-free atomic operations (`Add`, `Load`, `Store`, `CompareAndSwap`) that map to single hardware instructions and establish happens-before edges without blocking goroutines on a mutex.
- **Go's `-race` detector**: a built-in ThreadSanitizer-based dynamic race detector (`go run -race`, `go test -race`). It catches data races even when a test happens to compute the right answer by luck.

## Your Task

Implement both counters in [counter.go](counter.go):

1. **`MutexCounter`** — synchronized using `sync.Mutex`:
   - `NewMutexCounter() *MutexCounter`
   - `(*MutexCounter) Increment()` — adds `1`
   - `(*MutexCounter) Add(n int64)` — adds `n` (may be positive or negative)
   - `(*MutexCounter) Value() int64` — returns the current count
2. **`AtomicCounter`** — synchronized using `sync/atomic.Int64`:
   - `NewAtomicCounter() *AtomicCounter`
   - `(*AtomicCounter) Increment()` — atomically adds `1`
   - `(*AtomicCounter) Add(n int64)` — atomically adds `n`
   - `(*AtomicCounter) Value() int64` — atomically loads the current count

## Running

- **VS Code**: open any file in this directory and press **`Cmd+Shift+B`** to run the stress driver.
- **Terminal (with race detector — recommended)**:
  ```sh
  go run -race ./concurrency_labs/01-race-conditions
  ```
- **See the broken `RacyCounter` lose updates (and trigger `-race`)**:
  ```sh
  DEMO_RACE=1 go run ./concurrency_labs/01-race-conditions
  DEMO_RACE=1 go run -race ./concurrency_labs/01-race-conditions
  ```
- **Run the reference solution**:
  ```sh
  go run -race -tags solution ./concurrency_labs/01-race-conditions
  ```

## Discussion

1. **Why must `MutexCounter.Value()` acquire the mutex?**
   Without locking `Value()`, a concurrent `Increment()` or `Add()` writes `c.val` while `Value()` reads it with no happens-before edge. Even if a 64-bit read happens to look intact on a 64-bit CPU, it is still undefined behavior under the Go memory model and an immediate failure under `-race`.
2. **When should you pick `sync/atomic` vs `sync.Mutex`?**
   - Use **`sync/atomic`** for a single independent scalar (counters, flags, sequence numbers, metrics).
   - Use **`sync.Mutex`** as soon as you have **two or more fields** that must stay consistent together (an invariant across multiple variables, a slice/map, or conditional state transitions). Trying to coordinate multiple atomics is notoriously error-prone.
3. **Why is `RacyCounter` gated behind `DEMO_RACE=1`?**
   Go's `-race` detector exits with a non-zero status on any detected data race. Gating the demo keeps normal runs of `go run -race -tags solution` completely clean while still letting you experience real lost updates and `-race` diagnostics on demand.

## Stretch Goals

- **Try removing the lock from `MutexCounter.Value()`** and run `go run -race ./concurrency_labs/01-race-conditions` to see the exact read/write race trace reported by the detector.
- **Implement `CompareAndSwap`-based `Increment()`** on `AtomicCounter` using a CAS loop (`Load` + `CompareAndSwap`) and observe how it behaves under high contention compared to `Add(1)`.
- **Benchmark contention**: time 64 goroutines hammering `MutexCounter` vs `AtomicCounter` vs a sharded counter (one padded `atomic.Int64` per shard to avoid CPU cache-line false sharing).
