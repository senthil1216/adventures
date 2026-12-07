//go:build solution

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// Broker coordinates concurrent HTTP callers requesting telemetry windows
// with NAT-bound devices long-polling for commands and submitting results.
type Broker struct {
	pollTimeout time.Duration
	commands    chan Command
	mu          sync.Mutex
	waiters     map[string]chan []Record
	seq         atomic.Uint64
}

// NewBroker constructs a Broker with the given long-poll timeout.
// If pollTimeout <= 0, it defaults to 5 * time.Second.
func NewBroker(pollTimeout time.Duration) *Broker {
	if pollTimeout <= 0 {
		pollTimeout = 5 * time.Second
	}
	return &Broker{
		pollTimeout: pollTimeout,
		commands:    make(chan Command),
		waiters:     make(map[string]chan []Record),
	}
}

// Handler returns an http.Handler serving /data, /poll_for_command, and /submit_data.
func (b *Broker) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /data", b.handleData)
	mux.HandleFunc("GET /poll_for_command", b.handlePollForCommand)
	mux.HandleFunc("POST /submit_data", b.handleSubmitData)
	return mux
}

func (b *Broker) handleData(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	start, err := strconv.Atoi(q.Get("start"))
	if err != nil {
		http.Error(w, "invalid start parameter", http.StatusBadRequest)
		return
	}
	end, err := strconv.Atoi(q.Get("end"))
	if err != nil || end < start {
		http.Error(w, "invalid end parameter", http.StatusBadRequest)
		return
	}

	reqID := fmt.Sprintf("req-%d", b.seq.Add(1))
	mailbox := make(chan []Record, 1)

	// Register BEFORE dispatching so a fast device can never race ahead of registration.
	b.mu.Lock()
	b.waiters[reqID] = mailbox
	b.mu.Unlock()

	defer func() {
		b.mu.Lock()
		delete(b.waiters, reqID)
		b.mu.Unlock()
	}()

	timer := time.NewTimer(b.pollTimeout)
	defer timer.Stop()

	cmd := Command{
		RequestID: reqID,
		Start:     start,
		End:       end,
	}

	// Step 1: Hand off command to a polling device, respecting disconnect and timeout.
	select {
	case b.commands <- cmd:
	case <-r.Context().Done():
		return
	case <-timer.C:
		http.Error(w, "timed out waiting for device", http.StatusGatewayTimeout)
		return
	}

	// Step 2: Wait for the device to POST results into our private mailbox.
	select {
	case records := <-mailbox:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(DataPayload{
			RequestID: reqID,
			Records:   records,
		})
	case <-r.Context().Done():
		return
	case <-timer.C:
		http.Error(w, "timed out waiting for device response", http.StatusGatewayTimeout)
		return
	}
}

func (b *Broker) handlePollForCommand(w http.ResponseWriter, r *http.Request) {
	timer := time.NewTimer(b.pollTimeout)
	defer timer.Stop()

	select {
	case cmd := <-b.commands:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(cmd)
	case <-r.Context().Done():
		return
	case <-timer.C:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (b *Broker) handleSubmitData(w http.ResponseWriter, r *http.Request) {
	var payload DataPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.RequestID == "" {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	b.mu.Lock()
	mailbox, ok := b.waiters[payload.RequestID]
	if ok {
		delete(b.waiters, payload.RequestID)
	}
	b.mu.Unlock()

	if !ok {
		http.Error(w, "request expired or unknown", http.StatusGone)
		return
	}

	// Mailbox has capacity 1 and we removed it from waiters, so this never blocks.
	select {
	case mailbox <- payload.Records:
	default:
	}

	w.WriteHeader(http.StatusOK)
}
