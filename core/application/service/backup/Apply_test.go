// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/archive"
	repository "github.com/Jersyfi/hubtask/core/application/repository/backup"
	domain "github.com/Jersyfi/hubtask/core/domain/model/backup"
	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/crypto"
)

// The restore itself (backup-restore.md §8.3): what it writes, what it deliberately does not
// write, and what a dry run costs. Every case here is a round trip - the archive is written by the
// performer and read back by the applier - because an archive nobody wrote is an archive
// whose format the test agrees with rather than the writer.

const restoreID = shared.ID("0192f000-0000-7000-8000-0000000000d1")

// restoreStore is the restore log.
type restoreStore struct {
	stored   map[shared.ID]domain.Restore
	claims   int
	refuse   bool
	outcomes []domain.RestoreOutcome
	safety   map[shared.ID]shared.ID
	running  bool
	// progress keeps every recording, oldest first, for a test that asks what a resumed
	// attempt would have trusted at each step.
	progress []map[string]int
	// passphrases are the sealed passphrases held, by run.
	passphrases map[shared.ID]crypto.Sealed
}

func (r *restoreStore) HoldPassphrase(_ context.Context, id shared.ID, sealed crypto.Sealed) error {
	if r.passphrases == nil {
		r.passphrases = map[shared.ID]crypto.Sealed{}
	}
	r.passphrases[id] = sealed
	return nil
}

func (r *restoreStore) Passphrase(_ context.Context, id shared.ID) (crypto.Sealed, error) {
	return r.passphrases[id], nil
}

func newRestores() *restoreStore {
	return &restoreStore{
		stored: map[shared.ID]domain.Restore{}, safety: map[shared.ID]shared.ID{},
	}
}

func (r *restoreStore) Insert(_ context.Context, restore domain.Restore) error {
	r.stored[restore.ID] = restore
	return nil
}

func (r *restoreStore) Find(_ context.Context, id shared.ID) (domain.Restore, error) {
	restore, found := r.stored[id]
	if !found {
		return domain.Restore{}, shared.ErrNotFound.WithDetail(domain.CodeRestoreNotFound)
	}
	return restore, nil
}

func (r *restoreStore) Claim(_ context.Context, id shared.ID, at time.Time) (bool, error) {
	r.claims++
	if r.refuse {
		return false, nil
	}
	restore := r.stored[id]
	restore.Status = domain.RestoreRunning
	// Kept rather than moved, which is what ClaimRestoreRun's COALESCE does: a resumed attempt
	// continues its own run, and everything derived from it - the identity of a duplicate and
	// its name - has to come out the same on the second attempt as on the first.
	if restore.StartedAt.IsZero() {
		restore.StartedAt = at
	}
	r.stored[id] = restore
	return true, nil
}

func (r *restoreStore) Finish(_ context.Context, outcome domain.RestoreOutcome) error {
	r.outcomes = append(r.outcomes, outcome)
	restore := r.stored[outcome.ID]
	restore.Status = outcome.Status
	// A report that says nothing does not erase one that says something, which is what the
	// statement behind this does with COALESCE.
	if outcome.Report.New+outcome.Report.Conflicts+outcome.Report.Media > 0 ||
		len(outcome.Report.Withheld) > 0 || len(outcome.Report.Entities) > 0 {
		restore.Report = outcome.Report
	}
	r.stored[outcome.ID] = restore
	return nil
}

func (r *restoreStore) RecordProgress(
	_ context.Context, id shared.ID, report domain.Report, progress map[string]int,
) error {
	restore := r.stored[id]
	restore.Report, restore.Progress = report, maps.Clone(progress)
	r.stored[id] = restore
	r.progress = append(r.progress, maps.Clone(progress))
	return nil
}

func (r *restoreStore) RecordSafetyCopy(_ context.Context, id, backupRunID shared.ID) error {
	r.safety[id] = backupRunID
	restore := r.stored[id]
	restore.SafetyRunID = backupRunID
	r.stored[id] = restore
	return nil
}

func (r *restoreStore) InProgress(context.Context) (bool, error) { return r.running, nil }

var _ repository.Restores = (*restoreStore)(nil)

// importStore is the tenant a restore writes into, as a map. It keys rows the way the schema does -
// by the entity's declared key - so that a composite key behaves here as it does in the database.
type importStore struct {
	tables  map[string]map[string]map[string]any
	writes  int
	cleared []string
	// failAfter makes the store give up part way, which is how a worker dying mid-restore looks
	// from in here. Zero means never.
	failAfter int
}

func newImports() *importStore {
	return &importStore{tables: map[string]map[string]map[string]any{}}
}

func keyOf(table string, data map[string]any) string {
	entity, known := archive.FindEntityByTable(table)
	if !known {
		return ""
	}
	parts := make([]string, 0, len(entity.Keys))
	for _, column := range entity.Keys {
		value := ""
		if data[column] != nil {
			value = fmt.Sprint(data[column])
		}
		parts = append(parts, value)
	}
	return strings.Join(parts, "/")
}

func (i *importStore) Holds(_ context.Context, table string, data map[string]any) (bool, error) {
	_, held := i.tables[table][keyOf(table, data)]
	return held, nil
}

func (i *importStore) Write(
	_ context.Context, table string, data map[string]any, overwrite bool,
) (bool, error) {
	if i.tables[table] == nil {
		i.tables[table] = map[string]map[string]any{}
	}
	if i.failAfter > 0 && i.writes >= i.failAfter {
		return false, errors.New("the worker died")
	}
	key := keyOf(table, data)
	if _, held := i.tables[table][key]; held && !overwrite {
		return false, nil
	}
	// The one foreign key the database would enforce immediately and this map otherwise would
	// not: a work item's parent must be there.
	if table == "work_item" {
		if parent, named := data["parent_id"].(string); named && parent != "" {
			if _, held := i.tables[table][parent]; !held {
				return false, errors.New("work_item_parent_id_fkey: the parent is not there")
			}
		}
	}
	i.tables[table][key] = maps.Clone(data)
	i.writes++
	return true, nil
}

func (i *importStore) Clear(_ context.Context, table string) (int, error) {
	removed := len(i.tables[table])
	i.cleared = append(i.cleared, table)
	delete(i.tables, table)
	return removed, nil
}

var _ repository.Import = (*importStore)(nil)

// journalDouble is the deletion journal, read.
type journalDouble struct{ entries []repository.Deletion }

func (j *journalDouble) DeletedSince(
	_ context.Context, since time.Time, yield func(repository.Deletion) error,
) error {
	for _, entry := range j.entries {
		if !entry.DeletedAt.After(since) {
			continue
		}
		if err := yield(entry); err != nil {
			return err
		}
	}
	return nil
}

var _ repository.Journal = (*journalDouble)(nil)

// safetyDouble is the backup taken before a destructive mode.
type safetyDouble struct {
	taken []PerformInput
	err   error
}

func (s *safetyDouble) Perform(_ context.Context, in PerformInput) (domain.Run, error) {
	if s.err != nil {
		return domain.Run{}, s.err
	}
	s.taken = append(s.taken, in)
	return domain.Run{ID: in.RunID, TargetID: in.TargetID, TenantID: in.TenantID}, nil
}

type applyHarness struct {
	*performHarness
	restores *restoreStore
	imports  *importStore
	journal  *journalDouble
	safety   *safetyDouble
	epochs   *epochDouble
	prefix   string
}

// epochDouble counts how often the workspace's synchronisation epoch was advanced.
type epochDouble struct{ advanced int }

func (e *epochDouble) Advance(context.Context) (int64, error) {
	e.advanced++
	return int64(e.advanced), nil
}

// newApplyHarness writes one archive with the performer and hands back everything needed to read it
// back in.
func newApplyHarness(t *testing.T, seed func(*rows)) *applyHarness {
	t.Helper()
	return newApplyHarnessAt(t, "", seed)
}

// newApplyHarnessAt is newApplyHarness at a target encrypting as asked; empty keeps the harness's
// own target. EncryptionNone is the shape of an export (tenant-export.md §4).
func newApplyHarnessAt(t *testing.T, encryption domain.EncryptionMode, seed func(*rows)) *applyHarness {
	t.Helper()
	performing := newPerformHarness(t)
	if encryption != "" {
		target := performing.targets.stored[0]
		target.EncryptionMode = encryption
		performing.targets.stored[0] = target
	}
	seed(performing.export)

	run, err := performing.performer().Perform(context.Background(), performInput())
	if err != nil {
		t.Fatalf("writing the archive to restore from: %v", err)
	}

	return &applyHarness{
		performHarness: performing,
		restores:       newRestores(),
		imports:        newImports(),
		journal:        &journalDouble{},
		safety:         &safetyDouble{},
		epochs:         &epochDouble{},
		prefix:         run.ArchivePath,
	}
}

func (a *applyHarness) applier() Applier {
	return Applier{
		Restores: a.restores, Targets: a.targets, Import: a.imports, Journal: a.journal,
		Opener: a.opener, Encryptor: a.encryptor, Keys: a.keys, Cipher: a.cipher,
		Objects: a.objects, Safety: a.safety, UnitOfWork: a.uow, Epochs: a.epochs, Holds: &holdsDouble{},
		Clock: clock.Fixed(now), IDs: ids{next: runID}, SchemaVersion: "0032", Batch: 2,
	}
}

// accept writes the restore the way the use case would, and hands back what the job takes.
func (a *applyHarness) accept(t *testing.T, change func(*domain.Restore)) ApplyInput {
	t.Helper()
	restore := domain.Restore{
		ID: restoreID, TargetID: targetID, TenantID: tenantID, SourceArchive: a.prefix,
		Mode: domain.RestoreMerge, ConflictRule: domain.ConflictSkip, DryRun: false,
		Status: domain.RestorePending, RequestedBy: actorID,
	}
	change(&restore)
	if err := a.restores.Insert(context.Background(), restore); err != nil {
		t.Fatalf("accepting the restore: %v", err)
	}
	return ApplyInput{RestoreID: restoreID, TenantID: tenantID}
}

func containerRows(export *rows) {
	export.byTable["container"] = []repository.Row{
		{ID: "c1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
			"id": "c1", "name_length": 4, "parent_id": nil,
		}},
	}
	export.byTable["work_item"] = []repository.Row{
		{ID: "w1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
			"id": "w1", "collection_id": "c1", "state": "OPEN",
		}},
		{ID: "w2", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
			"id": "w2", "collection_id": "c1", "state": "DONE",
		}},
	}
}

func TestARestoreWritesWhatTheArchiveHoldsAndSaysWhatItDid(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	in := h.accept(t, func(*domain.Restore) {})

	report, err := h.applier().Apply(context.Background(), in)
	if err != nil {
		t.Fatalf("restoring: %v", err)
	}

	if len(h.imports.tables["work_item"]) != 2 {
		t.Fatalf("%d work items landed", len(h.imports.tables["work_item"]))
	}
	if len(h.imports.tables["container"]) != 1 {
		t.Fatalf("%d containers landed", len(h.imports.tables["container"]))
	}
	if report.New != 3 {
		t.Errorf("the report says %d new, want 3", report.New)
	}
	if report.Conflicts != 0 {
		t.Errorf("the report says %d conflicts in an empty tenant", report.Conflicts)
	}
	if report.Entities["work_items"] != 2 {
		t.Errorf("the report attributes %d records to work_items", report.Entities["work_items"])
	}

	// The outcome is recorded, which is what makes "what happened to the restore I started" a
	// question the row answers.
	if len(h.restores.outcomes) != 1 || h.restores.outcomes[0].Status != domain.RestoreSucceeded {
		t.Fatalf("the run was closed as %+v", h.restores.outcomes)
	}
}

// §8.3 step 2, and the property the whole procedure rests on: the report a caller approves is
// produced by a run that changed nothing.
func TestADryRunReportsTheSameAndWritesNothing(t *testing.T) {
	dry := newApplyHarness(t, containerRows)
	wet := newApplyHarness(t, containerRows)

	dryReport, err := dry.applier().Apply(context.Background(),
		dry.accept(t, func(r *domain.Restore) { r.DryRun = true }))
	if err != nil {
		t.Fatalf("the dry run failed: %v", err)
	}
	wetReport, err := wet.applier().Apply(context.Background(), wet.accept(t, func(*domain.Restore) {}))
	if err != nil {
		t.Fatalf("the restore failed: %v", err)
	}

	if dry.imports.writes != 0 {
		t.Errorf("a dry run wrote %d rows", dry.imports.writes)
	}
	if len(dry.imports.tables) != 0 {
		t.Errorf("a dry run left %d tables behind", len(dry.imports.tables))
	}
	if dryReport.New != wetReport.New || dryReport.Conflicts != wetReport.Conflicts {
		t.Fatalf("the dry run reported %+v and the execution did %+v", dryReport, wetReport)
	}
	// The transaction the dry run opened was a reading one, which is what makes "changes nothing"
	// the database's answer rather than this code's promise.
	if dry.uow.writes != wet.uow.writes-1 && dry.uow.writes >= wet.uow.writes {
		t.Errorf("a dry run opened %d writing transactions", dry.uow.writes)
	}
}

// INSPECT is the mode that cannot write, whatever `dry_run` says.
func TestInspectNeverWritesEvenWhenTheRequestSaysItIsNotADryRun(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.DryRun = domain.RestoreInspect, false
	})

	report, err := h.applier().Apply(context.Background(), in)
	if err != nil {
		t.Fatalf("inspecting: %v", err)
	}
	if h.imports.writes != 0 {
		t.Fatalf("INSPECT wrote %d rows", h.imports.writes)
	}
	if report.New == 0 {
		t.Error("INSPECT reported no difference at all against an empty tenant")
	}
}

// BK-6. An object deleted after the archive was taken does not come back, and neither does anything
// that would point at it.
func TestTheDeletionJournalKeepsAnErasedObjectOut(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	h.journal.entries = []repository.Deletion{{
		Entity: "work_item", EntityID: shared.ID("w1"),
		DeletedAt: now.Add(time.Hour), Reason: "USER",
	}}
	in := h.accept(t, func(*domain.Restore) {})

	report, err := h.applier().Apply(context.Background(), in)
	if err != nil {
		t.Fatalf("restoring: %v", err)
	}

	if _, back := h.imports.tables["work_item"]["w1"]; back {
		t.Fatal("an object deleted after the archive came back through the restore")
	}
	if _, present := h.imports.tables["work_item"]["w2"]; !present {
		t.Error("the object that was not deleted did not come back")
	}
	if report.Deleted() != 1 {
		t.Errorf("the report says the journal kept out %d, want 1", report.Deleted())
	}
}

// A cover is a reference the entry can lose and still be itself: an entry whose cover image was
// erased after the archive was written comes back without its cover, and only the image stays away
// (P-03, backup-restore.md §7). A join row or an attachment, whose identity *is* the reference,
// is still kept out with what it points at.
func TestAnEntryWhoseCoverWasErasedComesBackWithoutIt(t *testing.T) {
	h := newApplyHarness(t, func(export *rows) {
		containerRows(export)
		export.byTable["work_item"][0].Data["cover_media_id"] = "m1"
		export.byTable["media_object"] = []repository.Row{
			{ID: "m1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{"id": "m1"}},
		}
	})
	h.journal.entries = []repository.Deletion{{
		Entity: "media_object", EntityID: shared.ID("m1"),
		DeletedAt: now.Add(time.Hour), Reason: "ERASURE",
	}}

	report, err := h.applier().Apply(context.Background(), h.accept(t, func(*domain.Restore) {}))
	if err != nil {
		t.Fatalf("restoring: %v", err)
	}

	entry, back := h.imports.tables["work_item"]["w1"]
	if !back {
		t.Fatal("the entry whose cover was erased did not come back")
	}
	if cover := entry["cover_media_id"]; cover != nil {
		t.Errorf("the entry came back pointing at the erased image %v", cover)
	}
	if _, back := h.imports.tables["media_object"]["m1"]; back {
		t.Error("the erased image came back")
	}
	if report.Deleted() != 1 {
		t.Errorf("the report says the journal kept out %d, want only the image", report.Deleted())
	}
}

// A deletion recorded *before* the archive was taken is not in the archive, so it is not a reason
// to withhold anything - and reading the whole journal would be a pass over a table that outlives
// every archive.
func TestADeletionFromBeforeTheArchiveWithholdsNothing(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	h.journal.entries = []repository.Deletion{{
		Entity: "work_item", EntityID: shared.ID("w1"),
		DeletedAt: now.Add(-2 * time.Hour), Reason: "USER",
	}}

	report, err := h.applier().Apply(context.Background(), h.accept(t, func(*domain.Restore) {}))
	if err != nil {
		t.Fatalf("restoring: %v", err)
	}
	if report.Deleted() != 0 {
		t.Errorf("a deletion older than the archive withheld %d objects", report.Deleted())
	}
	if len(h.imports.tables["work_item"]) != 2 {
		t.Errorf("%d work items landed", len(h.imports.tables["work_item"]))
	}
}

func TestACollisionIsSettledByTheRuleTheRestoreWasGiven(t *testing.T) {
	for name, test := range map[string]struct {
		rule        domain.ConflictRule
		state       string
		skipped     int
		overwritten int
	}{
		"skip leaves the living object alone": {domain.ConflictSkip, "LIVE", 1, 0},
		"overwrite replaces it":               {domain.ConflictOverwrite, "OPEN", 0, 1},
	} {
		t.Run(name, func(t *testing.T) {
			h := newApplyHarness(t, containerRows)
			h.imports.tables["work_item"] = map[string]map[string]any{
				"w1": {"id": "w1", "collection_id": "c1", "state": "LIVE"},
			}
			in := h.accept(t, func(r *domain.Restore) { r.ConflictRule = test.rule })

			report, err := h.applier().Apply(context.Background(), in)
			if err != nil {
				t.Fatalf("restoring: %v", err)
			}

			if state := h.imports.tables["work_item"]["w1"]["state"]; state != test.state {
				t.Errorf("the living object is %v, want %v", state, test.state)
			}
			if report.Conflicts != 1 {
				t.Errorf("%d conflicts, want 1", report.Conflicts)
			}
			if report.Skipped != test.skipped || report.Overwritten != test.overwritten {
				t.Errorf("skipped %d, overwritten %d", report.Skipped, report.Overwritten)
			}
		})
	}
}

// The name the copy is called, and the calendar address it does not take over.
//
// `mint` gave the copy an identity and changed nothing else, so it arrived under the living
// collection's name and met `container_name_uq`; and it kept the calendar UID the client that made
// the original keys its todo by.
func namedRows(export *rows) {
	export.byTable["container"] = []repository.Row{
		{ID: "c1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
			"id": "c1", "name": "Errands", "parent_id": nil,
		}},
	}
	export.byTable["work_item"] = []repository.Row{
		{ID: "w1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
			"id": "w1", "collection_id": "c1", "state": "OPEN", "calendar_uid": "todo-1@thunderbird",
		}},
	}
}

func TestADuplicateStandsBesideTheLivingObjectUnderANameOfItsOwn(t *testing.T) {
	h := newApplyHarness(t, namedRows)
	h.imports.tables["container"] = map[string]map[string]any{
		"c1": {"id": "c1", "name": "Errands"},
	}
	h.imports.tables["work_item"] = map[string]map[string]any{
		"w1": {"id": "w1", "collection_id": "c1", "state": "LIVE", "calendar_uid": "todo-1@thunderbird"},
	}
	in := h.accept(t, func(r *domain.Restore) { r.ConflictRule = domain.ConflictDuplicate })

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("restoring: %v", err)
	}

	copied := h.imports.tables["container"][domain.DuplicateID(restoreID, "containers", "c1").String()]
	if copied == nil {
		t.Fatalf("the colliding container was not duplicated")
	}
	want := domain.DuplicatedName(restoreID, now, "Errands")
	if copied["name"] != want {
		t.Errorf("the copy is called %v, want %q - under the living name it meets container_name_uq",
			copied["name"], want)
	}
	if living := h.imports.tables["container"]["c1"]["name"]; living != "Errands" {
		t.Errorf("the living collection was renamed to %v", living)
	}

	item := h.imports.tables["work_item"][domain.DuplicateID(restoreID, "work_items", "w1").String()]
	if item == nil {
		t.Fatalf("the colliding item was not duplicated")
	}
	// A calendar client minted that UID and keys its todo by it. Two rows claiming one address is
	// what `wi_calendar_uid_uq` refuses, and the copy is not the entry the client made.
	if uid := item["calendar_uid"]; uid != nil && uid != "" {
		t.Errorf("the copy took over the calendar address %v", uid)
	}
	if uid := h.imports.tables["work_item"]["w1"]["calendar_uid"]; uid != "todo-1@thunderbird" {
		t.Errorf("the living item's calendar address became %v", uid)
	}
}

// The rename reaches the top of the duplicated tree and stops there.
//
// A collection's `parent_id` is a reference, so the copy lands under the copy of the hub - where
// its name is free, and suffixing it would disfigure a copy for a collision that cannot happen.
// The hub is what has no parent to follow, and `container_name_uq` reads a null parent as a scope
// of its own.
func TestOnlyTheTopOfADuplicatedTreeIsRenamed(t *testing.T) {
	h := newApplyHarness(t, func(export *rows) {
		export.byTable["container"] = []repository.Row{
			{ID: "c1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": "c1", "name": "Home", "parent_id": nil,
			}},
			{ID: "c2", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": "c2", "name": "Errands", "parent_id": "c1",
			}},
		}
	})
	h.imports.tables["container"] = map[string]map[string]any{
		"c1": {"id": "c1", "name": "Home", "parent_id": nil},
		"c2": {"id": "c2", "name": "Errands", "parent_id": "c1"},
	}
	in := h.accept(t, func(r *domain.Restore) { r.ConflictRule = domain.ConflictDuplicate })

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("restoring: %v", err)
	}

	hub := h.imports.tables["container"][domain.DuplicateID(restoreID, "containers", "c1").String()]
	inside := h.imports.tables["container"][domain.DuplicateID(restoreID, "containers", "c2").String()]
	if hub == nil || inside == nil {
		t.Fatalf("the tree was not duplicated whole")
	}
	if want := domain.DuplicatedName(restoreID, now, "Home"); hub["name"] != want {
		t.Errorf("the duplicated hub is called %v, want %q", hub["name"], want)
	}
	if inside["name"] != "Errands" {
		t.Errorf("the collection inside the copy is called %v; its name was already free there",
			inside["name"])
	}
	if inside["parent_id"] != domain.DuplicateID(restoreID, "containers", "c1").String() {
		t.Errorf("the collection landed under %v rather than under the duplicated hub",
			inside["parent_id"])
	}
}

// A custom field definition is copied inside a copied collection and left alone when it belongs to
// the whole workspace.
//
// Its key is unique per collection, and `collection_id` is null for a tenant-wide one - which the
// remap has nothing to move. Renaming the key is not available: `work_item.custom_fields` is a
// document keyed by it rather than by the definition's identity, so the copy would be a field
// none of the copied values are stored under. The row falls back to SKIP, the way an account or a
// medium does, and the report counts it.
func TestATenantWideCustomFieldIsNotDuplicatedAndOneInACollectionIs(t *testing.T) {
	h := newApplyHarness(t, func(export *rows) {
		export.byTable["container"] = []repository.Row{
			{ID: "c1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": "c1", "name": "Home", "parent_id": nil,
			}},
		}
		export.byTable["custom_field_definition"] = []repository.Row{
			{ID: "f1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": "f1", "key": "priority", "collection_id": "c1",
			}},
			{ID: "f2", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": "f2", "key": "cost_centre", "collection_id": nil,
			}},
		}
	})
	h.imports.tables["container"] = map[string]map[string]any{
		"c1": {"id": "c1", "name": "Home", "parent_id": nil},
	}
	h.imports.tables["custom_field_definition"] = map[string]map[string]any{
		"f1": {"id": "f1", "key": "priority", "collection_id": "c1"},
		"f2": {"id": "f2", "key": "cost_centre", "collection_id": nil},
	}
	in := h.accept(t, func(r *domain.Restore) { r.ConflictRule = domain.ConflictDuplicate })

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("restoring: %v", err)
	}

	fields := h.imports.tables["custom_field_definition"]
	inCollection := fields[domain.DuplicateID(restoreID, "custom_field_definitions", "f1").String()]
	if inCollection == nil {
		t.Fatalf("the field of the duplicated collection was not copied with it")
	}
	if inCollection["key"] != "priority" {
		t.Errorf("the copied field is keyed %v; its key was already free in the copy",
			inCollection["key"])
	}
	if inCollection["collection_id"] != domain.DuplicateID(restoreID, "containers", "c1").String() {
		t.Errorf("the copied field belongs to %v rather than to the duplicated collection",
			inCollection["collection_id"])
	}
	if copied := fields[domain.DuplicateID(restoreID, "custom_field_definitions", "f2").String()]; copied != nil {
		t.Errorf("the tenant-wide field was copied as %v, and it has no free key to be copied under",
			copied)
	}
}

// The other mode that mints identities does not rename, and that is the point: every one of these
// indexes is per tenant, and a NEW_TENANT copy lands in a tenant that did not exist a moment ago.
// A migration that renamed every collection and dropped every calendar address would be answering
// a collision that cannot happen.
func TestANewTenantCopyKeepsItsNamesAndItsCalendarAddresses(t *testing.T) {
	h := newApplyHarness(t, namedRows)
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant
	})

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("restoring: %v", err)
	}

	copied := h.imports.tables["container"][domain.DuplicateID(restoreID, "containers", "c1").String()]
	if copied == nil {
		t.Fatalf("the container did not land in the new tenant")
	}
	if copied["name"] != "Errands" {
		t.Errorf("a migrated collection is called %v, want the name it had", copied["name"])
	}
	item := h.imports.tables["work_item"][domain.DuplicateID(restoreID, "work_items", "w1").String()]
	if item == nil {
		t.Fatalf("the item did not land in the new tenant")
	}
	if item["calendar_uid"] != "todo-1@thunderbird" {
		t.Errorf("a migrated item's calendar address became %v", item["calendar_uid"])
	}
}

// DUPLICATE gives the copy new identities and keeps the copies pointing at each other rather than
// at the originals - otherwise the duplicated items would land inside the living collection.
func TestDuplicateMintsNewIdentitiesAndRemapsTheReferencesBetweenThem(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	h.imports.tables["container"] = map[string]map[string]any{
		"c1": {"id": "c1", "name_length": 4},
	}
	h.imports.tables["work_item"] = map[string]map[string]any{
		"w1": {"id": "w1", "collection_id": "c1", "state": "LIVE"},
	}
	in := h.accept(t, func(r *domain.Restore) { r.ConflictRule = domain.ConflictDuplicate })

	report, err := h.applier().Apply(context.Background(), in)
	if err != nil {
		t.Fatalf("restoring: %v", err)
	}

	duplicateContainer := domain.DuplicateID(restoreID, "containers", "c1").String()
	duplicateItem := domain.DuplicateID(restoreID, "work_items", "w1").String()

	if _, minted := h.imports.tables["container"][duplicateContainer]; !minted {
		t.Fatalf("the colliding container was not duplicated; the table holds %v",
			slicesOfKeys(h.imports.tables["container"]))
	}
	copied, minted := h.imports.tables["work_item"][duplicateItem]
	if !minted {
		t.Fatalf("the colliding item was not duplicated")
	}
	if copied["collection_id"] != duplicateContainer {
		t.Errorf("the duplicated item is in %v, want the duplicated container",
			copied["collection_id"])
	}
	// The living objects are untouched.
	if h.imports.tables["work_item"]["w1"]["state"] != "LIVE" {
		t.Error("a DUPLICATE restore changed the living object")
	}
	// w2 did not collide, and it is new - but it still belongs in the copy of the collection.
	if h.imports.tables["work_item"]["w2"]["collection_id"] != duplicateContainer {
		t.Errorf("a new item beside a duplicated collection stayed in the living one")
	}
	if report.Duplicated != 2 {
		t.Errorf("%d duplicated, want 2", report.Duplicated)
	}
}

func slicesOfKeys(rows map[string]map[string]any) []string {
	var keys []string
	for key := range rows {
		keys = append(keys, key)
	}
	return keys
}

// BK-7's restore half at this level: the same restore applied twice writes the same rows, not two
// copies of them. That is what makes a worker that died safe to replace.
func TestARestoreAppliedTwiceProducesNoDuplicates(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	in := h.accept(t, func(r *domain.Restore) { r.ConflictRule = domain.ConflictDuplicate })

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("the first attempt failed: %v", err)
	}
	after := len(h.imports.tables["work_item"])

	// The row is put back to RUNNING the way a resumed job finds it - with the progress the first
	// attempt recorded, which is what a worker that died leaves behind.
	restore := h.restores.stored[restoreID]
	restore.Status = domain.RestoreRunning
	h.restores.stored[restoreID] = restore

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("the second attempt failed: %v", err)
	}
	if again := len(h.imports.tables["work_item"]); again != after {
		t.Fatalf("a repeated restore left %d work items where the first left %d", again, after)
	}
}

// REPLACE_TENANT resets the tenant to the archive, so what the archive does not name goes - and the
// emptying happens before anything is written rather than as a side effect of it.
func TestReplaceTenantEmptiesTheTenantFirst(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	h.imports.tables["work_item"] = map[string]map[string]any{
		"gone": {"id": "gone", "state": "LIVE"},
	}
	in := h.accept(t, func(r *domain.Restore) { r.Mode = domain.RestoreReplaceTenant })

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("restoring: %v", err)
	}

	if _, survived := h.imports.tables["work_item"]["gone"]; survived {
		t.Error("an object the archive does not name survived a REPLACE_TENANT")
	}
	if len(h.imports.tables["work_item"]) != 2 {
		t.Errorf("%d work items after the replace", len(h.imports.tables["work_item"]))
	}
	// The tenant's own row is never cleared: it is the row the transaction is standing inside.
	for _, table := range h.imports.cleared {
		if table == "tenant" {
			t.Fatal("the tenant row itself was cleared")
		}
	}
}

// B-5 (backup-restore.md §12): a restore into an existing workspace advances its
// synchronisation epoch as it succeeds - REPLACE_TENANT and the selective kinds alike - so that
// every cursor minted before is refused and the devices resynchronise by themselves. A dry run
// advances nothing, and neither does a restore into a new workspace.
func TestARestoreIntoAnExistingWorkspaceAdvancesTheSynchronisationEpoch(t *testing.T) {
	cases := map[string]struct {
		change   func(*domain.Restore)
		advanced int
	}{
		"REPLACE_TENANT": {func(r *domain.Restore) { r.Mode = domain.RestoreReplaceTenant }, 1},
		"MERGE":          {func(r *domain.Restore) { r.Mode = domain.RestoreMerge }, 1},
		"a dry run":      {func(r *domain.Restore) { r.Mode, r.DryRun = domain.RestoreMerge, true }, 0},
		"INSPECT":        {func(r *domain.Restore) { r.Mode = domain.RestoreInspect }, 0},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := newApplyHarness(t, containerRows)
			in := h.accept(t, tc.change)
			if _, err := h.applier().Apply(context.Background(), in); err != nil {
				t.Fatalf("restoring: %v", err)
			}
			if h.epochs.advanced != tc.advanced {
				t.Errorf("the epoch was advanced %d times, want %d", h.epochs.advanced, tc.advanced)
			}
		})
	}
}

// §8.3 step 4: the copy comes before the destruction, and its identifier is on the run before the
// mode that needs it runs.
func TestADestructiveModeTakesASafetyCopyFirst(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.CreateSafetyBackup = domain.RestoreReplaceTenant, true
	})

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("restoring: %v", err)
	}

	if len(h.safety.taken) != 1 {
		t.Fatalf("%d safety copies taken", len(h.safety.taken))
	}
	if h.safety.taken[0].Trigger != domain.TriggerPreRestore {
		t.Errorf("the safety copy was recorded as %s", h.safety.taken[0].Trigger)
	}
	if h.restores.safety[restoreID].IsZero() {
		t.Error("the safety copy is not named on the restore run")
	}
}

// A destructive mode with nowhere to write the copy is refused rather than carried out. A
// destructive restore with no way back is the situation the step exists to prevent.
func TestADestructiveModeWithNoSafetyCopyIsRefused(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	applier := h.applier()
	applier.Safety = nil
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.CreateSafetyBackup = domain.RestoreReplaceTenant, true
	})

	_, err := applier.Apply(context.Background(), in)

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) || domainErr.DetailCode != domain.CodeRestoreSafetyCopyUnavailable {
		t.Fatalf("refused with %v", err)
	}
	if h.imports.writes != 0 {
		t.Error("the destructive mode wrote something before it was refused")
	}
	if len(h.restores.outcomes) != 1 || h.restores.outcomes[0].Status != domain.RestoreFailed {
		t.Errorf("the run was left as %+v", h.restores.outcomes)
	}
}

// BK-10 at the dry run and at the execution, not only at the listing (backup-restore.md §8.2). The
// manifest is compared against the tenant that asked: its own archive every mode takes; an archive
// of another workspace this installation holds no mode takes, NEW_TENANT included; an archive of a
// workspace this installation does not hold only NEW_TENANT takes - another installation's export.
func TestWhoseArchiveARestoreTakes(t *testing.T) {
	other := shared.MustParseID("0192f000-0000-7000-8000-0000000000ff")
	origins := []struct {
		name   string
		origin domain.ArchiveOrigin
		asker  shared.ID
		// held says whether this installation holds the workspace the archive's manifest names.
		held bool
	}{
		{"own workspace", domain.ArchiveOfOwnWorkspace, tenantID, true},
		{"other local workspace", domain.ArchiveOfLocalWorkspace, other, true},
		{"unknown workspace", domain.ArchiveOfUnknownWorkspace, other, false},
	}
	modes := []domain.RestoreMode{
		domain.RestoreInspect, domain.RestoreSelective, domain.RestoreMerge,
		domain.RestoreReplaceTenant, domain.RestoreNewTenant,
	}
	for _, origin := range origins {
		for _, mode := range modes {
			for _, dry := range []bool{true, false} {
				name := origin.name + "/" + string(mode) + map[bool]string{true: "/dry", false: "/real"}[dry]
				t.Run(name, func(t *testing.T) {
					h := newApplyHarnessAt(t, domain.EncryptionNone, containerRows)
					if origin.held {
						h.imports.tables["tenant"] = map[string]map[string]any{
							tenantID.String(): {"id": tenantID.String()},
						}
					}
					in := h.accept(t, func(r *domain.Restore) {
						r.Mode, r.TenantID, r.DryRun = mode, origin.asker, dry
						r.Selection = domain.Selection{ContainerIDs: []shared.ID{"c1"}}
						if mode == domain.RestoreNewTenant {
							r.TenantID = mintedTenant
						}
					})
					in.TenantID = origin.asker

					_, err := h.applier().Apply(context.Background(), in)

					var domainErr *shared.Error
					refused := errors.As(err, &domainErr) &&
						domainErr.DetailCode == domain.CodeRestoreArchiveScopeMismatch
					if want := mode.Accepts(origin.origin); refused == want {
						t.Fatalf("accepted is %v, want %v (err %v)", !refused, want, err)
					}
					if refused && h.imports.writes != 0 {
						t.Error("the restore wrote something before the scope was checked")
					}
				})
			}
		}
	}
}

// The provider-migration path end to end in the applier: an operator's NEW_TENANT of an export
// whose workspace this installation does not hold lands its rows in the minted workspace.
func TestANewTenantRestoreTakesAnArchiveFromAnotherInstallation(t *testing.T) {
	elsewhere := shared.MustParseID("0192f000-0000-7000-8000-0000000000fe")
	h := newApplyHarnessAt(t, domain.EncryptionNone, containerRows)
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant
	})
	in.TenantID = elsewhere

	report, err := h.applier().Apply(context.Background(), in)
	if err != nil {
		t.Fatalf("restoring another installation's archive as a new workspace: %v", err)
	}
	if report.New != 3 || len(h.imports.tables["work_item"]) != 2 {
		t.Errorf("%d records restored and %d items landed, want the container and the two items",
			report.New, len(h.imports.tables["work_item"]))
	}
}

// An encrypted archive of a workspace this installation does not hold opens when the master key
// its manifest names is in the ring: its key comes from its own salt, not from a target row - the
// installation rebuilt after its database was lost (UC-BAK-04 check 4).
func TestAnEncryptedArchiveCarryingItsSaltOpensOnAnInstallationWithoutItsWorkspace(t *testing.T) {
	elsewhere := shared.MustParseID("0192f000-0000-7000-8000-0000000000fe")
	h := newApplyHarness(t, containerRows)
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant
	})
	in.TenantID = elsewhere

	report, err := h.applier().Apply(context.Background(), in)
	if err != nil {
		t.Fatalf("restoring an encrypted archive whose master key is held: %v", err)
	}
	if report.New != 3 {
		t.Errorf("%d records restored, want the container and the two items", report.New)
	}
}

// The master key an archive names is not in the ring: refused by name, naming the key, before
// anything is read (UC-BAK-04 check 5).
func TestAnArchiveUnderAMasterKeyTheInstallationLostIsRefusedByName(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	h.keys.lost = "k1"
	in := h.accept(t, func(*domain.Restore) {})

	_, err := h.applier().Apply(context.Background(), in)

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) || domainErr.DetailCode != archive.CodeArchiveKeyUnknown ||
		domainErr.Params["key_id"] != "k1" {
		t.Fatalf("refused with %v", err)
	}
	if h.imports.writes != 0 {
		t.Errorf("the refused restore wrote %d rows", h.imports.writes)
	}
}

// An encrypted archive written before archives carried a salt is keyed to the target that wrote
// it; an installation that does not hold its workspace never had that target, so it is refused by
// its own code before anything is read, rather than as a decryption error half way through.
func TestAnArchiveKeyedToAForeignTargetIsRefusedByName(t *testing.T) {
	elsewhere := shared.MustParseID("0192f000-0000-7000-8000-0000000000fe")
	h := newApplyHarness(t, containerRows)
	withoutArchiveSalt(t, h)
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant
	})
	in.TenantID = elsewhere

	_, err := h.applier().Apply(context.Background(), in)

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) || domainErr.DetailCode != domain.CodeRestoreForeignArchiveEncrypted {
		t.Fatalf("refused with %v", err)
	}
	if h.imports.writes != 0 || len(h.keys.purposes) != 1 {
		t.Errorf("the refused restore wrote %d rows and derived %d keys (the run's one only)",
			h.imports.writes, len(h.keys.purposes))
	}
}

// An abandoned restore is closed rather than left holding the one-restore-per-tenant lock:
// the queue gave up on the job, nobody else will ever close the row, and InProgress would refuse
// every later restore while it stood.
func TestAnAbandonedRestoreIsClosedUnderItsOwnCode(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	h.accept(t, func(r *domain.Restore) { r.Status = domain.RestoreRunning })

	if err := h.applier().Abandon(context.Background(), restoreID, tenantID); err != nil {
		t.Fatalf("abandoning: %v", err)
	}

	if len(h.restores.outcomes) != 1 {
		t.Fatalf("%d outcomes written, want the abandoned restore's", len(h.restores.outcomes))
	}
	outcome := h.restores.outcomes[0]
	if outcome.Status != domain.RestoreFailed || outcome.ErrorCode != domain.CodeRestoreAbandoned {
		t.Errorf("closed as %s under %q", outcome.Status, outcome.ErrorCode)
	}
}

// INSTANCE stays refused, and the refusal is explicit rather than an accident of the scope
// comparison: even the asker's own tenant archive is refused under it. It carries its own code,
// because "that archive belongs to another workspace" is the wrong sentence about an archive that
// belongs to nobody - the message names the operator procedure (backup-restore.md §8.5).
func TestAnInstanceRestoreIsRefused(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.TenantID = domain.RestoreInstance, shared.ID("")
	})

	_, err := h.applier().Apply(context.Background(), in)

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) || domainErr.DetailCode != domain.CodeRestoreInstanceIsTheOperators {
		t.Fatalf("refused with %v", err)
	}
	if h.imports.writes != 0 {
		t.Error("the instance restore wrote something")
	}
}

// mintedTenant stands in for the identifier StartRestore mints for a NEW_TENANT restore.
var mintedTenant = shared.MustParseID("0192f000-0000-7000-8000-0000000000ee")

// The mode backup-restore.md §10 recommends for a trial restore: the archive is the asker's own,
// and the rows land in the workspace that was minted for them. Before the fix the precheck
// compared the manifest against that minted workspace and could never match.
//
// The identity rule is the substance: the source rows still live in this installation and every
// identity in the schema is global, so the copy derives a new identity for every row, follows the
// references, rewrites the unique slug, and mints no second copy of a credential - the calendar
// feed's token hash is unique across the installation.
func TestANewTenantRestoreAcceptsItsOwnArchive(t *testing.T) {
	h := newApplyHarness(t, func(export *rows) {
		containerRows(export)
		export.byTable["tenant"] = []repository.Row{
			{ID: tenantID.String(), ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": tenantID.String(), "slug": "the-source", "display_name": "The source",
			}},
		}
		export.byTable["calendar_feed"] = []repository.Row{
			{ID: "f1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": "f1", "token_hash": "abc123",
			}},
		}
	})
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant
	})

	report, err := h.applier().Apply(context.Background(), in)
	if err != nil {
		t.Fatalf("restoring into the minted workspace: %v", err)
	}

	if report.New != 4 {
		t.Errorf("%d records restored, wanted the tenant, the container and the two items", report.New)
	}
	if len(h.imports.tables["work_item"]) != 2 || len(h.imports.tables["container"]) != 1 {
		t.Errorf("the minted workspace holds %d items and %d containers",
			len(h.imports.tables["work_item"]), len(h.imports.tables["container"]))
	}
	if len(h.restores.outcomes) != 1 || h.restores.outcomes[0].Status != domain.RestoreSucceeded {
		t.Errorf("the run was left as %+v", h.restores.outcomes)
	}

	// The copy's identities are its own, and the references follow them.
	mintedContainer := domain.DuplicateID(restoreID, "containers", "c1").String()
	if _, held := h.imports.tables["container"][mintedContainer]; !held {
		t.Errorf("the container kept the source's identity: %v", h.imports.tables["container"])
	}
	mintedItem := domain.DuplicateID(restoreID, "work_items", "w1").String()
	item, held := h.imports.tables["work_item"][mintedItem]
	if !held {
		t.Fatalf("the item kept the source's identity: %v", h.imports.tables["work_item"])
	}
	if item["collection_id"] != mintedContainer {
		t.Errorf("the item points at %v rather than at the copied container", item["collection_id"])
	}

	// The tenant row is the minted workspace under a slug of its own.
	tenant, held := h.imports.tables["tenant"][mintedTenant.String()]
	if !held {
		t.Fatalf("the tenant row was not rewritten: %v", h.imports.tables["tenant"])
	}
	if tenant["slug"] != domain.RestoredSlug(mintedTenant) {
		t.Errorf("the copy kept the source's slug %v, which is unique across the installation", tenant["slug"])
	}

	// A credential is not copied: the feed's token hash is unique across the installation, and a
	// URL that read two workspaces would be §8.4's defect wearing a copy.
	if len(h.imports.tables["calendar_feed"]) != 0 {
		t.Errorf("a calendar feed was copied: %v", h.imports.tables["calendar_feed"])
	}
	if report.Withheld[domain.WithheldExcluded] != 1 {
		t.Errorf("the withheld feed is not on the report: %v", report.Withheld)
	}
	if h.epochs.advanced != 0 {
		t.Errorf("a restore into a new workspace advanced its epoch %d times", h.epochs.advanced)
	}
}

// A NEW_TENANT restore whose destination already exists is refused before a row is written. The
// mode's safety argument is that the destination was minted a moment ago; a run row naming a
// living tenant is one that argument no longer covers.
func TestANewTenantRestoreIntoALivingTenantIsRefused(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	h.imports.tables["tenant"] = map[string]map[string]any{
		mintedTenant.String(): {"id": mintedTenant.String()},
	}
	in := h.accept(t, func(r *domain.Restore) {
		r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant
	})

	_, err := h.applier().Apply(context.Background(), in)

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) || domainErr.DetailCode != domain.CodeRestoreTenantNotNew {
		t.Fatalf("refused with %v", err)
	}
	if h.imports.writes != 0 {
		t.Error("the restore wrote something into the living tenant")
	}
}

// An archive from a newer schema is refused before anything is read. A restore migrates upwards and
// cannot go the other way, and guessing which columns a later migration added is how a restore
// writes a row that is silently wrong.
// UC-BAK-05 check 7.
func TestAnArchiveFromANewerSchemaIsRefused(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	applier := h.applier()
	applier.SchemaVersion = "0001"

	_, err := applier.Apply(context.Background(), h.accept(t, func(*domain.Restore) {}))

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) || domainErr.DetailCode != domain.CodeRestoreSchemaAhead {
		t.Fatalf("refused with %v", err)
	}
}

// A second restore in one tenant is not a failure to retry into: the work is either happening or
// finished, and a run that never got the lock has no row of its own to close.
func TestARestoreThatCannotClaimTheTenantClosesNothing(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	h.restores.refuse = true

	_, err := h.applier().Apply(context.Background(), h.accept(t, func(*domain.Restore) {}))

	if !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("refused with %v", err)
	}
	if len(h.restores.outcomes) != 0 {
		t.Errorf("a restore that never started closed %d runs", len(h.restores.outcomes))
	}
}

// BK-7's restore half, as it actually happens: a worker dies part way through and another picks the
// run up. The rows the first attempt wrote are not written again, and - the case this is really
// about - a DUPLICATE restore does not meet its own work and duplicate it a second time.
func TestARestoreResumesWhereTheWorkerDied(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	in := h.accept(t, func(r *domain.Restore) { r.ConflictRule = domain.ConflictDuplicate })

	// The first attempt gets the container in and dies on the work items' batch. The store
	// double is not transactional, so the death is placed where a batch begins: what the database
	// would roll back is here never written.
	h.imports.failAfter = 1
	if _, err := h.applier().Apply(context.Background(), in); err == nil {
		t.Fatal("the first attempt did not fail")
	}
	after := h.imports.writes
	if after == 0 {
		t.Fatal("the first attempt wrote nothing, so there is nothing to resume around")
	}

	// A second worker picks the run up: RUNNING, with the progress the first one recorded.
	restore := h.restores.stored[restoreID]
	restore.Status = domain.RestoreRunning
	h.restores.stored[restoreID] = restore
	if len(restore.Progress) == 0 {
		t.Fatal("the first attempt recorded no progress, so a resume cannot skip anything")
	}

	h.imports.failAfter = 0
	report, err := h.applier().Apply(context.Background(), in)
	if err != nil {
		t.Fatalf("the second attempt failed: %v", err)
	}

	if items := len(h.imports.tables["work_item"]); items != 2 {
		t.Fatalf("%d work items after a resumed restore, want the archive's 2", items)
	}
	if containers := len(h.imports.tables["container"]); containers != 1 {
		t.Fatalf("%d containers after a resumed restore, want the archive's 1", containers)
	}
	// The report continues rather than starting again: a restore that did three objects over two
	// attempts says three.
	if report.New != 3 {
		t.Errorf("the resumed report says %d new, want the 3 the archive holds", report.New)
	}
	if report.Duplicated != 0 {
		t.Errorf("a resumed restore duplicated %d of its own rows", report.Duplicated)
	}
}

// BK-7 for REPLACE_TENANT: a resumed replace continues rather than starting again, so it must not
// empty the workspace a second time - what the first attempt wrote is skipped by the resume and
// would be gone for good. The workspace afterwards is the archive: everything it holds, and
// nothing the replace removed.
func TestAResumedReplaceKeepsWhatTheFirstAttemptWrote(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	h.imports.tables["work_item"] = map[string]map[string]any{
		"gone": {"id": "gone", "state": "LIVE"},
	}
	in := h.accept(t, func(r *domain.Restore) { r.Mode = domain.RestoreReplaceTenant })

	// The first attempt empties the workspace, gets the container in and dies on the work
	// items' batch.
	h.imports.failAfter = 1
	if _, err := h.applier().Apply(context.Background(), in); err == nil {
		t.Fatal("the first attempt did not fail")
	}
	if len(h.imports.tables["container"]) != 1 {
		t.Fatalf("the first attempt left %d containers, want the 1 it wrote before dying",
			len(h.imports.tables["container"]))
	}

	restore := h.restores.stored[restoreID]
	restore.Status = domain.RestoreRunning
	h.restores.stored[restoreID] = restore
	if len(restore.Progress) == 0 {
		t.Fatal("the first attempt recorded no progress, so a resume cannot skip anything")
	}

	h.imports.failAfter = 0
	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("the second attempt failed: %v", err)
	}

	if _, held := h.imports.tables["container"]["c1"]; !held {
		t.Error("the container the first attempt restored is gone after the resume")
	}
	items := h.imports.tables["work_item"]
	if len(items) != 2 || items["w1"] == nil || items["w2"] == nil {
		t.Errorf("%d work items after a resumed replace, want the archive's w1 and w2", len(items))
	}
	if _, survived := items["gone"]; survived {
		t.Error("an object the archive does not name survived a resumed REPLACE_TENANT")
	}
}

// §8.4's second prohibition: a reminder whose moment passed while the data was in an archive is
// marked lapsed rather than left pending, so the scheduler's next pass does not send every one of
// them at once. A reminder for next week still fires.
func TestARestoredReminderWhoseMomentHasGoneIsMarkedLapsed(t *testing.T) {
	h := newApplyHarness(t, func(export *rows) {
		export.byTable["reminder"] = []repository.Row{
			{ID: "past", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": "past", "state": "PENDING",
				"fire_at": now.Add(-24 * time.Hour).Format(time.RFC3339Nano),
			}},
			{ID: "future", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": "future", "state": "PENDING",
				"fire_at": now.Add(24 * time.Hour).Format(time.RFC3339Nano),
			}},
			{ID: "sent", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
				"id": "sent", "state": "SENT",
				"fire_at": now.Add(-48 * time.Hour).Format(time.RFC3339Nano),
			}},
		}
	})

	if _, err := h.applier().Apply(context.Background(), h.accept(t, func(*domain.Restore) {})); err != nil {
		t.Fatalf("restoring: %v", err)
	}

	reminders := h.imports.tables["reminder"]
	if state := reminders["past"]["state"]; state != "LAPSED" {
		t.Errorf("a reminder whose moment has gone came back as %v", state)
	}
	if state := reminders["future"]["state"]; state != "PENDING" {
		t.Errorf("a reminder for next week came back as %v", state)
	}
	// A reminder that had already been sent says something about what happened, and a restore does
	// not rewrite that.
	if state := reminders["sent"]["state"]; state != "SENT" {
		t.Errorf("a reminder that had fired came back as %v", state)
	}
}

// A child exported before its parent lands after it: the export orders rows by when they
// changed, a parent edited after its child comes second, and a NEW_TENANT copy - which writes
// every row - failed on the foreign key. The store above enforces that key; the applier defers.
func childBeforeParentRows(export *rows) {
	export.byTable["container"] = []repository.Row{
		{ID: "c1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{"id": "c1", "name_length": 4, "parent_id": nil}},
	}
	export.byTable["work_item"] = []repository.Row{
		// The grandchild first, then the child, then the parent - the worst order.
		{ID: "w3", ChangedAt: now.Add(-3 * time.Hour), Data: map[string]any{"id": "w3", "collection_id": "c1", "parent_id": "w2", "state": "OPEN"}},
		{ID: "w2", ChangedAt: now.Add(-2 * time.Hour), Data: map[string]any{"id": "w2", "collection_id": "c1", "parent_id": "w1", "state": "OPEN"}},
		{ID: "w1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{"id": "w1", "collection_id": "c1", "state": "OPEN"}},
		{ID: "w4", ChangedAt: now, Data: map[string]any{"id": "w4", "collection_id": "c1", "parent_id": "w9", "state": "OPEN"}},
	}
}

func TestAChildExportedBeforeItsParentLandsAfterIt(t *testing.T) {
	h := newApplyHarness(t, childBeforeParentRows)
	in := h.accept(t, func(r *domain.Restore) { r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant })

	report, err := h.applier().Apply(context.Background(), in)
	if err != nil {
		t.Fatalf("restoring: %v", err)
	}
	items := h.imports.tables["work_item"]
	if len(items) != 3 {
		t.Fatalf("%d work items landed, want the three whose parents exist: %v", len(items), keysOfTables(items))
	}
	for _, row := range items {
		if parent, named := row["parent_id"].(string); named && parent != "" {
			if _, held := items[parent]; !held {
				t.Errorf("a row landed pointing at a parent that did not: %v", row)
			}
		}
	}
	// The one whose parent is in neither the archive nor the target is withheld and said so.
	if report.Withheld[domain.WithheldOrphaned] != 1 {
		t.Errorf("the orphan was not withheld: %+v", report.Withheld)
	}
	if report.New != 4 {
		t.Errorf("the report counts %d new, want the container and three items", report.New)
	}
}

// The progress a resumed attempt trusts stops before a deferred child, so that a crash between
// the deferral and the settling re-reads it rather than skipping it.
func TestProgressStopsBeforeADeferredChild(t *testing.T) {
	h := newApplyHarness(t, childBeforeParentRows)
	in := h.accept(t, func(r *domain.Restore) { r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant })

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("restoring: %v", err)
	}
	// Somewhere along the way the recorded progress for work_items must have been below the
	// count staged; at the end it is the whole entity.
	var lowest, last int
	lowest = 1 << 30
	for _, progress := range h.restores.progress {
		if p, held := progress["work_items"]; held {
			if p < lowest {
				lowest = p
			}
			last = p
		}
	}
	if lowest > 0 && lowest >= 3 {
		t.Errorf("the progress never stopped before the deferred children: lowest %d", lowest)
	}
	if last != 4 {
		t.Errorf("the final progress is %d, want every position", last)
	}
}

func keysOfTables(rows map[string]map[string]any) []string {
	out := make([]string, 0, len(rows))
	for key := range rows {
		out = append(out, key)
	}
	return out
}

// The trial's reader (B-4, backup-restore.md §5): an archive just written is read back whole and compared with
// the workspace, nothing is written, and a member damaged at the target is refused by name.
func TestTheTrialInspectsAnArchiveAndRefusesADamagedOne(t *testing.T) {
	h := newApplyHarness(t, containerRows)

	report, err := h.applier().Inspect(context.Background(), InspectInput{
		TenantID: tenantID, TargetID: targetID, Store: h.opener.store, Archive: h.prefix,
	})
	if err != nil {
		t.Fatalf("inspecting: %v", err)
	}
	if h.imports.writes != 0 || len(h.restores.outcomes) != 0 {
		t.Fatalf("the trial wrote %d rows and closed %d restores", h.imports.writes, len(h.restores.outcomes))
	}
	if report.New != 3 || report.Entities["work_items"] != 2 {
		t.Errorf("the trial's report is %+v", report)
	}

	// The attacker, or the disk: one member's bytes change after the write.
	member := h.prefix + "/" + archive.DataName("work_items")
	damaged := append([]byte{}, h.opener.store.objects[member]...)
	damaged[len(damaged)/2] ^= 0xff
	h.opener.store.objects[member] = damaged
	_, err = h.applier().Inspect(context.Background(), InspectInput{
		TenantID: tenantID, TargetID: targetID, Store: h.opener.store, Archive: h.prefix,
	})
	if shared.AsError(err).DetailCode != archive.CodeChecksumMismatch || memberOf(err) == "" {
		t.Errorf("a damaged member answered %v", err)
	}

	// And a member gone from the target.
	delete(h.opener.store.objects, member)
	if _, err := h.applier().Inspect(context.Background(), InspectInput{
		TenantID: tenantID, TargetID: targetID, Store: h.opener.store, Archive: h.prefix,
	}); err == nil {
		t.Error("an archive missing a member was read back as sound")
	}
}

// heldArchiveRows is containerRows with a legal hold the archive still has in force.
func heldArchiveRows(export *rows) {
	containerRows(export)
	export.byTable["legal_hold"] = []repository.Row{
		{ID: "h1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{
			"id": "h1", "scope_kind": "TENANT", "reason": "archived", "released_at": nil,
		}},
	}
}

// A restore into a living workspace keeps the workspace's legal holds as they are and never takes
// the archive's - neither a hold placed since nor one released since changes (data-retention.md
// §4, backup-restore.md §8.2). Only a new workspace takes the archive's along: the obligations
// travel with the data they cover.
func TestARestoreIntoALivingWorkspaceKeepsItsOwnLegalHolds(t *testing.T) {
	cases := map[string]struct {
		change func(*domain.Restore)
		// taken says the archive's hold lands; otherwise the live ones are untouched.
		taken bool
	}{
		"REPLACE_TENANT": {func(r *domain.Restore) { r.Mode = domain.RestoreReplaceTenant }, false},
		"MERGE skip":     {func(r *domain.Restore) { r.Mode = domain.RestoreMerge }, false},
		"MERGE overwrite": {func(r *domain.Restore) {
			r.Mode, r.ConflictRule = domain.RestoreMerge, domain.ConflictOverwrite
		}, false},
		"SELECTIVE overwrite": {func(r *domain.Restore) {
			r.Mode, r.ConflictRule = domain.RestoreSelective, domain.ConflictOverwrite
			r.Selection = domain.Selection{ContainerIDs: []shared.ID{"c1"}}
		}, false},
		"NEW_TENANT": {func(r *domain.Restore) {
			r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant
		}, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := newApplyHarness(t, heldArchiveRows)
			if !tc.taken {
				// The live workspace released the archive's hold since, and placed another.
				h.imports.tables["legal_hold"] = map[string]map[string]any{
					"h1": {"id": "h1", "scope_kind": "TENANT", "reason": "archived",
						"released_at": "2026-09-01T00:00:00Z", "released_reason": "settled"},
					"h2": {"id": "h2", "scope_kind": "TENANT", "reason": "placed since"},
				}
			}
			in := h.accept(t, tc.change)

			report, err := h.applier().Apply(context.Background(), in)
			if err != nil {
				t.Fatalf("restoring: %v", err)
			}

			holds := h.imports.tables["legal_hold"]
			if tc.taken {
				if len(holds) != 1 {
					t.Fatalf("a new workspace holds %d legal holds, want the archive's one", len(holds))
				}
				return
			}
			if len(holds) != 2 {
				t.Fatalf("the workspace holds %d legal holds after the restore, want its own two", len(holds))
			}
			if holds["h1"]["released_reason"] != "settled" {
				t.Errorf("a released hold was rewritten from the archive: %+v", holds["h1"])
			}
			for _, table := range h.imports.cleared {
				if table == "legal_hold" {
					t.Error("the workspace's legal holds were emptied")
				}
			}
			if report.Withheld[domain.WithheldLegalHoldKept] != 1 {
				t.Errorf("the report says %v, want the archive's hold counted as kept back", report.Withheld)
			}
		})
	}
}

// withoutArchiveSalt turns the harness's archive into one written before archives carried a salt.
func withoutArchiveSalt(t *testing.T, h *applyHarness) {
	t.Helper()
	path := h.prefix + "/" + archive.ManifestName
	var manifest map[string]any
	if err := json.Unmarshal(h.opener.store.objects[path], &manifest); err != nil {
		t.Fatalf("reading the manifest: %v", err)
	}
	delete(manifest["encryption"].(map[string]any), "archive_salt")
	rewritten, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("writing the manifest: %v", err)
	}
	h.opener.store.objects[path] = rewritten
}

// An archive written before archives carried a salt still restores from the target that wrote it.
func TestAnArchiveWrittenBeforeSaltsStillRestoresFromItsTarget(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	withoutArchiveSalt(t, h)
	in := h.accept(t, func(*domain.Restore) {})

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("restoring an archive written before salts: %v", err)
	}
	if h.imports.writes == 0 {
		t.Fatal("nothing was restored")
	}
}

// keyedRows is a collection whose entries and links name a type by key, a hub calendar naming the
// workspace calendar it varies, and an approval with its decision.
func keyedRows(export *rows) {
	at := now.Add(-time.Hour)
	export.byTable["container"] = []repository.Row{
		{ID: "c1", ChangedAt: at, Data: map[string]any{"id": "c1", "name": "Desk", "parent_id": nil}},
	}
	export.byTable["entry_type"] = []repository.Row{
		{ID: "et1", ChangedAt: at, Data: map[string]any{"id": "et1", "key": "bug", "level": "TASK"}},
	}
	export.byTable["work_item"] = []repository.Row{
		{ID: "w1", ChangedAt: at, Data: map[string]any{"id": "w1", "collection_id": "c1", "entry_type": "bug"}},
		{ID: "w2", ChangedAt: at, Data: map[string]any{"id": "w2", "collection_id": "c1", "entry_type": nil}},
		{ID: "w3", ChangedAt: at, Data: map[string]any{"id": "w3", "collection_id": "c1", "entry_type": nil}},
	}
	export.byTable["link_type"] = []repository.Row{
		{ID: "lt1", ChangedAt: at, Data: map[string]any{"id": "lt1", "key": "relates"}},
	}
	export.byTable["entry_link"] = []repository.Row{
		{ID: "l1", ChangedAt: at, Data: map[string]any{
			"id": "l1", "link_type": "relates", "own_type": "relates", "source_id": "w1", "target_id": "w2",
		}},
		{ID: "l2", ChangedAt: at, Data: map[string]any{
			"id": "l2", "link_type": "relates", "own_type": "relates", "source_id": "w2", "target_id": "w3",
		}},
		{ID: "l3", ChangedAt: at, Data: map[string]any{
			"id": "l3", "link_type": "blocks", "own_type": nil, "source_id": "w3", "target_id": "w2",
		}},
	}
	export.byTable["business_calendar"] = []repository.Row{
		{ID: "bc1", ChangedAt: at, Data: map[string]any{"id": "bc1", "key": "office"}},
	}
	export.byTable["hub_business_calendar"] = []repository.Row{
		{ID: "hc1", ChangedAt: at, Data: map[string]any{"id": "hc1", "hub_id": "c1", "key": "office"}},
	}
	export.byTable["approval"] = []repository.Row{
		{ID: "a1", ChangedAt: at, Data: map[string]any{"id": "a1", "item_id": "w1"}},
	}
	export.byTable["approval_decision"] = []repository.Row{
		{ID: "d1", ChangedAt: at, Data: map[string]any{"id": "d1", "approval_id": "a1", "level": 1}},
	}
}

// A field that names its target by key is carried, never remapped: the copy of an entry still
// names the type `bug`, the copied link the type `relates`, the hub's copied calendar `office` -
// each the type or calendar the workspace already holds, which its own rule kept from being
// copied. Remapped as an identifier, each would be a word naming nothing. A uniqueness the copy
// would meet is settled per row: a link whose ends were not copied, or a decision whose approval
// was not, would be the same row twice and is left alone.
func TestADuplicateKeepsWhatItNamesByKey(t *testing.T) {
	h := newApplyHarness(t, keyedRows)
	h.imports.tables = map[string]map[string]map[string]any{
		"container":             {"c1": {"id": "c1", "name": "Desk"}},
		"entry_type":            {"et1": {"id": "et1", "key": "bug", "level": "TASK"}},
		"work_item":             {"w1": {"id": "w1", "collection_id": "c1", "entry_type": "bug"}},
		"link_type":             {"lt1": {"id": "lt1", "key": "relates"}},
		"business_calendar":     {"bc1": {"id": "bc1", "key": "office"}},
		"hub_business_calendar": {"hc1": {"id": "hc1", "hub_id": "c1", "key": "office"}},
		"entry_link": {
			"l1": {"id": "l1", "link_type": "relates", "source_id": "w1", "target_id": "w2"},
			"l2": {"id": "l2", "link_type": "relates", "source_id": "w2", "target_id": "w3"},
		},
		"approval":          {"a1": {"id": "a1", "item_id": "w1"}},
		"approval_decision": {"d1": {"id": "d1", "approval_id": "a1", "level": 1}},
	}
	in := h.accept(t, func(r *domain.Restore) { r.ConflictRule = domain.ConflictDuplicate })

	if _, err := h.applier().Apply(context.Background(), in); err != nil {
		t.Fatalf("restoring: %v", err)
	}

	copyOf := func(table, entity, id string) map[string]any {
		return h.imports.tables[table][domain.DuplicateID(restoreID, entity, id).String()]
	}
	hub := domain.DuplicateID(restoreID, "containers", "c1").String()

	if copied := copyOf("entry_type", "entry_types", "et1"); copied != nil {
		t.Errorf("the type the workspace holds by its key was copied as %v", copied)
	}
	item := copyOf("work_item", "work_items", "w1")
	if item == nil || item["entry_type"] != "bug" {
		t.Errorf("the copied entry names the type %v, want the key bug carried unchanged", item)
	}
	link := copyOf("entry_link", "entry_links", "l1")
	if link == nil || link["own_type"] != "relates" || link["link_type"] != "relates" {
		t.Errorf("the copied link is %v, want it to name the type relates unchanged", link)
	}
	if copied := copyOf("entry_link", "entry_links", "l2"); copied != nil {
		t.Errorf("a link whose ends were not copied was written twice as %v", copied)
	}
	if shipped := h.imports.tables["entry_link"]["l3"]; shipped == nil || shipped["own_type"] != nil {
		t.Errorf("the new link of a shipped type came back as %v", shipped)
	}
	calendar := copyOf("hub_business_calendar", "hub_business_calendars", "hc1")
	if calendar == nil || calendar["key"] != "office" || calendar["hub_id"] != hub {
		t.Errorf("the hub's copied calendar is %v, want office under the hub's copy", calendar)
	}
	decision := copyOf("approval_decision", "approval_decisions", "d1")
	if decision == nil ||
		decision["approval_id"] != domain.DuplicateID(restoreID, "approvals", "a1").String() {
		t.Errorf("the copied decision is %v, want it under the approval's copy", decision)
	}
}

// A type the journal says was deleted since keeps out what names it by key, the way an identity
// reference keeps a row out with its target (backup-restore.md §7) - a link written without its
// type would be refused by the database, or worse, name a type of the same key made since.
func TestARowNamingADeletedTypeByKeyStaysOutWithIt(t *testing.T) {
	h := newApplyHarness(t, keyedRows)
	h.journal.entries = []repository.Deletion{
		{Entity: "link_type", EntityID: shared.ID("lt1"), DeletedAt: now.Add(time.Hour), Reason: "USER"},
		{Entity: "entry_type", EntityID: shared.ID("et1"), DeletedAt: now.Add(time.Hour), Reason: "USER"},
	}

	report, err := h.applier().Apply(context.Background(), h.accept(t, func(*domain.Restore) {}))
	if err != nil {
		t.Fatalf("restoring: %v", err)
	}

	for _, id := range []string{"l1", "l2"} {
		if back := h.imports.tables["entry_link"][id]; back != nil {
			t.Errorf("link %s came back naming the deleted type: %v", id, back)
		}
	}
	if h.imports.tables["entry_link"]["l3"] == nil {
		t.Error("the link of a shipped type stayed out with the deleted one")
	}
	if back := h.imports.tables["work_item"]["w1"]; back != nil {
		t.Errorf("the entry of the deleted type came back: %v", back)
	}
	if h.imports.tables["work_item"]["w2"] == nil {
		t.Error("an entry of the system type stayed out")
	}
	// Both types, the two links and the entry - plus what pointed at the entry by identity: the
	// link from it was already counted, its approval and the approval's decision.
	if report.Deleted() != 7 {
		t.Errorf("the report says the journal kept out %d, want 7", report.Deleted())
	}
}

// commentedRows is a collection the workspace still holds, an entry it holds and one it does not,
// and a comment on the new one.
func commentedRows(export *rows) {
	containerRows(export)
	export.byTable["comment"] = []repository.Row{
		{ID: "k1", ChangedAt: now.Add(-time.Hour), Data: map[string]any{"id": "k1", "item_id": "w2"}},
	}
}

// A DUPLICATE remaps a reference to a row the workspace held before the restore. One to a row the
// restore itself just wrote new keeps pointing at that row - asked of the tenant alone, the new
// entry looks held, and its comment would be pointed at a copy of it nobody writes. The same
// holds for an attempt resumed after the entry's batch committed.
func TestADuplicateKeepsPointingAtWhatItWroteNew(t *testing.T) {
	for _, resumed := range []bool{false, true} {
		h := newApplyHarness(t, commentedRows)
		h.imports.tables["container"] = map[string]map[string]any{"c1": {"id": "c1"}}
		h.imports.tables["work_item"] = map[string]map[string]any{"w1": {"id": "w1", "collection_id": "c1"}}
		in := h.accept(t, func(r *domain.Restore) { r.ConflictRule = domain.ConflictDuplicate })

		if resumed {
			// The container's and the entries' copies land; the comment's batch does not.
			h.imports.failAfter = 3
			if _, err := h.applier().Apply(context.Background(), in); err == nil {
				t.Fatal("the first attempt did not fail")
			}
			restore := h.restores.stored[restoreID]
			restore.Status = domain.RestoreRunning
			h.restores.stored[restoreID] = restore
			h.imports.failAfter = 0
		}
		if _, err := h.applier().Apply(context.Background(), in); err != nil {
			t.Fatalf("restoring (resumed %v): %v", resumed, err)
		}

		comment := h.imports.tables["comment"]["k1"]
		if comment == nil || comment["item_id"] != "w2" {
			t.Errorf("resumed %v: the comment on the new entry is %v, want it on w2", resumed, comment)
		}
		if h.imports.tables["work_item"]["w2"]["collection_id"] != domain.DuplicateID(restoreID, "containers", "c1").String() {
			t.Errorf("resumed %v: the new entry is not in the collection's copy", resumed)
		}
	}
}

// rearmDouble records the workspaces whose clocks a restore re-armed.
type rearmDouble struct{ tenants []shared.ID }

func (r *rearmDouble) Rearm(_ context.Context, tenant shared.ID) error {
	r.tenants = append(r.tenants, tenant)
	return nil
}

// §8.4: the archive carries no timers, so a restore that wrote rows re-arms the clocks of what it
// brought back, in the workspace the rows landed in; a dry run and an INSPECT re-arm nothing.
func TestARestoreThatWroteReArmsTheClocksOfWhereItWrote(t *testing.T) {
	cases := map[string]struct {
		change func(*domain.Restore)
		into   []shared.ID
	}{
		"MERGE":          {func(r *domain.Restore) { r.Mode = domain.RestoreMerge }, []shared.ID{tenantID}},
		"REPLACE_TENANT": {func(r *domain.Restore) { r.Mode = domain.RestoreReplaceTenant }, []shared.ID{tenantID}},
		"NEW_TENANT": {func(r *domain.Restore) { r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant },
			[]shared.ID{mintedTenant}},
		"a dry run": {func(r *domain.Restore) { r.Mode, r.DryRun = domain.RestoreMerge, true }, nil},
		"INSPECT":   {func(r *domain.Restore) { r.Mode = domain.RestoreInspect }, nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := newApplyHarness(t, containerRows)
			in := h.accept(t, tc.change)
			clocks := &rearmDouble{}
			applier := h.applier()
			applier.Clocks = []ClockRearmer{clocks}
			if _, err := applier.Apply(context.Background(), in); err != nil {
				t.Fatalf("restoring: %v", err)
			}
			if !slices.Equal(clocks.tenants, tc.into) {
				t.Errorf("the clocks were re-armed in %v, want %v", clocks.tenants, tc.into)
			}
		})
	}
}

// liveDouble records which documents were started anew, and what their owner's row said then.
type liveDouble struct {
	imports *importStore
	kept    bool
	resets  []string
}

func (l *liveDouble) Reset(_ context.Context, ref realtime.Ref, cause realtime.Cause) error {
	owner := l.imports.tables[string(ref.Kind)][ref.ID.String()]
	if draft, waits := l.imports.tables["page_draft"][ref.ID.String()]; waits && ref.Kind == "page" {
		owner = draft
	}
	text, _ := owner["title"].(string)
	l.resets = append(l.resets, string(ref.Kind)+" "+string(cause)+" "+text)
	return nil
}

func (l *liveDouble) KeepsGenerations(context.Context) (bool, error) { return l.kept, nil }

const (
	livePage  = "0192f000-0000-7000-8000-00000000d001"
	livePage2 = "0192f000-0000-7000-8000-00000000d002"
	liveBoard = "0192f000-0000-7000-8000-00000000d003"
)

// liveRows is a page with a draft, a page of its own, a board, and the first page's live document
// at its second generation: places 1 and 2 are the first one's.
func liveRows(export *rows) {
	row := func(id string, data map[string]any) repository.Row {
		return repository.Row{ID: id, ChangedAt: now.Add(-time.Hour), Data: data}
	}
	document := func(more map[string]any) map[string]any {
		data := map[string]any{"document_id": livePage, "kind": "page"}
		maps.Copy(data, more)
		return data
	}
	export.byTable["realtime_document"] = []repository.Row{
		row(livePage+"/page", document(map[string]any{"head_seq": 4, "snapshot_seq": 3, "base_seq": 2, "generation": 5})),
	}
	for _, seq := range []string{"1", "2", "4"} {
		number, _ := strconv.Atoi(seq)
		export.byTable["realtime_update"] = append(export.byTable["realtime_update"],
			row(livePage+"/page/"+seq, document(map[string]any{"seq": number})))
	}
	for _, seq := range []string{"2", "3"} {
		number, _ := strconv.Atoi(seq)
		export.byTable["realtime_snapshot"] = append(export.byTable["realtime_snapshot"],
			row(livePage+"/page/"+seq, document(map[string]any{"up_to_seq": number})))
	}
	export.byTable["page"] = []repository.Row{
		row(livePage, map[string]any{"id": livePage, "title": "archived"}),
		row(livePage2, map[string]any{"id": livePage2, "title": "only in the archive"}),
	}
	export.byTable["page_draft"] = []repository.Row{row(livePage, map[string]any{"page_id": livePage, "title": "archived draft"})}
	export.byTable["whiteboard"] = []repository.Row{row(liveBoard, map[string]any{"id": liveBoard, "title": "archived board"})}
}

// A restore into a living workspace writes no live-document row - the archive's log is another
// document's than the one that grew since - and starts the document of every page, draft and board
// it writes anew, after its owner is written. What it leaves alone keeps its document.
func TestAMergeStartsTheLiveDocumentsOfWhatItWritesAnew(t *testing.T) {
	living := func(h *applyHarness) {
		for table, data := range map[string]map[string]any{
			"page":              {"id": livePage, "title": "today"},
			"whiteboard":        {"id": liveBoard, "title": "today's board"},
			"realtime_document": {"document_id": livePage, "kind": "page", "head_seq": 9},
		} {
			h.imports.tables[table] = map[string]map[string]any{keyOf(table, data): data}
		}
	}
	for _, c := range []struct {
		name   string
		rule   domain.ConflictRule
		dry    bool
		resets []string
	}{
		{"overwrite", domain.ConflictOverwrite, false, []string{
			"page import archived", "page import only in the archive", "page import archived draft", "whiteboard import archived board",
		}},
		{"skip", domain.ConflictSkip, false, []string{"page import only in the archive", "page import archived draft"}},
		{"a dry run", domain.ConflictOverwrite, true, nil},
	} {
		h := newApplyHarness(t, liveRows)
		living(h)
		live := &liveDouble{imports: h.imports, kept: true}
		applier := h.applier()
		applier.Live = live
		report, err := applier.Apply(context.Background(), h.accept(t, func(restore *domain.Restore) {
			restore.ConflictRule, restore.DryRun = c.rule, c.dry
		}))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !slices.Equal(live.resets, c.resets) {
			t.Errorf("%s: started anew %q, want %q", c.name, live.resets, c.resets)
		}
		if len(h.imports.tables["realtime_update"])+len(h.imports.tables["realtime_snapshot"]) != 0 ||
			h.imports.tables["realtime_document"][livePage+"/page"]["head_seq"] != 9 {
			t.Errorf("%s: a live-document row was written: %v", c.name, h.imports.tables)
		}
		if got := report.Withheld[domain.WithheldExcluded]; got != 6 {
			t.Errorf("%s: %d rows are reported left out, want the 6 of the live document", c.name, got)
		}
	}
}

// A page outside the selection was not deleted: its live document's rows are left out as every live
// document's are where the workspace lives on, and the report does not say otherwise.
func TestASelectiveRestoreCallsNoLiveDocumentDeleted(t *testing.T) {
	h := newApplyHarness(t, liveRows)
	applier := h.applier()
	applier.Live = &liveDouble{imports: h.imports, kept: true}
	report, err := applier.Apply(context.Background(), h.accept(t, func(restore *domain.Restore) {
		restore.Mode, restore.ConflictRule = domain.RestoreSelective, domain.ConflictOverwrite
		restore.Selection = domain.Selection{ContainerIDs: []shared.ID{"c1"}}
	}))
	if err != nil {
		t.Fatal(err)
	}
	if got := report.Withheld[domain.WithheldExcluded]; got != 6 {
		t.Errorf("%d rows are reported left out, want the 6 of the live document: %v", got, report.Withheld)
	}
}

// A workspace restored whole takes its live documents from the archive. As long as no document has
// generations, only the last one's rows come back: nothing would keep an earlier one's from being
// handed out with them. An attempt that goes on after another leaves them out as well, whatever the
// first one found.
func TestAWholeRestoreBringsTheLiveDocumentsBack(t *testing.T) {
	for _, c := range []struct {
		name    string
		kept    bool
		resumed bool
		rows    int
	}{
		{"with generations", true, false, 5},
		{"without generations", false, false, 2},
		{"resumed once there are generations", true, true, 2},
	} {
		h := newApplyHarness(t, liveRows)
		live := &liveDouble{imports: h.imports, kept: c.kept}
		applier := h.applier()
		applier.Live = live
		in := h.accept(t, func(restore *domain.Restore) {
			restore.Mode, restore.CreateSafetyBackup = domain.RestoreReplaceTenant, true
			if c.resumed {
				restore.Progress = map[string]int{"realtime_documents": 1}
			}
		})
		if _, err := applier.Apply(context.Background(), in); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(live.resets) != 0 {
			t.Errorf("%s: started anew %q", c.name, live.resets)
		}
		if got := len(h.imports.tables["realtime_update"]) + len(h.imports.tables["realtime_snapshot"]); got != c.rows {
			t.Errorf("%s: %d updates and snapshots came back, want %d", c.name, got, c.rows)
		}
	}
}
