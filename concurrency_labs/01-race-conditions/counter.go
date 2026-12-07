//go:build !solution

package main

import (
	"sync"
	"sync/atomic"
)

// MutexCounter is a goroutine-safe counter protected by a sync.Mutex.
//
// Invariant: every read and write of val MUST happen while holding mu.
// Leaving Value() unlocked is still a data race under Go's memory model
// (and will be flagged immediately by `go run -race`).
type MutexCounter struct {
	mu  sync.Mutex
	val int64
}

// NewMutexCounter returns a MutexCounter initialized to 0.
func NewMutexCounter() *MutexCounter {
	panic("TODO")
}

// Increment adds 1 to the counter safely under the mutex.
func (c *MutexCounter) Increment() {
	panic("TODO")
}

// Add adds n (which may be negative) to the counter safely under the mutex.
func (c *MutexCounter) Add(n int64) {
	panic("TODO")
}

// Value returns the current value of the counter safely under the mutex.
func (c *MutexCounter) Value() int64 {
	panic("TODO")
}

// AtomicCounter is a lock-free, goroutine-safe counter backed by sync/atomic.Int64.
//
// Atomic operations compile down to single hardware instructions (e.g. LOCK XADD
// on x86-64 or LDADDAL on arm64), avoiding mutex contention for simple scalar state.
type AtomicCounter struct {
	val atomic.Int64
}

// NewAtomicCounter returns an AtomicCounter initialized to 0.
func NewAtomicCounter() *AtomicCounter {
	panic("TODO")
}

// Increment atomically adds 1 to the counter.
func (c *AtomicCounter) Increment() {
	panic("TODO")
}

// Add atomically adds n (which may be negative) to the counter.
func (c *AtomicCounter) Add(n int64) {
	panic("TODO")
}

// Value atomically loads and returns the current value of the counter.
func (c *AtomicCounter) Value() int64 {
	panic("TODO")
}
