//go:build !solution

package main

import (
	"context"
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

// Crawl fetches all urls concurrently while enforcing bounded concurrency,
// per-URL timeouts, error isolation, and leak-free parent cancellation.
//
// Requirements:
//   - If urls is empty, return an empty non-nil map immediately.
//   - At most maxConcurrency calls to fetch may be in flight at any instant.
//     If maxConcurrency <= 0, treat it as 1.
//   - When perURLTimeout > 0, each URL fetch must run under its own derived
//     context.WithTimeout(ctx, perURLTimeout), and its cancel func must always
//     be called (defer cancel()) to avoid leaking timers.
//   - Errors or timeouts from one URL must be recorded in its FetchResult
//     without canceling or aborting sibling URLs.
//   - If the parent ctx is canceled, stop scheduling remaining URLs and wait
//     for all in-flight goroutines to finish (wg.Wait()) before returning so
//     zero goroutines leak.
//
// Hints:
//   - A buffered channel `sem := make(chan struct{}, maxConcurrency)` makes a
//     clean semaphore: acquire with `select { case <-ctx.Done(): ... case sem <- struct{}{}: }`
//     before spawning each goroutine, and `defer func() { <-sem }()` inside.
//   - Protect writes to the results map with a sync.Mutex.
func Crawl(
	ctx context.Context,
	urls []string,
	maxConcurrency int,
	perURLTimeout time.Duration,
	fetch FetchFunc,
) map[string]FetchResult {
	panic("TODO")
}
