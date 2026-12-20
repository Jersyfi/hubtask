// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// A board's words that hold a zero byte are refused as malformed: the database cannot store one,
// and the write would fail as unavailable - an error a client retries for ever.
func TestWordsHoldingAZeroByteAreRefused(t *testing.T) {
	code := func(err error) string {
		var e *shared.Error
		if errors.As(err, &e) {
			return e.DetailCode
		}
		return ""
	}
	if _, err := whiteboard.CheckTitle("Retro\x00", nil); code(err) != "whiteboards.title_malformed" {
		t.Errorf("a title: %v", err)
	}
	if _, err := whiteboard.CheckVersionName("Before\x00", nil); code(err) != "whiteboards.version_name_malformed" {
		t.Errorf("a version's name: %v", err)
	}
	_, err := whiteboard.NewComment(whiteboard.NewCommentInput{
		ID: "0190a000-0000-7000-8000-0000000000e1", TenantID: entryID, BoardID: boardID, AuthorID: commenter,
		Body: "Why\x00 here?", Now: time.Date(2026, 10, 30, 9, 0, 0, 0, time.UTC),
	})
	if code(err) != "whiteboards.comment_malformed" {
		t.Errorf("a comment: %v", err)
	}
}

// UC-CNV-10 check 3: a board stands under a page of its own hub, never under another board.
func TestCheckParent(t *testing.T) {
	hub, other := shared.ID("0190a5f0-0000-7000-8000-0000000000a1"), shared.ID("0190a5f0-0000-7000-8000-0000000000a2")
	cases := []struct {
		name   string
		parent whiteboard.ParentCandidate
		code   string
	}{
		{"a page of the same hub", whiteboard.ParentCandidate{HubID: hub}, ""},
		{"a page of another hub", whiteboard.ParentCandidate{HubID: other}, "whiteboards.parent_other_space"},
		{"a board", whiteboard.ParentCandidate{IsBoard: true, HubID: hub}, "whiteboards.no_children"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := whiteboard.CheckParent(hub, c.parent)
			if c.code == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if err == nil || shared.AsError(err).DetailCode != c.code {
				t.Fatalf("error %v, want %s", err, c.code)
			}
		})
	}
}

// UC-CNV-01 check 32: a board's background is one of three, and any other value is refused with
// its own code.
func TestParseBackground(t *testing.T) {
	cases := []struct {
		raw  string
		want whiteboard.Background
		code string
	}{
		{"DOTS", whiteboard.BackgroundDots, ""},
		{"LINES", whiteboard.BackgroundLines, ""},
		{"NONE", whiteboard.BackgroundNone, ""},
		{"", "", "whiteboards.background_invalid"},
		{"dots", "", "whiteboards.background_invalid"},
		{"GRID", "", "whiteboards.background_invalid"},
	}
	for _, c := range cases {
		t.Run(c.raw, func(t *testing.T) {
			got, err := whiteboard.ParseBackground(c.raw)
			if c.code == "" {
				if err != nil || got != c.want {
					t.Fatalf("%q: %q, %v", c.raw, got, err)
				}
				return
			}
			e := shared.AsError(err)
			if err == nil || e.DetailCode != c.code || len(e.Fields) != 1 || e.Fields[0].Path != "/background" {
				t.Fatalf("%q: error %v, want %s at /background", c.raw, err, c.code)
			}
		})
	}
}

// UC-CNV-01 check 32: a change of background answers the field background where it differs and
// nothing where it is the same; the title and the objects stay.
func TestChangedSetsTheBackground(t *testing.T) {
	by, now := shared.ID("0190a5f0-0000-7000-8000-0000000000b1"), time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC)
	scene := whiteboard.Scene{Elements: []whiteboard.Element{{ID: "s1", Kind: whiteboard.KindSticky, Width: 10, Height: 10}}}
	board := whiteboard.Board{Title: "Retro", Scene: scene, Background: whiteboard.BackgroundDots}
	lines, dots := whiteboard.BackgroundLines, whiteboard.BackgroundDots
	cases := []struct {
		name   string
		to     *whiteboard.Background
		want   whiteboard.Background
		fields []string
	}{
		{"a new value", &lines, whiteboard.BackgroundLines, []string{whiteboard.FieldBackground}},
		{"the same value", &dots, whiteboard.BackgroundDots, []string{}},
		{"none named", nil, whiteboard.BackgroundDots, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next, fields, err := board.Changed(whiteboard.Change{Background: c.to}, by, now, nil)
			if err != nil {
				t.Fatal(err)
			}
			if next.Background != c.want || len(fields) != len(c.fields) || (len(fields) == 1 && fields[0] != c.fields[0]) {
				t.Fatalf("background %q, fields %v; want %q, %v", next.Background, fields, c.want, c.fields)
			}
			if next.Title != "Retro" || !next.Scene.Equal(scene) {
				t.Fatalf("the title or the objects changed: %q, %v", next.Title, next.Scene)
			}
		})
	}
}

// UC-CNV-01 check 36: the five colours parse; anything else is refused at /background_color.
func TestParseBackgroundColor(t *testing.T) {
	cases := []struct {
		raw  string
		want whiteboard.BackgroundColor
		code string
	}{
		{"DEFAULT", whiteboard.BackgroundColorDefault, ""},
		{"AMBER", whiteboard.BackgroundColorAmber, ""},
		{"BLUE", whiteboard.BackgroundColorBlue, ""},
		{"GREEN", whiteboard.BackgroundColorGreen, ""},
		{"VIOLET", whiteboard.BackgroundColorViolet, ""},
		{"", "", "whiteboards.background_color_invalid"},
		{"amber", "", "whiteboards.background_color_invalid"},
		{"RED", "", "whiteboards.background_color_invalid"},
		{"PAPER", "", "whiteboards.background_color_invalid"},
	}
	for _, c := range cases {
		t.Run(c.raw, func(t *testing.T) {
			got, err := whiteboard.ParseBackgroundColor(c.raw)
			if c.code == "" {
				if err != nil || got != c.want {
					t.Fatalf("%q: %q, %v", c.raw, got, err)
				}
				return
			}
			e := shared.AsError(err)
			if err == nil || e.DetailCode != c.code || len(e.Fields) != 1 || e.Fields[0].Path != "/background_color" {
				t.Fatalf("%q: error %v, want %s at /background_color", c.raw, err, c.code)
			}
		})
	}
}

// UC-CNV-01 check 36: a change of colour answers the field background_color where it differs and
// nothing where it is the same; the title, the objects and the background stay.
func TestChangedSetsTheBackgroundColor(t *testing.T) {
	by, now := shared.ID("0190a5f0-0000-7000-8000-0000000000b1"), time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	scene := whiteboard.Scene{Elements: []whiteboard.Element{{ID: "s1", Kind: whiteboard.KindSticky, Width: 10, Height: 10}}}
	board := whiteboard.Board{Title: "Retro", Scene: scene, Background: whiteboard.BackgroundLines, BackgroundColor: whiteboard.BackgroundColorDefault}
	amber, plain := whiteboard.BackgroundColorAmber, whiteboard.BackgroundColorDefault
	cases := []struct {
		name   string
		to     *whiteboard.BackgroundColor
		want   whiteboard.BackgroundColor
		fields []string
	}{
		{"a new value", &amber, whiteboard.BackgroundColorAmber, []string{whiteboard.FieldBackgroundColor}},
		{"the same value", &plain, whiteboard.BackgroundColorDefault, []string{}},
		{"none named", nil, whiteboard.BackgroundColorDefault, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next, fields, err := board.Changed(whiteboard.Change{BackgroundColor: c.to}, by, now, nil)
			if err != nil {
				t.Fatal(err)
			}
			if next.BackgroundColor != c.want || len(fields) != len(c.fields) || (len(fields) == 1 && fields[0] != c.fields[0]) {
				t.Fatalf("colour %q, fields %v; want %q, %v", next.BackgroundColor, fields, c.want, c.fields)
			}
			if next.Title != "Retro" || !next.Scene.Equal(scene) || next.Background != whiteboard.BackgroundLines {
				t.Fatalf("the title, the objects or the background changed: %q, %v, %q", next.Title, next.Scene, next.Background)
			}
		})
	}
}
