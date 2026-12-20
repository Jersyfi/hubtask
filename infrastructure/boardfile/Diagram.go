// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"math"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// What the readers of the diagram formats share (specification.md §6.4.3–§6.4.6).

// farthest bounds every coordinate read from a diagram, far beyond the board's own bounds, so that
// sums and differences of coordinates stay finite; PlaceAt brings them within the board.
const farthest = 1e15

func coordinate(value float64) float64 {
	if math.IsNaN(value) {
		return 0
	}
	return math.Max(-farthest, math.Min(farthest, value))
}

// paint reads a colour by §6.4.0 and counts it where the nearest label colour stands for it.
func (r *reading) paint(value string, fill bool, id string) colour {
	c := colourOf(value, fill)
	if c.approximated {
		r.report.Add(domain.ReportColourNearest, id)
	}
	return c
}

// lineWidth is the board's line nearest a width in pixels: thin at 1, medium at 2, thick from
// thick on, each exact; any other width is counted (stroke_width_nearest). exact says whether a
// width past thick is exact too.
func (r *reading) lineWidth(width, thick float64, exact bool, id string) domain.StrokeWidth {
	var out domain.StrokeWidth
	switch {
	case width < 1.5:
		out = domain.StrokeThin
	case width < (2+thick)/2:
		out = domain.StrokeMedium
	default:
		out = domain.StrokeThick
	}
	if width != 1 && width != 2 && (!exact || width < thick) {
		r.report.Add(domain.ReportStrokeWidthNearest, id)
	}
	return out
}

// turn sets an object's rotation in degrees, brought to [0, 360) and to a millionth of a degree, so
// that a turn written in radians reads as the degrees it was; a kind that does not turn keeps none
// and is counted (rotation_dropped).
func (r *reading) turn(e *domain.Element, degrees float64) {
	if degrees = degreesOf(degrees); degrees == 0 {
		return
	}
	switch e.Kind {
	case domain.KindSticky, domain.KindShape, domain.KindText, domain.KindImage:
		e.Rotation = degrees
	default:
		r.report.Add(domain.ReportRotationDropped, e.ID)
	}
}

// degreesOf brings a turn in degrees to [0, 360) and to a millionth of a degree; 0 for none.
func degreesOf(degrees float64) float64 {
	degrees = math.Round(math.Mod(degrees, 360)*1e6) / 1e6
	if degrees < 0 {
		degrees += 360
	}
	if degrees >= 360 || math.IsNaN(degrees) {
		return 0
	}
	return degrees
}

// textSize is a size in pixels as a board's whole text size, the nearest bound past 12 or 144
// (text_size_clamped); 0 for none.
func (r *reading) textSize(size float64, id string) int {
	if !(size > 0) {
		return 0
	}
	n := int(math.Round(math.Min(size, 1e6)))
	switch {
	case n < domain.MinTextSize:
		n = domain.MinTextSize
	case n > domain.MaxTextSize:
		n = domain.MaxTextSize
	default:
		return n
	}
	r.report.Add(domain.ReportTextSizeClamped, id)
	return n
}

// strokes are a line of points as freehand strokes like base: each of at most MaxStrokePoints
// points, its points relative to its own box, the next one starting where the last ended
// (stroke_split). The first keeps base's identifier.
func (r *reading) strokes(points []domain.Point, base domain.Element) []domain.Element {
	var out []domain.Element
	for start := 0; ; start += domain.MaxStrokePoints - 1 {
		end := min(start+domain.MaxStrokePoints, len(points))
		part := points[start:end]
		left, top, right, bottom := part[0].X, part[0].Y, part[0].X, part[0].Y
		for _, p := range part {
			left, top, right, bottom = math.Min(left, p.X), math.Min(top, p.Y), math.Max(right, p.X), math.Max(bottom, p.Y)
		}
		stroke := base
		stroke.Kind, stroke.X, stroke.Y, stroke.Width, stroke.Height = domain.KindStroke, left, top, right-left, bottom-top
		stroke.Points = make([]domain.Point, len(part))
		for i, p := range part {
			stroke.Points[i] = domain.Point{X: p.X - left, Y: p.Y - top}
		}
		if start > 0 {
			stroke.ID = r.ids.mint()
		}
		out = append(out, stroke)
		if end == len(points) {
			break
		}
	}
	if len(out) > 1 {
		r.report.Add(domain.ReportStrokeSplit, out[0].ID)
	}
	return out
}

// framesFirst puts the frames before every other object, each in its order: a frame lies beneath
// what it holds (specification-client.md §3.3).
func framesFirst(elements []domain.Element) []domain.Element {
	out := make([]domain.Element, 0, len(elements))
	for _, e := range elements {
		if e.Kind == domain.KindFrame {
			out = append(out, e)
		}
	}
	for _, e := range elements {
		if e.Kind != domain.KindFrame {
			out = append(out, e)
		}
	}
	return out
}

// pageGap is the room between the frames that hold a file's pages, side by side (§6.4.4, §6.4.5).
const pageGap = 200

// page is the objects of one page of a file and the page's name.
type page struct {
	name     string
	elements []domain.Element
}

// sideBySide puts each page in a frame named by it, the frames side by side from the left, each
// around its page's objects; the frames are counted (page_as_frame).
func (r *reading) sideBySide(pages []page) []domain.Element {
	var out []domain.Element
	left := 0.0
	for _, p := range pages {
		elements := p.elements
		width, height := 2.0*sheetMargin, 2.0*sheetMargin
		if l, t, right, bottom, ok := (domain.Scene{Elements: elements}).Bounds(); ok {
			dx, dy := left+sheetMargin-l, sheetMargin-t
			for i := range elements {
				elements[i].X += dx
				elements[i].Y += dy
			}
			width, height = right-l+2*sheetMargin, bottom-t+2*sheetMargin
		}
		frame := domain.Element{ID: r.ids.mint(), Kind: domain.KindFrame, X: left, Y: 0, Width: width, Height: height, Text: r.plainWords(p.name, "")}
		out = append(out, frame)
		out = append(out, elements...)
		left += width + pageGap
	}
	r.report.AddMany(domain.ReportPageAsFrame, len(pages))
	return out
}

// groups names each of a source's groups by an identifier of the board's, the source's own where it
// may be kept.
type groups struct {
	ids    *ids
	byName map[string]string
}

func newGroups() *groups { return &groups{ids: newIDs(), byName: map[string]string{}} }

func (g *groups) of(source string) string {
	if source == "" {
		return ""
	}
	if id, ok := g.byName[source]; ok {
		return id
	}
	id := g.ids.take(source)
	g.byName[source] = id
	return id
}

// named reads a colour by its format's table of names, else by §6.4.0; a name the table does not
// hold is the kind's own colour, counted.
func (r *reading) named(table map[string]shared.LabelToken, value string, fill bool, id string) colour {
	if value == "" {
		return colour{}
	}
	if token, ok := table[value]; ok {
		return colour{token: token}
	}
	return r.paint(value, fill, id)
}
