// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package vault

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	vaultapi "github.com/hashicorp/vault/api"
	"github.com/minio/kes/internal/keystore"
)

// TestStatusTimeoutIsUnreachable checks that a Vault that does not answer in
// time is reported as unreachable, which /v1/ready answers with 504 (fork
// note 04, upstream #516).
func TestStatusTimeoutIsUnreachable(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	config := vaultapi.DefaultConfig()
	config.Address = srv.URL
	vaultClient, err := vaultapi.NewClient(config)
	if err != nil {
		t.Fatalf("vault client: %v", err)
	}
	store := &Store{client: &client{Client: vaultClient}, config: &Config{Endpoint: srv.URL}}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err = store.Status(ctx)
	if err == nil {
		t.Fatal("Status: no error from a Vault that does not answer")
	}
	if _, ok := keystore.IsUnreachable(err); !ok {
		t.Fatalf("Status: got %v (%T), want an unreachable error", err, err)
	}
}
