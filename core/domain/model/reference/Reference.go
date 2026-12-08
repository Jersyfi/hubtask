// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package reference is the one way anything in Hubtask points at anything else (P-19, F-3): a
// kind, an identifier and an optional anchor inside the object. A mention, a card and a live view
// are the same reference drawn at three strengths; none of them carries a copy of what it points
// at, and the reader's permission decides what it shows.
package reference

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Kind is what a reference points at.
type Kind string

const (
	KindEntry      Kind = "ENTRY"
	KindHub        Kind = "HUB"
	KindCollection Kind = "COLLECTION"
	KindView       Kind = "VIEW"
	// KindPage is a knowledge page (M3).
	KindPage Kind = "PAGE"
	// KindCI is a configuration item of a hub's inventory (M6): `hubtask:ci/<id>`.
	KindCI Kind = "CI"
	// The kinds of the suite's later modules. A reference to one is valid today and resolves as
	// not available until the module that holds it exists.
	KindWhiteboard Kind = "WHITEBOARD"
	KindDashboard  Kind = "DASHBOARD"
	KindGoal       Kind = "GOAL"
	KindSprint     Kind = "SPRINT"
)

var kinds = []Kind{
	KindEntry, KindHub, KindCollection, KindView,
	KindPage, KindWhiteboard, KindDashboard, KindGoal, KindSprint, KindCI,
}

// Kinds are every kind a reference may name.
func Kinds() []Kind { return slices.Clone(kinds) }

// Valid reports whether the kind is one of the known ones.
func (k Kind) Valid() bool { return slices.Contains(kinds, k) }

// Viewable reports whether the kind draws as a live view rather than as a card.
func (k Kind) Viewable() bool {
	return k == KindView || k == KindDashboard || k == KindWhiteboard
}

// Strength is how a reference is drawn where it stands.
type Strength string

const (
	// Mention is an inline link with the object's live title, key and state.
	Mention Strength = "MENTION"
	// Card is the object with its key fields, actionable where the reader may act.
	Card Strength = "CARD"
	// Embed is a view drawn in place, with its own layout.
	Embed Strength = "EMBED"
)

// Valid reports whether the strength is one of the three.
func (s Strength) Valid() bool { return s == Mention || s == Card || s == Embed }

// MaxAnchorLength bounds an anchor: a heading's slug, a block's identifier.
const MaxAnchorLength = 64

var anchorPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Reference points at one object, and optionally at a place inside it.
type Reference struct {
	Kind   Kind
	ID     shared.ID
	Anchor string
}

// New checks a reference's shape. Whether the object exists, and whether the reader may see it,
// is the resolver's question - never this one's, so that a malformed reference and one out of
// reach cannot be told apart by their error.
func New(kind Kind, id shared.ID, anchor string) (Reference, error) {
	if !kind.Valid() {
		return Reference{}, invalid("/kind", "references.kind_unknown")
	}
	if id.IsZero() {
		return Reference{}, invalid("/id", "references.id_required")
	}
	anchor = strings.TrimSpace(anchor)
	if anchor != "" && !anchorPattern.MatchString(anchor) {
		return Reference{}, invalid("/anchor", "references.anchor_malformed")
	}
	return Reference{Kind: kind, ID: id, Anchor: anchor}, nil
}

// StrengthOf is how a reference marked as drawn in place (`!`) or inline is shown: a viewable
// kind in place is a live view, anything else in place a card, and inline always a mention.
func StrengthOf(kind Kind, inPlace bool) Strength {
	switch {
	case !inPlace:
		return Mention
	case kind.Viewable():
		return Embed
	default:
		return Card
	}
}

// Address is the reference as text writes it: `hubtask:<kind>/<id>` with `#<anchor>` when there
// is one. A Markdown link to the address is a mention, an image of it (`![](…)`) a card or a live
// view; the database trigger of migration 0221 reads the same grammar (Extract).
func (r Reference) Address() string {
	address := "hubtask:" + strings.ToLower(string(r.Kind)) + "/" + r.ID.String()
	if r.Anchor != "" {
		address += "#" + r.Anchor
	}
	return address
}

// Link is the reference as a mention in a text, labelled on one line. A bracket would end the
// label early and Extract would not read the reference, so the label drops them; a backslash would
// escape the closing bracket (addressPattern), so it is escaped itself.
func (r Reference) Link(label string) string {
	label = strings.Join(strings.Fields(strings.NewReplacer("[", "", "]", "", `\`, `\\`).Replace(label)), " ")
	return "[" + label + "](" + r.Address() + ")"
}

// Found is one reference in a text, with how it is drawn there.
type Found struct {
	Reference Reference
	Strength  Strength
}

// addressPattern is the grammar of a reference, the same as entry_references_of (migration 0472).
// An escape pair - a backslash before a character of specification.md §2.4's escape row - is a
// match of its own without a kind, so an escaped bracket neither starts nor ends a reference. In a
// label a backslash escapes any one character, a line end too: `(?s:.)`, as the trigger's `(?s)`
// and the web app's `[^]`. The label's bound, MaxLabelLength, is not written here: RE2 unrolls a
// bound into as many states, which took 13.9 s for 1 MiB of `[`, against 68 ms unbounded. Extract
// applies it instead (shortLabel), with the same result.
var addressPattern = regexp.MustCompile(
	"\\\\[*_~`\\[\\]()\\\\-]|" +
		`(!?)\[((?:[^\]\\]|\\(?s:.))*)\]\(hubtask:([a-z]+)/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})(?:#([A-Za-z0-9_-]{1,64}))?\)`)

// MaxLabelLength bounds a reference's label in units of the grammar: a character, or a backslash
// and the character it escapes. No title is longer (an item's is at most 500), and the bound keeps
// a backtracking reader, the web app's, linear: a label past it makes no reference
// (specification.md §2.4). The trigger and the web app write the same number.
const MaxLabelLength = 500

// MaxPerText bounds the references one text holds, so that a pasted list cannot turn one write
// into thousands of rows.
const MaxPerText = 200

// Extract finds the references a Markdown text holds, once each per object and anchor, the
// strongest drawing winning. A malformed address is text, not an error: a note may quote one.
func Extract(markdown string) []Found {
	if !strings.Contains(markdown, "hubtask:") {
		return nil
	}
	var found []Found
	index := map[Reference]int{}
	for _, match := range addressPattern.FindAllStringSubmatchIndex(markdown, -1) {
		if match[6] < 0 {
			continue
		}
		inPlace := match[3] > match[2]
		if units(markdown[match[4]:match[5]]) > MaxLabelLength {
			var short bool
			if inPlace, short = shortLabel(markdown, match[0], match[4], match[5]); !short {
				continue
			}
		}
		anchor := ""
		if match[10] >= 0 {
			anchor = markdown[match[10]:match[11]]
		}
		kind := Kind(strings.ToUpper(markdown[match[6]:match[7]]))
		id, err := shared.ParseID(strings.ToLower(markdown[match[8]:match[9]]))
		if err != nil {
			continue
		}
		ref, err := New(kind, id, anchor)
		if err != nil {
			continue
		}
		strength := StrengthOf(kind, inPlace)
		if at, seen := index[ref]; seen {
			if rank(strength) > rank(found[at].Strength) {
				found[at].Strength = strength
			}
			continue
		}
		if len(found) == MaxPerText {
			break
		}
		index[ref] = len(found)
		found = append(found, Found{Reference: ref, Strength: strength})
	}
	return found
}

func rank(s Strength) int {
	switch s {
	case Embed:
		return 2
	case Card:
		return 1
	}
	return 0
}

func invalid(path, code string) error {
	return shared.ErrValidation.WithDetail(code).WithFields(shared.FieldError{Path: path, Code: code})
}

// shortLabel answers where the bounded grammar finds a reference that the unbounded one found at
// from with a label too long, between label and end: the bounded one searches on from from+1, and
// every `[` it meets there reads a label that ends at the same `]` (end), so the first whose label
// is within MaxLabelLength is the reference, with its `!` or without. Escape pairs it meets are
// matches of their own, so a `[` right after a backslash is not met. ok is false where none is.
func shortLabel(text string, from, label, end int) (inPlace, ok bool) {
	remaining := units(text[label:end])
	boundary := label
	for at := from + 1; at < end; {
		switch {
		case text[at] == '\\' && at+1 < len(text) && strings.IndexByte("*_~`[]()\\-", text[at+1]) >= 0:
			at += 2
			continue
		case text[at] == '[' || (text[at] == '!' && at+1 < len(text) && text[at+1] == '['):
			start := at + 1
			if text[at] == '!' {
				start++
			}
			for boundary < start {
				boundary += unitWidth(text, boundary)
				remaining--
			}
			if boundary == start && remaining <= MaxLabelLength {
				return text[at] == '!', true
			}
		}
		_, width := utf8.DecodeRuneInString(text[at:])
		at += width
	}
	return false, false
}

// units counts a label's units as the grammar does: a character, or a backslash and the character
// after it.
func units(label string) int {
	n := 0
	for at := 0; at < len(label); at += unitWidth(label, at) {
		n++
	}
	return n
}

// unitWidth is the bytes of the unit at at: a character, or a backslash and the character after it.
func unitWidth(text string, at int) int {
	_, width := utf8.DecodeRuneInString(text[at:])
	if text[at] == '\\' && at+1 < len(text) {
		_, next := utf8.DecodeRuneInString(text[at+1:])
		width += next
	}
	return width
}
