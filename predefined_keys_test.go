// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package kes

import (
	"testing"
)

// TestPredefinedKeys checks that the keys of the configuration are created
// when the server starts and when it is updated, and that a key that already
// exists neither stops the server nor changes (fork note 04).
func TestPredefinedKeys(t *testing.T) {
	ctx := testContext(t)
	store := &MemKeyStore{}

	conf := &Config{
		Keys:           store,
		PredefinedKeys: []Key{{Name: "my-key"}, {Name: "my-key-2"}},
	}
	srv, url := startServer(ctx, conf) // fills in the TLS, logs and admin
	client := defaultClient(url)
	first, err := client.DescribeKey(ctx, "my-key")
	if err != nil {
		t.Fatalf("my-key not created at start: %v", err)
	}
	if _, err = client.DescribeKey(ctx, "my-key-2"); err != nil {
		t.Fatalf("my-key-2 not created at start: %v", err)
	}

	conf.PredefinedKeys = []Key{{Name: "my-key"}, {Name: "my-key-3"}}
	if _, err = srv.Update(conf); err != nil {
		t.Fatalf("update with predefined keys: %v", err)
	}
	if _, err = client.DescribeKey(ctx, "my-key-3"); err != nil {
		t.Fatalf("my-key-3 not created on update: %v", err)
	}
	srv.Close()

	// A second server on the same key store: the keys exist already.
	srv2, url2 := startServer(ctx, &Config{
		Keys:           store,
		PredefinedKeys: []Key{{Name: "my-key"}},
	})
	defer srv2.Close()
	again, err := defaultClient(url2).DescribeKey(ctx, "my-key")
	if err != nil {
		t.Fatalf("my-key after restart: %v", err)
	}
	if !again.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("my-key replaced on restart: created %v, then %v", first.CreatedAt, again.CreatedAt)
	}
}
