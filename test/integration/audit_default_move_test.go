// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	repository "github.com/Jersyfi/hubtask/core/application/repository/audit"
	auditservice "github.com/Jersyfi/hubtask/core/application/service/audit"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	auditadapter "github.com/Jersyfi/hubtask/infrastructure/audit"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/test/dbtest"
)

// Moving a month out of the trail's catch-all partition detaches it, and the detach holds the lock
// every audit write of every workspace waits on until the move commits (RB-A34). This bounds that
// length with 10,000 rows in the default, on a database whose owner is a superuser and on one whose
// owner is neither superuser nor BYPASSRLS, and pins the error the attach raises for a row of a
// workspace that no longer exists. It logs whether the trail's delete trigger fires on the detached
// default; the move deletes under the purge marker either way.
func TestTheDefaultMonthMovesUnderAShortLock(t *testing.T) {
	ctx := context.Background()

	t.Run("on a self-hosted database", func(t *testing.T) {
		_, ownerDSN := databaseMigratedTo(ctx, t, "audit_move_self", latestMigration(t))
		appDSN := rewrite(t, ownerDSN, "hubtask_app", dbtest.AppPassword, "audit_move_self")
		probeTheMove(ctx, t, ownerDSN, appDSN)
	})
	t.Run("on a managed database", func(t *testing.T) {
		ownerDSN, appDSN := managedDatabase(ctx, t, "audit_move_managed")
		if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
			t.Fatalf("migrating: %v", err)
		}
		probeTheMove(ctx, t, ownerDSN, appDSN)
	})
}

const (
	moveFirst  = "31111111-1111-4111-8111-111111111111"
	moveSecond = "32222222-2222-4222-8222-222222222222"
	moveGone   = "3fffffff-ffff-4fff-8fff-ffffffffffff"
)

// moveMonth has no partition: the trail's first is 2026-08, and later ones are made by the leader.
var moveMonth = time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)

func probeTheMove(ctx context.Context, t *testing.T, ownerDSN, appDSN string) {
	t.Helper()
	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatalf("application pool: %v", err)
	}
	defer app.Close()
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	defer owner.Close()

	for i, id := range []string{moveFirst, moveSecond} {
		inRawTenant(ctx, t, app, id, true, func(tx pgx.Tx) {
			if _, err := tx.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Move')`,
				id, []string{"move-first", "move-second"}[i]); err != nil {
				t.Fatalf("writing a workspace: %v", err)
			}
			seedDefault(ctx, t, tx, id, moveMonth, 5000)
		})
	}

	// The lock's length: from the detach to the commit, every audit write waits.
	var detach, attach, whole time.Duration
	var moved int64
	var u1 string
	func() {
		tx, err := owner.Begin(ctx)
		if err != nil {
			t.Fatalf("begin: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		start := time.Now()
		if _, err := tx.Exec(ctx, `ALTER TABLE audit_log DETACH PARTITION audit_log_default`); err != nil {
			t.Fatalf("detaching: %v", err)
		}
		detach = time.Since(start)
		u1 = deleteWithoutMarker(ctx, t, tx)
		var made *string
		if err := tx.QueryRow(ctx, `SELECT ensure_audit_partition($1::date)`, moveMonth).Scan(&made); err != nil || made == nil {
			t.Fatalf("making the month's partition (%v, %v)", made, err)
		}
		for _, id := range []string{moveFirst, moveSecond} {
			moved += moveOne(ctx, t, tx, id, moveMonth)
		}
		attachStart := time.Now()
		if _, err := tx.Exec(ctx, `ALTER TABLE audit_log ATTACH PARTITION audit_log_default DEFAULT`); err != nil {
			t.Fatalf("attaching: %v", err)
		}
		attach = time.Since(attachStart)
		if err := tx.Commit(ctx); err != nil {
			t.Fatalf("commit: %v", err)
		}
		whole = time.Since(start)
	}()
	if moved != 10000 {
		t.Errorf("moved %d rows, want 10000", moved)
	}
	t.Logf("the lock's length: 10,000 rows moved; detach %s, attach %s, detach to commit %s", detach, attach, whole)
	// Measured at about 80 ms. Past a second the leader would make every audit write wait too long,
	// and the move belongs to an operator in a quiet hour instead.
	if whole > time.Second {
		t.Errorf("the move held the trail's lock for %s, over the second the leader's move is bound by", whole)
	}
	t.Logf("the trail's delete trigger on the detached default: %s", u1)

	// A row of a workspace that no longer exists: the loop over tenant never reaches it, and the
	// attach meets it. The next month, since the first now has its partition.
	next := moveMonth.AddDate(0, 1, 0)
	inRawTenant(ctx, t, app, moveGone, true, func(tx pgx.Tx) {
		seedDefault(ctx, t, tx, moveGone, next, 1)
	})
	inRawTenant(ctx, t, app, moveFirst, true, func(tx pgx.Tx) {
		seedDefault(ctx, t, tx, moveFirst, next, 10)
	})
	tx, err := owner.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `ALTER TABLE audit_log DETACH PARTITION audit_log_default`); err != nil {
		t.Fatalf("detaching: %v", err)
	}
	var made *string
	if err := tx.QueryRow(ctx, `SELECT ensure_audit_partition($1::date)`, next).Scan(&made); err != nil || made == nil {
		t.Fatalf("making the next month's partition (%v, %v)", made, err)
	}
	moveOne(ctx, t, tx, moveFirst, next)
	_, err = tx.Exec(ctx, `ALTER TABLE audit_log ATTACH PARTITION audit_log_default DEFAULT`)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("the attach with a gone workspace's row answered %v, want a refusal", err)
	}
	// The move undoes itself on exactly this code.
	if pgErr.Code != "23514" {
		t.Errorf("the attach refused with %s (%s), want check_violation", pgErr.Code, pgErr.Message)
	}
}

// seedDefault writes rows of the month as the application writes them, into the default.
func seedDefault(ctx context.Context, t *testing.T, tx pgx.Tx, tenant string, month time.Time, n int) {
	t.Helper()
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_log (id, tenant_id, seq, occurred_at, action, outcome, actor_type, hash)
		SELECT gen_random_uuid(), $1, s.n + coalesce((SELECT max(seq) FROM audit_log WHERE tenant_id = $1), 0),
		       $2::timestamptz + s.n * interval '1 minute', 'probe.written', 'SUCCESS', 'SYSTEM', '\x00'
		FROM generate_series(1, $3::int) AS s(n)`, tenant, month, n); err != nil {
		t.Fatalf("seeding the default: %v", err)
	}
}

// moveOne copies one workspace's rows of the month whole and deletes them from the detached
// default under the purge marker, reading as that workspace.
func moveOne(ctx context.Context, t *testing.T, tx pgx.Tx, tenant string, month time.Time) int64 {
	t.Helper()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
		t.Fatalf("setting the workspace: %v", err)
	}
	copied, err := tx.Exec(ctx, `
		INSERT INTO audit_log SELECT d.* FROM audit_log_default d
		WHERE d.tenant_id = $1 AND d.occurred_at >= $2 AND d.occurred_at < $2::timestamptz + interval '1 month'`,
		tenant, month)
	if err != nil {
		t.Fatalf("copying: %v", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('hubtask.trail_purge', $1, true)`, tenant); err != nil {
		t.Fatalf("setting the marker: %v", err)
	}
	deleted, err := tx.Exec(ctx, `
		DELETE FROM audit_log_default d
		WHERE d.tenant_id = $1 AND d.occurred_at >= $2 AND d.occurred_at < $2::timestamptz + interval '1 month'`,
		tenant, month)
	if err != nil {
		t.Fatalf("deleting: %v", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('hubtask.trail_purge', '', true), set_config('app.tenant_id', '', true)`); err != nil {
		t.Fatalf("clearing: %v", err)
	}
	if copied.RowsAffected() != deleted.RowsAffected() {
		t.Errorf("copied %d and deleted %d", copied.RowsAffected(), deleted.RowsAffected())
	}
	return copied.RowsAffected()
}

// deleteWithoutMarker tries one delete on the detached default without the purge marker, inside a
// savepoint, and tells whether the trail's trigger refused it.
func deleteWithoutMarker(ctx context.Context, t *testing.T, tx pgx.Tx) string {
	t.Helper()
	inner, err := tx.Begin(ctx)
	if err != nil {
		t.Fatalf("savepoint: %v", err)
	}
	defer func() { _ = inner.Rollback(ctx) }()
	if _, err := inner.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, moveFirst); err != nil {
		t.Fatalf("setting the workspace: %v", err)
	}
	tag, err := inner.Exec(ctx, `DELETE FROM audit_log_default WHERE tenant_id = $1`, moveFirst)
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr):
		return "the trigger fires on the detached default: " + pgErr.Code + " " + pgErr.Message
	case err != nil:
		t.Fatalf("deleting: %v", err)
	}
	return "the trigger does not fire on the detached default: " + tag.String()
}

// While the move waits for its exclusive lock, every audit write of every workspace queues behind
// it. So it waits for a reader that holds the trail open for a second at most, then fails, and the
// leader tries again the next hour.
func TestTheMoveGivesWayToAnOpenReader(t *testing.T) {
	ctx := context.Background()
	admin, _ := databaseMigratedTo(ctx, t, "audit_move_wait", latestMigration(t))
	app := appPoolOf(ctx, t, "audit_move_wait")
	tenant := freshID(t)
	if _, err := admin.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Wait')`,
		tenant.String(), slugOf(tenant)); err != nil {
		t.Fatalf("seeding the tenant: %v", err)
	}
	if _, err := admin.Exec(ctx, `
		INSERT INTO audit_log (id, tenant_id, seq, occurred_at, action, outcome, actor_type, hash)
		VALUES (gen_random_uuid(), $1, 1, $2, 'container.created', 'SUCCESS', 'SYSTEM', '\x00')`,
		tenant.String(), moveMonth); err != nil {
		t.Fatalf("writing a stray entry: %v", err)
	}

	reader, err := admin.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = reader.Rollback(ctx) }()
	if _, err := reader.Exec(ctx, `LOCK audit_log IN ACCESS SHARE MODE`); err != nil {
		t.Fatalf("holding the trail open: %v", err)
	}

	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	start := time.Now()
	_, err = app.Exec(callCtx, `SELECT * FROM move_audit_default_month(NULL)`)
	took := time.Since(start)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
		t.Errorf("the move behind an open reader answered %v, want lock_not_available", err)
	}
	if took > 2*time.Second {
		t.Errorf("the move waited %s for its lock, want about a second at most", took)
	}
}

// Entries that landed in the catch-all partition move into their month, each workspace's whole and
// as its own (UC-AUD-07 check 3): the month then goes whole like any other with each workspace's
// count, and the chain still verifies. A row of a workspace that no longer exists stops its
// month's move without deleting anything; once the journal records the month as left over, the
// next move takes the month after it.
func TestAStrayMonthMovesIntoItsOwnPartition(t *testing.T) {
	ctx := context.Background()
	admin, _ := databaseMigratedTo(ctx, t, "audit_move", latestMigration(t))
	app := appPoolOf(ctx, t, "audit_move")
	unitOfWork := postgres.NewUnitOfWork(app)
	partitions := postgres.NewAuditPartitionRepository()
	sink := postgres.NewAuditSink(generator{t})

	first, second := freshID(t), freshID(t)
	for _, tenant := range []shared.ID{first, second} {
		if _, err := admin.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Move')`,
			tenant.String(), slugOf(tenant)); err != nil {
			t.Fatalf("seeding the tenant: %v", err)
		}
	}
	now := time.Now().UTC()
	stray := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -20, 0)
	write := func(tenant shared.ID, at time.Time) {
		t.Helper()
		entry := auditEntry(tenant, "container.created", "move")
		entry.OccurredAt = at
		if err := unitOfWork.Within(ctx, persistence.Scope{TenantID: tenant},
			func(ctx context.Context) error { return sink.Append(ctx, entry) }); err != nil {
			t.Fatalf("appending: %v", err)
		}
	}
	write(first, stray.AddDate(0, 0, 3))
	write(first, stray.AddDate(0, 0, 4))
	write(second, stray.AddDate(0, 0, 5))

	move := func() repository.TrailMove {
		t.Helper()
		var moved repository.TrailMove
		if err := unitOfWork.Within(ctx, persistence.SystemScope(), func(ctx context.Context) error {
			var err error
			moved, err = partitions.MoveDefaultMonth(ctx)
			return err
		}); err != nil {
			t.Fatalf("moving: %v", err)
		}
		return moved
	}
	inDefault := func(month time.Time) int {
		t.Helper()
		var n int
		if err := admin.QueryRow(ctx, `SELECT count(*) FROM audit_log_default
			WHERE occurred_at >= $1 AND occurred_at < $1::timestamptz + interval '1 month'`, month).Scan(&n); err != nil {
			t.Fatalf("counting the default: %v", err)
		}
		return n
	}

	moved := move()
	if moved.Outcome != repository.TrailMoved || moved.Entries != 3 || !moved.Month.Equal(stray) {
		t.Fatalf("the move answered %+v, want 3 entries of %s moved", moved, stray.Format("2006-01"))
	}
	if left := inDefault(stray); left != 0 {
		t.Errorf("%d entries of the month are still in the default", left)
	}
	// Each workspace still sees its own entries, and only those.
	for tenant, want := range map[shared.ID]int{first: 2, second: 1} {
		var seen int
		if err := admin.QueryRow(ctx, `SELECT count(*) FROM `+"audit_log_"+stray.Format("2006_01")+` WHERE tenant_id = $1`,
			tenant.String()).Scan(&seen); err != nil || seen != want {
			t.Errorf("the month's partition holds %d of the workspace's entries (%v), want %d", seen, err, want)
		}
	}
	verifier := auditservice.VerifyAuditChain{
		Trail: auditTrailRepo(), Chain: auditadapter.Links{}, Authorizer: permissive{},
		Audit: sink, UnitOfWork: unitOfWork, Clock: portclock.Fixed(now),
	}
	found, err := verifier.Execute(ctx, auditActor(first), repository.Period{From: stray, To: stray.AddDate(0, 1, 0)})
	if err != nil || !found.Valid || found.Checked != 2 {
		t.Fatalf("the moved chain: %+v (%v), want two entries that verify", found, err)
	}

	// The moved month is aged, and goes whole with each workspace's count.
	var drops []repository.TrailDrop
	if err := unitOfWork.Within(ctx, persistence.SystemScope(), func(ctx context.Context) error {
		drops, err = partitions.DropAged(ctx, 400)
		return err
	}); err != nil {
		t.Fatalf("dropping: %v", err)
	}
	counts := map[shared.ID]int64{}
	for _, d := range drops {
		if d.Outcome == repository.TrailDropped && d.Month.Equal(stray) {
			counts[d.Workspace] = d.Entries
		}
	}
	if counts[first] != 2 || counts[second] != 1 {
		t.Errorf("the drop counted %v, want 2 and 1", counts)
	}

	// A row of a workspace that is gone: its month stays where it is, whole.
	gone := freshID(t)
	blocked := stray.AddDate(0, 1, 0)
	write(first, blocked.AddDate(0, 0, 2))
	if _, err := admin.Exec(ctx, `
		INSERT INTO audit_log (id, tenant_id, seq, occurred_at, action, outcome, actor_type, hash)
		VALUES (gen_random_uuid(), $1, 1, $2, 'container.created', 'SUCCESS', 'SYSTEM', '\x00')`,
		gone.String(), blocked.AddDate(0, 0, 9)); err != nil {
		t.Fatalf("writing the gone workspace's row: %v", err)
	}
	next := blocked.AddDate(0, 1, 0)
	write(second, next.AddDate(0, 0, 1))

	leftOver := move()
	if leftOver.Outcome != repository.TrailLeftOver || leftOver.Entries != 0 || !leftOver.Month.Equal(blocked) {
		t.Fatalf("the move answered %+v, want %s left over", leftOver, blocked.Format("2006-01"))
	}
	if left := inDefault(blocked); left != 2 {
		t.Errorf("the left-over month holds %d entries in the default, want both still there", left)
	}
	if _, err := admin.Exec(ctx, `
		INSERT INTO instance_event (id, occurred_at, action, details)
		VALUES (gen_random_uuid(), now(), 'retention.default_month_left_over',
		        jsonb_build_object('table', 'audit_log', 'month', $1::date))`, blocked); err != nil {
		t.Fatalf("recording the month as left over: %v", err)
	}
	if after := move(); after.Outcome != repository.TrailMoved || after.Entries != 1 || !after.Month.Equal(next) {
		t.Errorf("after the left-over month the move answered %+v, want %s moved", after, next.Format("2006-01"))
	}
	if left := inDefault(blocked); left != 2 {
		t.Errorf("the left-over month holds %d entries in the default after the next move, want 2", left)
	}

	// A month only a gone workspace's entry holds: counted among the aged, found, and left over.
	lonely := next.AddDate(0, 1, 0)
	if _, err := admin.Exec(ctx, `
		INSERT INTO audit_log (id, tenant_id, seq, occurred_at, action, outcome, actor_type, hash)
		VALUES (gen_random_uuid(), $1, 2, $2, 'container.created', 'SUCCESS', 'SYSTEM', '\x00')`,
		gone.String(), lonely.AddDate(0, 0, 3)); err != nil {
		t.Fatalf("writing the gone workspace's second row: %v", err)
	}
	if err := unitOfWork.Within(ctx, persistence.SystemScope(), func(ctx context.Context) error {
		drops, err = partitions.DropAged(ctx, 400)
		return err
	}); err != nil {
		t.Fatalf("dropping: %v", err)
	}
	var aged int64 = -1
	for _, d := range drops {
		if d.Outcome == repository.TrailDefaultAged {
			aged = d.Entries
		}
	}
	// The left-over month's two entries and the lonely month's one.
	if aged != 3 {
		t.Errorf("the default's aged entries were counted %d, want 3", aged)
	}
	if lone := move(); lone.Outcome != repository.TrailLeftOver || !lone.Month.Equal(lonely) {
		t.Errorf("the move answered %+v, want %s left over", lone, lonely.Format("2006-01"))
	}
	if _, err := admin.Exec(ctx, `
		INSERT INTO instance_event (id, occurred_at, action, details)
		VALUES (gen_random_uuid(), now(), 'retention.default_month_left_over',
		        jsonb_build_object('table', 'audit_log', 'month', $1::date))`, lonely); err != nil {
		t.Fatalf("recording the lonely month as left over: %v", err)
	}
	if nothing := move(); nothing.Outcome != "" {
		t.Errorf("with only a left-over month the move answered %+v, want nothing", nothing)
	}
}

// The drop's default count and the move read the default one workspace at a time, so their length
// grows with the number of workspaces (security-performance.md §3, measured at 1,000). This seeds
// 1,000 workspaces and times, on both databases, the drop's pass over the default and a move of
// 10,000 entries held by ten workspaces, then of 10,000 entries spread over all of them. A move is
// bound by the second the leader's move may make every audit write wait.
func TestTheMoveAtAThousandWorkspaces(t *testing.T) {
	ctx := context.Background()
	t.Run("on a self-hosted database", func(t *testing.T) {
		_, ownerDSN := databaseMigratedTo(ctx, t, "audit_scale_self", latestMigration(t))
		timeTheMoveAtScale(ctx, t, rewrite(t, ownerDSN, "hubtask_app", dbtest.AppPassword, "audit_scale_self"))
	})
	t.Run("on a managed database", func(t *testing.T) {
		ownerDSN, appDSN := managedDatabase(ctx, t, "audit_scale_managed")
		if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
			t.Fatalf("migrating: %v", err)
		}
		timeTheMoveAtScale(ctx, t, appDSN)
	})
}

func timeTheMoveAtScale(ctx context.Context, t *testing.T, appDSN string) {
	t.Helper()
	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatalf("application pool: %v", err)
	}
	defer app.Close()

	few := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
	all := few.AddDate(0, 1, 0)
	// One statement as the application, each workspace written as itself. The numbers are
	// constants of this test.
	if _, err := app.Exec(ctx, `
		DO $seed$
		DECLARE
		  i  int;
		  id uuid;
		BEGIN
		  FOR i IN 1..1000 LOOP
		    id := ('5' || lpad(to_hex(i), 7, '0') || '-0000-4000-8000-000000000000')::uuid;
		    PERFORM set_config('app.tenant_id', id::text, true);
		    INSERT INTO tenant (id, slug, display_name) VALUES (id, 'scale-' || i, 'Scale');
		    IF i <= 10 THEN
		      INSERT INTO audit_log (id, tenant_id, seq, occurred_at, action, outcome, actor_type, hash)
		      SELECT gen_random_uuid(), id, s.n, '2025-03-01'::timestamptz + s.n * interval '1 minute',
		             'probe.written', 'SUCCESS', 'SYSTEM', '\x00'
		      FROM generate_series(1, 1000) AS s(n);
		    END IF;
		    INSERT INTO audit_log (id, tenant_id, seq, occurred_at, action, outcome, actor_type, hash)
		    SELECT gen_random_uuid(), id, 10000 + s.n, '2025-04-01'::timestamptz + s.n * interval '1 minute',
		           'probe.written', 'SUCCESS', 'SYSTEM', '\x00'
		    FROM generate_series(1, 10) AS s(n);
		  END LOOP;
		END $seed$`); err != nil {
		t.Fatalf("seeding 1,000 workspaces: %v", err)
	}

	start := time.Now()
	var aged int64
	if err := app.QueryRow(ctx, `SELECT entries FROM drop_audit_partition(400) WHERE outcome = 'default_aged'`).
		Scan(&aged); err != nil {
		t.Fatalf("dropping: %v", err)
	}
	drop := time.Since(start)
	if aged != 20000 {
		t.Errorf("the default's aged entries were counted %d, want 20000", aged)
	}

	for _, want := range []struct {
		name  string
		month time.Time
	}{{"held by ten workspaces", few}, {"spread over 1,000 workspaces", all}} {
		var month time.Time
		var moved int64
		start := time.Now()
		if err := app.QueryRow(ctx, `SELECT moved_month, moved FROM move_audit_default_month(NULL)`).
			Scan(&month, &moved); err != nil {
			t.Fatalf("moving: %v", err)
		}
		took := time.Since(start)
		if moved != 10000 || !month.Equal(want.month) {
			t.Errorf("the move answered %d entries of %s, want 10000 of %s", moved, month.Format("2006-01"),
				want.month.Format("2006-01"))
		}
		t.Logf("1,000 workspaces: the drop's pass %s; the move of 10,000 entries %s, %s", drop, want.name, took)
		if took > time.Second {
			t.Errorf("the move of 10,000 entries %s took %s, over the second its lock is bound by", want.name, took)
		}
	}
}
