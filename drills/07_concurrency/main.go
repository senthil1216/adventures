// Drill 07: Concurrency (goroutines, channels, sync, context)
//
// Focus: Go's concurrency primitives under real interview constraints:
//   - Bounded worker pool preserving input order
//   - Racing tasks with context.WithCancel (canceling losers!)
//   - Timeout handling with select without leaking goroutines
//   - Thread-safe generic cache with sync.RWMutex
//   - Fan-in channel merging with cancellation
//
// Bonus tip: test your solutions with the race detector!
//
//	go run -race ./drills/07_concurrency
//
// Useful stdlib packages: context, errors, sync, sync/atomic, time
// Run in VS Code: Cmd+Shift+B (or `go run ./drills/07_concurrency`)
package main

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

// --- C1. Bounded parallel map preserving input order ---
// Apply fn to every element of inputs using at most `workers` concurrent goroutines.
// The output slice must preserve the exact input ordering: out[i] == fn(inputs[i]).

func MapConcurrent[In, Out any](inputs []In, workers int, fn func(In) Out) []Out {
	panic("TODO")
}

// --- C2. Race multiple functions, return first success ---
// Run all fns concurrently with a derived cancellable context.
// Return the first non-error result and cancel the context so remaining fns can stop.
// If all fns fail (or fns is empty), return the zero value and a non-nil error.

func FirstSuccess[T any](ctx context.Context, fns []func(context.Context) (T, error)) (T, error) {
	panic("TODO")
}

// --- C3. Execute with timeout (no goroutine leak!) ---
// Run fn() in a goroutine and return its result if it finishes within timeout.
// Otherwise return (zero, context.DeadlineExceeded).
// Hint: use a buffered channel of size 1 so the goroutine doesn't block forever after timeout!

func FetchWithTimeout[T any](timeout time.Duration, fn func() (T, error)) (T, error) {
	panic("TODO")
}

// --- C4. Thread-safe cache with GetOrCompute ---
// SafeCache must be safe for concurrent Get, Set, and GetOrCompute calls under `go run -race`.
// GetOrCompute returns the cached value if present; otherwise calls compute(), stores the result,
// and returns it.

type SafeCache[K comparable, V any] struct {
	// add sync.RWMutex + map[K]V
}

func NewSafeCache[K comparable, V any]() *SafeCache[K, V] {
	return &SafeCache[K, V]{}
}

func (sc *SafeCache[K, V]) Get(k K) (V, bool) {
	panic("TODO")
}

func (sc *SafeCache[K, V]) Set(k K, v V) {
	panic("TODO")
}

func (sc *SafeCache[K, V]) GetOrCompute(k K, compute func() V) V {
	panic("TODO")
}

// --- C5. Fan-in merge of multiple channels ---
// Merge all input channels into a single output channel that closes once all inputs are
// drained (or ctx is canceled). Must not leak goroutines when ctx is canceled.

func FanIn[T any](ctx context.Context, chans ...<-chan T) <-chan T {
	panic("TODO")
}

func main() {
	var r drill.Runner

	r.Run("C1: MapConcurrent", func(c *drill.Check) {
		var active, maxActive atomic.Int32
		in := []int{1, 2, 3, 4, 5, 6, 7, 8}
		got := MapConcurrent(in, 3, func(x int) int {
			cur := active.Add(1)
			for {
				prev := maxActive.Load()
				if cur <= prev || maxActive.CompareAndSwap(prev, cur) {
					break
				}
			}
			time.Sleep(10 * time.Millisecond)
			active.Add(-1)
			return x * x
		})
		c.Equal(got, []int{1, 4, 9, 16, 25, 36, 49, 64})
		c.True(maxActive.Load() <= 3, "exceeded worker bound of 3")
	})

	r.Run("C2: FirstSuccess", func(c *drill.Check) {
		var canceled atomic.Bool
		fns := []func(context.Context) (string, error){
			func(ctx context.Context) (string, error) {
				return "", errors.New("boom")
			},
			func(ctx context.Context) (string, error) {
				time.Sleep(15 * time.Millisecond)
				return "winner", nil
			},
			func(ctx context.Context) (string, error) {
				select {
				case <-ctx.Done():
					canceled.Store(true)
					return "", ctx.Err()
				case <-time.After(200 * time.Millisecond):
					return "too-slow", nil
				}
			},
		}
		got, err := FirstSuccess(context.Background(), fns)
		c.Equal(err, nil)
		c.Equal(got, "winner")
		time.Sleep(20 * time.Millisecond)
		c.True(canceled.Load(), "expected slow sibling context to be canceled")
	})

	r.Run("C3: FetchWithTimeout", func(c *drill.Check) {
		v, err := FetchWithTimeout(100*time.Millisecond, func() (int, error) {
			time.Sleep(10 * time.Millisecond)
			return 42, nil
		})
		c.Equal(err, nil)
		c.Equal(v, 42)

		_, err = FetchWithTimeout(20*time.Millisecond, func() (int, error) {
			time.Sleep(150 * time.Millisecond)
			return 99, nil
		})
		c.True(errors.Is(err, context.DeadlineExceeded), "expected DeadlineExceeded")
	})

	r.Run("C4: SafeCache", func(c *drill.Check) {
		cache := NewSafeCache[string, int]()
		// Single-threaded smoke check first so unimplemented methods skip cleanly.
		cache.Set("init", 1)
		v0, ok0 := cache.Get("init")
		c.Equal(ok0, true)
		c.Equal(v0, 1)
		c.Equal(cache.GetOrCompute("computed", func() int { return 77 }), 77)

		var wg sync.WaitGroup
		for i := range 20 {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				cache.Set("k", id)
				_ = cache.GetOrCompute("computed", func() int { return 77 })
				_, _ = cache.Get("k")
			}(i)
		}
		wg.Wait()
		v, ok := cache.Get("computed")
		c.Equal(ok, true)
		c.Equal(v, 77)
	})

	r.Run("C5: FanIn", func(c *drill.Check) {
		makeCh := func(vals ...int) <-chan int {
			ch := make(chan int, len(vals))
			for _, v := range vals {
				ch <- v
			}
			close(ch)
			return ch
		}
		merged := FanIn(context.Background(), makeCh(1, 2), makeCh(3, 4, 5), makeCh(6))
		var got []int
		for v := range merged {
			got = append(got, v)
		}
		slices.Sort(got)
		c.Equal(got, []int{1, 2, 3, 4, 5, 6})
	})

	r.Summary()
}
