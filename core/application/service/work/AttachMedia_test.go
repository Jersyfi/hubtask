// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"slices"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	media "github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

var (
	attachedItem = shared.MustParseID("0192f000-0000-7000-8000-0000000000d1")
	receiptID    = shared.MustParseID("0192f000-0000-7000-8000-0000000000d2")
)

// attachProfiles is the shared fixture with ATTACHMENTS where the capability matrix grants it: a
// task and a work package carry files, an activity does not (domain-model.md §2).
func attachProfiles() []domain.CapabilityProfile {
	rows := systemProfiles()
	for i, row := range rows {
		if row.Type == domain.ItemTask || row.Type == domain.ItemWorkPackage {
			rows[i].Capabilities = append(row.Capabilities, domain.CapabilityAttachments)
		}
	}
	return rows
}

// attachments is the fake link table and its OR-set tags. It keeps both, because writing one
// without the other is the failure the port exists to prevent: a link with no tag merges as last
// writer wins and loses a concurrent change.
type attachments struct {
	carried  map[shared.ID][]shared.ID
	elements map[shared.ID]map[shared.ID]domain.SetElement
}

func newAttachments() *attachments {
	return &attachments{
		carried:  map[shared.ID][]shared.ID{},
		elements: map[shared.ID]map[shared.ID]domain.SetElement{},
	}
}

func (a *attachments) Add(
	_ context.Context, itemID, mediaID shared.ID, tag shared.HLC,
) (bool, error) {
	fresh := !slices.Contains(a.carried[itemID], mediaID)
	if fresh {
		a.carried[itemID] = append(a.carried[itemID], mediaID)
	}
	a.tag(itemID, mediaID, func(element *domain.SetElement) {
		element.AddedAt, element.RemovedAt = tag, shared.HLC{}
	})
	return fresh, nil
}

func (a *attachments) Remove(
	_ context.Context, itemID, mediaID shared.ID, tag shared.HLC,
) (bool, error) {
	carried := slices.Contains(a.carried[itemID], mediaID)
	a.carried[itemID] = slices.DeleteFunc(a.carried[itemID], func(id shared.ID) bool {
		return id == mediaID
	})
	a.tag(itemID, mediaID, func(element *domain.SetElement) { element.RemovedAt = tag })
	return carried, nil
}

func (a *attachments) MediaIDs(_ context.Context, itemID shared.ID) ([]shared.ID, error) {
	return slices.Clone(a.carried[itemID]), nil
}

func (a *attachments) Elements(
	_ context.Context, itemID shared.ID,
) ([]domain.SetElement, error) {
	elements := make([]domain.SetElement, 0, len(a.elements[itemID]))
	for _, element := range a.elements[itemID] {
		elements = append(elements, element)
	}
	return elements, nil
}

func (a *attachments) tag(itemID, mediaID shared.ID, apply func(*domain.SetElement)) {
	if a.elements[itemID] == nil {
		a.elements[itemID] = map[shared.ID]domain.SetElement{}
	}
	element := a.elements[itemID][mediaID]
	element.ElementID = mediaID
	apply(&element)
	a.elements[itemID][mediaID] = element
}

type attachmentHarness struct {
	attach      AttachMedia
	detach      DetachMedia
	items       *items
	containers  *containers
	attachments *attachments
	media       *mediaObjects
	events      *events
	changes     *changes
	audit       *sink
	history     *journal
}

func newAttachmentHarness(t *testing.T) *attachmentHarness {
	t.Helper()

	h := &attachmentHarness{
		items:       &items{stored: map[shared.ID]domain.WorkItem{}},
		containers:  &containers{stored: map[shared.ID]domain.Container{}},
		attachments: newAttachments(),
		media:       newMediaObjects(),
		events:      &events{}, changes: &changes{}, audit: &sink{}, history: &journal{},
	}

	writer := ItemAttachmentWriter{
		Items: h.items, Containers: h.containers, Profiles: &profiles{rows: attachProfiles()},
		Attachments: h.attachments, Media: h.media, Authorizer: &authorizer{},
		Events: h.events, Changes: h.changes, Audit: h.audit,
		Activity:   ActivityJournal{Entries: h.history, IDs: &ids{}},
		UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now), IDs: &ids{}, HLC: &hlcSource{},
	}
	h.attach = AttachMedia{Writer: writer}
	h.detach = DetachMedia{Writer: writer}

	h.containers.stored[hubID] = domain.Container{
		ID: hubID, TenantID: tenantID, Type: domain.ContainerHub, Name: "Private",
		OrderKey: "a0", CreatedBy: accountID, CreatedAt: now, Version: 1,
	}
	h.containers.stored[collectionID] = domain.Container{
		ID: collectionID, TenantID: tenantID, Type: domain.ContainerCollection, ParentID: hubID,
		Name: "Shopping", OrderKey: "a0", CreatedBy: accountID, CreatedAt: now, Version: 1,
	}
	h.media.stored[receiptID] = readyAttachment(receiptID)
	return h
}

func (h *attachmentHarness) withItem(itemType domain.ItemType) domain.WorkItem {
	item := domain.WorkItem{
		ID: attachedItem, TenantID: tenantID, CollectionID: collectionID, Type: itemType,
		Path: domain.RootPath(attachedItem), Depth: 1, Title: "File the expenses",
		OrderKey: "a0", CreatedBy: accountID, CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	h.items.stored[attachedItem] = item
	return item
}

// readyAttachment is a media object that may join an entry.
func readyAttachment(id shared.ID) media.Object {
	object := readyCover(id)
	object.Usage = media.UsageAttachment
	return object
}

func attachCmd() AttachmentCommand {
	return AttachmentCommand{ItemID: attachedItem, MediaID: receiptID}
}

// One change owes five things, and this is the test that says so.
func TestAttachingWritesTheLinkTheCountTheEventTheChangeAndTheEntry(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemTask)

	set, err := h.attach.Execute(t.Context(), actor(), attachCmd())
	if err != nil {
		t.Fatalf("attaching failed: %v", err)
	}

	if len(set.MediaIDs) != 1 || set.MediaIDs[0] != receiptID {
		t.Fatalf("the entry carries %v", set.MediaIDs)
	}
	// The bytes are shared, never copied: the count is what says how many entries point at them.
	if h.media.deltas[receiptID] != 1 {
		t.Errorf("the reference count moved by %d, want 1", h.media.deltas[receiptID])
	}
	if len(h.events.appended) != 1 || h.events.appended[0].Type != event.AttachmentAdded {
		t.Fatalf("the announcement is %+v", h.events.appended)
	}
	if len(h.changes.recorded) != 1 {
		t.Fatalf("%d change log entries, want 1", len(h.changes.recorded))
	}
	// The one element that moved, not the whole set: that is the OR-set merge rule written down
	// (offline-sync.md §4.2).
	payload := h.changes.recorded[0].Payload
	if payload["set"] != string(domain.SetAttachments) || payload["op"] != "add" {
		t.Errorf("the change log payload is %+v", payload)
	}
	if payload["element_id"] != receiptID.String() {
		t.Errorf("the change log names %v", payload["element_id"])
	}
	if len(h.audit.entries) != 1 || h.audit.entries[0].Action != ItemAttachmentAddedAction {
		t.Fatalf("the audit trail is %+v", h.audit.entries)
	}
	if len(h.history.entries) != 1 || h.history.entries[0].Verb != activity.ItemAttachmentAdded {
		t.Fatalf("the history is %+v", h.history.entries)
	}
	// The tag travels with the link: without it a file attached on one device is lost the moment
	// another detaches a different one.
	elements, _ := h.attachments.Elements(t.Context(), attachedItem)
	if len(elements) != 1 || elements[0].AddedAt.IsZero() {
		t.Errorf("the merge tags are %+v", elements)
	}
}

// UC-MED-01 check 8.
func TestDetachingRemovesTheLinkAndLowersTheCount(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemTask)
	if _, err := h.attach.Execute(t.Context(), actor(), attachCmd()); err != nil {
		t.Fatalf("attaching failed: %v", err)
	}

	set, err := h.detach.Execute(t.Context(), actor(), attachCmd())
	if err != nil {
		t.Fatalf("detaching failed: %v", err)
	}

	if len(set.MediaIDs) != 0 {
		t.Errorf("the entry still carries %v", set.MediaIDs)
	}
	// Back to nothing, and the object itself untouched: what decides its life is the count and the
	// reconciliation job, never this call.
	if h.media.deltas[receiptID] != 0 {
		t.Errorf("the reference count stands at %d, want 0", h.media.deltas[receiptID])
	}
	last := h.events.appended[len(h.events.appended)-1]
	if last.Type != event.AttachmentRemoved {
		t.Errorf("the announcement is %s", last.Type)
	}
	if verb := h.history.entries[len(h.history.entries)-1].Verb; verb != activity.ItemAttachmentRemoved {
		t.Errorf("the history verb is %s", verb)
	}
}

// UC-MED-01 check 7.
func TestAttachingWhatIsAlreadyAttachedAnnouncesNothingAndCountsOnce(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemTask)
	if _, err := h.attach.Execute(t.Context(), actor(), attachCmd()); err != nil {
		t.Fatalf("attaching failed: %v", err)
	}

	set, err := h.attach.Execute(t.Context(), actor(), attachCmd())
	if err != nil {
		t.Fatalf("attaching again failed: %v", err)
	}

	if len(set.MediaIDs) != 1 {
		t.Errorf("the entry carries %v", set.MediaIDs)
	}
	// The whole point of the port reporting whether the link was new: a repeat must not raise the
	// count a second time, or the object would never reach zero.
	if h.media.deltas[receiptID] != 1 {
		t.Errorf("the reference count moved to %d, want 1", h.media.deltas[receiptID])
	}
	if len(h.events.appended) != 1 {
		t.Errorf("%d announcements, want 1", len(h.events.appended))
	}
}

func TestDetachingWhatIsNotAttachedAnnouncesNothing(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemTask)

	if _, err := h.detach.Execute(t.Context(), actor(), attachCmd()); err != nil {
		t.Fatalf("detaching failed: %v", err)
	}

	if len(h.events.appended) != 0 || h.media.deltas[receiptID] != 0 {
		t.Error("a detachment of nothing announced or counted something")
	}
	// The tag is written all the same: a device that decided this has made a decision another
	// replica has to merge against.
	elements, _ := h.attachments.Elements(t.Context(), attachedItem)
	if len(elements) != 1 || elements[0].RemovedAt.IsZero() {
		t.Errorf("the merge tags are %+v", elements)
	}
}

func TestAnActivityCarriesNoAttachments(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemActivity)

	_, err := h.attach.Execute(t.Context(), actor(), attachCmd())
	if detail := shared.AsError(err).DetailCode; detail != "items.capability_not_supported" {
		t.Fatalf("detail %q, want items.capability_not_supported", detail)
	}
	if h.media.deltas[receiptID] != 0 {
		t.Error("a reference was counted despite the refusal")
	}
}

func TestAFileTheMediaContextWillNotStandBehindIsRefused(t *testing.T) {
	cases := []struct {
		name   string
		object media.Object
		detail string
	}{
		{name: "still pending", object: pendingAttachment(), detail: "media.not_ready"},
		{name: "staged as a cover", object: readyCover(receiptID), detail: "media.usage_mismatch"},
		// The sequence every upload runs: stage, put, confirm, attach. A reconciliation pass
		// between the third and the fourth would mark the object - it points at nothing until
		// this call - and the person would be told "This entry does not exist." about the file
		// they had just uploaded. The grace in the sweep is what keeps this case theoretical; the code here
		// is what makes it legible when it is not.
		{name: "swept between the confirmation and this call", object: sweptAttachment(),
			detail: "media.not_found"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newAttachmentHarness(t)
			h.withItem(domain.ItemTask)
			h.media.stored[receiptID] = c.object

			_, err := h.attach.Execute(t.Context(), actor(), attachCmd())
			if detail := shared.AsError(err).DetailCode; detail != c.detail {
				t.Fatalf("detail %q, want %s", detail, c.detail)
			}
			if len(h.attachments.carried[attachedItem]) != 0 {
				t.Error("a link was written despite the refusal")
			}
		})
	}
}

// A detachment asks nothing of the media context: the object may be anything by now, and refusing
// to let go of a file because it is no longer READY would be a trap.
func TestDetachingDoesNotAskTheMediaContext(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemTask)
	if _, err := h.attach.Execute(t.Context(), actor(), attachCmd()); err != nil {
		t.Fatalf("attaching failed: %v", err)
	}
	h.media.findErr = shared.ErrNotFound

	if _, err := h.detach.Execute(t.Context(), actor(), attachCmd()); err != nil {
		t.Fatalf("detaching failed: %v", err)
	}
}

func pendingAttachment() media.Object {
	object := readyAttachment(receiptID)
	object.Status = media.StatusPending
	return object
}

// A confirmed object the reconciliation marked. Marked rather than gone: the row is still there
// and still READY, which is why the refusal has to come from the domain rather than from the
// repository's ErrNotFound.
func sweptAttachment() media.Object {
	object := readyAttachment(receiptID)
	sweptAt := now
	object.DeletedAt = &sweptAt
	return object
}

// placer is the media module's answer to how a file is put (media.Placing).
type placer struct {
	answer shared.ID
	err    error
	// readErr refuses the read question alone; err refuses both.
	readErr error
	asked   []shared.ID
	read    []shared.ID
}

// Copies answers that the placing would copy where it answers another file than the one named.
func (p *placer) Copies(_ context.Context, _ appshared.ActorContext, mediaID shared.ID) (bool, error) {
	p.read = append(p.read, mediaID)
	if p.readErr != nil {
		return false, p.readErr
	}
	return !p.answer.IsZero() && p.answer != mediaID, p.err
}

func (p *placer) Place(_ context.Context, _ appshared.ActorContext, mediaID shared.ID) (shared.ID, error) {
	p.asked = append(p.asked, mediaID)
	if p.err != nil || !p.answer.IsZero() {
		return p.answer, p.err
	}
	return mediaID, nil
}

// An entry holds what the media module answers for the file named: the file itself, the placer's
// own copy of an office file they may change at no place that holds it, or nothing - a file they
// neither uploaded nor read anywhere is not found, as an unknown one is (UC-MED-06, T-04).
func TestAnEntryHoldsTheFileThePlacingAnswers(t *testing.T) {
	copied := shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")
	for name, tc := range map[string]struct {
		placer *placer
		want   []shared.ID
	}{
		"its own upload, as itself": {placer: &placer{}, want: []shared.ID{receiptID}},
		"somebody else's office file, as the own copy": {
			placer: &placer{answer: copied}, want: []shared.ID{copied},
		},
		"a file read at no place that holds it": {placer: &placer{err: shared.ErrNotFound}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newAttachmentHarness(t)
			h.withItem(domain.ItemTask)
			h.media.stored[copied] = readyAttachment(copied)
			h.attach.Writer.Placing = tc.placer

			set, err := h.attach.Execute(t.Context(), actor(), attachCmd())
			if !slices.Equal(tc.placer.read, []shared.ID{receiptID}) {
				t.Errorf("the placing was asked about %v", tc.placer.read)
			}
			if tc.want == nil {
				if err == nil || shared.AsError(err).DetailCode != "media.not_found" ||
					len(h.attachments.carried[attachedItem]) != 0 {
					t.Fatalf("attached %v, %v; want media.not_found", set, err)
				}
				if len(h.audit.entries) != 0 || len(h.events.appended) != 0 {
					t.Errorf("a refused attach wrote %v", h.audit.entries)
				}
				return
			}
			if err != nil || !slices.Equal(set.MediaIDs, tc.want) {
				t.Fatalf("the entry carries %v, %v; want %v", set.MediaIDs, err, tc.want)
			}
			if h.media.deltas[tc.want[0]] != 1 {
				t.Errorf("the counts moved %v", h.media.deltas)
			}
		})
	}
}

// The capability before the placing: an entry that takes no files copies nothing for the attach
// it refuses.
func TestAnAttachAsksTheCapabilityBeforeItCopies(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemActivity)
	places := &placer{answer: shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")}
	h.attach.Writer.Placing = places

	_, err := h.attach.Execute(t.Context(), actor(), attachCmd())
	if detail := shared.AsError(err).DetailCode; detail != "items.capability_not_supported" {
		t.Fatalf("detail %q, want items.capability_not_supported", detail)
	}
	if len(places.asked) != 0 {
		t.Errorf("the placing was asked about %v", places.asked)
	}
}

// heldCopies answers the copy an entry holds of each source.
type heldCopies map[shared.ID]shared.ID

func (c heldCopies) CopyHeld(_ context.Context, _ shared.ID, source shared.ID) (shared.ID, bool, error) {
	copied, found := c[source]
	return copied, found, nil
}

// A retried attach or a replayed push of somebody else's office file finds the entry holding its
// copy already: it is answered that copy and copies nothing again (UC-MED-06). The read question
// is asked all the same.
func TestAnAttachOfAFileTheEntryHoldsACopyOfCopiesNothing(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemTask)
	copied := shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")
	h.media.stored[copied] = readyAttachment(copied)
	h.attachments.carried[attachedItem] = []shared.ID{copied}
	places := &placer{answer: shared.MustParseID("0192f000-0000-7000-8000-0000000000c2")}
	h.attach.Writer.Placing = places
	h.attach.Writer.Copies = heldCopies{receiptID: copied}

	set, err := h.attach.Execute(t.Context(), actor(), attachCmd())
	if err != nil || !slices.Equal(set.MediaIDs, []shared.ID{copied}) {
		t.Fatalf("the entry carries %v, %v; want its copy alone", set.MediaIDs, err)
	}
	if len(places.asked) != 0 || !slices.Equal(places.read, []shared.ID{receiptID}) {
		t.Errorf("placed %v, read %v; want the read question alone", places.asked, places.read)
	}
	if len(h.audit.entries) != 0 || len(h.events.appended) != 0 {
		t.Errorf("a repeated attach wrote %v", h.audit.entries)
	}
}

// A file the person may not read is not found, though the entry holds a copy of it (T-04).
func TestAnAttachOfAFileTheEntryHoldsACopyOfAsksTheRead(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemTask)
	copied := shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")
	// The entry holds the copy and the placing would answer it: only the read question refuses.
	h.media.stored[copied] = readyAttachment(copied)
	h.attachments.carried[attachedItem] = []shared.ID{copied}
	h.attach.Writer.Placing = &placer{answer: copied, readErr: shared.ErrNotFound}
	h.attach.Writer.Copies = heldCopies{receiptID: copied}

	set, err := h.attach.Execute(t.Context(), actor(), attachCmd())
	if err == nil || shared.AsError(err).DetailCode != "media.not_found" {
		t.Fatalf("answered %v, %v; want media.not_found", set.MediaIDs, err)
	}
}

// The held copy answers only an attach that would copy: the uploader attaching their own original
// to an entry that holds somebody's copy of it gets the original (UC-MED-06).
func TestTheUploaderAttachingTheOriginalGetsTheOriginal(t *testing.T) {
	h := newAttachmentHarness(t)
	h.withItem(domain.ItemTask)
	copied := shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")
	h.media.stored[copied] = readyAttachment(copied)
	h.attachments.carried[attachedItem] = []shared.ID{copied}
	h.attach.Writer.Placing = &placer{}
	h.attach.Writer.Copies = heldCopies{receiptID: copied}

	set, err := h.attach.Execute(t.Context(), actor(), attachCmd())
	if err != nil || !slices.Contains(set.MediaIDs, receiptID) {
		t.Fatalf("the entry carries %v, %v; want the original", set.MediaIDs, err)
	}
}

// The attach's answer names the file it put, so that a push can tell the device which element
// the entry holds when it differs from the one sent.
func TestAnAttachAnswersTheFileItPut(t *testing.T) {
	copied := shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")
	for name, tc := range map[string]struct {
		placer *placer
		want   shared.ID
	}{
		"the file itself": {placer: &placer{}, want: receiptID},
		"the own copy":    {placer: &placer{answer: copied}, want: copied},
	} {
		t.Run(name, func(t *testing.T) {
			h := newAttachmentHarness(t)
			h.withItem(domain.ItemTask)
			h.media.stored[copied] = readyAttachment(copied)
			h.attach.Writer.Placing = tc.placer

			out, err := h.attach.invoke(t.Context(), actor(), usecase.Input{
				"item_id": attachedItem.String(), "media_id": receiptID.String(),
			})
			if err != nil || out["placed_media_id"] != tc.want.String() {
				t.Fatalf("answered %v, %v; want placed_media_id %s", out, err, tc.want)
			}
		})
	}
}
