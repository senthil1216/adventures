package main

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

// probeBuffer invokes every BoundedBuffer method once synchronously on the main
// goroutine so any unimplemented panic("TODO") is cleanly reported as SKIP (TODO)
// before spawning child goroutines.
func probeBuffer() {
	b := NewBoundedBuffer[int](2)
	_ = b.Len()
	_ = b.Put(1)
	_, _ = b.Get()
	b.Close()
}

func waitWithTimeout(wg *sync.WaitGroup, timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

func main() {
	var r drill.Runner

	r.Run("FIFO order, Len, and idempotent Close drain", func(c *drill.Check) {
		probeBuffer()

		b := NewBoundedBuffer[int](3)
		c.Equal(b.Len(), 0)

		c.Equal(b.Put(10), nil)
		c.Equal(b.Put(20), nil)
		c.Equal(b.Put(30), nil)
		c.Equal(b.Len(), 3)

		v, ok := b.Get()
		c.Equal(v, 10)
		c.Equal(ok, true)
		c.Equal(b.Len(), 2)

		// Idempotent Close must not panic or discard buffered items.
		b.Close()
		b.Close()

		c.True(errors.Is(b.Put(40), ErrClosed), "Put after Close should return ErrClosed")

		v, ok = b.Get()
		c.Equal(v, 20)
		c.Equal(ok, true)

		v, ok = b.Get()
		c.Equal(v, 30)
		c.Equal(ok, true)
		c.Equal(b.Len(), 0)

		v, ok = b.Get()
		c.Equal(v, 0)
		c.Equal(ok, false)
	})

	r.Run("Backpressure: Put blocks when full and unblocks on Get", func(c *drill.Check) {
		probeBuffer()

		b := NewBoundedBuffer[int](2)
		c.Equal(b.Put(1), nil)
		c.Equal(b.Put(2), nil)

		putErr := make(chan error, 1)
		go func() {
			putErr <- b.Put(3)
		}()

		select {
		case err := <-putErr:
			c.True(false, fmt.Sprintf("Put returned early on full buffer (err=%v)", err))
			return
		case <-time.After(25 * time.Millisecond):
			// Expected: producer is blocked due to backpressure.
		}

		v, ok := b.Get()
		c.Equal(v, 1)
		c.Equal(ok, true)

		select {
		case err := <-putErr:
			c.Equal(err, nil)
		case <-time.After(time.Second):
			c.True(false, "Put stayed blocked after Get freed a slot")
			return
		}

		v, ok = b.Get()
		c.Equal(v, 2)
		c.Equal(ok, true)

		v, ok = b.Get()
		c.Equal(v, 3)
		c.Equal(ok, true)
	})

	r.Run("Close wakes all blocked consumers and producers", func(c *drill.Check) {
		probeBuffer()

		// 1. Multiple consumers blocked on an empty buffer.
		bEmpty := NewBoundedBuffer[int](2)
		const waiters = 8
		var consWG sync.WaitGroup
		var okCount atomic.Int64
		for range waiters {
			consWG.Add(1)
			go func() {
				defer consWG.Done()
				if _, ok := bEmpty.Get(); ok {
					okCount.Add(1)
				}
			}()
		}

		time.Sleep(25 * time.Millisecond)
		bEmpty.Close()

		c.True(waitWithTimeout(&consWG, 2*time.Second), "deadlock: Close did not wake all blocked consumers (did you use Broadcast?)")
		c.Equal(okCount.Load(), int64(0))

		// 2. Multiple producers blocked on a full buffer.
		bFull := NewBoundedBuffer[int](2)
		c.Equal(bFull.Put(100), nil)
		c.Equal(bFull.Put(200), nil)

		var prodWG sync.WaitGroup
		var closedErrCount atomic.Int64
		for range waiters {
			prodWG.Add(1)
			go func() {
				defer prodWG.Done()
				if errors.Is(bFull.Put(999), ErrClosed) {
					closedErrCount.Add(1)
				}
			}()
		}

		time.Sleep(25 * time.Millisecond)
		bFull.Close()

		c.True(waitWithTimeout(&prodWG, 2*time.Second), "deadlock: Close did not wake all blocked producers (did you use Broadcast?)")
		c.Equal(closedErrCount.Load(), int64(waiters))

		// Items buffered before Close must still drain cleanly.
		v1, ok1 := bFull.Get()
		v2, ok2 := bFull.Get()
		_, ok3 := bFull.Get()
		c.Equal(v1, 100)
		c.Equal(ok1, true)
		c.Equal(v2, 200)
		c.Equal(ok2, true)
		c.Equal(ok3, false)
	})

	r.Run("Stress: 16 producers x 1000 items, cap-8 buffer, 16 consumers", func(c *drill.Check) {
		probeBuffer()

		const (
			numProducers     = 16
			itemsPerProducer = 1000
			numConsumers     = 16
			capacity         = 8
			totalItems       = numProducers * itemsPerProducer
		)

		b := NewBoundedBuffer[int](capacity)

		// Monitor Len() concurrently to ensure capacity bounds are never violated.
		stopMonitor := make(chan struct{})
		var monitorWG sync.WaitGroup
		var maxLen atomic.Int64
		var minLen atomic.Int64
		monitorWG.Add(1)
		go func() {
			defer monitorWG.Done()
			for {
				select {
				case <-stopMonitor:
					return
				default:
					n := int64(b.Len())
					for {
						cur := maxLen.Load()
						if n <= cur || maxLen.CompareAndSwap(cur, n) {
							break
						}
					}
					for {
						cur := minLen.Load()
						if n >= cur || minLen.CompareAndSwap(cur, n) {
							break
						}
					}
				}
			}
		}()

		var prodWG sync.WaitGroup
		var putErrors atomic.Int64
		for p := range numProducers {
			prodWG.Add(1)
			go func(pid int) {
				defer prodWG.Done()
				base := pid * itemsPerProducer
				for i := range itemsPerProducer {
					if err := b.Put(base + i); err != nil {
						putErrors.Add(1)
					}
				}
			}(p)
		}

		consumed := make([][]int, numConsumers)
		var consWG sync.WaitGroup
		for cid := range numConsumers {
			consWG.Add(1)
			go func(id int) {
				defer consWG.Done()
				local := make([]int, 0, totalItems/numConsumers)
				for {
					item, ok := b.Get()
					if !ok {
						break
					}
					local = append(local, item)
				}
				consumed[id] = local
			}(cid)
		}

		// Close once all producers finish pushing their items.
		var closeWG sync.WaitGroup
		closeWG.Add(1)
		go func() {
			defer closeWG.Done()
			prodWG.Wait()
			b.Close()
		}()

		finished := waitWithTimeout(&consWG, 10*time.Second)
		close(stopMonitor)
		monitorWG.Wait()

		if !finished {
			c.True(false, "deadlock detected: producers/consumers did not finish within 10s")
			return
		}
		closeWG.Wait()

		c.Equal(putErrors.Load(), int64(0))
		c.True(maxLen.Load() <= capacity, fmt.Sprintf("Len() exceeded capacity: max=%d, cap=%d", maxLen.Load(), capacity))
		c.True(minLen.Load() >= 0, fmt.Sprintf("Len() went negative: min=%d", minLen.Load()))

		seen := make([]int, totalItems)
		totalConsumed := 0
		outOfRange := 0
		for _, batch := range consumed {
			for _, item := range batch {
				totalConsumed++
				if item < 0 || item >= totalItems {
					outOfRange++
					continue
				}
				seen[item]++
			}
		}

		c.Equal(totalConsumed, totalItems)
		c.Equal(outOfRange, 0)

		missing, duplicates := 0, 0
		for _, count := range seen {
			if count == 0 {
				missing++
			} else if count > 1 {
				duplicates++
			}
		}
		c.True(missing == 0 && duplicates == 0, fmt.Sprintf("item accounting error: missing=%d, duplicates=%d", missing, duplicates))
		c.Equal(b.Len(), 0)

		_, ok := b.Get()
		c.Equal(ok, false)
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
