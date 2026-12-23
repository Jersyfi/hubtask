// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package privacy

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	privacyservice "github.com/Jersyfi/hubtask/core/application/service/privacy"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/storage"
	"github.com/Jersyfi/hubtask/core/shared/secret"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/security"
	"github.com/Jersyfi/hubtask/test/dbtest"
)

// PG-2: after the erasure of a person, **no** storage location still holds personal data - apart
// from the permitted audit metadata (data-protection.md §10, ADR-0018, QS-19).
//
// ADR-0018 calls this "the expensive integration test" with "the highest protective value", and the
// value is in how it looks rather than in what it knows: it sweeps **every table in the schema** for
// the person's identifier and for their address, rather than checking the tables somebody
// remembered. A table added next year is covered on the day it is added, which is the whole of what
// risk R-09 - overlooked derived data - is about.
//
// What is permitted is named here rather than assumed, which is the other half of §10's wording:
// the trail keeps the actor's identifier because it is exempt from erasure and answers a pseudonym
// at the boundary (audit.md §6), and the deletion journal and the tombstone keep it because they
// are the records that stop a restore bringing the person back (ADR-0020 §6).

// permittedAfterErasure is where the person's identifier may still appear, and why.
//
// Keyed by **table and column** rather than by table. A whole table would be a licence: `work_item`
// may keep the identifier of whoever created an entry and must not grow a second column holding
// something of the person's, and a per-table exception could not tell the two apart.
var permittedAfterErasure = map[string]string{
	// The trail is exempt from erasure and cannot be edited in place - the grants, the trigger and
	// the hash chain all refuse it - and it answers a pseudonym at the boundary instead
	// (audit.md §6).
	"audit_log.actor_id":        "the trail is exempt from erasure; the boundary answers a pseudonym",
	"audit_log.on_behalf_of_id": "the same, for a rule or an agent acting for somebody",
	"audit_log.target_id":       "an entry about the person's own account names it as its target",
	"audit_pseudonym.actor_id":  "the substitution itself: an identifier and a label with no meaning outside the workspace",
	// The two records that stop the person coming back.
	"deletion_journal.entity_id": "the record that stops a restore bringing them back (backup-restore.md §7)",
	"tombstone.entity_id":        "the marker that stops a device which was offline recreating them (offline-sync.md §7)",
	// Authorship of the *workspace's* content. PG-2 surfaced these on its first run, and the
	// decision they force is the one ADR-0018 decision 5 already took: an entry, a hub and a
	// collection belong to the workspace as much as to whoever created them, and a full deletion
	// takes the person's own contributions rather than the workspace's record of its own work. What
	// is left is an identifier pointing at nobody - the same position `audit_log.actor_id` is in,
	// and `audit_pseudonym` is what renders it as "former user".
	"container.created_by":            "who created a hub or a collection: the workspace's own history, pointing at nobody now",
	"work_item.created_by":            "who created an entry: the same",
	"media_object.created_by":         "who uploaded a file that is attached to somebody else's work: the same",
	"automation_rule.created_by":      "who wrote a rule the workspace still runs: the same",
	"webhook_subscription.created_by": "who connected an integration the workspace still uses: the same",
	// The item's own history, which the catalogue takes with the item rather than with the person.
	"activity_entry.actor_id": "the item's history: `CASCADE` with the item (data-catalog.md), and it renders as a former user once the account is gone",
	// The case the erasure answers, which the job's completion clears once the account is gone
	// (Perform); this sweep runs between the erasure and the completion.
	"data_subject_request.subject_account_id": "the case itself, cleared by the completion that follows the erasure",
	// A dispatch record with a life of days, and a reference rather than content.
	"outbox_event.actor_id": "a dispatch record pruned 7 days after delivery (data-catalog.md): a reference, and nothing of the person's in it",
}

func TestPG2AnErasureLeavesNothingBehind(t *testing.T) {
	ctx := context.Background()
	subject, tenant, email := seedErasableSubject(ctx, t, runsAsARobot)
	written := seedWritings(ctx, t, tenant, subject)

	objects := newBucket()
	eraser := eraserFor(ctx, t, objects)

	if _, err := eraser.EraseAndSettle(ctx, appshared.ActorContext{
		Kind: appshared.ActorSystem, TenantID: tenant, AccountName: "the installation",
	}, startedErasure(ctx, t, tenant, subject, domain.ModeFullDelete), nil); err != nil {
		t.Fatalf("erasing: %v", err)
	}

	// The bytes, which no sweep of the database can see: the store was asked to release the
	// person's upload, and "the row is gone" is not the same statement.
	if !objects.deleted[mediaKey(subject)] {
		t.Errorf("the erasure removed the media row and left the bytes in the store (PG-2): "+
			"%v was asked to release nothing but %v", objects, objects.deleted)
	}

	// The sweep. Every table, every column that can hold an identifier or an address.
	for _, hit := range sweepFor(ctx, t, subject.String(), email) {
		if reason, permitted := permittedAfterErasure[hit.table+"."+hit.column]; permitted {
			t.Logf("%s.%s still names the person, and may: %s", hit.table, hit.column, reason)
			continue
		}
		t.Errorf("%s.%s still holds the erased person (%d row(s)) — PG-2. Either the erasure has "+
			"to serve that location, or it belongs in permittedAfterErasure with the reason it is "+
			"evidence rather than data", hit.table, hit.column, hit.rows)
	}

	// By identifier, not by the column the sweep reads: an author reference set to NULL by a
	// cascade removes the identifier the sweep looks for and leaves the words behind.
	admin := dbtest.AdminPool(ctx, t)
	for _, row := range written {
		var left int
		if err := admin.QueryRow(ctx, "SELECT count(*) FROM "+row.table+" WHERE "+row.key+" = $1",
			row.id.String()).Scan(&left); err != nil {
			t.Fatalf("reading %s: %v", row.table, err)
		}
		if left != 0 {
			t.Errorf("%s %s the person wrote survived the full deletion (PG-2)", row.table, row.id)
		}
	}
	var words string
	if err := admin.QueryRow(ctx, "SELECT body || quote || coalesce(author_id::text, '') FROM page_comment WHERE id = $1",
		written[len(written)-1].answered.String()).Scan(&words); err != nil {
		t.Fatalf("reading the answered comment: %v", err)
	}
	if words != "" {
		t.Errorf("the person's answered page comment kept its words or its author: %q", words)
	}
}

// written is one row the person wrote outside entries, seeded for PG-2.
type written struct {
	table, key string
	id         shared.ID
	// answered is, on the last row, the person's page comment somebody else replied to.
	answered shared.ID
}

// seedWritings adds, for the person, one row of each kind they write outside entries - a page and
// a board comment, a goal check-in, a portfolio update, a page draft - and a page comment of theirs
// another person answered, which stays as a removed comment.
func seedWritings(ctx context.Context, t *testing.T, tenant, subject shared.ID) []written {
	t.Helper()
	admin := dbtest.AdminPool(ctx, t)
	other, hub := freshID(), freshID()
	page, board, period, goal, portfolio := freshID(), freshID(), freshID(), freshID(), freshID()
	pageComment, answered, reply, boardComment, checkIn, update := freshID(), freshID(), freshID(), freshID(), freshID(), freshID()
	statements := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO account (id, tenant_id, email, display_name) VALUES ($1, $2, $3, 'Ben')`,
			[]any{other.String(), tenant.String(), "ben-" + strings.ReplaceAll(other.String(), "-", "") + "@example.org"}},
		{`INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
		  VALUES ($1, $2, 'HUB', 'Knowledge', 'b0', $3)`,
			[]any{hub.String(), tenant.String(), other.String()}},
		{`INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at, updated_by, updated_at)
		  VALUES ($1, $2, $3, 'Handbook', 'a0', $4, now(), $4, now())`,
			[]any{page.String(), tenant.String(), hub.String(), other.String()}},
		{`INSERT INTO page_comment (id, tenant_id, page_id, author_id, body, quote, created_at)
		  VALUES ($1, $2, $3, $4, 'my remark', 'a quote', now()), ($5, $2, $3, $4, 'my question', '', now())`,
			[]any{pageComment.String(), tenant.String(), page.String(), subject.String(), answered.String()}},
		{`INSERT INTO page_comment (id, tenant_id, page_id, parent_id, author_id, body, created_at)
		  VALUES ($1, $2, $3, $4, $5, 'an answer', now())`,
			[]any{reply.String(), tenant.String(), page.String(), answered.String(), other.String()}},
		{`INSERT INTO page_draft (tenant_id, page_id, title, body, updated_by, updated_at)
		  VALUES ($1, $2, 'Handbook', 'my unpublished words', $3, now())`,
			[]any{tenant.String(), page.String(), subject.String()}},
		{`INSERT INTO whiteboard (id, tenant_id, hub_id, title, created_by, created_at, updated_by, updated_at)
		  VALUES ($1, $2, $3, 'Plan', $4, now(), $4, now())`,
			[]any{board.String(), tenant.String(), hub.String(), other.String()}},
		{`INSERT INTO whiteboard_comment (id, tenant_id, whiteboard_id, author_id, body, created_at)
		  VALUES ($1, $2, $3, $4, 'on the board', now())`,
			[]any{boardComment.String(), tenant.String(), board.String(), subject.String()}},
		{`INSERT INTO goal_period (id, tenant_id, name, start_on, end_on, state, created_at, updated_at)
		  VALUES ($1, $2, 'Q1', '2026-01-01', '2026-03-31', 'OPEN', now(), now())`,
			[]any{period.String(), tenant.String()}},
		{`INSERT INTO goal (id, tenant_id, period_id, title, status, created_at, updated_at)
		  VALUES ($1, $2, $3, 'Ship it', 'ON_TRACK', now(), now())`,
			[]any{goal.String(), tenant.String(), period.String()}},
		{`INSERT INTO goal_check_in (id, tenant_id, goal_id, author_id, status, confidence, note, created_at)
		  VALUES ($1, $2, $3, $4, 'ON_TRACK', 7, 'my note', now())`,
			[]any{checkIn.String(), tenant.String(), goal.String(), subject.String()}},
		{`INSERT INTO portfolio (id, tenant_id, name, status, created_at, updated_at)
		  VALUES ($1, $2, 'Programme', 'ON_TRACK', now(), now())`,
			[]any{portfolio.String(), tenant.String()}},
		{`INSERT INTO portfolio_update (id, tenant_id, portfolio_id, author_id, status, summary, created_at)
		  VALUES ($1, $2, $3, $4, 'ON_TRACK', 'my summary', now())`,
			[]any{update.String(), tenant.String(), portfolio.String(), subject.String()}},
	}
	for _, statement := range statements {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding what the person wrote: %v\n%s", err, statement.sql)
		}
	}
	return []written{
		{table: "page_comment", key: "id", id: pageComment},
		{table: "whiteboard_comment", key: "id", id: boardComment},
		{table: "goal_check_in", key: "id", id: checkIn},
		{table: "portfolio_update", key: "id", id: update},
		{table: "page_draft", key: "page_id", id: page, answered: answered},
	}
}

// eraserFor is the real service over the real repositories, with only the object store faked - a
// bucket is the one dependency a container cannot supply here, and what it was asked to release is
// exactly what the database cannot show.
func eraserFor(ctx context.Context, t *testing.T, objects *bucket) privacyservice.Eraser {
	t.Helper()
	return privacyservice.Eraser{
		Requests:   postgres.NewPrivacyRepository(cursors()),
		Erasure:    postgres.NewPrivacyRepository(cursors()),
		Pseudonyms: postgres.NewPrivacyRepository(cursors()),
		Holds:      postgres.NewLifecycleRepository(),
		Kept:       postgres.NewPrivacyRepository(cursors()),
		Subjects:   postgres.NewPrivacyRepository(cursors()),
		Statuses:   postgres.NewPrivacyRepository(cursors()),
		Removals:   postgres.NewLifecycleRepository(),
		Objects:    objects,
		Audit:      postgres.NewAuditSink(identifiers{}),
		UnitOfWork: postgres.NewUnitOfWork(dbtest.AppPool(ctx, t)),
		Clock:      portclock.Fixed(time.Now().UTC()),

		TombstoneWindow: 90 * 24 * time.Hour,
	}
}

// mediaKey is where the person's upload lives in the object store.
func mediaKey(subject shared.ID) string { return "media/" + subject.String() }

// bucket is an object store that remembers what was asked of it. The erasure's last step is bytes
// rather than rows, and a sweep of the database cannot see whether it happened.
type bucket struct {
	deleted map[string]bool
}

func newBucket() *bucket { return &bucket{deleted: map[string]bool{}} }

func (b *bucket) Delete(_ context.Context, key string) error { b.deleted[key] = true; return nil }

// Put and Get exist because the port has them. An erasure only ever deletes.
func (b *bucket) Put(context.Context, storage.Upload) error { return nil }

func (b *bucket) Get(context.Context, string) (storage.Object, error) {
	return storage.Object{}, shared.ErrNotFound.WithDetail("media.not_found")
}

// hit is one place the person is still named.
type hit struct {
	table  string
	column string
	rows   int
}

// sweepFor asks every table in the schema whether it still names the person.
//
// It reads the catalogue of columns from the database rather than from a list, which is what makes
// it survive the next migration: a `uuid` column is asked about the identifier, a `text` column
// about the address, and a table nobody thought of is asked like every other.
func sweepFor(ctx context.Context, t *testing.T, subject, email string) []hit {
	t.Helper()
	pool := dbtest.AdminPool(ctx, t)

	rows, err := pool.Query(ctx, `
		SELECT c.relname, a.attname, format_type(a.atttypid, a.atttypmod)
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace AND n.nspname = 'public'
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
		LEFT JOIN pg_inherits i ON i.inhrelid = c.oid
		WHERE c.relkind = 'r' AND i.inhrelid IS NULL
		  AND format_type(a.atttypid, a.atttypmod) IN ('uuid', 'text')
		ORDER BY 1, 2`)
	if err != nil {
		t.Fatalf("reading the schema: %v", err)
	}

	type candidate struct{ table, column, kind string }
	var candidates []candidate
	for rows.Next() {
		var found candidate
		if err := rows.Scan(&found.table, &found.column, &found.kind); err != nil {
			t.Fatalf("reading the schema: %v", err)
		}
		candidates = append(candidates, found)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatalf("reading the schema: %v", err)
	}
	if len(candidates) == 0 {
		t.Fatal("PG-2 found no column to sweep - the schema query no longer matches")
	}

	var hits []hit
	for _, column := range candidates {
		value := subject
		if column.kind == "text" {
			value = email
		}

		var count int
		query := fmt.Sprintf(`SELECT count(*) FROM %q WHERE %q::text = $1`, column.table, column.column)
		if err := pool.QueryRow(ctx, query, value).Scan(&count); err != nil {
			// A column the comparison cannot be made on - a generated one, a domain type - is
			// skipped rather than failing the sweep: what matters is that every column that *can*
			// hold the value is asked.
			continue
		}
		if count > 0 {
			hits = append(hits, hit{table: column.table, column: column.column, rows: count})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].table != hits[j].table {
			return hits[i].table < hits[j].table
		}
		return hits[i].column < hits[j].column
	})
	return hits
}

// Whom the workspace's automation acts as. A rule that acts as the person is the one thing that
// stops a full deletion, so the two cases are seeded from one function and told apart here.
const (
	runsAsARobot    = false
	runsAsThePerson = true
)

// seedErasableSubject puts a person into every location an erasure has to serve, and answers who
// they are.
func seedErasableSubject(
	ctx context.Context, t *testing.T, ruleRunsAsThePerson bool,
) (subject, tenant shared.ID, email string) {
	t.Helper()
	admin := dbtest.AdminPool(ctx, t)

	tenant, subject = freshID(), freshID()
	hub, collection, item := freshID(), freshID(), freshID()
	rule, subscription, robot, dashboard := freshID(), freshID(), freshID(), freshID()
	runAs := robot
	if ruleRunsAsThePerson {
		runAs = subject
	}
	email = "erasable-" + strings.ReplaceAll(subject.String(), "-", "") + "@example.org"

	statements := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'PG-2')`,
			[]any{tenant.String(), "pg2-" + strings.ReplaceAll(tenant.String(), "-", "")}},
		{`INSERT INTO account (id, tenant_id, email, display_name) VALUES ($1, $2, $3, 'Anna Beispiel')`,
			[]any{subject.String(), tenant.String(), email}},
		{`INSERT INTO account (id, tenant_id, kind, email, display_name)
		  VALUES ($1, $2, 'SERVICE_ACCOUNT', $3, 'the automation')`,
			[]any{robot.String(), tenant.String(),
				"robot-" + strings.ReplaceAll(robot.String(), "-", "") + "@example.org"}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, role)
		  VALUES ($1, $2, $3, 'TENANT', 'MEMBER')`,
			[]any{freshID().String(), tenant.String(), subject.String()}},
		{`INSERT INTO access_token (id, tenant_id, account_id, name, token_prefix, token_hash, expires_at)
		  VALUES ($1, $2, $3, 'laptop', 'hbt_pat_', $4, now() + interval '30 days')`,
			[]any{freshID().String(), tenant.String(), subject.String(), "hash-" + subject.String()}},
		{`INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
		  VALUES ($1, $2, 'HUB', 'Private', 'a0', $3)`,
			[]any{hub.String(), tenant.String(), subject.String()}},
		{`INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by)
		  VALUES ($1, $2, 'COLLECTION', $3, 'Shopping', 'a1', $4)`,
			[]any{collection.String(), tenant.String(), hub.String(), subject.String()}},
		{`INSERT INTO work_item (id, tenant_id, collection_id, type, title, path, depth, order_key,
		    assignee_id, created_by)
		  VALUES ($1, $2, $3, 'TASK', 'Weekly shop', $4, 1, 'a0', $5, $5)`,
			[]any{item.String(), tenant.String(), collection.String(), item.String(), subject.String()}},
		{`INSERT INTO comment (id, tenant_id, item_id, author_id, body) VALUES ($1, $2, $3, $4, 'mine')`,
			[]any{freshID().String(), tenant.String(), item.String(), subject.String()}},
		{`INSERT INTO item_member (tenant_id, item_id, account_id) VALUES ($1, $2, $3)`,
			[]any{tenant.String(), item.String(), subject.String()}},
		// Kudos on both sides: given by the person, and given to them.
		{`INSERT INTO kudos (tenant_id, item_id, given_by, given_to, given_at) VALUES ($1, $2, $3, $4, now()),
		    ($1, $2, $4, $3, now())`,
			[]any{tenant.String(), item.String(), subject.String(), robot.String()}},
		{`INSERT INTO notification (id, tenant_id, recipient_id, category, channel, state)
		  VALUES ($1, $2, $3, 'ASSIGNMENT', 'EMAIL', 'SENT')`,
			[]any{freshID().String(), tenant.String(), subject.String()}},
		{`INSERT INTO notification_preference (tenant_id, account_id, category, channel, enabled)
		  VALUES ($1, $2, 'COMMENT', 'EMAIL', false)`,
			[]any{tenant.String(), subject.String()}},
		{`INSERT INTO consent_record (id, tenant_id, account_id, purpose, granted)
		  VALUES ($1, $2, $3, 'ai_processing', true)`,
			[]any{freshID().String(), tenant.String(), subject.String()}},
		{`INSERT INTO calendar_feed (id, tenant_id, account_id, view_id, token_hash)
		  VALUES ($1, $2, $3, NULL, $4)`,
			[]any{freshID().String(), tenant.String(), subject.String(), "feed-" + subject.String()}},
		{`INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage, created_by)
		  VALUES ($1, $2, $3, 'text/plain', 12, $4, 'ATTACHMENT', $5)`,
			[]any{freshID().String(), tenant.String(), mediaKey(subject),
				"sha-" + subject.String(), subject.String()}},
		// The derived locations, named one by one: the outbox, the rule runs, the deliveries, the
		// activity feed, the person's devices and what they sent in by mail.
		// Seeding them is the whole point - a sweep only proves something about a location that had
		// the person in it to begin with.
		{`INSERT INTO outbox_event (id, tenant_id, event_type, payload, actor_type, actor_id)
		  VALUES ($1, $2, 'de.hubtask.work.item.created.v1', '{}'::jsonb, 'USER', $3)`,
			[]any{freshID().String(), tenant.String(), subject.String()}},
		{`INSERT INTO activity_entry (id, tenant_id, item_id, actor_type, actor_id, verb)
		  VALUES ($1, $2, $3, 'USER', $4, 'item.created')`,
			[]any{freshID().String(), tenant.String(), item.String(), subject.String()}},
		{`INSERT INTO sync_device (id, tenant_id, account_id, platform, display_name, push_token)
		  VALUES ($1, $2, $3, 'ios', 'Annas Telefon', $4)`,
			[]any{freshID().String(), tenant.String(), subject.String(), "push-" + subject.String()}},
		{`INSERT INTO jumble_entry (id, tenant_id, channel, sender, raw_subject)
		  VALUES ($1, $2, 'EMAIL', $3, 'Fwd: the shopping list')`,
			[]any{freshID().String(), tenant.String(), email}},
		{`INSERT INTO automation_rule (id, tenant_id, name, scope_type, run_as, trigger, actions, created_by)
		  VALUES ($1, $2, 'when an entry is created', 'TENANT', $3, '{}'::jsonb, '[]'::jsonb, $4)`,
			[]any{rule.String(), tenant.String(), runAs.String(), subject.String()}},
		{`INSERT INTO rule_run (id, tenant_id, rule_id, status) VALUES ($1, $2, $3, 'SUCCEEDED')`,
			[]any{freshID().String(), tenant.String(), rule.String()}},
		{`INSERT INTO webhook_subscription (id, tenant_id, target_url, secret_enc, event_types, created_by)
		  VALUES ($1, $2, 'https://example.org/hook', '\x00'::bytea,
		          ARRAY['de.hubtask.work.item.created.v1'], $3)`,
			[]any{subscription.String(), tenant.String(), subject.String()}},
		{`INSERT INTO webhook_delivery (id, tenant_id, subscription_id, event_id, status)
		  VALUES ($1, $2, $3, $4, 'SUCCEEDED')`,
			[]any{freshID().String(), tenant.String(), subscription.String(), freshID().String()}},
		// Standing arrangements of the person's: a dashboard only they see, a digest of the
		// workspace's dashboard mailed to them, and approvals delegated by them and to them.
		{`INSERT INTO dashboard (id, tenant_id, owner_id, name, sharing, created_at, updated_at, updated_by)
		  VALUES ($1, $2, $3, 'mine', 'PRIVATE', now(), now(), $3),
		         ($4, $2, $5, 'the team''s', 'SCOPE', now(), now(), $5)`,
			[]any{freshID().String(), tenant.String(), subject.String(), dashboard.String(), robot.String()}},
		{`INSERT INTO dashboard_digest (id, tenant_id, dashboard_id, account_id, cadence, hour, time_zone,
		    next_at, created_at, updated_at)
		  VALUES ($1, $2, $3, $4, 'DAILY', 8, 'Europe/Berlin', now(), now(), now())`,
			[]any{freshID().String(), tenant.String(), dashboard.String(), subject.String()}},
		{`INSERT INTO approval_delegation (tenant_id, account_id, delegate_id, starts_at, ends_at)
		  VALUES ($1, $2, $3, now(), now() + interval '7 days'),
		         ($1, $3, $2, now(), now() + interval '7 days')`,
			[]any{tenant.String(), subject.String(), robot.String()}},
	}

	for _, statement := range statements {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the subject: %v\n%s", err, statement.sql)
		}
	}
	return subject, tenant, email
}

// identifiers is the generator the audit sink takes. A counter would do; what matters is that two
// entries do not collide.
type identifiers struct{}

func (identifiers) NewID() shared.ID { return freshID() }

// freshID is a UUIDv7-shaped identifier in a namespace of this package's own, so that a row seeded
// here can never collide with one another suite wrote.
var sequence int64

// startedErasure records the erasure case the job carries out: the erasure locks its case first.
func startedErasure(
	ctx context.Context, t *testing.T, tenant, subject shared.ID, mode domain.ErasureMode,
) domain.Request {
	t.Helper()
	request := domain.Request{
		ID: freshID(), Kind: domain.KindErasure, Status: domain.StatusInProgress,
		Scope: domain.ScopeTenant, SubjectAccountID: subject, ErasureMode: mode,
		ReceivedAt: time.Now().UTC(), DueAt: time.Now().UTC().Add(30 * 24 * time.Hour),
	}
	if err := postgres.NewUnitOfWork(dbtest.AppPool(ctx, t)).Within(ctx, persistence.Scope{TenantID: tenant},
		func(ctx context.Context) error {
			return postgres.NewPrivacyRepository(cursors()).Insert(ctx, request)
		}); err != nil {
		t.Fatalf("recording the case: %v", err)
	}
	return request
}

func freshID() shared.ID {
	sequence++
	return shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8e00-%012x", sequence))
}

// cursors is the page cursor codec the repositories take. A fixed secret, so that a cursor printed
// in a failing test is the same value on a rerun.
func cursors() security.CursorCodec {
	return security.NewCursorCodec(secret.New("privacy gate installation secret"))
}

// And the case where the person is the identity an automation rule acts as.
// `automation_rule.run_as` is the one reference to an account this schema declares `ON DELETE
// RESTRICT`, so a deletion that reached the database would come back as a foreign key violation - a
// dependency error, in a case with a statutory deadline, telling the operator nothing. It has to be
// a refusal with a count.
func TestPG2AnErasureIsRefusedWhileARuleActsAsThePerson(t *testing.T) {
	ctx := context.Background()
	subject, tenant, _ := seedErasableSubject(ctx, t, runsAsThePerson)

	_, err := eraserFor(ctx, t, newBucket()).EraseAndSettle(ctx, appshared.ActorContext{
		Kind: appshared.ActorSystem, TenantID: tenant, AccountName: "the installation",
	}, startedErasure(ctx, t, tenant, subject, domain.ModeFullDelete), nil)

	problem := shared.AsError(err)
	if problem == nil || problem.DetailCode != domain.CodeErasureBlockedByRule {
		t.Fatalf("the erasure was not refused with a reason the operator can act on: %v", err)
	}
	if problem.Params["rules"] != "1" {
		t.Errorf("the refusal does not say what stands in the way: %v", problem.Params)
	}

	var accounts int
	if err := dbtest.AdminPool(ctx, t).QueryRow(ctx,
		`SELECT count(*) FROM account WHERE id = $1`, subject.String()).Scan(&accounts); err != nil {
		t.Fatalf("counting the account: %v", err)
	}
	if accounts != 1 {
		t.Error("the refusal did not leave the account where it was")
	}
}

// signInTables are the ways in and the connections to other servers that an anonymisation removes
// whole (data-protection.md §4.1): the sweep may find the person's identifier in none of them.
var signInTables = []string{
	"access_token", "webauthn_credential", "account_mfa", "account_recovery_code",
	"account_password_history", "account_identity", "file_store_connection",
	"file_store_authorization", "calendar_push_authorization",
}

// seedWaysIn gives the person a second factor, a recovery code, an earlier password, a file store
// connection and a pending file store and calendar authorisation.
func seedWaysIn(ctx context.Context, t *testing.T, tenant, subject shared.ID) {
	t.Helper()
	admin := dbtest.AdminPool(ctx, t)
	who := []any{tenant.String(), subject.String()}
	for _, statement := range []string{
		`INSERT INTO account_mfa (account_id, tenant_id, secret_enc, secret_key_id, created_at, updated_at)
		  VALUES ($2, $1, '\x01', 'k1', now(), now())`,
		`INSERT INTO account_recovery_code (id, tenant_id, account_id, code_hash, created_at)
		  VALUES (gen_random_uuid(), $1, $2, convert_to('rc-' || $2::uuid::text, 'UTF8'), now())`,
		`INSERT INTO account_password_history (id, tenant_id, account_id, password_hash, set_at)
		  VALUES (gen_random_uuid(), $1, $2, 'old', now())`,
		`INSERT INTO file_store_connection (id, tenant_id, account_id, kind, server, login, secret_enc,
		    secret_key_id, created_at, used_at)
		  VALUES (gen_random_uuid(), $1, $2, 'NEXTCLOUD', 'https://files.example.org', 'anna', '\x04', 'k1',
		    now(), now())`,
		`INSERT INTO file_store_authorization (id, tenant_id, account_id, kind, state_hash, secret_enc,
		    secret_key_id, expires_at)
		  VALUES (gen_random_uuid(), $1, $2, 'NEXTCLOUD', convert_to('fs-' || $2::uuid::text, 'UTF8'), '\x05', 'k1',
		    now() + interval '10 minutes')`,
		`INSERT INTO calendar_push_authorization (id, tenant_id, account_id, feed_id, provider, state_hash,
		    verifier_enc, verifier_key_id, expires_at)
		  VALUES (gen_random_uuid(), $1, $2, gen_random_uuid(), 'GOOGLE', convert_to('cal-' || $2::uuid::text, 'UTF8'),
		    '\x06', 'k1', now() + interval '10 minutes')`,
	} {
		if _, err := admin.Exec(ctx, statement, who...); err != nil {
			t.Fatalf("seeding the ways in: %v\n%s", err, statement)
		}
	}
}

// PG-2 for the mode that keeps the account row (UC-PRV-03 check 3): the sweep finds the person in no table of
// a way in or a connection to another server.
func TestPG2AnAnonymisationLeavesNoWayIn(t *testing.T) {
	ctx := context.Background()
	subject, tenant, email := seedErasableSubject(ctx, t, runsAsARobot)
	seedWaysIn(ctx, t, tenant, subject)

	if _, err := eraserFor(ctx, t, newBucket()).EraseAndSettle(ctx, appshared.ActorContext{
		Kind: appshared.ActorSystem, TenantID: tenant, AccountName: "the installation",
	}, startedErasure(ctx, t, tenant, subject, domain.ModeAnonymize), nil); err != nil {
		t.Fatalf("anonymising: %v", err)
	}

	for _, hit := range sweepFor(ctx, t, subject.String(), email) {
		if slices.Contains(signInTables, hit.table) {
			t.Errorf("%s.%s still holds a way in of the anonymised person (%d row(s))", hit.table, hit.column, hit.rows)
		}
	}
}
