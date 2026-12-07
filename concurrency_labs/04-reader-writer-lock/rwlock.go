//go:build !solution

package main

// RWLock is a writer-preferring reader-writer lock built from sync.Mutex and
// sync.Cond.
//
// Multiple goroutines may hold RLock concurrently when no writer is active or
// waiting. A writer calling Lock blocks new readers from entering so waiting
// writers cannot be starved by a continuous stream of readers.
//
// Hint: protect `readers int`, `writersWaiting int`, and `writerActive bool`
// with a sync.Mutex and coordinate waiters with a *sync.Cond bound to it.
type RWLock struct {
	// TODO: add fields (mu, cond, readers, writersWaiting, writerActive)
}

// NewRWLock constructs an initialized RWLock.
func NewRWLock() *RWLock {
	panic("TODO")
}

// RLock acquires a shared read lock.
//
// Wait in a for loop while a writer is active or any writer is waiting, then
// increment the active reader count.
func (rw *RWLock) RLock() {
	panic("TODO")
}

// RUnlock releases a shared read lock.
//
// Decrement the active reader count; if no readers remain, wake waiting
// goroutines with cond.Broadcast().
func (rw *RWLock) RUnlock() {
	panic("TODO")
}

// Lock acquires an exclusive write lock.
//
// Increment writersWaiting before waiting so newly arriving readers yield to
// this writer. Loop while another writer is active or any reader holds the
// lock, then decrement writersWaiting and mark writerActive = true.
func (rw *RWLock) Lock() {
	panic("TODO")
}

// Unlock releases an exclusive write lock.
//
// Clear writerActive and wake all waiting readers and writers with
// cond.Broadcast().
func (rw *RWLock) Unlock() {
	panic("TODO")
}
