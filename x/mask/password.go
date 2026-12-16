// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package mask

// fixedMask is returned for every non-empty secret, so the masked value
// shows no characters and does not show the length of the secret.
const fixedMask = "******"

func Password(s string) string {
	if s == "" {
		return ""
	}
	return fixedMask
}
