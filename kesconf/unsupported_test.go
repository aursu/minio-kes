// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package kesconf

import (
	"context"
	"strings"
	"testing"

	"github.com/minio/kms-go/kes"
)

// TestTLSProxyRefused checks that a config with TLS proxy identities is
// refused, and that a forwarding header alone is not (fork note 08).
func TestTLSProxyRefused(t *testing.T) {
	file := &File{TLS: &TLSConfig{
		Proxies: []kes.Identity{"c84cc9b91ae2399b043da7eca616048d4b4200edf2ff418d8af3835911db945d"},
	}}
	if _, err := file.Config(context.Background()); err == nil || !strings.Contains(err.Error(), "tls.proxy is not supported") {
		t.Fatalf("proxy identities: got %v, want the tls.proxy error", err)
	}

	// The header alone: the config fails later on the missing TLS files,
	// not on tls.proxy.
	file = &File{TLS: &TLSConfig{ForwardCertHeader: "X-Tls-Client-Cert"}}
	if _, err := file.Config(context.Background()); err != nil && strings.Contains(err.Error(), "tls.proxy") {
		t.Fatalf("header only: refused as tls.proxy: %v", err)
	}
}

// TestKESKeyStoreRefused checks that keystore.kes is refused with an error
// that names it (fork note 08).
func TestKESKeyStoreRefused(t *testing.T) {
	const Filename = "./testdata/kes-keystore.yml"
	if _, err := ReadFile(Filename); err == nil || !strings.Contains(err.Error(), "keystore 'kes' is not supported") {
		t.Fatalf("%s: got %v, want the keystore 'kes' error", Filename, err)
	}
}
