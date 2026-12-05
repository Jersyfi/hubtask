// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"context"
	"testing"
)

// A picture tag is read from its bytes as the strict decoder reads it: a tag that decoder refuses is
// passed over, its well-formed twin is read.
func TestAPictureTagNotWellFormedIsPassedOver(t *testing.T) {
	for _, tc := range []struct {
		name, tag string
		kept      bool
		href      string
	}{
		{"an unknown entity in another attribute", `<image data-hubtask-id="A" class="&foo;" href="h"/>`, false, ""},
		{"a known entity in another attribute", `<image data-hubtask-id="A" class="&amp;foo;" href="h"/>`, true, "h"},
		{"an attribute name starting with a digit", `<image data-hubtask-id="A" 1bad="y" href="h"/>`, false, ""},
		{"an attribute name holding a digit", `<image data-hubtask-id="A" bad1="y" href="h"/>`, true, "h"},
		{"a control byte in the address", "<image data-hubtask-id=\"A\" href=\"a\x01b\"/>", false, ""},
		{"a tab in the address", "<image data-hubtask-id=\"A\" href=\"a\tb\"/>", true, "a\tb"},
		{"invalid UTF-8 in the address", "<image data-hubtask-id=\"A\" href=\"a\xff\xfeb\"/>", false, ""},
		{"UTF-8 in the address", `<image data-hubtask-id="A" href="aéb"/>`, true, "aéb"},
		{"a tag name of two prefixes", `<x:y:image data-hubtask-id="A" href="h"/>`, false, ""},
		{"a tag name of one prefix", `<y:image data-hubtask-id="A" href="h"/>`, true, "h"},
		{"an address named with an empty prefix", `<image data-hubtask-id="A" :href="h"/>`, true, ""},
		{"an address named with a prefix", `<image data-hubtask-id="A" x:href="h"/>`, true, "h"},
		{"a reference past the last character", `<image data-hubtask-id="A" href="&#x110000;"/>`, false, ""},
		{"references XML knows", `<image data-hubtask-id="&#x41;" href="&#x10FFFF;&#65;&lt;&amp;"/>`, true, "\U0010FFFFA<&"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := pictureTags(context.Background(), []byte(tc.tag), map[string]bool{"A": true}, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			if href, kept := got["A"]; kept != tc.kept || href != tc.href {
				t.Fatalf("kept %v %q, want %v %q", kept, href, tc.kept, tc.href)
			}
		})
	}
}
