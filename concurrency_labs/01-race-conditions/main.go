package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"

	"github.com/senthil1216/adventures/internal/drill"
)

// Counter is the shared interface implemented by MutexCounter and AtomicCounter.
type Counter interface {
	Increment()
	Add(n int64)
	Value() int64
}

// RacyCounter intentionally lacks synchronization so you can observe lost updates
// and Go's `-race` detector output by running:
//
//	DEMO_RACE=1 go run -race ./concurrency_labs/01-race-conditions
type RacyCounter struct {
	val int64
}

func (c *RacyCounter) Increment() { c.val++ }
func (c *RacyCounter) Value() int64 {
	return c.val
}

func runRaceDemo() {
	const (
		goroutines = 64
		iters      = 5000
		want       = int64(goroutines * iters)
	)
	c := &RacyCounter{}
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range iters {
				c.Increment()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("DEMO  RacyCounter: got %d, want %d (lost %d updates)\n\n", c.Value(), want, want-c.Value())
}

// probeCounter invokes every method synchronously on the main goroutine so an
// unimplemented panic("TODO") is caught cleanly as SKIP (TODO) before any child
// goroutines are launched.
func probeCounter(factory func() Counter) {
	p := factory()
	p.Increment()
	p.Add(1)
	_ = p.Value()
}

func checkBasic(c *drill.Check, factory func() Counter) {
	probeCounter(factory)

	ctr := factory()
	c.Equal(ctr.Value(), int64(0))

	ctr.Increment()
	c.Equal(ctr.Value(), int64(1))

	ctr.Add(5)
	c.Equal(ctr.Value(), int64(6))

	ctr.Add(-2)
	c.Equal(ctr.Value(), int64(4))
}

func checkStress(c *drill.Check, factory func() Counter) {
	probeCounter(factory)

	const (
		trials       = 3
		incWorkers   = 64
		addPosWorker = 16
		addNegWorker = 16
		readers      = 8
		iters        = 5000
		want         = int64(incWorkers*iters) + int64(addPosWorker*iters*3) + int64(addNegWorker*iters*-2)
	)

	for trial := 1; trial <= trials; trial++ {
		ctr := factory()

		stopReaders := make(chan struct{})
		var readerWG sync.WaitGroup
		for range readers {
			readerWG.Add(1)
			go func() {
				defer readerWG.Done()
				var sink int64
				for {
					select {
					case <-stopReaders:
						_ = sink
						return
					default:
						sink += ctr.Value()
						runtime.Gosched()
					}
				}
			}()
		}

		var workerWG sync.WaitGroup

		for range incWorkers {
			workerWG.Add(1)
			go func() {
				defer workerWG.Done()
				for range iters {
					ctr.Increment()
				}
			}()
		}

		for range addPosWorker {
			workerWG.Add(1)
			go func() {
				defer workerWG.Done()
				for range iters {
					ctr.Add(3)
				}
			}()
		}

		for range addNegWorker {
			workerWG.Add(1)
			go func() {
				defer workerWG.Done()
				for range iters {
					ctr.Add(-2)
				}
			}()
		}

		workerWG.Wait()
		close(stopReaders)
		readerWG.Wait()

		got := ctr.Value()
		c.True(got == want, fmt.Sprintf("trial %d: got %d, want %d (delta %d)", trial, got, want, want-got))
	}
}

func main() {
	if os.Getenv("DEMO_RACE") == "1" {
		runRaceDemo()
	}

	var r drill.Runner

	r.Run("MutexCounter: basic operations", func(c *drill.Check) {
		checkBasic(c, func() Counter { return NewMutexCounter() })
	})

	r.Run("MutexCounter: concurrent Increment + Add + Value stress", func(c *drill.Check) {
		checkStress(c, func() Counter { return NewMutexCounter() })
	})

	r.Run("AtomicCounter: basic operations", func(c *drill.Check) {
		checkBasic(c, func() Counter { return NewAtomicCounter() })
	})

	r.Run("AtomicCounter: concurrent Increment + Add + Value stress", func(c *drill.Check) {
		checkStress(c, func() Counter { return NewAtomicCounter() })
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
