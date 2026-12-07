package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

func probeRWLock() {
	rw := NewRWLock()
	rw.RLock()
	runtime.Gosched()
	rw.RUnlock()
	rw.Lock()
	runtime.Gosched()
	rw.Unlock()
}

func updateMax(dst *atomic.Int64, candidate int64) {
	for {
		cur := dst.Load()
		if candidate <= cur {
			return
		}
		if dst.CompareAndSwap(cur, candidate) {
			return
		}
	}
}

func main() {
	var r drill.Runner

	r.Run("Shared read access: multiple readers hold RLock concurrently", func(c *drill.Check) {
		// Synchronous probe on main goroutine so any TODO panic is caught cleanly.
		probeRWLock()

		rw := NewRWLock()
		const numReaders = 12
		var activeReaders atomic.Int64
		var maxConcurrentReaders atomic.Int64

		var wg sync.WaitGroup
		wg.Add(numReaders)
		for range numReaders {
			go func() {
				defer wg.Done()
				rw.RLock()
				cur := activeReaders.Add(1)
				updateMax(&maxConcurrentReaders, cur)
				time.Sleep(20 * time.Millisecond)
				activeReaders.Add(-1)
				rw.RUnlock()
			}()
		}
		wg.Wait()

		maxR := maxConcurrentReaders.Load()
		c.True(maxR > 1, fmt.Sprintf("expected multiple concurrent readers (maxConcurrentReaders > 1), got %d", maxR))
	})

	r.Run("Writer exclusivity and slice invariant under heavy mixed stress", func(c *drill.Check) {
		// Synchronous probe on main goroutine so any TODO panic is caught cleanly.
		probeRWLock()

		rw := NewRWLock()
		const sliceLen = 64
		data := make([]int, sliceLen)
		for i := range data {
			data[i] = i
		}

		// Instrumented monitor using atomics independent of RWLock.
		var activeReaders atomic.Int64
		var activeWriters atomic.Int64
		var maxConcurrentReaders atomic.Int64
		var exclusivityViolations atomic.Int64
		var tornReads atomic.Int64

		const (
			numReaders = 16
			readIters  = 150
			numWriters = 6
			writeIters = 80
		)

		var wg sync.WaitGroup
		wg.Add(numReaders + numWriters)

		for range numReaders {
			go func() {
				defer wg.Done()
				for iter := range readIters {
					rw.RLock()
					curR := activeReaders.Add(1)
					updateMax(&maxConcurrentReaders, curR)
					if activeWriters.Load() != 0 {
						exclusivityViolations.Add(1)
					}

					// Verify slice invariant: data[i] == base + i for all i.
					base := data[0]
					torn := false
					for i := 1; i < len(data); i++ {
						if i == len(data)/2 && iter%10 == 0 {
							runtime.Gosched()
						}
						if data[i] != base+i {
							torn = true
							break
						}
					}
					if torn {
						tornReads.Add(1)
					}

					if activeWriters.Load() != 0 {
						exclusivityViolations.Add(1)
					}
					activeReaders.Add(-1)
					rw.RUnlock()
				}
			}()
		}

		for range numWriters {
			go func() {
				defer wg.Done()
				for range writeIters {
					rw.Lock()
					curW := activeWriters.Add(1)
					if curW != 1 || activeReaders.Load() != 0 {
						exclusivityViolations.Add(1)
					}

					// Mutate the entire slice with a yield in the middle to expose
					// any broken exclusion or torn read.
					nextBase := data[0] + 1
					for i := range data {
						data[i] = nextBase + i
						if i == len(data)/2 {
							runtime.Gosched()
						}
					}

					if activeWriters.Load() != 1 || activeReaders.Load() != 0 {
						exclusivityViolations.Add(1)
					}
					activeWriters.Add(-1)
					rw.Unlock()
				}
			}()
		}

		wg.Wait()

		c.Equal(exclusivityViolations.Load(), int64(0))
		c.Equal(tornReads.Load(), int64(0))
		c.True(maxConcurrentReaders.Load() > 1,
			fmt.Sprintf("expected maxConcurrentReaders > 1 during mixed stress, got %d", maxConcurrentReaders.Load()))

		expectedBase := numWriters * writeIters
		c.Equal(data[0], expectedBase)
		allMatch := true
		for i, v := range data {
			if v != expectedBase+i {
				allMatch = false
				break
			}
		}
		c.True(allMatch, fmt.Sprintf("final slice invariant broken (expected data[i] == %d + i)", expectedBase))
	})

	r.Run("Writer preference: writer acquires Lock promptly under continuous readers", func(c *drill.Check) {
		// Synchronous probe on main goroutine so any TODO panic is caught cleanly.
		probeRWLock()

		rw := NewRWLock()
		const (
			numReaders = 12
			numWrites  = 5
		)

		var stopReaders atomic.Bool
		var readersActive atomic.Int64
		var readersWG sync.WaitGroup
		readersWG.Add(numReaders)

		for range numReaders {
			go func() {
				defer readersWG.Done()
				for !stopReaders.Load() {
					rw.RLock()
					readersActive.Add(1)
					time.Sleep(2 * time.Millisecond)
					readersActive.Add(-1)
					rw.RUnlock()
				}
			}()
		}

		// Wait until readers are actively saturating the lock.
		warmupDeadline := time.Now().Add(500 * time.Millisecond)
		for readersActive.Load() < 2 && time.Now().Before(warmupDeadline) {
			time.Sleep(time.Millisecond)
		}

		// Writer must acquire Lock promptly despite the continuous reader stream.
		var writesCompleted atomic.Int64
		writerDone := make(chan struct{})
		go func() {
			defer close(writerDone)
			for range numWrites {
				rw.Lock()
				writesCompleted.Add(1)
				time.Sleep(time.Millisecond)
				rw.Unlock()
				// Brief pause so readers flood back in before the next write.
				time.Sleep(5 * time.Millisecond)
			}
		}()

		starved := false
		select {
		case <-writerDone:
		case <-time.After(1 * time.Second):
			starved = true
		}

		stopReaders.Store(true)
		readersWG.Wait()

		// Wait briefly for the writer goroutine to drain if it had been starved.
		select {
		case <-writerDone:
		case <-time.After(500 * time.Millisecond):
		}

		c.True(!starved, "writer was starved by continuous readers (exceeded 1s deadline)")
		c.Equal(writesCompleted.Load(), int64(numWrites))
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
