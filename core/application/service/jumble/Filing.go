// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package jumble

import (
	"context"
	"strings"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/jumble"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const (
	// FileJumbleEntryAsNoteName is the catalogue name of the filing.
	FileJumbleEntryAsNoteName = "FileJumbleEntryAsNote"
	createPageName            = "CreatePage"

	// EntryFiledAction is the settlement that made a note of an entry.
	EntryFiledAction audit.Action = "jumble.filed"
)

// FileJumbleEntryAsNote files a captured line as a note in a hub.
//
// The page write goes through CreatePage as the same actor, so the hub's rights are asked there
// (rule 2); this use case owns the settlement, as ConvertJumbleEntry does for an item. The entry
// names the note by its target page, and the note carries the captured text; a jumble entry is no
// object a reference can name.
type FileJumbleEntryAsNote struct {
	Writer    Writer
	Catalogue Catalogue
}

// FileCommand names the entry, the hub and the note's title.
type FileCommand struct {
	EntryID shared.ID
	HubID   shared.ID
	Title   string
}

// Execute files.
func (h FileJumbleEntryAsNote) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd FileCommand,
) (domain.Entry, error) {
	w := h.Writer
	if cmd.HubID.IsZero() {
		return domain.Entry{}, shared.ErrValidation.
			WithDetail("jumble.destination_required").
			WithFields(shared.FieldError{Path: "/hub_id", Code: "jumble.destination_required"})
	}
	if err := w.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionWriteItems,
		Path:       []identity.Scope{identity.TenantScope()},
		Action:     EntryFiledAction,
		TokenScope: itemsWriteScope,
		TargetType: entryTarget,
		TargetID:   cmd.EntryID,
	}); err != nil {
		return domain.Entry{}, err
	}

	now := w.Clock.Now()
	var filed domain.Entry
	err := w.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		entry, err := w.Entries.Find(ctx, cmd.EntryID)
		if err != nil {
			return err
		}
		// Refused before the page is written, so a settled entry leaves no note behind; Settle
		// below still decides a race.
		if entry.Status != domain.StatusNew {
			return shared.ErrConflict.
				WithDetail("jumble.entry_settled").
				WithParams(map[string]string{"status": string(entry.Status)})
		}
		title, err := titleFor(entry, cmd.Title)
		if err != nil {
			return err
		}
		input := usecase.Input{"hub_id": cmd.HubID.String(), "title": title}
		if body := textOf(entry); body != "" {
			input["body"] = body
		}
		out, err := h.Catalogue.Invoke(ctx, createPageName, actor, input)
		if err != nil {
			return err
		}
		pageID, err := shared.ParseID(out.String("id"))
		if err != nil {
			return shared.ErrInternal.WithDetail("jumble.entry_incomplete").WithCause(err)
		}
		if filed, err = entry.FileAsNote(pageID, now); err != nil {
			return err
		}
		decided, err := w.Entries.Settle(ctx, filed)
		if err != nil {
			return err
		}
		if !decided {
			return shared.ErrConflict.
				WithDetail("jumble.entry_settled").
				WithParams(map[string]string{"entry_id": entry.ID.String()})
		}
		return w.announceFiling(ctx, filed, cmd.HubID,
			event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now)
	})
	if err != nil {
		return domain.Entry{}, err
	}

	w.record(ctx, actor, EntryFiledAction, filed, now)
	return filed, nil
}

// textOf is what an entry said: a mail without the quoted reply and with its sender above it, as
// a conversion writes it into an item's notes; any other arrival as it came.
func textOf(entry domain.Entry) string {
	if entry.Channel != domain.ChannelEmail {
		return strings.TrimSpace(entry.RawBody)
	}
	text := strings.TrimSpace(domain.CutQuotedReply(entry.RawBody))
	if entry.Sender != "" {
		text = strings.TrimSpace("From: " + entry.Sender + "\n\n" + text)
	}
	return text
}

// announceFiling publishes jumble.entry_filed beside the settlement.
func (w Writer) announceFiling(
	ctx context.Context, entry domain.Entry, hubID shared.ID, actor event.Actor, now time.Time,
) error {
	if w.Events == nil {
		return nil
	}
	envelope, err := event.NewJumbleEntryFiled(w.IDs.NewID(), entry, hubID, actor, now, event.Cause{})
	if err != nil {
		return err
	}
	return w.Events.Append(ctx, envelope)
}

// Descriptor is the catalogue entry.
func (h FileJumbleEntryAsNote) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       FileJumbleEntryAsNoteName,
		Permission: service.PermissionWriteItems,
		Summary: "Files a jumble entry as a note in a hub - through the same use case a plain " +
			"note goes through, with the hub's rights checked there - names the note on the " +
			"entry, settles the entry as PROCESSED and announces jumble.entry_filed. Exactly once, " +
			"as a conversion.",
		SideEffects: "Writes the note, settles the entry, publishes the event, and writes audit " +
			"entries for both halves.",
		TokenScope: itemsWriteScope,
		Input: []usecase.Field{
			{Name: "entry_id", Kind: usecase.KindID, Required: true, Description: "Which entry."},
			{Name: "hub_id", Kind: usecase.KindID, Required: true, Description: "The hub the note joins."},
			{
				Name: "title", Kind: usecase.KindString,
				Description: "The note's title. Defaults to the entry's subject, then to the " +
					"first line of its body; required for an entry with no text.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: EntryFiledAction, TargetType: entryTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "A note carries no activity stream; the page create writes the note's audit " +
				"entry and first version.",
		},
		Handler: usecase.HandlerFunc(func(
			ctx context.Context, actor appshared.ActorContext, in usecase.Input,
		) (usecase.Output, error) {
			entryID, err := in.ID("entry_id")
			if err != nil {
				return nil, err
			}
			hubID, err := in.ID("hub_id")
			if err != nil {
				return nil, err
			}
			entry, err := h.Execute(ctx, actor, FileCommand{
				EntryID: entryID, HubID: hubID, Title: in.String("title"),
			})
			if err != nil {
				return nil, err
			}
			return entryOutput(entry), nil
		}),
	}
}
