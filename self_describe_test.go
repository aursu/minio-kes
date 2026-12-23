// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package kes

import (
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"testing"

	"github.com/minio/kms-go/kes"
)

// TestSelfDescribeNonAdmin checks that an identity with a policy can
// describe itself (fork note 06).
func TestSelfDescribeNonAdmin(t *testing.T) {
	ctx := testContext(t)

	appKey, err := kes.GenerateAPIKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate API key: %v", err)
	}
	srv, url := startServer(ctx, &Config{
		Policies: map[string]Policy{
			"my-app": {
				Allow:      map[string]kes.Rule{"/v1/key/create/my-key*": {}},
				Identities: []kes.Identity{appKey.Identity()},
			},
		},
	})
	defer srv.Close()

	appCert, err := kes.GenerateCertificate(appKey)
	if err != nil {
		t.Fatalf("generate client certificate: %v", err)
	}
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(defaultServerCertificate().Leaf)
	client := kes.NewClientWithConfig(url, &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    rootCAs,
		GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			return &appCert, nil
		},
	})

	info, policy, err := client.DescribeSelf(ctx)
	if err != nil {
		t.Fatalf("self describe: %v", err)
	}
	if info.Identity != appKey.Identity() || info.IsAdmin || info.Policy != "my-app" {
		t.Fatalf("self describe: got identity %q admin %v policy %q, want %q, not admin, my-app", info.Identity, info.IsAdmin, info.Policy, appKey.Identity())
	}
	if policy == nil {
		t.Fatal("self describe: no policy")
	}
	if _, ok := policy.Allow["/v1/key/create/my-key*"]; !ok {
		t.Fatalf("self describe: policy allow rules %v", policy.Allow)
	}
}
