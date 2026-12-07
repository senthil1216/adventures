//go:build solution

package main

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"
)

// TokenBucket enforces an average rate (ratePerSec) while permitting short
// bursts up to capacity tokens. Refill is computed lazily on each Allow/Wait
// call using Go's monotonic clock (time.Now / time.Since) — no background
// ticker goroutine is required.
type TokenBucket struct {
	mu         sync.Mutex
	rate       float64
	capacity   float64
	tokens     float64
	lastRefill time.Time
}

// NewTokenBucket creates a TokenBucket that starts full at capacity tokens and
// refills at ratePerSec tokens per second.
func NewTokenBucket(ratePerSec float64, capacity float64) *TokenBucket {
	if ratePerSec <= 0 || capacity <= 0 {
		panic("TokenBucket requires positive ratePerSec and capacity")
	}
	return &TokenBucket{
		rate:       ratePerSec,
		capacity:   capacity,
		tokens:     capacity,
		lastRefill: time.Now(),
	}
}

func (tb *TokenBucket) refillLocked(now time.Time) {
	elapsed := now.Sub(tb.lastRefill).Seconds()
	if elapsed <= 0 {
		return
	}
	tb.tokens = min(tb.capacity, tb.tokens+elapsed*tb.rate)
	tb.lastRefill = now
}

// Allow lazily refills the bucket and consumes n tokens if available.
func (tb *TokenBucket) Allow(n float64) bool {
	if n <= 0 {
		return true
	}
	if n > tb.capacity {
		return false
	}

	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refillLocked(time.Now())
	if tb.tokens < n {
		return false
	}
	tb.tokens -= n
	return true
}

// Wait blocks until n tokens are available or ctx is canceled, releasing the
// mutex while sleeping so other goroutines are never blocked behind a sleeper.
func (tb *TokenBucket) Wait(ctx context.Context, n float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if n <= 0 {
		return nil
	}
	if n > tb.capacity {
		return fmt.Errorf("requested tokens %v exceeds bucket capacity %v", n, tb.capacity)
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		tb.mu.Lock()
		tb.refillLocked(time.Now())
		if tb.tokens >= n {
			tb.tokens -= n
			tb.mu.Unlock()
			return nil
		}
		deficit := n - tb.tokens
		waitDur := time.Duration(math.Ceil((deficit / tb.rate) * float64(time.Second)))
		if waitDur <= 0 {
			waitDur = time.Microsecond
		}
		tb.mu.Unlock()

		timer := time.NewTimer(waitDur)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// ConcurrencyLimiter bounds the number of operations executing at the same
// time using Go's idiomatic buffered-channel semaphore (chan struct{}).
type ConcurrencyLimiter struct {
	sem chan struct{}
}

// NewConcurrencyLimiter creates a semaphore allowing at most maxConcurrent
// simultaneous holders.
func NewConcurrencyLimiter(maxConcurrent int) *ConcurrencyLimiter {
	if maxConcurrent <= 0 {
		panic("ConcurrencyLimiter requires positive maxConcurrent")
	}
	return &ConcurrencyLimiter{
		sem: make(chan struct{}, maxConcurrent),
	}
}

// Acquire claims one concurrency slot, blocking until a slot is free or ctx is
// canceled.
func (c *ConcurrencyLimiter) Acquire(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case c.sem <- struct{}{}:
		return nil
	}
}

// TryAcquire attempts to claim a concurrency slot without blocking.
func (c *ConcurrencyLimiter) TryAcquire() bool {
	select {
	case c.sem <- struct{}{}:
		return true
	default:
		return false
	}
}

// Release returns one previously acquired concurrency slot.
func (c *ConcurrencyLimiter) Release() {
	select {
	case <-c.sem:
	default:
		panic("ConcurrencyLimiter.Release called without matching Acquire")
	}
}
