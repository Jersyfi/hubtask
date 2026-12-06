// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package admin

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	adminrepo "github.com/Jersyfi/hubtask/core/application/repository/admin"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	domain "github.com/Jersyfi/hubtask/core/domain/model/identity"
	knowledge "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	work "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/queue"
	"github.com/Jersyfi/hubtask/core/port/text"
)

var (
	now          = time.Date(2026, 9, 1, 9, 0, 0, 0, time.UTC)
	operatorID   = shared.ID("018f2a1b-0000-7000-8000-0000000000a1")
	operatorHome = shared.ID("018f2a1b-0000-7000-8000-0000000000a0")
)

// operator is the control plane's actor: a PAT with the admin scope, minted in the operator's
// own workspace - deliberately not a member of the tenants it administers.
func operator() appshared.ActorContext {
	return appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: operatorHome, AccountID: operatorID,
		AccountName: "Root Operator", Scopes: []string{adminTenantsScope},
	}
}

// ---- fakes ----

type unitOfWork struct {
	scopes []persistence.Scope
}

func (u *unitOfWork) Within(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	u.scopes = append(u.scopes, scope)
	return fn(ctx)
}

func (u *unitOfWork) WithinReadOnly(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	return u.Within(ctx, scope, fn)
}

type tenantsStore struct {
	// planNames is what a plan's identifier names, for SetPlan.
	planNames map[shared.ID]string
	// taken are references another workspace holds, for SetReference.
	taken map[string]bool
	// slugsTaken are short names another workspace holds, refused by Insert as the index does.
	slugsTaken map[string]bool
	inserted   []adminrepo.TenantRecord
	record     adminrepo.TenantRecord
	findErr    error
	moved      []string
	moveOK     bool
	listed     []adminrepo.TenantRecord
	deletions  []time.Time
	deleteOK   bool
	// The operator's opening: what was written, and the moments a close was asked for.
	openings []domain.PasswordOpening
	closes   []time.Time
	// racing is an opening another transaction commits just before a close's statement runs.
	racing *domain.PasswordOpening
	// cancels counts the cancel's statement; purgeRacing is the grace job's mark landing just
	// before it runs.
	cancels     int
	purgeRacing bool
}

func (s *tenantsStore) List(context.Context) ([]adminrepo.TenantRecord, error) {
	return s.listed, nil
}

func (s *tenantsStore) Insert(_ context.Context, record adminrepo.TenantRecord) error {
	if s.slugsTaken[record.Slug] {
		params := map[string]string{"slug": record.Slug}
		return shared.ErrConflict.WithDetail("admin.slug_taken").WithParams(params).
			WithFields(shared.FieldError{Path: "/slug", Code: "admin.slug_taken", Params: params})
	}
	s.inserted = append(s.inserted, record)
	// The row a provisioning reads back in its own transaction, as the table would answer it.
	if s.record.ID.IsZero() {
		version := s.record.Version
		s.record = record
		if s.record.Version == 0 {
			s.record.Version = max(version, 1)
		}
	}
	return nil
}

func (s *tenantsStore) Find(context.Context) (adminrepo.TenantRecord, error) {
	if s.findErr != nil {
		return adminrepo.TenantRecord{}, s.findErr
	}
	return s.record, nil
}

func (s *tenantsStore) RequestDeletion(
	_ context.Context, purgeAfter, _ time.Time,
) (bool, error) {
	s.deletions = append(s.deletions, purgeAfter)
	if s.deleteOK {
		// As the statement does: the row leaves, and its version moves with it.
		s.record.StatusBeforeDeletion, s.record.Status = s.record.Status, domain.TenantPendingDeletion
		s.record.PurgeAfter = purgeAfter
		s.record.Version++
	}
	return s.deleteOK, nil
}

// CancelDeletion moves the one row back, as the guarded statement does: only a pending row
// without the purge's mark.
func (s *tenantsStore) CancelDeletion(context.Context, time.Time) (domain.TenantStatus, bool, error) {
	s.cancels++
	if s.purgeRacing {
		s.record.PurgeStartedAt = now
	}
	if s.record.Status != domain.TenantPendingDeletion || !s.record.PurgeStartedAt.IsZero() {
		return "", false, nil
	}
	back := s.record.StatusBeforeDeletion
	if back == "" {
		back = domain.TenantSuspended
	}
	s.record.Status, s.record.StatusBeforeDeletion, s.record.PurgeAfter = back, "", time.Time{}
	s.record.Version++
	return back, true, nil
}

// OpenPassword writes the opening onto the one row, as the statement does where the workspace is
// active.
func (s *tenantsStore) OpenPassword(
	_ context.Context, opening domain.PasswordOpening, _ time.Time,
) (bool, error) {
	if s.record.Status != domain.TenantActive {
		return false, nil
	}
	s.openings = append(s.openings, opening)
	s.record.PasswordOpening = opening
	return true, nil
}

// ClosePassword clears it - any, or only one due by `due` - as the statement does.
func (s *tenantsStore) ClosePassword(_ context.Context, due, _ time.Time) (bool, error) {
	s.closes = append(s.closes, due)
	if s.racing != nil {
		s.record.PasswordOpening, s.racing = *s.racing, nil
	}
	until := s.record.PasswordOpening.Until
	if until.IsZero() || (!due.IsZero() && until.After(due)) {
		return false, nil
	}
	s.record.PasswordOpening = domain.PasswordOpening{}
	return true, nil
}

func (s *tenantsStore) SetStatus(
	_ context.Context, from, to domain.TenantStatus, _ time.Time,
) (bool, error) {
	s.moved = append(s.moved, string(from)+"->"+string(to))
	if s.moveOK {
		// As the statement does: the row moves and its version with it.
		s.record.Status = to
		s.record.Version++
	}
	return s.moveOK, nil
}

type journalStore struct{ entries []adminrepo.InstanceEvent }

func (s *journalStore) Record(_ context.Context, entry adminrepo.InstanceEvent) error {
	s.entries = append(s.entries, entry)
	return nil
}

// Page walks what was recorded, newest first, as the real one does.
func (s *journalStore) Page(
	_ context.Context, filter adminrepo.JournalFilter, cursor string, size int,
) ([]adminrepo.InstanceEvent, adminrepo.PageInfo, error) {
	newest := make([]adminrepo.InstanceEvent, 0, len(s.entries))
	for i := len(s.entries) - 1; i >= 0; i-- {
		entry := s.entries[i]
		if !strings.HasPrefix(entry.Action, filter.ActionPrefix) {
			continue
		}
		if filter.TenantSlug != "" && entry.TenantSlug != filter.TenantSlug {
			continue
		}
		newest = append(newest, entry)
	}
	// The cursor is the identifier of the last entry of the page before, which is enough for a
	// fake: what the tests here are about is the authorisation and the clamp, not the keyset.
	if cursor != "" {
		for i, entry := range newest {
			if entry.ID.String() == cursor {
				newest = newest[i+1:]
				break
			}
		}
	}
	if len(newest) > size {
		last := newest[size-1]
		return newest[:size], adminrepo.PageInfo{NextCursor: last.ID.String(), HasMore: true}, nil
	}
	return newest, adminrepo.PageInfo{}, nil
}

type accountsStore struct{ inserted []domain.Account }

func (s *accountsStore) Insert(_ context.Context, account domain.Account) error {
	s.inserted = append(s.inserted, account)
	return nil
}

type redemptionStore struct {
	accountID shared.ID
	expiresAt time.Time
}

func (s *redemptionStore) SetRedemptionToken(
	_ context.Context, accountID shared.ID, _ domain.Token, expiresAt, _ time.Time,
) (bool, error) {
	s.accountID, s.expiresAt = accountID, expiresAt
	return true, nil
}

type grantsStore struct{ grants []domain.Grant }

func (s *grantsStore) Grant(_ context.Context, grant domain.Grant) (domain.Grant, bool, error) {
	s.grants = append(s.grants, grant)
	return grant, true, nil
}

type containersStore struct{ inserted []work.Container }

func (s *containersStore) Insert(_ context.Context, container work.Container) (work.Container, error) {
	s.inserted = append(s.inserted, container)
	return container, nil
}

type bucketsStore struct{ inserted []work.Bucket }

func (s *bucketsStore) Insert(_ context.Context, bucket work.Bucket) error {
	s.inserted = append(s.inserted, bucket)
	return nil
}

// structureFake answers the structure in force for the example collection: the system default -
// a list first, a board offered - unless a test opens it on the board.
type structureFake struct {
	boardFirst bool
	asked      []work.Container
}

func (s *structureFake) InForce(_ context.Context, container work.Container) (work.EffectiveStructure, error) {
	s.asked = append(s.asked, container)
	views := &work.Views{Offered: []work.ViewLayout{work.ViewListCollapsed, work.ViewKanban}, Default: work.ViewListCollapsed}
	if s.boardFirst {
		views.Default = work.ViewKanban
	}
	return work.EffectiveStructure{Values: work.StructureValues{Views: views}}, nil
}

type labelsStore struct{ inserted []work.Label }

func (s *labelsStore) Insert(_ context.Context, label work.Label) error {
	s.inserted = append(s.inserted, label)
	return nil
}

// notesStore keeps the pages and versions written, in memory.
type notesStore struct {
	pages    []knowledge.Page
	versions []knowledge.Version
}

func (s *notesStore) Insert(_ context.Context, page knowledge.Page) error {
	s.pages = append(s.pages, page)
	return nil
}

func (s *notesStore) InsertVersion(_ context.Context, version knowledge.Version) error {
	s.versions = append(s.versions, version)
	return nil
}

type eventsStore struct{ appended []event.Envelope }

func (s *eventsStore) Append(_ context.Context, envelope event.Envelope) error {
	s.appended = append(s.appended, envelope)
	return nil
}

type changesStore struct{ recorded []changelog.Change }

func (s *changesStore) Record(_ context.Context, change changelog.Change) error {
	s.recorded = append(s.recorded, change)
	return nil
}

type auditSink struct{ entries []audit.Entry }

// Append refuses what the real sink refuses: an entry the trail could not stand behind aborts the
// transaction there, and a fake that accepted it is how an installation-level write that recorded
// an entry without a workspace passed every test here and failed on every real server.
func (s *auditSink) Append(_ context.Context, entry audit.Entry) error {
	if err := entry.Validate(); err != nil {
		return err
	}
	s.entries = append(s.entries, entry)
	return nil
}

// renderer records what it was asked so the test can prove the seeded names came through the
// workspace's own locale.
type renderer struct {
	asked []string
	// decomposed makes the fake answer the way a catalogue file with combining marks would.
	decomposed bool
}

func (r *renderer) Render(locale, code string, _ map[string]string) string {
	r.asked = append(r.asked, locale+":"+code)
	if r.decomposed {
		return "U\u0308bersicht " + code
	}
	return "rendered " + code
}

type hlcSource struct{ count uint32 }

func (h *hlcSource) Next() shared.HLC {
	h.count++
	return shared.HLC{Physical: now, Counter: h.count, Device: "server"}
}

type provisionFixture struct {
	handler    ProvisionTenant
	tenants    *tenantsStore
	journal    *journalStore
	accounts   *accountsStore
	redemption *redemptionStore
	grants     *grantsStore
	containers *containersStore
	buckets    *bucketsStore
	labels     *labelsStore
	notes      *notesStore
	structure  *structureFake
	events     *eventsStore
	changes    *changesStore
	audit      *auditSink
	renderer   *renderer
	work       *unitOfWork
	hosts      *hostsStore
	jobs       *jobsFake
}

// hostsStore is the hosts a workspace answers at, in memory.
type hostsStore struct {
	rows []domain.TenantHost
	// taken are hosts another workspace answers at, refused as the store's unique index refuses them.
	taken map[string]bool
}

func (s *hostsStore) Insert(_ context.Context, host domain.TenantHost) error {
	if s.taken[host.Host] {
		params := map[string]string{"host": host.Host}
		return shared.ErrConflict.WithDetail("admin.host_taken").WithParams(params).
			WithFields(shared.FieldError{Path: "/host", Code: "admin.host_taken", Params: params})
	}
	s.rows = append(s.rows, host)
	return nil
}

func (s *hostsStore) List(context.Context) ([]domain.TenantHost, error) { return s.rows, nil }

func newProvisionFixture() *provisionFixture {
	f := &provisionFixture{
		tenants: &tenantsStore{}, journal: &journalStore{}, accounts: &accountsStore{},
		redemption: &redemptionStore{}, grants: &grantsStore{}, containers: &containersStore{},
		buckets: &bucketsStore{}, labels: &labelsStore{}, notes: &notesStore{}, events: &eventsStore{},
		changes: &changesStore{}, audit: &auditSink{}, renderer: &renderer{}, work: &unitOfWork{},
		hosts: &hostsStore{}, jobs: &jobsFake{}, structure: &structureFake{},
	}
	f.handler = ProvisionTenant{
		Tenants: f.tenants, Journal: f.journal, Accounts: f.accounts,
		Redemption: f.redemption, Grants: f.grants, Containers: f.containers,
		Buckets: f.buckets, Labels: f.labels, Notes: f.notes, Structure: f.structure, Events: f.events, Changes: f.changes,
		Audit: f.audit, Renderer: f.renderer, UnitOfWork: f.work,
		Clock: clock.Fixed(now), IDs: &sequentialIDs{}, HLC: &hlcSource{},
		Entropy: clock.FixedEntropy{}, Tenancy: env.TenancyMulti, Text: text.Composing{},
		Hosts: f.hosts, InstallationHost: "hubtask.example",
		Jobs: f.jobs, RetentionInterval: time.Hour,
	}
	return f
}

// A new workspace's retention sweep is asked for by the provisioning itself, one interval out
// (data-retention.md §5): nothing enumerates tenants, so a workspace in which nobody ever trashed
// anything would otherwise never age out its sessions, notifications or jumble.
func TestProvisioningSeedsTheWorkspacesRetentionSweep(t *testing.T) {
	f := newProvisionFixture()

	provisioned, err := f.handler.Execute(t.Context(), operator(), provisionCommand())
	if err != nil {
		t.Fatalf("provisioning: %v", err)
	}

	if len(f.jobs.requests) != 1 {
		t.Fatalf("%d jobs asked for, want the one sweep: %+v", len(f.jobs.requests), f.jobs.requests)
	}
	want := queue.RetentionSweep(provisioned.Tenant.ID, now.Add(time.Hour))
	got := f.jobs.requests[0]
	if got.Kind != want.Kind || got.TenantID != want.TenantID || got.DedupeKey != want.DedupeKey ||
		!got.RunAt.Equal(want.RunAt) {
		t.Errorf("asked for %+v, want %+v", got, want)
	}
}

// UC-INS-07 check 3: where mail is sent, the owner's invitation is queued and the answer says so,
// with no token; where it is not, the token is answered once and nothing is mailed. Never both:
// the mail mints a token of its own at delivery, which would void the one answered.
func TestTheOwnersWayInIsMailedOrHandedOverNeverBoth(t *testing.T) {
	for _, mails := range []bool{true, false} {
		f := newProvisionFixture()
		f.handler.MailsOwner = mails
		provisioned, err := f.handler.Execute(t.Context(), operator(), provisionCommand())
		if err != nil {
			t.Fatalf("provisioning: %v", err)
		}
		var invitations []queue.Request
		for _, request := range f.jobs.requests {
			if request.Kind == queue.KindInvitationEmail {
				invitations = append(invitations, request)
			}
		}
		stored := f.redemption.accountID
		out, err := f.handler.Descriptor().Handler.Invoke(t.Context(), operator(), usecase.Input{
			"slug": "other-" + map[bool]string{true: "mail", false: "link"}[mails], "display_name": "Other",
			"owner_email": "owner@example.com",
		})
		if err != nil {
			t.Fatalf("provisioning through the catalogue: %v", err)
		}
		_, answered := out["owner_redemption_token"]
		if mails {
			if provisioned.OwnerDelivery != "MAIL" || !provisioned.OwnerRedemption.IsEmpty() || !stored.IsZero() {
				t.Errorf("with mail: delivery %q, a token answered or stored", provisioned.OwnerDelivery)
			}
			if len(invitations) != 1 || invitations[0].TenantID != provisioned.Tenant.ID ||
				invitations[0].Payload["account_id"] != provisioned.OwnerAccountID.String() {
				t.Errorf("with mail the invitations queued are %+v", invitations)
			}
			if _, named := invitations[0].Payload["invited_by"]; named {
				t.Error("the control plane was named as the inviter")
			}
			if answered || out["owner_delivery"] != "MAIL" {
				t.Errorf("with mail the answer is %v", out)
			}
			continue
		}
		if provisioned.OwnerDelivery != "LINK" || provisioned.OwnerRedemption.IsEmpty() || stored != provisioned.OwnerAccountID {
			t.Errorf("without mail: delivery %q, the token not answered or not stored", provisioned.OwnerDelivery)
		}
		if len(invitations) != 0 {
			t.Errorf("without mail an invitation was queued: %+v", invitations)
		}
		if !answered || out["owner_delivery"] != "LINK" {
			t.Errorf("without mail the answer is %v", out)
		}
	}
}

// sequentialIDs answers distinct, valid identifiers, because provisioning mints a dozen rows in
// one call and a fake answering one value would make them indistinguishable.
type sequentialIDs struct{ count int }

func (i *sequentialIDs) NewID() shared.ID {
	i.count++
	suffix := []byte{'0', '0'}
	suffix[0] = "0123456789ab"[i.count/10%12]
	suffix[1] = "0123456789ab"[i.count%10]
	return shared.ID("018f2a1b-9999-7000-8000-0000000000" + string(suffix))
}

func provisionCommand() ProvisionTenantCommand {
	return ProvisionTenantCommand{
		Slug: "acme", DisplayName: "Acme GmbH", DefaultLocale: "de",
		DefaultTimeZone: "Europe/Berlin", OwnerEmail: "eva@acme.example",
	}
}

// UC-INS-07 check 5: the creation is in the instance journal and in the new workspace's own trail.
func TestProvisioningCreatesTheWholeSection5Table(t *testing.T) {
	f := newProvisionFixture()

	provisioned, err := f.handler.Execute(t.Context(), operator(), provisionCommand())
	if err != nil {
		t.Fatalf("provisioning: %v", err)
	}

	tenant := provisioned.Tenant
	if tenant.Slug != "acme" || tenant.Status != domain.TenantActive || tenant.DefaultLocale != "de" {
		t.Errorf("tenant %+v", tenant)
	}
	if len(f.tenants.inserted) != 1 || f.tenants.inserted[0].ID != tenant.ID {
		t.Fatalf("tenant rows %+v", f.tenants.inserted)
	}

	// The transaction runs in the NEW tenant's own scope - the first write is already bounded.
	if len(f.work.scopes) != 1 || f.work.scopes[0].TenantID != tenant.ID {
		t.Errorf("scope %+v, want the new tenant's", f.work.scopes)
	}

	// The owner: invited, way in stored, shown once, OWNER at the tenant scope.
	if len(f.accounts.inserted) != 1 || f.accounts.inserted[0].Status != domain.AccountInvited {
		t.Fatalf("owner %+v", f.accounts.inserted)
	}
	owner := f.accounts.inserted[0]
	if f.redemption.accountID != owner.ID || !f.redemption.expiresAt.After(now) {
		t.Errorf("redemption stored for %v until %v", f.redemption.accountID, f.redemption.expiresAt)
	}
	if provisioned.OwnerRedemption.Reveal() == "" {
		t.Error("no redemption token answered")
	}
	if len(f.grants.grants) != 1 || f.grants.grants[0].Role != domain.RoleOwner ||
		f.grants.grants[0].Scope != domain.TenantScope() || f.grants.grants[0].AccountID != owner.ID {
		t.Errorf("grant %+v", f.grants.grants)
	}

	// The structure: a hub, a collection inside it, four labels - and no column, because the default
	// structure opens the collection on its list (UC-WRK-31 check 1).
	if len(f.containers.inserted) != 2 {
		t.Fatalf("%d containers", len(f.containers.inserted))
	}
	hub, collection := f.containers.inserted[0], f.containers.inserted[1]
	if hub.Type != work.ContainerHub || collection.Type != work.ContainerCollection ||
		collection.ParentID != hub.ID {
		t.Errorf("structure %+v / %+v", hub, collection)
	}
	if provisioned.DefaultHubID != hub.ID || provisioned.ExampleCollectionID != collection.ID {
		t.Errorf("answered ids %v %v", provisioned.DefaultHubID, provisioned.ExampleCollectionID)
	}
	if hub.CreatedBy != owner.ID {
		t.Errorf("the hub's creator is %v, want the owner", hub.CreatedBy)
	}
	if len(f.buckets.inserted) != 0 {
		t.Errorf("columns %+v, want none under the default structure", f.buckets.inserted)
	}
	if len(f.structure.asked) != 1 || f.structure.asked[0].ID != collection.ID {
		t.Errorf("the structure was asked for %+v, want the example collection", f.structure.asked)
	}
	if len(f.labels.inserted) != 4 {
		t.Errorf("%d labels", len(f.labels.inserted))
	}

	// Every seeded row announced itself: an event and a change entry each, so a synchronising
	// client's first pull sees the same workspace the API answers.
	// The note tells its change and no event, as any written note does.
	if len(f.events.appended) != 6 || len(f.changes.recorded) != 7 {
		t.Errorf("%d events, %d changes, want 6 and 7", len(f.events.appended), len(f.changes.recorded))
	}

	// The evidence: the new tenant's own trail, the note's entry beside the provisioning's, and the
	// instance journal.
	if len(f.audit.entries) != 2 || f.audit.entries[1].Action != TenantProvisionedAction ||
		f.audit.entries[1].TenantID != tenant.ID {
		t.Errorf("audit %+v", f.audit.entries)
	}
	if len(f.journal.entries) != 1 || f.journal.entries[0].Action != journalProvisioned ||
		f.journal.entries[0].TenantSlug != "acme" || f.journal.entries[0].ActorLabel != "Root Operator" {
		t.Errorf("journal %+v", f.journal.entries)
	}
}

// UC-WRK-50 check 1: a new workspace holds one note in its hub, written in the workspace's language
// by its owner, with its first version, its change entry and its trail entry, as any written note.
func TestTheNewWorkspaceHoldsOneNote(t *testing.T) {
	f := newProvisionFixture()

	provisioned, err := f.handler.Execute(t.Context(), operator(), provisionCommand())
	if err != nil {
		t.Fatalf("provisioning: %v", err)
	}

	if len(f.notes.pages) != 1 {
		t.Fatalf("%d notes, want one", len(f.notes.pages))
	}
	note := f.notes.pages[0]
	owner := f.accounts.inserted[0]
	if note.HubID != provisioned.DefaultHubID || !note.ParentID.IsZero() || note.TenantID != provisioned.Tenant.ID {
		t.Errorf("the note stands in hub %v under %v, want the seeded hub at its top", note.HubID, note.ParentID)
	}
	if note.Title != "rendered app.notes.seed_title" || note.Body != "rendered app.notes.seed_body" {
		t.Errorf("the note reads %q / %q, want the rendered seed", note.Title, note.Body)
	}
	if note.CreatedBy != owner.ID || note.Version != 1 || note.OrderKey == "" {
		t.Errorf("the note %+v, want the owner's first version with a place", note)
	}
	if len(f.notes.versions) != 1 || f.notes.versions[0].PageID != note.ID || f.notes.versions[0].Seq != 1 {
		t.Errorf("versions %+v, want the note's first", f.notes.versions)
	}
	var changed bool
	for _, change := range f.changes.recorded {
		if change.Entity == knowledge.DocumentKind && change.EntityID == note.ID && change.ContainerID == note.HubID {
			changed = true
		}
	}
	if !changed {
		t.Error("the note was not told to the hub's devices")
	}
	var trailed bool
	for _, entry := range f.audit.entries {
		if entry.Action == "page.created" && entry.TargetID == note.ID && entry.TenantID == provisioned.Tenant.ID {
			trailed = true
		}
	}
	if !trailed {
		t.Errorf("no page.created for the note in %+v", f.audit.entries)
	}
}

// UC-WRK-31 check 1, for the example collection: where the structure in force opens it on the
// board, it starts with the columns every board-first collection does - to do, in progress with
// its limit, done last and completing -, each announced; under the default structure it has none.
func TestTheExampleCollectionStartsWithColumnsOnlyWhereItsBoardOpensFirst(t *testing.T) {
	for _, tc := range []struct {
		name       string
		boardFirst bool
		columns    []string
	}{
		{"the default structure opens the list", false, nil},
		{"a structure opens the board", true, []string{"seed.bucket.todo", "seed.bucket.doing", "seed.bucket.done"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newProvisionFixture()
			f.structure.boardFirst = tc.boardFirst

			provisioned, err := f.handler.Execute(t.Context(), operator(), provisionCommand())
			if err != nil {
				t.Fatalf("provisioning: %v", err)
			}

			if len(f.buckets.inserted) != len(tc.columns) {
				t.Fatalf("%d columns, want %d: %+v", len(f.buckets.inserted), len(tc.columns), f.buckets.inserted)
			}
			previous := ""
			for i, column := range f.buckets.inserted {
				if column.CollectionID != provisioned.ExampleCollectionID {
					t.Errorf("column %d is in %v, want the example collection", i, column.CollectionID)
				}
				if column.Name != "rendered "+tc.columns[i] {
					t.Errorf("column %d is named %q, want %s rendered", i, column.Name, tc.columns[i])
				}
				if column.IsDoneBucket != (i == len(tc.columns)-1) {
					t.Errorf("column %d done %v, want only the last", i, column.IsDoneBucket)
				}
				if column.OrderKey <= previous {
					t.Errorf("column %d ranks %q after %q", i, column.OrderKey, previous)
				}
				previous = column.OrderKey
			}
			if tc.boardFirst && (f.buckets.inserted[1].WipLimit == nil || *f.buckets.inserted[1].WipLimit != work.StartingWipLimit) {
				t.Errorf("the work in progress is limited to %v, want %d", f.buckets.inserted[1].WipLimit, work.StartingWipLimit)
			}
			if want := 6 + len(tc.columns); len(f.events.appended) != want || len(f.changes.recorded) != want+1 {
				t.Errorf("%d events, %d changes, want %d and one more for the note", len(f.events.appended), len(f.changes.recorded), want)
			}
		})
	}
}

func TestTheSeededNamesSpeakTheWorkspacesLocale(t *testing.T) {
	f := newProvisionFixture()
	// Opened on the board, so the columns' names are rendered beside the hub's, the collection's,
	// the labels' and the note's title and body.
	f.structure.boardFirst = true

	if _, err := f.handler.Execute(t.Context(), operator(), provisionCommand()); err != nil {
		t.Fatalf("provisioning: %v", err)
	}

	if len(f.renderer.asked) != 11 {
		t.Fatalf("%d names rendered, want 11: %v", len(f.renderer.asked), f.renderer.asked)
	}
	for _, ask := range f.renderer.asked {
		if ask[:3] != "de:" {
			t.Errorf("a name was rendered as %q, want the workspace's locale", ask)
		}
	}
	if f.containers.inserted[0].Name != "rendered seed.hub.name" {
		t.Errorf("hub name %q", f.containers.inserted[0].Name)
	}
}

// What provisioning stores is in normal form C (i18n-l10n.md §5): the workspace's name
// and the owner's as the operator typed them, and the seeded structure as the catalogue rendered
// it - a translator's file is as free to carry combining marks as a keyboard is.
func TestProvisioningStoresEveryNameInNormalFormC(t *testing.T) {
	f := newProvisionFixture()
	f.renderer.decomposed = true
	cmd := provisionCommand()
	cmd.DisplayName, cmd.OwnerDisplayName = "Mu\u0308ller GmbH", "Eva Mu\u0308ller"

	if _, err := f.handler.Execute(t.Context(), operator(), cmd); err != nil {
		t.Fatalf("provisioning: %v", err)
	}
	if got := f.tenants.inserted[0].DisplayName; got != "M\u00fcller GmbH" {
		t.Errorf("the workspace is %q, want the composed form", got)
	}
	if got := f.accounts.inserted[0].DisplayName; got != "Eva M\u00fcller" {
		t.Errorf("the owner is %q, want the composed form", got)
	}
	if got := f.containers.inserted[0].Name; got != "\u00dcbersicht seed.hub.name" {
		t.Errorf("the hub is %q, want the rendered name composed", got)
	}
}

func TestProvisioningOnlyExistsInMultiMode(t *testing.T) {
	f := newProvisionFixture()
	f.handler.Tenancy = env.TenancySingle

	_, err := f.handler.Execute(t.Context(), operator(), provisionCommand())

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) || domainErr.DetailCode != "admin.multi_mode_required" {
		t.Errorf("answer %v, want admin.multi_mode_required", err)
	}
	if len(f.tenants.inserted) != 0 {
		t.Error("a tenant landed in single mode")
	}
}

func TestProvisioningDemandsTheAdminScope(t *testing.T) {
	f := newProvisionFixture()
	actor := operator()
	actor.Scopes = []string{"items:write"}

	_, err := f.handler.Execute(t.Context(), actor, provisionCommand())

	if !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("answer %v, want forbidden", err)
	}
}

func TestProvisioningRefusesABadSlugBeforeAnyWrite(t *testing.T) {
	f := newProvisionFixture()
	cmd := provisionCommand()
	cmd.Slug = "Bad Slug!"

	_, err := f.handler.Execute(t.Context(), operator(), cmd)

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) || domainErr.DetailCode != "admin.slug_invalid" {
		t.Errorf("answer %v, want admin.slug_invalid", err)
	}
	if len(f.work.scopes) != 0 {
		t.Error("a transaction opened for an invalid request")
	}
}

func TestTheOwnersNameDefaultsToTheAddress(t *testing.T) {
	f := newProvisionFixture()
	cmd := provisionCommand()
	cmd.OwnerDisplayName = ""

	if _, err := f.handler.Execute(t.Context(), operator(), cmd); err != nil {
		t.Fatalf("provisioning: %v", err)
	}
	if f.accounts.inserted[0].DisplayName != "eva@acme.example" {
		t.Errorf("owner name %q", f.accounts.inserted[0].DisplayName)
	}
}

// The one host the new workspace answers at: the slug under the installation's own domain,
// canonical and verified by construction, in the same transaction as everything else provisioning
// writes.
func TestAProvisionedWorkspaceGetsItsCanonicalHost(t *testing.T) {
	f := newProvisionFixture()

	if _, err := f.handler.Execute(t.Context(), operator(), provisionCommand()); err != nil {
		t.Fatalf("provisioning: %v", err)
	}

	if len(f.hosts.rows) != 1 {
		t.Fatalf("%d hosts were written, want the canonical one", len(f.hosts.rows))
	}
	host := f.hosts.rows[0]
	if host.Host != "acme.hubtask.example" {
		t.Errorf("the host is %q, want the slug under the installation's domain", host.Host)
	}
	if !host.Canonical || host.State != domain.HostActive {
		t.Errorf("the host is %+v, want an active canonical one", host)
	}
	if host.Verification == "" {
		t.Error("the host carries no mark, so promoting a custom one later would need a backfill")
	}
}

// A build wired without the store provisions exactly as it did before migration 0104: nothing
// resolves a request through the table, so a missing row costs nobody anything.
func TestProvisioningWithoutTheHostStoreStillWorks(t *testing.T) {
	f := newProvisionFixture()
	f.handler.Hosts = nil

	if _, err := f.handler.Execute(t.Context(), operator(), provisionCommand()); err != nil {
		t.Fatalf("provisioning without the host store: %v", err)
	}
}

// The first start's setup seeds a single-mode workspace through the same method, on an installation
// whose own host is often `localhost` - which no workspace host may be. Single mode resolves the
// one workspace without the table, so it writes no host at all, whatever the installation's host.
func TestASingleModeWorkspaceIsSeededWithoutAHost(t *testing.T) {
	f := newProvisionFixture()
	f.handler.Tenancy = env.TenancySingle
	f.handler.InstallationHost = "localhost"

	tenant, err := domain.NewTenant(domain.NewTenantInput{
		ID: "01936f2a-7c1e-7000-8000-0000000051a1", Slug: "family", DisplayName: "Family",
		Now: fixed, Text: text.Composing{},
	})
	if err != nil {
		t.Fatalf("a tenant: %v", err)
	}
	owner, err := domain.Invite("01936f2a-7c1e-7000-8000-0000000051a2", tenant.ID, "eva@family.example", "Eva", nil, text.Composing{})
	if err != nil {
		t.Fatalf("an owner: %v", err)
	}
	if _, _, err := f.handler.SeedWorkspace(t.Context(), operator(), tenant, owner, "", fixed); err != nil {
		t.Fatalf("seeding a single-mode workspace: %v", err)
	}
	if len(f.hosts.rows) != 0 {
		t.Errorf("%d hosts were written in single mode, want none", len(f.hosts.rows))
	}
}
