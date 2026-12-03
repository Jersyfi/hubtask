// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package boardfile reads foreign whiteboard and outline files into a scene, standard library and
// golang.org/x/net/html only, fetching nothing (docs/backlog/whiteboard/specification.md §6).
//
// Every file is hostile input: each reader is bounded by what it yields, never by what it
// declares, refuses XML that declares a document type or an entity, and is given no client to call
// (§6.5).
package boardfile

import (
	"math"
	"strconv"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// labelHue is a label colour's name, its ink's hue in OKLCH degrees and chroma, and its paper's
// chroma and share of the most chroma sRGB holds at the paper's lightness and hue
// (LabelHues.gen.go).
type labelHue struct {
	name        string
	hue         float64
	chroma      float64
	paperChroma float64
	paperShare  float64
}

// greyChroma is the chroma below which a colour is a grey: the paper for a fill, the ink for a
// line (§6.4.0), unless it is as saturated as the muted label colour's paper and of its hues.
const greyChroma = 0.04

// colour is a file's colour as the board holds it: a label token, none for the kind's own, or no
// fill at all; approximated where the nearest label colour stands for it.
type colour struct {
	token        shared.LabelToken
	none         bool
	approximated bool
}

// colourOf reads a hex colour (#rgb, #rrggbb, #rrggbbaa), `transparent` or `none`. A fill of
// `transparent`, `none` or no alpha is no fill; on a line it is the ink. Anything else unread is
// the kind's own colour, approximated.
func colourOf(value string, fill bool) colour {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return colour{}
	}
	if value == "transparent" || value == "none" {
		return colour{none: fill}
	}
	r, g, b, a, ok := hexColour(value)
	if !ok {
		return colour{approximated: true}
	}
	if a == 0 {
		return colour{none: fill}
	}
	token, ok := labelOf(oklch(r, g, b))
	if !ok {
		return colour{}
	}
	return colour{token: token, approximated: true}
}

// labelOf is the label colour a colour of this lightness, chroma and hue looks like; false for a
// grey. The muted label colour (slate, the least chroma of the ten inks) stands for muted colours:
// one whose chroma is no greater a share of what sRGB holds at its lightness and hue than the
// muted colour's paper takes the nearest hue of all ten, and the muted one where that is it or its
// neighbour by hue (blue), so that a blue-grey is slate; any other takes the nearest hue among the
// nine, so that a saturated blue and a light one are blue though slate's hue is nearer. Below
// greyChroma a colour is a grey, unless it is as saturated as the muted colour's paper and would
// be the muted colour: a cool grey is slate.
func labelOf(lightness, chroma, hue float64) (shared.LabelToken, bool) {
	muted := mutedLabel()
	slate := func() bool {
		nearest := nearestLabel(hue, "")
		return string(nearest) == muted.name || nearest == nearestLabel(muted.hue, muted.name)
	}
	if chroma < greyChroma {
		return shared.LabelToken(muted.name), chroma >= muted.paperChroma && slate()
	}
	if most := gamutChroma(lightness, hue); most > 0 && chroma/most > muted.paperShare {
		return nearestLabel(hue, muted.name), true
	}
	if slate() {
		return shared.LabelToken(muted.name), true
	}
	return nearestLabel(hue, ""), true
}

// mutedLabel answers the label colour of the least chroma.
func mutedLabel() labelHue {
	muted := labelHues[0]
	for _, label := range labelHues {
		if label.chroma < muted.chroma {
			muted = label
		}
	}
	return muted
}

// gamutChroma is the most chroma an sRGB colour of this OKLCH lightness and hue holds, found by
// halving, as the tokens' build finds it.
func gamutChroma(lightness, hue float64) float64 {
	a, b := math.Cos(hue*math.Pi/180), math.Sin(hue*math.Pi/180)
	cube := func(x float64) float64 { return x * x * x }
	low, high := 0.0, 0.5
	for range 40 {
		chroma := (low + high) / 2
		l := cube(lightness + 0.3963377774*a*chroma + 0.2158037573*b*chroma)
		m := cube(lightness - 0.1055613458*a*chroma - 0.0638541728*b*chroma)
		s := cube(lightness - 0.0894841775*a*chroma - 1.291485548*b*chroma)
		inside := true
		for _, c := range []float64{
			4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
			-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
			-0.0041960863*l - 0.7034186147*m + 1.707614701*s,
		} {
			inside = inside && c >= -1e-9 && c <= 1+1e-9
		}
		if inside {
			low = chroma
		} else {
			high = chroma
		}
	}
	return low
}

// nearestLabel is the label colour of the nearest hue by circular distance, but the one named
// except; a tie goes to the first in the design system's order.
func nearestLabel(hue float64, except string) shared.LabelToken {
	best, distance := "", math.Inf(1)
	for _, label := range labelHues {
		if label.name == except {
			continue
		}
		d := math.Abs(label.hue - hue)
		if d > 180 {
			d = 360 - d
		}
		if d < distance {
			best, distance = label.name, d
		}
	}
	return shared.LabelToken(best)
}

func hexColour(value string) (r, g, b, a float64, ok bool) {
	if !strings.HasPrefix(value, "#") {
		return 0, 0, 0, 0, false
	}
	digits := value[1:]
	if len(digits) == 3 {
		digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
	}
	if len(digits) == 6 {
		digits += "ff"
	}
	if len(digits) != 8 {
		return 0, 0, 0, 0, false
	}
	n, err := strconv.ParseUint(digits, 16, 32)
	if err != nil {
		return 0, 0, 0, 0, false
	}
	return float64(n>>24&0xff) / 255, float64(n>>16&0xff) / 255, float64(n>>8&0xff) / 255, float64(n&0xff) / 255, true
}

// oklch answers the lightness, the chroma and the hue in degrees of an sRGB colour (Björn
// Ottosson's OKLab, 2020), as the tokens' build computes the label colours'.
func oklch(r, g, b float64) (lightness, chroma, hue float64) {
	linear := func(c float64) float64 {
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	r, g, b = linear(r), linear(g), linear(b)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	lightness = 0.2104542553*l + 0.793617785*m - 0.0040720468*s
	a := 1.9779984951*l - 2.428592205*m + 0.4505937099*s
	bb := 0.0259040371*l + 0.7827717662*m - 0.808675766*s
	hue = math.Mod(math.Atan2(bb, a)*180/math.Pi+360, 360)
	return lightness, math.Hypot(a, bb), hue
}
