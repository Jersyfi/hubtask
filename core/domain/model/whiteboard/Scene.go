// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/text"
)

// The bounds of a scene.
const (
	// MaxElements is the first release's hard limit of one board: the target is smooth drawing at
	// 5,000 objects (products.md, M4).
	MaxElements = 5000
	// MaxSceneBytes bounds a board's objects as they are stored, the scene saved whole in one
	// request: 5,000 typical notes or strokes fit, and the live document of a full scene stays well
	// inside its snapshot's frame. The save's request bound is twice this, since a request carries
	// members the stored form leaves out.
	MaxSceneBytes = 4 << 20
	// MaxFiles bounds the files placed on a board; their bytes are bounded by the workspace's
	// storage ceiling at the upload (multi-tenancy.md §4).
	MaxFiles = 500
	// MaxTextLength bounds the words of one object - a sticky note, a label, a frame's name.
	MaxTextLength = 2000
	// MaxCoordinate bounds where an object may stand, so that a position stays an exact number in
	// every client and an export's view box stays drawable.
	MaxCoordinate = 1_000_000
	// MaxSize bounds an object's width and height.
	MaxSize = 100_000
	// MaxStrokePoints bounds one freehand stroke; a longer line is drawn as several.
	MaxStrokePoints = 1000
	// MaxURLLength bounds a web link's address.
	MaxURLLength = 2048
	// MinTextSize and MaxTextSize bound the words' size in board units; DefaultTextSize is the size
	// every object had before the size was a member.
	MinTextSize     = 12
	MaxTextSize     = 144
	DefaultTextSize = 14
	// MaxTableRows and MaxTableCols bound a table; MinColumnWidth keeps a column wide enough to
	// take a pointer.
	MaxTableRows   = 100
	MaxTableCols   = 20
	MinColumnWidth = 24
	// MaxSlide bounds a frame's place among the slides; it is the board's object limit.
	MaxSlide = MaxElements
)

// CheckSceneSize refuses a scene whose stored form is larger than MaxSceneBytes, naming both
// sizes, so a client can say how far over the board is.
func CheckSceneSize(size int) error {
	if size <= MaxSceneBytes {
		return nil
	}
	return shared.ErrValidation.WithDetail("whiteboards.scene_too_large").
		WithParams(map[string]string{"maximum": strconv.Itoa(MaxSceneBytes), "size": strconv.Itoa(size)}).
		WithFields(shared.FieldError{Path: "/elements", Code: "whiteboards.scene_too_large"})
}

// Kind is what an object on the board is.
type Kind string

const (
	KindSticky    Kind = "STICKY"
	KindShape     Kind = "SHAPE"
	KindText      Kind = "TEXT"
	KindConnector Kind = "CONNECTOR"
	// KindFrame names an area of the board, for navigation and export; a reference's anchor names
	// one (`hubtask:whiteboard/<id>#<frame>`).
	KindFrame Kind = "FRAME"
	// KindCard draws an object of the suite - an entry - as its card; what it shows is resolved for
	// each reader, never copied onto the board (P-19).
	KindCard Kind = "CARD"
	// KindStroke is a freehand line drawn with the pen or the highlighter; its points are relative
	// to (X, Y) and lie within its width and height.
	KindStroke Kind = "STROKE"
	// KindLink is a web address drawn as its card; the board never loads the page (no frame of a
	// foreign origin, security.md §9).
	KindLink Kind = "LINK"
	// KindImage draws an uploaded picture, KindFile an uploaded file as its card; both name a
	// media object the board holds, read by whoever may read the board (UC-CNV-08).
	KindImage Kind = "IMAGE"
	KindFile  Kind = "FILE"
	// KindTable is a grid of cells, each holding words as a note does; a table is of the scene's
	// version 2.
	KindTable Kind = "TABLE"
)

var kinds = []Kind{KindSticky, KindShape, KindText, KindConnector, KindFrame, KindCard, KindStroke, KindLink, KindImage, KindFile, KindTable}

// Kinds are every kind of object.
func Kinds() []string { return names(kinds) }

// Shape is the outline of a SHAPE: the basic set and the flowchart's.
type Shape string

const (
	ShapeRectangle     Shape = "RECTANGLE"
	ShapeRounded       Shape = "ROUNDED"
	ShapeEllipse       Shape = "ELLIPSE"
	ShapeDiamond       Shape = "DIAMOND"
	ShapeParallelogram Shape = "PARALLELOGRAM"
	ShapeTriangle      Shape = "TRIANGLE"
	// The outlines of the scene's version 2.
	ShapePentagon     Shape = "PENTAGON"
	ShapeHexagon      Shape = "HEXAGON"
	ShapeOctagon      Shape = "OCTAGON"
	ShapeStar         Shape = "STAR"
	ShapeCross        Shape = "CROSS"
	ShapeArrowRight   Shape = "ARROW_RIGHT"
	ShapeArrowLeft    Shape = "ARROW_LEFT"
	ShapeSpeechBubble Shape = "SPEECH_BUBBLE"
	ShapeCloud        Shape = "CLOUD"
	ShapePill         Shape = "PILL"
	ShapeDocument     Shape = "DOCUMENT"
	ShapeCylinder     Shape = "CYLINDER"
	ShapeTrapezoid    Shape = "TRAPEZOID"
	ShapeSubprocess   Shape = "SUBPROCESS"
)

// firstShapes are the outlines of the scene's version 1.
var firstShapes = []Shape{ShapeRectangle, ShapeRounded, ShapeEllipse, ShapeDiamond, ShapeParallelogram, ShapeTriangle}

var shapes = []Shape{
	ShapeRectangle, ShapeRounded, ShapeEllipse, ShapeTriangle, ShapeDiamond, ShapePentagon, ShapeHexagon, ShapeOctagon,
	ShapeStar, ShapeCross, ShapeArrowRight, ShapeArrowLeft, ShapeSpeechBubble, ShapeCloud,
	ShapePill, ShapeParallelogram, ShapeDocument, ShapeCylinder, ShapeTrapezoid, ShapeSubprocess,
}

// Shapes are every outline.
func Shapes() []string { return names(shapes) }

// Route is how a connector runs between its ends.
type Route string

const (
	RouteStraight Route = "STRAIGHT"
	RouteElbow    Route = "ELBOW"
	RouteCurved   Route = "CURVED"
)

var routes = []Route{RouteStraight, RouteElbow, RouteCurved}

// Routes are every route.
func Routes() []string { return names(routes) }

// Head is what a connector's end is drawn with.
type Head string

const (
	HeadNone  Head = "NONE"
	HeadArrow Head = "ARROW"
	// The heads of the scene's version 2.
	HeadTriangle Head = "TRIANGLE"
	HeadCircle   Head = "CIRCLE"
	HeadDiamond  Head = "DIAMOND"
	HeadBar      Head = "BAR"
)

// firstHeads are the heads of the scene's version 1.
var firstHeads = []Head{HeadNone, HeadArrow}

var heads = []Head{HeadNone, HeadArrow, HeadTriangle, HeadCircle, HeadDiamond, HeadBar}

// Heads are every end.
func Heads() []string { return names(heads) }

// Pen is what a stroke is drawn with.
type Pen string

const (
	PenPen         Pen = "PEN"
	PenHighlighter Pen = "HIGHLIGHTER"
)

var pens = []Pen{PenPen, PenHighlighter}

// Pens are every pen.
func Pens() []string { return names(pens) }

// Side is the side of its object a connector's attached end keeps; none chooses it anew as the
// objects move.
type Side string

const (
	SideTop    Side = "TOP"
	SideRight  Side = "RIGHT"
	SideBottom Side = "BOTTOM"
	SideLeft   Side = "LEFT"
)

var sides = []Side{SideTop, SideRight, SideBottom, SideLeft}

// Sides are every side.
func Sides() []string { return names(sides) }

// StrokeWidth is how wide a line is drawn; the pixels are the client's (rule 15).
type StrokeWidth string

const (
	StrokeThin   StrokeWidth = "THIN"
	StrokeMedium StrokeWidth = "MEDIUM"
	StrokeThick  StrokeWidth = "THICK"
)

var strokeWidths = []StrokeWidth{StrokeThin, StrokeMedium, StrokeThick}

// StrokeWidths are every width.
func StrokeWidths() []string { return names(strokeWidths) }

// StrokeStyle is how a line is drawn.
type StrokeStyle string

const (
	StrokeSolid  StrokeStyle = "SOLID"
	StrokeDashed StrokeStyle = "DASHED"
	StrokeDotted StrokeStyle = "DOTTED"
)

var strokeStyles = []StrokeStyle{StrokeSolid, StrokeDashed, StrokeDotted}

// StrokeStyles are every style.
func StrokeStyles() []string { return names(strokeStyles) }

// Fill is how a shape is filled: with its colour, or not at all.
type Fill string

const (
	FillSolid Fill = "SOLID"
	FillNone  Fill = "NONE"
)

var fills = []Fill{FillSolid, FillNone}

// Fills are every fill.
func Fills() []string { return names(fills) }

// Align is how an object's words stand in their box.
type Align string

const (
	AlignLeft   Align = "LEFT"
	AlignCenter Align = "CENTER"
	AlignRight  Align = "RIGHT"
)

var aligns = []Align{AlignLeft, AlignCenter, AlignRight}

// Aligns are every alignment.
func Aligns() []string { return names(aligns) }

// Point is a stroke's point, relative to the stroke's position.
type Point struct{ X, Y float64 }

// Element is one object on the board.
//
// A connector's ends are the objects it is attached to (From, To) and stays attached to as they
// move; an end attached to nothing is a point: the start at (X, Y), the end at (X+Width,
// Y+Height), which is why a connector's width and height may be negative.
type Element struct {
	ID     string
	Kind   Kind
	X, Y   float64
	Width  float64
	Height float64
	// Text is a sticky note's or a shape's words, a text's, a connector's label or a frame's name.
	Text string
	// Colour is a label token's name (rule 15), empty for the kind's own.
	Colour shared.LabelToken
	Shape  Shape
	From   string
	To     string
	Route  Route
	Start  Head
	End    Head
	// Target is what a card draws.
	Target reference.Reference
	Locked bool
	// Points are a stroke's line; Pen what it is drawn with.
	Points []Point
	Pen    Pen
	// URL is a web link's address.
	URL string
	// Group names the group an object belongs to: chosen, moved and copied together.
	Group string
	// Media is the uploaded object an image or a file draws.
	Media shared.ID

	// The members of the scene's version 2 (specification §2.1). Each holds its zero value when it
	// is absent - its kind's default - which CheckScene also writes for a value equal to that
	// default, so that the stored form and Version see one absence.

	// StrokeColour is a shape's outline colour, a label token; empty for the ink.
	StrokeColour shared.LabelToken
	// StrokeWidth and StrokeStyle are the line of a shape, a connector, a stroke and a frame.
	StrokeWidth StrokeWidth
	StrokeStyle StrokeStyle
	// Fill is a shape's fill.
	Fill Fill
	// Rotation is degrees clockwise about the centre of a note, a shape, a text or a picture.
	Rotation float64
	// TextSize is the words' size in board units; TextAlign how they stand.
	TextSize  int
	TextAlign Align
	// FromSide and ToSide are the sides an attached connector's ends keep.
	FromSide, ToSide Side
	// Rows, Cols and Cells are a table's grid, row by row; ColWidths its columns' widths, none for
	// the width shared evenly; NoHead a table whose first row is not its head.
	Rows, Cols int
	Cells      [][]string
	ColWidths  []float64
	NoHead     bool
	// Slide is a frame's place among the slides, zero for reading order.
	Slide int
	// CoveredBy is private mode's cover on a note, a shape or a text: the account that put it while
	// private mode was on, zero when not covered. A courtesy of the clients' screens, never a
	// permission: nothing on the server is decided by it (specification-client §10.2).
	CoveredBy shared.ID
}

// Equal reports whether two objects are the same.
func (e Element) Equal(other Element) bool {
	if !slices.Equal(e.Points, other.Points) || !slices.Equal(e.ColWidths, other.ColWidths) ||
		!slices.EqualFunc(e.Cells, other.Cells, slices.Equal[[]string]) {
		return false
	}
	e.Points, other.Points = nil, nil
	return e.comparable() == other.comparable()
}

// comparable is the object without its points, a value `==` can compare.
func (e Element) comparable() any {
	type flat struct {
		ID, Text, From, To, URL, Group string
		Kind                           Kind
		X, Y, Width, Height            float64
		Colour                         shared.LabelToken
		Shape                          Shape
		Route                          Route
		Start, End                     Head
		Target                         reference.Reference
		Locked                         bool
		Pen                            Pen
		Media                          shared.ID
		StrokeColour                   shared.LabelToken
		StrokeWidth                    StrokeWidth
		StrokeStyle                    StrokeStyle
		Fill                           Fill
		Rotation                       float64
		TextSize, Rows, Cols, Slide    int
		TextAlign                      Align
		FromSide, ToSide               Side
		NoHead                         bool
		CoveredBy                      shared.ID
	}
	return flat{e.ID, e.Text, e.From, e.To, e.URL, e.Group, e.Kind, e.X, e.Y, e.Width, e.Height, e.Colour, e.Shape,
		e.Route, e.Start, e.End, e.Target, e.Locked, e.Pen, e.Media, e.StrokeColour, e.StrokeWidth, e.StrokeStyle,
		e.Fill, e.Rotation, e.TextSize, e.Rows, e.Cols, e.Slide, e.TextAlign, e.FromSide, e.ToSide, e.NoHead, e.CoveredBy}
}

// Words are the object's words: its text, and a table's cells row by row.
func (e Element) Words() []string {
	if e.Kind != KindTable {
		return []string{e.Text}
	}
	var out []string
	for _, row := range e.Cells {
		out = append(out, row...)
	}
	return out
}

// Scene is the board's objects in drawing order, the last on top.
type Scene struct{ Elements []Element }

// Equal reports whether two scenes hold the same objects in the same order.
func (s Scene) Equal(other Scene) bool {
	return slices.EqualFunc(s.Elements, other.Elements, func(a, b Element) bool { return a.Equal(b) })
}

// Frame answers the frame of that identifier.
func (s Scene) Frame(id string) (Element, bool) {
	for _, element := range s.Elements {
		if element.ID == id && element.Kind == KindFrame {
			return element, true
		}
	}
	return Element{}, false
}

// Within answers the objects inside a frame - the frame, whatever lies wholly inside it, and the
// connectors whose ends are: attached to one of those, or free at a point inside the frame - in
// drawing order.
func (s Scene) Within(frame Element) Scene {
	inside := map[string]bool{}
	var out []Element
	for _, element := range s.Elements {
		if element.Kind == KindConnector {
			continue
		}
		if element.ID == frame.ID || contains(frame, element) {
			inside[element.ID] = true
		}
	}
	for _, element := range s.Elements {
		switch {
		case element.Kind == KindConnector:
			start := inside[element.From] || (element.From == "" && holds(frame, element.X, element.Y))
			end := inside[element.To] || (element.To == "" && holds(frame, element.X+element.Width, element.Y+element.Height))
			if start && end {
				out = append(out, element)
			}
		case inside[element.ID]:
			out = append(out, element)
		}
	}
	return Scene{Elements: out}
}

// Uncovered answers the objects as they leave the board for people beyond its readers, with how
// many covered objects were left out: what private mode covers for the viewer - another person's
// object - is left out with the connectors attached to it, the viewer's own stay with their words,
// and no cover is kept, so a cover never travels (specification §7.1, as the clipboard's rule of
// specification-client §10.2).
func (s Scene) Uncovered(viewer shared.ID) (Scene, int) {
	away := map[string]bool{}
	for _, element := range s.Elements {
		if !element.CoveredBy.IsZero() && element.CoveredBy != viewer {
			away[element.ID] = true
		}
	}
	out := make([]Element, 0, len(s.Elements))
	for _, element := range s.Elements {
		if away[element.ID] || (element.Kind == KindConnector && (away[element.From] || away[element.To])) {
			continue
		}
		element.CoveredBy = ""
		out = append(out, element)
	}
	return Scene{Elements: out}, len(away)
}

func contains(frame, element Element) bool {
	left, top, right, bottom := box(frame)
	l, t, r, b := box(element)
	return l >= left && t >= top && r <= right && b <= bottom
}

func holds(frame Element, x, y float64) bool {
	left, top, right, bottom := box(frame)
	return x >= left && y >= top && x <= right && y <= bottom
}

func box(e Element) (left, top, right, bottom float64) {
	return math.Min(e.X, e.X+e.Width), math.Min(e.Y, e.Y+e.Height), math.Max(e.X, e.X+e.Width), math.Max(e.Y, e.Y+e.Height)
}

// References are what the scene points at: each card's object, and the `hubtask:` links of its
// texts and a table's cells, once each, the strongest drawing winning. A link back to the board
// itself is left out; one to a frame of it is kept, as the trigger of migration 0469 keeps it.
func (s Scene) References(self shared.ID) []reference.Found {
	var found []reference.Found
	index := map[reference.Reference]int{}
	add := func(f reference.Found) {
		if f.Reference.Kind == reference.KindWhiteboard && f.Reference.ID == self && f.Reference.Anchor == "" {
			return
		}
		if at, seen := index[f.Reference]; seen {
			if f.Strength == reference.Card && found[at].Strength == reference.Mention {
				found[at].Strength = reference.Card
			}
			return
		}
		index[f.Reference] = len(found)
		found = append(found, f)
	}
	for _, element := range s.Elements {
		if element.Kind == KindCard {
			add(reference.Found{Reference: element.Target, Strength: reference.Card})
		}
	}
	for _, element := range s.Elements {
		for _, words := range element.Words() {
			for _, f := range reference.Extract(words) {
				add(f)
			}
		}
	}
	return found
}

// LatestSceneVersion is the newest scene version this server reads and saves: a writer's awareness
// may claim no more (the relay's stamp).
const LatestSceneVersion = 2

// Version is the version of the scene its objects need: 2 while one object holds a table, an
// outline or a head of version 2, a card of anything but an entry or of a frame, or a member of
// version 2 set to anything but its kind's default; 1 otherwise. It is derived from what the scene
// holds, never stored, so a board whose last such object is gone reads as version 1 again.
func (s Scene) Version() int {
	for _, e := range s.Elements {
		if e.secondVersion() {
			return 2
		}
	}
	return 1
}

func (e Element) secondVersion() bool {
	switch {
	case e.Kind == KindTable:
		return true
	case e.Shape != "" && !slices.Contains(firstShapes, e.Shape):
		return true
	case (e.Start != "" && !slices.Contains(firstHeads, e.Start)) || (e.End != "" && !slices.Contains(firstHeads, e.End)):
		return true
	case e.Kind == KindCard && ((e.Target.Kind != "" && e.Target.Kind != reference.KindEntry) || e.Target.Anchor != ""):
		return true
	}
	return e.StrokeColour != "" || (e.StrokeWidth != "" && e.StrokeWidth != strokeWidthOf(e.Kind)) ||
		(e.StrokeStyle != "" && e.StrokeStyle != StrokeSolid) || (e.Fill != "" && e.Fill != FillSolid) ||
		e.Rotation != 0 || (e.TextSize != 0 && e.TextSize != DefaultTextSize) ||
		(e.TextAlign != "" && e.TextAlign != alignOf(e.Kind)) || e.FromSide != "" || e.ToSide != "" || e.Slide != 0
}

// strokeWidthOf is a kind's line when none is named: a connector's and a stroke's medium, a
// shape's and a frame's thin.
func strokeWidthOf(kind Kind) StrokeWidth {
	if kind == KindConnector || kind == KindStroke {
		return StrokeMedium
	}
	return StrokeThin
}

// alignOf is how a kind's words stand when no alignment is named: a shape's centred, every
// other's to the left.
func alignOf(kind Kind) Align {
	if kind == KindShape {
		return AlignCenter
	}
	return AlignLeft
}

// StrokeWidthOf answers an object's line width, its kind's default where none is named.
func (e Element) StrokeWidthOf() StrokeWidth {
	if e.StrokeWidth == "" {
		return strokeWidthOf(e.Kind)
	}
	return e.StrokeWidth
}

// TextAlignOf answers how an object's words stand, its kind's default where none is named.
func (e Element) TextAlignOf() Align {
	if e.TextAlign == "" {
		return alignOf(e.Kind)
	}
	return e.TextAlign
}

// TextSizeOf answers an object's text size, the default where none is named.
func (e Element) TextSizeOf() int {
	if e.TextSize == 0 {
		return DefaultTextSize
	}
	return e.TextSize
}

// Media are the uploaded objects the board's images and files draw, in drawing order, each once.
func (s Scene) Media() []shared.ID {
	var out []shared.ID
	for _, element := range s.Elements {
		if (element.Kind == KindImage || element.Kind == KindFile) && !slices.Contains(out, element.Media) {
			out = append(out, element.Media)
		}
	}
	return out
}

// WithMedia answers the objects with each picture and file that names a key of to naming its
// value instead: a template's office files, and a board's made from one, are copies of their own
// (specification §7.1). The scene itself is not changed.
func (s Scene) WithMedia(to map[shared.ID]shared.ID) Scene {
	out := make([]Element, len(s.Elements))
	for i, element := range s.Elements {
		if copied, ok := to[element.Media]; ok && (element.Kind == KindImage || element.Kind == KindFile) {
			element.Media = copied
		}
		out[i] = element
	}
	return Scene{Elements: out}
}

// Cards are the identifiers of the entries the board draws as cards, in drawing order.
func (s Scene) Cards() []shared.ID {
	var out []shared.ID
	for _, element := range s.Elements {
		if element.Kind == KindCard && element.Target.Kind == reference.KindEntry && !slices.Contains(out, element.Target.ID) {
			out = append(out, element.Target.ID)
		}
	}
	return out
}

var elementID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// CheckScene brings a scene to its stored form and judges it: identifiers unique and shaped as a
// reference's anchor, every kind, outline, route and end known, coordinates and sizes in bounds,
// words in normal form C and bounded, colours label tokens, a connector's ends objects of the
// board that are not connectors, a card's target a well-formed reference to an entry, a page or a
// board, and the members of version 2 within their bounds (specification §2.7). Today's rules run
// first, then those of version 2, element by element; the first refusal answers.
func CheckScene(scene Scene, form text.Normalizer) (Scene, error) {
	if len(scene.Elements) > MaxElements {
		return Scene{}, invalid("/elements", "whiteboards.too_many_elements").WithParams(map[string]string{"maximum": "5000"})
	}
	out := Scene{Elements: make([]Element, 0, len(scene.Elements))}
	kindOf := make(map[string]Kind, len(scene.Elements))
	for i, element := range scene.Elements {
		path := "/elements/" + strconv.Itoa(i)
		if !elementID.MatchString(element.ID) {
			return Scene{}, invalid(path+"/id", "whiteboards.element_id_malformed")
		}
		if _, seen := kindOf[element.ID]; seen {
			return Scene{}, invalid(path+"/id", "whiteboards.element_id_duplicate")
		}
		kindOf[element.ID] = element.Kind
	}
	for i, element := range scene.Elements {
		checked, err := checkElement(element, kindOf, "/elements/"+strconv.Itoa(i), form)
		if err != nil {
			return Scene{}, err
		}
		out.Elements = append(out.Elements, checked)
	}
	return out, nil
}

func checkElement(e Element, kindOf map[string]Kind, path string, form text.Normalizer) (Element, error) {
	if !slices.Contains(kinds, e.Kind) {
		return Element{}, invalid(path+"/kind", "whiteboards.element_kind_unknown")
	}
	for _, value := range []float64{e.X, e.Y} {
		if math.IsNaN(value) || math.Abs(value) > MaxCoordinate {
			return Element{}, invalid(path, "whiteboards.element_out_of_bounds")
		}
	}
	for _, value := range []float64{e.Width, e.Height} {
		// Only a connector runs backwards: its size is the vector from its start to its end.
		if math.IsNaN(value) || math.Abs(value) > MaxSize || (value < 0 && e.Kind != KindConnector) {
			return Element{}, invalid(path, "whiteboards.element_size_invalid")
		}
	}
	words, err := shared.NFC(e.Text, form)
	if err != nil {
		return Element{}, err
	}
	if utf8.RuneCountInString(words) > MaxTextLength {
		return Element{}, invalid(path+"/text", "whiteboards.element_text_too_long").WithParams(map[string]string{"maximum": "2000"})
	}
	if !utf8.ValidString(words) || strings.ContainsRune(words, 0) {
		return Element{}, invalid(path+"/text", "whiteboards.element_text_malformed")
	}
	e.Text = words
	if e.Group != "" && !elementID.MatchString(e.Group) {
		return Element{}, invalid(path+"/group", "whiteboards.element_group_malformed")
	}
	if e.Colour != "" && !shared.IsLabelToken(string(e.Colour)) {
		return Element{}, invalid(path+"/colour", "whiteboards.element_colour_unknown")
	}
	// Each kind keeps only what it draws, so that a stray member of another kind is not stored.
	switch e.Kind {
	case KindShape:
		if e.Shape == "" {
			e.Shape = ShapeRectangle
		}
		if !slices.Contains(shapes, e.Shape) {
			return Element{}, invalid(path+"/shape", "whiteboards.element_shape_unknown")
		}
	default:
		e.Shape = ""
	}
	if e.Kind == KindConnector {
		if e.Route == "" {
			e.Route = RouteStraight
		}
		if e.Start == "" {
			e.Start = HeadNone
		}
		if e.End == "" {
			e.End = HeadArrow
		}
		if !slices.Contains(routes, e.Route) {
			return Element{}, invalid(path+"/route", "whiteboards.connector_route_unknown")
		}
		if !slices.Contains(heads, e.Start) || !slices.Contains(heads, e.End) {
			return Element{}, invalid(path, "whiteboards.connector_head_unknown")
		}
		for _, end := range []struct{ field, id string }{{"/from", e.From}, {"/to", e.To}} {
			if end.id == "" {
				continue
			}
			kind, ok := kindOf[end.id]
			if !ok || kind == KindConnector || end.id == e.ID {
				return Element{}, invalid(path+end.field, "whiteboards.connector_end_unknown")
			}
		}
	} else {
		e.From, e.To, e.Route, e.Start, e.End = "", "", "", "", ""
	}
	if e.Kind == KindStroke {
		if e.Pen == "" {
			e.Pen = PenPen
		}
		if !slices.Contains(pens, e.Pen) {
			return Element{}, invalid(path+"/pen", "whiteboards.stroke_pen_unknown")
		}
		if len(e.Points) < 1 || len(e.Points) > MaxStrokePoints {
			return Element{}, invalid(path+"/points", "whiteboards.stroke_points_invalid").WithParams(map[string]string{"maximum": strconv.Itoa(MaxStrokePoints)})
		}
		for _, point := range e.Points {
			if math.IsNaN(point.X) || math.IsNaN(point.Y) || point.X < 0 || point.Y < 0 || point.X > e.Width || point.Y > e.Height {
				return Element{}, invalid(path+"/points", "whiteboards.stroke_points_invalid").WithParams(map[string]string{"maximum": strconv.Itoa(MaxStrokePoints)})
			}
		}
		e.Text = ""
	} else {
		e.Points, e.Pen = nil, ""
	}
	if e.Kind == KindLink {
		normal, ok := NormalWebAddress(e.URL)
		if !ok {
			return Element{}, invalid(path+"/url", "whiteboards.link_url_invalid")
		}
		e.URL = normal
	} else {
		e.URL = ""
	}
	if e.Kind == KindImage || e.Kind == KindFile {
		if e.Media.IsZero() {
			return Element{}, invalid(path+"/media_id", "whiteboards.media_missing")
		}
	} else {
		e.Media = ""
	}
	if e.Kind == KindCard {
		if !slices.Contains(cardTargets, e.Target.Kind) {
			return Element{}, invalid(path+"/target", "whiteboards.card_target_unsupported")
		}
		anchor := e.Target.Anchor
		if e.Target.Kind != reference.KindWhiteboard {
			// Only a board has frames to name; an entry's or a page's anchor is not carried.
			anchor = ""
		} else if anchor != "" && !elementID.MatchString(anchor) {
			return Element{}, invalid(path+"/target/anchor", "whiteboards.card_anchor_malformed")
		}
		target, err := reference.New(e.Target.Kind, e.Target.ID, anchor)
		if err != nil {
			return Element{}, invalid(path+"/target", "whiteboards.card_target_malformed")
		}
		e.Target = target
	} else {
		e.Target = reference.Reference{}
	}
	return checkSecond(e, path, form)
}

// WebAddress reports whether an address is one a web link may carry: NormalWebAddress's answer.
func WebAddress(address string) bool {
	_, ok := NormalWebAddress(address)
	return ok
}

// NormalWebAddress writes an address as a browser writes it where a character would be hidden:
// each control, format or separator character (Unicode Cc, Cf, Zs, Zl, Zp) outside the host as its
// UTF-8 `%XX`, so that U+202E cannot turn the text around (UTR #36 §2.5). It answers false where
// the host holds one - a browser refuses or silently drops it there - or where the result is no
// http or https address with a host of at most MaxURLLength.
func NormalWebAddress(address string) (string, bool) {
	hostStart := strings.Index(address, "://") + len("://")
	if hostStart < len("://") {
		return "", false
	}
	hostEnd := len(address)
	if end := strings.IndexAny(address[hostStart:], "/?#"); end >= 0 {
		hostEnd = hostStart + end
	}
	if strings.IndexFunc(address[hostStart:hostEnd], hidden) >= 0 {
		return "", false
	}
	normal := address[:hostEnd] + encodeHidden(address[hostEnd:])
	parsed, err := url.Parse(normal)
	if err != nil || len(normal) > MaxURLLength || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return "", false
	}
	return normal, true
}

// hidden is a character a reader cannot see where it stands: a control, a format or a separator.
func hidden(r rune) bool {
	return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zs, unicode.Zl, unicode.Zp)
}

// encodeHidden writes each hidden character's UTF-8 bytes as `%XX`.
func encodeHidden(part string) string {
	if strings.IndexFunc(part, hidden) < 0 {
		return part
	}
	var out strings.Builder
	for _, r := range part {
		if !hidden(r) {
			out.WriteRune(r)
			continue
		}
		var buffer [utf8.UTFMax]byte
		for _, b := range buffer[:utf8.EncodeRune(buffer[:], r)] {
			fmt.Fprintf(&out, "%%%02X", b)
		}
	}
	return out.String()
}

// cardTargets are what a card may draw.
var cardTargets = []reference.Kind{reference.KindEntry, reference.KindPage, reference.KindWhiteboard}

// carries answers whether a kind carries a member of version 2 (specification §2.3).
func carries(kind Kind, kinds ...Kind) bool { return slices.Contains(kinds, kind) }

// CarriesTextSize answers whether a kind carries a text size (specification §2.3).
func (k Kind) CarriesTextSize() bool {
	return carries(k, KindSticky, KindShape, KindText, KindConnector, KindFrame, KindTable)
}

// checkSecond judges the members of version 2 an object's kind carries and clears the rest; a
// value equal to the kind's default is written as absent.
func checkSecond(e Element, path string, form text.Normalizer) (Element, error) {
	if carries(e.Kind, KindSticky, KindShape, KindText, KindImage) {
		if math.IsNaN(e.Rotation) || e.Rotation < 0 || e.Rotation >= 360 {
			return Element{}, invalid(path+"/rotation", "whiteboards.element_rotation_invalid")
		}
	} else {
		e.Rotation = 0
	}
	if e.Kind.CarriesTextSize() {
		if e.TextSize != 0 && (e.TextSize < MinTextSize || e.TextSize > MaxTextSize) {
			return Element{}, TextSizeInvalid(path + "/text_size")
		}
		if e.TextSize == DefaultTextSize {
			e.TextSize = 0
		}
	} else {
		e.TextSize = 0
	}
	if carries(e.Kind, KindSticky, KindShape, KindText, KindTable) {
		if e.TextAlign != "" && !slices.Contains(aligns, e.TextAlign) {
			return Element{}, invalid(path+"/text_align", "whiteboards.element_align_unknown")
		}
		if e.TextAlign == alignOf(e.Kind) {
			e.TextAlign = ""
		}
	} else {
		e.TextAlign = ""
	}
	if carries(e.Kind, KindShape, KindConnector, KindStroke, KindFrame) {
		if e.StrokeWidth != "" && !slices.Contains(strokeWidths, e.StrokeWidth) {
			return Element{}, invalid(path+"/stroke_width", "whiteboards.element_stroke_unknown")
		}
		if e.StrokeStyle != "" && !slices.Contains(strokeStyles, e.StrokeStyle) {
			return Element{}, invalid(path+"/stroke_style", "whiteboards.element_stroke_unknown")
		}
		if e.StrokeWidth == strokeWidthOf(e.Kind) {
			e.StrokeWidth = ""
		}
		if e.StrokeStyle == StrokeSolid {
			e.StrokeStyle = ""
		}
	} else {
		e.StrokeWidth, e.StrokeStyle = "", ""
	}
	if e.Kind == KindShape {
		if e.StrokeColour != "" && !shared.IsLabelToken(string(e.StrokeColour)) {
			return Element{}, invalid(path+"/stroke_token", "whiteboards.element_colour_unknown")
		}
		if e.Fill != "" && !slices.Contains(fills, e.Fill) {
			return Element{}, invalid(path+"/fill", "whiteboards.element_fill_unknown")
		}
		if e.Fill == FillSolid {
			e.Fill = ""
		}
	} else {
		e.StrokeColour, e.Fill = "", ""
	}
	if e.Kind == KindConnector {
		for _, side := range []struct {
			field string
			side  *Side
			end   string
		}{{"/from_side", &e.FromSide, e.From}, {"/to_side", &e.ToSide, e.To}} {
			if *side.side != "" && !slices.Contains(sides, *side.side) {
				return Element{}, invalid(path+side.field, "whiteboards.connector_side_unknown")
			}
			if side.end == "" {
				// A free end is a point; it has no side to keep.
				*side.side = ""
			}
		}
	} else {
		e.FromSide, e.ToSide = "", ""
	}
	if e.Kind == KindTable {
		checked, err := checkTable(e, path, form)
		if err != nil {
			return Element{}, err
		}
		e = checked
	} else {
		e.Rows, e.Cols, e.Cells, e.ColWidths, e.NoHead = 0, 0, nil, nil, false
	}
	if e.Kind == KindFrame {
		if e.Slide != 0 && (e.Slide < 1 || e.Slide > MaxSlide) {
			return Element{}, SlideInvalid(path + "/slide")
		}
	} else {
		e.Slide = 0
	}
	if !carries(e.Kind, KindSticky, KindShape, KindText) {
		e.CoveredBy = ""
	}
	return e, nil
}

// checkTable judges a table's grid: its shape within the bounds, every row as wide as the table,
// every cell's words as an object's words are judged. A refusal names the member that is wrong:
// `rows` or `cols` out of bounds, `cells` of another shape.
func checkTable(e Element, path string, form text.Normalizer) (Element, error) {
	if e.Rows < 1 || e.Rows > MaxTableRows {
		return Element{}, TableShapeInvalid(path + "/rows")
	}
	if e.Cols < 1 || e.Cols > MaxTableCols {
		return Element{}, TableShapeInvalid(path + "/cols")
	}
	if len(e.Cells) != e.Rows {
		return Element{}, TableShapeInvalid(path + "/cells")
	}
	for _, row := range e.Cells {
		if len(row) != e.Cols {
			return Element{}, TableShapeInvalid(path + "/cells")
		}
	}
	if e.ColWidths != nil {
		if len(e.ColWidths) != e.Cols {
			return Element{}, TableShapeInvalid(path + "/col_widths")
		}
		for _, width := range e.ColWidths {
			if math.IsNaN(width) || width < MinColumnWidth || width > MaxSize {
				return Element{}, TableShapeInvalid(path + "/col_widths")
			}
		}
	}
	cells := make([][]string, len(e.Cells))
	for r, row := range e.Cells {
		cells[r] = make([]string, len(row))
		for c, cell := range row {
			at := func() map[string]string {
				return map[string]string{"row": strconv.Itoa(r + 1), "col": strconv.Itoa(c + 1)}
			}
			words, err := shared.NFC(cell, form)
			if err != nil {
				return Element{}, err
			}
			if utf8.RuneCountInString(words) > MaxTextLength {
				too := at()
				too["maximum"] = strconv.Itoa(MaxTextLength)
				return Element{}, invalid(path+"/cells", "whiteboards.table_cell_too_long").WithParams(too)
			}
			if !utf8.ValidString(words) || strings.ContainsRune(words, 0) {
				return Element{}, invalid(path+"/cells", "whiteboards.table_cell_malformed").WithParams(at())
			}
			cells[r][c] = words
		}
	}
	e.Cells = cells
	// A table's words are its cells; it carries no text of its own.
	e.Text = ""
	return e, nil
}

// TextSizeInvalid is the refusal of a text size outside its bounds or not a whole number; a door
// that reads a fraction answers it as the domain does.
func TextSizeInvalid(path string) *shared.Error {
	return invalid(path, "whiteboards.element_text_size_invalid").
		WithParams(map[string]string{"minimum": strconv.Itoa(MinTextSize), "maximum": strconv.Itoa(MaxTextSize)})
}

// TableShapeInvalid is the refusal of a table's grid outside its bounds or not whole.
func TableShapeInvalid(path string) *shared.Error {
	return invalid(path, "whiteboards.table_shape_invalid").
		WithParams(map[string]string{"max_rows": strconv.Itoa(MaxTableRows), "max_cols": strconv.Itoa(MaxTableCols)})
}

// SlideInvalid is the refusal of a frame's slide outside its bounds or not a whole number.
func SlideInvalid(path string) *shared.Error {
	return invalid(path, "whiteboards.frame_slide_invalid")
}

func names[T ~string](values []T) []string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = string(value)
	}
	return out
}
