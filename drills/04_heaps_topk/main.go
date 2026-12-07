// Drill 04: Heaps & Top-K (container/heap)
//
// Focus: implementing heap.Interface cleanly in Go (min-heap, max-heap, bounded top-k heap,
// k-way merge, tie-breaking by insertion sequence). Go has no heapq.nlargest — knowing how
// to write a tiny heap type quickly is essential in Go interviews!
//
// Useful stdlib packages: cmp, container/heap, slices
// Run in VS Code: Cmd+Shift+B (or `go run ./drills/04_heaps_topk`)
package main

import "github.com/senthil1216/adventures/internal/drill"

// --- H1. Running median (two heaps) ---
// Add must be O(log n); Get must be O(1).
// Example: Add(5), Add(1), Add(3) -> Get() == 3.0; Add(4) -> Get() == 3.5

type Median struct {
	// add max-heap (lower half) and min-heap (upper half)
}

func NewMedian() *Median {
	return &Median{}
}

func (m *Median) Add(x int) {
	panic("TODO")
}

func (m *Median) Get() float64 {
	panic("TODO")
}

// --- H2. Merge k sorted slices ---
// Return one sorted slice using a min-heap (O(N log k)). Do not concatenate-and-sort.
// Example: MergeSorted([[1,4,9], [2,3], [], [5]]) -> [1, 2, 3, 4, 5, 9]

func MergeSorted(lists [][]int) []int {
	panic("TODO")
}

// --- H3. Task scheduler with priority + FIFO tie-breaker ---
// Next returns the task with the lowest Priority number; among equal priorities,
// return the one added first. Returns (Task{}, false) when empty.

type Task struct {
	ID string
}

type Scheduler struct {
	// add heap + monotonic sequence counter
}

func NewScheduler() *Scheduler {
	return &Scheduler{}
}

func (s *Scheduler) Add(priority int, task Task) {
	panic("TODO")
}

func (s *Scheduler) Next() (Task, bool) {
	panic("TODO")
}

// --- H4. Meeting rooms needed ---
// Each Meeting is [Start, End) (end exclusive). Return the minimum number of rooms
// so no two overlapping meetings share a room.
// Examples:
//   MinRooms([{0,30}, {5,10}, {15,20}]) -> 2
//   MinRooms([{0,10}, {10,20}])         -> 1

type Meeting struct {
	Start, End int
}

func MinRooms(meetings []Meeting) int {
	panic("TODO")
}

// --- H5. Top-K words by frequency, alphabetical ties ---
// Return the k most frequent words, highest frequency first, alphabetically smaller first on ties.
// Bonus challenge: use a bounded min-heap of size k instead of sorting all unique words.
// Example: TopKWords(["b","a","c","a","b","d"], 2) -> ["a", "b"]

func TopKWords(words []string, k int) []string {
	panic("TODO")
}

// --- H6. Best-value picks under a budget ---
// Among items with Price <= budget, return the k highest-rated item names:
// Rating descending, Price ascending on ties, Name ascending on exact ties.
// Example: BestUnderBudget([("a",50,4.5), ("b",30,4.5), ("c",99,5.0), ("d",10,3.0)], 60, 2)
// -> ["b", "a"]

type Item struct {
	Name   string
	Price  int
	Rating float64
}

func BestUnderBudget(items []Item, budget, k int) []string {
	panic("TODO")
}

func main() {
	var r drill.Runner

	r.Run("H1: Median", func(c *drill.Check) {
		m := NewMedian()
		m.Add(5)
		m.Add(1)
		m.Add(3)
		c.Equal(m.Get(), 3.0)
		m.Add(4)
		c.Equal(m.Get(), 3.5)
	})

	r.Run("H2: MergeSorted", func(c *drill.Check) {
		got := MergeSorted([][]int{{1, 4, 9}, {2, 3}, {}, {5}})
		c.Equal(got, []int{1, 2, 3, 4, 5, 9})
	})

	r.Run("H3: Scheduler", func(c *drill.Check) {
		s := NewScheduler()
		s.Add(2, Task{ID: "x"})
		s.Add(1, Task{ID: "y"})
		s.Add(1, Task{ID: "z"})

		t1, ok1 := s.Next()
		c.Equal(ok1, true)
		c.Equal(t1.ID, "y")

		t2, ok2 := s.Next()
		c.Equal(ok2, true)
		c.Equal(t2.ID, "z")

		t3, ok3 := s.Next()
		c.Equal(ok3, true)
		c.Equal(t3.ID, "x")

		_, ok4 := s.Next()
		c.Equal(ok4, false)
	})

	r.Run("H4: MinRooms", func(c *drill.Check) {
		c.Equal(MinRooms([]Meeting{{0, 30}, {5, 10}, {15, 20}}), 2)
		c.Equal(MinRooms([]Meeting{{0, 10}, {10, 20}}), 1)
		c.Equal(MinRooms(nil), 0)
	})

	r.Run("H5: TopKWords", func(c *drill.Check) {
		c.Equal(TopKWords([]string{"b", "a", "c", "a", "b", "d"}, 2), []string{"a", "b"})
	})

	r.Run("H6: BestUnderBudget", func(c *drill.Check) {
		items := []Item{
			{Name: "a", Price: 50, Rating: 4.5},
			{Name: "b", Price: 30, Rating: 4.5},
			{Name: "c", Price: 99, Rating: 5.0},
			{Name: "d", Price: 10, Rating: 3.0},
		}
		c.Equal(BestUnderBudget(items, 60, 2), []string{"b", "a"})
	})

	r.Summary()
}
