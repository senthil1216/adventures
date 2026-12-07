# Lab 10 — Dining Philosophers (Deadlock & Lock Ordering)

## Background

Five (or `N`) philosophers sit around a circular table with one fork between each adjacent pair. To eat, philosopher `id` must hold **both** their left fork (`id`) and their right fork (`(id + 1) % N`). If every philosopher picks up their left fork at the same time and waits for their right fork, the entire table freezes forever.

This classic problem models real-world multi-lock deadlocks in databases, payment transfers (`Transfer(acctA, acctB)` vs. `Transfer(acctB, acctA)`), and distributed resource managers.

## Concurrency Concepts

A deadlock occurs if and only if all four **Coffman conditions** hold simultaneously:

1. **Mutual Exclusion** — a fork can only be held by one philosopher at a time (`sync.Mutex`).
2. **Hold and Wait** — a philosopher holds one fork while blocking to acquire the second.
3. **No Preemption** — a fork cannot be forcibly taken away; its holder must call `Unlock`.
4. **Circular Wait** — philosopher `0` waits on `1`, `1` waits on `2`, …, `N-1` waits on `0`.

Breaking **any single condition** makes deadlock mathematically impossible. In this lab you will implement two classic strategies that break circular wait:

- **Resource Hierarchy (Global Lock Ordering)**: Always lock `min(left, right)` before `max(left, right)`. Because lock indices strictly increase along every wait edge, no cycle can exist.
- **Arbitrator (`chan struct{}` Semaphore of capacity `N-1`)**: Before touching any fork, acquire a seat from `table.Seats` (`table.Seats <- struct{}{}`). With at most `N-1` diners picking up forks at once, at least one philosopher is always guaranteed to find both forks free.

## Your Task

Open [philosophers.go](philosophers.go) and implement both strategies against the shared `Fork` and `DiningTable` infrastructure in [main.go](main.go):

1. `ResourceHierarchyStrategy(table *DiningTable, id, eatTarget int)`
   - Acquire `min(left, right)` before `max(left, right)`, call `table.Eat(id)`, then unlock both forks.
2. `ArbitratorStrategy(table *DiningTable, id, eatTarget int)`
   - Acquire a seat via `table.Seats <- struct{}{}`, lock both adjacent forks, call `table.Eat(id)`, unlock both forks, then release the seat via `<-table.Seats`.

## Running

- First, watch a real circular-wait deadlock get caught by the watchdog timer:
  ```sh
  DEMO_DEADLOCK=1 go run ./concurrency_labs/10-dining-philosophers
  ```
- In VS Code: open any file in this directory and press **`Cmd+Shift+B`**.
- Run the stress-test driver with Go's race detector:
  ```sh
  go run -race ./concurrency_labs/10-dining-philosophers
  ```
- Compare against the reference solution:
  ```sh
  go run -race -tags solution ./concurrency_labs/10-dining-philosophers
  ```

## Discussion

- **Lock ordering in production Go**: Whenever a function acquires two locks of the same type (e.g., transferring funds between two `Account` structs), ordering them by a total key (`if a.ID > b.ID { a, b = b, a }`) eliminates deadlock with zero extra synchronization overhead.
- **Resource Hierarchy vs. Arbitrator**:
  - *Resource Hierarchy* is decentralized (no central channel bottleneck) and scales smoothly as `N` grows.
  - *Arbitrator* requires no global ordering among resources, which helps when lock sets are dynamic, at the cost of funneling through a shared semaphore.
- **Watchdog timers in concurrency tests**: Unlike Go's global `all goroutines are asleep - deadlock!` detector (which only fires if *every* goroutine in the entire process is blocked), a per-run watchdog timer catches partial deadlocks cleanly even while other goroutines or test harnesses remain alive.

## Stretch Goals

1. **TryLock backoff**: Add a `TryLock(philosopherID int) bool` method on `Fork` using `sync.Mutex.TryLock()` and implement a strategy that releases the first fork if the second is busy (breaking Hold and Wait) — then compare throughput and livelock risk against Resource Hierarchy.
2. **Fairness metrics**: Track each philosopher's max wait time between meals and check whether either strategy exhibits starvation under asymmetric thinking/eating times.
3. **Chandy–Misra algorithm**: Implement the distributed dirty/clean fork protocol so philosophers negotiate fork ownership via message passing over Go channels.
