// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package main

import (
	"testing"
	"time"

	"github.com/minio/kes"
)

// TestConfigureCache checks the defaults of the key cache: 5m for any,
// 30s for unused, each only when it is not set (fork note 06).
func TestConfigureCache(t *testing.T) {
	for i, test := range []struct {
		In             *kes.CacheConfig
		Expiry, Unused time.Duration
	}{
		{In: nil, Expiry: 5 * time.Minute, Unused: 30 * time.Second},
		{In: &kes.CacheConfig{}, Expiry: 5 * time.Minute, Unused: 30 * time.Second},
		{In: &kes.CacheConfig{Expiry: 10 * time.Minute}, Expiry: 10 * time.Minute, Unused: 30 * time.Second},
		{In: &kes.CacheConfig{ExpiryUnused: time.Minute}, Expiry: 5 * time.Minute, Unused: time.Minute},
		{In: &kes.CacheConfig{Expiry: time.Hour, ExpiryUnused: 2 * time.Minute}, Expiry: time.Hour, Unused: 2 * time.Minute},
	} {
		c := configureCache(test.In)
		if c.Expiry != test.Expiry || c.ExpiryUnused != test.Unused {
			t.Errorf("Test %d: got any %v unused %v, want any %v unused %v", i, c.Expiry, c.ExpiryUnused, test.Expiry, test.Unused)
		}
	}
}
