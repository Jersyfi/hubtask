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

// commonColours are common colours - named ones, the usual palettes' 500 and 200 tints, greys warm
// and cool, near-black and near-white - with the label colour each becomes. Where a name suggests
// another (a yellow lime, purple magenta, pink red, sky blue teal), the colour's hue lies nearer
// the other label colour's ink: the hue decides (build-plan.md §10).
var commonColours = []struct{ value, name, label string }{
	{"#ff0000", "red", "red"},
	{"#dc2626", "red-600", "red"},
	{"#ef4444", "red-500", "red"},
	{"#b91c1c", "red-700", "red"},
	{"#800000", "maroon", "red"},
	{"#fa8072", "salmon", "red"},
	{"#fecaca", "red-200", "red"},
	{"#e03131", "#e03131", "red"},
	{"#ff6600", "#ff6600", "orange"},
	{"#f97316", "orange-500", "orange"},
	{"#fed7aa", "orange-200", "amber"},
	{"#ff7f50", "coral", "orange"},
	{"#8b4513", "saddlebrown", "orange"},
	{"#a0522d", "sienna", "orange"},
	{"#795548", "brown", "orange"},
	{"#5d4037", "darkbrown", "red"},
	{"#e8590c", "#e8590c", "orange"},
	{"#ffa500", "orange-css", "amber"},
	{"#f59e0b", "amber-500", "amber"},
	{"#fde68a", "amber-200", "amber"},
	{"#ffd700", "gold", "amber"},
	{"#eab308", "yellow-500", "amber"},
	{"#fef08a", "yellow-200", "lime"},
	{"#ffff00", "yellow", "lime"},
	{"#ffeb3b", "md-yellow", "lime"},
	{"#fff9c4", "pastel-yellow", "lime"},
	{"#fde047", "yellow-300", "amber"},
	{"#d2b48c", "tan", "amber"},
	{"#84cc16", "lime-500", "lime"},
	{"#9acd32", "yellowgreen", "lime"},
	{"#a3e635", "lime-400", "lime"},
	{"#d9f99d", "lime-200", "lime"},
	{"#00ff00", "#00ff00", "green"},
	{"#22c55e", "green-500", "green"},
	{"#16a34a", "green-600", "green"},
	{"#008000", "#008000", "green"},
	{"#bbf7d0", "green-200", "green"},
	{"#2f9e44", "#2f9e44", "green"},
	{"#00ffff", "cyan", "teal"},
	{"#06b6d4", "cyan-500", "teal"},
	{"#14b8a6", "teal-500", "teal"},
	{"#008080", "#008080", "teal"},
	{"#99f6e4", "teal-200", "teal"},
	{"#40e0d0", "turquoise", "teal"},
	{"#0000ff", "#0000ff", "blue"},
	{"#2563eb", "blue-600", "blue"},
	{"#3366ff", "#3366ff", "blue"},
	{"#1e90ff", "dodgerblue", "blue"},
	{"#4169e1", "royalblue", "blue"},
	{"#0066cc", "#0066cc", "blue"},
	{"#1d4ed8", "#1d4ed8", "blue"},
	{"#3b82f6", "blue-500", "blue"},
	{"#60a5fa", "blue-400", "blue"},
	{"#000080", "navy", "blue"},
	{"#1e3a8a", "blue-900", "blue"},
	{"#191970", "midnightblue", "blue"},
	{"#bfdbfe", "blue-200", "blue"},
	{"#87ceeb", "skyblue", "teal"},
	{"#1971c2", "#1971c2", "blue"},
	{"#8b5cf6", "violet-500", "violet"},
	{"#7c3aed", "violet-600", "violet"},
	{"#a855f7", "purple-500", "violet"},
	{"#4b0082", "indigo", "violet"},
	{"#800080", "purple", "magenta"},
	{"#ee82ee", "violet-css", "magenta"},
	{"#e9d5ff", "purple-200", "violet"},
	{"#9c36b5", "#9c36b5", "violet"},
	{"#ff00ff", "#ff00ff", "magenta"},
	{"#ec4899", "pink-500", "magenta"},
	{"#db2777", "pink-600", "magenta"},
	{"#ff69b4", "hotpink", "magenta"},
	{"#ff1493", "deeppink", "magenta"},
	{"#ffc0cb", "pink", "red"},
	{"#fbcfe8", "pink-200", "magenta"},
	{"#64748b", "slate-500", "slate"},
	{"#475569", "slate-600", "slate"},
	{"#708090", "slategray", "slate"},
	{"#9ca3af", "gray-400", "slate"},
	{"#6b7280", "gray-500", "slate"},
	{"#0f172a", "slate-900", "slate"},
	{"#a8a29e", "stone-400", ""},
	{"#78716c", "stone-500", ""},
	{"#808080", "grey", ""},
	{"#ffffff", "white", ""},
	{"#fafafa", "near-white", ""},
	{"#000000", "black", ""},
	{"#111111", "near-black", ""},
	{"#1e1e1e", "near-black", ""},
	// A diagram format's default fill and stroke pairs: a pale fill keeps its colour, being above
	// the muted colour's paper chroma (§6.4.0); a stroke's hue decides as any colour's.
	{"#dae8fc", "default blue fill", "blue"},
	{"#6c8ebf", "default blue stroke", "blue"},
	{"#d5e8d4", "default green fill", "green"},
	{"#82b366", "default green stroke", "lime"},
	{"#ffe6cc", "default orange fill", "amber"},
	{"#d79b00", "default orange stroke", "amber"},
	{"#fff2cc", "default yellow fill", "amber"},
	{"#d6b656", "default yellow stroke", "amber"},
	{"#f8cecc", "default red fill", "red"},
	{"#b85450", "default red stroke", "red"},
	{"#e1d5e7", "default purple fill", "violet"},
	{"#9673a6", "default purple stroke", "violet"},
	// A drawing palette's first, palest shade of each family.
	{"#e9ecef", "gray[1]", ""},
	{"#ffc9c9", "red[1]", "red"},
	{"#fcc2d7", "pink[1]", "magenta"},
	{"#eebefa", "grape[1]", "violet"},
	{"#d0bfff", "violet[1]", "violet"},
	{"#a5d8ff", "blue[1]", "blue"},
	{"#99e9f2", "cyan[1]", "teal"},
	{"#96f2d7", "teal[1]", "green"},
	{"#b2f2bb", "green[1]", "green"},
	{"#ffec99", "yellow[1]", "amber"},
	{"#ffd8a8", "orange[1]", "amber"},
	{"#eaddd7", "bronze[1]", "orange"},
}

// TestCommonColoursBecomeTheLabelColourTheyLookLike: a colour takes the nearest hue among the label
// colours other than the muted one, so that a saturated or a light blue is blue; a muted blue-grey
// and a cool grey are slate; a grey is the paper or the ink.
func TestCommonColoursBecomeTheLabelColourTheyLookLike(t *testing.T) {
	for _, c := range commonColours {
		if got := colourOf(c.value, true).token; got != shared.LabelToken(c.label) {
			t.Errorf("%s (%s) became %q, want %q", c.value, c.name, got, c.label)
		}
	}
}

func TestATieGoesToTheFirstLabelColour(t *testing.T) {
	first, second := labelHues[0], labelHues[1]
	if got := nearestLabel((first.hue+second.hue)/2, ""); got != shared.LabelToken(first.name) {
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
					Bg struct {
						Value string `json:"$value"`
					} `json:"bg"`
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
		_, chroma, hue := oklch(r, g, b)
		if math.Abs(hue-label.hue) > 0.051 || math.Abs(chroma-label.chroma) > 0.00051 {
			t.Fatalf("%s: generated %v %v, computed %v %v", label.name, label.hue, label.chroma, hue, chroma)
		}
		r, g, b, _, ok = hexColour(tokens.Semantic.Light.Label[label.name].Bg.Value)
		if !ok {
			t.Fatalf("%s: no hex paper", label.name)
		}
		lightness, chroma, hue := oklch(r, g, b)
		if share := chroma / gamutChroma(lightness, hue); math.Abs(chroma-label.paperChroma) > 0.00051 || math.Abs(share-label.paperShare) > 0.00051 {
			t.Fatalf("%s: generated paper %v %v, computed %v %v", label.name, label.paperChroma, label.paperShare, chroma, share)
		}
	}
}
