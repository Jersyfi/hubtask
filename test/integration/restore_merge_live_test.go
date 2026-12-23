// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	backupservice "github.com/Jersyfi/hubtask/core/application/service/backup"
	realtimeservice "github.com/Jersyfi/hubtask/core/application/service/realtime"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/backup"
	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/crypto"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// liveWorkspace is a workspace of its own with a page and a board, archived with the live document
// of each at two updates, and the restores that bring the archive back.
type liveWorkspace struct {
	foreignRestore
	tenant, account, page, board shared.ID
	prefix                       string
	docs                         realtimeservice.Documents
	actor                        appshared.ActorContext
}

// The archived documents' last reset, long before the restore.
var archivedReset = time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)

// newLiveWorkspace archives the workspace; more is what is written before the archive is, as SQL
// over the workspace's $1, the page's $2 and the board's $3.
func newLiveWorkspace(ctx context.Context, t *testing.T, more ...string) liveWorkspace {
	t.Helper()
	w := liveWorkspace{foreignRestore: newForeignRestore(ctx, t), page: freshID(t), board: freshID(t)}
	rows := append([]string{
		`INSERT INTO page (id, tenant_id, hub_id, title, body, order_key, created_by, updated_by, created_at, updated_at)
			SELECT $2, tenant_id, id, 'P', 'Archived', 'a', created_by, created_by, now(), now() FROM container
			WHERE tenant_id = $1 AND type = 'HUB' AND $3::uuid IS NOT NULL`,
		`INSERT INTO whiteboard (id, tenant_id, hub_id, title, order_key, created_by, updated_by, created_at, updated_at)
			SELECT $3, tenant_id, id, 'Archived', 'a', created_by, created_by, now(), now() FROM container
			WHERE tenant_id = $1 AND type = 'HUB' AND $2::uuid IS NOT NULL`,
		`INSERT INTO realtime_document (tenant_id, kind, document_id, head_seq, snapshot_seq, created_at, updated_at)
			VALUES ($1, 'page', $2, 2, 0, now(), now()), ($1, 'whiteboard', $3, 2, 0, now(), now())`,
		`INSERT INTO realtime_update (tenant_id, kind, document_id, seq, data, created_at)
			SELECT $1, d.kind, d.id, s, '\x0001'::bytea, now() FROM generate_series(1, 2) s,
				(VALUES ('page', $2::uuid), ('whiteboard', $3::uuid)) d (kind, id)`,
	}, more...)
	further := make([]func(tenant, item shared.ID) (string, []any), 0, len(rows))
	for _, statement := range rows {
		further = append(further, func(tenant, _ shared.ID) (string, []any) {
			return statement, []any{tenant.String(), w.page.String(), w.board.String()}
		})
	}
	w.tenant, w.prefix = foreignWorkspace(ctx, t, w.store, "A task", further...)
	var account string
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT id::text FROM account WHERE tenant_id = $1`, w.tenant.String()).Scan(&account); err != nil {
		t.Fatalf("reading the account: %v", err)
	}
	w.account = shared.MustParseID(account)
	target := targetIn(t, w.tenant, w.account, freshName(t))
	insertTarget(ctx, t, w.tenant, target, crypto.Sealed{})
	w.target = target.ID

	docs, _, actor := liveService(ctx, t, postgres.NewRealtimeRepository(), "Archived")
	docs.Kinds["whiteboard"] = boardLocator{}
	actor.TenantID, actor.AccountID = w.tenant, w.account
	w.docs, w.actor = docs, actor
	return w
}

type boardLocator struct{}

func (boardLocator) Locate(ctx context.Context, actor appshared.ActorContext, id shared.ID) (realtimeservice.Place, error) {
	return textLocator("").Locate(ctx, actor, id)
}

func (w liveWorkspace) document(kind realtime.Kind) realtime.Ref {
	if kind == "page" {
		return realtime.Ref{Kind: kind, ID: w.page}
	}
	return realtime.Ref{Kind: kind, ID: w.board}
}

func (w liveWorkspace) exec(ctx context.Context, t *testing.T, statement string, args ...any) {
	t.Helper()
	if _, err := adminPool(ctx, t).Exec(ctx, statement, args...); err != nil {
		t.Fatalf("%v\n%s", err, statement)
	}
}

// restore runs a restore of the archive into the workspace, or into the one named.
func (w liveWorkspace) restore(
	ctx context.Context, t *testing.T, into shared.ID, mode domain.RestoreMode, rule domain.ConflictRule,
) {
	t.Helper()
	restoreID := freshID(t)
	if err := write(ctx, t, w.tenant, func(ctx context.Context) error {
		return restoreRepo().Insert(ctx, domain.Restore{
			ID: restoreID, TargetID: w.target, TenantID: into, SourceArchive: w.prefix, Mode: mode,
			ConflictRule: rule, Status: domain.RestorePending, RequestedBy: w.account,
		})
	}); err != nil {
		t.Fatalf("accepting the restore: %v", err)
	}
	applier := w.applier(t)
	applier.Holds, applier.Live = postgres.NewLifecycleRepository(), w.docs
	applier.Import = postgres.BackupImportRepository{Generations: w.docs}
	if _, err := applier.Apply(ctx, backupservice.ApplyInput{RestoreID: restoreID, TenantID: w.tenant}); err != nil {
		t.Fatalf("restoring: %v", err)
	}
}

// A page and a board written over while somebody has them open end on the archive's text: the
// document that grew since the archive takes nothing more, and the next opening starts from what
// the restore wrote. Its places go on after today's, so a writer can write.
func TestAMergeOverAnOpenPageAndBoardEndsOnTheArchivesText(t *testing.T) {
	ctx := context.Background()
	w := newLiveWorkspace(ctx, t)
	w.exec(ctx, t, `UPDATE page SET body = 'Today' WHERE id = $1`, w.page.String())
	for _, kind := range []realtime.Kind{"page", "whiteboard"} {
		if appended, err := w.docs.Append(ctx, w.actor, w.document(kind), 0, typedLetter); err != nil || appended.Seq != 3 {
			t.Fatalf("the %s grew at %+v, %v", kind, appended, err)
		}
	}

	w.restore(ctx, t, w.tenant, domain.RestoreMerge, domain.ConflictOverwrite)

	var body string
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT body FROM page WHERE id = $1`, w.page.String()).Scan(&body); err != nil || body != "Archived" {
		t.Fatalf("the page reads %q, %v", body, err)
	}
	for _, kind := range []realtime.Kind{"page", "whiteboard"} {
		ref := w.document(kind)
		_, err := w.docs.Append(ctx, w.actor, ref, 0, typedLetter)
		if coded := shared.AsError(err); coded == nil || coded.DetailCode != "realtime.generation_moved" || coded.Params["cause"] != "import" {
			t.Errorf("the %s's connected writer was answered %v", kind, err)
		}
		opened, err := w.docs.Open(ctx, w.actor, ref, realtime.StatedNone())
		if err != nil || opened.SeedOwed != (kind == "page") || opened.Snapshot != nil || len(opened.Updates) != 0 || opened.Head.BaseSeq != 3 {
			t.Fatalf("the %s opens as %+v, %v; want a document that starts after today's", kind, opened, err)
		}
		if opened.SeedOwed {
			if _, err := w.docs.Seed(ctx, w.actor, ref, opened.Head.Generation, emptyState); err != nil {
				t.Errorf("seeding the %s: %v", kind, err)
			}
		}
		if _, err := w.docs.Append(ctx, w.actor, ref, opened.Head.Generation, typedLetter); err != nil {
			t.Errorf("writing the %s after the restore: %v", kind, err)
		}
	}
}

// As long as no document has generations a merge leaves the live documents as they are: a writer
// writes on, whether the document grew past the archive's or stands before it.
func TestAMergeLeavesAWriterWritingWhileNoDocumentHasGenerations(t *testing.T) {
	ctx := context.Background()
	for _, rule := range []domain.ConflictRule{domain.ConflictOverwrite, domain.ConflictSkip} {
		w := newLiveWorkspace(ctx, t)
		w.docs.GateMigration = 0
		grown, begun := w.document("page"), w.document("whiteboard")
		if _, err := w.docs.Append(ctx, w.actor, grown, 0, typedLetter); err != nil {
			t.Fatal(err)
		}
		// The board's document was removed since and has begun again.
		w.exec(ctx, t, `DELETE FROM realtime_document WHERE document_id = $1`, w.board.String())
		if _, err := w.docs.Append(ctx, w.actor, begun, 0, typedLetter); err != nil {
			t.Fatal(err)
		}

		w.restore(ctx, t, w.tenant, domain.RestoreMerge, rule)

		for ref, place := range map[realtime.Ref]int64{grown: 4, begun: 2} {
			if appended, err := w.docs.Append(ctx, w.actor, ref, 0, typedLetter); err != nil || appended.Seq != place {
				t.Errorf("%s, the %s: the next update took %+v, %v; want place %d", rule, ref.Kind, appended, err, place)
			}
			if n := countIn(ctx, t, `SELECT count(*) FROM realtime_update WHERE document_id = $1`, ref.ID.String()); int64(n) != place {
				t.Errorf("%s, the %s: the log holds %d updates, want its own %d", rule, ref.Kind, n, place)
			}
		}
	}
}

// secondGeneration is the page's archived document at its second generation: seeded at place 3 and
// written on, the places before kept for retention.
const secondGeneration = `WITH doc AS (
		UPDATE realtime_document SET head_seq = 4, snapshot_seq = 3, base_seq = 2, generation = 5,
			generation_cause = 'discard', based_at = '2026-09-01T08:00:00Z'
		WHERE tenant_id = $1 AND document_id = $2 AND $3::uuid IS NOT NULL RETURNING tenant_id, document_id
	), snap AS (
		INSERT INTO realtime_snapshot (tenant_id, kind, document_id, up_to_seq, state, created_at)
		SELECT tenant_id, 'page', document_id, 3, '\x0000'::bytea, now() FROM doc
	)
	INSERT INTO realtime_update (tenant_id, kind, document_id, seq, data, created_at)
	SELECT tenant_id, 'page', document_id, 4, '\x0002'::bytea, now() FROM doc`

// A replace brings a page's live document back whole, under a generation of its own and with the
// import as its cause: whoever held the document before, at whichever generation, has another one.
func TestAReplaceBringsALiveDocumentBackUnderItsOwnGeneration(t *testing.T) {
	ctx := context.Background()
	w := newLiveWorkspace(ctx, t, secondGeneration)
	ref := w.document("page")

	w.restore(ctx, t, w.tenant, domain.RestoreReplaceTenant, domain.ConflictSkip)

	opened, err := w.docs.Open(ctx, w.actor, ref, realtime.StatedKnown(5))
	if err != nil || !opened.Moved || opened.Head.Cause != realtime.CauseImport {
		t.Errorf("a client of the archived generation was answered %+v, %v", opened, err)
	}
	opened, err = w.docs.Open(ctx, w.actor, ref, realtime.StatedNone())
	if err != nil || opened.Head.Generation == 0 || opened.Head.BaseSeq != 2 || opened.SeedOwed || opened.Snapshot == nil || len(opened.Updates) != 1 {
		t.Errorf("the page opens as %+v, %v; want the archived generation's state and update", opened, err)
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM realtime_update WHERE document_id = $1`, w.page.String()); n != 3 {
		t.Errorf("%d updates came back, want the archive's three", n)
	}
	var based time.Time
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT based_at FROM realtime_document WHERE document_id = $1`,
		w.page.String()).Scan(&based); err != nil || !based.Equal(archivedReset) {
		t.Errorf("the generations before ended at %v, %v; want the archive's moment", based, err)
	}
}

// Where no document has generations yet, an archive from where they do comes back as the text its
// last generation held, and a writer writes on.
func TestAnArchiveOfGenerationsComesBackWhereNoneAreKept(t *testing.T) {
	ctx := context.Background()
	w := newLiveWorkspace(ctx, t, secondGeneration, `UPDATE realtime_document SET base_seq = 2, generation = 6, seed_owed = true
		WHERE tenant_id = $1 AND document_id = $3 AND $2::uuid IS NOT NULL`)
	w.docs.GateMigration = 0

	w.restore(ctx, t, w.tenant, domain.RestoreReplaceTenant, domain.ConflictSkip)

	for kind, want := range map[realtime.Kind]struct {
		snapshot bool
		updates  int
		next     int64
	}{"page": {true, 1, 5}, "whiteboard": {false, 0, 3}} {
		opened, err := w.docs.Open(ctx, w.actor, w.document(kind), realtime.Stated{})
		if err != nil || opened.Head.Generation != 0 || (opened.Snapshot != nil) != want.snapshot || len(opened.Updates) != want.updates {
			t.Errorf("the %s opens as %+v, %v", kind, opened, err)
		}
		if appended, err := w.docs.Append(ctx, w.actor, w.document(kind), 0, typedLetter); err != nil || appended.Seq != want.next {
			t.Errorf("the %s's next update took %+v, %v; want place %d", kind, appended, err, want.next)
		}
	}
}

// A copy of a workspace has pages of its own, and each keeps its live document's history.
func TestACopyOfAWorkspaceKeepsItsPagesLiveDocuments(t *testing.T) {
	ctx := context.Background()
	w := newLiveWorkspace(ctx, t)
	minted := freshID(t)

	w.restore(ctx, t, minted, domain.RestoreNewTenant, domain.ConflictSkip)

	for table, kind := range map[string]realtime.Kind{"page": "page", "whiteboard": "whiteboard"} {
		var id string
		if err := adminPool(ctx, t).QueryRow(ctx, `SELECT id::text FROM `+table+` WHERE tenant_id = $1`, minted.String()).Scan(&id); err != nil {
			t.Fatalf("the copy's %s: %v", table, err)
		}
		head := w.head(ctx, t, minted, realtime.Ref{Kind: kind, ID: shared.MustParseID(id)})
		if head.Seq != 2 || head.Generation == 0 {
			t.Errorf("the copy's %s has the live document %+v, want the archive's two updates", table, head)
		}
	}
}

func (w liveWorkspace) head(ctx context.Context, t *testing.T, tenant shared.ID, ref realtime.Ref) realtime.Head {
	t.Helper()
	var head realtime.Head
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		head, err = postgres.NewRealtimeRepository().Head(ctx, ref)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return head
}

// With generations or without, a replace brings no live document back whose page or board was
// deleted for good since the archive, or went with its hub.
func TestAReplaceKeepsADeletedPagesTextOutOnBothSidesOfTheGate(t *testing.T) {
	ctx := context.Background()
	for _, gate := range []int64{0, 489} {
		w := newOwnedDocuments(ctx, t)
		w.deleteSinceTheArchive(ctx, t)
		docs, _, _ := liveService(ctx, t, postgres.NewRealtimeRepository(), "Text")
		docs.GateMigration = gate

		w.restore(ctx, t, w.tenant, domain.RestoreReplaceTenant, func(applier *backupservice.Applier) {
			applier.Live, applier.Import = docs, postgres.BackupImportRepository{Generations: docs}
		})

		if n := unownedRows(ctx, t, w.tenant); n != 0 {
			t.Errorf("gate at %d: %d live-document rows no page or board owns", gate, n)
		}
		if n := countIn(ctx, t, `SELECT count(*) FROM realtime_document WHERE tenant_id = $1 AND (generation <> 0) = $2`,
			w.tenant.String(), gate != 0); n != 2 {
			t.Errorf("gate at %d: %d documents came back as the gate has them, want the page's and the board's", gate, n)
		}
	}
}
