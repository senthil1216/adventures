//go:build solution

package main

// ResourceHierarchyStrategy acquires adjacent forks in strictly ascending index
// order, breaking the circular-wait condition.
func ResourceHierarchyStrategy(table *DiningTable, id, eatTarget int) {
	left := table.LeftFork(id)
	right := table.RightFork(id)
	first, second := min(left, right), max(left, right)

	for meal := 0; meal < eatTarget; meal++ {
		table.Forks[first].Lock(id)
		table.Forks[second].Lock(id)
		table.Eat(id)
		table.Forks[second].Unlock(id)
		table.Forks[first].Unlock(id)
	}
}

// ArbitratorStrategy acquires a seat from table.Seats (capacity N-1) before
// picking up forks, guaranteeing at least one philosopher can always acquire
// both forks.
func ArbitratorStrategy(table *DiningTable, id, eatTarget int) {
	left := table.LeftFork(id)
	right := table.RightFork(id)

	for meal := 0; meal < eatTarget; meal++ {
		table.Seats <- struct{}{}
		table.Forks[left].Lock(id)
		table.Forks[right].Lock(id)
		table.Eat(id)
		table.Forks[right].Unlock(id)
		table.Forks[left].Unlock(id)
		<-table.Seats
	}
}
