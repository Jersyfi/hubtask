// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
	"github.com/Jersyfi/hubtask/test/dbtest"
)

// beforeTheWaitingCase is the last version without migration 0481.
const beforeTheWaitingCase = 480

// Migration 0481 lets a privacy case wait with its reason (data-protection.md §4): BLOCKED is
// admitted by the status check it replaces by name, the refusal is whole or absent and stands only
// on a waiting case or one rejected while it waited, and the open-state reads of the previous
// release still answer. Run as the owner, neither superuser nor BYPASSRLS.
func TestTheMigrationLetsACaseWaitWithItsReason(t *testing.T) {
	ctx := context.Background()
	const name = "dsr_blocked_migration"
	ownerDSN, _ := managedDatabase(ctx, t, name)
	if err := dbtest.MigrateTo(ctx, ownerDSN, beforeTheWaitingCase); err != nil {
		t.Fatalf("migrating to %d: %v", beforeTheWaitingCase, err)
	}
	adminDSN := regexp.MustCompile(`/[^/?]+(\?|$)`).ReplaceAllString(dbtest.Start(t).AdminDSN, "/"+name+"$1")
	admin, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	waitingID := freshID(t)
	tenant, waiting, other := freshID(t).String(), waitingID.String(), freshID(t).String()
	exec := func(sql string, args ...any) error {
		_, err := admin.Exec(ctx, sql, args...)
		return err
	}
	if err := exec(`INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'dsr-wait', 'W')`, tenant); err != nil {
		t.Fatalf("seeding the workspace: %v", err)
	}
	for _, id := range []string{waiting, other} {
		if err := exec(`INSERT INTO data_subject_request (id, tenant_id, subject_email, kind, status, due_at)
		    VALUES ($1, $2, 'someone@example.test', 'ERASURE', 'IN_PROGRESS', now() + interval '30 days')`,
			id, tenant); err != nil {
			t.Fatalf("seeding a case: %v", err)
		}
	}

	var named bool
	if err := admin.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_constraint
	    WHERE conname = 'data_subject_request_status_check')`).Scan(&named); err != nil || !named {
		t.Fatalf("the status check is not named data_subject_request_status_check before 0481 (%v)", err)
	}
	if err := exec(`UPDATE data_subject_request SET status = 'BLOCKED' WHERE id = $1`, waiting); err == nil {
		t.Fatal("BLOCKED was admitted before 0481")
	}

	if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
		t.Fatalf("migrating: %v", err)
	}

	block := `UPDATE data_subject_request SET status = 'BLOCKED', refusal_code = 'privacy.erasure_blocked_by_rule',
	    refusal_params = '{"rules": 2}', refused_at = now() WHERE id = $1`
	if err := exec(block, waiting); err != nil {
		t.Fatalf("a waiting case with its reason was refused: %v", err)
	}
	if err := exec(`UPDATE data_subject_request SET status = 'BLOCKED', refusal_code = 'privacy.erasure_gave_up',
	    refusal_params = '{"attempts": 5}' WHERE id = $1`, other); err == nil {
		t.Error("a reason without its moment was admitted")
	}
	if err := exec(`UPDATE data_subject_request SET refusal_code = 'privacy.erasure_gave_up',
	    refusal_params = '{"attempts": 5}', refused_at = now() WHERE id = $1`, other); err == nil {
		t.Error("a reason on a case in progress was admitted")
	}

	for _, open := range []string{
		`SELECT count(*) FROM data_subject_request WHERE tenant_id = $1 AND status IN ('RECEIVED','IN_PROGRESS')`,
		`SELECT count(*) FROM data_subject_request WHERE tenant_id = $1 AND status IN ('RECEIVED','IN_PROGRESS','BLOCKED')`,
	} {
		var n int
		if err := admin.QueryRow(ctx, open, tenant).Scan(&n); err != nil || n == 0 {
			t.Errorf("an open-state read answered %d (%v): %s", n, err, open)
		}
	}
	var oldIndex, newIndexValid bool
	if err := admin.QueryRow(ctx, `SELECT
	    EXISTS (SELECT 1 FROM pg_class WHERE relname = 'dsr_open_idx'),
	    coalesce((SELECT i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
	              WHERE c.relname = 'dsr_open_v2_idx'), false)`).Scan(&oldIndex, &newIndexValid); err != nil {
		t.Fatalf("reading the indexes: %v", err)
	}
	if oldIndex || !newIndexValid {
		t.Errorf("dsr_open_idx present %v, dsr_open_v2_idx valid %v", oldIndex, newIndexValid)
	}

	// The completion a re-applied erasure writes clears why the case waited; without that the
	// refusal's state check refuses it.
	tx, err := admin.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
		t.Fatalf("scoping: %v", err)
	}
	mode := "ANONYMIZE"
	completed, err := sqlc.New(tx).CompleteReappliedErasure(ctx, sqlc.CompleteReappliedErasureParams{
		ErasureMode: &mode,
		CompletedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
		ID:          uuidOf(waitingID),
	})
	if err != nil || completed != 1 {
		t.Fatalf("a waiting case's re-applied erasure completed %d rows (%v)", completed, err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("rollback: %v", err)
	}

	if err := exec(`UPDATE data_subject_request SET status = 'REJECTED', rejection_reason = 'not ours',
	    completed_at = now() WHERE id = $1`, waiting); err != nil {
		t.Errorf("a waiting case rejected with its reason kept was refused: %v", err)
	}
	var code string
	if err := admin.QueryRow(ctx, `SELECT refusal_code FROM data_subject_request WHERE id = $1`, waiting).
		Scan(&code); err != nil || code != "privacy.erasure_blocked_by_rule" {
		t.Errorf("the rejected case's reason is %q (%v)", code, err)
	}
}
