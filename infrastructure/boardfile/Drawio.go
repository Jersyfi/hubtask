// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/xml"
	"strconv"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// drawioCell is a cell of a draw.io diagram, with only what is read of it.
type drawioCell struct {
	id, parent, source, target, value, style string
	vertex, edge, relative, hasFrom, hasTo   bool
	x, y, width, height                      float64
	from, to                                 domain.Point
	bends                                    int
}

// drawioPage is one diagram of a file: its name, its cells, and its model's text where it is
// compressed. A page past the board's bound is counted and passed over: nothing of it is kept.
type drawioPage struct {
	name             string
	cells            []drawioCell
	compressed       []byte
	inline, passedBy bool
}

// drawioDocument is what the cells of a file come to as they are read: the pages, how many cells
// make an object (found), how many are kept, and how many diagrams the file holds.
type drawioDocument struct {
	pages                 []*drawioPage
	found, kept, diagrams int
	passedBy              drawioPage
	scratch               drawioCell
}

// objects is how many objects the file makes: its cells' and, where it holds more than one
// diagram, a frame for each.
func (d *drawioDocument) objects() int {
	if d.diagrams > 1 {
		return d.found + d.diagrams
	}
	return d.found
}

// drawio reads a draw.io file (§6.4.4): each diagram's cells, a compressed diagram inflated within
// §6.5's bounds, several diagrams as frames side by side.
func (r *reading) drawio(data []byte) error {
	var document drawioDocument
	budget := newXMLBudget()
	if err := r.drawioCells(data, &document, nil, budget); err != nil {
		return err
	}
	if document.objects() > domain.MaxElements {
		return tooMany(document.objects())
	}
	all := newBudget(domain.MaxDrawingsYield)
	for _, page := range document.pages {
		if page.inline || len(bytes.TrimSpace(page.compressed)) == 0 {
			continue
		}
		model, err := inflateDiagram(page.compressed, all)
		if err != nil {
			return err
		}
		page.compressed = nil
		if err := r.drawioCells(model, &document, page, budget); err != nil {
			return err
		}
	}
	if document.objects() > domain.MaxElements || document.kept > 2*domain.MaxElements {
		return tooMany(max(document.objects(), document.kept))
	}
	pictures := &drawioPictures{refs: map[string]string{}, all: newBudget(domain.MaxArchiveYield)}
	var pages []page
	for _, p := range document.pages {
		elements, err := r.drawioObjects(p, pictures)
		if err != nil {
			return err
		}
		pages = append(pages, page{name: p.name, elements: elements})
	}
	if pictures.found > domain.MaxFiles {
		return domain.ConvertTooManyFiles(pictures.found, domain.MaxFiles)
	}
	var elements []domain.Element
	switch len(pages) {
	case 0:
		return domain.ConvertMalformed(domain.FormatDrawio)
	case 1:
		elements, r.title = pages[0].elements, firstLine(pages[0].name)
	default:
		elements = r.sideBySide(pages)
	}
	r.elements = framesFirst(attachedOnly(elements))
	return nil
}

// inflateDiagram reads a diagram's model written as text: base64, inflated (raw DEFLATE), then
// percent-decoded; each within MaxDocumentYield and all of a file's within its budget.
func inflateDiagram(text []byte, all *budget) ([]byte, error) {
	text = bytes.TrimSpace(text)
	raw := make([]byte, base64.StdEncoding.DecodedLen(len(text)))
	n, err := base64.StdEncoding.Decode(raw, text)
	if err != nil {
		return nil, domain.ConvertMalformed(domain.FormatDrawio)
	}
	model, err := readUpTo(flate.NewReader(bytes.NewReader(raw[:n])), min(domain.MaxDocumentYield, all.left))
	if err != nil {
		if !tooLarge(err) {
			return nil, domain.ConvertMalformed(domain.FormatDrawio)
		}
		if domain.MaxDocumentYield <= all.left {
			return nil, err
		}
		return nil, domain.ConvertTooLarge(all.bound)
	}
	if err := all.take(int64(len(model))); err != nil {
		return nil, err
	}
	model, ok := percentDecoded(model)
	if !ok {
		return nil, domain.ConvertMalformed(domain.FormatDrawio)
	}
	return model, nil
}

// percentDecoded decodes %XX escapes in place, as decodeURIComponent reads them; false for an
// escape that is none.
func percentDecoded(text []byte) ([]byte, bool) {
	out := text[:0]
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			out = append(out, text[i])
			continue
		}
		if i+2 >= len(text) {
			return nil, false
		}
		value, err := strconv.ParseUint(string(text[i+1:i+3]), 16, 8)
		if err != nil {
			return nil, false
		}
		out = append(out, byte(value))
		i += 2
	}
	return out, true
}

// drawioCells reads a document's cells into its pages: a file whose root is `mxfile` holds a page
// per `diagram`, one whose root is `mxGraphModel` is one page, into where it is a compressed
// diagram's model; every document of a file takes its parts from one budget. A cell is kept while the document holds no more than a board's objects twice
// over (an object and its label); what an object wrapping a cell carries besides its label is
// counted left out as it is read.
func (r *reading) drawioCells(data []byte, document *drawioDocument, into *drawioPage, budget *xmlBudget) error {
	var names []string
	var cell *drawioCell
	var object struct{ id, label string }
	page, cellDepth, objectDepth, points := into, -1, -1, false
	return walkXMLWithin(r.ctx, data, domain.FormatDrawio, budget, func(token xml.Token, depth int) error {
		switch t := token.(type) {
		case xml.StartElement:
			name, parent := t.Name.Local, ""
			names = append(names[:depth], name)
			if depth > 0 {
				parent = names[depth-1]
			}
			switch {
			case depth == 0 && name == "mxGraphModel":
				if page == nil {
					page = &drawioPage{}
					document.pages = append(document.pages, page)
				}
				page.inline = true
			case depth == 0 && (name != "mxfile" || into != nil):
				return domain.ConvertMalformed(domain.FormatDrawio)
			case depth == 1 && name == "diagram":
				if document.diagrams++; document.diagrams > domain.MaxElements {
					document.passedBy = drawioPage{passedBy: true}
					page = &document.passedBy
					break
				}
				page = &drawioPage{name: attrOf(t.Attr, "name")}
				document.pages = append(document.pages, page)
			case depth == 2 && name == "mxGraphModel" && parent == "diagram":
				page.inline = true
			case page == nil:
			case parent == "root" && (name == "object" || name == "UserObject"):
				object.id, object.label, objectDepth = attrOf(t.Attr, "id"), attrOf(t.Attr, "label"), depth
				for _, a := range t.Attr {
					if a.Name.Local != "id" && a.Name.Local != "label" && a.Name.Local != "placeholders" {
						r.report.AddSource(domain.ReportDataLeftOut, a.Name.Local)
					}
				}
			case name == "mxCell" && (parent == "root" || (objectDepth == depth-1 && (parent == "object" || parent == "UserObject"))):
				document.scratch = drawioCell{
					id: attrOf(t.Attr, "id"), parent: attrOf(t.Attr, "parent"), source: attrOf(t.Attr, "source"),
					target: attrOf(t.Attr, "target"), value: attrOf(t.Attr, "value"), style: attrOf(t.Attr, "style"),
					vertex: attrOf(t.Attr, "vertex") == "1", edge: attrOf(t.Attr, "edge") == "1",
				}
				cell, cellDepth = &document.scratch, depth
				if parent != "root" {
					cell.id, cell.value = object.id, object.label
				}
			case cell == nil:
			case name == "mxGeometry" && depth == cellDepth+1 && (attrOf(t.Attr, "as") == "" || attrOf(t.Attr, "as") == "geometry"):
				cell.x, cell.y = number(t.Attr, "x"), number(t.Attr, "y")
				cell.width, cell.height = number(t.Attr, "width"), number(t.Attr, "height")
				cell.relative = attrOf(t.Attr, "relative") == "1"
			case name == "mxPoint" && parent == "mxGeometry" && depth == cellDepth+2:
				at := domain.Point{X: number(t.Attr, "x"), Y: number(t.Attr, "y")}
				switch attrOf(t.Attr, "as") {
				case "sourcePoint":
					cell.from, cell.hasFrom = at, true
				case "targetPoint":
					cell.to, cell.hasTo = at, true
				}
			case name == "Array" && depth == cellDepth+2:
				points = attrOf(t.Attr, "as") == "points"
			case name == "mxPoint" && parent == "Array" && depth == cellDepth+3 && points:
				cell.bends++
			}
		case xml.EndElement:
			switch {
			case cell != nil && depth == cellDepth:
				if cell.vertex || cell.edge {
					if styleOf(cell.style).bare != "group" && !strings.Contains(cell.style, "edgeLabel") {
						document.found++
					}
				}
				if document.kept++; document.kept <= 2*domain.MaxElements && !page.passedBy {
					page.cells = append(page.cells, *cell)
				}
				cell, cellDepth = nil, -1
			case depth == objectDepth:
				objectDepth = -1
			}
		case xml.CharData:
			if page != nil && !page.inline && !page.passedBy && depth == 2 && names[1] == "diagram" {
				page.compressed = append(page.compressed, t...)
			}
		}
		return nil
	})
}

// number reads an attribute's number; one that is none, or not finite, is 0.
func number(attributes []xml.Attr, local string) float64 {
	value, err := strconv.ParseFloat(attrOf(attributes, local), 64)
	if err != nil {
		return 0
	}
	return coordinate(value)
}

// drawioStyle is what the reader takes of a cell's style: its first bare token, which names the
// style of the shape, and the value of each `key=value` it reads, the last where a key is given
// again. Every other member is passed over, so that a style costs nothing beyond its own text
// however many keys it names.
type drawioStyle struct {
	bare, shape, html, opacity, image, container, rotation string
	fillColor, strokeColor, fontColor, fontSize, align     string
	strokeWidth, dashed, dashPattern, rounded, arcSize     string
	edgeStyle, elbow, curved, startArrow, endArrow         string
	hasStartArrow, hasEndArrow                             bool
}

func styleOf(style string) drawioStyle {
	var out drawioStyle
	for part := range strings.SplitSeq(style, ";") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			if out.bare == "" && part != "" {
				out.bare = part
			}
			continue
		}
		if place := out.member(key); place != nil {
			*place = value
		}
	}
	return out
}

// member answers the place of a key the reader reads; nil for any other.
func (s *drawioStyle) member(key string) *string {
	switch key {
	case "shape":
		return &s.shape
	case "html":
		return &s.html
	case "opacity":
		return &s.opacity
	case "image":
		return &s.image
	case "container":
		return &s.container
	case "rotation":
		return &s.rotation
	case "fillColor":
		return &s.fillColor
	case "strokeColor":
		return &s.strokeColor
	case "fontColor":
		return &s.fontColor
	case "fontSize":
		return &s.fontSize
	case "align":
		return &s.align
	case "strokeWidth":
		return &s.strokeWidth
	case "dashed":
		return &s.dashed
	case "dashPattern":
		return &s.dashPattern
	case "rounded":
		return &s.rounded
	case "arcSize":
		return &s.arcSize
	case "edgeStyle":
		return &s.edgeStyle
	case "elbow":
		return &s.elbow
	case "curved":
		return &s.curved
	case "startArrow":
		s.hasStartArrow = true
		return &s.startArrow
	case "endArrow":
		s.hasEndArrow = true
		return &s.endArrow
	}
	return nil
}

func (s drawioStyle) is(name string) bool { return s.bare == name || s.shape == name }

// drawioPictures are the pictures of a file's image cells: each address decoded once, within the
// bounds of all of them; found counts the distinct pictures, as a board counts its files.
type drawioPictures struct {
	refs  map[string]string
	all   *budget
	found int
}

// The cells' roles on a page.
const (
	roleObject = iota
	roleGroup
	roleLabel
)

// drawioObjects makes a page's objects in its cells' order: each cell's geometry made absolute
// through the vertices that hold it, a group's cells sharing its group, an edge's label its words.
func (r *reading) drawioObjects(p *drawioPage, pictures *drawioPictures) ([]domain.Element, error) {
	cells := p.cells
	at := make(map[string]int, len(cells))
	for i, c := range cells {
		if _, seen := at[c.id]; !seen {
			at[c.id] = i
		}
	}
	parentOf := func(i int) int {
		if p, ok := at[cells[i].parent]; ok && p != i && cells[p].vertex {
			return p
		}
		return -1
	}
	styles := make([]drawioStyle, len(cells))
	roles := make([]int, len(cells))
	layers := 0
	for i, c := range cells {
		styles[i] = styleOf(c.style)
		switch {
		case !c.vertex && !c.edge && c.parent != "":
			layers++
		case c.vertex && parentIsEdge(cells, at, c.parent):
			roles[i] = roleLabel
		case c.vertex && styles[i].bare == "group":
			roles[i] = roleGroup
		}
	}
	if layers > 1 {
		r.report.Add(domain.ReportLayerFlattened)
	}
	// Where each cell stands, its group and how many groups hold it, each found once through the
	// vertices that hold it; a cell met again while its holders are read holds itself.
	x, y := make([]float64, len(cells)), make([]float64, len(cells))
	outer, nested, state := make([]int, len(cells)), make([]int, len(cells)), make([]uint8, len(cells))
	var place func(i int)
	place = func(i int) {
		if state[i] != 0 {
			return
		}
		state[i] = 1
		holder, ox, oy, group, depth := parentOf(i), 0.0, 0.0, -1, 0
		if holder >= 0 && state[holder] != 1 {
			place(holder)
			ox, oy, group, depth = x[holder], y[holder], outer[holder], nested[holder]
			if roles[holder] == roleGroup {
				if group < 0 {
					group = holder
				}
				depth++
			}
		}
		x[i], y[i], outer[i], nested[i] = ox, oy, group, depth
		if cells[i].vertex {
			x[i], y[i] = ox+cells[i].x, oy+cells[i].y
		}
		state[i] = 2
	}
	ids := make([]string, len(cells))
	idOf := map[string]string{}
	for i, c := range cells {
		place(i)
		if (c.vertex || c.edge) && roles[i] == roleObject {
			ids[i] = r.ids.take(c.id)
			if _, seen := idOf[c.id]; !seen {
				idOf[c.id] = ids[i]
			}
		}
	}
	labels := map[int][]string{}
	for i, c := range cells {
		if roles[i] == roleLabel {
			labels[at[c.parent]] = append(labels[at[c.parent]], r.drawioWords(c.value, styles[i], ""))
		}
	}
	groups := newGroups()
	var out []domain.Element
	for i, c := range cells {
		if i%tick == 0 {
			if err := r.ctx.Err(); err != nil {
				return nil, err
			}
		}
		if ids[i] == "" {
			continue
		}
		var e domain.Element
		if c.edge {
			e = r.drawioEdge(cells, i, ids[i], styles[i], at, idOf, x, y, labels[i])
		} else {
			made, ok, err := r.drawioVertex(c, styles[i], ids[i], x[i], y[i], pictures)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			e = made
			if outer[i] >= 0 {
				e.Group = groups.of(cells[outer[i]].id)
			}
			if nested[i] > 1 {
				r.report.Add(domain.ReportGroupFlattened, e.ID)
			}
		}
		if opacity, err := strconv.ParseFloat(styles[i].opacity, 64); err == nil && opacity < 100 {
			r.report.Add(domain.ReportOpacityDropped, e.ID)
		}
		out = append(out, e)
	}
	return out, nil
}

func parentIsEdge(cells []drawioCell, at map[string]int, parent string) bool {
	p, ok := at[parent]
	return ok && cells[p].edge
}

// drawioWords are a cell's value as a board's words: HTML where its style says so.
func (r *reading) drawioWords(value string, style drawioStyle, id string) string {
	if style.html != "1" || !strings.ContainsAny(value, "<&") {
		return r.plainWords(value, id)
	}
	words, rich, cut := htmlWords(strings.NewReader(value))
	if rich {
		r.report.Add(domain.ReportRichTextPlain, id)
	}
	before := r.report.Count(domain.ReportTextShortened)
	words = r.words(words, id)
	if cut && r.report.Count(domain.ReportTextShortened) == before {
		r.report.Add(domain.ReportTextShortened, id)
	}
	return words
}

// drawioOutlines are the shapes draw.io names by `shape=` that the board draws.
var drawioOutlines = map[string]domain.Shape{
	"parallelogram": domain.ShapeParallelogram, "hexagon": domain.ShapeHexagon, "cylinder": domain.ShapeCylinder,
	"cylinder3": domain.ShapeCylinder, "document": domain.ShapeDocument, "process": domain.ShapeSubprocess,
	"trapezoid": domain.ShapeTrapezoid, "cloud": domain.ShapeCloud, "singleArrow": domain.ShapeArrowRight,
	"callout": domain.ShapeSpeechBubble, "cross": domain.ShapeCross, "mxgraph.basic.star": domain.ShapeStar,
	"mxgraph.flowchart.terminator": domain.ShapePill,
}

// drawioVertex makes a vertex's object; false for a picture it cannot carry, which is reported.
func (r *reading) drawioVertex(c drawioCell, style drawioStyle, id string, x, y float64, pictures *drawioPictures) (domain.Element, bool, error) {
	out := domain.Element{ID: id, X: x, Y: y, Width: max(0, c.width), Height: max(0, c.height)}
	switch {
	case style.is("text"):
		out.Kind, out.Colour = domain.KindText, r.drawioColour(style.fontColor, false, id).token
	case style.is("swimlane") || style.container == "1":
		out.Kind, out.Colour = domain.KindFrame, r.drawioColour(style.fillColor, true, id).token
		r.report.Add(domain.ReportContainerAsFrame, id)
	case style.is("image"):
		ref, err := r.drawioPicture(style.image, pictures)
		if err != nil || ref == "" {
			return domain.Element{}, false, err
		}
		out.Kind, out.Media = domain.KindImage, shared.ID(ref)
	default:
		out.Kind, out.Shape = domain.KindShape, r.drawioOutline(style, id)
		if fill := r.drawioColour(style.fillColor, true, id); fill.none {
			out.Fill = domain.FillNone
		} else {
			out.Colour = fill.token
		}
		out.StrokeColour = r.drawioColour(style.strokeColor, false, id).token
	}
	if out.Kind != domain.KindImage {
		out.Text = r.drawioWords(c.value, style, id)
		if size, err := strconv.ParseFloat(style.fontSize, 64); err == nil {
			out.TextSize = r.textSize(size, id)
		}
	}
	if out.Kind == domain.KindShape || out.Kind == domain.KindText {
		out.TextAlign = aligns[style.align]
	}
	if out.Kind == domain.KindShape || out.Kind == domain.KindFrame {
		r.drawioLine(&out, style)
	}
	if rotation, err := strconv.ParseFloat(style.rotation, 64); err == nil {
		r.turn(&out, rotation)
	}
	return out, true, nil
}

// drawioOutline is the outline a vertex's style names; one the board lacks is a rectangle, counted
// with its name (outline_replaced).
func (r *reading) drawioOutline(style drawioStyle, id string) domain.Shape {
	shape := style.shape
	switch {
	case style.is("ellipse"):
		return domain.ShapeEllipse
	case style.is("rhombus"):
		return domain.ShapeDiamond
	case style.is("triangle"):
		return domain.ShapeTriangle
	case drawioOutlines[shape] != "":
		return drawioOutlines[shape]
	case shape != "" && shape != "rectangle" && shape != "rect":
		r.report.AddSource(domain.ReportOutlineReplaced, shape)
		return domain.ShapeRectangle
	case style.rounded == "1" && style.arcSize == "50":
		return domain.ShapePill
	case style.rounded == "1":
		return domain.ShapeRounded
	}
	return domain.ShapeRectangle
}

// drawioColour reads a colour of a style; `default` and `inherit` are the kind's own.
func (r *reading) drawioColour(value string, fill bool, id string) colour {
	if value == "default" || value == "inherit" {
		return colour{}
	}
	return r.paint(value, fill, id)
}

// drawioLine reads a line's width, dashes and dots.
func (r *reading) drawioLine(out *domain.Element, style drawioStyle) {
	if width, err := strconv.ParseFloat(style.strokeWidth, 64); err == nil && width > 0 {
		out.StrokeWidth = r.lineWidth(width, 3, false, out.ID)
	}
	if style.dashed == "1" {
		out.StrokeStyle = domain.StrokeDashed
		if pattern := strings.TrimSpace(style.dashPattern); pattern == "1 1" || pattern == "1 2" {
			out.StrokeStyle = domain.StrokeDotted
		}
	}
}

// drawioPicture answers the ref of an image cell's picture, decoding each address once; empty for
// one it cannot carry, which is reported. A style writes a data address without `;base64`, since
// `;` parts its members; its payload is base64 all the same.
func (r *reading) drawioPicture(address string, pictures *drawioPictures) (string, error) {
	lower := strings.ToLower(address)
	if !strings.HasPrefix(lower, "data:") {
		r.report.Add(domain.ReportRemotePictureLeftOut)
		return "", nil
	}
	ref, seen := pictures.refs[address]
	if !seen {
		// A picture past the bound is counted and not decoded; the file is refused.
		if pictures.found++; pictures.found > domain.MaxFiles {
			pictures.refs[address] = ""
			return "", nil
		}
		head, payload, _ := strings.Cut(address, ",")
		if !strings.HasSuffix(strings.ToLower(head), ";base64") {
			head += ";base64"
		}
		picture, ok, err := dataPicture(head+","+payload, r.source.MaxFileBytes, pictures.all)
		if err != nil {
			return "", err
		}
		ref = unreadable
		if ok {
			ref = r.carry(picture)
		}
		pictures.refs[address] = ref
	}
	if ref == unreadable {
		r.report.Add(domain.ReportPictureUnreadable)
		return "", nil
	}
	return ref, nil
}

// drawioHeads are draw.io's arrows as the board's heads.
var drawioHeads = map[string]domain.Head{
	"none": domain.HeadNone, "classic": domain.HeadArrow, "classicThin": domain.HeadArrow, "open": domain.HeadArrow,
	"openThin": domain.HeadArrow, "block": domain.HeadTriangle, "blockThin": domain.HeadTriangle, "oval": domain.HeadCircle,
	"diamond": domain.HeadDiamond, "diamondThin": domain.HeadDiamond, "dash": domain.HeadBar, "box": domain.HeadBar,
}

// drawioEdge makes an edge a connector: attached where its source or target is an object, its free
// ends at its points, else at the middle of the cell it names.
func (r *reading) drawioEdge(cells []drawioCell, i int, id string, style drawioStyle, at map[string]int, idOf map[string]string,
	x, y []float64, labels []string) domain.Element {
	c := cells[i]
	end := func(name string, point domain.Point, has bool) (domain.Point, string) {
		attached := idOf[name]
		if has {
			return domain.Point{X: x[i] + point.X, Y: y[i] + point.Y}, attached
		}
		if k, ok := at[name]; ok && name != "" {
			return domain.Point{X: x[k] + cells[k].width/2, Y: y[k] + cells[k].height/2}, attached
		}
		return domain.Point{X: x[i], Y: y[i]}, attached
	}
	start, from := end(c.source, c.from, c.hasFrom)
	finish, to := end(c.target, c.to, c.hasTo)
	out := domain.Element{
		ID: id, Kind: domain.KindConnector, X: start.X, Y: start.Y, Width: finish.X - start.X, Height: finish.Y - start.Y,
		From: from, To: to, Colour: r.drawioColour(style.strokeColor, false, id).token,
	}
	edgeStyle := style.edgeStyle
	switch {
	case strings.Contains(strings.ToLower(edgeStyle), "elbow") || edgeStyle == "orthogonalEdgeStyle" || style.elbow != "":
		out.Route = domain.RouteElbow
	case style.curved == "1":
		out.Route = domain.RouteCurved
	default:
		out.Route = domain.RouteStraight
	}
	if c.bends > 0 {
		r.report.Add(domain.ReportRoutePointsDropped, id)
	}
	for _, head := range []struct {
		value  string
		set    bool
		absent domain.Head
		into   *domain.Head
	}{{style.startArrow, style.hasStartArrow, domain.HeadNone, &out.Start}, {style.endArrow, style.hasEndArrow, domain.HeadArrow, &out.End}} {
		value := head.value
		switch known, ok := drawioHeads[value]; {
		case !head.set || value == "":
			*head.into = head.absent
		case ok:
			*head.into = known
		default:
			*head.into = domain.HeadArrow
			r.report.AddSource(domain.ReportHeadReplaced, value)
		}
	}
	words := []string{r.drawioWords(c.value, style, id)}
	out.Text = r.words(strings.TrimSpace(strings.Join(append(words, labels...), "\n")), id)
	if size, err := strconv.ParseFloat(style.fontSize, 64); err == nil {
		out.TextSize = r.textSize(size, id)
	}
	r.drawioLine(&out, style)
	return out
}
