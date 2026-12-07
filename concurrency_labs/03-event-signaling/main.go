package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

func main() {
	var r drill.Runner

	r.Run("Latch: timeout, second Set ignored, 50 concurrent waiters, late waiter", func(c *drill.Check) {
		// Synchronous probe on main goroutine so any TODO panic is caught cleanly.
		probe := NewLatch[int]()
		_ = probe.IsSet()
		probeCtx, probeCancel := context.WithTimeout(context.Background(), time.Millisecond)
		_, _ = probe.Wait(probeCtx)
		probeCancel()
		_ = probe.Set(1)
		_, _ = probe.Wait(context.Background())

		l := NewLatch[string]()
		c.True(!l.IsSet(), "new latch should not be set")

		// Timeout before Set.
		timeoutCtx, cancelTimeout := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancelTimeout()
		got, err := l.Wait(timeoutCtx)
		c.Equal(got, "")
		c.True(errors.Is(err, context.DeadlineExceeded), fmt.Sprintf("expected DeadlineExceeded, got %v", err))
		c.True(!l.IsSet(), "latch should still be unset after timed-out Wait")

		// Spawn 50 concurrent waiters.
		const numWaiters = 50
		type waitResult struct {
			val string
			err error
		}
		results := make([]waitResult, numWaiters)
		var started sync.WaitGroup
		var done sync.WaitGroup
		started.Add(numWaiters)
		done.Add(numWaiters)

		waitCtx, cancelWait := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelWait()

		for i := range numWaiters {
			go func(idx int) {
				defer done.Done()
				started.Done()
				v, e := l.Wait(waitCtx)
				results[idx] = waitResult{val: v, err: e}
			}(i)
		}

		// Give waiters a moment to park inside Wait.
		started.Wait()
		time.Sleep(10 * time.Millisecond)

		// First Set wins; second Set is ignored.
		c.True(l.Set("configured"), "first Set must return true")
		c.True(!l.Set("overwritten"), "second Set must return false")
		c.True(l.IsSet(), "IsSet must return true after Set")

		done.Wait()
		for i, res := range results {
			c.True(res.err == nil, fmt.Sprintf("waiter %d got unexpected error: %v", i, res.err))
			c.Equal(res.val, "configured")
		}

		// Late waiter immediately observes the latched value.
		lateCtx, cancelLate := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancelLate()
		lateVal, lateErr := l.Wait(lateCtx)
		c.True(lateErr == nil, fmt.Sprintf("late waiter got unexpected error: %v", lateErr))
		c.Equal(lateVal, "configured")

		// Concurrent Set race: exactly one caller wins.
		raceLatch := NewLatch[int]()
		const numSetters = 20
		var wins atomic.Int64
		var winnerVal atomic.Int64
		var setWG sync.WaitGroup
		setWG.Add(numSetters)
		for i := 1; i <= numSetters; i++ {
			go func(v int) {
				defer setWG.Done()
				if raceLatch.Set(v) {
					wins.Add(1)
					winnerVal.Store(int64(v))
				}
			}(i)
		}
		setWG.Wait()
		c.Equal(wins.Load(), int64(1))
		gotWin, errWin := raceLatch.Wait(context.Background())
		c.True(errWin == nil, fmt.Sprintf("raceLatch Wait error: %v", errWin))
		c.Equal(gotWin, int(winnerVal.Load()))
	})

	r.Run("Broadcaster: 30 subscribers (early + mid-stream), 200 values, timeout preserves cursor", func(c *drill.Check) {
		// Synchronous probe on main goroutine so any TODO panic is caught cleanly.
		probe := NewBroadcaster[int]()
		pSub := probe.Subscribe()
		probeCtx, probeCancel := context.WithTimeout(context.Background(), time.Millisecond)
		_, _ = probe.Wait(probeCtx, pSub)
		probeCancel()
		probe.Publish(42)
		_, _ = probe.Wait(context.Background(), pSub)

		// Verify Wait timeout does not advance the subscriber's cursor.
		bTimeout := NewBroadcaster[int]()
		tSub := bTimeout.Subscribe()
		shortCtx, cancelShort := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancelShort()
		_, err := bTimeout.Wait(shortCtx, tSub)
		c.True(errors.Is(err, context.DeadlineExceeded), fmt.Sprintf("expected DeadlineExceeded, got %v", err))

		bTimeout.Publish(100)
		bTimeout.Publish(200)
		v1, err1 := bTimeout.Wait(context.Background(), tSub)
		v2, err2 := bTimeout.Wait(context.Background(), tSub)
		c.True(err1 == nil && err2 == nil, fmt.Sprintf("unexpected errors after timeout: %v, %v", err1, err2))
		c.Equal(v1, 100)
		c.Equal(v2, 200)

		// Stress test: 30 subscribers (15 early + 15 mid-stream), 4 publishers emitting 200 values.
		const (
			numEarly      = 15
			numMid        = 15
			numPublishers = 4
			perPublisher  = 50
			totalValues   = numPublishers * perPublisher
			sentinel      = -1
		)

		b := NewBroadcaster[int]()

		earlySubs := make([]*Subscriber[int], numEarly)
		for i := range numEarly {
			earlySubs[i] = b.Subscribe()
		}

		type subResult struct {
			vals []int
			err  error
		}
		earlyResults := make([]subResult, numEarly)
		midResults := make([]subResult, numMid)

		streamCtx, cancelStream := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelStream()

		var subsDone sync.WaitGroup
		subsDone.Add(numEarly + numMid)

		consume := func(sub *Subscriber[int], dst *subResult) {
			defer subsDone.Done()
			var got []int
			for {
				v, err := b.Wait(streamCtx, sub)
				if err != nil {
					dst.vals = got
					dst.err = err
					return
				}
				if v == sentinel {
					dst.vals = got
					return
				}
				got = append(got, v)
			}
		}

		for i := range numEarly {
			go consume(earlySubs[i], &earlyResults[i])
		}

		// Launch publishers emitting 200 unique values in total.
		var pubsDone sync.WaitGroup
		pubsDone.Add(numPublishers)
		for p := range numPublishers {
			go func(pubID int) {
				defer pubsDone.Done()
				base := pubID * perPublisher
				for j := range perPublisher {
					b.Publish(base + j)
					if j%5 == 0 {
						time.Sleep(150 * time.Microsecond)
					}
				}
			}(p)
		}

		// Launch 15 mid-stream subscribers while publishers are emitting.
		var midSubscribed sync.WaitGroup
		midSubscribed.Add(numMid)
		for i := range numMid {
			go func(idx int) {
				time.Sleep(time.Duration(idx+1) * 150 * time.Microsecond)
				sub := b.Subscribe()
				midSubscribed.Done()
				consume(sub, &midResults[idx])
			}(i)
		}

		// Wait until all 200 values are published and every mid-stream subscriber
		// has registered, then publish the end-of-stream sentinel.
		pubsDone.Wait()
		midSubscribed.Wait()
		b.Publish(sentinel)

		subsDone.Wait()

		// Validate early subscribers: all 15 must see the exact same 200-item sequence
		// containing every value 0..199 exactly once.
		for i, res := range earlyResults {
			c.True(res.err == nil, fmt.Sprintf("early subscriber %d error: %v", i, res.err))
			c.Equal(len(res.vals), totalValues)
		}

		if len(earlyResults[0].vals) == totalValues {
			canonical := earlyResults[0].vals

			// Check canonical contains 0..199 with no duplicates or missing values.
			seen := make([]bool, totalValues)
			allValid := true
			for _, v := range canonical {
				if v < 0 || v >= totalValues || seen[v] {
					allValid = false
					break
				}
				seen[v] = true
			}
			c.True(allValid, "canonical published sequence must contain each value 0..199 exactly once")

			for i := 1; i < numEarly; i++ {
				c.True(slices.Equal(earlyResults[i].vals, canonical),
					fmt.Sprintf("early subscriber %d observed different order than subscriber 0", i))
			}

			// Every mid-stream subscriber must observe an exact suffix of canonical.
			for i, res := range midResults {
				c.True(res.err == nil, fmt.Sprintf("mid-stream subscriber %d error: %v", i, res.err))
				n := len(res.vals)
				c.True(n <= totalValues, fmt.Sprintf("mid-stream subscriber %d got %d > %d values", i, n, totalValues))
				if n <= totalValues {
					wantSuffix := canonical[totalValues-n:]
					c.True(slices.Equal(res.vals, wantSuffix),
						fmt.Sprintf("mid-stream subscriber %d did not receive exact suffix of stream", i))
				}
			}
		}
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
