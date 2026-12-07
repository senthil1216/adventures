//go:build solution

package main

import (
	"context"
	"sync"
)

// Latch is a one-shot, level-triggered signal that carries a value of type T.
type Latch[T any] struct {
	once sync.Once
	done chan struct{}
	val  T
}

// NewLatch constructs a new unset Latch.
func NewLatch[T any]() *Latch[T] {
	return &Latch[T]{
		done: make(chan struct{}),
	}
}

// Set latches val on the first call, wakes all waiting goroutines, and returns
// true. All subsequent calls are no-ops and return false.
func (l *Latch[T]) Set(val T) bool {
	won := false
	l.once.Do(func() {
		l.val = val
		close(l.done)
		won = true
	})
	return won
}

// IsSet reports whether the latch has been set without blocking.
func (l *Latch[T]) IsSet() bool {
	select {
	case <-l.done:
		return true
	default:
		return false
	}
}

// Wait blocks until the latch is set or ctx is canceled.
func (l *Latch[T]) Wait(ctx context.Context) (T, error) {
	// Fast path: prefer the latched value if already set, even if ctx is done.
	select {
	case <-l.done:
		return l.val, nil
	default:
	}

	select {
	case <-l.done:
		return l.val, nil
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

// Subscriber tracks an independent consumer's read position in a Broadcaster.
type Subscriber[T any] struct {
	cursor int
}

// Broadcaster fans out published values in exact order to any number of
// independent subscribers using a per-generation notification channel.
type Broadcaster[T any] struct {
	mu     sync.Mutex
	values []T
	notify chan struct{}
}

// NewBroadcaster constructs a new Broadcaster with no published values.
func NewBroadcaster[T any]() *Broadcaster[T] {
	return &Broadcaster[T]{
		notify: make(chan struct{}),
	}
}

// Subscribe creates a new Subscriber positioned at the current end of the stream.
func (b *Broadcaster[T]) Subscribe() *Subscriber[T] {
	b.mu.Lock()
	defer b.mu.Unlock()
	return &Subscriber[T]{cursor: len(b.values)}
}

// Publish appends val to the stream and wakes all waiting subscribers.
func (b *Broadcaster[T]) Publish(val T) {
	b.mu.Lock()
	b.values = append(b.values, val)
	close(b.notify)
	b.notify = make(chan struct{})
	b.mu.Unlock()
}

// Wait blocks until the next value for sub is available or ctx is canceled.
func (b *Broadcaster[T]) Wait(ctx context.Context, sub *Subscriber[T]) (T, error) {
	for {
		b.mu.Lock()
		if sub.cursor < len(b.values) {
			val := b.values[sub.cursor]
			sub.cursor++
			b.mu.Unlock()
			return val, nil
		}
		ch := b.notify
		b.mu.Unlock()

		select {
		case <-ch:
			// New value published; re-check under lock.
		case <-ctx.Done():
			var zero T
			return zero, ctx.Err()
		}
	}
}
