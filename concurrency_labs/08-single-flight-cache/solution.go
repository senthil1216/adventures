//go:build solution

package main

import (
	"fmt"
	"sync"
	"time"
)

type cacheEntry[V any] struct {
	val       V
	expiresAt time.Time
}

type inflightCall[V any] struct {
	done chan struct{}
	val  V
	err  error
}

// SingleFlightCache is a concurrency-safe generic TTL cache that prevents
// cache stampedes (thundering herds) by coalescing simultaneous misses for the
// same key into a single loader execution.
type SingleFlightCache[K comparable, V any] struct {
	mu       sync.Mutex
	ttl      time.Duration
	entries  map[K]cacheEntry[V]
	inflight map[K]*inflightCall[V]
}

// NewSingleFlightCache creates a SingleFlightCache whose cached entries remain
// fresh for ttl.
func NewSingleFlightCache[K comparable, V any](ttl time.Duration) *SingleFlightCache[K, V] {
	return &SingleFlightCache[K, V]{
		ttl:      ttl,
		entries:  make(map[K]cacheEntry[V]),
		inflight: make(map[K]*inflightCall[V]),
	}
}

// Get returns a fresh cached value for key, or coalesces concurrent misses so
// loader runs at most once per key at a time without holding c.mu during I/O.
func (c *SingleFlightCache[K, V]) Get(key K, loader func() (V, error)) (V, error) {
	c.mu.Lock()
	if entry, ok := c.entries[key]; ok && time.Now().Before(entry.expiresAt) {
		c.mu.Unlock()
		return entry.val, nil
	}

	if call, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-call.done
		return call.val, call.err
	}

	call := &inflightCall[V]{done: make(chan struct{})}
	c.inflight[key] = call
	c.mu.Unlock()

	// Ensure a panicking loader never poisons the inflight map or deadlocks waiters.
	defer func() {
		if r := recover(); r != nil {
			call.err = fmt.Errorf("singleflight loader panic: %v", r)
			c.mu.Lock()
			delete(c.inflight, key)
			c.mu.Unlock()
			close(call.done)
			panic(r)
		}
	}()

	val, err := loader()

	// Populate call fields before close(call.done); closing a channel happens-before
	// any receive on it completes, guaranteeing race-free visibility to waiters.
	call.val = val
	call.err = err

	c.mu.Lock()
	if err == nil && c.ttl > 0 {
		c.entries[key] = cacheEntry[V]{
			val:       val,
			expiresAt: time.Now().Add(c.ttl),
		}
	}
	delete(c.inflight, key)
	c.mu.Unlock()

	close(call.done)
	return val, err
}
