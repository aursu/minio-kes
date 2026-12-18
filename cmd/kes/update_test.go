// Copyright 2026 - aursu/minio-kes. All rights reserved.
// Use of this source code is governed by the AGPLv3
// license that can be found in the LICENSE file.

package main

import "testing"

func TestParseReleaseTag(t *testing.T) {
	for _, s := range []string{
		"2025-03-12T09-35-18Z.aursu.1",
		"2025-03-12T09-35-18Z.aursu.12",
	} {
		if _, err := parseReleaseTag(s); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
	for _, s := range []string{
		"",
		"latest",
		"2025-03-12T09-35-18Z",          // upstream tag
		"v0.21.0",                       // old upstream tag
		"2025-03-12T09-35-18Z.aursu.",   // no number
		"2025-03-12T09-35-18Z.aursu.1/", // path in the URL
		"../2025-03-12T09-35-18Z.aursu.1",
		"2025-13-12T09-35-18Z.aursu.1", // month 13
		"RELEASE.2025-03-12T09-35-18Z.aursu.1",
	} {
		if _, err := parseReleaseTag(s); err == nil {
			t.Errorf("%q: accepted", s)
		}
	}
}

func TestReleaseTagAfter(t *testing.T) {
	tag := func(s string) releaseTag {
		r, err := parseReleaseTag(s)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	for _, c := range []struct {
		a, b  string
		after bool
	}{
		{"2025-03-12T09-35-18Z.aursu.2", "2025-03-12T09-35-18Z.aursu.1", true},
		{"2025-03-12T09-35-18Z.aursu.10", "2025-03-12T09-35-18Z.aursu.9", true},
		{"2025-03-12T09-35-18Z.aursu.1", "2025-03-12T09-35-18Z.aursu.1", false},
		{"2025-03-12T09-35-18Z.aursu.1", "2025-03-12T09-35-18Z.aursu.2", false},
		{"2025-05-27T00-00-00Z.aursu.1", "2025-03-12T09-35-18Z.aursu.9", true},
		{"2025-03-12T09-35-18Z.aursu.9", "2025-05-27T00-00-00Z.aursu.1", false},
	} {
		if got := tag(c.a).after(tag(c.b)); got != c.after {
			t.Errorf("%s after %s: %v, want %v", c.a, c.b, got, c.after)
		}
	}
}
