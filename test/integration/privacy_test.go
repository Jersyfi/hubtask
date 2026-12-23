// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	privacyrepo "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	privacyservice "github.com/Jersyfi/hubtask/core/application/service/privacy"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	storageport "github.com/Jersyfi/hubtask/core/port/storage"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/storage"
)

// QS-19 against a real PostgreSQL: "a data subject requests erasure of their data - a
// `data_subject_request` with a deadline; every storage location from the data catalogue is served;
// audit references are pseudonymised; the deletion journal prevents return on restore."
//
// Against the database rather than fakes, because the claim is about *storage*: what an erasure
// leaves behind is a property of the rows, the cascades and the journal, and a fake of those would
// only test the fake.

// person is one data subject with something in every storage location an erasure has to serve.
// `seedSubject` rather than `seedPerson`, which the notification tests already use for a plain
// account: this one seeds a whole presence.
type person struct {
	tenant  shared.ID
	account shared.ID
	item    shared.ID
	comment shared.ID
	token   shared.ID
	feed    shared.ID
	media   shared.ID
	// hub and collection are where the item is.
	hub        shared.ID
	collection shared.ID
}

func seedSubject(ctx context.Context, t *testing.T, email string) person {
	t.Helper()
	admin := adminPool(ctx, t)

	subject := person{
		tenant: freshID(t), account: freshID(t), item: freshID(t), comment: freshID(t),
		token: freshID(t), feed: freshID(t), media: freshID(t),
	}
	collection, hub := freshID(t), freshID(t)
	subject.hub, subject.collection = hub, collection

	statements := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Privacy')`,
			[]any{subject.tenant.String(), slugOf(subject.tenant)}},
		{`INSERT INTO account (id, tenant_id, email, display_name) VALUES ($1, $2, $3, 'Anna Beispiel')`,
			[]any{subject.account.String(), subject.tenant.String(), email}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, role)
		  VALUES ($1, $2, $3, 'TENANT', 'MEMBER')`,
			[]any{freshID(t).String(), subject.tenant.String(), subject.account.String()}},
		{`INSERT INTO access_token (id, tenant_id, account_id, name, token_prefix, token_hash, expires_at)
		  VALUES ($1, $2, $3, 'laptop', 'hbt_pat_', $4, now() + interval '30 days')`,
			[]any{subject.token.String(), subject.tenant.String(), subject.account.String(),
				"hash-" + subject.token.String()}},
		{`INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
		  VALUES ($1, $2, 'HUB', 'Private', 'a0', $3)`,
			[]any{hub.String(), subject.tenant.String(), subject.account.String()}},
		{`INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by)
		  VALUES ($1, $2, 'COLLECTION', $3, 'Shopping', 'a1', $4)`,
			[]any{collection.String(), subject.tenant.String(), hub.String(), subject.account.String()}},
		{`INSERT INTO work_item (id, tenant_id, collection_id, type, title, path, depth, order_key,
		    assignee_id, created_by)
		  VALUES ($1, $2, $3, 'TASK', 'Weekly shop', $4, 1, 'a0', $5, $5)`,
			[]any{subject.item.String(), subject.tenant.String(), collection.String(),
				subject.item.String(), subject.account.String()}},
		{`INSERT INTO comment (id, tenant_id, item_id, author_id, body)
		  VALUES ($1, $2, $3, $4, 'mine')`,
			[]any{subject.comment.String(), subject.tenant.String(), subject.item.String(),
				subject.account.String()}},
		{`INSERT INTO calendar_feed (id, tenant_id, account_id, view_id, token_hash)
		  VALUES ($1, $2, $3, NULL, $4)`,
			[]any{subject.feed.String(), subject.tenant.String(), subject.account.String(),
				"feed-" + subject.feed.String()}},
		// A passkey: a credential, which an erasure removes in every mode (identity.md §23.5).
		{`INSERT INTO webauthn_credential (id, tenant_id, account_id, credential_id, public_key, algorithm,
		    user_handle, backup_eligible, backed_up, name, created_at)
		  VALUES ($1, $2, $3, $4, '\xa501', -7, $5, false, false, 'Anna''s phone', now())`,
			[]any{freshID(t).String(), subject.tenant.String(), subject.account.String(),
				[]byte(subject.account.String()), make([]byte, 32)}},
		{`INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum,
		    usage, created_by)
		  VALUES ($1, $2, $3, 'text/plain', 12, $4, 'ATTACHMENT', $5)`,
			[]any{subject.media.String(), subject.tenant.String(),
				"media/" + subject.media.String(), "sha-" + subject.media.String(),
				subject.account.String()}},
		{`INSERT INTO notification (id, tenant_id, recipient_id, category, channel, state)
		  VALUES ($1, $2, $3, 'ASSIGNMENT', 'EMAIL', 'SENT')`,
			[]any{freshID(t).String(), subject.tenant.String(), subject.account.String()}},
	}

	for _, statement := range statements {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the subject: %v\n%s", err, statement.sql)
		}
	}
	return subject
}

func privacyRepo() postgres.PrivacyRepository {
	return postgres.NewPrivacyRepository(pageCursors())
}

func eraserFor(t *testing.T) privacyservice.Eraser {
	t.Helper()
	ctx := context.Background()

	return privacyservice.Eraser{
		Requests: privacyRepo(), Erasure: privacyRepo(), Pseudonyms: privacyRepo(),
		Holds: postgres.NewLifecycleRepository(), Kept: privacyRepo(), Subjects: privacyRepo(),
		Statuses: privacyRepo(), Removals: postgres.NewLifecycleRepository(), Objects: nil,
		Audit:      postgres.NewAuditSink(generator{t}),
		UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)),
		Clock:      portclock.Fixed(created), TombstoneWindow: 90 * 24 * time.Hour,
	}
}

func subjectActor(subject person) appshared.ActorContext {
	return appshared.ActorContext{
		Kind: appshared.ActorSystem, TenantID: subject.tenant, AccountName: "the installation",
	}
}

// erasureRequest records the case and answers it started: the erasure locks its case first, so the
// case has to exist, as it always does when the job runs.
func erasureRequest(
	ctx context.Context, t *testing.T, subject person, mode domain.ErasureMode,
) domain.Request {
	t.Helper()
	request := domain.Request{
		ID: freshIDOf(subject), Kind: domain.KindErasure, Status: domain.StatusInProgress,
		Scope: domain.ScopeTenant, SubjectAccountID: subject.account, ErasureMode: mode,
		ReceivedAt: created, DueAt: created.Add(30 * 24 * time.Hour),
	}
	if err := write(ctx, t, subject.tenant, func(ctx context.Context) error {
		return privacyRepo().Insert(ctx, request)
	}); err != nil {
		t.Fatalf("recording the case: %v", err)
	}
	return request
}

// freshIDOf keeps the case's identifier stable per subject, so that a failing assertion names the
// same row on a rerun.
func freshIDOf(subject person) shared.ID { return subject.item }

// QS-19, the full chain: every storage location, the journal, the tombstone, the pseudonym.
func TestAFullErasureServesEveryStorageLocation(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "anna-"+freshID(t).String()+"@example.org")

	erased, err := eraserFor(t).EraseAndSettle(ctx, subjectActor(subject),
		erasureRequest(ctx, t, subject, domain.ModeFullDelete), nil)
	if err != nil {
		t.Fatalf("erasing: %v", err)
	}
	if !erased.AccountRemoved {
		t.Fatalf("the account was not removed: %+v", erased)
	}

	// Every location the data catalogue names for a person, checked in the database.
	for what, query := range map[string]string{
		"the account":         `SELECT count(*) FROM account WHERE id = $1`,
		"their memberships":   `SELECT count(*) FROM membership WHERE account_id = $1`,
		"their tokens":        `SELECT count(*) FROM access_token WHERE account_id = $1`,
		"their feeds":         `SELECT count(*) FROM calendar_feed WHERE account_id = $1`,
		"their passkeys":      `SELECT count(*) FROM webauthn_credential WHERE account_id = $1`,
		"their comments":      `SELECT count(*) FROM comment WHERE author_id = $1`,
		"their notifications": `SELECT count(*) FROM notification WHERE recipient_id = $1`,
	} {
		if rows := countIn(ctx, t, query, subject.account.String()); rows != 0 {
			t.Errorf("%s: %d rows survived the erasure", what, rows)
		}
	}

	// The work stays and loses the person: an entry belongs to the workspace.
	var assignee *string
	if err := adminPool(ctx, t).QueryRow(ctx,
		`SELECT assignee_id::text FROM work_item WHERE id = $1`, subject.item.String()).
		Scan(&assignee); err != nil {
		t.Fatalf("reading the entry: %v", err)
	}
	if assignee != nil {
		t.Errorf("the entry is still assigned to %v", *assignee)
	}

	// The deletion journal is what stops a restore bringing the person back (backup-restore.md §7).
	journal := countIn(ctx, t,
		`SELECT count(*) FROM deletion_journal WHERE tenant_id = $1 AND reason = 'DSR_ERASURE'`,
		subject.tenant.String())
	if journal < 2 {
		t.Errorf("%d journal entries were written - the comment and the account each owe one", journal)
	}
	// And the tombstone is what stops a device that was offline recreating it.
	if rows := countIn(ctx, t,
		`SELECT count(*) FROM tombstone WHERE tenant_id = $1 AND entity = 'account'`,
		subject.tenant.String()); rows != 1 {
		t.Errorf("%d tombstones were written for the account", rows)
	}

	// The trail is exempt from erasure and pseudonymises instead (audit.md §6).
	if rows := countIn(ctx, t,
		`SELECT count(*) FROM audit_pseudonym WHERE tenant_id = $1 AND actor_id = $2`,
		subject.tenant.String(), subject.account.String()); rows != 1 {
		t.Errorf("%d pseudonyms were recorded", rows)
	}
	// The erasure itself is in the trail, as a critical entry naming its occasion.
	if rows := countIn(ctx, t, `
		SELECT count(*) FROM audit_log
		WHERE tenant_id = $1 AND action = 'dsr.erased' AND legal_basis = 'dsr.erasure'
		  AND severity = 'CRITICAL'`, subject.tenant.String()); rows != 1 {
		t.Errorf("%d erasures were recorded in the trail", rows)
	}
}

// The other mode: the authorship stays, and everything of the person's in the account goes.
func TestAnAnonymisationKeepsTheWorkspacesContent(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "bea-"+freshID(t).String()+"@example.org")

	if _, err := eraserFor(t).EraseAndSettle(ctx, subjectActor(subject),
		erasureRequest(ctx, t, subject, domain.ModeAnonymize), nil); err != nil {
		t.Fatalf("erasing: %v", err)
	}

	var name, status string
	var email *string
	if err := adminPool(ctx, t).QueryRow(ctx,
		`SELECT display_name, status::text, email FROM account WHERE id = $1`,
		subject.account.String()).Scan(&name, &status, &email); err != nil {
		t.Fatalf("the account did not survive an anonymisation: %v", err)
	}
	if name != privacyservice.FormerUser || status != "ANONYMIZED" || email != nil {
		t.Errorf("the account reads %q / %s / %v", name, status, email)
	}

	// The workspace's content - which belongs to third parties as much as to the person - stays.
	if rows := countIn(ctx, t, `SELECT count(*) FROM comment WHERE author_id = $1`,
		subject.account.String()); rows != 1 {
		t.Errorf("%d of the person's comments survived an anonymisation, want 1", rows)
	}
	// And the credentials still go: an anonymised account must not keep a token that works.
	if rows := countIn(ctx, t, `SELECT count(*) FROM access_token WHERE account_id = $1`,
		subject.account.String()); rows != 0 {
		t.Errorf("%d credentials survived", rows)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM webauthn_credential WHERE account_id = $1`,
		subject.account.String()); rows != 0 {
		t.Errorf("%d passkeys survived an anonymisation", rows)
	}
}

// UC-PRV-03 ("media nobody else uses is removed"): an anonymisation keeps the person's intake
// entries, so a file they attached to one stays, and an earlier version they saved of a
// colleague's file stays with the file; the upload nothing names still goes.
func TestAnAnonymisationKeepsTheFilesAKeptEntryAndAColleaguesVersionHold(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "cleo-"+freshID(t).String()+"@example.org")
	attached, earlier, colleagues := freshID(t), freshID(t), freshID(t)
	upload := func(id shared.ID, by any) []any {
		return []any{id.String(), subject.tenant.String(), "media/" + id.String(), "sha-" + id.String(), by}
	}
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage, status, created_by)
		  VALUES ($1, $2, $3, 'text/plain', 12, $4, 'ATTACHMENT', 'READY', $5)`, upload(attached, subject.account.String())},
		{`INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage, status, created_by)
		  VALUES ($1, $2, $3, 'text/plain', 12, $4, 'ATTACHMENT', 'READY', $5)`, upload(earlier, subject.account.String())},
		{`INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage, status, created_by)
		  VALUES ($1, $2, $3, 'text/plain', 12, $4, 'ATTACHMENT', 'READY', $5)`, upload(colleagues, nil)},
		{`INSERT INTO jumble_entry (id, tenant_id, channel, raw_body, attachments, created_by)
		  VALUES ($1, $2, 'EMAIL', 'kept', ARRAY[$3::uuid], $4)`,
			[]any{freshID(t).String(), subject.tenant.String(), attached.String(), subject.account.String()}},
		{`INSERT INTO media_version (tenant_id, media_id, number, earlier_media_id, saved_by, saved_at)
		  VALUES ($1, $2, 1, $3, $4, now())`,
			[]any{subject.tenant.String(), colleagues.String(), earlier.String(), subject.account.String()}},
	} {
		if _, err := adminPool(ctx, t).Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the files: %v\n%s", err, statement.sql)
		}
	}

	if _, err := eraserFor(t).EraseAndSettle(ctx, subjectActor(subject),
		erasureRequest(ctx, t, subject, domain.ModeAnonymize), nil); err != nil {
		t.Fatalf("erasing: %v", err)
	}

	if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1`, subject.media.String()); rows != 0 {
		t.Fatal("the upload nothing names survived the erasure")
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1`, attached.String()); rows != 1 {
		t.Error("the erasure discarded the file a kept intake entry holds")
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM media_version WHERE earlier_media_id = $1`, earlier.String()); rows != 1 {
		t.Error("the erasure discarded the version the person saved of a colleague's file")
	}
}

// placingAfterTheDecision is the erasure's repository with a placement committed right after the
// erasure decided which files go: the race between the decision and the removal.
type placingAfterTheDecision struct {
	postgres.PrivacyRepository
	place func()
}

func (p placingAfterTheDecision) OrphanedMedia(ctx context.Context, accountID shared.ID) ([]privacyrepo.Medium, error) {
	media, err := p.PrivacyRepository.OrphanedMedia(ctx, accountID)
	if err == nil {
		p.place()
	}
	return media, err
}

// UC-PRV-03 ("media nobody else uses is removed") against a placement: a file an entry claims
// after the erasure decided it goes keeps its row and its bytes.
func TestAFilePlacedAfterTheErasureDecidedKeepsItsBytes(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "dora-"+freshID(t).String()+"@example.org")
	store := storage.NewLocalStorage(t.TempDir())
	key := "media/" + subject.media.String()
	if err := store.Put(ctx, storageport.Upload{
		Key: key, Content: strings.NewReader("the bytes"), Size: 9, ContentType: "text/plain",
	}); err != nil {
		t.Fatal(err)
	}

	eraser := eraserFor(t)
	eraser.Objects = store
	eraser.Erasure = placingAfterTheDecision{PrivacyRepository: privacyRepo(), place: func() {
		if err := write(ctx, t, subject.tenant, func(ctx context.Context) error {
			if _, err := mediaRepo().Add(ctx, subject.item, subject.media, shared.HLC{}); err != nil {
				return err
			}
			return mediaRepo().Claim(ctx, subject.media)
		}); err != nil {
			t.Errorf("placing the file: %v", err)
		}
	}}
	if _, err := eraser.EraseAndSettle(ctx, subjectActor(subject),
		erasureRequest(ctx, t, subject, domain.ModeAnonymize), nil); err != nil {
		t.Fatalf("erasing: %v", err)
	}

	if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1 AND deleted_at IS NULL`,
		subject.media.String()); rows != 1 {
		t.Error("the erasure removed or marked a file an entry placed after its decision")
	}
	if object, err := store.Get(ctx, key); err != nil {
		t.Errorf("the placed file lost its bytes: %v", err)
	} else {
		_ = object.Content.Close()
	}
}

// revivingAfterTheMark runs fn once, after the transaction that marked the erasure's files
// committed: a pass reviving one of them between the mark and the removal.
type revivingAfterTheMark struct {
	persistence.UnitOfWork
	marked *bool
	fn     func()
}

func (r revivingAfterTheMark) Within(
	ctx context.Context, scope persistence.Scope, fn func(ctx context.Context) error,
) error {
	err := r.UnitOfWork.Within(ctx, scope, fn)
	if err == nil && *r.marked {
		*r.marked = false
		r.fn()
	}
	return err
}

// notingTheMark is the erasure's repository, noting that the erasure marked its files.
type notingTheMark struct {
	postgres.PrivacyRepository
	marked *bool
}

func (n notingTheMark) MarkMedia(
	ctx context.Context, media []privacyrepo.Medium, at time.Time,
) ([]privacyrepo.Medium, error) {
	marked, err := n.PrivacyRepository.MarkMedia(ctx, media, at)
	*n.marked = err == nil && len(marked) > 0
	return marked, err
}

// UC-PRV-03 ("media nobody else uses is removed") against a revival: a file a pass brings back
// between the erasure's mark and its removal keeps its row and its bytes, and the removal writes
// no journal entry and no tombstone for it; a file nothing names goes with both.
func TestAFileRevivedAfterTheErasureMarkedItKeepsItsBytes(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "edda-"+freshID(t).String()+"@example.org")
	orphan := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx,
		`INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage, created_by)
		 VALUES ($1, $2, $3, 'text/plain', 12, $4, 'ATTACHMENT', $5)`,
		orphan.String(), subject.tenant.String(), "media/"+orphan.String(), "sha-"+orphan.String(),
		subject.account.String()); err != nil {
		t.Fatal(err)
	}
	store := storage.NewLocalStorage(t.TempDir())
	for _, id := range []shared.ID{subject.media, orphan} {
		if err := store.Put(ctx, storageport.Upload{
			Key: "media/" + id.String(), Content: strings.NewReader("the bytes"), Size: 9, ContentType: "text/plain",
		}); err != nil {
			t.Fatal(err)
		}
	}

	marked := false
	moment := created.Add(-time.Hour)
	eraser := eraserFor(t)
	eraser.Objects = store
	eraser.Erasure = notingTheMark{PrivacyRepository: privacyRepo(), marked: &marked}
	eraser.UnitOfWork = revivingAfterTheMark{UnitOfWork: eraser.UnitOfWork, marked: &marked, fn: func() {
		if err := write(ctx, t, subject.tenant, func(ctx context.Context) error {
			if _, err := mediaRepo().Add(ctx, subject.item, subject.media, shared.HLC{}); err != nil {
				return err
			}
			_, err := mediaRepo().Revive(ctx, []shared.ID{subject.media}, &moment)
			return err
		}); err != nil {
			t.Errorf("reviving the file: %v", err)
		}
	}}
	if _, err := eraser.EraseAndSettle(ctx, subjectActor(subject),
		erasureRequest(ctx, t, subject, domain.ModeAnonymize), nil); err != nil {
		t.Fatalf("erasing: %v", err)
	}

	recorded := func(table string, id shared.ID) int {
		return countIn(ctx, t, `SELECT count(*) FROM `+table+`
			WHERE tenant_id = $1 AND entity = 'media_object' AND entity_id = $2`,
			subject.tenant.String(), id.String())
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1 AND deleted_at IS NULL`,
		subject.media.String()); rows != 1 {
		t.Error("the erasure removed a file a pass revived after its mark")
	}
	if object, err := store.Get(ctx, "media/"+subject.media.String()); err != nil {
		t.Errorf("the revived file lost its bytes: %v", err)
	} else {
		_ = object.Content.Close()
	}
	if recorded("deletion_journal", subject.media) != 0 || recorded("tombstone", subject.media) != 0 {
		t.Error("the erasure journalled the removal of a file it kept")
	}

	if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1`, orphan.String()); rows != 0 {
		t.Error("the file nothing names kept its row")
	}
	if object, err := store.Get(ctx, "media/"+orphan.String()); err == nil {
		_ = object.Content.Close()
		t.Error("the file nothing names kept its bytes")
	}
	if recorded("deletion_journal", orphan) != 1 || recorded("tombstone", orphan) != 1 {
		t.Error("the removal of the file nothing names was not journalled")
	}
}

// The one cross-tenant question, asked of the function that answers identifiers and nothing else.
func TestTheSubjectLookupAnswersWorkspacesAndNothingElse(t *testing.T) {
	ctx := context.Background()
	email := "carla-" + freshID(t).String() + "@example.org"
	first := seedSubject(ctx, t, email)
	second := seedSubject(ctx, t, email)
	stranger := seedSubject(ctx, t, "dora-"+freshID(t).String()+"@example.org")

	var tenants []shared.ID
	if err := read(ctx, t, first.tenant, func(ctx context.Context) error {
		var err error
		tenants, err = privacyRepo().Tenants(ctx, email)
		return err
	}); err != nil {
		t.Fatalf("looking the person up: %v", err)
	}

	found := map[shared.ID]bool{}
	for _, tenant := range tenants {
		found[tenant] = true
	}
	if !found[first.tenant] || !found[second.tenant] {
		t.Errorf("the person's workspaces came back as %v", tenants)
	}
	if found[stranger.tenant] {
		t.Error("somebody else's workspace came back")
	}

	// The address is matched the way the uniqueness index is: two spellings are one person.
	var upper []shared.ID
	if err := read(ctx, t, first.tenant, func(ctx context.Context) error {
		var err error
		upper, err = privacyRepo().Tenants(ctx, strings.ToUpper(email))
		return err
	}); err != nil {
		t.Fatalf("looking the person up: %v", err)
	}
	if len(upper) != len(tenants) {
		t.Errorf("a different spelling of the address answered %d workspaces", len(upper))
	}
}

// An erasure in one workspace is an erasure in one workspace.
func TestAnErasureDoesNotReachAnotherWorkspace(t *testing.T) {
	ctx := context.Background()
	email := "erik-" + freshID(t).String() + "@example.org"
	here := seedSubject(ctx, t, email)
	elsewhere := seedSubject(ctx, t, email)

	if _, err := eraserFor(t).EraseAndSettle(ctx, subjectActor(here),
		erasureRequest(ctx, t, here, domain.ModeFullDelete), nil); err != nil {
		t.Fatalf("erasing: %v", err)
	}

	if rows := countIn(ctx, t, `SELECT count(*) FROM account WHERE id = $1`,
		elsewhere.account.String()); rows != 1 {
		t.Error("the erasure reached the person's account in another workspace")
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM comment WHERE author_id = $1`,
		elsewhere.account.String()); rows != 1 {
		t.Error("the erasure reached another workspace's content")
	}
}

// The restriction, written and read back: a state of the account rather than a lock.
func TestARestrictionIsAStateOfTheAccount(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "frida-"+freshID(t).String()+"@example.org")

	if err := write(ctx, t, subject.tenant, func(ctx context.Context) error {
		written, err := privacyRepo().SetStatus(ctx, subject.account, "RESTRICTED", created)
		if err != nil {
			return err
		}
		if !written {
			t.Error("the account was not found")
		}
		return nil
	}); err != nil {
		t.Fatalf("restricting: %v", err)
	}

	// And the batch question the assignment policy asks before it draws.
	var restricted map[shared.ID]bool
	if err := read(ctx, t, subject.tenant, func(ctx context.Context) error {
		var err error
		restricted, err = postgres.NewAccountRepository().Restricted(ctx, []shared.ID{subject.account})
		return err
	}); err != nil {
		t.Fatalf("reading the restriction: %v", err)
	}
	if !restricted[subject.account] {
		t.Error("a restricted account is not reported as restricted")
	}
}

// An invitation nobody accepted reads as one: it still holds its token, which redeeming clears.
func TestTheLockedReadSaysAnInvitationIsOpen(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "hanna-"+freshID(t).String()+"@example.org")
	if _, err := adminPool(ctx, t).Exec(ctx,
		`UPDATE account SET status = 'RESTRICTED', redemption_token_hash = $2 WHERE id = $1`,
		subject.account.String(), "invite-"+subject.account.String()); err != nil {
		t.Fatalf("inviting: %v", err)
	}
	if err := write(ctx, t, subject.tenant, func(ctx context.Context) error {
		account, found, err := privacyRepo().LockStatus(ctx, subject.account)
		if err != nil {
			return err
		}
		if !found || account.Status != identity.AccountRestricted || !account.InvitationOpen {
			t.Errorf("the account reads %+v, found %v", account, found)
		}
		return nil
	}); err != nil {
		t.Fatalf("reading the status: %v", err)
	}
}

// The status a restriction starts from, read with the row locked - and not across workspaces: the
// account of another workspace answers as not found under this one's transaction.
func TestARestrictionReadsTheStatusItStartsFrom(t *testing.T) {
	ctx := context.Background()
	here := seedSubject(ctx, t, "greta-"+freshID(t).String()+"@example.org")
	elsewhere := seedSubject(ctx, t, "greta-"+freshID(t).String()+"@example.org")
	if _, err := adminPool(ctx, t).Exec(ctx,
		`UPDATE account SET status = 'ANONYMIZED' WHERE id = $1`, here.account.String()); err != nil {
		t.Fatalf("anonymising: %v", err)
	}

	if err := write(ctx, t, here.tenant, func(ctx context.Context) error {
		account, found, err := privacyRepo().LockStatus(ctx, here.account)
		if err != nil {
			return err
		}
		if !found || account.Status != identity.AccountAnonymized || account.InvitationOpen {
			t.Errorf("the account reads %+v, found %v", account, found)
		}
		// The row stays locked until this transaction ends: that is what the decision relies on.
		var locked int
		err = adminPool(ctx, t).QueryRow(ctx,
			`SELECT 1 FROM account WHERE id = $1 FOR UPDATE NOWAIT`, here.account.String()).Scan(&locked)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
			t.Errorf("a second transaction locked the row too: %v", err)
		}

		_, found, err = privacyRepo().LockStatus(ctx, elsewhere.account)
		if err != nil {
			return err
		}
		if found {
			t.Error("another workspace's account was read")
		}
		return nil
	}); err != nil {
		t.Fatalf("reading the status: %v", err)
	}
}

// A case set waiting keeps its reason through the database, is listed and counted as open, and
// cannot be set waiting from another workspace (data-protection.md §4, rule 3).
func TestACaseWaitsWithItsReasonInItsOwnWorkspaceOnly(t *testing.T) {
	ctx := context.Background()
	here := seedSubject(ctx, t, "wait-"+freshID(t).String()+"@example.org")
	elsewhere := seedSubject(ctx, t, "wait-"+freshID(t).String()+"@example.org")
	request := erasureRequest(ctx, t, here, domain.ModeFullDelete)

	refusal, err := domain.RefusalOf(domain.CodeErasureBlockedByIntegration,
		map[string]string{"connectors": "1", "hooks": "0", "agents": "2"}, created)
	if err != nil {
		t.Fatalf("refusal: %v", err)
	}
	blocked, err := request.Block(refusal)
	if err != nil {
		t.Fatalf("blocking: %v", err)
	}

	var moved bool
	if err := write(ctx, t, elsewhere.tenant, func(ctx context.Context) error {
		moved, err = privacyRepo().Block(ctx, blocked)
		return err
	}); err != nil || moved {
		t.Fatalf("another workspace set the case waiting: %v, %v", moved, err)
	}
	if err := write(ctx, t, here.tenant, func(ctx context.Context) error {
		moved, err = privacyRepo().Block(ctx, blocked)
		return err
	}); err != nil || !moved {
		t.Fatalf("the workspace could not set its case waiting: %v, %v", moved, err)
	}
	if err := write(ctx, t, here.tenant, func(ctx context.Context) error {
		moved, err = privacyRepo().Block(ctx, blocked)
		return err
	}); err != nil || moved {
		t.Errorf("a waiting case was set waiting again: %v, %v", moved, err)
	}

	var read domain.Request
	var listed privacyrepo.Page
	var deadlines privacyrepo.Deadlines
	if err := write(ctx, t, here.tenant, func(ctx context.Context) error {
		if read, err = privacyRepo().Find(ctx, request.ID); err != nil {
			return err
		}
		if listed, err = privacyRepo().List(ctx, privacyrepo.Filter{Size: 10}); err != nil {
			return err
		}
		deadlines, err = privacyRepo().Deadlines(ctx, created)
		return err
	}); err != nil {
		t.Fatalf("reading: %v", err)
	}
	if read.Status != domain.StatusBlocked || !reflect.DeepEqual(read.Refusal.Params, refusal.Params) ||
		read.Refusal.Code != refusal.Code || !read.Refusal.At.Equal(created) {
		t.Errorf("the case reads back as %s with %+v", read.Status, read.Refusal)
	}
	if len(listed.Requests) != 1 || deadlines.Open != 1 {
		t.Errorf("listed %d, counted %d open, want the waiting case", len(listed.Requests), deadlines.Open)
	}

	again, err := read.Start("", "", "")
	if err != nil {
		t.Fatalf("starting again: %v", err)
	}
	if err := write(ctx, t, here.tenant, func(ctx context.Context) error {
		if _, err := privacyRepo().Save(ctx, again); err != nil {
			return err
		}
		read, err = privacyRepo().Find(ctx, request.ID)
		return err
	}); err != nil {
		t.Fatalf("saving the start: %v", err)
	}
	if read.Status != domain.StatusInProgress || !read.Refusal.IsZero() {
		t.Errorf("started again as %s with %+v", read.Status, read.Refusal)
	}
}
