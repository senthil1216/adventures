//go:build solution

package main

import "sync"

// RWLock is a writer-preferring reader-writer lock built from sync.Mutex and
// sync.Cond.
type RWLock struct {
	mu             sync.Mutex
	cond           *sync.Cond
	readers        int
	writersWaiting int
	writerActive   bool
}

// NewRWLock constructs an initialized RWLock.
func NewRWLock() *RWLock {
	rw := &RWLock{}
	rw.cond = sync.NewCond(&rw.mu)
	return rw
}

// RLock acquires a shared read lock, yielding to active or waiting writers.
func (rw *RWLock) RLock() {
	rw.mu.Lock()
	for rw.writerActive || rw.writersWaiting > 0 {
		rw.cond.Wait()
	}
	rw.readers++
	rw.mu.Unlock()
}

// RUnlock releases a shared read lock and wakes waiters when the last reader exits.
func (rw *RWLock) RUnlock() {
	rw.mu.Lock()
	rw.readers--
	if rw.readers < 0 {
		rw.mu.Unlock()
		panic("rwlock: RUnlock without matching RLock")
	}
	if rw.readers == 0 {
		rw.cond.Broadcast()
	}
	rw.mu.Unlock()
}

// Lock acquires an exclusive write lock, blocking new readers while waiting.
func (rw *RWLock) Lock() {
	rw.mu.Lock()
	rw.writersWaiting++
	for rw.writerActive || rw.readers > 0 {
		rw.cond.Wait()
	}
	rw.writersWaiting--
	rw.writerActive = true
	rw.mu.Unlock()
}

// Unlock releases an exclusive write lock and wakes all waiting goroutines.
func (rw *RWLock) Unlock() {
	rw.mu.Lock()
	if !rw.writerActive {
		rw.mu.Unlock()
		panic("rwlock: Unlock without matching Lock")
	}
	rw.writerActive = false
	rw.cond.Broadcast()
	rw.mu.Unlock()
}
