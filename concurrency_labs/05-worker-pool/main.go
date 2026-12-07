package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

func main() {
	var r drill.Runner

	r.Run("basic submit, future result, context timeout, and idempotent shutdown", func(c *drill.Check) {
		p := NewPool[int](2, 0) // queueSize <= 0 should default cleanly

		f, err := p.Submit(func() (int, error) {
			return 42, nil
		})
		c.Equal(err, nil)
		c.True(f != nil, "expected non-nil future")

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		val, err := f.Result(ctx)
		c.Equal(err, nil)
		c.Equal(val, 42)
		c.True(f.Done(), "expected Done() to be true after Result returns")

		// Verify Future.Result respects context timeout while task is still running.
		release := make(chan struct{})
		slowF, err := p.Submit(func() (int, error) {
			<-release
			return 99, nil
		})
		c.Equal(err, nil)

		shortCtx, shortCancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer shortCancel()
		_, err = slowF.Result(shortCtx)
		c.True(errors.Is(err, context.DeadlineExceeded), fmt.Sprintf("expected DeadlineExceeded, got %v", err))
		c.True(!slowF.Done(), "expected Done() to be false before slow task finishes")

		close(release)
		val, err = slowF.Result(ctx)
		c.Equal(err, nil)
		c.Equal(val, 99)

		// Shutdown must be idempotent.
		p.Shutdown()
		p.Shutdown()

		// Submit after Shutdown must return ErrPoolClosed.
		closedF, err := p.Submit(func() (int, error) { return 1, nil })
		c.True(closedF == nil, "expected nil future after shutdown")
		c.True(errors.Is(err, ErrPoolClosed), fmt.Sprintf("expected ErrPoolClosed, got %v", err))
	})

	r.Run("stress: 20 submitters, 1000 tasks (ok/err/panic), bounded 8 workers", func(c *drill.Check) {
		const (
			workers        = 8
			numSubmitters  = 20
			tasksPerSender = 50
			totalTasks     = numSubmitters * tasksPerSender
		)

		p := NewPool[int](workers, 32)
		defer p.Shutdown()

		// Synchronous probe so unimplemented Submit/Result/Done skip cleanly on main goroutine.
		probeF, probeErr := p.Submit(func() (int, error) { return 7, nil })
		c.Equal(probeErr, nil)
		probeVal, probeResErr := probeF.Result(context.Background())
		c.Equal(probeResErr, nil)
		c.Equal(probeVal, 7)
		c.True(probeF.Done(), "probe future should be done")

		var (
			active    atomic.Int64
			maxActive atomic.Int64
		)

		futures := make([]*Future[int], totalTasks)
		submitErrs := make([]error, totalTasks)

		var wg sync.WaitGroup
		wg.Add(numSubmitters)
		for s := range numSubmitters {
			go func(sender int) {
				defer wg.Done()
				base := sender * tasksPerSender
				for j := range tasksPerSender {
					id := base + j
					f, err := p.Submit(func() (int, error) {
						cur := active.Add(1)
						for {
							prev := maxActive.Load()
							if cur <= prev || maxActive.CompareAndSwap(prev, cur) {
								break
							}
						}
						defer active.Add(-1)

						// Small work duration so multiple workers overlap concurrently.
						time.Sleep(200 * time.Microsecond)

						switch id % 10 {
						case 0:
							panic(fmt.Sprintf("boom-%d", id))
						case 1, 2:
							return 0, fmt.Errorf("task-err-%d", id)
						default:
							return id * 3, nil
						}
					})
					futures[id] = f
					submitErrs[id] = err
				}
			}(s)
		}
		wg.Wait()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		var (
			okCount    int
			errCount   int
			panicCount int
		)
		for id := range totalTasks {
			if submitErrs[id] != nil {
				c.True(false, fmt.Sprintf("task %d submit failed: %v", id, submitErrs[id]))
				continue
			}
			f := futures[id]
			if f == nil {
				c.True(false, fmt.Sprintf("task %d returned nil future", id))
				continue
			}
			val, err := f.Result(ctx)
			c.True(f.Done(), fmt.Sprintf("task %d future not Done() after Result", id))

			switch id % 10 {
			case 0:
				panicCount++
				if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("boom-%d", id)) {
					c.True(false, fmt.Sprintf("task %d expected panic error containing boom-%d, got val=%d err=%v", id, id, val, err))
				}
			case 1, 2:
				errCount++
				if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("task-err-%d", id)) {
					c.True(false, fmt.Sprintf("task %d expected error containing task-err-%d, got val=%d err=%v", id, id, val, err))
				}
			default:
				okCount++
				if err != nil || val != id*3 {
					c.True(false, fmt.Sprintf("task %d got (%d, %v), want (%d, nil)", id, val, err, id*3))
				}
			}
		}

		c.Equal(okCount+errCount+panicCount, totalTasks)
		c.Equal(panicCount, 100)
		c.Equal(errCount, 200)
		c.Equal(okCount, 700)

		peak := maxActive.Load()
		c.True(peak <= workers, fmt.Sprintf("peak active workers %d exceeded limit %d", peak, workers))
		c.True(peak >= 2, fmt.Sprintf("expected parallel execution across workers, peak was %d", peak))

		p.Shutdown()
		_, err := p.Submit(func() (int, error) { return 0, nil })
		c.True(errors.Is(err, ErrPoolClosed), fmt.Sprintf("expected ErrPoolClosed after shutdown, got %v", err))
	})

	r.Run("concurrent Submit and Shutdown safety (no send-on-closed panic)", func(c *drill.Check) {
		p := NewPool[int](4, 8)
		// Synchronous probe before spawning goroutines.
		probeF, err := p.Submit(func() (int, error) { return 1, nil })
		c.Equal(err, nil)
		_, _ = probeF.Result(context.Background())

		const senders = 16
		const perSender = 40

		var (
			mu          sync.Mutex
			accepted    []*Future[int]
			rejected    atomic.Int64
			unexpectedE atomic.Int64
			wg          sync.WaitGroup
		)

		wg.Add(senders)
		for s := range senders {
			go func(sender int) {
				defer wg.Done()
				for i := range perSender {
					val := sender*100 + i
					f, submitErr := p.Submit(func() (int, error) {
						time.Sleep(50 * time.Microsecond)
						return val, nil
					})
					switch {
					case submitErr == nil:
						mu.Lock()
						accepted = append(accepted, f)
						mu.Unlock()
					case errors.Is(submitErr, ErrPoolClosed):
						rejected.Add(1)
					default:
						unexpectedE.Add(1)
					}
				}
			}(s)
		}

		// Concurrently trigger Shutdown from multiple goroutines mid-flight.
		time.Sleep(2 * time.Millisecond)
		var shutWG sync.WaitGroup
		shutWG.Add(4)
		for range 4 {
			go func() {
				defer shutWG.Done()
				p.Shutdown()
			}()
		}

		wg.Wait()
		shutWG.Wait()

		c.Equal(unexpectedE.Load(), int64(0))

		// Every accepted future must have been drained and completed before Shutdown returned.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		for i, f := range accepted {
			if !f.Done() {
				c.True(false, fmt.Sprintf("accepted future %d was not done after Shutdown()", i))
				break
			}
			_, resErr := f.Result(ctx)
			if resErr != nil {
				c.True(false, fmt.Sprintf("accepted future %d failed: %v", i, resErr))
				break
			}
		}
		c.True(int64(len(accepted))+rejected.Load() == senders*perSender, "every Submit must either succeed or return ErrPoolClosed")
	})

	r.Run("zero goroutine leaks after Shutdown", func(c *drill.Check) {
		// Synchronous probe first so unimplemented methods skip cleanly.
		probe := NewPool[int](2, 4)
		pf, err := probe.Submit(func() (int, error) { return 1, nil })
		c.Equal(err, nil)
		_, _ = pf.Result(context.Background())
		probe.Shutdown()

		runtime.Gosched()
		time.Sleep(20 * time.Millisecond)
		baseline := runtime.NumGoroutine()

		p := NewPool[int](16, 32)
		for i := range 100 {
			idx := i
			_, submitErr := p.Submit(func() (int, error) {
				if idx%7 == 0 {
					panic("worker-leak-test-panic")
				}
				return idx, nil
			})
			c.Equal(submitErr, nil)
		}
		p.Shutdown()

		// Allow scheduled worker goroutines a brief moment to finish unwinding after wg.Done().
		deadline := time.Now().Add(500 * time.Millisecond)
		after := runtime.NumGoroutine()
		for after > baseline && time.Now().Before(deadline) {
			runtime.Gosched()
			time.Sleep(5 * time.Millisecond)
			after = runtime.NumGoroutine()
		}

		c.True(after <= baseline, fmt.Sprintf("goroutine leak detected: baseline=%d, after=%d", baseline, after))
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
