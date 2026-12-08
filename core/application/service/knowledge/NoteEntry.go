// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"strings"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// The catalogue names of a note and an entry, and the entry use cases they call.
const (
	MakeEntryFromNoteName   = "MakeEntryFromNote"
	WriteNoteAboutEntryName = "WriteNoteAboutEntry"

	createWorkItemName              = "CreateWorkItem"
	getWorkItemName                 = "GetWorkItem"
	itemCreatedAction  audit.Action = "item.created"
	itemTarget                      = "item"
)

// Catalogue is the slice of the use case registry a note and an entry need: an entry is created
// and read by its own use cases, as the same actor, so that their rights are asked there (rule 2).
type Catalogue interface {
	Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error)
}

// MakeEntryFromNote makes an entry from a note: its title, and its text with a line pointing at the
// note as the entry's notes. The note is not written, so its reader need not be its writer; it lists
// the entry among its backlinks through that line.
type MakeEntryFromNote struct {
	Space     Space
	Catalogue Catalogue
}

// MakeEntryCommand names the note and where the entry goes.
type MakeEntryCommand struct {
	PageID       shared.ID
	CollectionID shared.ID
	ParentID     shared.ID
	Level        string
	Type         string
}

// Execute makes the entry and answers it as CreateWorkItem does.
func (h MakeEntryFromNote) Execute(ctx context.Context, actor appshared.ActorContext, cmd MakeEntryCommand) (usecase.Output, error) {
	page, err := h.Space.readable(ctx, actor, cmd.PageID, PageReadAction)
	if err != nil {
		return nil, err
	}
	kind := strings.TrimSpace(cmd.Type)
	if kind == "" {
		kind = "TASK"
	}
	link := reference.Reference{Kind: reference.KindPage, ID: page.ID}.Link(page.Title)
	in := usecase.Input{"type": kind, "title": page.Title, "notes": strings.TrimSpace(link + "\n\n" + page.Body)}
	if !cmd.CollectionID.IsZero() {
		in["collection_id"] = cmd.CollectionID.String()
	}
	if !cmd.ParentID.IsZero() {
		in["parent_id"] = cmd.ParentID.String()
	}
	if level := strings.TrimSpace(cmd.Level); level != "" {
		in["level"] = level
	}
	return h.Catalogue.Invoke(ctx, createWorkItemName, actor, in)
}

// WriteNoteAboutEntry writes a note whose first line points at an entry; the entry is read, never
// written, and lists the note among its backlinks through that line.
type WriteNoteAboutEntry struct {
	Space     Space
	Catalogue Catalogue
}

// WriteNoteCommand names the entry, and the hub and title of the note.
type WriteNoteCommand struct {
	ItemID shared.ID
	HubID  shared.ID
	Title  string
}

// Execute writes the note through CreatePage, which asks WRITE_ITEMS on the hub.
func (h WriteNoteAboutEntry) Execute(ctx context.Context, actor appshared.ActorContext, cmd WriteNoteCommand) (domain.Page, error) {
	entry, err := h.Catalogue.Invoke(ctx, getWorkItemName, actor, usecase.Input{"item_id": cmd.ItemID.String()})
	if err != nil {
		return domain.Page{}, err
	}
	if entry["deleted_at"] != nil {
		return domain.Page{}, shared.ErrNotFound.WithDetail("items.not_found").
			WithParams(map[string]string{"item_id": cmd.ItemID.String()})
	}
	hubID := cmd.HubID
	if hubID.IsZero() {
		if hubID, err = h.hubOf(ctx, actor, entry.String("collection_id")); err != nil {
			return domain.Page{}, err
		}
	}
	title := strings.TrimSpace(cmd.Title)
	if title == "" {
		title = entry.String("title")
	}
	body := reference.Reference{Kind: reference.KindEntry, ID: cmd.ItemID}.Link(entry.String("title")) + "\n"
	return CreatePage{Space: h.Space}.Execute(ctx, actor, CreatePageCommand{HubID: hubID, Title: title, Body: &body})
}

// hubOf is the hub the entry's collection stands in.
func (h WriteNoteAboutEntry) hubOf(ctx context.Context, actor appshared.ActorContext, collection string) (shared.ID, error) {
	id, err := shared.ParseID(collection)
	if err != nil {
		return "", shared.ErrInternal.WithDetail("pages.entry_incomplete").WithCause(err)
	}
	var hubID shared.ID
	err = h.Space.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		container, err := h.Space.Containers.Find(ctx, id)
		hubID = container.ParentID
		return err
	})
	return hubID, err
}

// Descriptor is the catalogue entry.
func (h MakeEntryFromNote) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: MakeEntryFromNoteName, Permission: service.PermissionRead,
		Summary: "Makes an entry from a note: the note's title, and its text below a line pointing at " +
			"the note as the entry's notes, created through CreateWorkItem with the collection's " +
			"rights and ladder checked there. The note is kept unchanged and lists the entry among " +
			"its backlinks.",
		SideEffects: "Creates the entry and its audit entry, as CreateWorkItem does.",
		TokenScope:  pagesWrite,
		Input: []usecase.Field{
			{Name: "page_id", Kind: usecase.KindID, Required: true, Description: "The note."},
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection the entry joins."},
			{Name: "parent_id", Kind: usecase.KindID, Description: "The entry it sits under, in that collection."},
			{Name: "level", Kind: usecase.KindString, Description: "The key of a level of the collection's ladder."},
			{
				Name: "type", Kind: usecase.KindString, Enum: []string{"TASK", "WORK_PACKAGE", "ACTIVITY"},
				Description: "The entry's shape. TASK when absent.",
			},
		},
		Audit: usecase.AuditDeclaration{Action: itemCreatedAction, TargetType: itemTarget, Severity: audit.SeverityInfo, Required: true},
		Activity: usecase.ActivityDeclaration{
			Exempt: "The entry create inside writes the entry's first history step.",
		},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			ids := map[string]shared.ID{}
			for _, field := range []string{"page_id", "collection_id", "parent_id"} {
				id, err := optionalID(in, field)
				if err != nil {
					return nil, err
				}
				ids[field] = id
			}
			return h.Execute(ctx, actor, MakeEntryCommand{
				PageID: ids["page_id"], CollectionID: ids["collection_id"], ParentID: ids["parent_id"],
				Level: in.String("level"), Type: in.String("type"),
			})
		}),
	}, base)
}

// Descriptor is the catalogue entry.
func (h WriteNoteAboutEntry) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: WriteNoteAboutEntryName, Permission: service.PermissionWriteItems,
		Summary: "Writes a note about an entry: its first line points at the entry, which lists the " +
			"note among its backlinks. In the entry's hub unless another is named; READ on the " +
			"entry, and WRITE_ITEMS on the hub asked by CreatePage. The entry is not changed.",
		SideEffects: "Writes the note, its first version and an audit entry, as CreatePage does.",
		TokenScope:  pagesWrite,
		Input: []usecase.Field{
			{Name: "item_id", Kind: usecase.KindID, Required: true, Description: "The entry."},
			{Name: "hub_id", Kind: usecase.KindID, Description: "The hub the note joins; the entry's own when absent."},
			{Name: "title", Kind: usecase.KindString, Description: "The note's title; the entry's when absent."},
		},
		Audit: usecase.AuditDeclaration{Action: PageCreatedAction, TargetType: pageTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			ids := map[string]shared.ID{}
			for _, field := range []string{"item_id", "hub_id"} {
				id, err := optionalID(in, field)
				if err != nil {
					return nil, err
				}
				ids[field] = id
			}
			page, err := h.Execute(ctx, actor, WriteNoteCommand{ItemID: ids["item_id"], HubID: ids["hub_id"], Title: in.String("title")})
			if err != nil {
				return nil, err
			}
			return PageOutput(page, true, h.Space.Clock.Now()), nil
		}),
	}, base)
}
