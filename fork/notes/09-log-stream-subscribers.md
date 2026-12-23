# 09 - a log stream subscriber never blocks the server

## Problem

Since note 07 the log streams `/v1/log/audit` and `/v1/log/error` deliver
their events. The independent review before `2025-03-12T09-35-18Z.aursu.2`
found that they were delivered from the goroutine that logged the event,
straight to the subscriber's connection (`api.Multicast` -> the response
writer), with no lock and no deadline. In `aursu.1` the events were dropped
before they reached the connection, so neither defect showed.

1. **Concurrent events broke the stream.** Two requests that log at the same
   time (key create, import, delete) wrote to one HTTP/2 response from two
   goroutines: `go test -race` reported data races, and with 16 concurrent
   creates a subscriber received 3 to 15 of 640 events, some cut in half.
   The error stream was serialized by its `slog` handler and not affected.
2. **A subscriber that stops reading blocked requests.** Once the
   connection's buffers were full, the next write blocked the goroutine
   that logged: a key create (the key was created, the client got no
   answer), and every request that logged an error, behind the `slog`
   handler's mutex. Any identity whose policy allows `/v1/log/*` could do
   that, also by accident, e.g. a `kes log` whose network went away.

## Change

`internal/api` `Subscriber`, one per client of a stream:

- The goroutines that log add it to the stream's `Multicast` and its
  `Write` queues a copy of the event and returns at once. It never blocks
  and never fails.
- The client's handler (`logAudit`, `logError`) runs `Serve`, the only
  goroutine that writes to that client: one event at a time, in queue
  order.
- A client that falls `SubscriberQueue` (1024) events behind, or whose
  write takes longer than `SubscriberWriteTimeout` (10 s), is disconnected:
  its stream ends. Events are not dropped silently from a stream that stays
  open.
- `Serve` sets the write deadline before each write and clears it after.
  On HTTP/2 a deadline that passes resets the stream even while nothing is
  written, so without the clear an idle stream would close 10 s after its
  last event.
- `eventCounterWriter` (`internal/metric`) gets `Unwrap`, so that
  `http.ResponseController` reaches the connection's write deadline
  through it.

## Why not the obvious alternatives

- **A mutex around the writes.** It fixes the races but not the block: the
  request goroutine would still wait for the slowest subscriber.
- **A write deadline alone.** A stalled client would still hold every
  request that logs for up to the deadline, once per event.
- **Drop events and keep the stream open.** A subscriber could not tell a
  quiet server from a lossy stream; a closed stream is visible, and
  `kes log` can reconnect.

## Tests

On the build host, `golang:1.27.5`:

- `TestLogStreamConcurrentEvents` (`log_streams_test.go`): 16 goroutines
  create 640 keys; the subscriber must receive every event. On `fork` it
  receives 3 to 5 of them, or nothing within 30 s.
- `TestLogStreamStalledSubscriber`: a subscriber on its own connection with
  a 64 KiB HTTP/2 receive buffer never reads; 2000 key creates must go on.
  On `fork` creation stops after 298 keys.
- `TestSubscriberOverflow`, `TestSubscriberDeadline` (`internal/api`): a
  client that does not read never blocks `Multicast.Write`, `Serve` returns
  when the queue overflows, each write has a deadline that is cleared
  afterwards.
- Not committed (13 s): an audit stream idle for 13 s still delivers the
  next event; with the deadline not cleared it ends after the first.
- `go test -race` on both packages, `go build`, `go vet`, `go test ./...`,
  `gofmt`, golangci-lint v2.15.0 (0 issues).
