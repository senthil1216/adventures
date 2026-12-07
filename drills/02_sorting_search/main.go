// Drill 02: Sorting & Binary Search
//
// Focus: slices.SortFunc, slices.SortStableFunc, cmp.Compare, cmp.Or,
// slices.BinarySearch, and predicate binary search with sort.Search.
//
// Useful stdlib packages: cmp, math, slices, sort, strconv, strings
// Run in VS Code: Cmd+Shift+B (or `go run ./drills/02_sorting_search`)
package main

import "github.com/senthil1216/adventures/internal/drill"

// --- K1. Mixed-direction multi-key sort ---
// Return a NEW sorted slice of rows: Score descending, then Team ascending, then Name ascending.
// Do not mutate the caller's input slice.

type Row struct {
	Name  string
	Score int
	Team  string
}

func Leaderboard(rows []Row) []Row {
	panic("TODO")
}

// --- K2. Semantic version strings ---
// Sort version strings "X.Y.Z" numerically, not lexically. Return a new slice.
// Example: ["1.10.0", "1.2.0", "1.9.3"] -> ["1.2.0", "1.9.3", "1.10.0"]

func SortVersions(vs []string) []string {
	panic("TODO")
}

// --- K3. Custom comparator: largest concatenated number ---
// Arrange non-negative integers to form the largest possible concatenated number.
// Edge case: [0, 0] must return "0", not "00".
// Example: [3, 30, 34, 5, 9] -> "9534330"

func LargestNumber(nums []int) string {
	panic("TODO")
}

// --- K4. Nearest-rank percentile & binary-search rank ---
// Percentile uses nearest-rank: sortedVals[ceil(p/100 * n) - 1].
// RankOf returns what percentage of values in sortedVals are <= x (use sort.Search).
//
// vals := []float64{10, 20, 30, 40, 50}
// Percentile(vals, 90) -> 50
// RankOf(vals, 35)     -> 60.0
// RankOf(vals, 30)     -> 60.0 (<= is inclusive)

func Percentile(sortedVals []float64, p float64) float64 {
	panic("TODO")
}

func RankOf(sortedVals []float64, x float64) float64 {
	panic("TODO")
}

// --- K5. Merge overlapping intervals ---
// Given closed intervals [Start, End], merge all overlapping/touching intervals
// and return them sorted by Start ascending. Do not mutate the input slice.
// Example: [{1,3}, {8,10}, {2,6}, {10,12}] -> [{1,6}, {8,12}]

type Interval struct {
	Start int
	End   int
}

func MergeIntervals(intervals []Interval) []Interval {
	panic("TODO")
}

// --- K6. Predicate binary search (sort.Search) ---
// Versions are numbered 1..n. Once a version is bad, all later versions are also bad.
// Return the smallest version v in [1, n] where isBad(v) is true, or -1 if none are bad.
// Minimize calls to isBad (must be O(log n)).

func FirstBadVersion(n int, isBad func(v int) bool) int {
	panic("TODO")
}

func main() {
	var r drill.Runner

	r.Run("K1: Leaderboard", func(c *drill.Check) {
		in := []Row{
			{Name: "z", Score: 5, Team: "b"},
			{Name: "a", Score: 5, Team: "b"},
			{Name: "m", Score: 9, Team: "a"},
			{Name: "k", Score: 5, Team: "a"},
		}
		got := Leaderboard(in)
		want := []Row{
			{Name: "m", Score: 9, Team: "a"},
			{Name: "k", Score: 5, Team: "a"},
			{Name: "a", Score: 5, Team: "b"},
			{Name: "z", Score: 5, Team: "b"},
		}
		c.Equal(got, want)
		c.Equal(in[0].Name, "z") // input not mutated
	})

	r.Run("K2: SortVersions", func(c *drill.Check) {
		got := SortVersions([]string{"1.10.0", "1.2.0", "1.9.3"})
		c.Equal(got, []string{"1.2.0", "1.9.3", "1.10.0"})
	})

	r.Run("K3: LargestNumber", func(c *drill.Check) {
		c.Equal(LargestNumber([]int{3, 30, 34, 5, 9}), "9534330")
		c.Equal(LargestNumber([]int{0, 0}), "0")
	})

	r.Run("K4: Percentile & RankOf", func(c *drill.Check) {
		vals := []float64{10, 20, 30, 40, 50}
		c.Equal(Percentile(vals, 90), 50.0)
		c.Equal(RankOf(vals, 35), 60.0)
		c.Equal(RankOf(vals, 30), 60.0)
		c.Equal(RankOf(vals, 5), 0.0)
	})

	r.Run("K5: MergeIntervals", func(c *drill.Check) {
		got := MergeIntervals([]Interval{{1, 3}, {8, 10}, {2, 6}, {10, 12}})
		c.Equal(got, []Interval{{1, 6}, {8, 12}})
	})

	r.Run("K6: FirstBadVersion", func(c *drill.Check) {
		calls := 0
		got := FirstBadVersion(1_000_000, func(v int) bool {
			calls++
			return v >= 421987
		})
		c.Equal(got, 421987)
		c.True(calls <= 25, "expected O(log n) calls to isBad")

		none := FirstBadVersion(100, func(v int) bool { return false })
		c.Equal(none, -1)
	})

	r.Summary()
}
