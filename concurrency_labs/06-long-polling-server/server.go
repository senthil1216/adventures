//go:build !solution

package main

import (
	"net/http"
	"time"
)

// Broker coordinates concurrent HTTP callers requesting telemetry windows
// (GET /data) with NAT-bound devices long-polling for work
// (GET /poll_for_command and POST /submit_data).
//
// Shared JSON payload types (Record, Command, DataPayload) are defined in main.go.
type Broker struct {
	// TODO: Add fields for pollTimeout, the command channel,
	// a mutex-guarded waiters map (request_id -> chan []Record),
	// and an atomic sequence counter for generating unique request IDs.
}

// NewBroker constructs a Broker with the given long-poll timeout.
// If pollTimeout <= 0, it defaults to 5 * time.Second.
func NewBroker(pollTimeout time.Duration) *Broker {
	panic("TODO")
}

// Handler returns an http.Handler implementing:
//
//   - GET /data?start=<int>&end=<int>
//     Registers a private buffered mailbox (cap 1) under a unique request_id,
//     dispatches Command{RequestID, Start, End}, and selects on the mailbox,
//     r.Context().Done(), or pollTimeout (HTTP 504). Cleans up via defer.
//     Returns HTTP 200 JSON: {"request_id": ..., "records": [...]}.
//
//   - GET /poll_for_command
//     Blocks in select on the command channel, r.Context().Done(), or
//     pollTimeout (HTTP 204 No Content).
//     Returns HTTP 200 JSON: {"request_id": ..., "start": ..., "end": ...}.
//
//   - POST /submit_data
//     Decodes JSON {"request_id": ..., "records": [...]}, atomically looks up
//     and removes the pending waiter; returns HTTP 410 Gone if missing, or
//     delivers without blocking and returns HTTP 200 OK.
func (b *Broker) Handler() http.Handler {
	panic("TODO")
}
