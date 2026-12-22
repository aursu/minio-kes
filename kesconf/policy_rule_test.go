// Copyright 2025 - MinIO, Inc. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package kesconf

import (
	"context"
	"strings"
	"testing"
)

// TestPolicyRuleWildcard checks that a rule with a '*' before its last
// character is refused (fork note 05).
func TestPolicyRuleWildcard(t *testing.T) {
	for i, test := range []struct {
		Allow, Deny []string
		Refused     string
	}{
		{Allow: []string{"/v1/key/create/my-key*", "/v1/status", "*"}},
		{Deny: []string{"/v1/key/delete/*"}},
		{Deny: []string{"/v1/key/*/my-key-internal*"}, Refused: "/v1/key/*/my-key-internal*"},
		{Allow: []string{"/v1/key/generate/*-app"}, Refused: "/v1/key/generate/*-app"},
		{Allow: []string{"/v1/key/**"}, Refused: "/v1/key/**"},
	} {
		file := &File{Policies: map[string]Policy{
			"my-app": {Allow: test.Allow, Deny: test.Deny},
		}}
		_, err := file.Config(context.Background())
		switch {
		case test.Refused == "" && err != nil:
			t.Errorf("Test %d: refused: %v", i, err)
		case test.Refused != "" && err == nil:
			t.Errorf("Test %d: rule '%s' accepted", i, test.Refused)
		case test.Refused != "" && !strings.Contains(err.Error(), "'"+test.Refused+"'"):
			t.Errorf("Test %d: the error does not name the rule: %v", i, err)
		}
	}
}
