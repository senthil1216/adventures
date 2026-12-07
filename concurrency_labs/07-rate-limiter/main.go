package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

func main() {
	r := &drill.Runner{}

	r.Run("TokenBucket burst, rejection, and lazy refill", func(c *drill.Check) {
		const (
			rate     = 50.0
			capacity = 5.0
		)
		tb := NewTokenBucket(rate, capacity)

		// Bucket starts full: immediate burst up to capacity must succeed.
		for i := 0; i < int(capacity); i++ {
			c.True(tb.Allow(1), fmt.Sprintf("expected burst token %d/%d to be allowed", i+1, int(capacity)))
		}
		// Bucket is now empty: immediate follow-up must be rejected.
		c.True(!tb.Allow(1), "expected Allow(1) to return false immediately after burst exhaustion")
		// Request exceeding total capacity must always fail.
		c.True(!tb.Allow(capacity+1), "expected Allow(capacity+1) to return false")

		// Wait long enough for lazy refill to replenish at least 1 token (~20ms per token at 50/s).
		time.Sleep(60 * time.Millisecond)
		c.True(tb.Allow(1), "expected Allow(1) to succeed after lazy refill")
	})

	r.Run("TokenBucket concurrent Wait enforces rate bound", func(c *drill.Check) {
		// Synchronous probe so unimplemented Wait panics on main goroutine -> SKIP (TODO).
		probe := NewTokenBucket(100, 1)
		if err := probe.Wait(context.Background(), 1); err != nil {
			c.True(false, fmt.Sprintf("probe Wait returned unexpected error: %v", err))
			return
		}

		const (
			rate     = 100.0
			capacity = 5.0
			window   = 200 * time.Millisecond
			workers  = 16
		)
		tb := NewTokenBucket(rate, capacity)
		ctx, cancel := context.WithTimeout(context.Background(), window)
		defer cancel()

		var granted atomic.Int64
		var unexpectedErr atomic.Int64
		var wg sync.WaitGroup
		start := time.Now()

		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					err := tb.Wait(ctx, 1)
					if err != nil {
						if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
							unexpectedErr.Add(1)
						}
						return
					}
					granted.Add(1)
				}
			}()
		}

		wg.Wait()
		elapsed := time.Since(start)

		got := granted.Load()
		// Theoretical max over elapsed time is capacity + rate*elapsed (+2 tolerance for timer/rounding).
		maxExpected := int64(math.Ceil(capacity+rate*elapsed.Seconds())) + 2
		// Expect at least the initial burst plus meaningful refills during the 200ms window.
		minExpected := int64(capacity) + 5

		c.Equal(unexpectedErr.Load(), int64(0))
		c.True(got <= maxExpected, fmt.Sprintf("granted %d tokens in %v, exceeded bound %d", got, elapsed, maxExpected))
		c.True(got >= minExpected, fmt.Sprintf("granted only %d tokens in %v, expected at least %d (did refill stall?)", got, elapsed, minExpected))
	})

	r.Run("TokenBucket Wait respects context cancellation", func(c *drill.Check) {
		// Slow refill: 1 token/sec, capacity 1. Drain immediately.
		tb := NewTokenBucket(1, 1)
		c.True(tb.Allow(1), "expected initial token to be allowed")

		// Waiting for the next token would take ~1s; cancel after 30ms.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()

		start := time.Now()
		err := tb.Wait(ctx, 1)
		elapsed := time.Since(start)

		c.True(errors.Is(err, context.DeadlineExceeded), fmt.Sprintf("expected DeadlineExceeded, got %v", err))
		c.True(elapsed < 250*time.Millisecond, fmt.Sprintf("Wait took %v after 30ms deadline (did not unblock promptly)", elapsed))

		// Already-canceled context should fail immediately even when tokens exist.
		full := NewTokenBucket(10, 5)
		canceledCtx, cancelNow := context.WithCancel(context.Background())
		cancelNow()
		err = full.Wait(canceledCtx, 1)
		c.True(errors.Is(err, context.Canceled), fmt.Sprintf("expected context.Canceled on pre-canceled ctx, got %v", err))
	})

	r.Run("ConcurrencyLimiter caps peak occupancy with real concurrency", func(c *drill.Check) {
		// Synchronous probe so unimplemented methods panic on main goroutine -> SKIP (TODO).
		probe := NewConcurrencyLimiter(1)
		if err := probe.Acquire(context.Background()); err != nil {
			c.True(false, fmt.Sprintf("probe Acquire failed: %v", err))
			return
		}
		_ = probe.TryAcquire()
		probe.Release()

		const (
			maxConcurrent = 5
			workers       = 40
		)
		lim := NewConcurrencyLimiter(maxConcurrent)

		var active atomic.Int64
		var peak atomic.Int64
		var acquireErrs atomic.Int64
		var wg sync.WaitGroup

		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := lim.Acquire(context.Background()); err != nil {
					acquireErrs.Add(1)
					return
				}
				defer lim.Release()

				cur := active.Add(1)
				for {
					prev := peak.Load()
					if cur <= prev || peak.CompareAndSwap(prev, cur) {
						break
					}
				}

				time.Sleep(10 * time.Millisecond)
				active.Add(-1)
			}()
		}

		wg.Wait()

		c.Equal(acquireErrs.Load(), int64(0))
		c.Equal(active.Load(), int64(0))
		c.True(peak.Load() <= maxConcurrent, fmt.Sprintf("peak occupancy %d exceeded limit %d", peak.Load(), maxConcurrent))
		c.True(peak.Load() > 1, fmt.Sprintf("peak occupancy was %d; expected > 1 to prove real concurrency", peak.Load()))
	})

	r.Run("ConcurrencyLimiter TryAcquire saturation and context cancellation", func(c *drill.Check) {
		const maxSlots = 3
		lim := NewConcurrencyLimiter(maxSlots)

		// Fill all slots via TryAcquire.
		for i := 0; i < maxSlots; i++ {
			c.True(lim.TryAcquire(), fmt.Sprintf("expected TryAcquire %d/%d to succeed", i+1, maxSlots))
		}
		// Saturated: TryAcquire must fail immediately.
		c.True(!lim.TryAcquire(), "expected TryAcquire to return false when saturated")

		// Blocking Acquire must respect context cancellation when saturated.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()

		start := time.Now()
		err := lim.Acquire(ctx)
		elapsed := time.Since(start)

		c.True(errors.Is(err, context.DeadlineExceeded), fmt.Sprintf("expected DeadlineExceeded, got %v", err))
		c.True(elapsed < 250*time.Millisecond, fmt.Sprintf("Acquire took %v after 30ms deadline", elapsed))

		// Release one slot and verify TryAcquire succeeds again.
		lim.Release()
		c.True(lim.TryAcquire(), "expected TryAcquire to succeed after Release")

		// Clean up all held slots.
		for i := 0; i < maxSlots; i++ {
			lim.Release()
		}
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
