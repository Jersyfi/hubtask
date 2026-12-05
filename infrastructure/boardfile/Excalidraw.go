// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"math"
	"slices"
	"strconv"
	"strings"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// excalidrawDocument is an Excalidraw file or its clipboard: its kind, the elements kept, and the
// pictures they may draw by their file's id.
type excalidrawDocument struct {
	Type     string
	elements []excalidrawElement
	// found counts the elements that make objects, seen those that make objects or labels.
	found, seen int
	files       map[string]string
	fileCount   int
	scratch     excalidrawElement
	// report counts what the elements read hold that makes nothing.
	report domain.Report
}

// excalidrawElement is an element as Excalidraw writes it, with only what is read of it.
type excalidrawElement struct {
	ID, Type, Index                                      string
	X, Y, Width, Height, Angle                           float64
	StrokeColor, BackgroundColor, FillStyle, StrokeStyle string
	StrokeWidth, Roughness, Opacity                      float64
	hasOpacity, rounded, font, pressures, cropped        bool
	group                                                string
	groups                                               int
	Link                                                 string
	Locked, IsDeleted, Elbowed, Polygon                  bool
	Text, OriginalText, TextAlign, ContainerID           string
	FontSize                                             float64
	Points                                               []domain.Point
	StartBinding, EndBinding                             string
	StartArrowhead, EndArrowhead                         string
	FileID, Name                                         string
}

// excalidrawKinds are the element types that make an object or a label.
var excalidrawKinds = []string{"rectangle", "ellipse", "diamond", "stickynote", "text", "arrow", "line", "freedraw",
	"image", "frame", "magicframe", "embeddable", "iframe"}

var excalidrawMembers = []member[excalidrawDocument]{
	scalarMember("type", func(d *excalidrawDocument) *string { return &d.Type }),
	{name: "elements", read: func(j *jsonStream, d *excalidrawDocument) error {
		_, err := j.list(func() error { return d.element(j) })
		return err
	}},
	{name: "files", read: func(j *jsonStream, d *excalidrawDocument) error {
		_, err := j.entries(func(name string) error {
			if _, seen := d.files[name]; seen || d.fileCount >= domain.MaxFiles {
				if !seen {
					d.fileCount++
				}
				_, err := j.scan()
				return err
			}
			d.fileCount++
			var address string
			_, err := object(j, &address, excalidrawFileMembers)
			d.files[name] = address
			return err
		})
		return err
	}},
}

var excalidrawFileMembers = []member[string]{scalarMember("dataURL", func(s *string) *string { return s })}

var excalidrawBindingMembers = []member[string]{scalarMember("elementId", func(s *string) *string { return s })}

// element reads one element into the scratch element and keeps it unless it is deleted: at most
// two for each object a board holds, an object and its label, so that a file of many small
// elements holds no more than a board's. A type that makes nothing is counted at once.
func (d *excalidrawDocument) element(j *jsonStream) error {
	d.scratch = excalidrawElement{Points: d.scratch.Points[:0]}
	if _, err := object(j, &d.scratch, excalidrawElementMembers); err != nil {
		return err
	}
	e := d.scratch
	if e.IsDeleted {
		return nil
	}
	if !slices.Contains(excalidrawKinds, e.Type) {
		d.report.AddSource(domain.ReportUnknownElementLeftOut, e.Type)
		return nil
	}
	if d.seen++; e.Type != "text" || e.ContainerID == "" {
		d.found++
	}
	if d.seen > 2*domain.MaxElements {
		return nil
	}
	e.Points = slices.Clone(e.Points)
	d.elements = append(d.elements, e)
	return nil
}

var excalidrawElementMembers = []member[excalidrawElement]{
	scalarMember("id", func(e *excalidrawElement) *string { return &e.ID }),
	scalarMember("type", func(e *excalidrawElement) *string { return &e.Type }),
	scalarMember("index", func(e *excalidrawElement) *string { return &e.Index }),
	scalarMember("x", func(e *excalidrawElement) *float64 { return &e.X }),
	scalarMember("y", func(e *excalidrawElement) *float64 { return &e.Y }),
	scalarMember("width", func(e *excalidrawElement) *float64 { return &e.Width }),
	scalarMember("height", func(e *excalidrawElement) *float64 { return &e.Height }),
	scalarMember("angle", func(e *excalidrawElement) *float64 { return &e.Angle }),
	scalarMember("strokeColor", func(e *excalidrawElement) *string { return &e.StrokeColor }),
	scalarMember("backgroundColor", func(e *excalidrawElement) *string { return &e.BackgroundColor }),
	scalarMember("fillStyle", func(e *excalidrawElement) *string { return &e.FillStyle }),
	scalarMember("strokeStyle", func(e *excalidrawElement) *string { return &e.StrokeStyle }),
	scalarMember("strokeWidth", func(e *excalidrawElement) *float64 { return &e.StrokeWidth }),
	scalarMember("roughness", func(e *excalidrawElement) *float64 { return &e.Roughness }),
	{name: "opacity", read: func(j *jsonStream, e *excalidrawElement) error {
		e.hasOpacity = true
		return j.scalar(&e.Opacity)
	}},
	{name: "roundness", read: func(j *jsonStream, e *excalidrawElement) error {
		value, err := j.scan()
		e.rounded = !value.null
		return err
	}},
	{name: "groupIds", read: func(j *jsonStream, e *excalidrawElement) error {
		_, err := j.list(func() error {
			e.groups++
			return j.scalar(&e.group)
		})
		return err
	}},
	scalarMember("link", func(e *excalidrawElement) *string { return &e.Link }),
	scalarMember("locked", func(e *excalidrawElement) *bool { return &e.Locked }),
	scalarMember("isDeleted", func(e *excalidrawElement) *bool { return &e.IsDeleted }),
	scalarMember("text", func(e *excalidrawElement) *string { return &e.Text }),
	scalarMember("originalText", func(e *excalidrawElement) *string { return &e.OriginalText }),
	scalarMember("fontSize", func(e *excalidrawElement) *float64 { return &e.FontSize }),
	{name: "fontFamily", read: func(j *jsonStream, e *excalidrawElement) error {
		value, err := j.scan()
		e.font = !value.null
		return err
	}},
	scalarMember("textAlign", func(e *excalidrawElement) *string { return &e.TextAlign }),
	scalarMember("containerId", func(e *excalidrawElement) *string { return &e.ContainerID }),
	{name: "points", read: func(j *jsonStream, e *excalidrawElement) error { return pairs(j, &e.Points) }},
	{name: "pressures", read: func(j *jsonStream, e *excalidrawElement) error {
		var n int
		err := j.counted(&n)
		e.pressures = n > 0
		return err
	}},
	{name: "startBinding", read: func(j *jsonStream, e *excalidrawElement) error {
		_, err := object(j, &e.StartBinding, excalidrawBindingMembers)
		return err
	}},
	{name: "endBinding", read: func(j *jsonStream, e *excalidrawElement) error {
		_, err := object(j, &e.EndBinding, excalidrawBindingMembers)
		return err
	}},
	scalarMember("startArrowhead", func(e *excalidrawElement) *string { return &e.StartArrowhead }),
	scalarMember("endArrowhead", func(e *excalidrawElement) *string { return &e.EndArrowhead }),
	scalarMember("elbowed", func(e *excalidrawElement) *bool { return &e.Elbowed }),
	scalarMember("polygon", func(e *excalidrawElement) *bool { return &e.Polygon }),
	scalarMember("fileId", func(e *excalidrawElement) *string { return &e.FileID }),
	{name: "crop", read: func(j *jsonStream, e *excalidrawElement) error {
		value, err := j.scan()
		e.cropped = !value.null
		return err
	}},
	scalarMember("name", func(e *excalidrawElement) *string { return &e.Name }),
}

// excalidrawHeads are Excalidraw's arrowheads as the board's heads; null is none.
var excalidrawHeads = map[string]domain.Head{
	"": domain.HeadNone, "arrow": domain.HeadArrow, "triangle": domain.HeadTriangle, "triangle_outline": domain.HeadTriangle,
	"circle": domain.HeadCircle, "circle_outline": domain.HeadCircle, "dot": domain.HeadCircle,
	"diamond": domain.HeadDiamond, "diamond_outline": domain.HeadDiamond, "bar": domain.HeadBar,
}

var excalidrawShapes = map[string]domain.Shape{"ellipse": domain.ShapeEllipse, "diamond": domain.ShapeDiamond}

var aligns = map[string]domain.Align{"left": domain.AlignLeft, "center": domain.AlignCenter, "right": domain.AlignRight}

var lineStyles = map[string]domain.StrokeStyle{"solid": domain.StrokeSolid, "dashed": domain.StrokeDashed, "dotted": domain.StrokeDotted}

// excalidraw reads an Excalidraw file or its clipboard (§6.4.3).
func (r *reading) excalidraw(data []byte, format domain.Format) error {
	j := newJSONStream(r.ctx, data, format)
	document := excalidrawDocument{files: map[string]string{}}
	if ok, err := object(j, &document, excalidrawMembers); err != nil {
		return err
	} else if !ok {
		return domain.ConvertMalformed(format)
	}
	if err := j.end(); err != nil {
		return err
	}
	kind := "excalidraw"
	if format == domain.FormatExcalidrawClipboard {
		kind = "excalidraw/clipboard"
	}
	switch {
	case document.Type != kind:
		return domain.ConvertMalformed(format)
	case document.found > domain.MaxElements:
		return tooMany(document.found)
	case document.seen > 2*domain.MaxElements:
		return tooMany(document.seen)
	case document.fileCount > domain.MaxFiles:
		return domain.ConvertTooManyFiles(document.fileCount, domain.MaxFiles)
	}
	r.report.Merge(document.report)
	elements := document.elements
	if !slices.ContainsFunc(elements, func(e excalidrawElement) bool { return e.Index == "" }) {
		slices.SortStableFunc(elements, func(a, b excalidrawElement) int { return strings.Compare(a.Index, b.Index) })
	}
	return r.excalidrawObjects(elements, document.files)
}

// excalidrawObjects turns the elements kept into objects in their drawing order: a text inside a
// shape or an arrow is its words, each picture is decoded once.
func (r *reading) excalidrawObjects(elements []excalidrawElement, files map[string]string) error {
	at := map[string]int{}
	for i, e := range elements {
		if _, seen := at[e.ID]; !seen && e.ID != "" {
			at[e.ID] = i
		}
	}
	labelOf, labels := map[string]int{}, make([]bool, len(elements))
	for i, e := range elements {
		if e.Type != "text" || e.ContainerID == "" {
			continue
		}
		container, ok := at[e.ContainerID]
		if _, taken := labelOf[e.ContainerID]; ok && !taken && slices.Contains([]string{"rectangle", "ellipse", "diamond", "stickynote", "arrow"}, elements[container].Type) {
			labelOf[e.ContainerID], labels[i] = i, true
		}
	}
	refs, err := r.excalidrawPictures(elements, files)
	if err != nil {
		return err
	}
	// Each element's object, named before any is made so that an arrow finds the object it binds.
	idOf := map[string]string{}
	ids := make([]string, len(elements))
	for i, e := range elements {
		if labels[i] {
			continue
		}
		ids[i] = r.ids.take(e.ID)
		if _, seen := idOf[e.ID]; !seen {
			idOf[e.ID] = ids[i]
		}
	}
	groups := newGroups()
	var out []domain.Element
	for i, e := range elements {
		if i%tick == 0 {
			if err := r.ctx.Err(); err != nil {
				return err
			}
		}
		if labels[i] {
			continue
		}
		var label *excalidrawElement
		if at, ok := labelOf[e.ID]; ok && at != i {
			label = &elements[at]
		}
		made := r.excalidrawObject(e, ids[i], label, refs, idOf)
		group := groups.of(e.group)
		if e.groups > 1 && len(made) > 0 {
			r.report.Add(domain.ReportGroupFlattened, made[0].ID)
		}
		for k := range made {
			if made[k].Kind != domain.KindConnector {
				made[k].Group = group
			}
		}
		out = append(out, made...)
	}
	r.elements = framesFirst(attachedOnly(out))
	return nil
}

// attachedOnly frees each connector's end that names no object a connector may attach to: one
// whose element made nothing, or made a connector.
func attachedOnly(elements []domain.Element) []domain.Element {
	ends := map[string]bool{}
	for _, e := range elements {
		if e.Kind != domain.KindConnector {
			ends[e.ID] = true
		}
	}
	for i, e := range elements {
		if e.Kind != domain.KindConnector {
			continue
		}
		if !ends[e.From] || e.From == e.ID {
			elements[i].From, elements[i].FromSide = "", ""
		}
		if !ends[e.To] || e.To == e.ID {
			elements[i].To, elements[i].ToSide = "", ""
		}
	}
	return elements
}

// excalidrawPictures decodes the picture of each file an image draws, once, within §6.5's bounds;
// what is not a readable picture is reported where its image is read.
func (r *reading) excalidrawPictures(elements []excalidrawElement, files map[string]string) (map[string]string, error) {
	var wanted []string
	for _, e := range elements {
		if e.Type == "image" && e.FileID != "" && files[e.FileID] != "" && !slices.Contains(wanted, e.FileID) {
			wanted = append(wanted, e.FileID)
		}
	}
	if len(wanted) > domain.MaxFiles {
		return nil, domain.ConvertTooManyFiles(len(wanted), domain.MaxFiles)
	}
	all := newBudget(domain.MaxArchiveYield)
	refs := map[string]string{}
	for _, id := range wanted {
		address := files[id]
		delete(files, id)
		picture, ok, err := dataPicture(address, r.source.MaxFileBytes, all)
		if err != nil {
			return nil, err
		}
		if !ok {
			if strings.HasPrefix(strings.ToLower(address), "data:") {
				refs[id] = unreadable
			} else {
				refs[id] = remote
			}
			continue
		}
		refs[id] = r.carry(picture)
	}
	return refs, nil
}

// carry keeps a picture's bytes for the objects that draw it and answers its ref; bytes that are
// no picture answer unreadable.
func (r *reading) carry(picture []byte) string {
	kind, isPicture := pictureType(picture)
	if !isPicture {
		return unreadable
	}
	ref := "picture" + strconv.Itoa(len(r.pictures)+1)
	r.pictures = append(r.pictures, repository.Picture{Ref: ref, Bytes: picture, ClaimedType: kind})
	return ref
}

// What a picture's file came to where it is no picture to draw.
const (
	unreadable = "\x00unreadable"
	remote     = "\x00remote"
)

// excalidrawObject makes the objects of one element: refs names each file's picture, idOf each
// element's object, which an arrow's end binds to.
func (r *reading) excalidrawObject(e excalidrawElement, id string, label *excalidrawElement, refs, idOf map[string]string) []domain.Element {
	x, y, width, height := coordinate(e.X), coordinate(e.Y), coordinate(e.Width), coordinate(e.Height)
	if width < 0 {
		x, width = x+width, -width
	}
	if height < 0 {
		y, height = y+height, -height
	}
	out := domain.Element{ID: id, X: x, Y: y, Width: width, Height: height, Locked: e.Locked}
	if e.hasOpacity && e.Opacity < 100 {
		r.report.Add(domain.ReportOpacityDropped, id)
	}
	if e.Link != "" && e.Type != "embeddable" && e.Type != "iframe" {
		r.report.Add(domain.ReportLinkOnObjectLeftOut, id)
	}
	if e.Roughness > 0 && slices.Contains([]string{"rectangle", "ellipse", "diamond", "arrow", "line"}, e.Type) {
		r.report.Add(domain.ReportHandDrawnDropped, id)
	}
	degrees := e.Angle * 180 / math.Pi
	switch e.Type {
	case "rectangle", "ellipse", "diamond":
		out.Kind, out.Shape = domain.KindShape, excalidrawShapes[e.Type]
		if e.Type == "rectangle" && e.rounded {
			out.Shape = domain.ShapeRounded
		} else if out.Shape == "" {
			out.Shape = domain.ShapeRectangle
		}
		out.StrokeColour = r.paint(e.StrokeColor, false, id).token
		if background := r.paint(e.BackgroundColor, true, id); background.none {
			out.Fill = domain.FillNone
		} else {
			out.Colour = background.token
			if e.FillStyle != "" && e.FillStyle != "solid" {
				r.report.Add(domain.ReportFillStyleSolid, id)
			}
		}
		r.excalidrawLine(&out, e)
		r.excalidrawLabel(&out, label)
	case "stickynote":
		out.Kind, out.Colour = domain.KindSticky, r.paint(e.BackgroundColor, true, id).token
		r.excalidrawLabel(&out, label)
	case "text":
		out.Kind, out.Colour = domain.KindText, r.paint(e.StrokeColor, false, id).token
		r.excalidrawLabel(&out, &e)
	case "arrow", "line":
		if e.Type == "arrow" || len(e.Points) == 0 || (len(e.Points) <= 2 && !e.Polygon) {
			r.excalidrawConnector(&out, e, label, idOf)
			return []domain.Element{out}
		}
		r.report.Add(domain.ReportLineAsStroke, id)
		points := e.Points
		if e.Polygon && points[0] != points[len(points)-1] {
			points = append(slices.Clip(points), points[0])
		}
		excalidrawTurn(points, e.Angle)
		return r.excalidrawStrokes(out, e, points)
	case "freedraw":
		if len(e.Points) == 0 {
			return nil
		}
		if e.pressures {
			r.report.Add(domain.ReportPressureDropped, id)
		}
		excalidrawTurn(e.Points, e.Angle)
		return r.excalidrawStrokes(out, e, e.Points)
	case "image":
		ref, ok := refs[e.FileID]
		switch {
		case !ok || ref == unreadable:
			r.report.Add(domain.ReportPictureUnreadable)
			return nil
		case ref == remote:
			r.report.Add(domain.ReportRemotePictureLeftOut)
			return nil
		}
		out.Kind, out.Media = domain.KindImage, shared.ID(ref)
		if e.cropped {
			r.report.Add(domain.ReportCropDropped, id)
		}
	case "frame", "magicframe":
		out.Kind, out.Text = domain.KindFrame, r.plainWords(e.Name, id)
	case "embeddable", "iframe":
		if !domain.WebAddress(e.Link) {
			r.report.AddSource(domain.ReportEmbedLeftOut, e.Type)
			return nil
		}
		out.Kind, out.URL = domain.KindLink, e.Link
	}
	r.turn(&out, degrees)
	return []domain.Element{out}
}

// excalidrawLine reads an element's line: its width and its style.
func (r *reading) excalidrawLine(out *domain.Element, e excalidrawElement) {
	if e.StrokeWidth > 0 {
		out.StrokeWidth = r.lineWidth(e.StrokeWidth, 4, true, out.ID)
	}
	out.StrokeStyle = lineStyles[e.StrokeStyle]
}

// excalidrawLabel gives an object the words of a text: its size, its alignment, its font dropped.
func (r *reading) excalidrawLabel(out *domain.Element, text *excalidrawElement) {
	if text == nil {
		return
	}
	words := text.OriginalText
	if words == "" {
		words = text.Text
	}
	out.Text = r.plainWords(words, out.ID)
	out.TextSize = r.textSize(text.FontSize, out.ID)
	out.TextAlign = aligns[text.TextAlign]
	if text.font {
		r.report.Add(domain.ReportFontDropped, out.ID)
	}
}

// excalidrawConnector makes an arrow, or a line of two points, a connector: its ends attached where
// they bind to an object, free at their points otherwise.
func (r *reading) excalidrawConnector(out *domain.Element, e excalidrawElement, label *excalidrawElement, idOf map[string]string) {
	x, y := coordinate(e.X), coordinate(e.Y)
	points := e.Points
	if len(points) == 0 {
		points = []domain.Point{{}, {X: coordinate(e.Width), Y: coordinate(e.Height)}}
	}
	excalidrawTurn(points, e.Angle)
	first, last := points[0], points[len(points)-1]
	startX, startY := x+coordinate(first.X), y+coordinate(first.Y)
	endX, endY := x+coordinate(last.X), y+coordinate(last.Y)
	out.Kind, out.X, out.Y, out.Width, out.Height = domain.KindConnector, startX, startY, endX-startX, endY-startY
	out.Colour = r.paint(e.StrokeColor, false, out.ID).token
	r.excalidrawLine(out, e)
	if e.Type == "line" {
		out.Start, out.End = domain.HeadNone, domain.HeadNone
		return
	}
	out.From, out.To = idOf[e.StartBinding], idOf[e.EndBinding]
	switch {
	case e.Elbowed:
		out.Route = domain.RouteElbow
	case e.rounded:
		out.Route = domain.RouteCurved
	default:
		out.Route = domain.RouteStraight
	}
	if len(e.Points) > 2 {
		r.report.Add(domain.ReportRoutePointsDropped, out.ID)
	}
	for _, end := range []struct {
		name string
		into *domain.Head
	}{{e.StartArrowhead, &out.Start}, {e.EndArrowhead, &out.End}} {
		head, known := excalidrawHeads[end.name]
		if !known {
			head = domain.HeadArrow
			r.report.AddSource(domain.ReportHeadReplaced, end.name)
		}
		*end.into = head
	}
	if label != nil {
		words := label.OriginalText
		if words == "" {
			words = label.Text
		}
		out.Text, out.TextSize = r.plainWords(words, out.ID), r.textSize(label.FontSize, out.ID)
		if label.font {
			r.report.Add(domain.ReportFontDropped, out.ID)
		}
	}
}

// excalidrawTurn turns a line's points, relative to its element's position and its own, by the
// element's angle in radians about the middle of their box, as Excalidraw draws a turned line: an
// arrow's, a line's or a freedraw's turn is kept in its points, since a connector and a stroke
// keep none of their own.
func excalidrawTurn(points []domain.Point, angle float64) {
	degrees := degreesOf(angle * 180 / math.Pi)
	if degrees == 0 || len(points) == 0 {
		return
	}
	left, top, right, bottom := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i, p := range points {
		points[i] = domain.Point{X: coordinate(p.X), Y: coordinate(p.Y)}
		left, top, right, bottom = math.Min(left, points[i].X), math.Min(top, points[i].Y), math.Max(right, points[i].X), math.Max(bottom, points[i].Y)
	}
	middleX, middleY := (left+right)/2, (top+bottom)/2
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	for i, p := range points {
		dx, dy := p.X-middleX, p.Y-middleY
		points[i] = domain.Point{X: middleX + dx*cos - dy*sin, Y: middleY + dx*sin + dy*cos}
	}
}

// excalidrawStrokes makes a line of points relative to the element's position freehand strokes;
// the points are the element's own and are made absolute in place.
func (r *reading) excalidrawStrokes(out domain.Element, e excalidrawElement, points []domain.Point) []domain.Element {
	x, y := coordinate(e.X), coordinate(e.Y)
	for i, p := range points {
		points[i] = domain.Point{X: x + coordinate(p.X), Y: y + coordinate(p.Y)}
	}
	out.Colour, out.Pen = r.paint(e.StrokeColor, false, out.ID).token, domain.PenPen
	r.excalidrawLine(&out, e)
	return r.strokes(points, out)
}
