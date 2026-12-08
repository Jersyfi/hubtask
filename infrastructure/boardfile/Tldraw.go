// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"encoding/json"
	"math"
	"slices"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// tldrawColours are tldraw's named colours as label colours (§6.4.5, §6.4.0 step 1).
var tldrawColours = map[string]shared.LabelToken{
	"black": "", "grey": shared.LabelTokenSlate, "light-violet": shared.LabelTokenViolet, "violet": shared.LabelTokenViolet,
	"blue": shared.LabelTokenBlue, "light-blue": shared.LabelTokenTeal, "yellow": shared.LabelTokenAmber,
	"orange": shared.LabelTokenOrange, "green": shared.LabelTokenGreen, "light-green": shared.LabelTokenLime,
	"light-red": shared.LabelTokenRed, "red": shared.LabelTokenRed, "white": "",
}

// tldrawDocument is a tldraw file as it is read: each kind of record a conversion reads kept apart,
// each up to the most a board can use and counted on past it, and the record being read.
type tldrawDocument struct {
	shapes []tldrawRecord
	pages  []tldrawPage
	// bound holds each arrow's bound ends, start and end, by the arrow's id; assets each asset's
	// source by its id.
	bound                                             map[string][2]string
	assets                                            map[string]string
	shapeCount, pageCount, arrowsPassed, assetsPassed int
	scratch                                           tldrawRecord
}

// tldrawPage is a page record: its id, name and place in the file's order.
type tldrawPage struct{ ID, Name, Index string }

// tldrawRecord is a record of a tldraw file with only what is read of it: a shape, a page, a binding
// or an asset. Its members are read leniently: one of another kind reads as absent.
type tldrawRecord struct {
	ID, TypeName, Type, ParentID, Index, Name, FromID, ToID string
	X, Y, Rotation, Opacity                                 float64
	hasOpacity, IsLocked                                    bool
	Props                                                   tldrawProps
}

type tldrawProps struct {
	Geo, Color, Fill, Dash, Size, Align, TextAlign, Name, URL, AssetID, Src, Kind string
	ArrowheadStart, ArrowheadEnd, Text, Terminal                                  string
	W, H, GrowY, Scale, Bend                                                      float64
	hasText, cropped, unreadable                                                  bool
	rich                                                                          richText
	Points                                                                        []domain.Point
	Start, End                                                                    tldrawEnd
	// indexed holds the points given by their ids until they are put in their order, and point the
	// point being read: kept here, so that a record reuses them.
	indexed []tldrawPoint
	point   tldrawPoint
}

type tldrawPoint struct {
	X, Y  float64
	Index string
}

type tldrawEnd struct {
	X, Y         float64
	BoundShapeID string
}

var tldrawMembers = []member[tldrawDocument]{
	{name: "records", read: func(j *jsonStream, d *tldrawDocument) error {
		_, err := j.list(func() error { return d.record(j) })
		return err
	}},
}

// record reads one record into the scratch record and keeps what a conversion reads of it, each
// kind within its own bound, so that no kind takes another's room: at most two shapes for each
// object a board holds (a group makes none), a page for each frame, the ends of an arrow for each
// shape kept, an asset for each. A kind past its bound is counted, and the file is refused.
func (d *tldrawDocument) record(j *jsonStream) error {
	d.scratch = tldrawRecord{Props: tldrawProps{Points: d.scratch.Props.Points[:0], indexed: d.scratch.Props.indexed[:0]}}
	if _, err := object(j, &d.scratch, tldrawRecordMembers); err != nil {
		return err
	}
	record := d.scratch
	switch record.TypeName {
	case "shape":
		if d.shapeCount++; d.shapeCount <= 2*domain.MaxElements {
			record.Props.Points, record.Props.indexed = slices.Clone(record.Props.Points), nil
			d.shapes = append(d.shapes, record)
		}
	case "page":
		if d.pageCount++; d.pageCount <= domain.MaxElements {
			d.pages = append(d.pages, tldrawPage{ID: record.ID, Name: record.Name, Index: record.Index})
		}
	case "binding":
		if record.Type != "arrow" {
			return nil
		}
		ends, seen := d.bound[record.FromID]
		if !seen && len(d.bound) >= 2*domain.MaxElements {
			d.arrowsPassed++
			return nil
		}
		switch record.Props.Terminal {
		case "start":
			ends[0] = record.ToID
		case "end":
			ends[1] = record.ToID
		}
		d.bound[record.FromID] = ends
	case "asset":
		if _, seen := d.assets[record.ID]; seen {
			return nil
		}
		if len(d.assets) >= 2*domain.MaxElements {
			d.assetsPassed++
			return nil
		}
		d.assets[record.ID] = record.Props.Src
	}
	return nil
}

// refusal answers the refusal of a file holding a kind past its bound; nil for none.
func (d *tldrawDocument) refusal() error {
	switch {
	case d.shapeCount > 2*domain.MaxElements:
		return tooMany(d.shapeCount)
	case d.pageCount > domain.MaxElements:
		return tooMany(d.pageCount)
	case d.arrowsPassed > 0:
		return tooMany(len(d.bound) + d.arrowsPassed)
	case d.assetsPassed > 0:
		// Unused assets take no room on a board, so the bound passed is the assets', not MaxFiles.
		return domain.ConvertTooManyParts(2 * domain.MaxElements)
	}
	return nil
}

var tldrawRecordMembers = []member[tldrawRecord]{
	lenientMember("id", func(r *tldrawRecord) *string { return &r.ID }),
	lenientMember("typeName", func(r *tldrawRecord) *string { return &r.TypeName }),
	lenientMember("type", func(r *tldrawRecord) *string { return &r.Type }),
	lenientMember("parentId", func(r *tldrawRecord) *string { return &r.ParentID }),
	lenientMember("index", func(r *tldrawRecord) *string { return &r.Index }),
	lenientMember("name", func(r *tldrawRecord) *string { return &r.Name }),
	lenientMember("fromId", func(r *tldrawRecord) *string { return &r.FromID }),
	lenientMember("toId", func(r *tldrawRecord) *string { return &r.ToID }),
	lenientMember("x", func(r *tldrawRecord) *float64 { return &r.X }),
	lenientMember("y", func(r *tldrawRecord) *float64 { return &r.Y }),
	lenientMember("rotation", func(r *tldrawRecord) *float64 { return &r.Rotation }),
	{name: "opacity", read: func(j *jsonStream, r *tldrawRecord) error {
		r.hasOpacity = true
		return j.lenient(&r.Opacity)
	}},
	lenientMember("isLocked", func(r *tldrawRecord) *bool { return &r.IsLocked }),
	{name: "props", read: func(j *jsonStream, r *tldrawRecord) error {
		_, err := object(j, &r.Props, tldrawPropsMembers)
		return err
	}},
}

var tldrawPropsMembers, tldrawSegmentMembers []member[tldrawProps]

func init() {
	tldrawPropsMembers = []member[tldrawProps]{
		lenientMember("geo", func(p *tldrawProps) *string { return &p.Geo }),
		lenientMember("color", func(p *tldrawProps) *string { return &p.Color }),
		lenientMember("fill", func(p *tldrawProps) *string { return &p.Fill }),
		lenientMember("dash", func(p *tldrawProps) *string { return &p.Dash }),
		lenientMember("size", func(p *tldrawProps) *string { return &p.Size }),
		lenientMember("align", func(p *tldrawProps) *string { return &p.Align }),
		lenientMember("textAlign", func(p *tldrawProps) *string { return &p.TextAlign }),
		lenientMember("name", func(p *tldrawProps) *string { return &p.Name }),
		lenientMember("url", func(p *tldrawProps) *string { return &p.URL }),
		lenientMember("assetId", func(p *tldrawProps) *string { return &p.AssetID }),
		lenientMember("src", func(p *tldrawProps) *string { return &p.Src }),
		lenientMember("kind", func(p *tldrawProps) *string { return &p.Kind }),
		lenientMember("arrowheadStart", func(p *tldrawProps) *string { return &p.ArrowheadStart }),
		lenientMember("arrowheadEnd", func(p *tldrawProps) *string { return &p.ArrowheadEnd }),
		lenientMember("terminal", func(p *tldrawProps) *string { return &p.Terminal }),
		lenientMember("w", func(p *tldrawProps) *float64 { return &p.W }),
		lenientMember("h", func(p *tldrawProps) *float64 { return &p.H }),
		lenientMember("growY", func(p *tldrawProps) *float64 { return &p.GrowY }),
		lenientMember("scale", func(p *tldrawProps) *float64 { return &p.Scale }),
		lenientMember("bend", func(p *tldrawProps) *float64 { return &p.Bend }),
		{name: "text", read: func(j *jsonStream, p *tldrawProps) error {
			p.hasText = true
			return j.lenient(&p.Text)
		}},
		{name: "richText", read: func(j *jsonStream, p *tldrawProps) error {
			rich, err := readRichText(j)
			p.rich, p.hasText = rich, true
			return err
		}},
		{name: "crop", read: func(j *jsonStream, p *tldrawProps) error {
			value, err := j.scan()
			p.cropped = !value.null
			return err
		}},
		{name: "segments", read: func(j *jsonStream, p *tldrawProps) error {
			_, err := j.list(func() error {
				before := len(p.Points)
				_, err := object(j, p, tldrawSegmentMembers)
				if len(p.Points) == before {
					p.unreadable = true
				}
				return err
			})
			return err
		}},
		{name: "points", read: tldrawPoints},
		{name: "start", read: func(j *jsonStream, p *tldrawProps) error {
			_, err := object(j, &p.Start, tldrawEndMembers)
			return err
		}},
		{name: "end", read: func(j *jsonStream, p *tldrawProps) error {
			_, err := object(j, &p.End, tldrawEndMembers)
			return err
		}},
	}
	tldrawSegmentMembers = []member[tldrawProps]{{name: "points", read: tldrawPoints}}
}

var tldrawEndMembers = []member[tldrawEnd]{
	lenientMember("x", func(e *tldrawEnd) *float64 { return &e.X }),
	lenientMember("y", func(e *tldrawEnd) *float64 { return &e.Y }),
	lenientMember("boundShapeId", func(e *tldrawEnd) *string { return &e.BoundShapeID }),
}

var tldrawPointMembers = []member[tldrawPoint]{
	lenientMember("x", func(p *tldrawPoint) *float64 { return &p.X }),
	lenientMember("y", func(p *tldrawPoint) *float64 { return &p.Y }),
	lenientMember("index", func(p *tldrawPoint) *string { return &p.Index }),
}

// tldrawPoints reads points given as a list, or as an object of points by their ids put in the
// order of their index, each counted against the document's numbers before it is read.
func tldrawPoints(j *jsonStream, p *tldrawProps) error {
	read := func(indexed bool) error {
		if j.numbers -= 2; j.numbers < 0 {
			return j.tooLarge()
		}
		p.point = tldrawPoint{}
		_, err := object(j, &p.point, tldrawPointMembers)
		if indexed {
			p.indexed = append(p.indexed, p.point)
		} else {
			p.Points = append(p.Points, domain.Point{X: p.point.X, Y: p.point.Y})
		}
		return err
	}
	if err := j.tick(); err != nil {
		return err
	}
	token, err := j.decoder.Token()
	switch {
	case err != nil:
		return j.malformed()
	case token == nil:
		return nil
	case token == json.Delim('['):
	case token == json.Delim('{'):
		if j.depth++; j.depth > domain.MaxNesting {
			return domain.ConvertTooDeep()
		}
		p.indexed = p.indexed[:0]
		for j.decoder.More() {
			if _, err := j.decoder.Token(); err != nil {
				return j.malformed()
			}
			if err := read(true); err != nil {
				return err
			}
		}
		slices.SortStableFunc(p.indexed, func(a, b tldrawPoint) int { return strings.Compare(a.Index, b.Index) })
		for _, point := range p.indexed {
			p.Points = append(p.Points, domain.Point{X: point.X, Y: point.Y})
		}
		return j.close()
	default:
		return j.malformed()
	}
	if j.depth++; j.depth > domain.MaxNesting {
		return domain.ConvertTooDeep()
	}
	for j.decoder.More() {
		if err := read(false); err != nil {
			return err
		}
	}
	return j.close()
}

// tldraw reads a tldraw file (§6.4.5): its shapes made absolute through the frames and groups that
// hold them, its arrows' bindings as a connector's ends, several pages as frames side by side.
func (r *reading) tldraw(data []byte) error {
	j := newJSONStream(r.ctx, data, domain.FormatTldraw)
	document := &tldrawDocument{bound: map[string][2]string{}, assets: map[string]string{}}
	if ok, err := object(j, document, tldrawMembers); err != nil {
		return err
	} else if !ok {
		return domain.ConvertMalformed(domain.FormatTldraw)
	}
	if err := j.end(); err != nil {
		return err
	}
	if err := document.refusal(); err != nil {
		return err
	}
	t := newTldrawBoard(document)
	laidOut := t.layout()
	for _, shapes := range laidOut {
		for _, each := range shapes {
			if id := t.records[each.shape].ID; t.records[each.shape].Type != "group" {
				t.idOf[id] = r.ids.take(strings.TrimPrefix(id, "shape:"))
			}
		}
	}
	var pages []page
	for n, shapes := range laidOut {
		elements, err := r.tldrawPage(t, shapes)
		if err != nil {
			return err
		}
		name := ""
		if p := t.pages[n]; p >= 0 {
			name = t.pageList[p].Name
		}
		pages = append(pages, page{name: name, elements: elements})
	}
	if t.pictures.found > domain.MaxFiles {
		return domain.ConvertTooManyFiles(t.pictures.found, domain.MaxFiles)
	}
	var elements []domain.Element
	if len(pages) > 1 {
		elements = r.sideBySide(pages)
	} else if len(pages) == 1 {
		elements = pages[0].elements
	}
	r.elements = framesFirst(attachedOnly(elements))
	return nil
}

// tldrawBoard is a file's records as a conversion reads them: shapes by id and by the record holding
// them, pages in their order (an index into pageList, -1 for none), arrows' bindings, assets.
type tldrawBoard struct {
	records  []tldrawRecord
	pageList []tldrawPage
	at       map[string]int
	children map[string][]int
	pages    []int
	bound    map[string][2]string
	assets   map[string]string
	pictures *drawioPictures
	idOf     map[string]string
}

func newTldrawBoard(d *tldrawDocument) *tldrawBoard {
	records := d.shapes
	t := &tldrawBoard{
		records: records, pageList: d.pages, at: map[string]int{}, children: map[string][]int{}, bound: d.bound,
		assets: d.assets, idOf: map[string]string{},
		pictures: &drawioPictures{refs: map[string]string{}, all: newBudget(domain.MaxArchiveYield)},
	}
	for i, record := range records {
		if _, seen := t.at[record.ID]; !seen {
			t.at[record.ID] = i
			t.children[record.ParentID] = append(t.children[record.ParentID], i)
		}
	}
	for i := range d.pages {
		t.pages = append(t.pages, i)
	}
	slices.SortStableFunc(t.pages, func(a, b int) int { return strings.Compare(d.pages[a].Index, d.pages[b].Index) })
	byIndex := func(a, b int) int { return strings.Compare(records[a].Index, records[b].Index) }
	for parent := range t.children {
		slices.SortStableFunc(t.children[parent], byIndex)
	}
	if len(t.pages) == 0 {
		t.pages = []int{-1}
	}
	return t
}

// spot is a shape's place on its page: its top left, its turn in radians, and the outermost group
// holding it with how many groups do.
type spot struct {
	x, y, turn float64
	group      string
	groups     int
}

// laid is a shape in drawing order with its place.
type laid struct {
	shape int
	at    spot
}

// layout answers each page's shapes in drawing order: each shape before what it holds, the shapes of
// one parent by their index. A shape no page holds - its parent missing, or one of a cycle - stands
// on the first page.
func (t *tldrawBoard) layout() [][]laid {
	seen := make([]bool, len(t.records))
	var order []laid
	var visit func(i int, holder spot)
	visit = func(i int, holder spot) {
		if seen[i] {
			return
		}
		seen[i] = true
		s := t.records[i]
		sin, cos := math.Sincos(holder.turn)
		x, y := coordinate(s.X), coordinate(s.Y)
		here := spot{x: holder.x + x*cos - y*sin, y: holder.y + x*sin + y*cos, turn: holder.turn + coordinate(s.Rotation),
			group: holder.group, groups: holder.groups}
		if s.Type == "group" {
			if here.group == "" {
				here.group = s.ID
			}
			here.groups++
		}
		order = append(order, laid{shape: i, at: here})
		for _, child := range t.children[s.ID] {
			visit(child, here)
		}
	}
	pages := make([][]laid, len(t.pages))
	for n, p := range t.pages {
		order = nil
		if p >= 0 {
			for _, i := range t.children[t.pageList[p].ID] {
				visit(i, spot{})
			}
		}
		pages[n] = order
	}
	order = pages[0]
	for i := range t.records {
		if !seen[i] {
			visit(i, spot{})
		}
	}
	pages[0] = order
	return pages
}

// tldrawPage makes the objects of one page's shapes.
func (r *reading) tldrawPage(t *tldrawBoard, shapes []laid) ([]domain.Element, error) {
	groups := newGroups()
	var out []domain.Element
	for k, each := range shapes {
		if k%tick == 0 {
			if err := r.ctx.Err(); err != nil {
				return nil, err
			}
		}
		made, err := r.tldrawShape(t, t.records[each.shape], each.at)
		if err != nil {
			return nil, err
		}
		for n := range made {
			if each.at.group != "" && made[n].Kind != domain.KindConnector {
				made[n].Group = groups.of(strings.TrimPrefix(each.at.group, "shape:"))
			}
		}
		if each.at.groups > 1 && len(made) > 0 {
			r.report.Add(domain.ReportGroupFlattened, made[0].ID)
		}
		out = append(out, made...)
	}
	return out, nil
}

// tldrawOutlines are tldraw's geo kinds as the board's outlines; any other is a rectangle.
var tldrawOutlines = map[string]domain.Shape{
	"rectangle": domain.ShapeRectangle, "ellipse": domain.ShapeEllipse, "triangle": domain.ShapeTriangle,
	"diamond": domain.ShapeDiamond, "pentagon": domain.ShapePentagon, "hexagon": domain.ShapeHexagon,
	"octagon": domain.ShapeOctagon, "star": domain.ShapeStar, "cloud": domain.ShapeCloud, "trapezoid": domain.ShapeTrapezoid,
	"arrow-right": domain.ShapeArrowRight, "arrow-left": domain.ShapeArrowLeft, "rhombus": domain.ShapeParallelogram,
	"rhombus-2": domain.ShapeParallelogram, "oval": domain.ShapePill,
}

// tldrawHeads are tldraw's arrowheads as the board's heads; replaced ones are counted.
var tldrawHeads = map[string]domain.Head{
	"": domain.HeadNone, "none": domain.HeadNone, "arrow": domain.HeadArrow, "triangle": domain.HeadTriangle,
	"dot": domain.HeadCircle, "diamond": domain.HeadDiamond, "bar": domain.HeadBar,
}

var tldrawReplacedHeads = map[string]domain.Head{"pipe": domain.HeadBar, "square": domain.HeadBar, "inverted": domain.HeadArrow}

var tldrawSizes = map[string]struct {
	text int
	line domain.StrokeWidth
}{
	"s": {12, domain.StrokeThin}, "m": {14, domain.StrokeMedium}, "l": {18, domain.StrokeThick}, "xl": {24, domain.StrokeThick},
}

var tldrawAligns = map[string]domain.Align{"start": domain.AlignLeft, "middle": domain.AlignCenter, "end": domain.AlignRight}

// tldrawShape makes a shape's objects at its place.
func (r *reading) tldrawShape(t *tldrawBoard, s tldrawRecord, at spot) ([]domain.Element, error) {
	id, props := t.idOf[s.ID], s.Props
	width, height := math.Max(0, coordinate(props.W)), math.Max(0, coordinate(props.H))
	out := domain.Element{ID: id, Locked: s.IsLocked}
	if s.hasOpacity && s.Opacity < 1 {
		r.report.Add(domain.ReportOpacityDropped, id)
	}
	size, sized := tldrawSizes[props.Size]
	switch s.Type {
	case "geo":
		outline, known := tldrawOutlines[props.Geo]
		if !known {
			outline = domain.ShapeRectangle
			r.report.AddSource(domain.ReportOutlineReplaced, props.Geo)
		}
		ink := r.named(tldrawColours, props.Color, false, id)
		out.Kind, out.Shape, out.StrokeColour = domain.KindShape, outline, ink.token
		switch props.Fill {
		case "", "none":
			out.Fill = domain.FillNone
		case "semi":
		default:
			out.Colour = ink.token
			if props.Fill == "pattern" || props.Fill == "lined-fill" {
				r.report.Add(domain.ReportFillStyleSolid, id)
			}
		}
		r.tldrawText(&out, props, size.text, sized)
		out.TextAlign = tldrawAligns[strings.TrimSuffix(props.Align, "-legacy")]
	case "note":
		scale := props.Scale
		if !(scale > 0) {
			scale = 1
		}
		width, height = 200*scale, (200+math.Max(0, coordinate(props.GrowY)))*scale
		out.Kind, out.Colour = domain.KindSticky, r.named(tldrawColours, props.Color, true, id).token
		r.tldrawText(&out, props, size.text, sized)
		out.TextAlign = tldrawAligns[strings.TrimSuffix(props.Align, "-legacy")]
	case "text":
		out.Kind, out.Colour = domain.KindText, r.named(tldrawColours, props.Color, false, id).token
		r.tldrawText(&out, props, size.text, sized)
		out.TextAlign = tldrawAligns[strings.TrimSuffix(props.TextAlign, "-legacy")]
		lines := strings.Count(out.Text, "\n") + 1
		// tldraw keeps no text's height; an estimate the client corrects, as it measures words.
		height = math.Ceil(float64(lines) * float64(max(out.TextSize, domain.DefaultTextSize)) * 1.4)
	case "frame":
		out.Kind, out.Text = domain.KindFrame, r.plainWords(props.Name, id)
		out.Colour = r.named(tldrawColours, props.Color, true, id).token
	case "draw", "highlight", "line":
		return r.tldrawStroke(s, out, at, size.line, sized), nil
	case "image":
		ref, err := r.tldrawPicture(t, props.AssetID)
		if err != nil || ref == "" {
			return nil, err
		}
		out.Kind, out.Media = domain.KindImage, shared.ID(ref)
		if props.cropped {
			r.report.Add(domain.ReportCropDropped, id)
		}
	case "bookmark", "embed":
		if !domain.WebAddress(props.URL) {
			r.report.AddSource(domain.ReportEmbedLeftOut, s.Type)
			return nil, nil
		}
		out.Kind, out.URL = domain.KindLink, props.URL
	case "video":
		r.report.AddSource(domain.ReportEmbedLeftOut, s.Type)
		return nil, nil
	case "arrow":
		return []domain.Element{r.tldrawArrow(t, s, out, at, size.text, size.line, sized)}, nil
	case "group":
		return nil, nil
	default:
		r.report.AddSource(domain.ReportUnknownElementLeftOut, s.Type)
		return nil, nil
	}
	if out.Kind == domain.KindShape || out.Kind == domain.KindFrame {
		r.tldrawDash(&out, props.Dash)
		if sized && out.Kind == domain.KindShape {
			out.StrokeWidth = size.line
		}
	}
	// tldraw turns a shape about its top left, the board about its middle.
	sin, cos := math.Sincos(at.turn)
	middleX, middleY := at.x+width/2*cos-height/2*sin, at.y+width/2*sin+height/2*cos
	out.X, out.Y, out.Width, out.Height = middleX-width/2, middleY-height/2, width, height
	r.turn(&out, at.turn*180/math.Pi)
	return []domain.Element{out}, nil
}

// tldrawText gives an object its words and their size.
func (r *reading) tldrawText(out *domain.Element, props tldrawProps, size int, sized bool) {
	words := props.Text
	if props.rich != (richText{}) {
		words = props.rich.words
		if props.rich.rich {
			r.report.Add(domain.ReportRichTextPlain, out.ID)
		}
	}
	before := r.report.Count(domain.ReportTextShortened)
	if props.rich == (richText{}) {
		words = escapedText(words)
	}
	out.Text = r.words(words, out.ID)
	if props.rich.cut && r.report.Count(domain.ReportTextShortened) == before {
		r.report.Add(domain.ReportTextShortened, out.ID)
	}
	if sized {
		out.TextSize = size
	}
}

// tldrawDash reads a line's dash; a hand-drawn one is drawn solid and counted.
func (r *reading) tldrawDash(out *domain.Element, dash string) {
	switch dash {
	case "draw":
		r.report.Add(domain.ReportHandDrawnDropped, out.ID)
	case "dashed":
		out.StrokeStyle = domain.StrokeDashed
	case "dotted":
		out.StrokeStyle = domain.StrokeDotted
	}
}

// tldrawStroke makes a drawing, a highlighter's line or a line freehand strokes, its points turned
// with the shape; a drawing whose points are written in an encoding this reader does not read is
// left out.
func (r *reading) tldrawStroke(s tldrawRecord, out domain.Element, at spot, line domain.StrokeWidth, sized bool) []domain.Element {
	props := s.Props
	if props.unreadable || len(props.Points) == 0 {
		r.report.AddSource(domain.ReportUnknownElementLeftOut, s.Type)
		return nil
	}
	if s.Type == "line" {
		r.report.Add(domain.ReportLineAsStroke, out.ID)
	}
	sin, cos := math.Sincos(at.turn)
	points := make([]domain.Point, len(props.Points))
	for i, p := range props.Points {
		x, y := coordinate(p.X), coordinate(p.Y)
		points[i] = domain.Point{X: at.x + x*cos - y*sin, Y: at.y + x*sin + y*cos}
	}
	out.Pen = domain.PenPen
	if s.Type == "highlight" {
		out.Pen = domain.PenHighlighter
	}
	out.Colour = r.named(tldrawColours, props.Color, false, out.ID).token
	// A marker has no line style: a dash on a highlight is not read.
	if out.Pen != domain.PenHighlighter {
		r.tldrawDash(&out, props.Dash)
	}
	if sized {
		out.StrokeWidth = line
	}
	return r.strokes(points, out)
}

// tldrawArrow makes an arrow a connector: an end bound to a shape is attached to it, a free one
// stands at its point.
func (r *reading) tldrawArrow(t *tldrawBoard, s tldrawRecord, out domain.Element, at spot, size int, line domain.StrokeWidth, sized bool) domain.Element {
	props := s.Props
	sin, cos := math.Sincos(at.turn)
	point := func(end tldrawEnd) (float64, float64) {
		x, y := coordinate(end.X), coordinate(end.Y)
		return at.x + x*cos - y*sin, at.y + x*sin + y*cos
	}
	startX, startY := point(props.Start)
	endX, endY := point(props.End)
	out.Kind, out.X, out.Y, out.Width, out.Height = domain.KindConnector, startX, startY, endX-startX, endY-startY
	ends := t.bound[s.ID]
	if ends[0] == "" {
		ends[0] = props.Start.BoundShapeID
	}
	if ends[1] == "" {
		ends[1] = props.End.BoundShapeID
	}
	out.From, out.To = t.idOf[ends[0]], t.idOf[ends[1]]
	switch {
	case props.Kind == "elbow":
		out.Route = domain.RouteElbow
	case props.Bend != 0:
		out.Route = domain.RouteCurved
	default:
		out.Route = domain.RouteStraight
	}
	for _, head := range []struct {
		name string
		into *domain.Head
	}{{props.ArrowheadStart, &out.Start}, {props.ArrowheadEnd, &out.End}} {
		if known, ok := tldrawHeads[head.name]; ok {
			*head.into = known
		} else if replaced, ok := tldrawReplacedHeads[head.name]; ok {
			*head.into = replaced
			r.report.AddSource(domain.ReportHeadReplaced, head.name)
		} else {
			*head.into = domain.HeadArrow
			r.report.AddSource(domain.ReportHeadReplaced, head.name)
		}
	}
	if props.ArrowheadEnd == "" {
		out.End = domain.HeadArrow
	}
	out.Colour = r.named(tldrawColours, props.Color, false, out.ID).token
	r.tldrawText(&out, props, size, sized)
	r.tldrawDash(&out, props.Dash)
	if sized {
		out.StrokeWidth = line
	}
	return out
}

// tldrawPicture answers the ref of an image's asset, its `src` a data address read once; empty for
// one it cannot carry, which is reported.
func (r *reading) tldrawPicture(t *tldrawBoard, assetID string) (string, error) {
	address, ok := t.assets[assetID]
	if !ok || address == "" {
		r.report.Add(domain.ReportPictureUnreadable)
		return "", nil
	}
	if !strings.HasPrefix(strings.ToLower(address), "data:") {
		r.report.Add(domain.ReportRemotePictureLeftOut)
		return "", nil
	}
	ref, seen := t.pictures.refs[assetID]
	if !seen {
		// A picture past the bound is counted and not decoded; the file is refused.
		if t.pictures.found++; t.pictures.found > domain.MaxFiles {
			t.pictures.refs[assetID] = ""
			return "", nil
		}
		picture, ok, err := dataPicture(address, r.source.MaxFileBytes, t.pictures.all)
		if err != nil {
			return "", err
		}
		ref = unreadable
		if ok {
			ref = r.carry(picture)
		}
		t.pictures.refs[assetID] = ref
	}
	if ref == unreadable {
		r.report.Add(domain.ReportPictureUnreadable)
		return "", nil
	}
	return ref, nil
}
