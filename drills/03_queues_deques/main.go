// Drill 03: Queues, Monotonic Deques & Ring Buffers
//
// Focus: Go has no built-in collections.deque — learn clean O(1) queue/deque/ring patterns
// using slices (watching out for backing-array retention on reslice!), circular buffers, and BFS.
//
// Useful stdlib packages: slices (and custom ring/deque helpers)
// Run in VS Code: Cmd+Shift+B (or `go run ./drills/03_queues_deques`)
package main

import "github.com/senthil1216/adventures/internal/drill"

// --- Q1. Sliding-window maximum ---
// Return the max of every contiguous window of size k in O(n) time using a monotonic deque.
// Example: WindowMax([1, 3, -1, -3, 5, 3, 6, 7], 3) -> [3, 3, 5, 5, 6, 7]

func WindowMax(nums []int, k int) []int {
	panic("TODO")
}

// --- Q2. Longest subarray with bounded difference ---
// Return the length of the longest contiguous subarray where max(sub) - min(sub) <= limit.
// Must run in O(n) time using two monotonic deques (max deque + min deque).
// Examples:
//   LongestBoundedSubarray([8, 2, 4, 7], 4)         -> 2
//   LongestBoundedSubarray([10, 1, 2, 4, 7, 2], 5)  -> 4

func LongestBoundedSubarray(nums []int, limit int) int {
	panic("TODO")
}

// --- Q3. Recent-request counter (sliding time window) ---
// Hit records a request at tsMs (non-decreasing) and returns how many requests
// fall within (tsMs - windowMs, tsMs].
// Memory must stay proportional to active requests in the window (avoid leaking old backing arrays!).

type RateWindow struct {
	windowMs int
	// add fields
}

func NewRateWindow(windowMs int) *RateWindow {
	return &RateWindow{windowMs: windowMs}
}

func (w *RateWindow) Hit(tsMs int) int {
	panic("TODO")
}

// --- Q4. BFS shortest path on a grid ---
// Grid rows contain '.' (open) and '#' (wall). 4-directional moves.
// Return fewest steps from start to goal, or -1 if unreachable.
// Watch out: mark visited on ENQUEUE (not on pop), and return immediately when goal is reached!

type Point struct {
	R, C int
}

func ShortestPath(grid []string, start, goal Point) int {
	panic("TODO")
}

// --- Q5. Round-robin merge ---
// Interleave elements from each slice in turn, skipping exhausted ones.
// Example: RoundRobin([["A","B","C"], ["D"], ["E","F"]]) -> ["A","D","E","B","F","C"]

func RoundRobin[T any](lists [][]T) []T {
	panic("TODO")
}

// --- Q6. Last-N log buffer (ring buffer) ---
// Write must be O(1) and total memory must never exceed n lines.
// Tail(k) returns the most recent k lines (fewer if fewer exist), oldest first.
// Edge case: Tail(0) and Tail(-1) must return an empty slice []string{}.

type TailBuffer struct {
	capacity int
	// add ring buffer fields
}

func NewTailBuffer(n int) *TailBuffer {
	return &TailBuffer{capacity: n}
}

func (b *TailBuffer) Write(line string) {
	panic("TODO")
}

func (b *TailBuffer) Tail(k int) []string {
	panic("TODO")
}

func main() {
	var r drill.Runner

	r.Run("Q1: WindowMax", func(c *drill.Check) {
		c.Equal(WindowMax([]int{1, 3, -1, -3, 5, 3, 6, 7}, 3), []int{3, 3, 5, 5, 6, 7})
	})

	r.Run("Q2: LongestBoundedSubarray", func(c *drill.Check) {
		c.Equal(LongestBoundedSubarray([]int{8, 2, 4, 7}, 4), 2)
		c.Equal(LongestBoundedSubarray([]int{10, 1, 2, 4, 7, 2}, 5), 4)
	})

	r.Run("Q3: RateWindow", func(c *drill.Check) {
		w := NewRateWindow(3000)
		c.Equal(w.Hit(1), 1)
		c.Equal(w.Hit(100), 2)
		c.Equal(w.Hit(3001), 3)
		c.Equal(w.Hit(3002), 3) // ts=1 aged out
	})

	r.Run("Q4: ShortestPath", func(c *drill.Check) {
		grid := []string{
			"..#",
			".#.",
			"...",
		}
		c.Equal(ShortestPath(grid, Point{0, 0}, Point{2, 2}), 4)
		c.Equal(ShortestPath(grid, Point{0, 0}, Point{0, 0}), 0)

		blocked := []string{
			".#.",
			"###",
			"...",
		}
		c.Equal(ShortestPath(blocked, Point{0, 0}, Point{2, 2}), -1)
	})

	r.Run("Q5: RoundRobin", func(c *drill.Check) {
		got := RoundRobin([][]string{{"A", "B", "C"}, {"D"}, {"E", "F"}})
		c.Equal(got, []string{"A", "D", "E", "B", "F", "C"})
	})

	r.Run("Q6: TailBuffer", func(c *drill.Check) {
		b := NewTailBuffer(3)
		for _, s := range []string{"a", "b", "c", "d", "e"} {
			b.Write(s)
		}
		c.Equal(b.Tail(2), []string{"d", "e"})
		c.Equal(b.Tail(9), []string{"c", "d", "e"})
		c.Equal(b.Tail(0), []string{})
	})

	r.Summary()
}
