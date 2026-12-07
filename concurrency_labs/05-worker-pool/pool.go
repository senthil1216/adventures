//go:build !solution

package main

import (
	"context"
	"errors"
)

// ErrPoolClosed is returned by Submit when the pool has begun shutting down.
var ErrPoolClosed = errors.New("worker pool closed")

// Future represents the eventual result of a task submitted to a Pool.
// Multiple goroutines may safely call Result and Done on the same Future.
type Future[T any] struct {
	// TODO: Add fields to hold the completion signal channel, result value, and error.
}

// Result blocks until the task completes or ctx is canceled/exceeds its deadline.
// If the task panicked, Result returns the zero value of T and a non-nil error
// describing the panic. If ctx expires before completion, Result returns the zero
// value of T and ctx.Err().
func (f *Future[T]) Result(ctx context.Context) (T, error) {
	panic("TODO")
}

// Done reports whether the future has already completed without blocking.
func (f *Future[T]) Done() bool {
	panic("TODO")
}

// Pool executes submitted functions using a fixed number of worker goroutines
// backed by a bounded task queue.
type Pool[T any] struct {
	// TODO: Add fields for the buffered task channel, worker WaitGroup,
	// and synchronization needed to make concurrent Submit + Shutdown safe.
}

// NewPool creates a Pool with the specified number of worker goroutines and
// task queue capacity, starting all workers immediately.
//
// If workers < 1, it defaults to 1.
// If queueSize <= 0, it defaults to workers * 4.
func NewPool[T any](workers, queueSize int) *Pool[T] {
	panic("TODO")
}

// Submit enqueues fn for execution by a worker goroutine and returns a Future
// for its result.
//
// If Shutdown has been called, Submit returns (nil, ErrPoolClosed).
// Submit must be safe to call concurrently from many goroutines, including
// concurrently with Shutdown (never panicking with "send on closed channel").
func (p *Pool[T]) Submit(fn func() (T, error)) (*Future[T], error) {
	panic("TODO")
}

// Shutdown gracefully stops the pool:
//   - Rejects any new Submit calls with ErrPoolClosed.
//   - Lets all already-queued tasks drain to completion.
//   - Blocks until every worker goroutine has exited.
//
// Shutdown must be idempotent and safe to call concurrently.
func (p *Pool[T]) Shutdown() {
	panic("TODO")
}
