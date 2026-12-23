// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	backupservice "github.com/Jersyfi/hubtask/core/application/service/backup"
	domain "github.com/Jersyfi/hubtask/core/domain/model/backup"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/crypto"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// ownedDocuments is a workspace archived with six live documents of three rows each: a page and a
// board that stay, a page and a board deleted for good since, and a page and a board whose hub was
// purged since, which the journal names alone. A seventh document had no owner when the archive was
// taken.
type ownedDocuments struct {
	foreignRestore
	tenant, account              shared.ID
	keptPage, keptBoard          shared.ID
	deletedPage, deletedBoard    shared.ID
	purgedHub, hubPage, hubBoard shared.ID
	unowned                      shared.ID
	prefix                       string
}

func newOwnedDocuments(ctx context.Context, t *testing.T) ownedDocuments {
	t.Helper()
	w := ownedDocuments{
		foreignRestore: newForeignRestore(ctx, t),
		keptPage:       freshID(t), keptBoard: freshID(t), deletedPage: freshID(t), deletedBoard: freshID(t),
		purgedHub: freshID(t), hubPage: freshID(t), hubBoard: freshID(t), unowned: freshID(t),
	}
	var rows []func(tenant, item shared.ID) (string, []any)
	row := func(statement string, ids ...shared.ID) {
		rows = append(rows, func(tenant, _ shared.ID) (string, []any) {
			args := []any{tenant.String()}
			for _, id := range ids {
				args = append(args, id.String())
			}
			return statement, args
		})
	}
	row(`INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
		SELECT $2, tenant_id, 'HUB', 'Purged', 'b0', created_by FROM container WHERE tenant_id = $1 AND type = 'HUB'`, w.purgedHub)
	for _, id := range []shared.ID{w.keptPage, w.deletedPage, w.hubPage} {
		row(`INSERT INTO page (id, tenant_id, hub_id, title, body, order_key, created_by, updated_by, created_at, updated_at)
			SELECT $2::uuid, tenant_id, id, 'P', 'Text', 'a', created_by, created_by, now(), now() FROM container
			WHERE tenant_id = $1 AND type = 'HUB' AND (id = $3) = ($2::uuid = $4::uuid)`, id, w.purgedHub, w.hubPage)
		w.liveDocument(row, "page", id)
	}
	for _, id := range []shared.ID{w.keptBoard, w.deletedBoard, w.hubBoard} {
		row(`INSERT INTO whiteboard (id, tenant_id, hub_id, title, order_key, created_by, updated_by, created_at, updated_at)
			SELECT $2::uuid, tenant_id, id, 'B', 'a', created_by, created_by, now(), now() FROM container
			WHERE tenant_id = $1 AND type = 'HUB' AND (id = $3) = ($2::uuid = $4::uuid)`, id, w.purgedHub, w.hubBoard)
		w.liveDocument(row, "whiteboard", id)
	}
	w.liveDocument(row, "page", w.unowned)
	w.tenant, w.prefix = foreignWorkspace(ctx, t, w.store, "A task", rows...)
	var account string
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT id::text FROM account WHERE tenant_id = $1`,
		w.tenant.String()).Scan(&account); err != nil {
		t.Fatalf("reading the account: %v", err)
	}
	w.account = shared.MustParseID(account)
	target := targetIn(t, w.tenant, w.account, freshName(t))
	insertTarget(ctx, t, w.tenant, target, crypto.Sealed{})
	w.target = target.ID
	return w
}

// liveDocument is a document of an update, and of a snapshot and an update after it.
func (ownedDocuments) liveDocument(row func(string, ...shared.ID), kind string, id shared.ID) {
	row(`INSERT INTO realtime_document (tenant_id, kind, document_id, head_seq, snapshot_seq, created_at, updated_at)
		VALUES ($1, '`+kind+`', $2, 2, 1, now(), now())`, id)
	row(`INSERT INTO realtime_update (tenant_id, kind, document_id, seq, data, created_at)
		SELECT $1::uuid, '`+kind+`', $2::uuid, s, '\x0001'::bytea, now() FROM generate_series(1, 2) s`, id)
	row(`INSERT INTO realtime_snapshot (tenant_id, kind, document_id, up_to_seq, state, created_at)
		VALUES ($1, '`+kind+`', $2, 1, '\x0000'::bytea, now())`, id)
}

// deleteSinceTheArchive removes what the workspace deleted for good after the archive was taken,
// each with the journal's entry the removal leaves.
func (w ownedDocuments) deleteSinceTheArchive(ctx context.Context, t *testing.T) {
	t.Helper()
	admin := adminPool(ctx, t)
	for _, gone := range []struct {
		table string
		id    shared.ID
	}{{"page", w.deletedPage}, {"whiteboard", w.deletedBoard}, {"container", w.purgedHub}} {
		if _, err := admin.Exec(ctx, `DELETE FROM `+gone.table+` WHERE id = $1`, gone.id.String()); err != nil {
			t.Fatalf("deleting the %s for good: %v", gone.table, err)
		}
		if _, err := admin.Exec(ctx, `INSERT INTO deletion_journal (tenant_id, entity, entity_id, deleted_at, reason)
			VALUES ($1, $2, $3, now() + interval '1 minute', 'USER')`, w.tenant.String(), gone.table, gone.id.String()); err != nil {
			t.Fatalf("journalling the %s: %v", gone.table, err)
		}
	}
	if _, err := admin.Exec(ctx, `DELETE FROM realtime_document WHERE document_id = $1`, w.unowned.String()); err != nil {
		t.Fatalf("removing the unowned document: %v", err)
	}
}

func (w ownedDocuments) restore(
	ctx context.Context, t *testing.T, into shared.ID, mode domain.RestoreMode, prepare func(*backupservice.Applier),
) domain.Report {
	t.Helper()
	restoreID := freshID(t)
	if err := write(ctx, t, w.tenant, func(ctx context.Context) error {
		return restoreRepo().Insert(ctx, domain.Restore{
			ID: restoreID, TargetID: w.target, TenantID: into, SourceArchive: w.prefix, Mode: mode,
			ConflictRule: domain.ConflictOverwrite, Status: domain.RestorePending, RequestedBy: w.account,
		})
	}); err != nil {
		t.Fatalf("accepting the restore: %v", err)
	}
	applier := w.applier(t)
	applier.Holds = postgres.NewLifecycleRepository()
	if prepare != nil {
		prepare(&applier)
	}
	report, err := applier.Apply(ctx, backupservice.ApplyInput{RestoreID: restoreID, TenantID: w.tenant})
	if err != nil {
		t.Fatalf("restoring: %v", err)
	}
	return report
}

// unownedRows counts the live documents' rows of a workspace whose page or board is not there.
func unownedRows(ctx context.Context, t *testing.T, tenant shared.ID) int {
	t.Helper()
	return countIn(ctx, t, `SELECT count(*) FROM (
			SELECT tenant_id, kind, document_id FROM realtime_document
			UNION ALL SELECT tenant_id, kind, document_id FROM realtime_update
			UNION ALL SELECT tenant_id, kind, document_id FROM realtime_snapshot) l
		WHERE tenant_id = $1
			AND NOT EXISTS (SELECT 1 FROM page p WHERE l.kind = 'page' AND p.tenant_id = l.tenant_id AND p.id = l.document_id)
			AND NOT EXISTS (SELECT 1 FROM whiteboard b
				WHERE l.kind = 'whiteboard' AND b.tenant_id = l.tenant_id AND b.id = l.document_id)`, tenant.String())
}

// What was deleted for good since the archive stays gone with its text (backup-restore.md §7): a
// live document holds that text, and one whose page or board stays out would have no owner to ever
// remove it. The documents of the pages and boards that come back come back whole.
func TestARestoreBringsNoLiveDocumentBackWithoutItsPageOrBoard(t *testing.T) {
	ctx := context.Background()
	for _, mode := range []domain.RestoreMode{domain.RestoreReplaceTenant, domain.RestoreMerge, domain.RestoreNewTenant} {
		w := newOwnedDocuments(ctx, t)
		w.deleteSinceTheArchive(ctx, t)
		into := w.tenant
		if mode == domain.RestoreNewTenant {
			into = freshID(t)
		}

		report := w.restore(ctx, t, into, mode, nil)

		if n := unownedRows(ctx, t, into); n != 0 {
			t.Errorf("%s: %d live-document rows no page or board owns", mode, n)
		}
		if mode != domain.RestoreReplaceTenant {
			continue
		}
		for _, id := range []shared.ID{w.keptPage, w.keptBoard} {
			for table, want := range map[string]int{"realtime_document": 1, "realtime_update": 2, "realtime_snapshot": 1} {
				if n := countIn(ctx, t, `SELECT count(*) FROM `+table+` WHERE document_id = $1`, id.String()); n != want {
					t.Errorf("%s: %d rows of %s came back with their owner, want %d", mode, n, table, want)
				}
			}
		}
		if report.Withheld[domain.WithheldOrphaned] != 4 {
			t.Errorf("%s: the report holds back %v, want the 4 rows of the document without an owner as orphaned", mode, report.Withheld)
		}
	}
}
