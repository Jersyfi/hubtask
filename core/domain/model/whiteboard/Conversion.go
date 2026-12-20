// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Format is a kind of file a conversion reads (specification.md §4.3).
type Format string

const (
	FormatNative              Format = "NATIVE"
	FormatNativePackage       Format = "NATIVE_PACKAGE"
	FormatNativeSvg           Format = "NATIVE_SVG"
	FormatExcalidraw          Format = "EXCALIDRAW"
	FormatExcalidrawClipboard Format = "EXCALIDRAW_CLIPBOARD"
	FormatDrawio              Format = "DRAWIO"
	FormatTldraw              Format = "TLDRAW"
	FormatJSONCanvas          Format = "JSON_CANVAS"
	FormatMarkdown            Format = "MARKDOWN"
	FormatOpml                Format = "OPML"
	FormatFreemind            Format = "FREEMIND"
	FormatXmind               Format = "XMIND"
	FormatCSV                 Format = "CSV"
	FormatTSV                 Format = "TSV"
	FormatPlainText           Format = "PLAIN_TEXT"
	FormatPicture             Format = "PICTURE"
	FormatPDF                 Format = "PDF"
)

var formats = []Format{
	FormatNative, FormatNativePackage, FormatNativeSvg, FormatExcalidraw, FormatExcalidrawClipboard,
	FormatDrawio, FormatTldraw, FormatJSONCanvas, FormatMarkdown, FormatOpml, FormatFreemind, FormatXmind,
	FormatCSV, FormatTSV, FormatPlainText, FormatPicture, FormatPDF,
}

// Formats are every kind of file a conversion names.
func Formats() []string { return names(formats) }

// ValuesAs is what values (CSV, TSV) become.
type ValuesAs string

const (
	ValuesAsTable       ValuesAs = "TABLE"
	ValuesAsNotePerRow  ValuesAs = "NOTE_PER_ROW"
	ValuesAsNotePerCell ValuesAs = "NOTE_PER_CELL"
)

var valuesAs = []ValuesAs{ValuesAsTable, ValuesAsNotePerRow, ValuesAsNotePerCell}

// ValuesAsAll are every way values become objects.
func ValuesAsAll() []string { return names(valuesAs) }

// The bounds of a conversion (specification.md §6.5). Each is enforced before the memory it
// guards is spent.
const (
	// MaxConvertContent is the most a text given inline may hold, a clipboard's.
	MaxConvertContent = 512 << 10
	// MaxZipEntries is the most entries a ZIP may list; MaxPackageEntries the most a native
	// package may (the board and 500 files, §2.9).
	MaxZipEntries     = 1000
	MaxPackageEntries = MaxFiles + 1
	// MaxDocumentYield bounds a package's board, XMind's content.json and one drawing inflated.
	MaxDocumentYield = 16 << 20
	// MaxDrawingsYield bounds what the compressed drawings of one file inflate to in all.
	MaxDrawingsYield = 32 << 20
	// MaxArchiveYield bounds what a package yields in all, and the pictures a file carries in all.
	MaxArchiveYield = 128 << 20
	// MaxNesting bounds the depth of a JSON or an XML document.
	MaxNesting = 64
	// MaxXMLElements bounds the elements of an XML document; MaxXMLParts its elements, attributes,
	// comments, processing instructions and character data sections together, five an element on
	// average at the elements' bound; MaxXMLAttributes the attributes of one element, which a
	// decoder builds at once. A run of text stands between two parts, so it is bounded too.
	MaxXMLElements   = 200_000
	MaxXMLParts      = 1_000_000
	MaxXMLAttributes = 1000
	// MaxOutlineNodes bounds an outline: 5,000 objects with their connectors.
	MaxOutlineNodes = MaxElements / 2
	// MaxOutlineDepth is the deepest level an outline is laid out at; deeper ones are attached there.
	MaxOutlineDepth = 32
	// ConvertSeconds is the conversion's own deadline, inside the request's.
	ConvertSeconds = 25
	// ConvertWaitSeconds is how long a conversion waits for another one on the process to end.
	ConvertWaitSeconds = 5
)

// ReportCode is a stable code of the report; the client says it in words (rule 8).
type ReportCode string

// The report's codes in their order (specification.md §6.3): first those of what was
// approximated, then those of what was left out.
const (
	ReportOutlineReplaced       ReportCode = "outline_replaced"
	ReportColourNearest         ReportCode = "colour_nearest"
	ReportFontDropped           ReportCode = "font_dropped"
	ReportHandDrawnDropped      ReportCode = "hand_drawn_dropped"
	ReportFillStyleSolid        ReportCode = "fill_style_solid"
	ReportOpacityDropped        ReportCode = "opacity_dropped"
	ReportStrokeWidthNearest    ReportCode = "stroke_width_nearest"
	ReportTextSizeClamped       ReportCode = "text_size_clamped"
	ReportTextShortened         ReportCode = "text_shortened"
	ReportRichTextPlain         ReportCode = "rich_text_plain"
	ReportRoutePointsDropped    ReportCode = "route_points_dropped"
	ReportHeadReplaced          ReportCode = "head_replaced"
	ReportRotationDropped       ReportCode = "rotation_dropped"
	ReportGroupFlattened        ReportCode = "group_flattened"
	ReportLineAsStroke          ReportCode = "line_as_stroke"
	ReportStrokeSplit           ReportCode = "stroke_split"
	ReportPressureDropped       ReportCode = "pressure_dropped"
	ReportCropDropped           ReportCode = "crop_dropped"
	ReportPositionMoved         ReportCode = "position_moved"
	ReportSizeClamped           ReportCode = "size_clamped"
	ReportContainerAsFrame      ReportCode = "container_as_frame"
	ReportPageAsFrame           ReportCode = "page_as_frame"
	ReportLayerFlattened        ReportCode = "layer_flattened"
	ReportLayoutRedone          ReportCode = "layout_redone"
	ReportDepthFlattened        ReportCode = "depth_flattened"
	ReportPictureHeldForScan    ReportCode = "picture_held_for_scan"
	ReportFileNotCarried        ReportCode = "file_not_carried"
	ReportEmbedLeftOut          ReportCode = "embed_left_out"
	ReportRemotePictureLeftOut  ReportCode = "remote_picture_left_out"
	ReportVaultFileLeftOut      ReportCode = "vault_file_left_out"
	ReportPictureUnreadable     ReportCode = "picture_unreadable"
	ReportPictureInfected       ReportCode = "picture_infected"
	ReportFileDamaged           ReportCode = "file_damaged"
	ReportPackageEntryLeftOut   ReportCode = "package_entry_left_out"
	ReportLinkOnObjectLeftOut   ReportCode = "link_on_object_left_out"
	ReportIconLeftOut           ReportCode = "icon_left_out"
	ReportNodeNoteLeftOut       ReportCode = "node_note_left_out"
	ReportUnknownElementLeftOut ReportCode = "unknown_element_left_out"
	ReportDataLeftOut           ReportCode = "data_left_out"
	ReportPdfPagesLeftOut       ReportCode = "pdf_pages_left_out"
)

var approximatedCodes = []ReportCode{
	ReportOutlineReplaced, ReportColourNearest, ReportFontDropped, ReportHandDrawnDropped, ReportFillStyleSolid,
	ReportOpacityDropped, ReportStrokeWidthNearest, ReportTextSizeClamped, ReportTextShortened, ReportRichTextPlain,
	ReportRoutePointsDropped, ReportHeadReplaced, ReportRotationDropped, ReportGroupFlattened, ReportLineAsStroke,
	ReportStrokeSplit, ReportPressureDropped, ReportCropDropped, ReportPositionMoved, ReportSizeClamped,
	ReportContainerAsFrame, ReportPageAsFrame, ReportLayerFlattened, ReportLayoutRedone, ReportDepthFlattened,
	ReportPictureHeldForScan, ReportFileNotCarried,
}

var leftOutCodes = []ReportCode{
	ReportEmbedLeftOut, ReportRemotePictureLeftOut, ReportVaultFileLeftOut, ReportPictureUnreadable,
	ReportPictureInfected, ReportFileDamaged, ReportPackageEntryLeftOut, ReportLinkOnObjectLeftOut,
	ReportIconLeftOut, ReportNodeNoteLeftOut, ReportUnknownElementLeftOut, ReportDataLeftOut, ReportPdfPagesLeftOut,
}

// ReportCodes are every code of the report, in its order.
func ReportCodes() []string { return names(slices.Concat(approximatedCodes, leftOutCodes)) }

// The bounds of one row of the report as the contract carries it.
const (
	maxRowSources  = 20
	maxSourceRunes = 64
	maxRowElements = 100
)

// ReportRow is one line of the report: what a code counts, the source format's own names of it,
// and the objects it concerns where they were made.
type ReportRow struct {
	Code       ReportCode
	Count      int
	Sources    []string
	ElementIDs []string
}

// Report is what a file held that the board does not hold as it was. The zero value is empty.
type Report struct{ rows map[ReportCode]*ReportRow }

// Add counts one occurrence of a code, about the objects named.
func (r *Report) Add(code ReportCode, elementIDs ...string) { r.AddMany(code, 1, elementIDs...) }

// AddMany counts several occurrences of a code at once.
func (r *Report) AddMany(code ReportCode, count int, elementIDs ...string) {
	if count < 1 {
		return
	}
	row := r.row(code)
	row.Count += count
	for _, id := range elementIDs {
		if id != "" && len(row.ElementIDs) < maxRowElements && !slices.Contains(row.ElementIDs, id) {
			row.ElementIDs = append(row.ElementIDs, id)
		}
	}
}

// AddSource counts one occurrence of a code and names the source's own name of what it counts.
func (r *Report) AddSource(code ReportCode, source string) {
	row := r.row(code)
	row.Count++
	source = FirstCharacters(source, maxSourceRunes)
	if source != "" && len(row.Sources) < maxRowSources && !slices.Contains(row.Sources, source) {
		row.Sources = append(row.Sources, source)
	}
}

// Merge adds another report's rows to this one.
func (r *Report) Merge(other Report) {
	for _, code := range slices.Concat(approximatedCodes, leftOutCodes) {
		row, ok := other.rows[code]
		if !ok {
			continue
		}
		r.AddMany(code, row.Count, row.ElementIDs...)
		for _, source := range row.Sources {
			mine := r.row(code)
			if len(mine.Sources) < maxRowSources && !slices.Contains(mine.Sources, source) {
				mine.Sources = append(mine.Sources, source)
			}
		}
	}
}

// Count answers how often a code was counted.
func (r Report) Count(code ReportCode) int {
	if row, ok := r.rows[code]; ok {
		return row.Count
	}
	return 0
}

// Approximated answers the rows of what was brought in differently, in the report's order.
func (r Report) Approximated() []ReportRow { return r.ordered(approximatedCodes) }

// LeftOut answers the rows of what was not brought in, in the report's order.
func (r Report) LeftOut() []ReportRow { return r.ordered(leftOutCodes) }

func (r Report) ordered(codes []ReportCode) []ReportRow {
	out := []ReportRow{}
	for _, code := range codes {
		if row, ok := r.rows[code]; ok && row.Count > 0 {
			out = append(out, *row)
		}
	}
	return out
}

func (r *Report) row(code ReportCode) *ReportRow {
	if r.rows == nil {
		r.rows = map[ReportCode]*ReportRow{}
	}
	row, ok := r.rows[code]
	if !ok {
		row = &ReportRow{Code: code}
		r.rows[code] = row
	}
	return row
}

// CleanWords is a file's words as a board holds them: NUL removed, CR LF and a lone CR written LF.
// Words that need neither are answered as they are, others are written once.
func CleanWords(words string) string {
	if strings.IndexByte(words, 0) < 0 && strings.IndexByte(words, '\r') < 0 {
		return words
	}
	var out strings.Builder
	out.Grow(len(words))
	for i := 0; i < len(words); i++ {
		switch c := words[i]; c {
		case 0:
		case '\r':
			out.WriteByte('\n')
			next := i + 1
			for next < len(words) && words[next] == 0 {
				next++
			}
			if next < len(words) && words[next] == '\n' {
				i = next
			}
		default:
			out.WriteByte(c)
		}
	}
	return out.String()
}

// plainMarks are the characters a file's plain words escape (specification.md §2.4's escape row):
// `_`, `(` and `)` make no mark once the brackets are escaped, so they stay as written.
const plainMarks = "*~`[]"

// escapable are the characters a backslash escapes (§2.4), and `.` after a line's digits.
const escapable = "*_~`[]()\\-."

// PlainWords writes a file's words that are not Markdown so the board reads them as written: a
// mark's character escaped, a backslash escaped where the reader would take it for an escape or a
// line's end, and a line that would read as a list item escaped (specification.md §2.4).
func PlainWords(words string) string {
	if !strings.ContainsAny(words, plainMarks+"\\-.") {
		return words
	}
	return PlainWordsAmong(words, nil)
}

// PlainWordsAmong is PlainWords for a text of which only the bytes plain names are a file's words,
// the others marks a reader wrote around them, which stay as written; nil names every byte. Each
// line is escaped whole, so what follows a run decides as the line's end does: a list's mark is
// looked for at the line's start and at its first plain byte.
func PlainWordsAmong(words string, plain []bool) string {
	out := plainOut{counting: true}
	out.lines(words, plain)
	out.text.Grow(out.size)
	out.counting = false
	out.lines(words, plain)
	return out.text.String()
}

// plainOut writes escaped words, or only counts them: the words are measured before their room is
// allocated, since a buffer grown by doubling holds a long text twice while it is copied.
type plainOut struct {
	text     strings.Builder
	size     int
	counting bool
}

func (o *plainOut) writeByte(c byte) {
	if o.counting {
		o.size++
		return
	}
	o.text.WriteByte(c)
}

func (o *plainOut) writeString(words string) {
	if o.counting {
		o.size += len(words)
		return
	}
	o.text.WriteString(words)
}

func (o *plainOut) lines(words string, plain []bool) {
	for at := 0; ; {
		end := strings.IndexByte(words[at:], '\n')
		if end < 0 {
			end = len(words)
		} else {
			end += at
		}
		var mask []bool
		if plain != nil {
			mask = plain[at:end]
		}
		plainLine(o, words[at:end], mask)
		if end == len(words) {
			return
		}
		o.writeByte('\n')
		at = end + 1
	}
}

func plainLine(out *plainOut, line string, plain []bool) {
	isPlain := func(j int) bool { return plain == nil || plain[j] }
	list := listMark(line)
	if list < 0 || !isPlain(list) {
		list = -1
		if first := slices.Index(plain, true); first > 0 {
			if mark := listMark(line[first:]); mark >= 0 {
				list = first + mark
			}
		}
	}
	for j := 0; j < len(line); j++ {
		c := line[j]
		switch {
		case !isPlain(j):
			out.writeByte(c)
		case j == list, strings.IndexByte(plainMarks, c) >= 0:
			out.writeByte('\\')
			out.writeByte(c)
		case c == '\\' && (j+1 == len(line) || strings.IndexByte(escapable, line[j+1]) >= 0):
			out.writeString(`\\`)
		default:
			out.writeByte(c)
		}
	}
}

// listMark answers where a line that would read as a list item has its mark - the `-` of `- ` or
// the `.` of `12. ` after any spaces - and -1 for any other line.
func listMark(line string) int {
	at := len(line) - len(strings.TrimLeft(line, " "))
	if strings.HasPrefix(line[at:], "- ") {
		return at
	}
	digits := len(line[at:]) - len(strings.TrimLeft(line[at:], "0123456789"))
	if digits > 0 && strings.HasPrefix(line[at+digits:], ". ") {
		return at + digits
	}
	return -1
}

// ShortenText bounds words to MaxTextLength characters: cut at the last space within the last 100
// characters before the bound, or at the bound. It answers whether it shortened them.
func ShortenText(words string) (string, bool) {
	head := FirstCharacters(words, MaxTextLength)
	if len(head) == len(words) {
		return words, false
	}
	back := head
	for range 100 {
		last, size := utf8.DecodeLastRuneInString(back)
		if size == 0 {
			break
		}
		if last == ' ' {
			return wholeEscapes(back[:len(back)-size]), true
		}
		back = back[:len(back)-size]
	}
	return wholeEscapes(head), true
}

// wholeEscapes drops a backslash a cut left alone at the end, which would escape what follows it.
func wholeEscapes(cut string) string {
	trailing := len(cut) - len(strings.TrimRight(cut, `\`))
	if trailing%2 == 1 {
		return cut[:len(cut)-1]
	}
	return cut
}

// FirstCharacters answers at most the first n characters of words, cut on a character's boundary
// and copied, so that a long source is not held by the few words kept of it.
func FirstCharacters(words string, n int) string {
	count := 0
	for i := range words {
		if count == n {
			return strings.Clone(words[:i])
		}
		count++
	}
	return words
}

// Bounds answers the box every object of the scene lies in; ok is false for an empty scene.
func (s Scene) Bounds() (left, top, right, bottom float64, ok bool) {
	for i, e := range s.Elements {
		l, t, r, b := box(e)
		if i == 0 {
			left, top, right, bottom = l, t, r, b
			continue
		}
		left, top, right, bottom = math.Min(left, l), math.Min(top, t), math.Max(right, r), math.Max(bottom, b)
	}
	return left, top, right, bottom, len(s.Elements) > 0
}

// PlaceAt moves the scene so that its top left lies at (x, y), then holds every position and size
// within the board's bounds: a number that is none is taken as 0, a position past ±MaxCoordinate
// is moved within (position_moved), a size past MaxSize is cut to it (size_clamped). A stroke's
// points are scaled with its box.
func PlaceAt(scene Scene, x, y float64, report *Report) Scene {
	for i := range scene.Elements {
		e := &scene.Elements[i]
		for _, value := range []*float64{&e.X, &e.Y, &e.Width, &e.Height} {
			if math.IsNaN(*value) || math.IsInf(*value, 0) {
				*value = 0
			}
		}
	}
	if left, top, _, _, ok := scene.Bounds(); ok {
		dx, dy := finite(x)-left, finite(y)-top
		for i := range scene.Elements {
			scene.Elements[i].X += dx
			scene.Elements[i].Y += dy
		}
	}
	for i := range scene.Elements {
		e := &scene.Elements[i]
		sized := false
		for _, value := range []*float64{&e.Width, &e.Height} {
			if math.Abs(*value) > MaxSize {
				*value = math.Copysign(MaxSize, *value)
				sized = true
			}
		}
		if sized {
			if e.Kind == KindStroke {
				e.Points = clampPoints(e.Points, e.Width, e.Height)
			}
			report.Add(ReportSizeClamped, e.ID)
		}
		moved := false
		for _, value := range []*float64{&e.X, &e.Y} {
			if math.Abs(*value) > MaxCoordinate {
				*value = math.Copysign(MaxCoordinate, *value)
				moved = true
			}
		}
		if moved {
			report.Add(ReportPositionMoved, e.ID)
		}
	}
	return scene
}

func finite(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}

func clampPoints(points []Point, width, height float64) []Point {
	out := make([]Point, len(points))
	for i, p := range points {
		out[i] = Point{X: math.Min(math.Max(p.X, 0), width), Y: math.Min(math.Max(p.Y, 0), height)}
	}
	return out
}

// CountsByKind answers how many objects of each kind a scene holds, in the order of the kinds.
func (s Scene) CountsByKind() []KindCount {
	counted := map[Kind]int{}
	for _, e := range s.Elements {
		counted[e.Kind]++
	}
	out := []KindCount{}
	for _, kind := range kinds {
		if counted[kind] > 0 {
			out = append(out, KindCount{Kind: kind, Count: counted[kind]})
		}
	}
	return out
}

// KindCount is how many objects of a kind a conversion made.
type KindCount struct {
	Kind  Kind
	Count int
}

// The refusals of a conversion (specification.md §4.3). Each names its numbers as parameters.

// ConvertMalformed refuses a file of its kind that cannot be read.
func ConvertMalformed(format Format) *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_file_malformed").
		WithParams(map[string]string{"format": string(format)})
}

// ConvertUnsafe refuses an XML file declaring a document type or an entity.
func ConvertUnsafe() *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_file_unsafe")
}

// ConvertTooLarge refuses an archive or a document yielding more than its bound; maximum is
// always bytes, a count is ConvertTooManyParts.
func ConvertTooLarge(maximum int64) *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_too_large").
		WithParams(map[string]string{"maximum": strconv.FormatInt(maximum, 10)})
}

// ConvertTooManyParts refuses a file or an archive holding more parts than its bound: XML
// elements, attributes or parts, ZIP or package entries, a TLDRAW file's records.
func ConvertTooManyParts(maximum int) *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_too_many_parts").
		WithParams(map[string]string{"maximum": strconv.Itoa(maximum)})
}

// ConvertTooDeep refuses nesting past MaxNesting.
func ConvertTooDeep() *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_too_deep").
		WithParams(map[string]string{"maximum": strconv.Itoa(MaxNesting)})
}

// ConvertTooManyElements refuses a file making more objects than the board has room for; it says
// how many the file makes and how many fit.
func ConvertTooManyElements(found, room int) *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_too_many_elements").
		WithParams(map[string]string{"maximum": strconv.Itoa(MaxElements), "found": strconv.Itoa(found), "room": strconv.Itoa(room)})
}

// ConvertTooManyFiles refuses a file carrying more pictures and files than the board has room for.
func ConvertTooManyFiles(found, room int) *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_too_many_files").
		WithParams(map[string]string{"maximum": strconv.Itoa(room), "found": strconv.Itoa(found)})
}

// ConvertTableTooLarge refuses values that make a table larger than a table may be.
func ConvertTableTooLarge(rows, cols int) *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_table_too_large").WithParams(map[string]string{
		"max_rows": strconv.Itoa(MaxTableRows), "max_cols": strconv.Itoa(MaxTableCols),
		"rows": strconv.Itoa(rows), "cols": strconv.Itoa(cols),
	})
}

// ConvertUnsupported refuses a recognised format this release does not read.
func ConvertUnsupported(format string) *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_format_unsupported").
		WithParams(map[string]string{"format": format})
}

// ConvertUnknown refuses content that is none of the formats.
func ConvertUnknown() *shared.Error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_format_unknown")
}
