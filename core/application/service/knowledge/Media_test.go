// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

var (
	annasPicture = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c201")
	privatePic   = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c202")
	pendingPic   = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c203")
	annasFile    = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c204")
)

// uploads are Anna's two pictures and Bert's upload not confirmed; which pages hold them is the
// store's.
type uploads struct{ store *store }

func (uploads) Find(_ context.Context, id shared.ID) (media.Object, error) {
	switch id {
	case annasPicture, privatePic:
		return media.Object{ID: id, Status: media.StatusReady, CreatedBy: anna, ContentType: "image/png"}, nil
	case annasFile:
		return media.Object{ID: id, Status: media.StatusReady, CreatedBy: anna, ContentType: "application/pdf"}, nil
	case pendingPic:
		return media.Object{ID: id, Status: media.StatusPending, CreatedBy: bert}, nil
	}
	return media.Object{}, shared.ErrNotFound.WithDetail("media.not_found")
}

func (u uploads) ReferencingPages(_ context.Context, id shared.ID) ([]shared.ID, error) {
	var out []shared.ID
	for page, held := range u.store.media {
		for _, object := range held {
			if object == id && !u.store.pages[page].IsTrashed() {
				out = append(out, page)
			}
		}
	}
	return out, nil
}

// UC-DOC-14 check 1: a writer attaches their own upload to a page, and the trail names it.
// UC-DOC-14 check 2: a picture a page they may read holds is attached too (copied between pages);
// one only a page out of reach holds, an unconfirmed upload or none at all is not found, and
// somebody who may not write in the page's hub attaches nothing.
func TestAPictureIsAttachedToAPage(t *testing.T) {
	f := newFixture()
	f.space.Media = uploads{store: f.store}
	ctx := context.Background()
	page := f.create(t, anna, hub, "", "Handbook", "")
	if _, err := (AttachPageMedia{Space: f.space}).Descriptor().Handler.Invoke(ctx, as(anna),
		usecase.Input{"page_id": page.ID.String(), "media_id": annasPicture.String()}); err != nil {
		t.Fatal(err)
	}
	if got := f.store.media[page.ID]; len(got) != 1 || got[0] != annasPicture {
		t.Fatalf("held %v", got)
	}
	if last := f.trail.entries[len(f.trail.entries)-1]; last.Action != PageMediaAttachedAction {
		t.Fatalf("recorded %v", last.Action)
	}
	secret := f.create(t, anna, private, "", "Notes", "")
	if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(anna), secret.ID, privatePic); err != nil {
		t.Fatal(err)
	}

	other := f.create(t, bert, hub, "", "Copy", "")
	if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(bert), other.ID, annasPicture); err != nil {
		t.Errorf("a picture a readable page holds: %v", err)
	}
	for _, c := range []struct {
		name   string
		object shared.ID
	}{
		{"a picture only a private page holds", privatePic},
		{"an upload not confirmed", pendingPic},
		{"no upload at all", shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c299")},
	} {
		if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(bert), other.ID, c.object); code(err) != "pages.media_not_found" {
			t.Errorf("%s: got %v", c.name, err)
		}
	}
	if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(bert), secret.ID, annasPicture); code(err) == "" {
		t.Error("somebody outside the private hub attached a file to its page")
	}
}

// UC-DOC-14 check 3: whoever reads a page holding a picture reads the picture - by the hub, or by
// a share alone -, and a restriction that keeps somebody from the page keeps them from it too.
func TestAPagesPictureIsReadByThePagesReaders(t *testing.T) {
	f := newFixture()
	f.space.Media = uploads{store: f.store}
	ctx := context.Background()
	reach := PageMediaReach{Space: f.space}
	open := f.create(t, anna, hub, "", "Handbook", "")
	secret := f.create(t, anna, private, "", "Notes", "")

	if reads, err := reach.ReadsAny(ctx, as(bert), []shared.ID{open.ID}); err != nil || !reads {
		t.Fatalf("a reader of the hub: %v, %v", reads, err)
	}
	if reads, _ := reach.ReadsAny(ctx, as(bert), []shared.ID{secret.ID}); reads {
		t.Fatal("somebody outside the private hub read its page's picture")
	}
	if _, err := (SharePage{Space: f.space}).Execute(ctx, as(anna), secret.ID, bert); err != nil {
		t.Fatal(err)
	}
	if reads, _ := reach.ReadsAny(ctx, as(bert), []shared.ID{secret.ID}); !reads {
		t.Fatal("the person a page is shared with did not read its picture")
	}
	if _, err := (RestrictPage{Space: f.space}).Execute(ctx, as(anna), RestrictPageCommand{PageID: open.ID, AccountIDs: []shared.ID{anna}}); err != nil {
		t.Fatal(err)
	}
	if reads, _ := reach.ReadsAny(ctx, as(bert), []shared.ID{open.ID}); reads {
		t.Fatal("a restriction did not keep its picture from somebody it does not name")
	}
	if reads, _ := reach.ReadsAny(ctx, as(anna), []shared.ID{open.ID}); !reads {
		t.Fatal("the person a restriction names did not read the picture")
	}
}

// UC-MED-06: whoever may write a page holding an office file may edit the file in the document
// server - written in its hub and admitted by its restrictions -; a share, which only reads, a
// credential without the write scope and a page in the trash do not.
func TestAPagesFileIsWrittenByThePagesWriters(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	reach := PageMediaReach{Space: f.space}
	open := f.create(t, anna, hub, "", "Handbook", "")
	secret := f.create(t, anna, private, "", "Notes", "")

	if writes, err := reach.WritesAny(ctx, as(bert), []shared.ID{open.ID}); err != nil || !writes {
		t.Fatalf("a writer of the hub: %v, %v", writes, err)
	}
	if _, err := (SharePage{Space: f.space}).Execute(ctx, as(anna), secret.ID, bert); err != nil {
		t.Fatal(err)
	}
	if writes, _ := reach.WritesAny(ctx, as(bert), []shared.ID{secret.ID}); writes {
		t.Fatal("a share let its reader edit the page's file")
	}
	reader := as(bert)
	reader.Scopes = []string{pagesRead}
	if writes, _ := reach.WritesAny(ctx, reader, []shared.ID{open.ID}); writes {
		t.Fatal("a credential without the write scope edits the page's file")
	}
	if _, err := (RestrictPage{Space: f.space}).Execute(ctx, as(anna), RestrictPageCommand{PageID: open.ID, AccountIDs: []shared.ID{anna}}); err != nil {
		t.Fatal(err)
	}
	if writes, _ := reach.WritesAny(ctx, as(bert), []shared.ID{open.ID}); writes {
		t.Fatal("a restriction did not keep the file from somebody it does not name")
	}
	if writes, _ := reach.WritesAny(ctx, as(anna), []shared.ID{open.ID, secret.ID}); !writes {
		t.Fatal("the writer the restriction names was refused")
	}
	if _, err := (TrashPage{Space: f.space}).Execute(ctx, as(anna), open.ID); err != nil {
		t.Fatal(err)
	}
	if writes, _ := reach.WritesAny(ctx, as(anna), []shared.ID{open.ID}); writes {
		t.Fatal("a page in the trash lets its file be edited")
	}
}

// Attaching what a page already holds is a retry and answers as the first attach did, even on a
// page that holds as many files as it may.
func TestAttachingWhatAPageHoldsAgainIsARetry(t *testing.T) {
	f := newFixture()
	f.space.Media = uploads{store: f.store}
	ctx := context.Background()
	page := f.create(t, anna, hub, "", "Handbook", "")
	if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(anna), page.ID, annasPicture); err != nil {
		t.Fatal(err)
	}
	for range MaxMediaPerPage - 1 {
		f.store.media[page.ID] = append(f.store.media[page.ID], f.space.IDs.NewID())
	}
	recorded := len(f.trail.entries)
	if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(anna), page.ID, annasPicture); err != nil {
		t.Fatalf("the retry answered %v", err)
	}
	if len(f.trail.entries) != recorded {
		t.Fatal("a retry that changed nothing was recorded")
	}
	if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(anna), page.ID, annasFile); code(err) != "pages.media_full" {
		t.Fatalf("a new file on a full page answered %v", err)
	}
}

// imageCover is the change that sets an image cover naming the file.
func imageCover(file shared.ID) domain.Change {
	return domain.Change{Cover: &domain.CoverChange{Cover: &domain.Cover{Source: domain.CoverImage, Key: file.String()}}}
}

// UC-DOC-16 check 4: a file of the same workspace that the writer did not upload and reads through no
// page is no cover, as it is no picture: refused as not found at /cover/key, and the page holds nothing.
func TestAnImageCoverOfAFileTheWriterMayNotUseIsNotFound(t *testing.T) {
	f := newFixture()
	f.space.Media = uploads{store: f.store}
	page := f.create(t, anna, hub, "", "Handbook", "")
	_, err := (UpdatePage{Space: f.space}).Execute(context.Background(), as(bert), UpdatePageCommand{
		PageID: page.ID, Change: imageCover(annasPicture),
	})
	if e := shared.AsError(err); e == nil || e.DetailCode != "media.not_found" || len(e.Fields) != 1 ||
		e.Fields[0].Path != "/cover/key" {
		t.Fatalf("a cover of a file Bert may not use answered %v", err)
	}
	if held := f.store.media[page.ID]; len(held) != 0 {
		t.Fatalf("the page holds %v", held)
	}
}

// The cover's own holding never counts against the page's pictures: a full page takes an image
// cover, and beside a cover the page still takes as many pictures as before.
func TestACoversFileNeverCountsAgainstThePagesPictures(t *testing.T) {
	f := newFixture()
	f.space.Media = uploads{store: f.store}
	ctx := context.Background()
	f.store.media = map[shared.ID][]shared.ID{}
	full := f.create(t, anna, hub, "", "Full", "")
	for range MaxMediaPerPage {
		f.store.media[full.ID] = append(f.store.media[full.ID], f.space.IDs.NewID())
	}
	if _, err := (UpdatePage{Space: f.space}).Execute(ctx, as(anna), UpdatePageCommand{
		PageID: full.ID, Change: imageCover(annasPicture),
	}); err != nil {
		t.Fatalf("a cover on a full page answered %v", err)
	}

	covered := f.create(t, anna, hub, "", "Covered", "")
	if _, err := (UpdatePage{Space: f.space}).Execute(ctx, as(anna), UpdatePageCommand{
		PageID: covered.ID, Change: imageCover(privatePic),
	}); err != nil {
		t.Fatal(err)
	}
	for range MaxMediaPerPage - 1 {
		f.store.media[covered.ID] = append(f.store.media[covered.ID], f.space.IDs.NewID())
	}
	if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(anna), covered.ID, annasFile); err != nil {
		t.Fatalf("the last picture beside a cover answered %v", err)
	}
}

func (uploads) Claim(context.Context, shared.ID) error { return nil }

// annasPlan is Anna's office file.
var annasPlan = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c205")

// withPlan adds Anna's office file to the uploads.
type withPlan struct{ uploads }

func (w withPlan) Find(ctx context.Context, id shared.ID) (media.Object, error) {
	if id == annasPlan {
		return media.Object{ID: id, Status: media.StatusReady, CreatedBy: anna, FileName: "plan.docx"}, nil
	}
	return w.uploads.Find(ctx, id)
}

type holderWriters struct {
	writes bool
	asked  []shared.ID
}

func (w *holderWriters) WritesAHolder(_ context.Context, _ appshared.ActorContext, id shared.ID) (bool, error) {
	w.asked = append(w.asked, id)
	return w.writes, nil
}

// copier copies the file it is asked of; none copies nothing, as CopyFiles answers a file that is
// no longer ready.
type copier struct {
	asked []shared.ID
	none  bool
}

func (c *copier) CopyOfficeFiles(_ context.Context, _ appshared.ActorContext, ids []shared.ID) (map[shared.ID]shared.ID, error) {
	c.asked = append(c.asked, ids...)
	if c.none {
		return nil, nil
	}
	return map[shared.ID]shared.ID{ids[0]: shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c2f0")}, nil
}

// UC-DOC-14 check 5: an office file somebody else uploaded, attached by a person who may change
// none of the places that hold it, becomes the page's own copy, which the answer names, so their
// edit reaches no other page or board; one they may change a holder of and a picture are attached
// themselves.
func TestAReadersOfficeFileIsAttachedAsThePagesOwnCopy(t *testing.T) {
	for _, writes := range []bool{false, true} {
		f := newFixture()
		f.space.Media = withPlan{uploads{store: f.store}}
		writers, copies := &holderWriters{writes: writes}, &copier{}
		f.space.Writers, f.space.Copier = writers, copies
		ctx := context.Background()
		annas := f.create(t, anna, hub, "", "Handbook", "")
		for _, own := range []shared.ID{annasPlan, annasPicture} {
			if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(anna), annas.ID, own); err != nil {
				t.Fatal(err)
			}
		}
		if len(writers.asked) != 0 || len(copies.asked) != 0 {
			t.Fatalf("the uploader's own file was asked about: %v, %v", writers.asked, copies.asked)
		}
		other := f.create(t, bert, hub, "", "Copy", "")
		out, err := (AttachPageMedia{Space: f.space}).Descriptor().Handler.Invoke(ctx, as(bert),
			usecase.Input{"page_id": other.ID.String(), "media_id": annasPlan.String()})
		if err != nil {
			t.Fatalf("writes a holder %v: %v", writes, err)
		}
		held := shared.MustParseID(out["placed_media_id"].(string))
		if (held == annasPlan) != writes || out["media_id"] != annasPlan.String() || f.store.media[other.ID][0] != held {
			t.Errorf("writes a holder %v: answered %v, the page holds %v", writes, out, f.store.media[other.ID])
		}
		if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(bert), other.ID, annasPicture); err != nil || len(writers.asked) != 1 {
			t.Errorf("a picture was asked about: %v, %v", writers.asked, err)
		}
	}
}

// A copy that is wanted and not made refuses the attach: the file itself on the page would give
// its writers the edit of a file they only read (UC-DOC-14 check 5).
func TestAPageWhoseCopyIsNotMadeHoldsNothing(t *testing.T) {
	f := newFixture()
	f.space.Media = withPlan{uploads{store: f.store}}
	f.space.Writers, f.space.Copier = &holderWriters{}, &copier{none: true}
	ctx := context.Background()
	annas := f.create(t, anna, hub, "", "Handbook", "")
	if _, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(anna), annas.ID, annasPlan); err != nil {
		t.Fatal(err)
	}
	other := f.create(t, bert, hub, "", "Copy", "")

	_, err := (AttachPageMedia{Space: f.space}).Execute(ctx, as(bert), other.ID, annasPlan)
	if err == nil || shared.AsError(err).DetailCode != "media.not_ready" || len(f.store.media[other.ID]) != 0 {
		t.Fatalf("attached %v, %v; want media.not_ready", f.store.media[other.ID], err)
	}
}
