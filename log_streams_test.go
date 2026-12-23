// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package kes

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/minio/kms-go/kes"
)

// createDelay is how long brokenKeyStore takes to create a key: longer than a
// tick of the monotonic clock on Windows (15.6 ms by default), so the server
// measures a response time of more than a millisecond on any OS.
const createDelay = 20 * time.Millisecond

// brokenKeyStore fails to create the key "broken", so the server logs an error.
// Every create takes createDelay.
type brokenKeyStore struct{ MemKeyStore }

func (ks *brokenKeyStore) Create(ctx context.Context, name string, value []byte) error {
	time.Sleep(createDelay)
	if name == "broken" {
		return errors.New("test key store: create refused")
	}
	return ks.MemKeyStore.Create(ctx, name, value)
}

// await runs f and fails the test if it does not return within d: a stream
// that never delivers would otherwise hang the test.
func await(t *testing.T, what string, d time.Duration, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { f(); close(done) }()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s: nothing within %v", what, d)
	}
}

// TestLogStreams checks that subscribers of /v1/log/audit and /v1/log/error
// receive events (fork note 07).
func TestLogStreams(t *testing.T) {
	ctx := testContext(t)
	srv, url := startServer(ctx, &Config{Keys: &brokenKeyStore{}})
	defer srv.Close()
	client := defaultClient(url)

	var audit *kes.AuditStream
	var errs *kes.ErrorStream
	var err error
	await(t, "subscribe to the audit log", 5*time.Second, func() { audit, err = client.AuditLog(ctx) })
	if err != nil {
		t.Fatalf("audit log: %v", err)
	}
	defer audit.Close()
	await(t, "subscribe to the error log", 5*time.Second, func() { errs, err = client.ErrorLog(ctx) })
	if err != nil {
		t.Fatalf("error log: %v", err)
	}
	defer errs.Close()

	if err = client.CreateKey(ctx, "my-key"); err != nil {
		t.Fatalf("create my-key: %v", err)
	}
	var next bool
	await(t, "audit event", 5*time.Second, func() { next = audit.Next() })
	if !next {
		t.Fatalf("audit stream ended: %v", audit.Close())
	}
	if ev := audit.Event(); ev.APIPath != "/v1/key/create/my-key" || ev.StatusCode != 200 {
		t.Fatalf("audit event: got path %q code %d", ev.APIPath, ev.StatusCode)
	}
	// In nanoseconds: the request takes createDelay, measured as at least a
	// millisecond on any clock. In milliseconds it was 20, read by kms-go as
	// 20ns.
	if rt := audit.Event().ResponseTime; rt < time.Millisecond || rt > time.Minute {
		t.Fatalf("audit event: response time %v", rt)
	}

	if err = client.CreateKey(ctx, "broken"); err == nil {
		t.Fatal("create broken: no error")
	}
	await(t, "error event", 5*time.Second, func() { next = errs.Next() })
	if !next {
		t.Fatalf("error stream ended: %v", errs.Close())
	}
	if msg := errs.Event().Message; !strings.Contains(msg, "create refused") {
		t.Fatalf("error event: got %q", msg)
	}
}

// createKeys creates workers*keys keys from workers goroutines and returns
// when all are done. created counts the keys created so far.
func createKeys(ctx context.Context, t *testing.T, client *kes.Client, workers, keys int, created *atomic.Int64) <-chan struct{} {
	done := make(chan struct{})
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range keys {
				if err := client.CreateKey(ctx, fmt.Sprintf("key-%d-%d", w, k)); err != nil {
					t.Errorf("create key-%d-%d: %v", w, k, err)
					return
				}
				created.Add(1)
			}
		}()
	}
	go func() { wg.Wait(); close(done) }()
	return done
}

// TestLogStreamConcurrentEvents checks that a subscriber of /v1/log/audit
// receives every event, each whole, when requests log at the same time
// (fork note 09). Before, the request goroutines wrote to the client
// concurrently and the stream lost and cut events.
func TestLogStreamConcurrentEvents(t *testing.T) {
	ctx := testContext(t)
	srv, url := startServer(ctx, nil)
	defer srv.Close()
	client := defaultClient(url)

	var audit *kes.AuditStream
	var err error
	await(t, "subscribe to the audit log", 5*time.Second, func() { audit, err = client.AuditLog(ctx) })
	if err != nil {
		t.Fatalf("audit log: %v", err)
	}
	defer audit.Close()

	const Workers, Keys = 16, 40
	var created atomic.Int64
	done := createKeys(ctx, t, client, Workers, Keys, &created)

	seen := make(map[string]bool, Workers*Keys)
	await(t, "the audit events", 30*time.Second, func() {
		for len(seen) < Workers*Keys && audit.Next() {
			seen[audit.Event().APIPath] = true
		}
	})
	<-done
	if len(seen) != Workers*Keys {
		t.Fatalf("audit stream: %d of %d events, then: %v", len(seen), Workers*Keys, audit.Close())
	}
}

// TestLogStreamStalledSubscriber checks that a subscriber of /v1/log/audit
// that stops reading does not block the requests that log (fork note 09).
// Before, once the connection's buffers were full, every key creation
// waited for that subscriber.
func TestLogStreamStalledSubscriber(t *testing.T) {
	ctx := testContext(t)
	srv, url := startServer(ctx, nil)
	defer srv.Close()
	client := defaultClient(url)

	// The subscriber has its own connection with a 64 KiB HTTP/2 receive
	// buffer, so its stream fills up after a few hundred events.
	subscriber := defaultClient(url)
	subscriber.HTTPClient.Transport.(*http.Transport).HTTP2 = &http.HTTP2Config{
		MaxReceiveBufferPerConnection: 64 << 10,
		MaxReceiveBufferPerStream:     64 << 10,
	}
	var stalled *kes.AuditStream
	var err error
	await(t, "subscribe to the audit log", 5*time.Second, func() { stalled, err = subscriber.AuditLog(ctx) })
	if err != nil {
		t.Fatalf("audit log: %v", err)
	}
	defer stalled.Close() // never read

	// 2000 events of about 230 bytes, several times the buffers, from one
	// goroutine: concurrent writers broke the stream before (see
	// TestLogStreamConcurrentEvents) instead of filling it.
	const Workers, Keys = 1, 2000
	var created atomic.Int64
	done := createKeys(ctx, t, client, Workers, Keys, &created)

	last := int64(-1)
	for {
		select {
		case <-done:
			return
		case <-time.After(5 * time.Second):
			n := created.Load()
			if n == last {
				t.Fatalf("key creation stalled after %d of %d keys", n, Workers*Keys)
			}
			last = n
		}
	}
}
