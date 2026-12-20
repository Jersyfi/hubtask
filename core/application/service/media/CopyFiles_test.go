// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"
	"errors"
	"testing"
	"time"

	domain "github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// counted mints identifiers one after another.
type counted struct{ n int }

func (c *counted) NewID() shared.ID {
	c.n++
	return shared.MustParseID("0192f000-0000-7000-8000-0000000c" + string(rune('0'+c.n/10)) + string(rune('0'+c.n%10)) + "00")
}

func copyHarness() (CopyFiles, *objects, *store, map[string]shared.ID) {
	records, bytes := newObjects(), newStore()
	files := map[string]shared.ID{
		"offer.docx": shared.MustParseID("0192f000-0000-7000-8000-0000000000f1"),
		"logo.png":   shared.MustParseID("0192f000-0000-7000-8000-0000000000f2"),
		"draft.xlsx": shared.MustParseID("0192f000-0000-7000-8000-0000000000f3"),
		"gone.pptx":  shared.MustParseID("0192f000-0000-7000-8000-0000000000f4"),
	}
	types := map[string]string{
		"offer.docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"logo.png":   "image/png",
		"draft.xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"gone.pptx":  "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	}
	for name, id := range files {
		object := domain.Object{
			ID: id, TenantID: tenantID, StorageKey: domain.StorageKeyFor(tenantID, id), FileName: name,
			ContentType: types[name], ByteSize: int64(len(name)), Usage: domain.UsageAttachment,
			Status: domain.StatusReady, RefCount: 2, CreatedBy: strangerA, CreatedAt: now.Add(-time.Hour),
		}
		switch name {
		case "draft.xlsx":
			object.Status = domain.StatusPending
		case "gone.pptx":
			at := now
			object.DeletedAt = &at
		}
		records.stored[id] = object
		bytes.content[object.StorageKey] = []byte(name)
	}
	return CopyFiles{
		Objects: records, Store: bytes, UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now), IDs: &counted{},
	}, records, bytes, files
}

// specification §7.1: a template keeps its own copy of each office file - the same bytes, a ready
// attachment of the person copying - and shares its pictures; a file not ready or marked for
// removal is not copied.
func TestOnlyAnOfficeFileIsCopiedAsTheCallersOwn(t *testing.T) {
	copier, records, bytes, files := copyHarness()
	copies, err := copier.CopyOfficeFiles(t.Context(), actor(mediaRead, mediaWrite), []shared.ID{
		files["offer.docx"], files["logo.png"], files["draft.xlsx"], files["gone.pptx"],
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(copies) != 1 {
		t.Fatalf("copied %v, want the office file alone", copies)
	}
	copied, ok := records.stored[copies[files["offer.docx"]]]
	if !ok || copied.ID == files["offer.docx"] {
		t.Fatalf("the copy %+v", copied)
	}
	if copied.Status != domain.StatusReady || copied.Usage != domain.UsageAttachment || copied.CreatedBy != accountID ||
		copied.FileName != "offer.docx" || copied.TenantID != tenantID || !copied.CreatedAt.Equal(now) ||
		copied.CopiedFrom != files["offer.docx"] {
		t.Errorf("the copy's record %+v", copied)
	}
	if copied.StorageKey == records.stored[files["offer.docx"]].StorageKey || string(bytes.content[copied.StorageKey]) != "offer.docx" {
		t.Errorf("the copy's bytes under %q: %q", copied.StorageKey, bytes.content[copied.StorageKey])
	}
	if got := string(bytes.content[records.stored[files["offer.docx"]].StorageKey]); got != "offer.docx" {
		t.Errorf("the original's bytes changed: %q", got)
	}
}

// multi-tenancy.md §4: the copies count against the workspace's storage, as uploads do; a refusal
// stores nothing.
func TestCopiesPastTheStorageCeilingAreRefused(t *testing.T) {
	copier, records, bytes, files := copyHarness()
	copier.Quota = storageQuotaFake{refused: shared.ErrValidation.WithDetail("capacity.media_bytes")}
	before := len(records.stored)
	if _, err := copier.CopyOfficeFiles(t.Context(), actor(mediaRead, mediaWrite), []shared.ID{files["offer.docx"]}); detail(err) != "capacity.media_bytes" {
		t.Fatalf("past the ceiling: %v", err)
	}
	if len(records.stored) != before {
		t.Fatalf("stored %d records past the ceiling", len(records.stored)-before)
	}
	for _, put := range bytes.puts {
		if _, kept := bytes.content[put.Key]; kept {
			t.Errorf("the copied bytes under %q are kept past the ceiling", put.Key)
		}
	}
}

// readOnlyMarked is a unit of work whose read-only transactions refuse a write, as PostgreSQL's do.
type readOnlyMarked struct{ unitOfWork }

type readOnlyKey struct{}

func (u *readOnlyMarked) WithinReadOnly(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	return u.unitOfWork.WithinReadOnly(context.WithValue(ctx, readOnlyKey{}, true), scope, fn)
}

// writingQuota writes when it admits, as the guard clears a standing crossing of the ceiling.
type writingQuota struct{}

func (writingQuota) MediaBytes(ctx context.Context, _ string, _ int64) error {
	if ctx.Value(readOnlyKey{}) != nil {
		return errors.New("cannot execute UPDATE in a read-only transaction")
	}
	return nil
}

// multi-tenancy.md §4: the ceiling may write when it admits - a crossing it had marked is cleared -
// so it is asked in the transaction that writes the copies, not in a read-only one.
func TestTheStorageCeilingIsAskedWhereTheCopiesAreWritten(t *testing.T) {
	copier, records, _, files := copyHarness()
	copier.UnitOfWork = &readOnlyMarked{}
	copier.Quota = writingQuota{}
	copies, err := copier.CopyOfficeFiles(t.Context(), actor(mediaRead, mediaWrite), []shared.ID{files["offer.docx"]})
	if err != nil {
		t.Fatalf("a ceiling that writes as it admits: %v", err)
	}
	if _, ok := records.stored[copies[files["offer.docx"]]]; !ok {
		t.Fatalf("no copy stored: %v", copies)
	}
}
