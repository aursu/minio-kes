// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package api

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	// SubscriberQueue is how many messages a log stream subscriber may
	// fall behind before it is disconnected.
	SubscriberQueue = 1024

	// SubscriberWriteTimeout is how long one write to a log stream
	// subscriber may take before it is disconnected.
	SubscriberWriteTimeout = 10 * time.Second
)

// Subscriber is the io.Writer of one client of a log stream, to be added
// to a Multicast. The goroutines that log hand it messages without waiting
// for the client: Write queues a copy and returns. Serve, in the client's
// handler, writes the queued messages to the client one at a time.
//
// A client that falls SubscriberQueue messages behind, or whose write takes
// longer than SubscriberWriteTimeout, is disconnected (fork note 09).
type Subscriber struct {
	queue    chan []byte
	overflow chan struct{}
	once     sync.Once
}

// NewSubscriber returns a Subscriber with an empty queue.
func NewSubscriber() *Subscriber {
	return &Subscriber{
		queue:    make(chan []byte, SubscriberQueue),
		overflow: make(chan struct{}),
	}
}

// Write queues a copy of p. If the queue is full, p is dropped and Serve
// returns. Write never blocks and never fails, so a slow client affects
// neither the caller nor the other writers of a Multicast.
func (s *Subscriber) Write(p []byte) (int, error) {
	select {
	case s.queue <- bytes.Clone(p):
	default:
		s.once.Do(func() { close(s.overflow) })
	}
	return len(p), nil
}

// Serve writes the queued messages to w until ctx is done, the queue
// overflows, or a write fails or takes longer than SubscriberWriteTimeout.
// rw is the response that w writes to; Serve sets its write deadline
// around each write and clears it afterwards, so an idle stream stays open.
func (s *Subscriber) Serve(ctx context.Context, rw http.ResponseWriter, w io.Writer) {
	rc := http.NewResponseController(rw)
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.overflow:
			return
		case p := <-s.queue:
			if err := rc.SetWriteDeadline(time.Now().Add(SubscriberWriteTimeout)); err != nil {
				return
			}
			if _, err := w.Write(p); err != nil {
				return
			}
			if err := rc.SetWriteDeadline(time.Time{}); err != nil {
				return
			}
		}
	}
}
