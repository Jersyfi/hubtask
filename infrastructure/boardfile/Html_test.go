// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"regexp"
	"testing"
)

// TestSpacesCollapseAsTheirPatternCollapsesThem holds collapseSpaces to `\s+` replaced by a space,
// over every text of up to six characters that matter.
func TestSpacesCollapseAsTheirPatternCollapsesThem(t *testing.T) {
	t.Parallel()
	spaces := regexp.MustCompile(`\s+`)
	alphabet := []byte{' ', '\t', '\n', '\f', '\r', '\v', 'a', 0xc2, 0xa0}
	var each func(prefix []byte, left int)
	each = func(prefix []byte, left int) {
		text := string(prefix)
		if got, want := collapseSpaces(text), spaces.ReplaceAllString(text, " "); got != want {
			t.Fatalf("%q: collapsed to %q, the pattern to %q", text, got, want)
		}
		if left == 0 {
			return
		}
		for _, c := range alphabet {
			each(append(prefix, c), left-1)
		}
	}
	each(nil, 6)
}
