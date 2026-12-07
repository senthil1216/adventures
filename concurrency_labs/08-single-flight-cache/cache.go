//go:build !solution

package main

import (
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
	panic("TODO")
}

// Get returns the cached value for key if a non-expired entry exists.
//
// On a miss (absent or expired):
//   - If another goroutine is already loading key, Get releases the lock,
//     waits for that in-flight load to finish, and shares its (V, error) result.
//   - Otherwise, this goroutine becomes the leader: it registers an in-flight
//     call, releases c.mu BEFORE calling loader() so distinct keys load
//     concurrently, stores the result on success (err == nil), removes the
//     in-flight entry, and wakes all waiters by closing call.done.
//   - Errors returned by loader() propagate to all waiters of that call and
//     are NOT cached, so the next Get retries.
func (c *SingleFlightCache[K, V]) Get(key K, loader func() (V, error)) (V, error) {
	panic("TODO")
}
