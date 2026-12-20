// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/text"
)

// The bounds of a workspace's templates (specification.md §7.1).
const (
	MaxTemplates           = 200
	MaxTemplateName        = 120
	MaxTemplateDescription = 500
)

// The fields a template's change names, as the trail records them.
const (
	FieldTemplateName        = "name"
	FieldTemplateDescription = "description"
)

// Template is a workspace's own whiteboard template (UC-CNV-12): objects kept under a name for
// everyone who makes a board. It belongs to the workspace; a hub keeps none of its own.
type Template struct {
	ID          shared.ID
	TenantID    shared.ID
	Name        string
	Description string
	Scene       Scene
	CreatedBy   shared.ID
	CreatedAt   time.Time
	UpdatedBy   shared.ID
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Version     int
}

// NewTemplateInput is what a new template is made from.
type NewTemplateInput struct {
	ID          shared.ID
	TenantID    shared.ID
	Name        string
	Description string
	Scene       Scene
	CreatedBy   shared.ID
	Now         time.Time
	Text        text.Normalizer
}

// NewTemplate checks a template's name, description and objects: a template holds at least one
// object, so that a board made from it is not an empty one under another name.
func NewTemplate(in NewTemplateInput) (Template, error) {
	name, err := CheckTemplateName(in.Name, in.Text)
	if err != nil {
		return Template{}, err
	}
	description, err := CheckTemplateDescription(in.Description, in.Text)
	if err != nil {
		return Template{}, err
	}
	if len(in.Scene.Elements) == 0 {
		return Template{}, invalid("/elements", "whiteboards.template_empty")
	}
	return Template{
		ID: in.ID, TenantID: in.TenantID, Name: name, Description: description, Scene: in.Scene,
		CreatedBy: in.CreatedBy, CreatedAt: in.Now, UpdatedBy: in.CreatedBy, UpdatedAt: in.Now, Version: 1,
	}, nil
}

// TemplateChange is a rename or a new description; a nil member is left alone.
type TemplateChange struct {
	Name        *string
	Description *string
}

// IsEmpty answers whether the change names nothing.
func (c TemplateChange) IsEmpty() bool { return c.Name == nil && c.Description == nil }

// Changed answers the template after the change and the fields it changed; a change that changes
// nothing answers no fields, and the caller writes nothing.
func (t Template) Changed(change TemplateChange, by shared.ID, now time.Time, form text.Normalizer) (Template, []string, error) {
	next, fields := t, []string{}
	if change.Name != nil {
		name, err := CheckTemplateName(*change.Name, form)
		if err != nil {
			return Template{}, nil, err
		}
		if name != t.Name {
			next.Name, fields = name, append(fields, FieldTemplateName)
		}
	}
	if change.Description != nil {
		description, err := CheckTemplateDescription(*change.Description, form)
		if err != nil {
			return Template{}, nil, err
		}
		if description != t.Description {
			next.Description, fields = description, append(fields, FieldTemplateDescription)
		}
	}
	if len(fields) > 0 {
		next.UpdatedBy, next.UpdatedAt = by, now
	}
	return next, fields, nil
}

// CheckTemplateName brings a template's name to its stored form: normal form C, trimmed, one line,
// 1 to 120 characters.
func CheckTemplateName(raw string, form text.Normalizer) (string, error) {
	name, err := shared.NFC(strings.TrimSpace(raw), form)
	if err != nil {
		return "", err
	}
	if name == "" || utf8.RuneCountInString(name) > MaxTemplateName || strings.ContainsAny(name, "\r\n\x00") {
		return "", invalid("/name", "whiteboards.template_name_malformed").
			WithParams(map[string]string{"maximum": strconv.Itoa(MaxTemplateName)})
	}
	return name, nil
}

// CheckTemplateDescription brings a description to its stored form: normal form C, trimmed, at most
// 500 characters, lines allowed; NUL is refused as the name refuses it, since nothing stores it.
func CheckTemplateDescription(raw string, form text.Normalizer) (string, error) {
	description, err := shared.NFC(strings.TrimSpace(raw), form)
	if err != nil {
		return "", err
	}
	if strings.Contains(description, "\x00") {
		return "", invalid("/description", "whiteboards.template_description_malformed")
	}
	if utf8.RuneCountInString(description) > MaxTemplateDescription {
		return "", invalid("/description", "whiteboards.template_description_too_long").
			WithParams(map[string]string{"maximum": strconv.Itoa(MaxTemplateDescription)})
	}
	return description, nil
}
