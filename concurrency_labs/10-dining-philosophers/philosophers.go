//go:build !solution

package main

// ResourceHierarchyStrategy breaks the Coffman circular-wait condition by
// enforcing a strict global ordering on fork acquisition.
//
// Philosopher id sits between left fork `id` and right fork `(id + 1) % table.N`
// (also available via table.LeftFork(id) and table.RightFork(id)).
//
// For each of eatTarget meals:
//  1. Compute first = min(left, right) and second = max(left, right).
//  2. Lock table.Forks[first].Lock(id), then table.Forks[second].Lock(id).
//  3. Call table.Eat(id) to record the meal (and verify both forks are held).
//  4. Unlock both forks: table.Forks[second].Unlock(id) and table.Forks[first].Unlock(id).
//
// Because every philosopher acquires lower-numbered forks before higher-numbered
// ones, no cycle can ever form in the wait-for graph.
func ResourceHierarchyStrategy(table *DiningTable, id, eatTarget int) {
	panic("TODO")
}

// ArbitratorStrategy breaks deadlock by limiting how many philosophers may
// simultaneously attempt to pick up forks using table.Seats (a buffered channel
// semaphore of capacity table.N - 1).
//
// For each of eatTarget meals:
//  1. Acquire a seat from the arbitrator: `table.Seats <- struct{}{}`.
//  2. Acquire both adjacent forks (`left` and `right`, in either order).
//  3. Call table.Eat(id).
//  4. Release both forks.
//  5. Release the seat back to the arbitrator: `<-table.Seats`.
//
// By the pigeonhole principle, at most N-1 philosophers can hold forks at once,
// so at least one philosopher is always guaranteed to find both forks available.
func ArbitratorStrategy(table *DiningTable, id, eatTarget int) {
	panic("TODO")
}
