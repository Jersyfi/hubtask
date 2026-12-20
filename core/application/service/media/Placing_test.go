// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"
	"errors"
	"slices"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/media"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// Placing a file at an entry or an inventory object: the placer uploaded it or reads a place that
// holds it, and an office file somebody else uploaded is placed as the placer's own copy where they
// change none of the places that hold it (UC-MED-06, UC-CNV-08 check 2).

// rights answers the read and the write question apart, and keeps the token scope each asked.
type rights struct {
	reads, writes bool
	scopes        []string
	// written are the paths each write question was asked along.
	written [][][]identity.Scope
}

func (r *rights) Permitted(
	_ context.Context, _ appshared.ActorContext, request access.Request, paths [][]identity.Scope,
) ([]bool, error) {
	r.scopes = append(r.scopes, request.TokenScope)
	may := r.writes
	if request.Permission == service.PermissionRead {
		may = r.reads
	} else {
		r.written = append(r.written, paths)
	}
	answer := make([]bool, len(paths))
	for i := range answer {
		answer[i] = may
	}
	return answer, nil
}

// copier copies as CopyFiles does: only a ready file.
type copier struct {
	asked   []shared.ID
	records *objects
}

var copiedID = shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")

func (c *copier) CopyOfficeFiles(
	_ context.Context, _ appshared.ActorContext, ids []shared.ID,
) (map[shared.ID]shared.ID, error) {
	c.asked = append(c.asked, ids...)
	if c.records != nil && c.records.stored[ids[0]].Status != domain.StatusReady {
		return nil, nil
	}
	return map[shared.ID]shared.ID{ids[0]: copiedID}, nil
}

// placingOn is an office file strangerA uploaded, held by a board in hubID.
func placingOn(may rights) (Placing, *objects, *rights, *copier) {
	host, _, _, _ := pageHeldDocument(false)
	records := host.Read.Objects.(*objects)
	records.pagesHolding = map[shared.ID][]shared.ID{}
	records.boards = map[shared.ID][]shared.ID{mintedID: {hubID}}
	permissions := &may
	host.Read.Reader = permissions
	copies := &copier{records: records}
	return Placing{Host: host, Copier: copies}, records, permissions, copies
}

func TestAFileIsPlacedAsItselfOrAsTheOwnCopy(t *testing.T) {
	tests := []struct {
		name     string
		may      rights
		prepare  func(*objects)
		want     shared.ID
		notFound bool
		// delivered places the file as the intake's own delivery of it.
		delivered bool
	}{
		{name: "read at no place that holds it", may: rights{}, notFound: true},
		{name: "read, changed at no place that holds it", may: rights{reads: true}, want: copiedID},
		{name: "changed at a place that holds it", may: rights{reads: true, writes: true}, want: mintedID},
		{name: "a picture read", may: rights{reads: true}, want: mintedID, prepare: func(o *objects) {
			object := o.stored[mintedID]
			object.FileName, object.ContentType = "plan.png", "image/png"
			o.stored[mintedID] = object
		}},
		{name: "the placer's own upload", may: rights{}, want: mintedID, prepare: func(o *objects) {
			o.stored[mintedID] = ownOffice(o.stored[mintedID], accountID)
			o.boards = map[shared.ID][]shared.ID{}
		}},
		{name: "a mail's file the intake delivers", may: rights{}, want: mintedID, delivered: true, prepare: func(o *objects) {
			o.stored[mintedID] = ownOffice(o.stored[mintedID], "")
			o.boards = map[shared.ID][]shared.ID{}
		}},
		// A mail's file whose last holder dropped it, or whose jumble entry went: nothing says it
		// is fresh, so it is placed only by a reader of a place that holds it.
		{name: "a mail's file whose holder was dropped", may: rights{}, notFound: true, prepare: func(o *objects) {
			o.stored[mintedID] = ownOffice(o.stored[mintedID], "")
			o.boards = map[shared.ID][]shared.ID{}
		}},
		{name: "a file of another workspace", may: rights{reads: true, writes: true}, notFound: true,
			prepare: func(o *objects) { delete(o.stored, mintedID) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			placing, records, permissions, copies := placingOn(tt.may)
			if tt.prepare != nil {
				tt.prepare(records)
			}
			ctx := t.Context()
			if tt.delivered {
				ctx = Delivering(ctx, []shared.ID{mintedID})
			}
			copying, copyErr := placing.Copies(ctx, actor(), mintedID)
			got, err := placing.Place(ctx, actor(), mintedID)
			if !errors.Is(copyErr, shared.ErrNotFound) == tt.notFound || copying != (tt.want == copiedID) {
				t.Errorf("Copies answered %v, %v", copying, copyErr)
			}
			if tt.notFound {
				if !errors.Is(err, shared.ErrNotFound) || len(copies.asked) != 0 {
					t.Fatalf("placed %q, %v, copied %v; want not found", got, err, copies.asked)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("placed %q, %v; want %q", got, err, tt.want)
			}
			if copied := len(copies.asked) > 0; copied != (tt.want == copiedID) {
				t.Errorf("copied %v", copies.asked)
			}
			// A placer's token carries no media scope; the questions are of the person's role.
			if slices.ContainsFunc(permissions.scopes, func(s string) bool { return s != "" }) {
				t.Errorf("asked with token scopes %q", permissions.scopes)
			}
		})
	}
}

func ownOffice(object domain.Object, uploader shared.ID) domain.Object {
	object.CreatedBy = uploader
	return object
}

// A copy that is wanted and not made refuses the placing: a file held for its scan is not copied,
// and putting the file itself would give the new place's writers the edit of a file they only read.
func TestAFileWhoseCopyIsNotMadeIsNotPlaced(t *testing.T) {
	placing, records, _, copies := placingOn(rights{reads: true})
	object := records.stored[mintedID]
	object.Status = domain.StatusPendingScan
	records.stored[mintedID] = object

	got, err := placing.Place(t.Context(), actor(), mintedID)
	if err == nil || shared.AsError(err).DetailCode != "media.not_ready" || len(copies.asked) != 1 {
		t.Fatalf("placed %q, %v, copy asked %v; want media.not_ready", got, err, copies.asked)
	}
}

// jumble answers whether a jumble entry lists the file.
type jumble bool

func (j jumble) HeldByJumble(context.Context, shared.ID) (bool, error) { return bool(j), nil }

// C-47: a mail's file a jumble entry lists is read at the workspace, as the jumble is; only the
// intake's own delivery of it is placed without the question, not a file whose entry went.
func TestAJumbleEntrysFileIsPlacedByItsReaders(t *testing.T) {
	for name, tc := range map[string]struct {
		may       rights
		listed    bool
		delivered bool
		notFound  bool
	}{
		"listed, no read at the workspace": {listed: true, notFound: true},
		"listed, read at the workspace":    {may: rights{reads: true}, listed: true},
		"the intake's own delivery":        {delivered: true},
		"its jumble entry gone":            {notFound: true},
	} {
		t.Run(name, func(t *testing.T) {
			placing, records, _, _ := placingOn(tc.may)
			records.stored[mintedID] = ownOffice(records.stored[mintedID], "")
			records.boards = map[shared.ID][]shared.ID{}
			placing.Jumble = jumble(tc.listed)
			ctx := t.Context()
			if tc.delivered {
				ctx = Delivering(ctx, []shared.ID{mintedID})
			}

			got, err := placing.Place(ctx, actor(), mintedID)
			if tc.notFound {
				if !errors.Is(err, shared.ErrNotFound) {
					t.Fatalf("placed %q, %v; want not found", got, err)
				}
				return
			}
			if err != nil || got != mintedID {
				t.Fatalf("placed %q, %v; want %q", got, err, mintedID)
			}
		})
	}
}

// Once an entry holds the file, editing it from the entry asks the right to change the entry - at
// its collection - and no other place that holds the file (UC-MED-06).
func TestAFileOnAnEntryIsEditedByTheEntrysRight(t *testing.T) {
	entry := shared.MustParseID("0192f000-0000-7000-8000-0000000000e7")
	placing, records, permissions, _ := placingOn(rights{reads: true, writes: true})
	records.refs[mintedID] = []repository.ItemRef{{ItemID: entry, CollectionID: collectionID}}
	holder := "item:" + entry.String()

	if _, err := placing.Host.StartEditing(t.Context(), actor(mediaRead, mediaWrite), mintedID, holder); err != nil {
		t.Fatalf("editing from the entry: %v", err)
	}
	want := []identity.Scope{
		identity.TenantScope(), identity.HubScope(hubID), identity.CollectionScope(collectionID),
	}
	asked := permissions.written
	if len(asked) != 1 || len(asked[0]) != 1 || !slices.Equal(asked[0][0], want) {
		t.Errorf("the edit right was asked along %v, want the entry's collection", permissions.written)
	}
}
