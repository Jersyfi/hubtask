// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// The totals of one document, derived from what a stored scene holds at most (MaxSceneBytes): a
// list's number is stored as at least a digit and a separator, a table's cell as at least `"",`.
// A document past either cannot be saved, so it is refused while it is read.
const (
	mostNumbers = domain.MaxSceneBytes / 2
	mostCells   = domain.MaxSceneBytes / 3
)

// jsonStream reads one JSON document value by value, as its reader asks for them. A member's name
// is matched here and nowhere else, exactly as the format writes it, so what is counted is what is
// decoded: a member the reader does not name, or names a second time, is scanned and never
// materialised. Lists are counted against their bounds and the document's totals as they are read,
// and refused the moment one is passed. A decoded string is never longer than its source, so the
// words a document yields stay within the bytes read.
type jsonStream struct {
	ctx     context.Context
	data    []byte
	decoder *json.Decoder
	format  domain.Format
	depth   int
	values  int
	// What the document may still hold.
	numbers, cells, topics, links int
	// A list read before it is kept at its length, and the value scanned last: kept here, so that
	// scanning allocates nothing of its own.
	figures []float64
	row     []string
	scanned scanned
	pair    [3]float64
	rich    *richReader
}

func newJSONStream(ctx context.Context, data []byte, format domain.Format) *jsonStream {
	return &jsonStream{
		ctx: ctx, data: data, decoder: json.NewDecoder(bytes.NewReader(data)), format: format,
		numbers: mostNumbers, cells: mostCells, topics: domain.MaxOutlineNodes, links: domain.MaxElements,
	}
}

func (j *jsonStream) malformed() error { return domain.ConvertMalformed(j.format) }

// tooLarge refuses a document past a total: more than a board stores.
func (*jsonStream) tooLarge() error { return domain.ConvertTooLarge(domain.MaxSceneBytes) }

// tick counts a value read and asks every so many values whether the deadline passed.
func (j *jsonStream) tick() error {
	if j.values++; j.values%tick == 0 {
		return j.ctx.Err()
	}
	return nil
}

// scalar decodes a string, a number or a boolean into its place; null leaves it as it is. A value
// is read as a token, not by Decode: Decode takes a pooled decoder for each value, which the race
// detector drops at random, so that each value would allocate one anew (security.md §7). An int,
// read once a document, keeps Decode, which refuses a fraction.
func (j *jsonStream) scalar(into any) error {
	if err := j.tick(); err != nil {
		return err
	}
	if _, whole := into.(*int); whole {
		if j.decoder.Decode(into) != nil {
			return j.malformed()
		}
		return nil
	}
	token, err := j.decoder.Token()
	if err != nil {
		return j.malformed()
	}
	switch value := token.(type) {
	case nil:
		if place, ok := into.(**bool); ok {
			*place = nil
		}
		return nil
	case string:
		if place, ok := into.(*string); ok {
			*place = value
			return nil
		}
	case float64:
		if place, ok := into.(*float64); ok {
			*place = value
			return nil
		}
	case bool:
		switch place := into.(type) {
		case *bool:
			*place = value
			return nil
		case **bool:
			*place = &value
			return nil
		}
	}
	return j.malformed()
}

// open reads the start of an object or a list, refusing nesting past MaxNesting; false for null,
// which reads as absent.
func (j *jsonStream) open(delim json.Delim) (bool, error) {
	if err := j.tick(); err != nil {
		return false, err
	}
	token, err := j.decoder.Token()
	switch {
	case err != nil:
		return false, j.malformed()
	case token == nil:
		return false, nil
	case token != delim:
		if _, opened := token.(json.Delim); opened {
			return false, j.wrongKind()
		}
		return false, j.malformed()
	}
	if j.depth++; j.depth > domain.MaxNesting {
		return false, domain.ConvertTooDeep()
	}
	return true, nil
}

// wrongKind reads the rest of an object or a list where the other was expected, so that a document
// nesting past MaxNesting is refused as too deep wherever it goes wrong first.
func (j *jsonStream) wrongKind() error {
	for depth := j.depth + 1; depth > j.depth; {
		if depth > domain.MaxNesting {
			return domain.ConvertTooDeep()
		}
		if err := j.tick(); err != nil {
			return err
		}
		token, err := j.decoder.Token()
		if err != nil {
			break
		}
		switch token {
		case json.Delim('['), json.Delim('{'):
			depth++
		case json.Delim(']'), json.Delim('}'):
			depth--
		}
	}
	return j.malformed()
}

// close reads the end of what open began.
func (j *jsonStream) close() error {
	if _, err := j.decoder.Token(); err != nil {
		return j.malformed()
	}
	j.depth--
	return nil
}

// list reads a list, each member by each; false for null.
func (j *jsonStream) list(each func() error) (bool, error) {
	if ok, err := j.open('['); !ok || err != nil {
		return ok, err
	}
	for j.decoder.More() {
		if err := each(); err != nil {
			return false, err
		}
	}
	return true, j.close()
}

// scan reads a value without decoding it, refusing nesting past MaxNesting. A number, a boolean,
// null or an empty list or object is read as tokens, which take no decoder; anything else by
// Decode, which reads it without materialising a member but takes a pooled decoder for each value,
// which the race detector drops at random (security.md §7).
func (j *jsonStream) scan() (scanned, error) {
	if err := j.tick(); err != nil {
		return scanned{}, err
	}
	if rest := bytes.TrimLeft(j.data[min(int(j.decoder.InputOffset()), len(j.data)):], " \t\r\n:,"); len(rest) > 0 && byTokens(rest) {
		return j.scanTokens()
	}
	if j.decoder.Decode(&j.scanned) != nil {
		return scanned{}, j.malformed()
	}
	if j.depth+j.scanned.depth > domain.MaxNesting {
		return scanned{}, domain.ConvertTooDeep()
	}
	return j.scanned, nil
}

// byTokens answers whether the value rest starts with is a scalar other than a string, or an empty
// list or object.
func byTokens(rest []byte) bool {
	switch rest[0] {
	case '"':
		return false
	case '[', '{':
		inner := bytes.TrimLeft(rest[1:], " \t\r\n")
		return len(inner) > 0 && inner[0] == rest[0]+2 // ']' and '}' follow '[' and '{' by two
	}
	return true
}

// scanTokens reads what byTokens lets through, as Decode would scan it.
func (j *jsonStream) scanTokens() (scanned, error) {
	token, err := j.decoder.Token()
	if _, outOfRange := errors.AsType[*json.UnmarshalTypeError](err); outOfRange {
		// A number past a float64's range is read all the same, and Decode scans it.
		return scanned{}, nil
	}
	if err != nil {
		return scanned{}, j.malformed()
	}
	delim, opened := token.(json.Delim)
	switch {
	case !opened:
		return scanned{null: token == nil}, nil
	case delim != '[' && delim != '{':
		return scanned{}, j.malformed()
	}
	if _, err := j.decoder.Token(); err != nil {
		return scanned{}, j.malformed()
	}
	if j.depth+1 > domain.MaxNesting {
		return scanned{}, domain.ConvertTooDeep()
	}
	return scanned{depth: 1, list: delim == '['}, nil
}

// pass reads a value token by token and keeps none: a list's members past its bound are counted
// this way, since a token that opens or closes allocates nothing.
func (j *jsonStream) pass() error {
	for depth := 0; ; {
		if err := j.tick(); err != nil {
			return err
		}
		token, err := j.decoder.Token()
		if err != nil {
			return j.malformed()
		}
		switch token {
		case json.Delim('['), json.Delim('{'):
			if depth++; j.depth+depth > domain.MaxNesting {
				return domain.ConvertTooDeep()
			}
		case json.Delim(']'), json.Delim('}'):
			depth--
		}
		if depth == 0 {
			return nil
		}
	}
}

// counted reads a list by counting its members, without decoding one; null counts none.
func (j *jsonStream) counted(into *int) error {
	value, err := j.scan()
	if err != nil {
		return err
	}
	if !value.null && !value.list {
		return j.malformed()
	}
	*into = value.members
	return nil
}

// end refuses anything after the document's one value.
func (j *jsonStream) end() error {
	if _, err := j.decoder.Token(); !errors.Is(err, io.EOF) {
		return j.malformed()
	}
	return nil
}

// scanned is a value read without being decoded: how deep it nests, how many members it holds at
// its top, whether it is a list or null.
type scanned struct {
	depth, members int
	list, null     bool
}

func (s *scanned) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	*s = scanned{null: string(data) == "null", list: len(data) > 0 && data[0] == '['}
	depth, commas, filled, quoted, escaped := 0, 0, false, false, false
	for _, c := range data {
		switch {
		case escaped:
			escaped = false
			continue
		case quoted:
			escaped, quoted = c == '\\', c != '"'
			continue
		}
		switch c {
		case ' ', '\t', '\n', '\r':
			continue
		case ']', '}':
			depth--
			continue
		}
		if depth == 1 {
			if c == ',' {
				commas++
			} else {
				filled = true
			}
		}
		switch c {
		case '"':
			quoted = true
		case '[', '{':
			depth++
			s.depth = max(s.depth, depth)
		}
	}
	if filled {
		s.members = commas + 1
	}
	return nil
}

// entries reads an object whose member names are the document's own, such as a map of files, each
// by each under its name; each reads the value or scans it. False for null.
func (j *jsonStream) entries(each func(name string) error) (bool, error) {
	if ok, err := j.open('{'); !ok || err != nil {
		return ok, err
	}
	for j.decoder.More() {
		if err := j.tick(); err != nil {
			return false, err
		}
		token, err := j.decoder.Token()
		if err != nil {
			return false, j.malformed()
		}
		name, _ := token.(string)
		if err := each(name); err != nil {
			return false, err
		}
	}
	return true, j.close()
}

// pairs reads a list of points written as pairs, `[[x, y], …]`, reusing into's room. Each pair
// is a point, whatever it holds, so it costs the document's total two numbers before it is read,
// and each member past its second one more; a third member is dropped. A present list is never nil.
func pairs(j *jsonStream, into *[]domain.Point) error {
	if ok, err := j.open('['); !ok || err != nil {
		return err
	}
	points := (*into)[:0]
	for j.decoder.More() {
		if j.numbers -= 2; j.numbers < 0 {
			return j.tooLarge()
		}
		if ok, err := j.open('['); err != nil {
			return err
		} else if !ok {
			continue
		}
		j.pair = [3]float64{}
		for n := 0; j.decoder.More(); n++ {
			if n >= 2 {
				if j.numbers--; j.numbers < 0 {
					return j.tooLarge()
				}
			}
			if err := j.scalar(&j.pair[min(n, 2)]); err != nil {
				return err
			}
		}
		if err := j.close(); err != nil {
			return err
		}
		points = append(points, domain.Point{X: j.pair[0], Y: j.pair[1]})
	}
	if points == nil {
		points = []domain.Point{}
	}
	*into = points
	return j.close()
}

// lenient reads a scalar into its place where it is of the place's kind, and leaves the place as
// it was otherwise: a value of another kind, an object or a list included, is read and dropped.
func (j *jsonStream) lenient(into any) error {
	if err := j.tick(); err != nil {
		return err
	}
	token, err := j.decoder.Token()
	if err != nil {
		return j.malformed()
	}
	switch value := token.(type) {
	case json.Delim:
		for depth := 1; depth > 0; {
			if j.depth+depth > domain.MaxNesting {
				return domain.ConvertTooDeep()
			}
			if err := j.tick(); err != nil {
				return err
			}
			token, err := j.decoder.Token()
			if err != nil {
				return j.malformed()
			}
			switch token {
			case json.Delim('['), json.Delim('{'):
				depth++
			case json.Delim(']'), json.Delim('}'):
				depth--
			}
		}
	case string:
		if place, ok := into.(*string); ok {
			*place = value
		}
	case float64:
		if place, ok := into.(*float64); ok {
			*place = value
		}
	case bool:
		if place, ok := into.(*bool); ok {
			*place = value
		}
	}
	return nil
}

// lenientMember reads a member that is a string, a number or a boolean into its place, and leaves
// it as it was where it is of another kind.
func lenientMember[T, V any](name string, at func(*T) *V) member[T] {
	return member[T]{name: name, read: func(j *jsonStream, into *T) error { return j.lenient(at(into)) }}
}

// member reads the member of T of one name.
type member[T any] struct {
	name string
	read func(j *jsonStream, into *T) error
}

// scalarMember reads a member that is a string, a number or a boolean into its place.
func scalarMember[T, V any](name string, at func(*T) *V) member[T] {
	return member[T]{name: name, read: func(j *jsonStream, into *T) error { return j.scalar(at(into)) }}
}

// object reads an object's members by their readers, at most 64 of them; false for null.
func object[T any](j *jsonStream, into *T, members []member[T]) (bool, error) {
	if ok, err := j.open('{'); !ok || err != nil {
		return ok, err
	}
	var read uint64
	for j.decoder.More() {
		if err := j.tick(); err != nil {
			return false, err
		}
		token, err := j.decoder.Token()
		if err != nil {
			return false, j.malformed()
		}
		name, _ := token.(string)
		i := slices.IndexFunc(members, func(m member[T]) bool { return m.name == name })
		if i < 0 || read&(1<<i) != 0 {
			if _, err := j.scan(); err != nil {
				return false, err
			}
			continue
		}
		read |= 1 << i
		if err := members[i].read(j, into); err != nil {
			return false, err
		}
	}
	return true, j.close()
}
