//go:build solution

package main

import (
	"context"
	"sync"
	"time"
)

// FetchFunc fetches a single URL respecting the provided context for
// cancellation and deadlines.
type FetchFunc func(ctx context.Context, url string) (string, error)

// FetchResult holds the outcome of fetching one URL.
type FetchResult struct {
	Body string
	Err  error
}

// Crawl fetches all urls concurrently with bounded concurrency, per-URL
// timeouts, error isolation, and leak-free parent cancellation.
func Crawl(
	ctx context.Context,
	urls []string,
	maxConcurrency int,
	perURLTimeout time.Duration,
	fetch FetchFunc,
) map[string]FetchResult {
	results := make(map[string]FetchResult, len(urls))
	if len(urls) == 0 {
		return results
	}
	if maxConcurrency <= 0 {
		maxConcurrency = 1
	}

	sem := make(chan struct{}, maxConcurrency)
	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)

loop:
	for _, rawURL := range urls {
		// Check cancellation before attempting to acquire a slot.
		if ctx.Err() != nil {
			break
		}

		// Wait for either a semaphore slot or parent cancellation.
		select {
		case <-ctx.Done():
			break loop
		case sem <- struct{}{}:
		}

		// Re-check in case both cases in select were ready simultaneously.
		if ctx.Err() != nil {
			<-sem
			break
		}

		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			defer func() { <-sem }()

			fetchCtx := ctx
			var cancel context.CancelFunc
			if perURLTimeout > 0 {
				fetchCtx, cancel = context.WithTimeout(ctx, perURLTimeout)
				defer cancel()
			}

			body, err := fetch(fetchCtx, u)

			mu.Lock()
			results[u] = FetchResult{Body: body, Err: err}
			mu.Unlock()
		}(rawURL)
	}

	wg.Wait()
	return results
}
