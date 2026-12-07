//go:build !solution

package main

import (
	"errors"
	"sync"
)

// ErrClosed is returned by Put when the buffer has been closed before or while
// the caller was waiting for space.
var ErrClosed = errors.New("bounded buffer closed")

// BoundedBuffer is a fixed-capacity, goroutine-safe FIFO queue implemented
// using sync.Mutex and sync.Cond (intentionally without Go channels).
//
// Invariants (all guarded by mu):
//   - 0 <= count <= capacity
//   - Put blocks while count == capacity && !closed
//   - Get blocks while count == 0 && !closed
//   - Once closed, Put returns ErrClosed and Get drains remaining items in FIFO
//     order before returning (zero, false).
type BoundedBuffer[T any] struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond

	// TODO: add fields for storage (e.g. a ring buffer slice with head, tail, count)
	// and a closed bool flag.
}

// NewBoundedBuffer creates a BoundedBuffer with the given positive capacity.
// It panics if capacity <= 0.
func NewBoundedBuffer[T any](capacity int) *BoundedBuffer[T] {
	panic("TODO")
}

// Put appends item to the buffer, blocking if the buffer is currently full.
//
// IMPORTANT: Always check the wait predicate in a `for` loop (never `if`) to
// handle stolen wakeups and state changes (like Close) before re-acquiring mu.
//
// Returns ErrClosed if the buffer was already closed or is closed while waiting.
func (b *BoundedBuffer[T]) Put(item T) error {
	panic("TODO")
}

// Get removes and returns the oldest item in FIFO order, blocking if the buffer
// is currently empty and open.
//
// Once the buffer is closed, Get continues returning buffered items as (item, true)
// until empty, after which it returns (zero, false) immediately.
func (b *BoundedBuffer[T]) Get() (T, bool) {
	panic("TODO")
}

// Close marks the buffer as closed and wakes ALL blocked producers and consumers
// using Broadcast() (not Signal()). Calling Close multiple times is safe and
// idempotent.
func (b *BoundedBuffer[T]) Close() {
	panic("TODO")
}

// Len returns the current number of buffered items safely under the mutex.
func (b *BoundedBuffer[T]) Len() int {
	panic("TODO")
}
