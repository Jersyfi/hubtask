// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package sync

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/sync"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	workservice "github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

var (
	tenant   = shared.ID("01936f2a-7c1e-7000-8000-0000000000a1")
	account  = shared.ID("01936f2a-7c1e-7000-8000-0000000000a2")
	readable = shared.ID("01936f2a-7c1e-7000-8000-0000000000b1")
	hidden   = shared.ID("01936f2a-7c1e-7000-8000-0000000000b2")
	now      = time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)
	window   = 90 * 24 * time.Hour
)

// changeStore is the log, in memory, keyed the way the walk pages it.
type changeStore struct {
	entries []repository.Recorded
	err     error
	// reads counts the walks, so a test can say how often the log was touched.
	reads int
}

func (s *changeStore) After(_ context.Context, after int64, batch int) ([]repository.Recorded, error) {
	s.reads++
	if s.err != nil {
		return nil, s.err
	}
	var out []repository.Recorded
	for _, entry := range s.entries {
		if entry.Seq > after {
			out = append(out, entry)
		}
		if len(out) == batch {
			break
		}
	}
	return out, nil
}

func (s *changeStore) Latest(context.Context) (int64, error) {
	if s.err != nil {
		return 0, s.err
	}
	if len(s.entries) == 0 {
		return 0, nil
	}
	return s.entries[len(s.entries)-1].Seq, nil
}

// containerStore answers what a container is, and counts how often it was asked.
type containerStore struct {
	lookups int
	missing map[shared.ID]bool
	// parents names the hub above a collection, for the scope filter; a container not in it is a
	// collection with no parent, which is all the stream's own tests need.
	parents map[shared.ID]shared.ID
}

func (s *containerStore) Find(_ context.Context, id shared.ID) (work.Container, error) {
	s.lookups++
	if s.missing[id] {
		return work.Container{}, shared.ErrNotFound
	}
	kind := work.ContainerCollection
	parent, hasParent := s.parents[id]
	if !hasParent {
		for _, above := range s.parents {
			if above == id {
				kind = work.ContainerHub
			}
		}
	}
	return work.Container{ID: id, TenantID: tenant, Type: kind, ParentID: parent}, nil
}

// authorizer permits the containers it was told to permit, and the workspace when told to, and
// counts the questions.
type authorizer struct {
	allowed   map[shared.ID]bool
	workspace bool
	// costs answers MANAGE_COSTS by the path's last scope, the workspace under the empty one.
	costs map[shared.ID]bool
	// members answers MANAGE_MEMBERS at the workspace: administering agents.
	members bool
	// requester makes the member question (access.Request.AnyMember) answer no.
	requester bool
	questions int
	err       error
}

func (a *authorizer) Permits(
	_ context.Context, _ appshared.ActorContext, request access.Request,
) (bool, error) {
	a.questions++
	if a.err != nil {
		return false, a.err
	}
	if request.AnyMember {
		return !a.requester, nil
	}
	// The container is the last scope of the path, which is what ContainerScopes builds; a path
	// that ends at the tenant is the workspace-wide question.
	last := request.Path[len(request.Path)-1]
	if request.Permission == service.PermissionManageMembers {
		return a.members, nil
	}
	if request.Permission == service.PermissionManageCosts {
		if last.Type == identity.ScopeTenant {
			return a.costs[""], nil
		}
		return a.costs[last.ID], nil
	}
	if last.Type == identity.ScopeTenant {
		return a.workspace, nil
	}
	return a.allowed[last.ID], nil
}

// epochs is the workspace's synchronisation epoch, and how often it was advanced.
type epochs struct {
	current  int64
	advanced int
}

func (e *epochs) Current(context.Context) (int64, error) { return e.current, nil }

func (e *epochs) Advance(context.Context) (int64, error) {
	e.current++
	e.advanced++
	return e.current, nil
}

// cursors is the codec, without the cryptography: the application never looks inside the string,
// so a test does not have to either.
type cursors struct{ err error }

func (c cursors) Encode(position Position) string {
	cursor := strconv.FormatInt(position.Seq, 10) + "@" +
		strconv.FormatInt(position.IssuedAt.Unix(), 10) + "@" +
		strconv.FormatInt(position.Epoch, 10)
	if position.Walking() || position.Skipped != "" {
		cursor += "@" + position.Kind + "@" + position.After
	}
	if position.Skipped != "" || position.Retry != "" {
		cursor += "@" + position.Skipped + "@" + position.Retry
	}
	return cursor
}

func (c cursors) Decode(cursor string) (Position, error) {
	if c.err != nil {
		return Position{}, c.err
	}
	fields := strings.Split(cursor, "@")
	if len(fields) != 3 && len(fields) != 5 && len(fields) != 7 {
		return Position{}, shared.ErrValidation.WithDetail("sync.cursor_invalid")
	}
	seq, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return Position{}, shared.ErrValidation.WithDetail("sync.cursor_invalid")
	}
	issued, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return Position{}, shared.ErrValidation.WithDetail("sync.cursor_invalid")
	}
	epoch, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return Position{}, shared.ErrValidation.WithDetail("sync.cursor_invalid")
	}
	position := Position{Seq: seq, IssuedAt: time.Unix(issued, 0).UTC(), Epoch: epoch}
	if len(fields) >= 5 {
		position.Kind, position.After = fields[3], fields[4]
	}
	if len(fields) == 7 {
		position.Skipped, position.Retry = fields[5], fields[6]
	}
	return position, nil
}

type unitOfWork struct{ scopes []persistence.Scope }

func (u *unitOfWork) Within(
	ctx context.Context, scope persistence.Scope, fn func(context.Context) error,
) error {
	u.scopes = append(u.scopes, scope)
	return fn(ctx)
}

func (u *unitOfWork) WithinReadOnly(
	ctx context.Context, scope persistence.Scope, fn func(context.Context) error,
) error {
	return u.Within(ctx, scope, fn)
}

func actor() appshared.ActorContext {
	return appshared.ActorContext{
		TenantID: tenant, AccountID: account, AccountName: "Anna", Kind: shared.ActorUser,
		Scopes: []string{"items:read"},
	}
}

func entry(seq int64, container shared.ID) repository.Recorded {
	return repository.Recorded{
		Change: repository.Change{
			TenantID: tenant, Entity: "work_item",
			EntityID:    shared.MustParseID("01936f2a-7c1e-7000-8e00-" + pad(seq)),
			Op:          repository.Upsert,
			ContainerID: container,
		},
		Seq: seq, OccurredAt: now,
	}
}

func pad(seq int64) string {
	text := strconv.FormatInt(seq, 16)
	return strings.Repeat("0", 12-len(text)) + text
}

type fixture struct {
	stream     StreamChanges
	changes    *changeStore
	containers *containerStore
	auth       *authorizer
	work       *unitOfWork
	epochs     *epochs
}

func streaming(t *testing.T, entries ...repository.Recorded) fixture {
	t.Helper()

	changes := &changeStore{entries: entries}
	containers := &containerStore{missing: map[shared.ID]bool{}, parents: map[shared.ID]shared.ID{}}
	auth := &authorizer{allowed: map[shared.ID]bool{readable: true}}
	work := &unitOfWork{}
	epoch := &epochs{}

	return fixture{
		stream: StreamChanges{
			Changes: changes, Containers: containers, Authorizer: auth, UnitOfWork: work,
			Cursors: cursors{}, Epochs: epoch, Clock: clock.Fixed(now), Window: window, Batch: 3,
		},
		changes: changes, containers: containers, auth: auth, work: work, epochs: epoch,
	}
}

// A client with no cursor starts from now. The stream is an accelerator, not a history: what
// happened before the connection is a pull's business (ADR-0021).
func TestAClientWithNoCursorStartsFromNow(t *testing.T) {
	f := streaming(t, entry(1, readable), entry(2, readable))

	from, err := f.stream.Resume(t.Context(), actor(), "")
	if err != nil {
		t.Fatalf("resuming: %v", err)
	}
	if from.Seq != 2 {
		t.Errorf("started at %d, want the head of the log", from.Seq)
	}

	batch, err := f.stream.Next(t.Context(), actor(), from)
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(batch.Records) != 0 {
		t.Errorf("a fresh client was sent %d records of history", len(batch.Records))
	}
}

func TestACursorResumesWhereTheStreamStopped(t *testing.T) {
	f := streaming(t, entry(1, readable), entry(2, readable), entry(3, readable))

	first, err := f.stream.Next(t.Context(), actor(), Position{Seq: 0, IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(first.Records) != 3 {
		t.Fatalf("%d records, want three", len(first.Records))
	}

	// Resuming from the cursor of the second record replays the third and nothing else: no gap,
	// no duplicate.
	resumed, err := f.stream.Resume(t.Context(), actor(),
		f.stream.Encode(first.Records[1].Cursor))
	if err != nil {
		t.Fatalf("resuming: %v", err)
	}
	rest, err := f.stream.Next(t.Context(), actor(), resumed)
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(rest.Records) != 1 || rest.Records[0].Seq != 3 {
		t.Errorf("resumed with %d records, want only the third", len(rest.Records))
	}
}

// The acceptance criterion: never a record for a container the caller may not read, and the
// judgement is made here rather than by trusting the subscription.
func TestARecordForAContainerTheCallerMayNotReadIsWithheld(t *testing.T) {
	f := streaming(t, entry(1, readable), entry(2, hidden), entry(3, readable))

	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}

	if len(batch.Records) != 2 {
		t.Fatalf("%d records, want the two in the readable container", len(batch.Records))
	}
	for _, record := range batch.Records {
		if record.ContainerID == hidden {
			t.Errorf("a record for a container the caller may not read was sent: %+v", record)
		}
	}

	// The cursor still advances past the withheld record. One that stalled on a container
	// somebody lost access to would re-read it on every round forever.
	if batch.Cursor.Seq != 3 {
		t.Errorf("the cursor stands at %d, want past everything that was read", batch.Cursor.Seq)
	}
}

// A change naming no container is workspace-wide - a template defined at the workspace -
// and is read at the tenant scope, once for the batch.
func TestAWorkspaceWideRecordIsReadAtTheTenantScope(t *testing.T) {
	first, second := entry(1, ""), entry(2, "")
	first.Entity, second.Entity = "template", "template"
	f := streaming(t, first, second)
	f.auth.workspace = true

	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(batch.Records) != 2 {
		t.Errorf("the workspace-wide records were not sent: %+v", batch.Records)
	}
	if f.auth.questions != 1 {
		t.Errorf("the workspace was put to the authorizer %d times, want once for the batch", f.auth.questions)
	}

	f.auth.workspace = false
	batch, err = f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading again: %v", err)
	}
	if len(batch.Records) != 0 {
		t.Errorf("a workspace-wide record was sent to somebody who may not read the workspace: %+v", batch.Records)
	}
}

// An entry type is the workspace's vocabulary: its record reaches a member whose roles are all on
// hubs, who may not read the workspace itself, as ListEntryTypes answers them.
func TestAnEntryTypeRecordReachesAMemberWithoutTheWorkspace(t *testing.T) {
	first := entry(1, "")
	first.Entity = entityEntryType
	f := streaming(t, first)
	f.auth.workspace = false

	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(batch.Records) != 1 {
		t.Errorf("the entry type's record was withheld: %+v", batch.Records)
	}
}

// The workspace's vocabulary, its kinds of work, its time policy and its shared calendar reach any
// member's device and no requester's: what ListEntryTypes, ListWorkflows, ListLinkTypes,
// ListCustomFields, ListWorkTypes, ReadTimePolicy and ListAbsences refuse a requester, the copy
// does not carry either (UC-SVC-05).
func TestTheWorkspacesVocabularyReachesNoRequestersDevice(t *testing.T) {
	for _, kind := range []string{entityEntryType, entityLinkType, entityWorkflow, entityWorkflowScheme,
		entityCustomField, entityWorkTypes, entityTimePolicy, entityAbsence} {
		change := entry(1, "")
		change.Entity = kind
		f := streaming(t, change)
		f.auth.requester = true

		batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
		if err != nil || len(batch.Records) != 0 {
			t.Errorf("%s: a requester's device was sent %d records (%v)", kind, len(batch.Records), err)
		}
		f.auth.requester = false
		batch, err = f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
		if err != nil || len(batch.Records) != 1 {
			t.Errorf("%s: a member's device was sent %d records (%v)", kind, len(batch.Records), err)
		}
	}
}

// A change naming no container of a kind the reader cannot place is one whose visibility nothing
// here can decide, and the safe answer is the one that does not leak it.
func TestARecordOfAnUnknownKindWithNoContainerIsWithheld(t *testing.T) {
	f := streaming(t, entry(1, ""))
	f.auth.workspace = true

	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(batch.Records) != 0 {
		t.Errorf("a record with no container was sent: %+v", batch.Records)
	}
	if f.auth.questions != 0 {
		t.Error("a record nobody can place was put to the authorizer")
	}

	// The workspace's answer, once given for the batch, does not carry over to a kind the
	// reader cannot place.
	template := entry(1, "")
	template.Entity = "template"
	f = streaming(t, template, entry(2, ""))
	f.auth.workspace = true
	batch, err = f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(batch.Records) != 1 || batch.Records[0].Seq != 1 {
		t.Errorf("sent %+v, want the template alone", batch.Records)
	}
}

// A container that has been purged takes its records with it: a client cannot be told about a
// change in something it can no longer be shown.
func TestRecordsOfAContainerThatIsGoneAreWithheld(t *testing.T) {
	f := streaming(t, entry(1, readable))
	f.containers.missing[readable] = true

	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(batch.Records) != 0 {
		t.Errorf("a record of a container that is gone was sent: %+v", batch.Records)
	}
}

// One decision per container rather than one per record. Every record is still judged; what is
// remembered is the answer to the question it asks.
func TestTheSameContainerIsJudgedOncePerBatch(t *testing.T) {
	f := streaming(t, entry(1, readable), entry(2, readable), entry(3, readable))

	if _, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now}); err != nil {
		t.Fatalf("reading: %v", err)
	}

	if f.auth.questions != 1 {
		t.Errorf("%d authorisation questions for one container, want 1", f.auth.questions)
	}
	if f.containers.lookups != 1 {
		t.Errorf("%d container lookups for one container, want 1", f.containers.lookups)
	}
}

// A blip in the authorisation path is not a refusal. Reporting it as "may not see" would silently
// shorten the stream on a database hiccup, which is a loss nothing would report.
func TestAnUnansweredAuthorisationQuestionIsNotARefusal(t *testing.T) {
	f := streaming(t, entry(1, readable))
	f.auth.err = shared.ErrUnavailable.WithDetail("postgres.query_failed")

	if _, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now}); err == nil {
		t.Fatal("a failure to answer was treated as a refusal")
	}
}

// A cursor from an older epoch is refused the way a cursor past the window is
// (backup-restore.md §12 B-5): a restore wrote rows that are in no change log entry, and the
// walk is what hands them to the device. Every position minted - at the head, past a batch, at
// the end of a walk - carries the current epoch.
func TestACursorFromAnOlderEpochIsRefusedAndEveryPositionCarriesTheCurrentOne(t *testing.T) {
	f := streaming(t, entry(1, readable))
	f.epochs.current = 4

	from, err := f.stream.Resume(t.Context(), actor(), "")
	if err != nil {
		t.Fatalf("resuming: %v", err)
	}
	if from.Epoch != 4 {
		t.Errorf("the head was minted under epoch %d, want the workspace's", from.Epoch)
	}
	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now, Epoch: 4})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if batch.Cursor.Epoch != 4 || batch.Records[0].Cursor.Epoch != 4 {
		t.Errorf("a batch minted %d and %d, want the epoch it was resumed under", batch.Cursor.Epoch, batch.Records[0].Cursor.Epoch)
	}
	if _, err := f.stream.Resume(t.Context(), actor(), f.stream.Encode(batch.Cursor)); err != nil {
		t.Errorf("a cursor of the current epoch was refused: %v", err)
	}

	// The restore succeeds: the cursor is from an older epoch now.
	if _, err := f.epochs.Advance(t.Context()); err != nil {
		t.Fatalf("advancing: %v", err)
	}
	_, err = f.stream.Resume(t.Context(), actor(), f.stream.Encode(batch.Cursor))
	if !errors.Is(err, shared.ErrGone) || shared.AsError(err).DetailCode != "sync.cursor_too_old" {
		t.Errorf("a cursor from an older epoch was answered %v, want cursor_too_old", err)
	}
	pull := PullChanges{Stream: f.stream}
	_, err = pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device, Cursor: f.stream.Encode(batch.Cursor), Limit: 10})
	if !errors.Is(err, shared.ErrGone) || shared.AsError(err).DetailCode != "sync.cursor_too_old" {
		t.Errorf("the pull answered a cursor from an older epoch %v, want cursor_too_old", err)
	}
}

// The only safe answer to a cursor older than the offline window: the log no longer holds
// everything that happened, and a delta across the gap would silently omit what was pruned
// (offline-sync.md §7).
func TestACursorOlderThanTheOfflineWindowIsRefused(t *testing.T) {
	f := streaming(t)

	stale := f.stream.Encode(Position{Seq: 7, IssuedAt: now.Add(-window - time.Hour)})
	_, err := f.stream.Resume(t.Context(), actor(), stale)
	if err == nil {
		t.Fatal("a cursor older than the window was accepted")
	}
	if !errors.Is(err, shared.ErrGone) {
		t.Errorf("a stale cursor reported %v, want gone", err)
	}
	if got := shared.AsError(err).DetailCode; got != "sync.cursor_too_old" {
		t.Errorf("detail %q", got)
	}
	if params := shared.AsError(err).Params; params["window_days"] != "90" {
		t.Errorf("the refusal does not say how far back the log reaches: %v", params)
	}

	// And one inside the window is fine, so the boundary is the subject rather than the refusal.
	fresh := f.stream.Encode(Position{Seq: 7, IssuedAt: now.Add(-window + time.Hour)})
	if _, err := f.stream.Resume(t.Context(), actor(), fresh); err != nil {
		t.Errorf("a cursor inside the window was refused: %v", err)
	}
}

func TestACursorThisInstallationDidNotMintIsRefused(t *testing.T) {
	f := streaming(t)
	f.stream.Cursors = cursors{err: shared.ErrValidation.WithDetail("sync.cursor_invalid")}

	if _, err := f.stream.Resume(t.Context(), actor(), "forged"); err == nil {
		t.Fatal("a forged cursor was accepted")
	} else if got := shared.AsError(err).DetailCode; got != "sync.cursor_invalid" {
		t.Errorf("detail %q", got)
	}
}

// A full batch means the log has more: the caller comes straight back rather than waiting to be
// woken.
func TestAFullBatchSaysThereIsMore(t *testing.T) {
	f := streaming(t, entry(1, readable), entry(2, readable), entry(3, readable),
		entry(4, readable))

	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if !batch.More {
		t.Error("a full batch did not say there was more")
	}

	rest, err := f.stream.Next(t.Context(), actor(), batch.Cursor)
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if rest.More {
		t.Error("a short batch said there was more")
	}
}

// Every read is bound to the tenant the actor belongs to (ADR-0010, rule 3).
func TestEveryReadIsBoundToTheActorsTenant(t *testing.T) {
	f := streaming(t, entry(1, readable))

	if _, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now}); err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(f.work.scopes) == 0 {
		t.Fatal("the read ran outside a unit of work")
	}
	for _, scope := range f.work.scopes {
		if scope.TenantID != tenant {
			t.Errorf("a transaction was opened for %q", scope.TenantID)
		}
	}
}

// The token's own bound, checked once where the connection is accepted rather than per record
// (ADR-0005 makes the scope the second, independent limit beside the role). A token without it is
// refused rather than handed an empty stream it would watch forever.
func TestATokenWithoutTheReadScopeGetsNoStream(t *testing.T) {
	f := streaming(t, entry(1, readable))

	without := actor()
	without.Scopes = []string{"items:write"}

	if _, err := f.stream.Resume(t.Context(), without, ""); err == nil {
		t.Fatal("a token without the read scope opened a stream")
	}
}

// Nothing is recorded for a record that was withheld. The trail records what somebody tried to do;
// a stream filtering a feed is nobody trying anything, and an entry per withheld record would bury
// the refusals that matter (audit.md §4).
func TestWithholdingARecordWritesNoAuditEntry(t *testing.T) {
	f := streaming(t, entry(1, hidden), entry(2, hidden), entry(3, hidden))

	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(batch.Records) != 0 {
		t.Fatalf("%d records survived the filter", len(batch.Records))
	}

	// The authorizer this package is given has no way to write an entry at all: the interface it
	// depends on is Permits, which returns an answer rather than performing a refusal. That is the
	// property, and it is checked by the type rather than by counting entries.
	var _ interface {
		Permits(context.Context, appshared.ActorContext, access.Request) (bool, error)
	} = f.stream.Authorizer
}

// An ACCESS_REVOKED record is addressed to a person and is the one record permission does not
// filter: it reaches the account it names although that account may no longer read the
// container - which is the point - and reaches nobody else, however well they may read it.
func TestARevocationReachesTheAccountItNamesAndNobodyElse(t *testing.T) {
	stranger := shared.ID("01936f2a-7c1e-7000-8000-0000000000a9")
	mine, theirs := entry(1, hidden), entry(2, readable)
	mine.Op, mine.ActorID = repository.AccessRevoked, account
	theirs.Op, theirs.ActorID = repository.AccessRevoked, stranger
	f := streaming(t, mine, theirs)

	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	if len(batch.Records) != 1 || batch.Records[0].Seq != 1 {
		t.Errorf("sent %+v, want the revocation addressed to the caller alone", batch.Records)
	}
	if f.auth.questions != 0 {
		t.Error("a revocation was put to the authorizer, which would withhold the one record it exists to deliver")
	}
}

// UC-WRK-48 check 2 (server half), T-36 over the stream: a record setting a parent in another
// place carries its id only to a device that may read the parent's collection; any other gets
// `part_of: {available: false}`. An event's snapshot naming the id without its collection loses it,
// a clearing passes, and the routing key never reaches a device.
func TestAParentInAnotherPlaceTravelsOnlyToItsReaders(t *testing.T) {
	reads := shared.MustParseID("0192f000-0000-7000-8000-000000000901")
	unreadable := shared.MustParseID("0192f000-0000-7000-8000-000000000902")
	parent := "0192f000-0000-7000-8000-000000000903"
	resolved := map[shared.ID]visibility{reads: {allowed: true}, unreadable: {allowed: false}}
	cases := []struct {
		name    string
		payload map[string]any
		want    map[string]any
	}{
		{"a reader of the parent", map[string]any{"part_of_id": parent, workservice.PartOfCollectionKey: reads.String()},
			map[string]any{"part_of_id": parent}},
		{"a reader without it", map[string]any{"part_of_id": parent, workservice.PartOfCollectionKey: unreadable.String()},
			map[string]any{"part_of": map[string]any{"available": false}}},
		{"a snapshot without the collection", map[string]any{"part_of_id": parent, "title": "x"},
			map[string]any{"title": "x"}},
		{"a clearing", map[string]any{"part_of_id": nil}, map[string]any{"part_of_id": nil}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := StreamChanges{}.partOfNarrowed(context.Background(), appshared.ActorContext{}, c.payload, resolved, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("sent %v, want %v", got, c.want)
			}
		})
	}
}

// parentsAt answers where each parent in another place stands now.
type parentsAt map[shared.ID]shared.ID

func (p parentsAt) PartOfCollections(_ context.Context, ids []shared.ID) (map[shared.ID]shared.ID, error) {
	out := map[shared.ID]shared.ID{}
	for _, id := range ids {
		if collection, found := p[id]; found {
			out[id] = collection
		}
	}
	return out, nil
}

// Contract §16 after the parent moved: the record that set an entry's parent in another place
// names the parent's collection then, so the stream judges by where the parent stands now - a
// reader of the old collection who cannot read the new one is sent no id, and a parent no longer
// there sends none at all.
func TestAMovedParentInAnotherPlaceTravelsOnlyToItsNewReaders(t *testing.T) {
	parent := shared.MustParseID("0192f000-0000-7000-8000-000000000904")
	gone := shared.MustParseID("0192f000-0000-7000-8000-000000000905")
	set := entry(1, readable)
	set.Entity = entityItem
	set.Payload = map[string]any{"part_of_id": parent.String(), workservice.PartOfCollectionKey: readable.String()}
	purged := entry(2, readable)
	purged.Entity = entityItem
	purged.Payload = map[string]any{"part_of_id": gone.String(), workservice.PartOfCollectionKey: readable.String()}
	f := streaming(t, set, purged)
	f.stream.Parents = parentsAt{parent: hidden}

	batch, err := f.stream.Next(t.Context(), actor(), Position{IssuedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Records) != 2 {
		t.Fatalf("%d records", len(batch.Records))
	}
	if got := batch.Records[0].Payload; !reflect.DeepEqual(got, map[string]any{"part_of": map[string]any{"available": false}}) {
		t.Errorf("a parent moved out of reach was sent as %v", got)
	}
	if got := batch.Records[1].Payload; len(got) != 0 {
		t.Errorf("a parent no longer there was sent as %v", got)
	}
}
