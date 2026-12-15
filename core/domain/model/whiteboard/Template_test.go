// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

func detailOf(err error) string {
	var e *shared.Error
	if errors.As(err, &e) {
		return e.DetailCode
	}
	return ""
}

// UC-CNV-12 check 1 and specification.md §7.1: a template's name is one line of 1 to 120
// characters, its description at most 500, and it holds at least one object.
func TestATemplatesNameDescriptionAndObjectsAreBounded(t *testing.T) {
	note := whiteboard.Scene{Elements: []whiteboard.Element{{ID: "n1", Kind: whiteboard.KindSticky, Width: 10, Height: 10}}}
	for _, tc := range []struct {
		name, description string
		scene             whiteboard.Scene
		want              string
	}{
		{name: "Sprint planning", description: "For the planning.\nTwo lines.", scene: note},
		{name: "  Sprint  ", scene: note},
		{name: strings.Repeat("a", 120), scene: note},
		{name: "", scene: note, want: "whiteboards.template_name_malformed"},
		{name: "   ", scene: note, want: "whiteboards.template_name_malformed"},
		{name: strings.Repeat("a", 121), scene: note, want: "whiteboards.template_name_malformed"},
		{name: "Two\nlines", scene: note, want: "whiteboards.template_name_malformed"},
		{name: "Nul\x00", scene: note, want: "whiteboards.template_name_malformed"},
		{name: "Plan", description: strings.Repeat("b", 501), scene: note, want: "whiteboards.template_description_too_long"},
		{name: "Plan", description: "Nul\x00", scene: note, want: "whiteboards.template_description_malformed"},
		{name: "Plan", scene: whiteboard.Scene{}, want: "whiteboards.template_empty"},
	} {
		got, err := whiteboard.NewTemplate(whiteboard.NewTemplateInput{
			ID: "0190a000-0000-7000-8000-0000000000f1", Name: tc.name, Description: tc.description, Scene: tc.scene,
			Now: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC),
		})
		if detailOf(err) != tc.want {
			t.Errorf("%q / %q: got %v, want %q", tc.name, tc.description, err, tc.want)
			continue
		}
		if tc.want == "" && (got.Name != strings.TrimSpace(tc.name) || got.Version != 1) {
			t.Errorf("%q: stored as %q, version %d", tc.name, got.Name, got.Version)
		}
	}
}

// A rename that changes nothing changes no field, so nothing is written and no version spent.
func TestATemplateChangedOnlyWhereItDiffers(t *testing.T) {
	now := time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
	template := whiteboard.Template{Name: "Retro", Description: "Every two weeks", Version: 3}
	same, other, empty := "Retro", "Retro, short", ""
	if _, fields, err := template.Changed(whiteboard.TemplateChange{Name: &same}, "", now, nil); err != nil || len(fields) != 0 {
		t.Errorf("the same name: %v %v", fields, err)
	}
	next, fields, err := template.Changed(whiteboard.TemplateChange{Name: &other, Description: &empty}, "", now, nil)
	if err != nil || len(fields) != 2 || next.Name != other || next.Description != "" || !next.UpdatedAt.Equal(now) {
		t.Errorf("a rename and a cleared description: %+v %v %v", next, fields, err)
	}
	blank := " "
	if _, _, err := template.Changed(whiteboard.TemplateChange{Name: &blank}, "", now, nil); detailOf(err) != "whiteboards.template_name_malformed" {
		t.Errorf("a blank name: %v", err)
	}
}
