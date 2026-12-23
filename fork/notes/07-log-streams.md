# 07 - the log streams `/v1/log/audit` and `/v1/log/error` deliver events

## Problem

A client subscribed to `/v1/log/audit` or `/v1/log/error` (`kes log`, kms-go
`Client.AuditLog` and `Client.ErrorLog`) received nothing, while the same
events went to the server's stdout and stderr. Found live on
`2025-03-12T09-35-18Z.aursu.1` in the docs audit (kes-docs note 08). Two
defects, both inherited from upstream:

1. **The events were dropped.** Both routes wrap the response writer in
   `eventCounterWriter` (`internal/metric`), which counts the events for the
   Prometheus metrics. Its `Write` incremented the counter and returned
   `len(p), nil` without writing to the client. Every event was counted and
   thrown away.
2. **The response came only with the first event.** The handlers wrote the
   status line but did not flush it, so the client's `AuditLog` / `ErrorLog`
   call blocked until the first event, and a server shutdown waited for those
   subscribers.

## Change

- `eventCounterWriter.Write` counts the event and passes the write on to the
  client.
- `logError` and `logAudit` flush the response after `WriteHeader`.

## The response time of an audit event in nanoseconds

The audit event's `response.time` was the response time in milliseconds
(`audit.go`, `Milliseconds()`), its comment in `internal/api` said
microseconds, and kms-go `AuditStream` decodes it as a `time.Duration`, i.e.
nanoseconds: `kes log --audit` would have shown `66ns` for 66 ms. It is now
in nanoseconds, the unit of the only client (decision of 2026-12-22). No
client could have depended on the old unit: the stream delivered nothing.

## The unit of `keystore_latency` in `/v1/status`

The comment on `keystore_latency` in `internal/api` said microseconds; the
server sends milliseconds (`server.go`, `Milliseconds()`), rounded, at least
1 ms. The comment now says milliseconds, and the unit stays (decision of
2026-12-23). kms-go `Client.Status` decodes the field as a `time.Duration`,
so a Go client reads 7 ms as 7 ns. Nothing we ship reads it: the `Latency`
line of `kes status` is the CLI's own round trip (`cmd/kes/status.go`), and
MinIO calls `Status` only to see whether the server answers
(`internal/kms/kes.go`). Changing the unit would change the raw JSON for
whoever reads `/v1/status` or `kes status --json` directly. The KES docs
site still says microseconds; it is corrected with the docs for this
release.

## Tests

On the build host, `golang:1.27.5`:

- `TestLogStreams` (`log_streams_test.go`): subscribes to both streams with
  the kms-go client, creates a key (an audit event with its path, code 200
  and a response time between 1 ms and 1 min) and makes a test key store refuse another (an error event with its message).
  Each step fails after 5 s instead of hanging. On `fork` it fails at the
  subscription: the call does not return. The test key store takes 20 ms to
  create a key: with a fast create the Windows runner measured a response
  time of `0s` (its monotonic clock advances in timer ticks, 15.6 ms by
  default) and the test failed at random (fixed 2026-12-23).
- Live, this branch's binary, `curl` subscribed to both streams with the
  admin's certificate: a key created gives
  `{"time":…,"request":{"ip":"127.0.0.1","path":"/v1/key/create/my-key",…},"response":{"code":200,…}}`
  on the audit stream; a key store made unwritable gives
  `{"message":"time=… level=ERROR msg=\"open /tmp/keys/my-key-2: not a directory\" …"}`
  on the error stream. On `fork` both bodies stay empty.
- `go build`, `go vet`, `go test ./...`, `gofmt`, golangci-lint v2.15.0
  (0 issues).
