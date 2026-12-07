package main

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

func main() {
	r := &drill.Runner{}

	r.Run("Fresh cache hit avoids calling loader again", func(c *drill.Check) {
		cache := NewSingleFlightCache[string, int](5 * time.Second)
		var loads atomic.Int64

		loader := func() (int, error) {
			loads.Add(1)
			return 42, nil
		}

		v1, err1 := cache.Get("answer", loader)
		v2, err2 := cache.Get("answer", loader)

		c.Equal(err1, nil)
		c.Equal(err2, nil)
		c.Equal(v1, 42)
		c.Equal(v2, 42)
		c.Equal(loads.Load(), int64(1))
	})

	r.Run("Thundering herd: 100 goroutines coalesce into 1 loader call", func(c *drill.Check) {
		// Synchronous probe so unimplemented Get panics on main goroutine -> SKIP (TODO).
		probe := NewSingleFlightCache[string, string](time.Second)
		if _, err := probe.Get("probe", func() (string, error) { return "ok", nil }); err != nil {
			c.True(false, fmt.Sprintf("probe Get failed: %v", err))
			return
		}

		const goroutines = 100
		cache := NewSingleFlightCache[string, string](time.Second)

		var loads atomic.Int64
		loader := func() (string, error) {
			loads.Add(1)
			time.Sleep(30 * time.Millisecond)
			return "hot-value", nil
		}

		results := make([]string, goroutines)
		errs := make([]error, goroutines)

		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				results[idx], errs[idx] = cache.Get("hot-key", loader)
			}(i)
		}

		close(start)
		wg.Wait()

		c.Equal(loads.Load(), int64(1))
		for i := 0; i < goroutines; i++ {
			if errs[i] != nil {
				c.True(false, fmt.Sprintf("goroutine %d got unexpected error: %v", i, errs[i]))
				break
			}
			if results[i] != "hot-value" {
				c.True(false, fmt.Sprintf("goroutine %d got %q, want %q", i, results[i], "hot-value"))
				break
			}
		}
	})

	r.Run("Distinct keys load concurrently without holding cache lock", func(c *drill.Check) {
		// Synchronous probe before spawning goroutines.
		probe := NewSingleFlightCache[int, int](time.Second)
		if _, err := probe.Get(0, func() (int, error) { return 0, nil }); err != nil {
			c.True(false, fmt.Sprintf("probe Get failed: %v", err))
			return
		}

		const keys = 10
		cache := NewSingleFlightCache[int, int](time.Second)

		results := make([]int, keys)
		errs := make([]error, keys)

		var wg sync.WaitGroup
		start := time.Now()
		for k := 0; k < keys; k++ {
			wg.Add(1)
			go func(key int) {
				defer wg.Done()
				results[key], errs[key] = cache.Get(key, func() (int, error) {
					time.Sleep(40 * time.Millisecond)
					return key * 10, nil
				})
			}(k)
		}
		wg.Wait()
		elapsed := time.Since(start)

		for k := 0; k < keys; k++ {
			c.Equal(errs[k], nil)
			c.Equal(results[k], k*10)
		}
		// Serialized loading would take >= 400ms (10 * 40ms).
		c.True(elapsed < 200*time.Millisecond, fmt.Sprintf("10 distinct 40ms loads took %v (expected < 200ms; lock held during loader?)", elapsed))
	})

	r.Run("TTL expiry triggers exactly one reload across concurrent callers", func(c *drill.Check) {
		const ttl = 50 * time.Millisecond
		cache := NewSingleFlightCache[string, int](ttl)

		var loads atomic.Int64
		v1, err := cache.Get("item", func() (int, error) {
			return int(loads.Add(1)), nil
		})
		c.Equal(err, nil)
		c.Equal(v1, 1)

		// Still fresh: should not reload.
		v1Again, err := cache.Get("item", func() (int, error) {
			return int(loads.Add(1)), nil
		})
		c.Equal(err, nil)
		c.Equal(v1Again, 1)
		c.Equal(loads.Load(), int64(1))

		// Wait past TTL expiration.
		time.Sleep(ttl + 25*time.Millisecond)

		const waiters = 20
		vals := make([]int, waiters)
		errs := make([]error, waiters)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < waiters; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				vals[idx], errs[idx] = cache.Get("item", func() (int, error) {
					time.Sleep(20 * time.Millisecond)
					return int(loads.Add(1)), nil
				})
			}(i)
		}
		close(start)
		wg.Wait()

		c.Equal(loads.Load(), int64(2))
		for i := 0; i < waiters; i++ {
			if errs[i] != nil || vals[i] != 2 {
				c.True(false, fmt.Sprintf("waiter %d got (%d, %v), want (2, nil)", i, vals[i], errs[i]))
				break
			}
		}
	})

	r.Run("Error propagates to all waiters and is not cached", func(c *drill.Check) {
		// Synchronous probe before spawning goroutines.
		probe := NewSingleFlightCache[string, string](time.Second)
		if _, err := probe.Get("probe", func() (string, error) { return "ok", nil }); err != nil {
			c.True(false, fmt.Sprintf("probe Get failed: %v", err))
			return
		}

		const waiters = 30
		cache := NewSingleFlightCache[string, string](time.Second)
		wantErr := errors.New("upstream unavailable")

		var failLoads atomic.Int64
		failingLoader := func() (string, error) {
			failLoads.Add(1)
			time.Sleep(25 * time.Millisecond)
			return "", wantErr
		}

		errs := make([]error, waiters)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < waiters; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				_, errs[idx] = cache.Get("flaky", failingLoader)
			}(i)
		}
		close(start)
		wg.Wait()

		c.Equal(failLoads.Load(), int64(1))
		for i := 0; i < waiters; i++ {
			if !errors.Is(errs[i], wantErr) {
				c.True(false, fmt.Sprintf("waiter %d got err=%v, want %v", i, errs[i], wantErr))
				break
			}
		}

		// Subsequent call with a healthy loader must retry and succeed (no negative caching).
		val, err := cache.Get("flaky", func() (string, error) {
			return "recovered", nil
		})
		c.Equal(err, nil)
		c.Equal(val, "recovered")
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
