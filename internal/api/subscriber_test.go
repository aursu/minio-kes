// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package api

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"
)

// stuckResponse is an http.ResponseWriter whose Write blocks until release
// is closed. It records the write deadlines Serve sets.
type stuckResponse struct {
	http.ResponseWriter
	release chan struct{}

	mu        sync.Mutex
	writes    int
	deadlines []time.Time
}

func (r *stuckResponse) Write(p []byte) (int, error) {
	<-r.release
	r.mu.Lock()
	defer r.mu.Unlock()
	r.writes++
	return len(p), nil
}

func (r *stuckResponse) SetWriteDeadline(t time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deadlines = append(r.deadlines, t)
	return nil
}

// TestSubscriberOverflow checks that a subscriber whose client does not
// read never blocks the writer, and that Serve returns once the queue is
// full (fork note 09).
func TestSubscriberOverflow(t *testing.T) {
	rw := &stuckResponse{release: make(chan struct{})}
	sub := NewSubscriber()
	var m Multicast
	m.Add(sub)

	served := make(chan struct{})
	go func() { sub.Serve(context.Background(), rw, rw); close(served) }()

	written := make(chan struct{})
	go func() {
		for range SubscriberQueue + 2 {
			m.Write([]byte("event\n"))
		}
		close(written)
	}()
	select {
	case <-written:
	case <-time.After(5 * time.Second):
		t.Fatal("Multicast.Write blocked on a client that does not read")
	}

	close(rw.release)
	select {
	case <-served:
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return after the queue overflowed")
	}
}

// TestSubscriberDeadline checks that Serve bounds each write with a
// deadline and clears it afterwards, so an idle stream stays open
// (fork note 09).
func TestSubscriberDeadline(t *testing.T) {
	rw := &stuckResponse{release: make(chan struct{})}
	close(rw.release)
	sub := NewSubscriber()

	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan struct{})
	go func() { sub.Serve(ctx, rw, rw); close(served) }()

	sub.Write([]byte("event\n"))
	deadline := time.Now().Add(5 * time.Second)
	for {
		rw.mu.Lock()
		n := len(rw.deadlines)
		rw.mu.Unlock()
		if n >= 2 || time.Now().After(deadline) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-served

	rw.mu.Lock()
	defer rw.mu.Unlock()
	if rw.writes != 1 || len(rw.deadlines) != 2 {
		t.Fatalf("got %d writes and deadlines %v, want 1 write and 2 deadlines", rw.writes, rw.deadlines)
	}
	if d := time.Until(rw.deadlines[0]); d <= 0 || d > SubscriberWriteTimeout {
		t.Fatalf("write deadline %v from now, want within %v", d, SubscriberWriteTimeout)
	}
	if !rw.deadlines[1].IsZero() {
		t.Fatalf("deadline after the write: %v, want cleared", rw.deadlines[1])
	}
}
