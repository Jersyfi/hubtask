// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

func TestColoursBecomeTheNearestLabelColour(t *testing.T) {
	cases := []struct {
		value string
		fill  bool
		want  colour
	}{
		{"#e03131", false, colour{token: shared.LabelTokenRed, approximated: true}},
		{"#2f9e44", true, colour{token: shared.LabelTokenGreen, approximated: true}},
		{"#1971c2", true, colour{token: shared.LabelTokenBlue, approximated: true}},
		{"#e8590c", true, colour{token: shared.LabelTokenOrange, approximated: true}},
		{"#9c36b5", true, colour{token: shared.LabelTokenViolet, approximated: true}},
		{"#ffffff", true, colour{}},
		{"#fff", false, colour{}},
		{"#1e1e1e", false, colour{}},
		{"#7f7f7f80", true, colour{}},
		{"#ff000000", true, colour{none: true}},
		{"transparent", true, colour{none: true}},
		{"none", false, colour{}},
		{"", true, colour{}},
		{"rebeccapurple", true, colour{approximated: true}},
		{"#12345", true, colour{approximated: true}},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s fill %v", c.value, c.fill), func(t *testing.T) {
			if got := colourOf(c.value, c.fill); got != c.want {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestATieGoesToTheFirstLabelColour(t *testing.T) {
	first, second := labelHues[0], labelHues[1]
	if got := nearestLabel((first.hue + second.hue) / 2); got != shared.LabelToken(first.name) {
		t.Fatalf("got %s", got)
	}
}

// The generated hues are the tokens' own: this computes them again from tokens.json, so a hue
// table out of step with the design system fails here as well as in CI's drift check.
func TestTheHueTableIsTheTokensOwn(t *testing.T) {
	raw, err := os.ReadFile("../../packages/design-system/tokens/tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	var tokens struct {
		Semantic struct {
			Light struct {
				Label map[string]struct {
					Fg struct {
						Value string `json:"$value"`
					} `json:"fg"`
				} `json:"label"`
			} `json:"light"`
		} `json:"semantic"`
	}
	if err := json.Unmarshal(raw, &tokens); err != nil {
		t.Fatal(err)
	}
	if len(labelHues) != len(shared.LabelTokens) {
		t.Fatalf("%d hues for %d label colours", len(labelHues), len(shared.LabelTokens))
	}
	for i, label := range labelHues {
		if label.name != string(shared.LabelTokens[i]) {
			t.Fatalf("hue %d is %s, the label colour %s", i, label.name, shared.LabelTokens[i])
		}
		r, g, b, _, ok := hexColour(tokens.Semantic.Light.Label[label.name].Fg.Value)
		if !ok {
			t.Fatalf("%s: no hex ink", label.name)
		}
		if _, hue := oklch(r, g, b); math.Abs(hue-label.hue) > 0.051 {
			t.Fatalf("%s: generated %v, computed %v", label.name, label.hue, hue)
		}
	}
}
