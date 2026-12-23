// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package sync declares what offline clients need recorded about a change.
//
// The change log is deliberately not the event outbox (offline-sync.md §10). The outbox carries
// business integration events outwards - CloudEvents, versioned, a public contract - while the
// change log carries state deltas to clients. Different recipients, different retention,
// different compatibility commitments; mixing them would damage both.
package sync

import (
	"context"
	"time"

	identityrepo "github.com/Jersyfi/hubtask/core/application/repository/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/agent"
	"github.com/Jersyfi/hubtask/core/domain/model/cmdb"
	"github.com/Jersyfi/hubtask/core/domain/model/filelink"
	"github.com/Jersyfi/hubtask/core/domain/model/forge"
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/servicedesk"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	syncdomain "github.com/Jersyfi/hubtask/core/domain/model/sync"
	"github.com/Jersyfi/hubtask/core/domain/model/timekeeping"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Operation is what happened to an entity from a synchronising client's point of view.
type Operation string

const (
	// Upsert covers creation and change alike: a client that has the entity applies the payload,
	// one that does not adds it. Two operations would make the client decide which case it is in,
	// and it is exactly the client that cannot know.
	Upsert Operation = "UPSERT"
	Delete Operation = "DELETE"
	// AccessRevoked tells a device to delete its local copy because the actor may no longer see
	// the entity. Distinct from a deletion: the entity still exists, just not for this client
	// (offline-sync.md §6).
	AccessRevoked Operation = "ACCESS_REVOKED"
)

// Change is one entry of the log. The sequence number is assigned by the database, because it has
// to be gapless per tenant and monotonic - it is the cursor `:pull` pages on, and a value chosen
// in the application would leave holes whenever a transaction rolled back.
type Change struct {
	TenantID shared.ID
	Entity   string
	EntityID shared.ID
	Op       Operation
	// ContainerID is the visibility filter a pull applies: a device that subscribes to one hub
	// gets the changes below it and nothing else. For a container it is the container itself.
	ContainerID shared.ID
	ActorID     shared.ID
	// DeviceID is the device that caused the change, so that the device which made it can skip
	// its own echo. Empty for a change made through the API rather than through a sync push.
	DeviceID shared.ID
	// HLC orders the change against concurrent ones on other devices (offline-sync.md §4.1).
	HLC shared.HLC
	// Field names the one field this entry moves, for a scalar change - empty for a creation,
	// a deletion or a set change, which are not about one field. A named field is what the
	// server's clock per field is kept for (§4.2): the adapter stamps `field_clock` with
	// this entry's reading in the same transaction, and a push compares its own reading against
	// that row. When a push is applying, the reading is the device's rather than the writer's -
	// carried in the context (appshared.ContextWithReadings), the way the device is, so that
	// fifty-five writers need not know a push exists.
	Field string
	// Replaces marks an entry that stands for its entity's whole past, as a deletion does: a
	// comment taken back, whose words are gone. The entity's earlier entries are removed when it is
	// written, so that none keeps the words (data-protection.md §5).
	Replaces bool
	// Payload is the changed fields. Nil on a deletion - there is nothing left to describe, and a
	// tombstone carries no content by design.
	Payload map[string]any
}

// Recorded is one entry as it comes back out: the change, and the position it holds.
//
// The position is not on Change, because a writer does not have one - `seq` is the database's, and
// it is assigned when the row lands. A type that carried it on the way in would be a type with a
// field every writer has to leave empty and hope nobody reads.
type Recorded struct {
	Change
	// Seq is the position in the log, and the cursor a reader resumes from. Monotonic per tenant
	// and sparse: the identity is table-wide, so a gap between two of one tenant's entries is
	// somebody else's entry rather than one of theirs that went missing.
	Seq int64
	// OccurredAt is when the change was recorded. Not the cursor - ADR-0021 is explicit that a
	// timestamp is never one - but what a client shows and what an operator reads.
	OccurredAt time.Time
}

// ChangeLog records what a client has to be told about.
type ChangeLog interface {
	// Record writes one change inside the caller's transaction. A change that reached the tables
	// but not the log would be invisible to every offline client until something else touched the
	// same row - which is a data loss that looks like a caching bug.
	Record(ctx context.Context, change Change) error
}

// Changes reads the log back. The half `:pull` and the stream share: the same records, the same
// order, the same cursor - which is what makes the stream an accelerator rather than a second
// source of truth (ADR-0021).
type Changes interface {
	// After returns up to batch entries past the cursor, oldest first. A short page is the end of
	// the log rather than the end of a page: there is no `has_more` to compute, because the cursor
	// of the last entry is the answer to "what next".
	After(ctx context.Context, after int64, batch int) ([]Recorded, error)

	// Latest is where the log stands now, and where a client with no cursor starts. Zero for a
	// workspace nothing has happened in.
	Latest(ctx context.Context) (int64, error)
}

// Devices is what the server keeps about the devices that synchronise (offline-sync.md §6, §10).
type Devices interface {
	// Touch registers a device on its first contact and records every contact after that: the
	// last position, the last moment, the credential, and what the device said about itself. An
	// identifier another account holds - in this workspace or any other - is refused with
	// `sync.device_foreign`, and a forgotten one with `sync.device_revoked`; neither is written.
	Touch(ctx context.Context, contact syncdomain.Contact) (syncdomain.Device, error)
	// ForAccount lists one account's devices, most recently seen first, forgotten ones included.
	ForAccount(ctx context.Context, accountID shared.ID) ([]syncdomain.Device, error)
	// Forget marks the account's device blocked and answers it as it was; false when the device
	// is not the account's or is already forgotten, which the caller tells apart by asking again.
	Forget(ctx context.Context, id, accountID shared.ID, now time.Time) (syncdomain.Device, bool, error)
	// Find answers one device of this workspace, or ErrNotFound.
	Find(ctx context.Context, id shared.ID) (syncdomain.Device, error)
}

// Snapshot reads the current state a device starting from nothing is told about, one kind at a
// time and in pages by identifier (offline-sync.md §3.1).
//
// Tenant-wide rather than per container, because the walk is one sequence with one cursor: a
// page is "the next batch of this kind after this identifier", and a device that stops halfway
// resumes at exactly that identifier. Every method reads only what is live - the trash and the
// deleted are tombstones in the log, not state to hand out - and the permission on each row is
// the reader's to decide, by the container the row belongs to.
type Snapshot interface {
	// Containers pages every live hub and collection, by identifier.
	Containers(ctx context.Context, after shared.ID, batch int) ([]work.Container, error)
	// Buckets pages every live column.
	Buckets(ctx context.Context, after shared.ID, batch int) ([]work.Bucket, error)
	// Labels pages every live label.
	Labels(ctx context.Context, after shared.ID, batch int) ([]work.Label, error)
	// Items pages every live entry - archived ones included, because an archive is an UPSERT
	// carrying `archived_at` and not a deletion.
	Items(ctx context.Context, after shared.ID, batch int) ([]work.WorkItem, error)
	// PartOfCollections reads the collection of each parent in another place a page of entries
	// names, trashed ones included, by parent; an identifier of no entry is absent.
	PartOfCollections(ctx context.Context, parents []shared.ID) (map[shared.ID]shared.ID, error)
	// SetElements pages every tag of every set on every live entry, in the order of the set
	// element's key: entry, set, element. The key is what a page resumes after.
	SetElements(ctx context.Context, after SetElementKey, batch int) ([]ItemSetElement, error)
	// Comments pages every live comment with the collection its entry is in.
	Comments(ctx context.Context, after shared.ID, batch int) ([]InCollection[work.Comment], error)
	// Reminders pages every reminder of a live entry with the collection its entry is in.
	Reminders(ctx context.Context, after shared.ID, batch int) ([]InCollection[work.Reminder], error)
	// Recurrences pages every recurrence rule of a live entry with the collection its entry is in.
	Recurrences(ctx context.Context, after shared.ID, batch int) ([]InCollection[work.RecurrenceRule], error)
	// Templates pages every live template.
	Templates(ctx context.Context, after shared.ID, batch int) ([]work.Template, error)
	// EntryTypes pages the workspace's type rows (UC-FLW-01).
	EntryTypes(ctx context.Context, after shared.ID, batch int) ([]work.EntryType, error)
	// Levels pages the workspace's level rows (UC-WRK-47).
	Levels(ctx context.Context, after shared.ID, batch int) ([]work.LevelDefinition, error)
	// Workflows pages the workspace's workflow rows (UC-FLW-02).
	Workflows(ctx context.Context, after shared.ID, batch int) ([]work.Workflow, error)
	// WorkflowSchemes reads the workspace's whole scheme: which container runs which workflow.
	WorkflowSchemes(ctx context.Context) ([]work.WorkflowScheme, error)
	// LinkTypes pages the workspace's own link type rows (UC-PLN-01).
	LinkTypes(ctx context.Context, after shared.ID, batch int) ([]work.LinkType, error)
	// EntryLinks pages every link between two live entries, with the collection of each end.
	EntryLinks(ctx context.Context, after shared.ID, batch int) ([]LinkBetween, error)
	// EntrySchedules pages every live entry's stored scheduling mode and milestone mark, with
	// its collection (M2). An entry without a row is MANUAL and no milestone, and is not paged.
	EntrySchedules(ctx context.Context, after shared.ID, batch int) ([]ScheduleOf, error)
	// Sprints pages the workspace's sprints; SprintEntries every live entry's open sprint, by the
	// entry; EntryEstimates every live entry's estimate (M2).
	Sprints(ctx context.Context, after shared.ID, batch int) ([]planning.Sprint, error)
	SprintEntries(ctx context.Context, after shared.ID, batch int) ([]SprintEntryOf, error)
	EntryEstimates(ctx context.Context, after shared.ID, batch int) ([]EstimateOf, error)
	// CustomFields pages the custom field definitions in force, a deleted one left out.
	CustomFields(ctx context.Context, after shared.ID, batch int) ([]work.CustomFieldDefinition, error)
	// Approvals pages every live entry's approvals with their trail, EntrySlas every live entry's
	// SLA records by goal, and SatisfactionRatings every live request's rating - each with the
	// entry's collection (M5).
	Approvals(ctx context.Context, after shared.ID, batch int) ([]ApprovalOf, error)
	EntrySlas(ctx context.Context, after shared.ID, batch int) ([]EntrySLAOf, error)
	SatisfactionRatings(ctx context.Context, after shared.ID, batch int) ([]RatingOf, error)
	// CodeLinks pages every live entry's commits, branches and pull requests with the entry's
	// collection (UC-INT-13).
	CodeLinks(ctx context.Context, after shared.ID, batch int) ([]CodeLinkOf, error)
	// FileLinks pages every live entry's files in a store with the entry's collection
	// (UC-INT-14).
	FileLinks(ctx context.Context, after shared.ID, batch int) ([]FileLinkOf, error)
	// OwnTimeRecords pages one person's time records and OwnTimer reads their running timer -
	// the only time read for one person; TimeWorkTypes and TimePolicy read the workspace's (M7).
	OwnTimeRecords(ctx context.Context, account, after shared.ID, batch int) ([]timekeeping.Record, error)
	OwnTimer(ctx context.Context, account shared.ID) (timekeeping.Timer, bool, error)
	TimeWorkTypes(ctx context.Context) ([]timekeeping.WorkType, error)
	TimePolicy(ctx context.Context) (timekeeping.Policy, error)
	// OwnTimesheets pages one person's weeks and OwnCapacities reads their capacities, for that
	// person alone; TimeAbsences pages the shared calendar; TimeCostRates and TimeBudgets read what
	// MANAGE_COSTS reads (UC-TIM-06 … 08).
	OwnTimesheets(ctx context.Context, account, after shared.ID, batch int) ([]timekeeping.Timesheet, error)
	OwnCapacities(ctx context.Context, account shared.ID, limit int) ([]timekeeping.Capacity, error)
	TimeAbsences(ctx context.Context, after shared.ID, batch int) ([]timekeeping.Absence, error)
	TimeCostRates(ctx context.Context, limit int) ([]timekeeping.CostRate, error)
	TimeBudgets(ctx context.Context, after shared.ID, batch int) ([]timekeeping.Budget, error)
	// Releases pages the workspace's releases; ReleaseEntries every live entry's release, by the
	// entry (M2).
	Releases(ctx context.Context, after shared.ID, batch int) ([]planning.Release, error)
	ReleaseEntries(ctx context.Context, after shared.ID, batch int) ([]ReleaseEntryOf, error)
	// CustomRoles pages the workspace's own roles (UC-ID-26).
	CustomRoles(ctx context.Context, after shared.ID, batch int) ([]identityrepo.CustomRoleRow, error)
	// Pages pages the workspace's living pages with their bodies, for reading offline (M3).
	Pages(ctx context.Context, after shared.ID, batch int) ([]knowledge.Page, error)
	// Whiteboards pages the workspace's boards outside the trash with their scenes, for reading
	// offline (M4).
	Whiteboards(ctx context.Context, after shared.ID, batch int) ([]whiteboard.Board, error)
	// WhiteboardComments pages the comments of the boards outside the trash, each with its
	// board's hub; a comment taken back is among them, without its words (UC-CNV-09).
	WhiteboardComments(ctx context.Context, after shared.ID, batch int) ([]BoardComment, error)
	// CIs pages the workspace's configuration items that are not merged away, for reading a
	// hub's inventory offline (M6).
	CIs(ctx context.Context, after shared.ID, batch int) ([]cmdb.CI, error)
	// GoalPeriods, Goals, GoalCheckIns and Dashboards page the rows of Goals and Insight (M8): a
	// goal as its definition, a check-in with its goal's hub, a dashboard as its widgets' queries.
	GoalPeriods(ctx context.Context, after shared.ID, batch int) ([]goal.Period, error)
	Goals(ctx context.Context, after shared.ID, batch int) ([]goal.Goal, error)
	GoalCheckIns(ctx context.Context, after shared.ID, batch int) ([]GoalCheckIn, error)
	Dashboards(ctx context.Context, after shared.ID, batch int) ([]goal.Dashboard, error)
	// Portfolios pages the workspace's portfolios with every project; the walk narrows them.
	Portfolios(ctx context.Context, after shared.ID, batch int) ([]goal.Portfolio, error)
	// AgentModels, Agents, AgentRequests, AgentCases and AgentRuns page the registry (M9); a held
	// act and a run carry their agent's owner, whom they reach.
	AgentModels(ctx context.Context, after shared.ID, batch int) ([]agent.Model, error)
	Agents(ctx context.Context, after shared.ID, batch int) ([]agent.Agent, error)
	AgentRequests(ctx context.Context, after shared.ID, batch int) ([]HeldActOf, error)
	AgentCases(ctx context.Context, after shared.ID, batch int) ([]agent.Case, error)
	AgentRuns(ctx context.Context, after shared.ID, batch int) ([]RunOf, error)
	// CIRelations pages the relations between them.
	CIRelations(ctx context.Context, after shared.ID, batch int) ([]cmdb.Relation, error)
	// CIAffected pages the CIs entries name as affected, each with its CI's hub; CIGroups and
	// CIAssets page a hub's CI groups and the CIs' asset records (migration 0274).
	CIAffected(ctx context.Context, after shared.ID, batch int) ([]AffectedRow, error)
	CIGroups(ctx context.Context, after shared.ID, batch int) ([]cmdb.Group, error)
	CIAssets(ctx context.Context, after shared.ID, batch int) ([]cmdb.Asset, error)
	// CmdbCatalogue reads the workspace's own classes and relation types.
	CmdbCatalogue(ctx context.Context) ([]cmdb.Class, []cmdb.RelationType, error)
	// OwnRoleGrants pages the grants of custom roles the account holds, named to it or to a
	// group it is in: a person's own (offline-sync.md §4.3).
	OwnRoleGrants(ctx context.Context, accountID, after shared.ID, batch int) ([]identityrepo.CustomGrantRow, error)
}

// ScheduleOf is an entry's scheduling as the walk carries it, filed under the entry's collection.
type ScheduleOf struct {
	EntryID      shared.ID
	CollectionID shared.ID
	Mode         string
	Milestone    bool
	Version      int
}

// SprintEntryOf is an entry's open membership of a sprint, with the sprint's collection.
type SprintEntryOf struct {
	EntryID      shared.ID
	SprintID     shared.ID
	CollectionID shared.ID
	Committed    bool
}

// HeldActOf is a held act with its agent's owner.
type HeldActOf struct {
	Request agent.Request
	OwnerID shared.ID
}

// RunOf is an evaluation run with its agent's owner.
type RunOf struct {
	Run     agent.Run
	OwnerID shared.ID
}

// ApprovalOf is an approval with its decisions and its entry's collection.
type ApprovalOf struct {
	Approval     servicedesk.Approval
	Decisions    []servicedesk.Decision
	CollectionID shared.ID
}

// EntrySLAOf is one goal's record on an entry, with the entry's collection.
type EntrySLAOf struct {
	Record       servicedesk.EntrySLA
	CollectionID shared.ID
}

// FileLinkOf is an entry's file link, with the entry's collection.
type FileLinkOf struct {
	Link         filelink.Link
	CollectionID shared.ID
}

// CodeLinkOf is an entry's code link, with the entry's collection.
type CodeLinkOf struct {
	Link         forge.Link
	CollectionID shared.ID
}

// RatingOf is a request's satisfaction rating, with the request's collection.
type RatingOf struct {
	Rating       servicedesk.Rating
	CollectionID shared.ID
}

// ReleaseEntryOf is an entry's release, with the release's hub.
type ReleaseEntryOf struct {
	EntryID   shared.ID
	ReleaseID shared.ID
	HubID     shared.ID
}

// EstimateOf is an entry's estimate with its collection.
type EstimateOf struct {
	Estimate     planning.Estimate
	CollectionID shared.ID
}

// GoalCheckIn is a check-in with the hub of its goal, which decides who is told of it.
type GoalCheckIn struct {
	CheckIn goal.CheckIn
	HubID   shared.ID
}

// BoardComment is a board's comment with the hub of its board, which decides who is told of it.
type BoardComment struct {
	Comment whiteboard.Comment
	HubID   shared.ID
}

// LinkBetween is a link with the collection each of its ends is in: a reader is told of it only
// when they may read both.
type LinkBetween struct {
	Link               work.EntryLink
	SourceCollectionID shared.ID
	TargetCollectionID shared.ID
}

// SetElementKey is where a page of set elements resumes: the primary key of the row.
type SetElementKey struct {
	ItemID    shared.ID
	Set       work.SetName
	ElementID shared.ID
}

// ItemSetElement is one tag row with what the reader needs beside it: the entry it belongs to and
// the collection that decides who may see it.
type ItemSetElement struct {
	ItemID       shared.ID
	CollectionID shared.ID
	Set          work.SetName
	Element      work.SetElement
}

// InCollection is a row of a kind that belongs to an entry, with the entry's collection beside it
// - the container the permission is decided by, joined rather than looked up row by row.
type InCollection[T any] struct {
	Value        T
	CollectionID shared.ID
}

// OpRecord is what a push did with one mutation, kept so that a repeated push takes effect
// exactly once (offline-sync.md §3.2, §7): the answer is served from here, and nothing is applied
// a second time.
type OpRecord struct {
	OpID     shared.ID
	DeviceID shared.ID
	Result   syncdomain.ResultKind
	EntityID shared.ID
	// Response is the result as it was answered, so that the repeat answers the same thing.
	Response  map[string]any
	AppliedAt time.Time
}

// OpLog remembers processed operations for the offline window. Rows age out with the
// window: a device may be away for the whole of it and then push its queue.
type OpLog interface {
	// Find answers the record of an operation this workspace has already processed, and false
	// when it has not.
	Find(ctx context.Context, opID shared.ID) (OpRecord, bool, error)
	// Reserve makes the caller's transaction the only one applying the operation until it ends. A
	// second caller waits; what the first recorded is then there to be found.
	Reserve(ctx context.Context, opID shared.ID) error
	// Record writes the record inside the caller's transaction - the one that applied the
	// mutation, so that a push that dies halfway leaves neither the effect nor the record. False
	// means the operation is on record already and nothing was written: the caller undoes what it
	// applied and answers that record.
	Record(ctx context.Context, record OpRecord) (bool, error)
}

// Tombstones answers whether an entity has been purged (offline-sync.md §7): a mutation naming
// one is refused rather than applied to nothing, and a creation under its identifier is refused
// rather than bringing it back.
type Tombstones interface {
	Holds(ctx context.Context, entity string, id shared.ID) (bool, error)
}

// FieldClocks reads the server's clock per field (offline-sync.md §4.2): the reading of the
// write that last landed on each field, which a push's reading is compared against. Written by the
// change log adapter beside the entry that names a field, never directly.
type FieldClocks interface {
	// Of answers every field of the entity that has a reading. A field with none has never been
	// written since the clocks exist, and loses to any reading.
	Of(ctx context.Context, entity string, id shared.ID) (map[string]shared.HLC, error)
}

// Epochs is the workspace's synchronisation epoch (backup-restore.md §12 B-5): a restore
// writes rows without change log entries, so every cursor carries the epoch it was minted under
// and a restore into the workspace advances it. A cursor from an older epoch is refused as too
// old, and the device resynchronises from scratch - which is what hands it the restored rows.
type Epochs interface {
	// Current is the epoch a cursor is minted under, and judged against.
	Current(ctx context.Context) (int64, error)
	// Advance moves the workspace to the next epoch and answers it. Inside the caller's
	// transaction: the restore's success and the epoch it owes commit together.
	Advance(ctx context.Context) (int64, error)
}

// AffectedRow is an entry's affected CI with the CI's hub it is filed under.
type AffectedRow struct {
	cmdb.Affected
	HubID shared.ID
}
