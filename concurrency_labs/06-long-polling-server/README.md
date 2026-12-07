# Lab 06 — Long-Polling Matchmaker Server

## Background

Imagine managing a fleet of edge cameras or IoT devices sitting behind strict
corporate firewalls and carrier-grade NAT. Your cloud backend **cannot** open an
inbound TCP connection to a device — only the device can initiate outbound
HTTP requests to your server.

When an API user asks your server for telemetry (`GET /data?start=10&end=15`),
how do you fetch it from a NAT-bound device on demand without WebSockets or
external brokers?

**HTTP Long Polling (Matchmaker Pattern)**:

```text
  API Caller                       Broker (net/http)                  NAT Device
  ----------                       -----------------                  ----------
                                                               <--- GET /poll_for_command
                                                                    (blocks waiting for work)
  GET /data?start=10&end=15 --->
                                1. Create unique request_id
                                2. Create private mailbox (chan []Record, cap 1)
                                3. Register waiters[request_id] = mailbox
                                4. Push Command -> commands chan
                                                               ---> 200 OK {request_id, start, end}
                                5. select { mailbox, ctx.Done, timeout }
                                                               <--- POST /submit_data {request_id, records}
                                6. Lookup & remove waiters[request_id]
                                   (missing -> 410 Gone)
                                7. Non-blocking send -> mailbox
                                                               ---> 200 OK
  <--- 200 OK {request_id, records}
```

A naive implementation that shares a single global "latest result" variable or a
single response channel breaks immediately under concurrency: Caller A gets
Caller B's data (**crossed wires**), slow devices hang forever, or disconnected
clients leak entries in the server's map forever.

## Concurrency Concepts

- **Per-request buffered mailbox (`make(chan []Record, 1)`)**: Gives every
  in-flight HTTP caller a private, isolated delivery channel keyed by a unique
  `request_id` (zero crossed wires). Capacity `1` guarantees `POST /submit_data`
  never blocks even if the caller just timed out!
- **Register-before-dispatch invariant**: Always insert `waiters[request_id]`
  under `mu.Lock()` *before* pushing the `Command` onto the command channel;
  otherwise a fast device can `POST /submit_data` before the caller registers,
  causing a spurious `410 Gone`.
- **Timeout & client disconnect cleanup (`select` + `defer`)**: Combining
  `<-mailbox`, `<-r.Context().Done()`, and `<-timer.C` in a single `select`
  with a `defer` map deletion prevents goroutine leaks and memory leaks when
  callers disconnect or time out.
- **Pure Go stdlib `net/http` + `net/http/httptest`**: Each incoming HTTP
  request already runs in its own goroutine — no async frameworks or thread
  pools required.

## Your Task

Implement the `panic("TODO")` stubs in [server.go](server.go) using the shared
JSON types (`Record`, `Command`, `DataPayload`) defined in [main.go](main.go):

1. `NewBroker(pollTimeout time.Duration) *Broker`
   - Initializes the command channel, mutex-guarded waiters map, and atomic
     request-ID counter (defaulting `pollTimeout` to `5 * time.Second` if
     `<= 0`).
2. `(b *Broker) Handler() http.Handler`
   - **`GET /data?start=<int>&end=<int>`**
     - Parses `start` and `end` (HTTP `400` if missing, non-integer, or
       `end < start`).
     - Generates a unique `request_id`, creates a buffered `chan []Record` of
       size `1`, registers it in the mutex-guarded map, and cleans it up via
       `defer`.
     - Dispatches `Command{RequestID, Start, End}` on the command channel
       (respecting `r.Context().Done()` and `pollTimeout`).
     - Waits in `select` on the mailbox, `r.Context().Done()` (client
       disconnect), or `pollTimeout` (HTTP `504 Gateway Timeout`).
     - On success, returns HTTP `200 OK` with JSON
       `{"request_id": "...", "records": [...]}`.
   - **`GET /poll_for_command`**
     - Blocks in `select` on the command channel, `r.Context().Done()`, or
       `pollTimeout` (HTTP `204 No Content`).
     - On command received, returns HTTP `200 OK` with JSON
       `{"request_id": "...", "start": ..., "end": ...}`.
   - **`POST /submit_data`**
     - Decodes JSON `{"request_id": "...", "records": [...]}` (HTTP `400` on
       invalid JSON or empty `request_id`).
     - Atomically looks up and removes `request_id` from the waiters map; if
       not found (unknown, already answered, timed out, or caller disconnected),
       returns HTTP `410 Gone`.
     - Delivers `records` to the waiter's buffered mailbox without blocking and
       returns HTTP `200 OK`.

A complete `RunDevice(ctx context.Context, baseURL string)` client is already
provided in [main.go](main.go).

## Running

- **VS Code**: Press **`Cmd+Shift+B`** while viewing a file in this lab.
- **Run your implementation with the race detector**:
  ```sh
  go run -race ./concurrency_labs/06-long-polling-server
  ```
- **Run the reference solution with the race detector**:
  ```sh
  go run -race -tags solution ./concurrency_labs/06-long-polling-server
  ```

Before you fill in the stubs, running without `-tags solution` prints
`SKIP ... (TODO)` and exits `0`.

## Discussion

- **Why must the mailbox channel have buffer size `1` (not `0`)?**
  Between `POST /submit_data` releasing `b.mu` and sending on `ch`, the
  `GET /data` caller's timeout or context cancellation can win its `select` and
  return. If `ch` were unbuffered (`0`), `POST /submit_data` would block
  forever on `ch <- payload.Records` — a classic goroutine leak. With buffer
  size `1` and single-delivery map deletion, the send always completes
  immediately and the channel is garbage-collected.
- **Unbuffered vs. buffered `commands` channel**:
  An unbuffered `commands` channel acts as a direct handoff (rendezvous) between
  a caller and an actively polling device: if no device is online and the caller
  times out, no stale command lingers in a queue for a future device to waste
  work on. A bounded buffer smooths bursts when devices are briefly busy posting
  results. Either design satisfies the HTTP contract as long as both dispatch
  and wait respect `r.Context().Done()` and `pollTimeout`.
- **Why `defer delete(b.waiters, reqID)` AND deleting inside `/submit_data`?**
  Deleting inside `/submit_data` guarantees at-most-once delivery (a duplicate
  POST returns `410 Gone`). The `defer` in `/data` guarantees cleanup on timeout
  or client disconnect so the map never grows without bound.

## Stretch Goals

1. **Multi-tenant device routing**: Add a `device_id` query parameter so callers
   target a specific camera (`GET /data?device_id=cam-1&start=0&end=5`) instead
   of any available device.
2. **Graceful broker shutdown**: Add `(b *Broker) Close()` that cancels all
   in-flight long-polls with `503 Service Unavailable` so `http.Server.Shutdown`
   completes immediately instead of waiting for `pollTimeout`.
3. **Metrics endpoint**: Expose `GET /stats` returning live counts of pending
   waiters, completed requests, timeouts (`504`), and late submissions (`410`).
