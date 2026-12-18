// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package mask

import "testing"

func TestPassword(t *testing.T) {
	if got := Password(""); got != "" {
		t.Errorf("expected empty mask for empty input, got %q", got)
	}
	short := Password("ab")
	long := Password("a much longer secret value")
	if short != long {
		t.Errorf("masked values differ: %q vs %q", short, long)
	}
	if short != "******" {
		t.Errorf("unexpected mask %q", short)
	}
}
