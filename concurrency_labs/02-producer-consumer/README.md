# Lab 02: Producer–Consumer Bounded Buffer

## Background

When fast producers feed slower consumers through an **unbounded** queue, memory grows without limit until the process is OOM-killed. A **bounded buffer** fixes this by applying **backpressure**: when the buffer reaches its fixed capacity, `Put` blocks producers until a consumer frees a slot; when the buffer is empty, `Get` blocks consumers until a producer adds an item.

In everyday Go, a buffered channel (`make(chan T, capacity)`) already implements a bounded buffer — in fact, Go's runtime `hchan` struct is literally a mutex + ring buffer + send/recv wait queues under the hood! In this lab, you build `BoundedBuffer[T]` directly with **`sync.Mutex` and `sync.Cond`** (no channels) so you master the underlying mechanics:

- How condition variables coordinate state predicates across goroutines
- Why waiting on a `sync.Cond` **must** use a `for` loop
- When `Signal()` suffices vs when `Broadcast()` is mandatory
- How to support a safe, **idempotent `Close()`** that returns `ErrClosed` to producers instead of panicking (unlike Go's `close(ch)`!)

## Concurrency Concepts

- **Backpressure**: bounding in-flight work so producers automatically match consumer throughput.
- **`sync.Cond` (`Wait`, `Signal`, `Broadcast`)**:
  - `cond.Wait()` atomically releases `mu` and parks the goroutine; when woken, it re-acquires `mu` before returning.
  - **Always use `for`, never `if`**: between the time another goroutine calls `Signal()` and the woken goroutine re-acquires `mu`, a third goroutine can swoop in and consume the item or fill the slot (**stolen wakeup**), or `Close()` can happen. Re-checking the predicate in a `for` loop guarantees the invariant holds when you proceed.
- **Two condition variables (`notEmpty` and `notFull`)**: separating consumer waiters from producer waiters ensures `Put` wakes a consumer (not another producer) and `Get` wakes a producer (not another consumer), preventing lost wakeups when using `Signal()`.
- **`Signal()` vs `Broadcast()`**:
  - `Signal()` wakes **at most one** waiter — ideal in `Put` (1 item added) and `Get` (1 slot freed).
  - `Broadcast()` wakes **all** waiters — essential in `Close()`, because every blocked producer and consumer must wake up and exit instead of deadlocking forever.
- **Graceful shutdown**: `Close()` rejects future `Put` calls with `ErrClosed`, wakes all blocked callers, and lets consumers drain any remaining buffered items in FIFO order before receiving `(zero, false)`.

## Your Task

Implement `BoundedBuffer[T any]` in [buffer.go](buffer.go) using **`sync.Mutex` + `sync.Cond`** (do **not** use Go channels):

- `NewBoundedBuffer[T any](capacity int) *BoundedBuffer[T]` — allocates a buffer of size `capacity` (panic if `capacity <= 0`).
- `(*BoundedBuffer[T]) Put(item T) error` — blocks while full and open; returns `ErrClosed` if closed before or while waiting; otherwise enqueues `item` (FIFO) and wakes a waiting consumer.
- `(*BoundedBuffer[T]) Get() (T, bool)` — blocks while empty and open; returns `(item, true)` in FIFO order; once closed **and** drained, returns `(zero, false)`.
- `(*BoundedBuffer[T]) Close()` — idempotent; marks the buffer closed and wakes all blocked producers and consumers via `Broadcast()`.
- `(*BoundedBuffer[T]) Len() int` — returns the current number of buffered items safely under the mutex.

> **Tip**: A fixed-size circular ring buffer (`items []T`, `head`, `tail`, `count`) gives $O(1)$ enqueue/dequeue with zero per-item heap allocations. Clear the vacated slot (`b.items[b.head] = zero`) on `Get` so references can be garbage-collected.

## Running

- **VS Code**: open any file in this directory and press **`Cmd+Shift+B`** to run the stress driver.
- **Terminal (with race detector)**:
  ```sh
  go run -race ./concurrency_labs/02-producer-consumer
  ```
- **Run the reference solution**:
  ```sh
  go run -race -tags solution ./concurrency_labs/02-producer-consumer
  ```

## Discussion

1. **How does `BoundedBuffer[T]` compare to a buffered Go channel `make(chan T, cap)`?**
   - **Sending after `Close`**: sending on a closed Go channel **panics**, so in Go only the sender (or a coordinator after all senders stop) can close a channel. Here, `Put` returns `ErrClosed`, making multi-producer shutdown or consumer-initiated cancellation safe without panics.
   - **Closing twice**: closing a Go channel twice panics; `BoundedBuffer.Close()` is idempotent.
   - **Composability**: Go channels win hands-down when you need `select` (timeouts, `context.Context` cancellation, multiplexing multiple queues). `sync.Cond` cannot participate in `select` directly — a key reason idiomatic Go reaches for channels first and reserves `sync.Cond` for specialized synchronization primitives (or cases needing `Broadcast()` and custom predicates).
2. **What breaks if you replace `for` with `if` around `Wait()`?**
   With 16 producers and 16 consumers, a producer can wake up from `notFull.Wait()`, wait to re-acquire `mu`, and find that another producer already took the free slot. With `if`, it would overwrite an unconsumed item in the ring buffer (`count > capacity` — silent data corruption!).
3. **What breaks if `Close()` calls `Signal()` instead of `Broadcast()`?**
   If 8 consumers are parked in `notEmpty.Wait()`, `Signal()` wakes only 1 of them. The other 7 stay parked forever — a classic shutdown deadlock.

## Stretch Goals

- **Try changing `Broadcast()` to `Signal()` in `Close()`** (or `for` to `if` in `Put`/`Get`) and watch the stress driver catch the deadlock or data corruption immediately.
- **Add `TryPut(item T) (bool, error)` and `TryGet() (T, bool)`**: non-blocking variants that return immediately if full/empty without waiting.
- **Add `PutBatch(items []T) error`**: enqueue multiple items with minimal lock acquisitions and wake consumers appropriately.
- **Compare throughput**: benchmark `BoundedBuffer[int]` vs `make(chan int, 8)` under 16 producers x 16 consumers.
