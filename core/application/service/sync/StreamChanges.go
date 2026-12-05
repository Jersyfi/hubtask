// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package sync is the application half of the change stream: what a client is allowed to be told
// about, and where in the log it stands (ADR-0021).
//
// It is not a use case and is deliberately absent from the catalogue in domain-model.md §5, for the
// reason ReconcileMedia and RunRetention are absent: the catalogue is the list of things a person,
// an agent or a rule can *ask for*, and a stream is a connection being served rather than an action
// being performed. It has no MCP tool and no automation action, because "open a stream" is not
// something a rule could usefully do.
package sync

import (
	"context"
	"errors"
	"maps"
	"strconv"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/sync"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	timeservice "github.com/Jersyfi/hubtask/core/application/service/timekeeping"
	workservice "github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// streamScope is the token scope a stream needs. Reading, because that is what it does: every
// record it carries is a change the caller could have read through the API.
const streamScope = "items:read"

// Cursors turns a position in the change log into an opaque string and back.
//
// An interface here and a keyed HMAC in infrastructure/security, because the installation secret
// has no business above the adapters (security.md §8) - and the application never looks inside the
// string, which is what "opaque" means from this side.
type Cursors interface {
	Encode(position Position) string
	Decode(cursor string) (Position, error)
}

// Position is where a client stands in the log, and when it was told so. The moment is what decides
// whether the cursor is still usable; the sequence is what orders the walk (ADR-0021).
type Position struct {
	Seq      int64
	IssuedAt time.Time
	// Epoch is the workspace's synchronisation epoch the position was minted under
	// (backup-restore.md §12 B-5). A restore into the workspace advances the epoch, and a
	// cursor from an older one is refused as too old: the rows a restore wrote are in no change
	// log entry, so a delta past them would leave the device believing itself current.
	Epoch int64
	// Kind and After are where an initial synchronisation stands: the kind being walked
	// and the key of the last row handed out. Both empty is a delta position, the only kind the
	// stream resumes from.
	Kind  string
	After string
	// Skipped names the kinds, comma-separated, whose read failed during a walk: the walk went
	// on without them, and a pull from the delta position walks them again before the device is
	// current. Retry is the order of such a walk again - the skipped kinds -, set while Kind is
	// one of them (offline-sync.md §3.1). Strings rather than lists keep a position comparable.
	Skipped string
	Retry   string
}

// Walking reports whether the position is inside an initial synchronisation.
func (p Position) Walking() bool { return p.Kind != "" }

// Containers is the slice of the container repository this package reads: one lookup, to resolve
// the permission path of a change. Narrow rather than the whole port, for the reason every slice in
// this codebase is - a stream that held the container repository could create one.
type Containers interface {
	Find(ctx context.Context, id shared.ID) (work.Container, error)
}

// Authorizer answers whether the actor may read a container, without recording anything.
//
// Permits rather than Authorize, and the difference is audit.md §4's. The trail records what
// somebody tried to do and was refused; a stream deciding that ninety of a hundred records are not
// for this client is nobody trying anything, and an entry per withheld record would bury the
// refusals that matter under a feed nobody even read.
type Authorizer interface {
	Permits(ctx context.Context, actor appshared.ActorContext, request access.Request) (bool, error)
}

// Batch is one round of the stream: the records the caller may see, and where the walk now stands.
type Batch struct {
	// Records are the entries to send, oldest first. Empty is an ordinary answer - the log moved
	// and none of it concerned this caller.
	Records []Record
	// Cursor is where the walk stands *after* this batch, whether or not anything survived the
	// filter. Advancing past records the caller may not see is the point: a cursor that stalled on
	// a container somebody lost access to would re-read it forever.
	Cursor Position
	// More says the log had at least a full batch left. The caller comes straight back rather than
	// waiting to be woken.
	More bool
}

// Record is one change as a client receives it: the log entry, and the cursor that follows it.
type Record struct {
	repository.Recorded
	// Cursor is the position after this record. What the stream sends as the event's `id`, and what
	// a client sends back as `Last-Event-ID` - so a client that received half a batch resumes in
	// the middle of it rather than at its start.
	Cursor Position
}

// StreamChanges reads the change log on behalf of one connection.
//
// The authorisation is applied per record and at the moment the record is read, never by trusting
// what a subscription stated (ADR-0005, offline-sync.md §3.3). Permission lost
// while a connection is open therefore stops the records for that container without the client
// having to do anything, and without this package having to be told.
type StreamChanges struct {
	Changes    repository.Changes
	Containers Containers
	Authorizer Authorizer
	UnitOfWork persistence.UnitOfWork
	Cursors    Cursors
	// Epochs is the workspace's synchronisation epoch: every position is minted under the
	// current one, and a cursor from an older one is refused.
	Epochs repository.Epochs
	Clock  clock.Clock
	// Window is how far back a cursor may reach: the maximum offline window, which is also the
	// minimum tombstone period (offline-sync.md §7). Beyond it the log no longer holds everything
	// that happened, so a delta would be silently wrong.
	Window time.Duration
	// Fields takes from an entry's record the fields hidden from the reader (UC-ID-27 check 3).
	// Optional: a build without it narrows nothing.
	Fields workservice.FieldSight
	// Groups answers whether the reader is in the group a grant of a custom role names. Nil
	// withholds every group's grant, the answer that does not leak one.
	Groups GroupMembers
	// Modules answers the modules on at the workspace: a module that narrows the replica reaches
	// a device only while on (offline-sync.md §8). Nil narrows nothing.
	Modules ModulesOn
	// Batch is how many entries one round reads. A bound rather than a tuning knob: a round is a
	// read inside one transaction, and an unbounded one would hold it open across a backlog.
	Batch int
	// Parents answers where each parent in another place a page names stands now: a record
	// names the parent's collection when it was set, and the parent may have moved since. Nil
	// judges by the collection the record names.
	Parents PartOfReader
}

// PartOfReader reads the collection of each named parent in another place; one absent is not
// there any more.
type PartOfReader interface {
	PartOfCollections(ctx context.Context, parents []shared.ID) (map[shared.ID]shared.ID, error)
}

// ModulesOn answers the modules on at the workspace, or at a hub when one is named.
type ModulesOn interface {
	On(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) (module.Set, error)
}

// GroupMembers answers whether an account is a member of a group.
type GroupMembers interface {
	InGroup(ctx context.Context, accountID, groupID shared.ID) (bool, error)
}

// Resume decides where a connection starts.
//
// An empty cursor means "from now": a client with no position is starting fresh, and the stream is
// an accelerator rather than a history - what it missed before it connected is a pull's business.
func (s StreamChanges) Resume(
	ctx context.Context, actor appshared.ActorContext, cursor string,
) (Position, error) {
	// The token's own bound, checked once here rather than per record (ADR-0005 makes the scope
	// the second, independent limit beside the role). A connection is where the credential is
	// presented, so it is where the credential is judged - and a token without the scope is
	// refused rather than handed an empty stream it would watch forever.
	if err := actor.RequireScope(streamScope); err != nil {
		return Position{}, err
	}
	// A view as somebody is online only (UC-ID-29): no device keeps a copy of their work.
	if err := actor.RefuseACopy(); err != nil {
		return Position{}, err
	}

	if cursor == "" {
		return s.latest(ctx, actor)
	}

	position, err := s.decode(ctx, actor, cursor)
	if err != nil {
		return Position{}, err
	}
	if position.Walking() {
		// A cursor from the middle of an initial synchronisation names a kind and a key, not a
		// place in the log. The stream cannot resume it, and the pull that can is where it
		// belongs; refused as invalid rather than rounded to its log position, because a device
		// that streamed from it would believe itself complete with half its state missing.
		return Position{}, shared.ErrValidation.WithDetail("sync.cursor_invalid")
	}
	return position, nil
}

// decode reads a cursor back and judges its age and its epoch - the half of Resume the pull
// shares, which accepts a walk position where the stream does not.
func (s StreamChanges) decode(
	ctx context.Context, actor appshared.ActorContext, cursor string,
) (Position, error) {
	position, err := s.Cursors.Decode(cursor)
	if err != nil {
		return Position{}, err
	}
	if s.Clock.Now().Sub(position.IssuedAt) > s.Window {
		// The only safe answer. The log keeps the offline window and no longer; a delta across the
		// gap would silently omit whatever was pruned, and a client applying it would keep objects
		// that are gone (offline-sync.md §7). A walk nobody finished inside the window starts
		// again for the same reason: its log position is as old as its cursor.
		return Position{}, s.tooOld()
	}
	var epoch int64
	err = s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		epoch, err = s.Epochs.Current(ctx)
		return err
	})
	if err != nil {
		return Position{}, err
	}
	if position.Epoch != epoch {
		// A restore has written rows since this cursor was minted, and none of them is in the
		// log (backup-restore.md §12 B-5). The same answer as a cursor past the window, because
		// it is the same situation for the device: a delta would leave it believing itself
		// current, and the walk is what hands it the restored rows.
		return Position{}, s.tooOld()
	}
	return position, nil
}

func (s StreamChanges) tooOld() error {
	return shared.ErrGone.
		WithDetail("sync.cursor_too_old").
		WithParams(map[string]string{"window_days": days(s.Window)})
}

// latest is where the log stands now, under the current epoch, read inside one transaction and
// minted now.
func (s StreamChanges) latest(ctx context.Context, actor appshared.ActorContext) (Position, error) {
	var latest, epoch int64
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(),
		func(ctx context.Context) error {
			var err error
			if latest, err = s.Changes.Latest(ctx); err != nil {
				return err
			}
			epoch, err = s.Epochs.Current(ctx)
			return err
		})
	if err != nil {
		return Position{}, err
	}
	return Position{Seq: latest, IssuedAt: s.Clock.Now(), Epoch: epoch}, nil
}

// Next reads one round and returns what this actor may see.
func (s StreamChanges) Next(
	ctx context.Context, actor appshared.ActorContext, from Position,
) (Batch, error) {
	return s.page(ctx, actor, from, s.Batch, nil)
}

// page is the one reader the stream and the pull share: a batch past the position, each record
// judged by the caller's permission on the container it names, and the cursor advanced past the
// whole of what was read.
//
// keep narrows the page further, by container, and runs *after* the permission check - a scope a
// device names is what it wants to hold, never what it may see, and a filter that stood in for the
// authorisation would be a second answer to a question the authorisation already answers
// (offline-sync.md §3.1, §6). Nil keeps everything the caller may see.
func (s StreamChanges) page(
	ctx context.Context, actor appshared.ActorContext, from Position, batch int,
	keep func(work.Container) bool,
) (Batch, error) {
	var (
		entries []repository.Recorded
		parents map[shared.ID]shared.ID
	)
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if entries, err = s.Changes.After(ctx, from.Seq, batch); err != nil {
			return err
		}
		parents, err = s.parentsNow(ctx, entries)
		return err
	})
	if err != nil {
		return Batch{}, err
	}
	if len(entries) == 0 {
		return Batch{Cursor: s.at(from.Seq, from)}, nil
	}

	// One decision per container rather than one per record. A batch is usually a handful of
	// changes in one or two collections, and asking the same question ten times would be ten
	// membership resolutions for one answer. The judgement is still per record: every record is
	// checked, and what is cached is the answer to the question it asks.
	resolved := map[shared.ID]visibility{}
	costed := map[shared.ID]bool{}
	var lens *workservice.FieldLens
	records := make([]Record, 0, len(entries))
	for _, entry := range entries {
		if entry.Op == repository.AccessRevoked {
			// Addressed to a person, and the one record permission does not filter: every
			// other record reaches a device because its account may read the container, and a
			// revocation reaches it precisely because the account no longer may. Nor does a scope
			// narrow it - the device drops whatever it holds under the root, and a device holding
			// nothing there drops nothing.
			if entry.ActorID == actor.AccountID {
				records = append(records, Record{Recorded: entry, Cursor: s.at(entry.Seq, from)})
			}
			continue
		}
		if heldByOne(entry.Entity) {
			held, err := s.holds(ctx, actor, entry.Op, entry.Payload)
			if err != nil {
				return Batch{}, err
			}
			if held {
				records = append(records, Record{Recorded: entry, Cursor: s.at(entry.Seq, from)})
			}
			continue
		}
		seen, err := s.mayRead(ctx, actor, entry.Entity, entry.ContainerID, resolved)
		if err != nil {
			return Batch{}, err
		}
		if !seen.allowed {
			continue
		}
		if keep != nil && !keep(seen.container) {
			continue
		}
		other, err := s.mayReadOtherEnd(ctx, actor, entry.Entity, entry.Payload, resolved)
		if err != nil {
			return Batch{}, err
		}
		if !other {
			continue
		}
		beyond, err := s.mayReadBeyond(ctx, actor, entry.Entity, seen, entry.Payload, costed)
		if err != nil {
			return Batch{}, err
		}
		if !beyond {
			continue
		}
		if entry.Payload, err = s.narrowed(ctx, actor, &lens, entry.Entity, seen, entry.Payload, resolved, parents); err != nil {
			return Batch{}, err
		}
		records = append(records, Record{Recorded: entry, Cursor: s.at(entry.Seq, from)})
	}

	last := entries[len(entries)-1].Seq
	return Batch{
		Records: records,
		// The cursor of the last entry *read*, not of the last one sent. A cursor that stalled on
		// a container somebody lost access to would re-read it on every round forever.
		Cursor: s.at(last, from),
		More:   len(entries) == batch,
	}, nil
}

// narrowed takes from an entry's record the fields hidden from the reader in its collection, and
// from a portfolio's the projects the reader may not read; the lens is started on the first entry
// a page meets, and a record of anything else passes as it is. ForACopy, for the reason mayRead
// asks so: what passes here lands in a replica.
func (s StreamChanges) narrowed(
	ctx context.Context, actor appshared.ActorContext, lens **workservice.FieldLens, entity string,
	seen visibility, payload map[string]any, resolved map[shared.ID]visibility, parents map[shared.ID]shared.ID,
) (map[string]any, error) {
	if entity == entityPortfolio && payload != nil {
		return s.portfolioNarrowed(ctx, actor, payload, resolved)
	}
	if entity == entityItem && payload != nil {
		var err error
		if payload, err = s.partOfNarrowed(ctx, actor, payload, resolved, parents); err != nil {
			return nil, err
		}
	}
	if entity != entityItem || payload == nil || !s.Fields.Wired() || seen.container.ID.IsZero() {
		return payload, nil
	}
	if *lens == nil {
		started, err := s.Fields.Lens(ctx, s.UnitOfWork, actor.ForACopy())
		if err != nil {
			return nil, err
		}
		*lens = started
	}
	keys, err := (*lens).HiddenIn(ctx, seen.container)
	if err != nil {
		return nil, err
	}
	return workservice.PayloadWithout(payload, keys), nil
}

// parentsNow reads, in one statement, where each parent in another place the page's entries name
// stands now; nil where Parents is unwired.
func (s StreamChanges) parentsNow(ctx context.Context, entries []repository.Recorded) (map[shared.ID]shared.ID, error) {
	if s.Parents == nil {
		return nil, nil
	}
	var ids []shared.ID
	for _, entry := range entries {
		if id, named := entry.Payload[work.FieldPartOfID].(string); named && id != "" && entry.Entity == entityItem {
			ids = append(ids, shared.ID(id))
		}
	}
	if len(ids) == 0 {
		return map[shared.ID]shared.ID{}, nil
	}
	return s.Parents.PartOfCollections(ctx, ids)
}

// partOfNarrowed sends an entry's parent in another place only to a device whose account may read
// the parent's collection (contract §16); any other device gets `part_of: {available: false}` and
// no id. The collection is where the parent stands now (parents), so a parent moved since the
// record was written is judged where it went, and one no longer there sends no id; without
// parents, the collection the record names beside the id. A record naming the id without that
// collection - an event's snapshot - loses the id, so it reaches no device unjudged. A cleared
// parent tells nothing and passes.
func (s StreamChanges) partOfNarrowed(
	ctx context.Context, actor appshared.ActorContext, payload map[string]any, resolved map[shared.ID]visibility,
	parents map[shared.ID]shared.ID,
) (map[string]any, error) {
	id, named := payload[work.FieldPartOfID].(string)
	collection, placed := payload[workservice.PartOfCollectionKey].(string)
	if parents != nil && placed && named && id != "" {
		now, there := parents[shared.ID(id)]
		collection = now.String()
		placed = there
	}
	if (!named || id == "") && !placed {
		return payload, nil
	}
	out := maps.Clone(payload)
	delete(out, workservice.PartOfCollectionKey)
	if !named || id == "" {
		return out, nil
	}
	if !placed || collection == "" {
		delete(out, work.FieldPartOfID)
		return out, nil
	}
	seen, err := s.mayRead(ctx, actor, entityItem, shared.ID(collection), resolved)
	if err != nil {
		return nil, err
	}
	if !seen.allowed {
		delete(out, work.FieldPartOfID)
		out["part_of"] = map[string]any{"available": false}
	}
	return out, nil
}

// portfolioNarrowed keeps of a portfolio's projects those the reader may read, as ReadPortfolio
// answers them: each judged as a change filed under it would be, the answer remembered for the page.
func (s StreamChanges) portfolioNarrowed(
	ctx context.Context, actor appshared.ActorContext, payload map[string]any, resolved map[shared.ID]visibility,
) (map[string]any, error) {
	items, _ := payload["items"].([]any)
	kept := make([]any, 0, len(items))
	for _, item := range items {
		project, _ := item.(map[string]any)
		id, _ := project["container_id"].(string)
		if id == "" {
			continue
		}
		seen, err := s.mayRead(ctx, actor, entityPortfolio, shared.ID(id), resolved)
		if err != nil {
			return nil, err
		}
		if seen.allowed {
			kept = append(kept, project)
		}
	}
	out := make(map[string]any, len(payload))
	for key, value := range payload {
		out[key] = value
	}
	out["items"] = kept
	return out, nil
}

// visibility is what one container lookup settles for the rest of a page: whether the actor may
// see changes in it, and - when they may - the container itself, which a scope filter reads.
type visibility struct {
	allowed   bool
	container work.Container
}

// mayRead answers whether the actor may see a change, remembering the answer for the rest of the
// batch: by container for a change filed under one, and once for the workspace otherwise.
func (s StreamChanges) mayRead(
	ctx context.Context, actor appshared.ActorContext, entity string, containerID shared.ID,
	resolved map[shared.ID]visibility,
) (visibility, error) {
	if containerID.IsZero() {
		return s.mayReadWorkspaceWide(ctx, actor, entity, resolved)
	}
	if seen, decided := resolved[containerID]; decided {
		return seen, nil
	}

	var container work.Container
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var findErr error
		container, findErr = s.Containers.Find(ctx, containerID)
		return findErr
	})
	switch {
	case errors.Is(err, shared.ErrNotFound):
		// The container is gone - purged, or in another tenant and therefore invisible. Its
		// records go with it: a client cannot be told about a change in something it can no longer
		// be shown.
		resolved[containerID] = visibility{}
		return visibility{}, nil
	case err != nil:
		return visibility{}, err
	}

	// ForACopy: what passes here lands in a device's replica and outlives an emergency access,
	// so a running one does not count (ActorContext.Present).
	allowed, err := s.Authorizer.Permits(ctx, actor.ForACopy(), access.Request{
		Permission: service.PermissionRead,
		Path:       service.ContainerScopes(container),
	})
	if err != nil {
		// Not "may not see": nobody was refused anything, the question could not be answered.
		// Reporting it as a refusal would silently shorten the stream on a database blip.
		return visibility{}, err
	}
	seen := visibility{allowed: allowed, container: container}
	resolved[containerID] = seen
	return seen, nil
}

// mayReadWorkspaceWide decides a change that names no container. A template defined at the
// workspace has no scope identifier, and its record is filed under none; such a change is
// visible to whoever may read at the tenant scope - the question every hub-level check starts
// from. Only an entity the reader knows is read that way: a record of a kind the walk does not
// name is withheld, because nothing here can say what it describes, and the safe answer to a
// change nobody can place is the one that does not leak it.
//
// An entry type is the workspace's vocabulary, which ListEntryTypes answers every member: a
// member whose roles are all on hubs needs it as much to write an entry there.
func (s StreamChanges) mayReadWorkspaceWide(
	ctx context.Context, actor appshared.ActorContext, entity string,
	resolved map[shared.ID]visibility,
) (visibility, error) {
	if !knownEntity(entity) {
		return visibility{}, nil
	}
	switch entity {
	case entityEntryType, entityLinkType, entityWorkflow, entityWorkflowScheme, entityCustomField,
		entityWorkTypes, entityTimePolicy, entityAbsence, entitySetting:
		// What ListEntryTypes, ListLinkTypes and ListWorkflows answer every member, the
		// workspace-wide definitions ListCustomFields answers within every collection, what every
		// member fills a time record in with, the shared calendar ListAbsences answers and the
		// modules on at the workspace, which the capabilities answer: any member's, no
		// requester's (access.Request.AnyMember).
		return s.mayReadAsMember(ctx, actor, resolved)
	case entityRoleGrant, entityTimeRecord, entityTimer, entityTimesheet, entityCapacities:
		// The walk reads the reader's own grants and time only; the stream decides each record by
		// holds.
		return visibility{allowed: true}, nil
	case entityAgentModel, entityAgent, entityAgentRequest, entityAgentCase, entityAgentRun:
		// Decided per record by mayReadBeyond: the owner, or whoever administers agents.
		return visibility{allowed: true}, nil
	case entityCostRates:
		// What ListCostRates answers: MANAGE_COSTS at the workspace.
		allowed, err := s.Authorizer.Permits(ctx, actor.ForACopy(), timeservice.CostsRequest([]identity.Scope{identity.TenantScope()}))
		return visibility{allowed: allowed}, err
	}
	if seen, decided := resolved[shared.ID("")]; decided {
		return seen, nil
	}
	allowed, err := s.Authorizer.Permits(ctx, actor.ForACopy(), access.Request{
		Permission: service.PermissionRead,
		Path:       []identity.Scope{identity.TenantScope()},
	})
	if err != nil {
		return visibility{}, err
	}
	seen := visibility{allowed: allowed}
	resolved[shared.ID("")] = seen
	return seen, nil
}

// memberKey is where a batch remembers the member question's answer: no container has it.
const memberKey = shared.ID("member")

// mayReadAsMember asks once per batch whether the reader is a member of the workspace.
func (s StreamChanges) mayReadAsMember(
	ctx context.Context, actor appshared.ActorContext, resolved map[shared.ID]visibility,
) (visibility, error) {
	if seen, decided := resolved[memberKey]; decided {
		return seen, nil
	}
	allowed, err := s.Authorizer.Permits(ctx, actor.ForACopy(), access.Request{AnyMember: true})
	if err != nil {
		return visibility{}, err
	}
	resolved[memberKey] = visibility{allowed: allowed}
	return resolved[memberKey], nil
}

// mayReadOtherEnd decides the second collection a record names: a link's target. A record of
// any other entity, and a link's removal - which carries no payload and names only an identifier -
// have none to decide.
func (s StreamChanges) mayReadOtherEnd(
	ctx context.Context, actor appshared.ActorContext, entity string, payload map[string]any,
	resolved map[shared.ID]visibility,
) (bool, error) {
	if payload == nil {
		return true, nil
	}
	if entity == entityDashboard {
		// A private dashboard is its owner's alone (UC-GOL-04 check 3), one shared with groups
		// their members' too.
		sharing, _ := payload["sharing"].(string)
		owner, _ := payload["owner_id"].(string)
		switch {
		case owner != "" && owner == actor.AccountID.String():
			return true, nil
		case sharing == string(goal.SharingScope):
			return true, nil
		case sharing == string(goal.SharingGroups):
			return s.inAnyGroup(ctx, actor, payload["group_ids"])
		}
		return false, nil
	}
	if entity != entityEntryLink {
		return true, nil
	}
	target, _ := payload[workservice.LinkTargetCollectionKey].(string)
	if target == "" {
		// A link record without its target's collection cannot be placed; withheld, as a record
		// of a kind nobody can place is.
		return false, nil
	}
	seen, err := s.mayRead(ctx, actor, entity, shared.ID(target), resolved)
	if err != nil {
		return false, err
	}
	return seen.allowed, nil
}

// holds decides a record of a custom role grant: it reaches the account it names, or the members
// of the group it names. A removal naming nobody reaches every device - it carries an identifier
// only, and a device holding nothing under it drops nothing; one naming an account, its holder
// leaving a group, reaches that account alone.
func (s StreamChanges) holds(
	ctx context.Context, actor appshared.ActorContext, op repository.Operation, payload map[string]any,
) (bool, error) {
	account, _ := payload["account_id"].(string)
	if account != "" {
		return shared.ID(account) == actor.AccountID, nil
	}
	if op == repository.Delete {
		return true, nil
	}
	group, _ := payload["group_id"].(string)
	if group == "" || s.Groups == nil {
		return false, nil
	}
	var member bool
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		member, err = s.Groups.InGroup(ctx, actor.AccountID, shared.ID(group))
		return err
	})
	return member, err
}

// inAnyGroup answers whether the reader is a member of one of a record's groups. Nil Groups
// withholds it, the answer that does not leak one.
func (s StreamChanges) inAnyGroup(ctx context.Context, actor appshared.ActorContext, raw any) (bool, error) {
	if s.Groups == nil {
		return false, nil
	}
	var groups []string
	switch list := raw.(type) {
	case []string:
		groups = list
	case []any:
		for _, each := range list {
			if text, ok := each.(string); ok {
				groups = append(groups, text)
			}
		}
	}
	for _, g := range groups {
		var member bool
		if err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			member, err = s.Groups.InGroup(ctx, actor.AccountID, shared.ID(g))
			return err
		}); err != nil || member {
			return member, err
		}
	}
	return false, nil
}

// heldByOne reports whether a kind's every record names the one account that holds it: the stream
// decides it by holds, never by a container.
func heldByOne(entity string) bool {
	switch entity {
	case entityRoleGrant, entityTimeRecord, entityTimer, entityTimesheet, entityCapacities:
		return true
	}
	return false
}

// administersAgents is the key the page remembers whether the reader administers agents under.
const administersAgents = shared.ID("agents")

// mayReadBeyond decides what reading a record's place does not: a budget by what ReadBudget asks,
// MANAGE_COSTS at its plan, and the registry's rows by what their lists answer - an agent, a held
// act and a run to the agent's owner, every row to whoever administers agents (MANAGE_MEMBERS at
// the workspace) -, each answer remembered for the rest of the page. A record of anything else
// passes.
func (s StreamChanges) mayReadBeyond(
	ctx context.Context, actor appshared.ActorContext, entity string, seen visibility, payload map[string]any,
	costed map[shared.ID]bool,
) (bool, error) {
	if key := moduleOf(entity); key != "" {
		on, err := s.moduleOn(ctx, actor, key, costed)
		if err != nil || !on {
			return false, err
		}
	}
	switch entity {
	case entityAgent, entityAgentRequest, entityAgentRun:
		if owner, _ := payload["owner_id"].(string); owner != "" && shared.ID(owner) == actor.AccountID {
			return true, nil
		}
		return s.administers(ctx, actor, costed)
	case entityAgentModel, entityAgentCase:
		return s.administers(ctx, actor, costed)
	case entityBudget:
	default:
		return true, nil
	}
	if seen.container.ID.IsZero() {
		return false, nil
	}
	if allowed, decided := costed[seen.container.ID]; decided {
		return allowed, nil
	}
	allowed, err := s.Authorizer.Permits(ctx, actor.ForACopy(), timeservice.CostsRequest(service.ContainerScopes(seen.container)))
	if err != nil {
		return false, err
	}
	costed[seen.container.ID] = allowed
	return allowed, nil
}

// moduleOf is the module whose switch narrows a kind's records in the replica; empty for the rest.
// A dashboard is Insight's, and Insight narrows no copy.
func moduleOf(entity string) module.Key {
	switch entity {
	case entityGoalPeriod, entityGoal, entityGoalCheckIn, entityPortfolio:
		return module.Goals
	}
	return ""
}

// moduleOn answers whether the module is on at the workspace, once a page, as the registry's gate
// asks it. A removal is withheld alike: the walk that follows the switch drops what it names.
func (s StreamChanges) moduleOn(ctx context.Context, actor appshared.ActorContext, key module.Key, decided map[shared.ID]bool) (bool, error) {
	if s.Modules == nil {
		return true, nil
	}
	remembered := shared.ID("module." + string(key))
	if on, known := decided[remembered]; known {
		return on, nil
	}
	set, err := s.Modules.On(ctx, actor, "")
	if err != nil && !errors.Is(err, shared.ErrNotFound) {
		return false, err
	}
	decided[remembered] = set.Has(key)
	return set.Has(key), nil
}

// administers answers whether the reader administers agents, once a page.
func (s StreamChanges) administers(ctx context.Context, actor appshared.ActorContext, decided map[shared.ID]bool) (bool, error) {
	if allowed, known := decided[administersAgents]; known {
		return allowed, nil
	}
	allowed, err := s.Authorizer.Permits(ctx, actor.ForACopy(), access.Request{
		Permission: service.PermissionManageMembers, Path: []identity.Scope{identity.TenantScope()},
	})
	if err != nil {
		return false, err
	}
	decided[administersAgents] = allowed
	return allowed, nil
}

// knownEntity reports whether the reader can place a change of this kind: the entities the walk
// hands out are the ones a client holds.
func knownEntity(entity string) bool {
	for _, kind := range walkKinds {
		if kind == entity && kind != kindSet {
			return true
		}
	}
	return false
}

// at is a position minted now, under the epoch the round was resumed under: a restore succeeding
// in the middle of a connection is judged the next time the cursor is presented. The kinds a walk
// skipped travel on until a pull walks them again.
func (s StreamChanges) at(seq int64, from Position) Position {
	return Position{Seq: seq, IssuedAt: s.Clock.Now(), Epoch: from.Epoch, Skipped: from.Skipped}
}

// Encode is how the presentation layer turns a position into the event's `id`, without knowing what
// a cursor is made of.
func (s StreamChanges) Encode(position Position) string { return s.Cursors.Encode(position) }

// days renders a window for a message parameter. Whole days, because that is the unit the offline
// window is documented and configured in.
func days(window time.Duration) string {
	return strconv.Itoa(int(window / (24 * time.Hour)))
}
