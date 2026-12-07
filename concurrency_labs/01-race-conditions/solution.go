//go:build solution

package main

import (
	"sync"
	"sync/atomic"
)

// MutexCounter is a goroutine-safe counter protected by a sync.Mutex.
type MutexCounter struct {
	mu  sync.Mutex
	val int64
}

// NewMutexCounter returns a MutexCounter initialized to 0.
func NewMutexCounter() *MutexCounter {
	return &MutexCounter{}
}

// Increment adds 1 to the counter safely under the mutex.
func (c *MutexCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.val++
}

// Add adds n (which may be negative) to the counter safely under the mutex.
func (c *MutexCounter) Add(n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.val += n
}

// Value returns the current value of the counter safely under the mutex.
func (c *MutexCounter) Value() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.val
}

// AtomicCounter is a lock-free, goroutine-safe counter backed by sync/atomic.Int64.
type AtomicCounter struct {
	val atomic.Int64
}

// NewAtomicCounter returns an AtomicCounter initialized to 0.
func NewAtomicCounter() *AtomicCounter {
	return &AtomicCounter{}
}

// Increment atomically adds 1 to the counter.
func (c *AtomicCounter) Increment() {
	c.val.Add(1)
}

// Add atomically adds n (which may be negative) to the counter.
func (c *AtomicCounter) Add(n int64) {
	c.val.Add(n)
}

// Value atomically loads and returns the current value of the counter.
func (c *AtomicCounter) Value() int64 {
	return c.val.Load()
}
