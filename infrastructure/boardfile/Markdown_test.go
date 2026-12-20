// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"regexp"
	"testing"
)

// TestLineShapesAreReadAsTheirPatternsReadThem holds the hand-read line shapes to the patterns they
// stand for, over every line of up to six characters that matter: the outline's lines end before
// their line feed, detection's carry it.
func TestLineShapesAreReadAsTheirPatternsReadThem(t *testing.T) {
	t.Parallel()
	headingPattern := regexp.MustCompile(`^(#{1,6})[ \t]+(.*)$`)
	listPattern := regexp.MustCompile(`^([ \t]*)(?:[-*+]|\d+\.)[ \t]+(.*)$`)
	numberedPattern := regexp.MustCompile(`^\d+\. `)
	alphabet := []byte{'#', ' ', '\t', '-', '*', '+', '1', '.', 'a'}
	var each func(prefix []byte, left int)
	each = func(prefix []byte, left int) {
		line := string(prefix)
		rank, words, ok := heading(line)
		if match := headingPattern.FindStringSubmatch(line); (match != nil) != ok || ok && (len(match[1]) != rank || match[2] != words) {
			t.Fatalf("heading %q: read %d %q %v, the pattern %q", line, rank, words, ok, match)
		}
		indent, words, ok := listItem(line)
		if match := listPattern.FindStringSubmatch(line); (match != nil) != ok || ok && (match[1] != indent || match[2] != words) {
			t.Fatalf("list item %q: read %q %q %v, the pattern %q", line, indent, words, ok, match)
		}
		for _, detected := range []string{line, line + "\n"} {
			if got, want := numberedLine([]byte(detected)), numberedPattern.MatchString(detected); got != want {
				t.Fatalf("numbered %q: read %v, the pattern %v", detected, got, want)
			}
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
