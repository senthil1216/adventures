package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

const noOwner int64 = -1

// Fork represents a single shared fork protected by a mutex, with an atomic
// owner tracker that records protocol violations (e.g., double acquisition or
// unlocking a fork held by another philosopher).
type Fork struct {
	mu         sync.Mutex
	owner      atomic.Int64
	violations atomic.Int64
}

func newFork() *Fork {
	f := &Fork{}
	f.owner.Store(noOwner)
	return f
}

// Lock acquires the fork on behalf of philosopherID.
func (f *Fork) Lock(philosopherID int) {
	f.mu.Lock()
	if !f.owner.CompareAndSwap(noOwner, int64(philosopherID)) {
		f.violations.Add(1)
		f.owner.Store(int64(philosopherID))
	}
}

// Unlock releases the fork on behalf of philosopherID.
func (f *Fork) Unlock(philosopherID int) {
	if !f.owner.CompareAndSwap(int64(philosopherID), noOwner) {
		f.violations.Add(1)
	}
	f.mu.Unlock()
}

// StrategyFunc defines how a single philosopher acquires forks, eats eatTarget
// meals, and releases forks.
type StrategyFunc func(table *DiningTable, id, eatTarget int)

// RunResult summarizes a single dining simulation under a watchdog timeout.
type RunResult struct {
	Completed  bool
	Violations int64
	Meals      []int64
}

// DiningTable holds the shared forks, arbitrator semaphore, and meal counters
// for N philosophers seated around a circular table.
type DiningTable struct {
	N          int
	Forks      []*Fork
	Seats      chan struct{}
	Meals      []atomic.Int64
	violations atomic.Int64
}

// NewDiningTable constructs a dining table for n philosophers (n >= 2).
func NewDiningTable(n int) *DiningTable {
	forks := make([]*Fork, n)
	for i := range forks {
		forks[i] = newFork()
	}
	seatsCap := n - 1
	if seatsCap < 1 {
		seatsCap = 1
	}
	return &DiningTable{
		N:     n,
		Forks: forks,
		Seats: make(chan struct{}, seatsCap),
		Meals: make([]atomic.Int64, n),
	}
}

// LeftFork returns the fork index to philosopher id's left.
func (t *DiningTable) LeftFork(id int) int {
	return id
}

// RightFork returns the fork index to philosopher id's right.
func (t *DiningTable) RightFork(id int) int {
	return (id + 1) % t.N
}

// Eat verifies philosopher id currently holds both adjacent forks and records
// one meal.
func (t *DiningTable) Eat(id int) {
	left := t.LeftFork(id)
	right := t.RightFork(id)
	if t.Forks[left].owner.Load() != int64(id) || t.Forks[right].owner.Load() != int64(id) {
		t.violations.Add(1)
	}
	t.Meals[id].Add(1)
	runtime.Gosched()
}

// Run spawns N philosopher goroutines executing strategy and waits up to
// timeout for all of them to finish. If the watchdog expires, Completed is
// false (indicating a deadlock or extreme starvation).
func (t *DiningTable) Run(strategy StrategyFunc, eatTarget int, timeout time.Duration) RunResult {
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(t.N)

	for id := 0; id < t.N; id++ {
		go func(philID int) {
			defer wg.Done()
			strategy(t, philID, eatTarget)
		}(id)
	}

	go func() {
		wg.Wait()
		close(done)
	}()

	completed := false
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		completed = true
	case <-timer.C:
		completed = false
	}

	totalViolations := t.violations.Load()
	for _, f := range t.Forks {
		totalViolations += f.violations.Load()
	}
	meals := make([]int64, t.N)
	for i := range t.Meals {
		meals[i] = t.Meals[i].Load()
	}

	return RunResult{
		Completed:  completed,
		Violations: totalViolations,
		Meals:      meals,
	}
}

// NaiveStrategy acquires left then right with a brief yield in between,
// reliably demonstrating a circular-wait deadlock.
func NaiveStrategy(table *DiningTable, id, eatTarget int) {
	left := table.LeftFork(id)
	right := table.RightFork(id)
	for meal := 0; meal < eatTarget; meal++ {
		table.Forks[left].Lock(id)
		time.Sleep(10 * time.Millisecond) // widen the circular-wait window
		table.Forks[right].Lock(id)
		table.Eat(id)
		table.Forks[right].Unlock(id)
		table.Forks[left].Unlock(id)
	}
}

func runStrategyStress(c *drill.Check, strategy StrategyFunc, n, eatTarget, trials int, watchdog time.Duration) {
	// Synchronous probe on the main goroutine so an unimplemented panic("TODO")
	// is cleanly reported as SKIP (TODO) rather than panicking in a goroutine.
	probe := NewDiningTable(2)
	strategy(probe, 0, 1)
	c.Equal(probe.Meals[0].Load(), int64(1))
	c.Equal(probe.violations.Load(), int64(0))

	for trial := 1; trial <= trials; trial++ {
		table := NewDiningTable(n)
		res := table.Run(strategy, eatTarget, watchdog)

		c.True(res.Completed, fmt.Sprintf("trial %d (N=%d): watchdog fired after %v (deadlock!)", trial, n, watchdog))
		c.Equal(res.Violations, int64(0))

		if res.Completed {
			for id, eaten := range res.Meals {
				c.True(eaten == int64(eatTarget),
					fmt.Sprintf("trial %d (N=%d): philosopher %d ate %d meals, want %d", trial, n, id, eaten, eatTarget))
			}
		}
	}
}

func main() {
	if os.Getenv("DEMO_DEADLOCK") == "1" {
		fmt.Println("=== Deadlock Demo (NaiveStrategy, N=5, watchdog=500ms) ===")
		table := NewDiningTable(5)
		res := table.Run(NaiveStrategy, 5, 500*time.Millisecond)
		fmt.Printf("Completed: %v | Violations: %d | Meals: %v\n", res.Completed, res.Violations, res.Meals)
		if !res.Completed {
			fmt.Println("Watchdog triggered: all 5 philosophers hold their left fork and wait forever for their right fork (circular wait).")
		}
		return
	}

	const (
		eatTarget = 50
		trials    = 3
		watchdog  = 5 * time.Second
	)

	r := &drill.Runner{}

	r.Run("ResourceHierarchyStrategy (N=5, 3 trials x 50 meals)", func(c *drill.Check) {
		runStrategyStress(c, ResourceHierarchyStrategy, 5, eatTarget, trials, watchdog)
	})

	r.Run("ResourceHierarchyStrategy (N=7, 3 trials x 50 meals)", func(c *drill.Check) {
		runStrategyStress(c, ResourceHierarchyStrategy, 7, eatTarget, trials, watchdog)
	})

	r.Run("ArbitratorStrategy (N=5, 3 trials x 50 meals)", func(c *drill.Check) {
		runStrategyStress(c, ArbitratorStrategy, 5, eatTarget, trials, watchdog)
	})

	r.Run("ArbitratorStrategy (N=7, 3 trials x 50 meals)", func(c *drill.Check) {
		runStrategyStress(c, ArbitratorStrategy, 7, eatTarget, trials, watchdog)
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
