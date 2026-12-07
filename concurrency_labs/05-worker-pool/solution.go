//go:build solution

package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// ErrPoolClosed is returned by Submit when the pool has begun shutting down.
var ErrPoolClosed = errors.New("worker pool closed")

// Future represents the eventual result of a task submitted to a Pool.
// Closing done establishes a happens-before edge so readers safely observe val and err.
type Future[T any] struct {
	done chan struct{}
	val  T
	err  error
}

func newFuture[T any]() *Future[T] {
	return &Future[T]{
		done: make(chan struct{}),
	}
}

func (f *Future[T]) complete(val T, err error) {
	f.val = val
	f.err = err
	close(f.done)
}

// Result blocks until the task completes or ctx is canceled/exceeds its deadline.
func (f *Future[T]) Result(ctx context.Context) (T, error) {
	// Fast path: prefer the completed result even if ctx is also done.
	select {
	case <-f.done:
		return f.val, f.err
	default:
	}

	select {
	case <-f.done:
		return f.val, f.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

// Done reports whether the future has already completed without blocking.
func (f *Future[T]) Done() bool {
	select {
	case <-f.done:
		return true
	default:
		return false
	}
}

type task[T any] struct {
	fn     func() (T, error)
	future *Future[T]
}

// Pool executes submitted functions using a fixed number of worker goroutines
// backed by a bounded task queue.
type Pool[T any] struct {
	tasks  chan task[T]
	wg     sync.WaitGroup
	mu     sync.RWMutex
	closed bool
}

// NewPool creates a Pool with the specified number of worker goroutines and
// task queue capacity, starting all workers immediately.
func NewPool[T any](workers, queueSize int) *Pool[T] {
	if workers < 1 {
		workers = 1
	}
	if queueSize <= 0 {
		queueSize = workers * 4
	}

	p := &Pool[T]{
		tasks: make(chan task[T], queueSize),
	}
	p.wg.Add(workers)
	for range workers {
		go p.worker()
	}
	return p
}

// Submit enqueues fn for execution by a worker goroutine and returns a Future
// for its result.
func (p *Pool[T]) Submit(fn func() (T, error)) (*Future[T], error) {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, ErrPoolClosed
	}
	f := newFuture[T]()
	p.tasks <- task[T]{fn: fn, future: f}
	p.mu.RUnlock()
	return f, nil
}

// Shutdown stops accepting new tasks, drains all queued tasks, and waits for
// every worker goroutine to exit. It is safe to call concurrently and multiple times.
func (p *Pool[T]) Shutdown() {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.tasks)
	}
	p.mu.Unlock()
	p.wg.Wait()
}

func (p *Pool[T]) worker() {
	defer p.wg.Done()
	for t := range p.tasks {
		p.runTask(t)
	}
}

func (p *Pool[T]) runTask(t task[T]) {
	var (
		val T
		err error
	)
	defer func() {
		if rec := recover(); rec != nil {
			var zero T
			val = zero
			err = fmt.Errorf("task panic: %v", rec)
		}
		t.future.complete(val, err)
	}()

	if t.fn == nil {
		err = errors.New("nil task function")
		return
	}
	val, err = t.fn()
}
