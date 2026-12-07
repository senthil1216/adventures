package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

func recordPeak(peak *atomic.Int64, current int64) {
	for {
		prev := peak.Load()
		if current <= prev {
			return
		}
		if peak.CompareAndSwap(prev, current) {
			return
		}
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func main() {
	r := &drill.Runner{}

	r.Run("empty input returns non-nil empty map", func(c *drill.Check) {
		noop := func(ctx context.Context, url string) (string, error) {
			return "", nil
		}

		gotNil := Crawl(context.Background(), nil, 4, time.Second, noop)
		c.True(gotNil != nil, "Crawl(nil) returned nil map; want empty non-nil map")
		c.Equal(len(gotNil), 0)

		gotEmpty := Crawl(context.Background(), []string{}, 4, time.Second, noop)
		c.True(gotEmpty != nil, "Crawl([]string{}) returned nil map; want empty non-nil map")
		c.Equal(len(gotEmpty), 0)
	})

	r.Run("bounded concurrency and real overlap (20 URLs, max=4)", func(c *drill.Check) {
		const (
			numURLs        = 20
			maxConcurrency = 4
			latency        = 25 * time.Millisecond
		)

		urls := make([]string, numURLs)
		for i := range urls {
			urls[i] = fmt.Sprintf("https://example.com/page/%02d", i)
		}

		var inFlight atomic.Int64
		var peakInFlight atomic.Int64
		var totalCalls atomic.Int64

		fetch := func(ctx context.Context, url string) (string, error) {
			totalCalls.Add(1)
			cur := inFlight.Add(1)
			recordPeak(&peakInFlight, cur)
			defer inFlight.Add(-1)

			if err := sleepWithContext(ctx, latency); err != nil {
				return "", err
			}
			return "body:" + url, nil
		}

		start := time.Now()
		results := Crawl(context.Background(), urls, maxConcurrency, 2*time.Second, fetch)
		elapsed := time.Since(start)

		c.Equal(len(results), numURLs)
		c.Equal(totalCalls.Load(), int64(numURLs))
		c.Equal(inFlight.Load(), int64(0))

		peak := peakInFlight.Load()
		c.True(peak <= maxConcurrency, fmt.Sprintf("peak in-flight = %d, exceeds maxConcurrency %d", peak, maxConcurrency))
		c.True(peak > 1, fmt.Sprintf("peak in-flight = %d, expected real concurrency (> 1)", peak))

		// Sequential execution would take 20 * 25ms = 500ms; 4 workers take ~125ms.
		sequentialFloor := time.Duration(numURLs) * latency
		ceiling := sequentialFloor * 80 / 100 // 400ms
		c.True(elapsed < ceiling, fmt.Sprintf("elapsed %v >= %v (no real parallel overlap)", elapsed, ceiling))

		for _, u := range urls {
			res, ok := results[u]
			c.True(ok, fmt.Sprintf("missing result for %s", u))
			if ok {
				c.True(res.Err == nil, fmt.Sprintf("unexpected error for %s: %v", u, res.Err))
				c.Equal(res.Body, "body:"+u)
			}
		}
	})

	r.Run("per-URL timeout and error isolation", func(c *drill.Check) {
		errBoom := errors.New("upstream 500")
		const perURLTimeout = 45 * time.Millisecond

		urls := []string{
			"https://fast.example/1",
			"https://fast.example/2",
			"https://slow.example/1",
			"https://fail.example/1",
			"https://fast.example/3",
			"https://slow.example/2",
			"https://fail.example/2",
			"https://fast.example/4",
		}

		fetch := func(ctx context.Context, url string) (string, error) {
			switch {
			case strings.Contains(url, "slow"):
				if err := sleepWithContext(ctx, 500*time.Millisecond); err != nil {
					return "", err
				}
				return "too-slow", nil
			case strings.Contains(url, "fail"):
				if err := sleepWithContext(ctx, 5*time.Millisecond); err != nil {
					return "", err
				}
				return "", errBoom
			default:
				if err := sleepWithContext(ctx, 5*time.Millisecond); err != nil {
					return "", err
				}
				return "ok:" + url, nil
			}
		}

		start := time.Now()
		results := Crawl(context.Background(), urls, 4, perURLTimeout, fetch)
		elapsed := time.Since(start)

		c.Equal(len(results), len(urls))
		c.True(elapsed < 350*time.Millisecond, fmt.Sprintf("elapsed %v; slow URLs did not time out promptly", elapsed))

		for _, u := range urls {
			res, ok := results[u]
			c.True(ok, fmt.Sprintf("missing result for %s", u))
			if !ok {
				continue
			}
			switch {
			case strings.Contains(u, "slow"):
				c.True(errors.Is(res.Err, context.DeadlineExceeded),
					fmt.Sprintf("slow URL %s: got err %v, want context.DeadlineExceeded", u, res.Err))
			case strings.Contains(u, "fail"):
				c.True(errors.Is(res.Err, errBoom),
					fmt.Sprintf("failing URL %s: got err %v, want %v", u, res.Err, errBoom))
			default:
				c.True(res.Err == nil, fmt.Sprintf("fast URL %s: unexpected err %v", u, res.Err))
				c.Equal(res.Body, "ok:"+u)
			}
		}
	})

	r.Run("parent cancellation stops promptly with no leaked goroutines", func(c *drill.Check) {
		// Synchronous probe on the main goroutine so an unimplemented TODO
		// panics cleanly here instead of inside a child goroutine.
		noop := func(ctx context.Context, url string) (string, error) { return "", nil }
		_ = Crawl(context.Background(), nil, 1, time.Second, noop)

		const numURLs = 30
		urls := make([]string, numURLs)
		for i := range urls {
			urls[i] = fmt.Sprintf("https://cancel.example/%02d", i)
		}

		// Already-canceled context must start zero fetches.
		canceledCtx, cancelImmediate := context.WithCancel(context.Background())
		cancelImmediate()
		var immediateCalls atomic.Int64
		_ = Crawl(canceledCtx, urls, 4, time.Second, func(ctx context.Context, url string) (string, error) {
			immediateCalls.Add(1)
			return "", ctx.Err()
		})
		c.Equal(immediateCalls.Load(), int64(0))

		// Cancel parent mid-crawl while 4 slow fetches are in flight.
		parentCtx, cancel := context.WithCancel(context.Background())
		defer cancel()

		var inFlight atomic.Int64
		var started atomic.Int64
		allSlotsBusy := make(chan struct{})
		var busyOnce atomic.Bool

		fetch := func(ctx context.Context, url string) (string, error) {
			started.Add(1)
			cur := inFlight.Add(1)
			defer inFlight.Add(-1)

			if cur >= 4 && busyOnce.CompareAndSwap(false, true) {
				close(allSlotsBusy)
			}

			if err := sleepWithContext(ctx, 2*time.Second); err != nil {
				return "", err
			}
			return "done", nil
		}

		done := make(chan map[string]FetchResult, 1)
		start := time.Now()
		go func() {
			done <- Crawl(parentCtx, urls, 4, 5*time.Second, fetch)
		}()

		// Wait until all 4 workers are active (or fallback after 100ms), then cancel.
		select {
		case <-allSlotsBusy:
		case <-time.After(100 * time.Millisecond):
		}
		cancel()

		select {
		case <-done:
			elapsed := time.Since(start)
			c.True(elapsed < 500*time.Millisecond, fmt.Sprintf("Crawl took %v after cancel; expected prompt return", elapsed))
			c.Equal(inFlight.Load(), int64(0))
			c.True(started.Load() < numURLs, fmt.Sprintf("started %d/%d URLs; expected remaining work to be skipped", started.Load(), numURLs))
		case <-time.After(2 * time.Second):
			c.True(false, "Crawl hung for >2s after parent context cancellation")
		}
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
