// Drill 01: Maps & Sets
//
// Focus: grouping with maps, sorting map keys/entries (maps are unordered in Go!),
// handling missing/optional fields, inverting maps, and set algebra with map[T]struct{}.
//
// Useful stdlib packages: cmp, maps, slices, sort
// Run in VS Code: Cmd+Shift+B (or `go run ./drills/01_maps_sets`)
package main

import "github.com/senthil1216/adventures/internal/drill"

// --- M1. Group by key, sort groups ---
// Input records have Name, Dept, Salary. Return []DeptGroup sorted by Dept ascending,
// where Names within each Dept are sorted by Salary descending, then Name ascending.
// (Remember: Go maps have no iteration order, so return a slice of groups when order matters.)

type Employee struct {
	Name   string
	Dept   string
	Salary int
}

type DeptGroup struct {
	Dept  string
	Names []string
}

func GroupByDept(employees []Employee) []DeptGroup {
	panic("TODO")
}

// --- M2. Sort map by value descending, then key ascending ---
// Return (Name, Score) pairs highest score first; ties broken by Name alphabetically.

type ScoreEntry struct {
	Name  string
	Score int
}

func Rank(scores map[string]int) []ScoreEntry {
	panic("TODO")
}

// --- M3. Sort map of structs by optional nested field ---
// Each User has Name and optional LastLogin (ISO date "YYYY-MM-DD", empty if never logged in).
// Return user IDs sorted by most recent LastLogin first; users with empty LastLogin go last,
// sorted by Name ascending. Break equal-date ties by Name ascending.

type User struct {
	Name      string
	LastLogin string // "YYYY-MM-DD" or ""
}

func ByLatest(users map[string]User) []string {
	panic("TODO")
}

// --- M4. Invert a map with collisions ---
// Map each value back to the sorted slice of keys that had it.

func Invert(m map[string]string) map[string][]string {
	panic("TODO")
}

// --- M5. Top-N per group ---
// Return map[category][]productName with up to n top products per category,
// ordered by Rating descending, then Product ascending on ties.

type Product struct {
	Category string
	Name     string
	Rating   float64
}

func TopPerCategory(items []Product, n int) map[string][]string {
	panic("TODO")
}

// --- S1. Two-way set diff ---
// Return Added, Removed, and Kept slices, each sorted ascending.
// Inputs may contain duplicates; treat each name as present or absent.
// Return non-nil empty slices []string{} when a bucket is empty.

type DiffResult struct {
	Added   []string
	Removed []string
	Kept    []string
}

func Diff(before, after []string) DiffResult {
	panic("TODO")
}

// --- S2. First repeated element ---
// Return the first value whose second occurrence comes earliest, and true.
// Return (0, false) if all elements are unique. Must run in one pass.

func FirstRepeat(xs []int) (int, bool) {
	panic("TODO")
}

// --- S3. Dedupe preserving order ---
// Remove duplicates keeping each element's first occurrence position.

func UniqueInOrder[T comparable](xs []T) []T {
	panic("TODO")
}

// --- S4. Shared across all groups ---
// Return sorted items that appear in every group. Empty input returns []string{}.

func CommonToAll(groups [][]string) []string {
	panic("TODO")
}

func main() {
	var r drill.Runner

	r.Run("M1: GroupByDept", func(c *drill.Check) {
		got := GroupByDept([]Employee{
			{Name: "ann", Dept: "eng", Salary: 120},
			{Name: "bob", Dept: "ops", Salary: 90},
			{Name: "cy", Dept: "eng", Salary: 120},
			{Name: "di", Dept: "eng", Salary: 130},
		})
		want := []DeptGroup{
			{Dept: "eng", Names: []string{"di", "ann", "cy"}},
			{Dept: "ops", Names: []string{"bob"}},
		}
		c.Equal(got, want)
	})

	r.Run("M2: Rank", func(c *drill.Check) {
		got := Rank(map[string]int{"bo": 7, "al": 9, "cy": 7, "di": 9})
		want := []ScoreEntry{
			{Name: "al", Score: 9},
			{Name: "di", Score: 9},
			{Name: "bo", Score: 7},
			{Name: "cy", Score: 7},
		}
		c.Equal(got, want)
	})

	r.Run("M3: ByLatest", func(c *drill.Check) {
		got := ByLatest(map[string]User{
			"u1": {Name: "Zed", LastLogin: "2026-03-01"},
			"u2": {Name: "Amy"},
			"u3": {Name: "Bo", LastLogin: "2026-05-09"},
			"u4": {Name: "Al"},
		})
		c.Equal(got, []string{"u3", "u1", "u4", "u2"})
	})

	r.Run("M4: Invert", func(c *drill.Check) {
		got := Invert(map[string]string{"a": "x", "b": "y", "c": "x"})
		c.Equal(got, map[string][]string{"x": {"a", "c"}, "y": {"b"}})
	})

	r.Run("M5: TopPerCategory", func(c *drill.Check) {
		got := TopPerCategory([]Product{
			{Category: "fruit", Name: "apple", Rating: 4.5},
			{Category: "fruit", Name: "kiwi", Rating: 4.9},
			{Category: "fruit", Name: "fig", Rating: 4.5},
			{Category: "veg", Name: "kale", Rating: 3.0},
		}, 2)
		c.Equal(got, map[string][]string{
			"fruit": {"kiwi", "apple"},
			"veg":   {"kale"},
		})
	})

	r.Run("S1: Diff", func(c *drill.Check) {
		got := Diff([]string{"a", "b", "b", "c"}, []string{"b", "c", "d"})
		c.Equal(got, DiffResult{
			Added:   []string{"d"},
			Removed: []string{"a"},
			Kept:    []string{"b", "c"},
		})
	})

	r.Run("S2: FirstRepeat", func(c *drill.Check) {
		v, ok := FirstRepeat([]int{3, 1, 4, 1, 5, 3})
		c.Equal(ok, true)
		c.Equal(v, 1)

		_, ok = FirstRepeat([]int{1, 2, 3})
		c.Equal(ok, false)
	})

	r.Run("S3: UniqueInOrder", func(c *drill.Check) {
		c.Equal(UniqueInOrder([]int{4, 2, 4, 3, 2, 1}), []int{4, 2, 3, 1})
		c.Equal(UniqueInOrder([]string{"b", "a", "b", "c"}), []string{"b", "a", "c"})
	})

	r.Run("S4: CommonToAll", func(c *drill.Check) {
		got := CommonToAll([][]string{{"a", "b", "c"}, {"b", "c", "d"}, {"c", "b"}})
		c.Equal(got, []string{"b", "c"})
		c.Equal(CommonToAll(nil), []string{})
	})

	r.Summary()
}
