//go:build !solution

package main

import "context"

// Latch is a one-shot, level-triggered signal that carries a value of type T.
//
// Once Set is called for the first time, the latched value is immutable and
// every current and future Wait call returns (val, nil) immediately.
//
// Hint: combine sync.Once with a closed channel (chan struct{}) so closing the
// channel establishes a happens-before edge from writing val to reading val.
type Latch[T any] struct {
	// TODO: add fields
}

// NewLatch constructs a new unset Latch.
func NewLatch[T any]() *Latch[T] {
	panic("TODO")
}

// Set latches val on the first call, wakes all waiting goroutines, and returns
// true. All subsequent calls are no-ops and return false.
func (l *Latch[T]) Set(val T) bool {
	panic("TODO")
}

// IsSet reports whether the latch has been set without blocking.
func (l *Latch[T]) IsSet() bool {
	panic("TODO")
}

// Wait blocks until the latch is set or ctx is canceled.
//
// If the latch is set, Wait returns (val, nil) — including for callers that
// arrive after Set has already returned. If ctx is canceled before the latch
// is set, Wait returns the zero value of T and ctx.Err().
func (l *Latch[T]) Wait(ctx context.Context) (T, error) {
	panic("TODO")
}

// Subscriber tracks an independent consumer's read position in a Broadcaster.
type Subscriber[T any] struct {
	// TODO: add fields (e.g. cursor int)
}

// Broadcaster fans out published values in exact order to any number of
// independent subscribers without dropping updates or blocking publishers.
//
// Hint: instead of sync.Cond (which cannot participate in select with ctx.Done),
// protect a values slice and a per-generation `notify chan struct{}` with a
// sync.Mutex. On Publish, append the value, close(notify), and replace notify
// with a fresh channel.
type Broadcaster[T any] struct {
	// TODO: add fields
}

// NewBroadcaster constructs a new Broadcaster with no published values.
func NewBroadcaster[T any]() *Broadcaster[T] {
	panic("TODO")
}

// Subscribe creates a new Subscriber positioned at the current end of the
// stream so it will receive all values published after Subscribe returns.
func (b *Broadcaster[T]) Subscribe() *Subscriber[T] {
	panic("TODO")
}

// Publish appends val to the stream and wakes all waiting subscribers.
// Publish never blocks on slow subscribers.
func (b *Broadcaster[T]) Publish(val T) {
	panic("TODO")
}

// Wait blocks until the next value for sub is available or ctx is canceled.
//
// When a value is available, Wait advances sub's cursor and returns (val, nil).
// If ctx is canceled while waiting, Wait returns (zero, ctx.Err()) without
// advancing sub's cursor.
func (b *Broadcaster[T]) Wait(ctx context.Context, sub *Subscriber[T]) (T, error) {
	panic("TODO")
}
