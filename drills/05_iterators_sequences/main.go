// Drill 05: Iterators & Sequences (iter.Seq, iter.Pull)
//
// Focus: Go's lazy iterator protocol (iter.Seq, iter.Pull), writing push/pull iterators
// that work on infinite streams without materializing everything into a slice, plus
// classic itertools-style transforms (RLE, adjacent pairs, running sums, lazy flatten).
//
// Useful stdlib packages: iter, slices
// Run in VS Code: Cmd+Shift+B (or `go run ./drills/05_iterators_sequences`)
package main

import (
	"iter"
	"slices"

	"github.com/senthil1216/adventures/internal/drill"
)

// --- I1. Chunk a lazy sequence ---
// Yield slices of up to size items; the last chunk may be shorter.
// Must work on an INFINITE sequence (do not collect seq into a slice!).
// Remember: check the return value of yield(chunk) and stop early when it returns false.

func Chunked[T any](seq iter.Seq[T], size int) iter.Seq[[]T] {
	panic("TODO")
}

// --- I2. Peekable iterator (iter.Pull) ---
// Build a generic Peekable wrapper over an iter.Seq[T] using iter.Pull.
// - Peek() returns (nextItem, true) without consuming it; repeated Peek() returns the same item.
// - Next() consumes and returns (nextItem, true), or (zero, false) when exhausted.
// - Close() releases the underlying iter.Pull resources (always call defer p.Close()!).

type Peekable[T any] struct {
	// add pull next/stop functions + buffered peek state
}

func NewPeekable[T any](seq iter.Seq[T]) *Peekable[T] {
	panic("TODO")
}

func (p *Peekable[T]) Peek() (T, bool) {
	panic("TODO")
}

func (p *Peekable[T]) Next() (T, bool) {
	panic("TODO")
}

func (p *Peekable[T]) Close() {
	panic("TODO")
}

// --- I3. Lazily merge two sorted iterators ---
// Both a and b are sorted ascending and may be INFINITE.
// Yield the merged sequence lazily using iter.Pull (remember defer stopA() / defer stopB()!).

func MergeTwo(a, b iter.Seq[int]) iter.Seq[int] {
	panic("TODO")
}

// --- I4. Run-length encoding (runes) ---
// Group consecutive identical runes into {Char, Count} pairs.
// Example: RLE("aaabccdddd") -> [{'a',3}, {'b',1}, {'c',2}, {'d',4}]
// Must handle empty string ("") -> []Run{} and multi-byte UTF-8 runes.

type Run struct {
	Char  rune
	Count int
}

func RLE(s string) []Run {
	panic("TODO")
}

// --- I5. Consecutive gaps & first overdraft ---
// Gaps returns adjacent [2]int{earlier, later} pairs whose difference (later - earlier) > threshold.
// FirstOverdraft returns the index of the first transaction after which the running balance
// (starting at start) goes strictly negative (< 0), or -1 if it never goes negative.

func Gaps(ts []int, threshold int) [][2]int {
	panic("TODO")
}

func FirstOverdraft(txns []int, start int) int {
	panic("TODO")
}

// --- I6. Flatten one level lazily, take first n ---
// Batches arrive lazily (possibly infinite iter.Seq[[]int]).
// Return the first n individual items without reading beyond what's needed.

func FirstNFromBatches(batches iter.Seq[[]int], n int) []int {
	panic("TODO")
}

// helper for tests: infinite arithmetic sequence start, start+step, start+2*step, ...
func countFrom(start, step int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for v := start; ; v += step {
			if !yield(v) {
				return
			}
		}
	}
}

func take[T any](seq iter.Seq[T], n int) []T {
	out := make([]T, 0, n)
	for v := range seq {
		if len(out) >= n {
			break
		}
		out = append(out, v)
		if len(out) == n {
			break
		}
	}
	return out
}

func main() {
	var r drill.Runner

	r.Run("I1: Chunked (finite & infinite)", func(c *drill.Check) {
		got := slices.Collect(Chunked(slices.Values([]int{0, 1, 2, 3, 4, 5, 6}), 3))
		c.Equal(got, [][]int{{0, 1, 2}, {3, 4, 5}, {6}})

		// Infinite input: must not hang!
		inf := take(Chunked(countFrom(0, 1), 2), 3)
		c.Equal(inf, [][]int{{0, 1}, {2, 3}, {4, 5}})
	})

	r.Run("I2: Peekable", func(c *drill.Check) {
		p := NewPeekable(slices.Values([]int{1, 2, 3}))
		defer p.Close()

		v, ok := p.Peek()
		c.Equal(ok, true)
		c.Equal(v, 1)

		v, ok = p.Peek() // repeated peek does not consume
		c.Equal(ok, true)
		c.Equal(v, 1)

		v, ok = p.Next()
		c.Equal(ok, true)
		c.Equal(v, 1)

		v, ok = p.Peek()
		c.Equal(ok, true)
		c.Equal(v, 2)

		var rest []int
		for {
			x, has := p.Next()
			if !has {
				break
			}
			rest = append(rest, x)
		}
		c.Equal(rest, []int{2, 3})

		_, ok = p.Peek()
		c.Equal(ok, false)
	})

	r.Run("I3: MergeTwo (infinite)", func(c *drill.Check) {
		evens := countFrom(0, 2)
		odds := countFrom(1, 2)
		c.Equal(take(MergeTwo(evens, odds), 6), []int{0, 1, 2, 3, 4, 5})

		finite := slices.Collect(MergeTwo(slices.Values([]int{1, 4, 7}), slices.Values([]int{2, 3})))
		c.Equal(finite, []int{1, 2, 3, 4, 7})
	})

	r.Run("I4: RLE", func(c *drill.Check) {
		c.Equal(RLE("aaabccdddd"), []Run{{'a', 3}, {'b', 1}, {'c', 2}, {'d', 4}})
		c.Equal(RLE(""), []Run{})
		c.Equal(RLE("🔥🔥go"), []Run{{'🔥', 2}, {'g', 1}, {'o', 1}})
	})

	r.Run("I5: Gaps & FirstOverdraft", func(c *drill.Check) {
		c.Equal(Gaps([]int{0, 10, 12, 40, 41, 100}, 20), [][2]int{{12, 40}, {41, 100}})
		c.Equal(FirstOverdraft([]int{5, -3, -4, 10}, 0), 2)
		c.Equal(FirstOverdraft([]int{1, 2, 3}, 0), -1)
	})

	r.Run("I6: FirstNFromBatches (infinite)", func(c *drill.Check) {
		batches := func(yield func([]int) bool) {
			for i := 0; ; i += 2 {
				if !yield([]int{i, i + 1}) {
					return
				}
			}
		}
		c.Equal(FirstNFromBatches(batches, 5), []int{0, 1, 2, 3, 4})
	})

	r.Summary()
}
