// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package kesconf

import (
	"context"
	"testing"
)

// TestFileConfigKeys checks that the keys section becomes the server's
// predefined keys (fork note 04).
func TestFileConfigKeys(t *testing.T) {
	file := &File{Keys: []Key{{Name: "my-key"}, {Name: "my-key-2"}}}
	conf, err := file.Config(context.Background())
	if err != nil {
		t.Fatalf("Config: %v", err)
	}
	if len(conf.PredefinedKeys) != 2 || conf.PredefinedKeys[0].Name != "my-key" || conf.PredefinedKeys[1].Name != "my-key-2" {
		t.Fatalf("predefined keys: got %+v", conf.PredefinedKeys)
	}
}
