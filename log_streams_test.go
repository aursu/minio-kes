// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package kes

import (
	"context"
	"errors"
	"strings"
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
