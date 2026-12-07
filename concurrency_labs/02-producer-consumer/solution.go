//go:build solution

package main

import (
	"errors"
	"sync"
)

// ErrClosed is returned by Put when the buffer has been closed before or while
// the caller was waiting for space.
var ErrClosed = errors.New("bounded buffer closed")

// BoundedBuffer is a fixed-capacity, goroutine-safe FIFO queue implemented
// using a circular ring buffer, sync.Mutex, and two sync.Cond variables.
type BoundedBuffer[T any] struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond

	items  []T
	head   int
	tail   int
	count  int
	closed bool
}

// NewBoundedBuffer creates a BoundedBuffer with the given positive capacity.
// It panics if capacity <= 0.
func NewBoundedBuffer[T any](capacity int) *BoundedBuffer[T] {
	if capacity <= 0 {
		panic("bounded buffer capacity must be > 0")
	}
	b := &BoundedBuffer[T]{
		items: make([]T, capacity),
	}
	b.notEmpty = sync.NewCond(&b.mu)
	b.notFull = sync.NewCond(&b.mu)
	return b
}

// Put appends item to the buffer, blocking while full until space opens up or
// the buffer is closed.
func (b *BoundedBuffer[T]) Put(item T) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	for b.count == len(b.items) && !b.closed {
		b.notFull.Wait()
	}
	if b.closed {
		return ErrClosed
	}

	b.items[b.tail] = item
	b.tail = (b.tail + 1) % len(b.items)
	b.count++
	b.notEmpty.Signal()
	return nil
}

// Get removes and returns the oldest item in FIFO order, blocking while empty
// and open. Once closed and drained, it returns (zero, false).
func (b *BoundedBuffer[T]) Get() (T, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for b.count == 0 && !b.closed {
		b.notEmpty.Wait()
	}
	if b.count == 0 && b.closed {
		var zero T
		return zero, false
	}

	item := b.items[b.head]
	var zero T
	b.items[b.head] = zero // release reference for GC
	b.head = (b.head + 1) % len(b.items)
	b.count--
	b.notFull.Signal()
	return item, true
}

// Close marks the buffer as closed and wakes all waiting producers and consumers.
// Calling Close multiple times is idempotent.
func (b *BoundedBuffer[T]) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return
	}
	b.closed = true
	b.notEmpty.Broadcast()
	b.notFull.Broadcast()
}

// Len returns the current number of buffered items.
func (b *BoundedBuffer[T]) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.count
}
