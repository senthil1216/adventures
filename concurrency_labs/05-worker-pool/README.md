# Lab 05 — Worker Pool

## Background

Spawning a brand-new goroutine for every incoming job is cheap in Go, *until* a
traffic spike hits: 100,000 concurrent jobs can exhaust memory, saturate CPU
scheduling, overwhelm downstream databases, or leak goroutines if tasks panic or
never exit.

A **bounded worker pool** fixes this by decoupling **task submission** from
**task execution**:

- A fixed number of worker goroutines pull tasks from a bounded buffered channel.
- Callers get back a generic `Future[T]` handle so they can await the result
  (with `context.Context` cancellation/timeout support) or check completion.
- A crashing task (`panic`) must **never** kill a worker goroutine — otherwise a
  handful of bad inputs slowly drains your pool down to zero workers.
- Graceful shutdown drains all queued tasks and waits for every worker goroutine
  to exit, leaving **zero goroutine leaks**.

## Concurrency Concepts

- **Bounded goroutine pool**: Fixed `N` workers reading from a shared buffered
  `chan task[T]`, providing natural backpressure when producers outpace workers.
- **Generic `Future[T]` via `close(done)`**: Closing a `chan struct{}` after
  storing `(val, err)` establishes a Go memory-model *happens-before* edge so
  any number of callers can safely read the result with zero extra locks, while
  `select` combines `<-f.done` with `<-ctx.Done()`.
- **Panic & error isolation**: A per-task `defer recover()` converts panics into
  ordinary Go `error` values delivered through the `Future[T]`, keeping the
  worker loop alive.
- **Idiomatic Go shutdown (`close(tasks)` + `sync.WaitGroup`)**: In languages
  like Python or Java, you often push `N` "poison pill" sentinel objects onto
  the queue so each worker knows when to exit. In Go, closing the task channel
  broadcasts EOF to *all* workers running `for t := range p.tasks` once the
  buffer finishes draining — and `wg.Wait()` guarantees every worker has exited.
- **Safe concurrent `Submit` + `Shutdown`**: Sending on a closed channel panics
  in Go! Protecting the `closed` check + channel send with `sync.RWMutex`
  (`RLock` in `Submit`, `Lock` in `Shutdown`) makes concurrent submission and
  shutdown completely race-free and panic-free.

## Your Task

Implement the `panic("TODO")` stubs in [pool.go](pool.go):

1. `ErrPoolClosed` — already defined (`errors.New("worker pool closed")`).
2. `Future[T any]`:
   - `Result(ctx context.Context) (T, error)` — blocks until the task completes
     or `ctx` is canceled/expires (returning the zero value of `T` and
     `ctx.Err()`).
   - `Done() bool` — non-blocking check returning `true` once the future is
     resolved.
3. `Pool[T any]`:
   - `NewPool[T any](workers, queueSize int) *Pool[T]` — starts `workers`
     goroutines (clamping `workers < 1` to `1`) draining a buffered task channel
     of capacity `queueSize` (defaulting to `workers * 4` when `queueSize <= 0`).
   - `Submit(fn func() (T, error)) (*Future[T], error)` — enqueues `fn` and
     returns its `*Future[T]`, or `(nil, ErrPoolClosed)` if shutdown has
     started. Must be safe when called concurrently with `Shutdown()`.
   - `Shutdown()` — idempotent; stops accepting new tasks, lets all already
     queued tasks finish, and blocks until every worker goroutine has exited.
   - Worker execution must `recover()` panics inside `fn()` and surface them as
     an `error` on the returned `Future[T]` without killing the worker.

## Running

- **VS Code**: Press **`Cmd+Shift+B`** while viewing a file in this lab.
- **Run your implementation with the race detector**:
  ```sh
  go run -race ./concurrency_labs/05-worker-pool
  ```
- **Run the reference solution with the race detector**:
  ```sh
  go run -race -tags solution ./concurrency_labs/05-worker-pool
  ```

Before you fill in the stubs, running without `-tags solution` prints
`SKIP ... (TODO)` and exits `0`.

## Discussion

- **Why `RWMutex` instead of `atomic.Bool` for `Submit` vs `Shutdown`?**
  An `atomic.Bool` check (`if p.closed.Load()`) followed by `p.tasks <- item`
  has a classic check-then-act race: `Shutdown()` can slip in between the load
  and the send, closing `p.tasks` and crashing `Submit()` with
  `panic: send on closed channel`. Holding `RLock` across the check and send
  allows concurrent `Submit` calls while guaranteeing `Shutdown()` (which takes
  `Lock`) only closes `p.tasks` after every in-flight send finishes.
- **Why doesn't holding `RLock` during `p.tasks <- item` deadlock `Shutdown`?**
  Because workers never acquire `p.mu`! Even if the queue is full and a
  `Submit` is blocked waiting for buffer space while `Shutdown` waits on
  `Lock`, the workers keep draining `p.tasks`, unblocking `Submit`, which then
  releases `RLock` and lets `Shutdown` close the channel.
- **Why `close(tasks)` beats poison pills in Go**:
  With poison pills, you must enqueue exactly `workers` sentinels (which can
  block if the queue is full) and ensure a panicking worker never drops one.
  `close(tasks)` needs zero queue capacity and notifies every `range` worker
  automatically after the buffer empties.

## Stretch Goals

1. Add `SubmitContext(ctx context.Context, fn func() (T, error)) (*Future[T], error)`
   so callers can time out if the task queue is full (backpressure timeout).
2. Add `ShutdownNow() int` that cancels queued (not-yet-started) tasks by
   failing their futures with `ErrPoolClosed` and returns the number of dropped
   tasks.
3. Capture stack traces (`runtime/debug.Stack()`) inside a custom `PanicError`
   type so callers can inspect panic details via `errors.As`.
