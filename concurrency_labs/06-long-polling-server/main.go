package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"time"

	"github.com/senthil1216/adventures/internal/drill"
)

// Record represents a single deterministic telemetry reading for a timestamp.
type Record struct {
	Timestamp int    `json:"timestamp"`
	Value     string `json:"value"`
}

// Command is delivered to a long-polling device via GET /poll_for_command.
type Command struct {
	RequestID string `json:"request_id"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
}

// DataPayload is the JSON payload for both POST /submit_data and GET /data responses.
type DataPayload struct {
	RequestID string   `json:"request_id"`
	Records   []Record `json:"records"`
}

// expectedRecords generates the deterministic records for [start, end].
func expectedRecords(start, end int) []Record {
	records := make([]Record, 0, end-start+1)
	for ts := start; ts <= end; ts++ {
		records = append(records, Record{
			Timestamp: ts,
			Value:     fmt.Sprintf("reading-%d", ts),
		})
	}
	return records
}

// RunDevice simulates a NAT-bound camera/IoT device that continuously long-polls
// GET /poll_for_command, generates deterministic records for [start, end], and
// submits them back via POST /submit_data until ctx is canceled.
func RunDevice(ctx context.Context, baseURL string) {
	client := &http.Client{}

	for ctx.Err() == nil {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/poll_for_command", nil)
		if err != nil {
			return
		}

		resp, err := client.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
			continue
		}

		if resp.StatusCode == http.StatusNoContent {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			continue
		}

		if resp.StatusCode != http.StatusOK {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			time.Sleep(10 * time.Millisecond)
			continue
		}

		var cmd Command
		decErr := json.NewDecoder(resp.Body).Decode(&cmd)
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if decErr != nil {
			continue
		}

		payload := DataPayload{
			RequestID: cmd.RequestID,
			Records:   expectedRecords(cmd.Start, cmd.End),
		}
		body, err := json.Marshal(payload)
		if err != nil {
			continue
		}

		postReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/submit_data", bytes.NewReader(body))
		if err != nil {
			return
		}
		postReq.Header.Set("Content-Type", "application/json")

		postResp, err := client.Do(postReq)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			continue
		}
		_, _ = io.Copy(io.Discard, postResp.Body)
		_ = postResp.Body.Close()
	}
}

func main() {
	var r drill.Runner

	r.Run("single request/response round-trip", func(c *drill.Check) {
		broker := NewBroker(2 * time.Second)
		handler := broker.Handler()

		srv := httptest.NewServer(handler)
		devCtx, cancelDev := context.WithCancel(context.Background())
		var devWG sync.WaitGroup
		devWG.Add(1)
		go func() {
			defer devWG.Done()
			RunDevice(devCtx, srv.URL)
		}()
		defer func() {
			cancelDev()
			devWG.Wait()
			srv.Close()
		}()

		resp, err := srv.Client().Get(srv.URL + "/data?start=10&end=13")
		c.Equal(err, nil)
		if err != nil {
			return
		}
		defer resp.Body.Close()

		c.Equal(resp.StatusCode, http.StatusOK)

		var got DataPayload
		c.Equal(json.NewDecoder(resp.Body).Decode(&got), nil)
		c.True(got.RequestID != "", "expected non-empty request_id")
		c.Equal(got.Records, expectedRecords(10, 13))
	})

	r.Run("stress: 40 concurrent callers, 2 devices, zero crossed wires", func(c *drill.Check) {
		broker := NewBroker(3 * time.Second)
		handler := broker.Handler()

		srv := httptest.NewServer(handler)
		devCtx, cancelDev := context.WithCancel(context.Background())
		var devWG sync.WaitGroup
		for range 2 {
			devWG.Add(1)
			go func() {
				defer devWG.Done()
				RunDevice(devCtx, srv.URL)
			}()
		}
		defer func() {
			cancelDev()
			devWG.Wait()
			srv.Close()
		}()

		const callers = 40
		type callResult struct {
			status  int
			payload DataPayload
			err     error
		}
		results := make([]callResult, callers)

		client := &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				MaxIdleConnsPerHost: callers,
			},
		}

		var wg sync.WaitGroup
		wg.Add(callers)
		for i := range callers {
			go func(idx int) {
				defer wg.Done()
				start := idx * 10
				end := start + 5
				url := fmt.Sprintf("%s/data?start=%d&end=%d", srv.URL, start, end)

				resp, err := client.Get(url)
				if err != nil {
					results[idx].err = err
					return
				}
				defer resp.Body.Close()

				results[idx].status = resp.StatusCode
				if resp.StatusCode == http.StatusOK {
					results[idx].err = json.NewDecoder(resp.Body).Decode(&results[idx].payload)
				} else {
					_, _ = io.Copy(io.Discard, resp.Body)
				}
			}(i)
		}
		wg.Wait()

		seenIDs := make(map[string]bool, callers)
		for i := range callers {
			res := results[i]
			if res.err != nil {
				c.True(false, fmt.Sprintf("caller %d failed: %v", i, res.err))
				continue
			}
			if res.status != http.StatusOK {
				c.True(false, fmt.Sprintf("caller %d got HTTP %d, want 200", i, res.status))
				continue
			}

			start := i * 10
			end := start + 5
			want := expectedRecords(start, end)
			c.Equal(res.payload.Records, want)
			c.True(res.payload.RequestID != "", fmt.Sprintf("caller %d got empty request_id", i))
			c.True(!seenIDs[res.payload.RequestID], fmt.Sprintf("duplicate request_id %q", res.payload.RequestID))
			seenIDs[res.payload.RequestID] = true
		}
	})

	r.Run("timeout returns 504 when no device is running", func(c *drill.Check) {
		broker := NewBroker(120 * time.Millisecond)
		handler := broker.Handler()

		srv := httptest.NewServer(handler)
		defer srv.Close()

		resp, err := srv.Client().Get(srv.URL + "/data?start=1&end=3")
		c.Equal(err, nil)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)

		c.Equal(resp.StatusCode, http.StatusGatewayTimeout)
	})

	r.Run("poll_for_command returns 204 on idle timeout", func(c *drill.Check) {
		broker := NewBroker(100 * time.Millisecond)
		handler := broker.Handler()

		srv := httptest.NewServer(handler)
		defer srv.Close()

		resp, err := srv.Client().Get(srv.URL + "/poll_for_command")
		c.Equal(err, nil)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, resp.Body)

		c.Equal(resp.StatusCode, http.StatusNoContent)
	})

	r.Run("late or unknown submit_data returns 410 Gone", func(c *drill.Check) {
		broker := NewBroker(150 * time.Millisecond)
		handler := broker.Handler()

		srv := httptest.NewServer(handler)
		defer srv.Close()

		// 1. Unknown request_id -> 410 Gone.
		unknownBody, _ := json.Marshal(DataPayload{
			RequestID: "req-does-not-exist",
			Records:   expectedRecords(1, 2),
		})
		resp, err := srv.Client().Post(srv.URL+"/submit_data", "application/json", bytes.NewReader(unknownBody))
		c.Equal(err, nil)
		if err != nil {
			return
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		c.Equal(resp.StatusCode, http.StatusGone)

		// 2. Real request picked up by a slow device, caller times out (504),
		//    then device submits late -> must return 410 Gone.
		dataDone := make(chan int, 1)
		go func() {
			dResp, dErr := srv.Client().Get(srv.URL + "/data?start=5&end=6")
			if dErr != nil {
				dataDone <- 0
				return
			}
			_, _ = io.Copy(io.Discard, dResp.Body)
			_ = dResp.Body.Close()
			dataDone <- dResp.StatusCode
		}()

		pollResp, err := srv.Client().Get(srv.URL + "/poll_for_command")
		c.Equal(err, nil)
		if err != nil {
			return
		}
		var cmd Command
		c.Equal(pollResp.StatusCode, http.StatusOK)
		c.Equal(json.NewDecoder(pollResp.Body).Decode(&cmd), nil)
		_ = pollResp.Body.Close()

		// Wait until the caller actually timed out with 504 (and cleaned up its waiter).
		c.Equal(<-dataDone, http.StatusGatewayTimeout)

		lateBody, _ := json.Marshal(DataPayload{
			RequestID: cmd.RequestID,
			Records:   expectedRecords(cmd.Start, cmd.End),
		})
		lateResp, err := srv.Client().Post(srv.URL+"/submit_data", "application/json", bytes.NewReader(lateBody))
		c.Equal(err, nil)
		if err != nil {
			return
		}
		_, _ = io.Copy(io.Discard, lateResp.Body)
		_ = lateResp.Body.Close()
		c.Equal(lateResp.StatusCode, http.StatusGone)
	})

	r.Run("client disconnect cleans up waiter (410 Gone on late submit)", func(c *drill.Check) {
		broker := NewBroker(2 * time.Second)
		handler := broker.Handler()

		srv := httptest.NewServer(handler)
		defer srv.Close()

		reqCtx, cancelReq := context.WithCancel(context.Background())
		reqDone := make(chan error, 1)
		go func() {
			req, _ := http.NewRequestWithContext(reqCtx, http.MethodGet, srv.URL+"/data?start=1&end=2", nil)
			resp, err := srv.Client().Do(req)
			if resp != nil {
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
			}
			reqDone <- err
		}()

		// Pull the command so we know its real request_id.
		pollResp, err := srv.Client().Get(srv.URL + "/poll_for_command")
		c.Equal(err, nil)
		if err != nil {
			cancelReq()
			<-reqDone
			return
		}
		var cmd Command
		c.Equal(pollResp.StatusCode, http.StatusOK)
		c.Equal(json.NewDecoder(pollResp.Body).Decode(&cmd), nil)
		_ = pollResp.Body.Close()

		// Disconnect the caller before any data is submitted.
		cancelReq()
		<-reqDone

		// Give the server handler a brief moment to observe r.Context().Done() and run defer cleanup.
		time.Sleep(60 * time.Millisecond)

		body, _ := json.Marshal(DataPayload{
			RequestID: cmd.RequestID,
			Records:   expectedRecords(cmd.Start, cmd.End),
		})
		postResp, postErr := srv.Client().Post(srv.URL+"/submit_data", "application/json", bytes.NewReader(body))
		c.Equal(postErr, nil)
		if postErr != nil {
			return
		}
		_, _ = io.Copy(io.Discard, postResp.Body)
		_ = postResp.Body.Close()
		c.Equal(postResp.StatusCode, http.StatusGone)
	})

	r.Summary()
	if r.HasFailures() {
		os.Exit(1)
	}
}
