// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package work declares what the work management use cases need from storage.
//
// Every method runs inside a unit of work, and what it can see is decided by the tenant that unit
// was opened with - never by a condition in the query (ADR-0010). A repository here therefore
// never takes a tenant parameter: a parameter can be forgotten, and row level security cannot.
package work

import (
	"context"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Page is what a paged read asks for and reports back about the walk itself.
//
// The cursor is opaque here, and deliberately so: it is produced and read by the adapter, which is
// the only layer that knows what the rows are sorted by and holds the key it is signed with
// (api-guidelines.md §4, security.md §8). The application layer clamps the size, passes the cursor
// through, and never looks inside it - so a change of sort key is a change to one adapter rather than
// to every use case that lists something.
type Page struct {
	// Cursor is the boundary to continue after, empty for the first page.
	Cursor string
	// Size is how many rows the caller wants. Already clamped by the use case; an adapter reads one
	// row beyond it to answer HasMore, and does not return that row.
	Size int
}

// PageInfo is the walk's own state, as the contract's PageInfo schema carries it.
type PageInfo struct {
	// NextCursor continues the walk, and is empty when HasMore is false.
	NextCursor string
	HasMore    bool
	// Total is how many rows the whole walk passes over; nil where the list does not count them.
	Total *int
}

// ContainerQuery names one level of the container tree.
//
// A level rather than a filtered set: an absent ParentID means the hubs, not "any parent". The tree
// is two deep, so "one level" is the whole of what a plain list can usefully mean here - everything
// else is the query DSL.
type ContainerQuery struct {
	// ParentID is the hub whose collections are wanted, or the zero identifier for the hubs.
	ParentID shared.ID
	// Type narrows the level further, and composes with ParentID rather than replacing it. The two
	// impossible combinations therefore return an empty page: a collection always has a parent, a
	// hub never does.
	Type work.ContainerType
	// IncludeArchived keeps archived containers in the page. Trashed ones are never in it - the
	// trash is its own view.
	IncludeArchived bool
	Page            Page
}

// ContainerPage is one page of a level.
type ContainerPage struct {
	Containers []work.Container
	Info       PageInfo
}

// CollectionQuery asks for the collections across every hub, in the tree's order.
type CollectionQuery struct {
	// IncludePrivate keeps the collections of private hubs. Without it the answer is the shared
	// set: the collections everybody who may convert an arrival may write in.
	IncludePrivate bool
	// IncludeArchived keeps the archived collections, and those under an archived hub; trashed
	// ones never.
	IncludeArchived bool
	Page            Page
}

// CollectionInHub is one collection with the hub it sits in, as a picker names it.
type CollectionInHub struct {
	Collection work.Container
	HubName    string
	HubPrivate bool
}

// CollectionPage is one page of collections across the hubs.
type CollectionPage struct {
	Collections []CollectionInHub
	Info        PageInfo
}

// Collections reads the collections across the hubs.
type Collections interface {
	// InOrder answers the collections that are neither trashed nor archived - their own stamp or
	// their hub's; archived ones too when asked - in the hubs' manual order and then each hub's. It judges no permission.
	InOrder(ctx context.Context, query CollectionQuery) (CollectionPage, error)
}

// ItemQuery names one level of one collection.
//
// CollectionID is required even when ParentID decides the level on its own: it is what the index the
// query reads through begins with, and what keeps the level of tasks from being a scan of every task
// in the tenant.
type ItemQuery struct {
	CollectionID shared.ID
	// ParentID is the item whose children are wanted, or the zero identifier for the items directly
	// in the collection.
	ParentID        shared.ID
	IncludeArchived bool
	Page            Page
	// RestrictTo narrows the level to a named set of entries, or to all of them when it is empty.
	//
	// It carries the read half of the share rule (domain-model.md §3.2): an actor who holds no role
	// on the collection may still hold a membership on entries inside it, and then the level is
	// those entries rather than a refusal. Applied in the query rather than after it, so a page is
	// a page - filtering the rows out afterwards would return short pages and a cursor that skips.
	//
	// It is a narrowing and never a widening: everything else the query excludes stays excluded.
	RestrictTo []shared.ID
}

// ItemPage is one page of a level.
type ItemPage struct {
	Items []work.WorkItem
	Info  PageInfo
}

// Level names one level of one collection: the items with the same parent inside it. An absent ParentID is
// the level directly under the collection.
type Level struct {
	CollectionID shared.ID
	ParentID     shared.ID
}

// Copy is one entry a duplication writes: the row it wants, and which definition each of its
// custom field values belongs to.
//
// The references travel beside the entry rather than on it, because they are not part of what the
// domain models an entry as: `custom_field_refs` says which definition a value was written under,
// which is what keeps a deleted-and-recreated key from resurrecting what the old one held
// (migration 0018). The map is keyed exactly as the document is, and a document key without one is
// a defect the adapter refuses rather than a value written under nothing.
//
// Everything else the copy decides - the new identifier, the path, the rank, the references the
// destination could resolve - is decided in the application layer and arrives here settled
// (ADR-0005).
type Copy struct {
	Item work.WorkItem
	// FieldDefinitions maps each custom field key of Item to the definition it is written under in
	// the destination collection.
	FieldDefinitions map[string]shared.ID
}

// Move is everything a subtree move needs decided before it runs.
//
// The paths are passed rather than derived here, because deriving them is the domain's job: Placement and
// WorkItem.SubtreePathUnder produce them, and an adapter that built a path from parts would be a second
// place where the shape of a path is known (I-W2).
type Move struct {
	Item work.WorkItem
	// TargetParentID is the item it now sits under, or the zero identifier for the top level.
	TargetParentID shared.ID
	// CollectionID is where the whole subtree now lives. Unchanged for a move within one collection, and
	// written all the same: one statement either way is simpler than a statement with a branch.
	CollectionID shared.ID
	// OldPrefix and NewPrefix are the item's path before and after. Every descendant's path is its own
	// with the first swapped for the second.
	OldPrefix string
	NewPrefix string
	// DepthDelta is how far the whole subtree shifts.
	DepthDelta int
	OrderKey   string
	// BucketID is the column the moved item lands in, and empty for none. Decided by the use case
	// rather than kept from the row: a move to another collection takes the item away from the
	// board it was on, and a reference to a column of the collection it left would be one nothing
	// renders (I-W6).
	BucketID shared.ID
	// Level is the level the moved item stands on where it arrives; its descendants keep theirs.
	Level     string
	UpdatedAt time.Time
	// ExpectedVersion locks the moved item's own row. Zero means the caller read no version.
	ExpectedVersion int
}

// HubCollections reads the collections a hub's figure counts (UC-WRK-29): of each hub named, at
// most perHub of those neither trashed nor archived, in their manual order, keyed by hub. A caller
// that asks for one more than it counts tells from the answer that a hub holds more. Like List, it
// judges no permission.
type HubCollections interface {
	CollectionsOfHubs(ctx context.Context, hubIDs []shared.ID, perHub int) (map[shared.ID][]work.Container, error)
}

// Containers stores hubs and collections.
type Containers interface {
	// Find returns the container, or ErrNotFound if it does not exist *for this tenant*. The two
	// cases are deliberately one answer: telling a caller that an identifier exists elsewhere
	// would confirm the existence of another tenant's data (multi-tenancy.md §2).
	Find(ctx context.Context, id shared.ID) (work.Container, error)

	// List returns one page of one level, in the containers' manual order.
	//
	// It reports what the tenant has, and judges no further than the query asks: whether the actor
	// may see a given container is decided in the application layer, which is the only place
	// authorisation happens (ADR-0005). A repository that filtered by permission would be a second
	// place for that rule to be wrong.
	List(ctx context.Context, query ContainerQuery) (ContainerPage, error)

	// LastOrderKey returns the highest rank among the containers directly under parentID, or the
	// empty string when there are none. An empty parentID means the hubs, which sit under nothing.
	//
	// Trashed containers count. Their rank is still occupied - a restore has to land where it
	// was, and reusing the key would put two containers in the same place.
	LastOrderKey(ctx context.Context, parentID shared.ID) (string, error)

	// Insert writes a new container.
	//
	// A name that is already taken at this level comes back as a conflict with the detail code
	// `containers.name_taken`, translated from the unique index rather than checked beforehand: a
	// check followed by an insert is two statements with a gap between them, and two requests
	// arriving in that gap both pass the check (multi-tenancy.md §2.1).
	//
	// It answers the container as stored: the store gives a collection its handle (ADR-0094).
	Insert(ctx context.Context, container work.Container) (work.Container, error)

	// SetAttributes writes a container's own descriptive fields - what RenameContainer may change -
	// or reports a version conflict.
	//
	// The whole container is passed rather than the fields that moved, for the reason Items.SetAttributes
	// takes the whole item: the decision about what the row should say has already been taken, and an
	// adapter handed a list of changes would have to apply them a second time. A name already taken at
	// this level comes back as `containers.name_taken`, from the same index an insert fails on.
	SetAttributes(ctx context.Context, container work.Container, expectedVersion int) error

	// SetPolicies writes a collection's policies, or reports a version conflict. One key of the
	// document is written and the rest is left alone - the others have use cases of their own.
	SetPolicies(ctx context.Context, container work.Container, expectedVersion int) error

	// SetPrivate writes whether a hub is private, or reports a version conflict.
	SetPrivate(ctx context.Context, container work.Container, expectedVersion int) error

	// SetArchived writes the container's own archive stamp, set or cleared, or reports a version
	// conflict.
	//
	// One row, whatever sits below it. A collection inherits an archived hub's state through the read
	// rather than through a stamp of its own (I-C3), which is what lets unarchiving restore exactly
	// what the archiving covered.
	SetArchived(ctx context.Context, container work.Container, expectedVersion int) error

	// TrashSubtree moves a hub or a collection and everything under it into the trash under one
	// batch, and reports what went with it.
	//
	// One method rather than several, for the reason MoveSubtree is one: the statements behind it
	// must not be separable. A hub in the trash whose collections are still live is a tree that
	// does not describe itself, and a collection in the trash whose items are not is a deletion
	// that a restore could not reverse (I-C2). A row already in the trash from an earlier deletion
	// keeps that deletion and is not in the answer.
	TrashSubtree(ctx context.Context, trash ContainerTrash) (Cascade, error)

	// RestoreBatch takes one deletion back out of the trash, whole, and reports what came back.
	//
	// Keyed on the batch and not on the subtree, which is what makes a restore exactly reverse the
	// deletion it undoes: a younger, separate deletion inside the same subtree stays in the trash.
	RestoreBatch(ctx context.Context, restore ContainerTrash) (Cascade, error)

	// SetPlacement writes where a collection sits and how it ranks there, or reports a version
	// conflict. The whole of what a move changes: a container tree is two deep, so nothing below it
	// has to follow.
	SetPlacement(ctx context.Context, container work.Container, expectedVersion int) error

	// SetRank writes how a container ranks within the level it is already in, or reports a version
	// conflict. The whole of what a reorder changes.
	//
	// Beside SetPlacement rather than folded into it: that one writes `parent_id` because a move
	// changes it, and a **hub** has none (I-C1) - so ranking a hub through the placement statement
	// passes an identifier that does not exist. The narrower method is also the truer one, because a
	// reorder must not claim to change a parent it leaves alone.
	SetRank(ctx context.Context, container work.Container, expectedVersion int) error

	// Neighbours returns the two ranks a position sits between at one container level: the container
	// to go before, and whatever sits below it.
	//
	// An empty parentID means the hub level. An empty beforeID means the end of the level. Both bounds
	// come back as the empty string when there is nothing there, which is what the ordering service
	// reads as "no bound". The moving container is excluded from its own level - reordering within a
	// level would otherwise measure a position against the rank it is leaving.
	Neighbours(ctx context.Context, parentID, beforeID, movingID shared.ID) (previous, next string, err error)
}

// AnchorKind says what a query is anchored to. The three shapes need three different scope
// predicates, and which one applies is something the use case has already established: it read the
// container or the item in order to ask the permission question about it.
type AnchorKind string

const (
	// AnchorTenant is everything the transaction can see, which is one tenant's entries and only
	// those (ADR-0010). The unanchored read, and the only one: a search is the one question that
	// is asked of a workspace rather than of a place in it, and the answer is narrowed to what the
	// actor may see rather than refused (view.Search).
	AnchorTenant AnchorKind = "TENANT"
	// AnchorHub is a whole hub: everything in every collection under it.
	AnchorHub AnchorKind = "HUB"
	// AnchorCollection is one collection.
	AnchorCollection AnchorKind = "COLLECTION"
	// AnchorItem is one entry, and with descendants its subtree.
	AnchorItem AnchorKind = "ITEM"
	// AnchorCollections is a set of collections the use case decided the actor reads: a summary
	// across the workspace, narrowed inside the statement rather than row by row.
	AnchorCollections AnchorKind = "COLLECTIONS"
)

// Anchor is the resolved scope of a query.
//
// Resolved rather than repeated: view.Scope says what the client asked for, and this says what the
// use case found when it looked - which collection, which path, whether the container was a hub.
// An adapter that worked it out for itself would read the same rows a second time, and would be a
// second place where "what a hub contains" is decided.
type Anchor struct {
	Kind AnchorKind
	// CollectionID is the collection to look in, for a collection or an item anchor.
	CollectionID shared.ID
	// HubID is the hub, for a hub anchor.
	HubID shared.ID
	// ItemID is the entry, for an item anchor.
	ItemID shared.ID
	// CollectionIDs are the collections, for a collections anchor. Empty is no entry at all.
	CollectionIDs []shared.ID
	// ItemIDs are entries a collections anchor reaches besides its collections: those shared with
	// the actor alone, in a collection they do not read.
	ItemIDs []shared.ID
	// PathPrefix is that entry's own path, which every row of its subtree begins with (I-W2).
	PathPrefix string
	// IncludeDescendants searches the subtree rather than one level below the anchor.
	IncludeDescendants bool
}

// ItemSearch is one query as the adapter receives it: the validated request and its resolved
// anchor.
type ItemSearch struct {
	Anchor Anchor
	Spec   view.Spec
	// Language is the tag the query's own words are read under - the searcher's, resolved by the
	// use case, and empty for a caller whose language nothing said.
	//
	// The searcher's rather than the entry's, and the difference is the whole reason it is here.
	// An entry's document is built under the configuration its own language names (ADR-0034), and
	// a query parsed per row would be exact and unindexable: an index scan needs the query to be
	// one value for the whole scan. So the words are parsed under the searcher's configuration and
	// under `simple`, which is two constants and two index scans.
	Language string
	// RestrictTo narrows the answer to a named set of entries, or to all of them when it is empty -
	// the read half of the share rule, exactly as ItemQuery carries it for the plain level list.
	RestrictTo []shared.ID
	// RaisedFrom narrows the answer to the entries a portal organisation raised (UC-SVC-11 check
	// 3), nil for no such narrowing. The domains are joined in the query, not read as a list of
	// accounts first, so no organisation is cut short however many people it has.
	RaisedFrom *Raisers
}

// ItemCounter counts what a query keeps, and how many of those a second filter keeps too, in one
// pass that reads no row (UC-SVC-03 check 10: a queue's count and how many of it are at risk).
type ItemCounter interface {
	CountWithin(ctx context.Context, search ItemSearch, within view.Node) (ItemCount, error)
}

// ItemCount is CountWithin's answer. Uncounted says the count outlasted its budget, as
// ItemQueryResult.Uncounted does; neither number is meaningful then.
type ItemCount struct {
	Total     int
	Within    int
	Uncounted bool
}

// Raisers is an organisation as a portal list asks for it: the active people whose address is at
// one of the domains, and the asking account whatever its state.
type Raisers struct {
	Account shared.ID
	Domains []string
}

// TextSearch is one full-text search as the adapter receives it: the validated request, its
// resolved scope, and the narrowing the use case decided.
type TextSearch struct {
	Anchor  Anchor
	Request view.Search
	// RestrictTo narrows the answer to a named set of entries, or to all of them when it is empty -
	// the read half of the share rule, exactly as ItemSearch carries it for the query language.
	RestrictTo []shared.ID
	// Meaning is the query embedded, and empty whenever the search is lexical (ADR-0050).
	//
	// It arrives already computed rather than being fetched here, and that is the seam: the
	// application layer decides whether a provider could be asked and what to do when it could not,
	// and the repository is handed either a vector or nothing. A repository that called a provider
	// would be one that could fail a search because somebody else's machine was slow.
	Meaning []float32
	// MeaningModel is the model that produced Meaning, and the only rows the vector is compared
	// with are the ones that name it. Vectors from two models are not comparable (ADR-0049
	// decision 4), and between a reconfiguration and the end of the re-embedding pass the table
	// holds both: without this a query from the new model would be ranked against rows from the
	// old one, and the semantic half of the ranking would be noise. An entry embedded under another
	// name is found by its words alone until the pass reaches it - the degradation for an entry not
	// yet embedded (ai-first.md §2), applied to one whose vector no longer counts.
	MeaningModel string
}

// ItemHit is one entry a search found: the entry, where it sits, and how well it matched.
//
// The hub travels with it for the reason it travels with a trash entry: the search spans hubs, so
// the permission has to be asked about each row's place in the tree, and a membership held at a
// hub applies downwards (domain-model.md §3.2). Reading it back per row afterwards would be one
// query per collection in the page.
type ItemHit struct {
	Item  work.WorkItem
	HubID shared.ID
	// Rank is what `ts_rank_cd` answered, and it is the order rather than a number anybody reads:
	// it is comparable inside one result set and means nothing outside it. It is on the hit
	// because the cursor is a keyset over it - a walk that lost it could not continue.
	Rank float32
	// ByMeaning marks a hit none of the words found: it is on the page because its meaning is
	// near the query's. A reader is told so, or an entry without any of their words looks wrong.
	ByMeaning bool
}

// ItemHitPage is one page of a search, in rank order.
type ItemHitPage struct {
	Hits []ItemHit
	Info PageInfo
}

// ItemGroup is one column of a grouped result: the entries that share a value of the grouping
// field, with a walk of their own.
type ItemGroup struct {
	// Key is the shared value, rendered as text - an identifier, an item type, a boolean.
	Key string
	// Absent marks the one group whose entries have no value at all: the entries on no board
	// column, for instance. It is a group rather than an omission, because a board draws it.
	Absent bool
	Items  []work.WorkItem
	Info   PageInfo
	// Total is how many entries the group holds altogether, with an exact count asked for.
	Total int
}

// ItemQueryResult is what a query answers: rows, or groups of rows, and a total when one was
// asked for.
//
// One type for both shapes rather than two methods, because they are one question with one filter
// and one permission check - and because a client that switched between them would otherwise be
// switching between two code paths that have to stay in step.
type ItemQueryResult struct {
	Items []work.WorkItem
	// Ancestors are the kept rows' ancestors a query with WithAncestors answers beside them; the
	// use case reads them, never the statement.
	Ancestors []work.WorkItem
	Info      PageInfo
	Groups    []ItemGroup
	// GroupsInfo is the walk over the groups themselves where they come in pages
	// (view.GroupBy.Paged); zero for every other result.
	GroupsInfo PageInfo
	// Week is the week a grouping by due_bucket is cut by; nil for every other result.
	Week *view.DueWeek
	// Total is the size of the whole result, and is meaningful only when the query asked for an
	// exact count.
	Total int
	// Uncounted says an exact count was asked for and not answered, because counting took longer
	// than its budget; the rows are answered all the same, and no Total is meaningful.
	Uncounted bool
}

// Items stores work items: tasks, work packages, and activities.
//
// One repository for all three levels, because they are one aggregate (ADR-0006). A repository
// per level would be three sets of the same five queries, and the cross-tenant test would have to
// be written three times to prove the same thing.
// DueAnnouncements is the scheduling scan's slice of the entries.
//
// Its own interface rather than three more methods on Items, for the reason the notification
// consumer declares slices of what it reads: what the firing pass may do to the work management
// context is visible in one place - it claims what a deadline has made true, and it cannot write
// an entry, complete one or read anybody's notes. The same repository serves it.
type DueAnnouncements interface {
	// ClaimDueSoon takes the open entries whose due date has come within the lead, stamping each
	// as announced in the same statement - which is what makes the announcement exactly-once
	// across two leaders and a retried job.
	ClaimDueSoon(ctx context.Context, now, threshold time.Time, limit int) ([]DueAnnouncement, error)

	// ClaimOverdue does the same for the deadline itself: open entries whose date has passed with
	// the work not done.
	ClaimOverdue(ctx context.Context, now time.Time, limit int) ([]DueAnnouncement, error)

	// NextDueAnnouncement answers when the tenant next owes one of the two announcements, or nil
	// when it owes none.
	NextDueAnnouncement(ctx context.Context, lead time.Duration) (*time.Time, error)
}

// DueAnnouncement is one entry a scheduling scan has claimed: what the announcement is about, and
// the due date it is about.
//
// Four fields rather than the aggregate, because that is what the scan reads and what the event
// carries. Reading the whole entry to announce its deadline would put the title, the notes and the
// custom fields through a pass that must not carry any of them.
type DueAnnouncement struct {
	ItemID       shared.ID
	TenantID     shared.ID
	CollectionID shared.ID
	Due          work.DueDate
}

// ItemBatch reads many entries in one statement.
//
// Its own interface rather than a method on Items: one reader needs it - the retention sweep, which
// judges a page of candidates against a condition naming `item` (data-retention.md §5) - and every
// double of Items would otherwise carry a method nothing it serves calls.
type ItemBatch interface {
	// FindMany answers the entries of this tenant among ids, as Find reports each - trashed and
	// archived ones included - in no particular order. An identifier that names nothing here,
	// another tenant's included, is absent from the answer rather than an error.
	FindMany(ctx context.Context, ids []shared.ID) ([]work.WorkItem, error)
}

// EntryWalk walks the live entries of a collection, or of the whole workspace, in identifier order:
// filling a new CALCULATED field on the entries defined before it. Its own interface for
// ItemBatch's reason.
type EntryWalk interface {
	// IDsAfter answers up to limit live entries after the cursor (zero for the first), of the
	// collection or, for a zero collection, of every collection.
	IDsAfter(ctx context.Context, collectionID, after shared.ID, limit int) ([]shared.ID, error)
}

// ItemLevels writes an entry's level and reads the levels below it, each an effective level key
// (WorkItem.EffectiveLevel): what changeEntryLevel and a move to another place judge (D-7). Its
// own interface for ItemBatch's reason: only those two need it. Like Items, it judges nothing,
// and an entry of another tenant is not there (row level security).
type ItemLevels interface {
	// SetLevel writes item.Level and item.BucketID, the column it stands in with it, or reports a
	// version conflict.
	SetLevel(ctx context.Context, item work.WorkItem, expectedVersion int) error
	// ChildLevels answers the levels of the entry's children, trashed ones included, each once.
	ChildLevels(ctx context.Context, parentID shared.ID) ([]string, error)
	// SubtreeShape answers the shape below item, trashed entries included, item standing on
	// level: what a move judges the subtree by (service.Hierarchy.Carries).
	SubtreeShape(ctx context.Context, item work.WorkItem, level string) (work.Subtree, error)
	// PartLevels answers the level of the entry's parent in another place, empty for none, and
	// the levels of the parts naming it, each once: what a change of its level is ranked against.
	PartLevels(ctx context.Context, itemID shared.ID) (partOf string, parts []string, err error)
}

// LevelEntries counts, judges and moves the live entries of one level in one collection: what a
// ladder change that leaves the level out does with them (L-8, Hide or Move to). Levels are
// effective keys (WorkItem.EffectiveLevel). Its own interface for ItemBatch's reason: only the
// structure write needs it. Like Items, it judges nothing, and an entry of another tenant is not
// there (row level security).
type LevelEntries interface {
	// CountLevelInCollection answers, per level, the collection's live entries and how many of
	// them have a live entry below.
	CountLevelInCollection(ctx context.Context, collectionID shared.ID) ([]LevelCount, error)
	// LevelLinksInCollection answers what the live entries of level, of shape, are linked to.
	LevelLinksInCollection(ctx context.Context, collectionID shared.ID, shape work.ItemType, level string) (work.LevelLinks, error)
	// LevelRunInCollection answers the longest chain of live entries of shape, parent to child,
	// standing on one of the landing levels, among the chains holding an entry of a moving level.
	LevelRunInCollection(ctx context.Context, collectionID shared.ID, shape work.ItemType, landing, moving []string) (int, error)
	// MoveLevelEntries moves at most limit of those entries to level to and answers which moved;
	// fewer than limit means none is left.
	MoveLevelEntries(ctx context.Context, collectionID shared.ID, shape work.ItemType, from, to string, limit int, at time.Time) ([]shared.ID, error)
}

// LevelCount is one level's live entries in a collection.
type LevelCount struct {
	Shape        work.ItemType
	Level        string
	Entries      int
	WithChildren int
}

// ItemParts writes and reads an entry's parent in another place (work_item.part_of_id, UC-WRK-48)
// and counts an entry's progress. Its own interface for ItemBatch's reason. Like Items, it judges
// nothing, and an entry of another tenant is not there (row level security).
type ItemParts interface {
	// Lock holds the entry's row until the transaction ends.
	Lock(ctx context.Context, itemID shared.ID) error
	// Chain walks upwards from an entry, itself first, each step to its tree parent or else its
	// parent in another place, at most work.MaxPartOfChain entries; ended reports that the walk
	// reached the top.
	Chain(ctx context.Context, from shared.ID) (chain []shared.ID, ended bool, err error)
	// SetPartOf writes item.PartOf alone (zero clears it), or reports a version conflict - also
	// where the entry has a tree parent and PartOf is set.
	SetPartOf(ctx context.Context, item work.WorkItem, expectedVersion int) error
	// ChildProgress counts each entry's children, neither archived nor trashed; readable, where not
	// nil, bounds the children counted. An entry without children is absent.
	ChildProgress(ctx context.Context, ids, readable []shared.ID) (map[shared.ID]work.Progress, error)
	// PartProgress counts the parts naming each entry, neither archived nor trashed, per
	// collection they live in.
	PartProgress(ctx context.Context, ids []shared.ID) ([]PartCount, error)
	// ListParts answers a page of the parts naming parentID in the collections named, neither
	// archived nor trashed, in their order.
	ListParts(ctx context.Context, parentID shared.ID, collections []shared.ID, page Page) (ItemPage, error)
}

// DescendantFigure is what the entries below one entry hold together (data.md §8.2): over the first
// view.MaxRollupDescendants of them in tree order. Keys holds the figures of each custom field
// asked that something below holds; a date nothing below holds is nil.
type DescendantFigure struct {
	Truncated                          bool
	Keys                               map[string]KeyFigure
	StartMin, StartMax, DueMin, DueMax *time.Time
}

// KeyFigure is one custom field's sum and bounds below an entry, each a decimal as the database
// spells it, so that an amount keeps its digits.
type KeyFigure struct {
	Sum, Min, Max *string
}

// ItemFigures adds up what lies below entries in the tree. Its own interface for ItemBatch's
// reason; like Items, it judges nothing.
type ItemFigures interface {
	// DescendantFigures answers, for each of ids, the figures over the entries below it, neither
	// archived nor trashed, that lie in one of the whole collections or are among readable, in one
	// statement. keys are the custom fields the sums and their bounds read, none for the dates
	// alone. An entry with nothing below it is absent.
	DescendantFigures(ctx context.Context, ids, whole, readable []shared.ID, keys []string) (map[shared.ID]DescendantFigure, error)
}

// PartsOfPurged clears the parent in another place of every part naming an entry about to be
// removed for good, before the removal and in its transaction (data.md §4.3). Its own interface:
// only the purge needs it.
type PartsOfPurged interface {
	// ClearPartsOfPurged clears it on the parts naming any of ids, the ids themselves left out,
	// and answers each part cleared with the parent it had.
	ClearPartsOfPurged(ctx context.Context, ids []shared.ID, at time.Time) ([]ClearedPart, error)
}

// ClearedPart is a part whose parent in another place was cleared before that parent went.
type ClearedPart struct {
	ID  shared.ID
	Was shared.ID
}

// PartCount is how many parts of one entry live in one collection, and how many are done.
type PartCount struct {
	PartOf       shared.ID
	CollectionID shared.ID
	Progress     work.Progress
}

// ItemTypes answers the type of each entry among ids: the levels above an entry, which decide
// whether its collection hides it (domain-model.md §2). An identifier this tenant does not hold,
// another tenant's included, is absent from the answer rather than an error.
//
// Its own interface rather than a method on Items, for ItemBatch's reason: only the hidden rule
// needs it.
type ItemTypes interface {
	TypesOf(ctx context.Context, ids []shared.ID) (map[shared.ID]work.ItemType, error)
	// EntriesBelow answers the live entries under each entry among ids, grouped by the types met
	// from just under it down to each one; an entry with nothing below is absent.
	EntriesBelow(ctx context.Context, ids []shared.ID) ([]EntriesBelow, error)
}

// EntriesBelow is a number of live entries under one entry, every one of which has the types Seen
// on its way down (its own included) and no other.
type EntriesBelow struct {
	Under   shared.ID
	Seen    []work.ItemType
	Entries int
}

// EntryShape is one live entry as a preview of a structure change counts it: where it sits, its
// type and level (empty for the shape's system level), and the capabilities it holds a value
// for - never a value.
type EntryShape struct {
	ID           shared.ID
	CollectionID shared.ID
	Type         work.ItemType
	Level        string
	Path         string
	Holds        []work.Capability
}

// EntryShapes answers the live entries of collections, at most limit of them, ordered by
// collection and depth. Its own interface for ItemTypes' reason: only the preview needs it.
type EntryShapes interface {
	ShapesIn(ctx context.Context, collectionIDs []shared.ID, limit int) ([]EntryShape, error)
}

// Flattening is one entry made a top-level entry of another type: Item as it is after, with
// its old path and how far its depth moved, for the trashed entries still under it.
type Flattening struct {
	Item            work.WorkItem
	OldPath         string
	DepthDelta      int
	ExpectedVersion int
}

// ItemFlattener writes a flattening (UC-WRK-24 check 6): the only write that changes an entry's
// type, and so its own interface - a move never does.
type ItemFlattener interface {
	Flatten(ctx context.Context, flattening Flattening) error
}

type Items interface {
	// Find returns the item, or ErrNotFound if it does not exist *for this tenant*. Trashed and
	// archived items come back as they are stored: whether one may take children is the domain's
	// question, and hiding a trashed item here would turn "it is in the trash" into "it does not
	// exist" (I-W4).
	Find(ctx context.Context, id shared.ID) (work.WorkItem, error)

	// FindByCalendarUID returns the item a calendar client's UID names, or ErrNotFound if no entry
	// of this tenant carries it (offline-sync.md §4.2). The same answer for the trash and the
	// archive as Find, for the same reason: the tree decides what an address it cannot show means,
	// and "gone" is a different thing from "free".
	FindByCalendarUID(ctx context.Context, uid string) (work.WorkItem, error)

	// List returns one page of one level of one collection, in the items' manual order.
	//
	// Trashed items are never in it, and archived ones only when asked - unlike Find, which reports
	// both as they are stored. The difference is not an inconsistency: Find answers "what is this
	// item", where the lifecycle state is the answer, and List answers "what is in this level", where
	// a trashed item is not.
	List(ctx context.Context, query ItemQuery) (ItemPage, error)

	// ChildCompletion counts the children of one item and how many of them are done - the two numbers
	// the roll-up decides from (I-W5).
	//
	// A summary rather than the children, because the question is one boolean: is anything still open
	// down there. Trashed children are not counted, archived ones are; the reasoning is at
	// work.ChildCompletion, and it lives there rather than here because it is a rule about what
	// "children" means and not about how they are stored.
	ChildCompletion(ctx context.Context, parentID shared.ID) (work.ChildCompletion, error)

	// SetCompletion writes an item's completion, or reports a version conflict.
	//
	// The expected version is passed rather than read off the item, for the reason UpdateGroup's is: the
	// caller knows which version it decided against, and an update that re-read the row would overwrite
	// whoever moved it in between (api-guidelines.md §5).
	SetCompletion(ctx context.Context, item work.WorkItem, expectedVersion int) error

	// SetAttributes writes an item's own fields - what UpdateWorkItem may change - or reports a version
	// conflict.
	//
	// The whole item is passed rather than the fields that moved, because the decision about what the row
	// should say has already been taken: the use case read the item, applied the update and refused what
	// the capability profile does not allow. An adapter handed a list of changes would have to apply them
	// a second time, which is the second place for that rule to be wrong (ADR-0005).
	SetAttributes(ctx context.Context, item work.WorkItem, expectedVersion int) error
	// Neighbours returns the two ranks a position sits between at one level: the item to go before, and
	// whatever sits below it.
	//
	// An empty beforeID means the end of the level. Both bounds come back as the empty string when there
	// is nothing there, which is what the ordering service reads as "no bound". The moving item is
	// excluded from its own level - reordering within a level would otherwise measure a position against
	// the rank the item is leaving.
	Neighbours(ctx context.Context, level Level, beforeID, movingID shared.ID) (previous, next string, err error)

	// SetOrderKey writes a new rank and the column for one item, or reports a version conflict. The
	// whole of what a reorder changes: a card dragged to another column of its board keeps its level.
	SetOrderKey(ctx context.Context, item work.WorkItem, expectedVersion int) error

	// SetAssignee writes the one person an entry is on, set or cleared, or reports a version
	// conflict.
	//
	// Its own method rather than a field of SetAttributes, for the reason SetCompletion is its own:
	// an assignment is one decision about one field, and writing it through the statement that also
	// writes the title would make handing an entry to somebody spend the version of a rename nobody
	// asked for. Whether that account may be assigned is decided before this runs (ADR-0005).
	SetAssignee(ctx context.Context, item work.WorkItem, expectedVersion int) error

	// CountOpenByAssignee counts the open entries each of the given accounts carries, tenant-wide
	// - LEAST_LOADED's material (domain-model.md §3.6). An account with no open entry is absent
	// from the answer, and the caller reads an absent key as zero.
	CountOpenByAssignee(ctx context.Context, accounts []shared.ID) (map[shared.ID]int, error)

	// SetCustomField writes one key of the entry's custom field document, or reports a version
	// conflict. Its own method for the reason SetCover is: one decision about one column, never
	// spending a rename's version.
	//
	// One key rather than the whole document, and that is a data-safety rule as much as a merge
	// one. The stored document may hold values whose definitions were deleted - visible to no
	// read, but kept - and a write that replaced it with what a read answered would erase
	// them. The item carries the wanted state; what is written is the one key, taken from it: a
	// present key is set, an absent one removed. The version predicate is what makes two devices
	// writing two different keys resolve rather than overwrite (offline-sync.md §4.2).
	//
	// The definition's identity travels with the value: a read shows a value only while exactly
	// that definition lives, which is what keeps a deleted-and-recreated key from resurrecting
	// what the old one held.
	SetCustomField(
		ctx context.Context, item work.WorkItem, key string, definitionID shared.ID,
		expectedVersion int,
	) error

	// SetCover writes the cover, set or cleared, or reports a version conflict. Its own method
	// for the reason SetAssignee is: one decision about one field, never spending a rename's
	// version.
	SetCover(ctx context.Context, item work.WorkItem, expectedVersion int) error

	// SetDueDate writes the due trio, set or cleared whole, or reports a version conflict. Its
	// own method for the reason SetAssignee is: one decision about one date, never spending a
	// rename's version. The three columns travel together because none of them means anything
	// alone (i18n-l10n.md §4).
	SetDueDate(ctx context.Context, item work.WorkItem, expectedVersion int) error

	// MoveSubtree rewrites where an item and everything below it sits, drops the references the
	// destination cannot resolve, and returns how many rows it touched together with what was lost.
	//
	// One method rather than several, because the statements behind it must not be separable: an
	// item whose parent moved and whose subtree's paths did not is a tree that no longer describes
	// itself (I-W2), and one that kept a label of the collection it left is a reference nothing
	// renders (I-W6). The count is the size of the subtree, which the event reports so that a
	// client knows how much of its own copy to rewrite; the losses are what the answer names, since
	// I-W6 asks for them to be reported rather than discovered.
	MoveSubtree(ctx context.Context, move Move) (int, []work.DroppedReference, error)

	// LastOrderKey returns the highest rank among the siblings of a new item, or the empty string
	// when there are none. The siblings are the items with the same parent inside the same
	// collection; an empty parentID means those directly under the collection.
	//
	// Trashed items count, for the reason they count for containers: their rank is still
	// occupied, a restore has to land where it was, and reusing the key would put two items in
	// the same place.
	LastOrderKey(ctx context.Context, collectionID, parentID shared.ID) (string, error)

	// Insert writes a new item and answers it as stored: the store draws its number in the
	// collection (ADR-0094).
	Insert(ctx context.Context, item work.WorkItem) (work.WorkItem, error)

	// Subtree returns everything below one entry, the entry itself excluded, parents before their
	// children - so that one pass over the rows always meets an entry after the one it hangs from,
	// which is what lets a copy carry its mapping from old identifier to new one forwards.
	//
	// Trashed rows are not in it: they are on their way out, and a copy carrying them would put
	// back what somebody deleted. Archived ones are, because being put away is a place rather than
	// a deletion.
	//
	// The limit is a bound rather than a page, and it is the caller's: a duplication is one
	// transaction, so a subtree bigger than the caller is willing to write in one is refused rather
	// than copied halfway. One row beyond the limit comes back when there is one, which is how the
	// caller tells "as large as allowed" from "larger than allowed".
	Subtree(ctx context.Context, item work.WorkItem, limit int) ([]work.WorkItem, error)

	// InsertCopy writes a new entry that carries another one's description: its title and notes,
	// the column and the person it was on, its cover and its custom field values.
	//
	// Its own method rather than more fields on Insert, because the two write different things. A
	// create writes what its use case owns and leaves the rest for the use case that owns it; a
	// copy writes what another row already carries, at once, because there is nothing to decide
	// about it a second time and writing it through five more statements would spend five versions
	// on an entry a moment old.
	//
	// What it does not carry is the completion - which names a person and a moment, and would be a
	// false record on an entry that person never touched - and the deletion stamps. The archive
	// stamp travels, so that an entry put away below the copied one is not silently brought back.
	InsertCopy(ctx context.Context, duplicate Copy) error

	// SetArchived writes an item's archive stamp, set or cleared, or reports a version conflict.
	//
	// One row, whatever sits below it. Archiving is a decision about one entry: a work package
	// under an archived task stays writable, because an item's children are entries in their own
	// right rather than a level of the structure - which is what makes this different from I-C3.
	SetArchived(ctx context.Context, item work.WorkItem, expectedVersion int) error

	// TrashSubtree moves an item and everything under it into the trash under one batch, and
	// reports how many rows went, the item included.
	//
	// A descendant already in the trash from an earlier deletion keeps that deletion and is not
	// counted: adopting it would restart its retention period and make a restore of this batch
	// bring back something nobody deleted this time (I-C2).
	TrashSubtree(ctx context.Context, trash ItemTrash) (int, error)

	// RestoreBatch takes one deletion back out of the trash, whole, and reports how many rows came
	// back. It serves a container's deletion as well as an item's: the items of a trashed
	// collection carry the container's batch.
	RestoreBatch(ctx context.Context, restore ItemTrash) (int, error)

	// Query answers the query language: an arbitrary filter over one anchored scope, sorted,
	// paged, and optionally grouped (api-guidelines.md §3).
	//
	// The only method here whose statement is not written in advance, and the reason ADR-0026
	// exists. What arrives has been through the grammar in core/domain/model/view, so every field
	// and every operator in it is one this installation declared; the adapter still emits nothing
	// but constants of its own and binds every value as a parameter.
	//
	// It judges no further than the query asks, as List does: whether the actor may see the scope
	// is decided in the application layer, once, before this runs (ADR-0005).
	Query(ctx context.Context, search ItemSearch) (ItemQueryResult, error)
}

// Buckets stores the columns of a collection's board.
//
// Its own repository rather than methods on Containers: a bucket is its own row with its own
// version and its own uniqueness, and the collection it belongs to is a foreign key rather than an
// aggregate boundary. Which is also why deleting one is not a cascade - MoveItems is what a
// deleted column owes its items, and it is a decision the use case takes rather than the schema.
type Buckets interface {
	// Find returns the bucket, or ErrNotFound if it does not exist *for this tenant*. Deleted
	// buckets come back as they are stored: what that state means is the domain's question, and
	// hiding a deleted bucket here would turn "it has been deleted" into "it never existed".
	Find(ctx context.Context, id shared.ID) (work.Bucket, error)

	// List returns a collection's board, left to right, deleted columns left out.
	//
	// Not paged, unlike the container and item lists: a board has as many columns as fit on a
	// screen, and the contract returns a plain array (api-guidelines.md §2).
	List(ctx context.Context, collectionID shared.ID) ([]work.Bucket, error)

	// LastOrderKey returns the highest rank among the collection's buckets, or the empty string
	// when it has none. Deleted buckets count - their rank is still occupied, and reusing the key
	// would put two columns in the same place.
	LastOrderKey(ctx context.Context, collectionID shared.ID) (string, error)

	// Insert writes a new bucket. A name already taken in this collection comes back as a conflict
	// with the detail code `buckets.name_taken`, translated from the unique index rather than
	// checked beforehand: a check followed by an insert is two statements with a gap between them,
	// and two requests arriving in that gap both pass the check (multi-tenancy.md §2.1).
	Insert(ctx context.Context, bucket work.Bucket) error

	// SetAttributes writes a bucket's own fields, or reports a version conflict.
	SetAttributes(ctx context.Context, bucket work.Bucket, expectedVersion int) error

	// SetOrderKey writes a new rank for one bucket, or reports a version conflict. The whole of
	// what a reorder changes: a board is one level, so nothing below a column follows it.
	SetOrderKey(ctx context.Context, bucket work.Bucket, expectedVersion int) error

	// SetDeleted writes the bucket's deletion stamp, or reports a version conflict. A soft delete:
	// the row stays, so that a change log entry can still name it (offline-sync.md §7).
	SetDeleted(ctx context.Context, bucket work.Bucket, expectedVersion int) error

	// Neighbours returns the two ranks a position sits between on one board: the bucket to go
	// before, and whatever sits below it. An empty beforeID means the end of the board, and both
	// bounds come back as the empty string when there is nothing there. The moving bucket is
	// excluded from its own board - a reorder would otherwise measure a position against the rank
	// it is leaving.
	Neighbours(ctx context.Context, collectionID, beforeID, movingID shared.ID) (previous, next string, err error)

	// FirstOther returns the collection's leftmost remaining bucket, ignoring one: where a deleted
	// column's items go. ErrNotFound when the column being deleted was the last one, which is not
	// a failure - the items then carry no bucket, which is the state the collection was in before
	// anybody made a board.
	FirstOther(ctx context.Context, collectionID, excludedID shared.ID) (work.Bucket, error)

	// MoveItems moves every item out of one bucket and into another, and returns how many it
	// touched. A zero target takes them out of any bucket at all.
	//
	// One method rather than a read followed by a write per item: what a deleted column owes its
	// items is one statement, and a loop over them would be a transaction whose length depended on
	// how busy the column was.
	MoveItems(ctx context.Context, sourceID, targetID shared.ID, at time.Time) (int, error)
}

// BucketStatuses stores which statuses a board's columns show under a workflow (domain-model.md
// §3.5a): a status in at most one column per board, which the primary key holds.
type BucketStatuses interface {
	// List returns a board's mapping, left to right; a deleted column's rows are left out.
	List(ctx context.Context, collectionID shared.ID) ([]work.ColumnStatus, error)

	// Replace writes a board's whole mapping in place of the one it had; an empty mapping
	// clears it. A row naming a column of another board is refused as buckets.not_found.
	Replace(ctx context.Context, collectionID shared.ID, mapping []work.ColumnStatus) error

	// PlaceByStatus puts the entries of a collection's board level in one status into a column -
	// zero for none - and answers those whose column changed, each with its new version. Every
	// method here takes the board level as it is stored: empty for the system task (D-9).
	PlaceByStatus(ctx context.Context, collectionID shared.ID, level, status string, column shared.ID, at time.Time) ([]MovedEntry, error)

	// PlaceByCompletion puts the board level's entries without a status, of one completion and -
	// where from is given - in that column, into a column, and answers those it moved.
	PlaceByCompletion(ctx context.Context, collectionID shared.ID, level string, completed bool, from, column shared.ID, at time.Time) ([]MovedEntry, error)

	// CompleteInColumn completes the board level's open entries without a status standing in a
	// column, by the account and at the moment given, and answers those it completed.
	CompleteInColumn(ctx context.Context, collectionID shared.ID, level string, column, by shared.ID, at time.Time) ([]MovedEntry, error)

	// PlaceUnplaced puts the board level's entries without a status and without a column, of one
	// completion, into a column, and answers those it moved.
	PlaceUnplaced(ctx context.Context, collectionID shared.ID, level string, completed bool, column shared.ID, at time.Time) ([]MovedEntry, error)

	// Cells counts the board level's entries by status, column and completion, trashed ones
	// included.
	Cells(ctx context.Context, collectionID shared.ID, level string) ([]work.BoardCell, error)

	// SetStatusInColumn gives a status to the board level's entries without one standing in a
	// column - or, with no column, to those of one completion standing in none - and answers them.
	SetStatusInColumn(ctx context.Context, collectionID shared.ID, level string, column shared.ID, completed bool, status string, at time.Time) ([]MovedEntry, error)

	// The batches of a change of the board's level (contract.md §4): each writes at most limit
	// entries and answers them with the column each left. What a batch moved no longer matches,
	// so the next batch, or one retried after a failure, starts where the last committed one ended.

	// ClearBoardColumns takes the column off the collection's tasks on a level other than the
	// board level.
	ClearBoardColumns(ctx context.Context, collectionID shared.ID, level string, limit int, at time.Time) ([]MovedEntry, error)
	// PlaceByStatusBatch is PlaceByStatus in batches.
	PlaceByStatusBatch(ctx context.Context, collectionID shared.ID, level, status string, column shared.ID, limit int, at time.Time) ([]MovedEntry, error)
	// PlaceUnplacedBatch is PlaceUnplaced in batches.
	PlaceUnplacedBatch(ctx context.Context, collectionID shared.ID, level string, completed bool, column shared.ID, limit int, at time.Time) ([]MovedEntry, error)
}

// Labels stores a collection's vocabulary.
type Labels interface {
	// Find returns the label, or ErrNotFound if it does not exist *for this tenant*. Deleted
	// labels come back as they are stored, for the reason Buckets.Find returns deleted buckets.
	Find(ctx context.Context, id shared.ID) (work.Label, error)

	// List returns a collection's labels by name, deleted ones left out.
	List(ctx context.Context, collectionID shared.ID) ([]work.Label, error)

	// ListWithDeleted returns a collection's labels by name, deleted ones included with their
	// stamp, for a reader that offers to bring one back.
	ListWithDeleted(ctx context.Context, collectionID shared.ID) ([]work.Label, error)

	// Insert writes a new label. A name already taken in this collection comes back as
	// `labels.name_taken`, from the unique index.
	Insert(ctx context.Context, label work.Label) error

	// SetAttributes writes a label's own fields, or reports a version conflict.
	SetAttributes(ctx context.Context, label work.Label, expectedVersion int) error

	// SetDeleted writes the label's deletion stamp, or reports a version conflict. The rows saying
	// which items carry it stay: the read side filters on the label's own stamp, which is what
	// makes a deletion undoable without having to remember who wore it.
	SetDeleted(ctx context.Context, label work.Label, expectedVersion int) error

	// SetRestored clears the label's deletion stamp, or reports a version conflict. A name another
	// label has taken since comes back as `labels.name_taken`, from the unique index.
	SetRestored(ctx context.Context, label work.Label, expectedVersion int) error
}

// ItemTally is what an entry holds besides its own fields: its parts (direct children) and how many
// of them are done, the comments people wrote on it, and the files attached to it. What a card and
// a row count beside the title.
type ItemTally struct {
	Parts       int
	PartsDone   int
	Comments    int
	Attachments int
}

// ItemTallies counts what a page of entries holds, for `expand=counts`.
//
// One statement for the whole page, as ItemLabels.ListFor is, and for the same reason. Every entry
// asked about is in the answer, with zeros where it holds nothing: unlike a relation, a count of
// none is an answer.
type ItemTallies interface {
	TallyFor(ctx context.Context, itemIDs []shared.ID) (map[shared.ID]ItemTally, error)
}

// ItemAggregates summarises the entries a query keeps: a count and a function over one measure,
// per group and period (view.Aggregation). Its own interface rather than a method on Items, so the
// fakes of Items stay whole; the permission on the scope is decided before it runs (rule 2).
type ItemAggregates interface {
	Aggregate(ctx context.Context, search ItemSearch, aggregation view.Aggregation, timeZone string) (
		ItemAggregateResult, error)
	// UnavailableParents answers the parents in another place of the kept parts whose parent
	// stands in none of the readable collections, each once, in id order, at most limit: the
	// parents a summary by parent asks the reader about.
	UnavailableParents(ctx context.Context, search ItemSearch, readable []shared.ID, limit int) ([]shared.ID, error)
}

// ItemAggregateResult is the answer: its rows in the group's order, then the period's, and whether
// they were cut at view.MaxAggregateRows.
type ItemAggregateResult struct {
	Rows      []ItemAggregateRow
	Truncated bool
}

// ItemAggregateRow is one group in one period. Group is empty where nothing groups or the entry has
// no value; Period is the period's first day, `YYYY-MM-DD`, empty where nothing buckets; Value is
// the function's result as a decimal string, nil for a plain count or an empty measure.
type ItemAggregateRow struct {
	Group  string
	Period string
	Count  int64
	Value  *string
}

// ItemLabels stores which items carry which labels, and the tags that decide it after a merge.
//
// Two tables behind one interface, deliberately. `item_label` is the membership every read goes
// through, and `set_element` is the OR-set tag that survives an offline merge (offline-sync.md
// §4.2, §10). Writing one without the other is the failure mode: membership with no tag merges as
// last writer wins and loses a concurrent change, a tag with no membership is invisible to every
// read. So neither is separately callable.
type ItemLabels interface {
	// List returns the labels an item carries, deleted labels left out.
	List(ctx context.Context, itemID shared.ID) ([]shared.ID, error)

	// Add puts a label on an item and records the addition's tag. Adding one the item already
	// carries is the state the caller asked for and succeeds, writing a fresh tag.
	Add(ctx context.Context, itemID, labelID shared.ID, tag shared.HLC) error

	// Remove takes a label off an item, records the removal's tag, and reports whether the item
	// carried it at all. The tag is written either way: a device that removes something this
	// replica never saw added has still made a decision that another replica has to merge.
	Remove(ctx context.Context, itemID, labelID shared.ID, tag shared.HLC) (bool, error)

	// ListFor returns the labels a page of entries carries, keyed by entry: what `expand=labels`
	// needs. One query for the whole page, because one per entry is a round trip per row - which
	// is the cost that makes a relation nobody asked for expensive, and why it is asked for rather
	// than always included.
	//
	// An entry that carries none is absent from the map rather than present with an empty slice.
	// The caller writes the empty list, because the caller is the one that knows the page.
	ListFor(ctx context.Context, itemIDs []shared.ID) (map[shared.ID][]shared.ID, error)

	// Elements returns every tag of one item's label set: what a merge compares a client's tags
	// against.
	Elements(ctx context.Context, itemID shared.ID) ([]work.SetElement, error)
}

// ItemMembers stores which accounts an item carries, and the tags that decide it after a merge.
//
// The same two-tables-behind-one-interface as ItemLabels, and for the same reason: `item_member` is
// the membership every read goes through and `set_element` is the OR-set tag that survives an
// offline merge (offline-sync.md §4.2, §10). Writing one without the other is the failure mode -
// membership with no tag merges as last writer wins and loses a concurrent change, a tag with no
// membership is invisible to every read - so neither is separately callable.
//
// Its own interface rather than a second set of methods on ItemLabels. The two sets share their
// merge machinery and nothing else: a label belongs to a collection's vocabulary and an account to
// the tenant, and the questions asked before writing one are not the questions asked before writing
// the other.
type ItemMembers interface {
	// List returns the accounts an item carries.
	List(ctx context.Context, itemID shared.ID) ([]shared.ID, error)

	// Add puts an account on an item and records the addition's tag. Adding one the item already
	// carries is the state the caller asked for and succeeds, writing a fresh tag.
	Add(ctx context.Context, itemID, accountID shared.ID, tag shared.HLC) error

	// Remove takes an account off an item, records the removal's tag, and reports whether the item
	// carried it at all. The tag is written either way: a device that removes somebody this replica
	// never saw added has still made a decision that another replica has to merge.
	Remove(ctx context.Context, itemID, accountID shared.ID, tag shared.HLC) (bool, error)

	// Elements returns every tag of one item's member set: what a merge compares a client's tags
	// against.
	Elements(ctx context.Context, itemID shared.ID) ([]work.SetElement, error)
}

// CommentPage is one page of one entry's discussion, oldest first.
type CommentPage struct {
	Comments []work.Comment
	Info     PageInfo
}

// Comments stores the discussion beside the entries (domain-model.md §3.5).
//
// There is deliberately no hard delete here: a comment leaves as a tombstone through SetDeleted,
// and what removes the row is the deletion of the item it belongs to, through the foreign key -
// exactly as the history goes.
type Comments interface {
	// Find returns the comment, tombstone or not, or ErrNotFound if it does not exist *for this
	// tenant*. Whether a deleted comment may be changed is the domain's question, not a query's.
	Find(ctx context.Context, id shared.ID) (work.Comment, error)

	// List returns one page of one entry's comments, oldest first - a conversation reads top
	// down. Tombstones are in it; the reader serves them without their body.
	List(ctx context.Context, itemID shared.ID, page Page) (CommentPage, error)

	// Insert writes a new comment.
	Insert(ctx context.Context, comment work.Comment) error

	// SetBody writes the rewritten text and the edit stamp, or reports a version conflict. A
	// tombstone is never matched: an edit racing a deletion loses to it.
	SetBody(ctx context.Context, comment work.Comment, expectedVersion int) error

	// SetDeleted writes the tombstone, or reports a version conflict. Also never matches one
	// that is already a tombstone - the caller decides idempotence on what it read.
	//
	// keepText is a legal hold covering the comment (data-retention.md §4): the stored text stays
	// until the retention pass clears it, and no read serves it meanwhile - Find and List answer a
	// tombstone's body empty whatever is stored.
	SetDeleted(ctx context.Context, comment work.Comment, expectedVersion int, keepText bool) error
}

// Reminders stores the promises to say something about an entry at a particular moment.
//
// No page and no cursor: what one entry may carry is bounded where reminders are written, which is
// what makes the list one answer rather than a sequence of them. And no query about what is due -
// that is the scheduler's question, and it arrives with the task that fires them.
type Reminders interface {
	// Find returns the reminder, or ErrNotFound if it does not exist *for this tenant*.
	Find(ctx context.Context, id shared.ID) (work.Reminder, error)

	// ListForItem returns one entry's reminders, oldest first.
	ListForItem(ctx context.Context, itemID shared.ID) ([]work.Reminder, error)

	// ListPendingForItem returns the entry's reminders that are still waiting - what a moved due
	// date has to recompute.
	ListPendingForItem(ctx context.Context, itemID shared.ID) ([]work.Reminder, error)

	// CountForItem returns how many reminders the entry carries, for the bound the domain holds.
	// Read inside the writing transaction, so that two concurrent creations cannot both find room
	// for the last one.
	CountForItem(ctx context.Context, itemID shared.ID) (int, error)

	// Insert writes a new reminder.
	Insert(ctx context.Context, reminder work.Reminder) error

	// Update writes the edited fields and the moment they imply, or reports a version conflict. A
	// reminder that is no longer pending is never matched: one that fired while the edit was in
	// flight loses to the firing.
	Update(ctx context.Context, reminder work.Reminder, expectedVersion int) error

	// Reschedule writes a recomputed fire_at alone, spending no version and leaving no stamp: it
	// is derived from the entry's due date, so nobody edited the row.
	Reschedule(ctx context.Context, reminder work.Reminder) error

	// Delete removes the row, or reports a version conflict. A hard delete: what somebody deleted
	// is gone, and the tombstone offline clients need is the change log's (offline-sync.md §7).
	Delete(ctx context.Context, id shared.ID, expectedVersion int) error

	// ClaimDue takes the tenant's reminders whose moment has come, oldest first and at most limit
	// of them, locking the rows for the caller's transaction so that two overlapping passes take
	// disjoint sets.
	ClaimDue(ctx context.Context, now time.Time, limit int) ([]work.Reminder, error)

	// Settle moves a reminder out of PENDING and reports whether this caller was the one who did
	// it. False is not an error: somebody else fired it, and the caller writes nothing.
	Settle(ctx context.Context, id shared.ID, state work.ReminderState) (bool, error)

	// NextMoment answers when the tenant next owes a reminder, or nil when it owes none - which
	// is what lets the firing job finish instead of idling forever.
	NextMoment(ctx context.Context) (*time.Time, error)
}

// Recurrences stores the series beside the entries.
//
// Every method starts from the entry, because every route does: the rule is a sub-resource of the
// entry it repeats, and one entry has at most one (the unique index in migration 0028 is what
// makes "at most one" true of the table rather than of a writer).
type Recurrences interface {
	// FindForItem returns the entry's series, or ErrNotFound when it has none *in this tenant*.
	FindForItem(ctx context.Context, itemID shared.ID) (work.RecurrenceRule, error)

	// Insert writes a new series and points the entry at it.
	Insert(ctx context.Context, rule work.RecurrenceRule) error

	// Update writes the whole document under the optimistic lock, or reports a version conflict.
	Update(ctx context.Context, rule work.RecurrenceRule, expectedVersion int) error

	// Delete removes the series and clears the entry's pointer, or reports a version conflict.
	// The occurrences it produced are ordinary entries and are not touched.
	Delete(ctx context.Context, rule work.RecurrenceRule, expectedVersion int) error

	// ClaimToMaterialize takes the tenant's series whose rolling window may owe something, locking
	// the rows for the caller's transaction so that two overlapping passes take disjoint sets.
	ClaimToMaterialize(ctx context.Context, now time.Time, limit int) ([]work.RecurrenceRule, error)

	// Advance moves the watermark under a compare-and-set and reports whether this caller moved
	// it. False is not an error: another pass materialised the same occurrences first, and the
	// caller rolls back rather than writing them twice.
	Advance(ctx context.Context, rule work.RecurrenceRule, at time.Time) (bool, error)

	// OpenOccurrences counts the entries of a series that are still open - what an ON_COMPLETION
	// series waits for. The template counts, which is what makes the first follow-up wait for it.
	OpenOccurrences(ctx context.Context, ruleID shared.ID) (int, error)

	// LatestCompletion answers when the series was last completed, or nil for one nobody has
	// completed yet: where an ON_COMPLETION series counts its next occurrence from.
	LatestCompletion(ctx context.Context, ruleID shared.ID) (*time.Time, error)

	// AttachOccurrence points a copy at the series it belongs to and at the entry it was copied
	// from. The copy statement deliberately carries neither - a copy belongs to no series - so the
	// one copy that does is pointed at both here, through the statement that owns the columns.
	//
	// Both, because the rule identifier alone says which series without saying which end of it:
	// the template carries the same value, and an occurrence that carried only that had no way to
	// reach the entry it repeats from.
	AttachOccurrence(ctx context.Context, occurrenceID, ruleID, sourceID shared.ID) error
}

// Templates stores the trees somebody wrote down to stamp out again.
type Templates interface {
	// Find returns the template as it is stored, a deleted one included: whether it may still be
	// changed is the domain's question, and hiding it would turn "it was deleted" into "it never
	// existed".
	Find(ctx context.Context, id shared.ID) (work.Template, error)

	// ListInScopes returns one page of the templates reachable from a container's path - the ones
	// defined on it and the workspace-wide ones - newest first.
	ListInScopes(ctx context.Context, scopeIDs []shared.ID, page Page) (TemplatePage, error)

	// Insert writes a new template, or reports that the name is taken in that scope.
	Insert(ctx context.Context, template work.Template) error

	// Update writes the whole document under the optimistic lock, or reports a version conflict.
	Update(ctx context.Context, template work.Template, expectedVersion int) error

	// SetDeleted writes the soft deletion, or reports a version conflict. Only a legal hold covering
	// the template asks for it (data-retention.md §4); otherwise a deletion is Remove.
	SetDeleted(ctx context.Context, template work.Template, expectedVersion int) error

	// Remove deletes the row for good under the optimistic lock, or reports a version conflict. A
	// template already deleted is never matched.
	Remove(ctx context.Context, template work.Template, expectedVersion int) error
}

// TemplatePage is one page of templates and the walk's state.
type TemplatePage struct {
	Templates []work.Template
	Info      PageInfo
}

// AutoAssignPolicies stores the assignment policy per scope (domain-model.md §3.6).
//
// One policy per scope, and the upsert is the whole write vocabulary: the policy is the
// `autoAssign` key of a container's policies document, which arrives complete (PUT semantics), so
// the row it maps to is written complete or removed. The rotation's state is the one exception,
// with a write of its own, because it is advanced by assignments rather than by configuration.
type AutoAssignPolicies interface {
	// FindForScope reads the policy at one scope, or ErrNotFound when none is configured there.
	FindForScope(ctx context.Context, scope work.AutoAssignScope, scopeID shared.ID) (work.AutoAssignPolicy, error)

	// Lock reads the same row and holds it for the rest of the transaction. The rotation reads
	// its cursor through this: two assignments arriving together must queue on the row, because a
	// cursor read hopefully is one turn handed to both of them.
	Lock(ctx context.Context, scope work.AutoAssignScope, scopeID shared.ID) (work.AutoAssignPolicy, error)

	// Upsert writes the whole definition, creating or replacing the scope's row. A replacement
	// resets the rotation: the state belonged to the pool that was configured, and a new pool
	// starts at its head.
	Upsert(ctx context.Context, policy work.AutoAssignPolicy) error

	// Delete removes the scope's policy. Removing one that is not there succeeds - that is the
	// state the caller asked for.
	Delete(ctx context.Context, scope work.AutoAssignScope, scopeID shared.ID) error

	// SaveState persists the advanced rotation, under the lock Lock took.
	SaveState(ctx context.Context, policy work.AutoAssignPolicy) error
}

// ItemTrash is everything one item's deletion or restore needs decided before it runs.
//
// The item arrives already stamped by the domain, as it does everywhere else in this port: the
// decision about what the row should say has been taken, and the adapter writes it.
type ItemTrash struct {
	// Item is the row the caller read, with the stamp the transition put on it - set on the way
	// in, cleared on the way out.
	Item work.WorkItem
	// Prefix is the item's own path. Every row of its subtree begins with it, which is what makes
	// a subtree deletion one statement rather than a walk (I-W2).
	Prefix string
	// BatchID is the deletion all of it belongs to. It is passed rather than read off the item,
	// because on the way out the item's own batch has already been cleared by the transition and
	// the rest of the batch still has to be found.
	BatchID shared.ID
	// ExpectedVersion locks the row the caller read. Zero means the caller read no version.
	ExpectedVersion int
}

// ContainerTrash is the same for a hub or a collection, whose deletion takes a subtree of two
// kinds with it (I-C2).
type ContainerTrash struct {
	Container       work.Container
	BatchID         shared.ID
	ExpectedVersion int
}

// Cascade is what a container's deletion or restore took with it.
//
// The collections are returned as identifiers rather than counted, because each is announced to
// offline clients in its own right: a device that subscribes to one collection rather than to the
// hub above it would otherwise never learn that its collection is gone (offline-sync.md §3.1). The
// items are counted, because they are announced through the collection they are in.
type Cascade struct {
	Collections []shared.ID
	Items       int
}

// TrashPage is one page of the trash, newest deletion first.
type TrashPage struct {
	Entries []work.TrashEntry
	Info    PageInfo
}

// TrashMember is one row of a deletion: an entry or a container that went into the trash with the
// rest of its batch, with the levels a legal hold could name it by.
type TrashMember struct {
	BatchID shared.ID
	Kind    work.TrashKind
	ID      shared.ID
	// HubID is the hub above an entry's collection, or a collection's own hub; empty for a hub.
	HubID shared.ID
	// CollectionID is an entry's collection; empty for a container.
	CollectionID shared.ID
	// Path is an entry's materialised path, its ancestors and itself; empty for a container.
	Path string
	// Contributors are the accounts whose own words are in a page or a whiteboard - its creator and
	// the authors of its versions and comments, as the retention pass reads them. Empty for an
	// entry and a container, whose contributors the lifecycle reader answers.
	Contributors []shared.ID
}

// Trash reads what is in the trash and finally removes it.
//
// Its own interface rather than methods on Containers and Items, because what it answers spans
// both: "what did I delete" is one question with one order and one cursor, and splitting it in two
// would leave the use case merging two pages and inventing a cursor that covers neither.
type Trash interface {
	// List returns one page of the trash: one entry per deletion, not one per deleted row. The
	// entry is the batch's root - the thing somebody deleted - and what came along with it is
	// reached through the batch.
	// An empty kind lists every kind. A dashboard not shared with its place is listed only when
	// the reader owns it.
	List(ctx context.Context, page Page, kind work.TrashKind, reader shared.ID) (TrashPage, error)

	// SubtreeIDs returns every identifier in one item's subtree, the item included.
	//
	// Read before a hard delete rather than derived from the cascade the schema would apply: each
	// row that goes needs a tombstone and a journal entry of its own (offline-sync.md §7,
	// data-retention.md §5), and rows removed by a foreign key nobody counted are exactly the
	// orphans the completeness rule forbids (ADR-0020 §6).
	SubtreeIDs(ctx context.Context, prefix string) ([]shared.ID, error)

	// PurgeItems removes items for good, by identifier, and reports how many rows went.
	PurgeItems(ctx context.Context, ids []shared.ID) (int, error)

	// PurgeContainers removes hubs and collections for good, by identifier.
	//
	// Collections before the hubs that hold them: `container.parent_id` is ON DELETE RESTRICT, so a
	// hub whose collections are still there refuses to go. That is the database insisting on the
	// order rather than a rule a caller could forget - but the caller still has to call it twice.
	PurgeContainers(ctx context.Context, ids []shared.ID) (int, error)

	// KeptBelow answers, for each entry or container named, how many rows below it are not in
	// going: an entry's descendants, a collection's entries, a hub's collections and their entries.
	// Only the ones with something below them are in the answer.
	//
	// Asked before a sweep removes what it was handed, because the schema's cascades would take a
	// held child with its parent or its collection, uncounted and unrecorded (data-retention.md §4
	// item 6).
	KeptBelow(ctx context.Context, ids, going []shared.ID) (map[shared.ID]int, error)

	// BatchMembers returns every row still in the trash that belongs to one of these deletions,
	// the roots included. What the trash read judges against the legal holds, row by row as the
	// retention pass does, to say whether a hold keeps a deletion.
	BatchMembers(ctx context.Context, batchIDs []shared.ID) ([]TrashMember, error)
}

// FieldHiding is one definition hidden from readers: its key, and the container it is defined
// for - a collection or a hub -, zero for the whole workspace (UC-ID-27 check 3).
type FieldHiding struct {
	Key          string
	CollectionID shared.ID
	// AtHub says the container is a hub, whose collections the hiding reaches.
	AtHub bool
}

// FieldHidings answers the definitions hidden from readers. Its own interface beside CustomFields,
// because every read asks it and nothing else: the narrowing needs no other statement.
type FieldHidings interface {
	// ReadRestricted answers every live definition hidden from readers, workspace-wide.
	ReadRestricted(ctx context.Context) ([]FieldHiding, error)

	// ReadFormulas answers every live CALCULATED definition and every one a formula may read,
	// workspace-wide: what hides a calculated field together with a hidden field it reads.
	ReadFormulas(ctx context.Context) ([]FieldFormula, error)
}

// FieldValueCounts answers how many entries hold a value under a definition where it is in force:
// what removing it or hiding it from readers would stop showing. A count, never a value.
type FieldValueCounts interface {
	EntriesHolding(ctx context.Context, definition work.CustomFieldDefinition) (int, error)
}

// FieldFormula is one definition a formula concerns: a CALCULATED one with its formula, or one
// whose kind a formula may read; the container it is defined for - a collection or a hub -, zero
// for the whole workspace.
type FieldFormula struct {
	Key          string
	CollectionID shared.ID
	// AtHub says the container is a hub, whose collections the definition reaches.
	AtHub   bool
	Kind    work.CustomFieldKind
	Formula string
}

// CustomFields stores the definitions a workspace, a hub or a collection adds to its entries.
//
// Its own interface rather than methods on Items, because the two are not the same thing: this is
// the vocabulary, and `work_item.custom_fields` is what an entry says in it. A repository that
// held both would let a read path reach a statement written for the other.
type CustomFields interface {
	// Insert writes a new definition. A key already taken in the scope comes back as ErrConflict:
	// the unique index decides it, because a check followed by an insert is two statements with a
	// gap between them.
	Insert(ctx context.Context, definition work.CustomFieldDefinition) error

	// Find returns one definition by identifier, deleted or not. Whether a deleted one may still
	// be used is the domain's question.
	Find(ctx context.Context, id shared.ID) (work.CustomFieldDefinition, error)

	// FindInScope returns the live definition one collection sees under a key: the collection's
	// own, its hub's, or the workspace-wide one. The nearest wins, so that a hub or a team can
	// narrow a workspace-wide default rather than having to avoid its key. A hub as the scope sees
	// its own and the workspace's.
	//
	// A zero collection asks about the workspace-wide scope alone.
	FindInScope(ctx context.Context, collectionID shared.ID, key string) (work.CustomFieldDefinition, error)

	// ListInScope returns every live definition in force for one collection: its own and those
	// of its hub and the workspace above it - for a hub, its own and the workspace's -, the widest
	// scope first and then by key. A zero collection answers the workspace-wide ones alone.
	//
	// Unpaged, deliberately. A workspace's vocabulary is small and bounded by what a person can
	// fill in on one form; a client renders the whole of it or none of it, and a cursor over a
	// list nobody scrolls would be machinery for its own sake.
	ListInScope(ctx context.Context, collectionID shared.ID) ([]work.CustomFieldDefinition, error)

	// KindsByKey answers, per key, the kinds of the live definitions under it that are in force
	// in a scope: workspace-wide, and in the scope's collections - the collection itself, or every
	// collection of a hub. A zero scope is the whole workspace. It is what the query language needs
	// to know which typed column a range, a sort or a grouping on the key reads (F-2); a key nothing
	// defines is absent, a key with two kinds in the scope answers both.
	KindsByKey(ctx context.Context, keys []string, scope shared.ID) (map[string][]work.CustomFieldKind, error)

	// OptionsByKey answers the option lists of the live MULTI_SELECT definitions under one key in
	// force in a scope, as KindsByKey reaches it: the widest definition first, then by container
	// and id. What a grouping by the key shows as its groups.
	OptionsByKey(ctx context.Context, key string, scope shared.ID) ([][]string, error)

	// SetAttributes writes what an edit may change, or reports a version conflict.
	SetAttributes(ctx context.Context, definition work.CustomFieldDefinition, expectedVersion int) error

	// SetDeleted marks the definition out of use, or reports a version conflict. A soft delete:
	// the values stay in the entries and stop being visible.
	SetDeleted(ctx context.Context, definition work.CustomFieldDefinition, expectedVersion int) error
}

// PrivateHubSummary is one private hub as an administrator may see it (ADR-0073 §3): no name.
type PrivateHubSummary struct {
	ID              shared.ID
	Owners          []shared.ID
	Collections     int
	Entries         int
	AttachmentBytes int64
	CreatedAt       time.Time
	// TrashedAt is set while the hub is in the trash.
	TrashedAt *time.Time
}

// PrivateHubs lists the workspace's private hubs, oldest first, the trashed ones included.
type PrivateHubs interface {
	ListPrivateHubs(ctx context.Context) ([]PrivateHubSummary, error)
}

// OrphanedHubs answers which private hubs have lost their last member (ADR-0073 §5). A member is
// an account, neither anonymised nor deleted, holding a role on the hub, on a collection in it or
// on an entry in one; no group may hold one there (identity.md §22).
type OrphanedHubs interface {
	// Orphaned answers the private hubs, not in the trash, without a member, among the hubs the
	// named hubs, collections or entries sit under. Nil names every private hub of the workspace.
	Orphaned(ctx context.Context, named []shared.ID) ([]shared.ID, error)

	// Lock takes the hubs' rows for the rest of the transaction - the row a grant under the hub
	// takes too, so that Orphaned asked afterwards sees a grant that committed meanwhile.
	Lock(ctx context.Context, hubIDs []shared.ID) error

	// HeldBy answers the private hubs, not in the trash, the account is a member of: what an
	// erasure asks before the account's memberships go with it.
	HeldBy(ctx context.Context, accountID shared.ID) ([]shared.ID, error)

	// WorkspaceOwners answers the persons holding OWNER on the workspace itself, directly or
	// through a group, neither anonymised nor deleted.
	WorkspaceOwners(ctx context.Context) ([]shared.ID, error)
}

// EmergencyAccesses keeps the workspace owner's emergency accesses to private hubs (ADR-0073 §4):
// the members' record of who opened their hub, when and why. Every statement runs in the caller's
// transaction, under the workspace's row level security.
type EmergencyAccesses interface {
	// Insert writes a new access.
	Insert(ctx context.Context, access work.EmergencyAccess) error

	// Running answers the access the account opened on the hub that has not ended at `now`.
	Running(ctx context.Context, hubID, openedBy shared.ID, now time.Time) (work.EmergencyAccess, bool, error)

	// List answers a hub's accesses, newest first, at most `limit`.
	List(ctx context.Context, hubID shared.ID, limit int) ([]work.EmergencyAccess, error)

	// Members answers the hub's members as ADR-0073 §5 counts them: accounts, neither anonymised
	// nor deleted, holding a role on the hub, on a collection in it or on an entry in one.
	Members(ctx context.Context, hubID shared.ID) ([]shared.ID, error)

	// NoticesFor answers the accesses the recipient was told of, opened at or after `since`,
	// newest first, whatever the mail about them did, each with the recipient's own confirmation.
	NoticesFor(ctx context.Context, recipientID shared.ID, since time.Time) ([]work.EmergencyNotice, error)

	// Acknowledge writes the account's confirmation of the access at `at` unless one is there, and
	// answers whether it wrote one. Whether the account was told is the caller's to ask first.
	Acknowledge(ctx context.Context, accessID, accountID shared.ID, at time.Time) (bool, error)

	// Find answers one access with the name of its hub, for the mail that tells of it.
	Find(ctx context.Context, id shared.ID) (work.EmergencyAccess, string, error)
}

// LayerHold is how a structure layer is read: plainly, or held until the transaction ends so that a
// writer resolving from it and a writer changing it take turns.
type LayerHold int

const (
	// LayerRead reads the layer and holds nothing.
	LayerRead LayerHold = iota
	// LayerShared holds it against a change while something below is resolved and written.
	LayerShared
	// LayerExclusive holds it for its own change.
	LayerExclusive
)

// Structures stores the structure layers of containers and of the workspace (domain-model.md §2).
// A container's own layer is read with the container itself (Containers.Find); this is the rest.
type Structures interface {
	// SetContainerStructure writes the container's own layer - on a collection its own completion
	// with it - or reports a version conflict.
	SetContainerStructure(ctx context.Context, container work.Container, expectedVersion int) error

	// HoldContainer holds a hub's row while a collection's structure is resolved from it.
	HoldContainer(ctx context.Context, id shared.ID) error

	// Heirs answers the live containers that inherit a layer: the collections of a hub, or every hub
	// and collection when hubID is empty. At most ceiling rows; a caller asks for one more than it
	// will write to learn that the fan-out is too large.
	Heirs(ctx context.Context, hubID shared.ID, ceiling int) ([]work.Container, error)

	// Boards answers the live collections with a board that inherit a layer: a hub's, or with no
	// hub the workspace's. Unbounded: what a change of the board level reaches.
	Boards(ctx context.Context, hubID shared.ID) ([]work.Container, error)

	// Workspace answers the workspace's layer and the tenant row's version.
	Workspace(ctx context.Context, hold LayerHold) (work.WorkspaceStructure, int, error)

	// SetWorkspace writes the workspace's layer under the tenant row's version, or reports a version
	// conflict.
	SetWorkspace(ctx context.Context, workspace work.WorkspaceStructure, expectedVersion int, at time.Time) error
}

// Presets keeps the saved presets: the workspace's and each person's own (UC-WRK-30). Which own
// preset a person may read or change is the caller's decision (rule 2); another tenant's preset is
// not found.
type Presets interface {
	// Find answers one saved preset, or presets.not_found.
	Find(ctx context.Context, id shared.ID) (work.Preset, error)

	// ListOffered answers the workspace's presets and the person's own, the workspace's first,
	// each by name.
	ListOffered(ctx context.Context, ownerID shared.ID) ([]work.Preset, error)

	// Count answers how many presets of the origin there are: the workspace's, or the owner's own.
	Count(ctx context.Context, origin work.PresetOrigin, ownerID shared.ID) (int, error)

	// Insert stores a new saved preset at version 1.
	Insert(ctx context.Context, preset work.Preset, at time.Time) error

	// Update writes the preset's name and values under the expected version, or reports a version
	// conflict.
	Update(ctx context.Context, preset work.Preset, expectedVersion int) error

	// Delete removes the preset under the expected version, or reports a version conflict.
	Delete(ctx context.Context, id shared.ID, expectedVersion int) error
}

// InstallationPresets keeps the installation's presets (UC-INS-18). The table belongs to no
// tenant: every workspace reads it in its own transaction, and only the control plane writes it,
// in a transaction without one. Which caller may write is the application's decision (rule 2).
type InstallationPresets interface {
	// List answers every preset by name.
	List(ctx context.Context) ([]work.InstallationPreset, error)

	// Find answers one, or presets.not_found.
	Find(ctx context.Context, id shared.ID) (work.InstallationPreset, error)

	// Default answers the default preset; false where none is.
	Default(ctx context.Context) (work.InstallationPreset, bool, error)

	// Count answers how many there are.
	Count(ctx context.Context) (int, error)

	// Insert stores a new preset at version 1; a name taken is presets.name_taken.
	Insert(ctx context.Context, preset work.InstallationPreset, by shared.ID, at time.Time) error

	// Update writes a preset whole under the expected version - nil writes whatever stands - or
	// reports a version conflict; a name taken is presets.name_taken.
	Update(ctx context.Context, preset work.InstallationPreset, expected *int, by shared.ID, at time.Time) error

	// ClearDefault makes every preset but `except` no default and lifts its locks.
	ClearDefault(ctx context.Context, except shared.ID, by shared.ID, at time.Time) error

	// Delete removes a preset under the expected version - nil removes whatever stands - or
	// reports a version conflict.
	Delete(ctx context.Context, id shared.ID, expected *int) error
}

// Starter keeps whether the workspace's first start was answered (UC-WRK-30 check 5).
type Starter interface {
	// Pending reports whether nobody has answered or skipped the first start's question and nobody
	// has made a hub, collection or entry beyond what the workspace was created with.
	Pending(ctx context.Context) (bool, error)

	// Close records that the question was answered or skipped; closing it again changes nothing.
	// It reports whether this call closed it - false where it was closed already.
	Close(ctx context.Context, at time.Time) (bool, error)

	// Skipped reports whether the question was skipped while nobody has made a hub, collection or
	// entry beyond what the workspace was created with: the set may still be taken.
	Skipped(ctx context.Context) (bool, error)

	// Hold locks the workspace's row for the transaction, so a second set waits for the first.
	Hold(ctx context.Context) error
}

// Figures counts what a collection's figure is made of (UC-WRK-29): for each request, only what its
// kind needs, over the entries that are neither trashed nor hidden. A collection with nothing to
// count is answered with zeros, or not at all.
type Figures interface {
	Count(ctx context.Context, requests []work.FigureRequest, window work.FigureWindow) (map[shared.ID]work.FigureCounts, error)
}

// KeptFigureKey names one kept count: a collection's figure of a kind on one basis.
type KeptFigureKey struct {
	CollectionID shared.ID
	Kind         work.Figure
	BasisKey     string
}

// KeptFigure is a count kept between reads (migration 0299) with the collection's number of
// changes it was counted at. Present is false where nothing is kept for the key.
type KeptFigure struct {
	Key       KeptFigureKey
	Basis     work.FigureBasis
	Changes   int64
	Counts    work.FigureCounts
	CountedAt time.Time
	Present   bool
}

// KeptFigureState is what a read learns about one wanted figure: the collection's number of changes
// now, and what is kept, if anything.
type KeptFigureState struct {
	Changes int64
	Kept    KeptFigure
}

// KeptFigures keeps collections' counts between reads (UC-WRK-29, migration 0299). A kept count is
// answered only while its collection's number of changes is the one it was counted at; every write
// to an entry, a column or a definition moves that number in its own transaction, by trigger.
type KeptFigures interface {
	// States answers each wanted figure's number of changes now and what is kept for it. Read
	// before counting, so that a write committed in between can only make the count newer.
	States(ctx context.Context, wanted []KeptFigureKey) (map[KeptFigureKey]KeptFigureState, error)
	// Keep stores counts; one already kept at a later number of changes stays.
	Keep(ctx context.Context, figures []KeptFigure) error
	// Fold moves the recorded changes into each collection's stamp without moving any number.
	Fold(ctx context.Context) (int64, error)
	// Prune drops what no read can be answered from: counts older than before or than their
	// collection's last change, a trashed collection's, and a purged collection's stamp.
	Prune(ctx context.Context, before time.Time) (int64, error)
	// ToVerify answers up to batch kept counts of the kinds that a read may still be answered
	// from, the longest unverified first.
	ToVerify(ctx context.Context, kinds []work.Figure, batch int) ([]KeptFigure, error)
	// Verify writes a recount over a kept count at the same number of changes, and reports whether
	// the row was still that one.
	Verify(ctx context.Context, figure KeptFigure, at time.Time) (bool, error)
}

// Milestone is when a collection or hub was last left with nothing open, and how many entries
// created after that moment are open now (UC-WRK-29 check 4).
type Milestone struct {
	ReachedAt time.Time
	OpenSince int
}

// ReviewPages finds the pages due for review in the hub list's hubs (Container.viewer).
type ReviewPages interface {
	// PagesToReview answers, per hub named, the pages the owner owns whose verification ran out by
	// `now` (verified_until <= now, as knowledge.Page.DueForReview) - neither trashed, archived, a
	// template, a daily note nor a post's page. Whether a restriction lets the owner read one is the
	// caller's question. A hub without one is absent.
	PagesToReview(ctx context.Context, owner shared.ID, hubIDs []shared.ID, now time.Time) (map[shared.ID][]shared.ID, error)
}

// Milestones records and reads the last moment a collection or hub was left with nothing open
// (UC-WRK-29 check 4). Nothing open counts every entry neither archived nor trashed, at any level.
type Milestones interface {
	// LockHub is taken before asking whether a collection of the hub, or the hub, is finished, for
	// the rest of the transaction: two completions finishing the last two entries at once must not
	// each see the other's still open.
	LockHub(ctx context.Context, hubID shared.ID) error
	// RecordCollection records the moment when none of the collection's entries is open, and
	// reports whether it did.
	RecordCollection(ctx context.Context, collectionID shared.ID, at time.Time) (bool, error)
	// RecordHub records the moment when no collection of the hub, neither archived nor trashed,
	// holds an open entry, and reports whether it did.
	RecordHub(ctx context.Context, hubID shared.ID, at time.Time) (bool, error)
	// Of answers the milestones of the given containers; a container without one is absent.
	Of(ctx context.Context, containerIDs []shared.ID) (map[shared.ID]Milestone, error)
}

// Kudos keeps one person's acknowledgement of another's completion (UC-WRK-29 checks 5 and 6).
// Every read is one person's own side: what they gave, what they received - never a count.
type Kudos interface {
	// Give records the kudos and reports whether it did; kudos already given keep their moment.
	Give(ctx context.Context, kudos work.Kudos) (bool, error)
	// TakeBack removes the kudos the giver gave to this person's completion of the entry, and
	// reports whether there were any.
	TakeBack(ctx context.Context, itemID, givenBy, givenTo shared.ID) (bool, error)
	// Given reports whether the giver gave kudos to this person's completion of the entry.
	Given(ctx context.Context, itemID, givenBy, givenTo shared.ID) (bool, error)
	// Received answers the kudos the person received on the entry, oldest first.
	Received(ctx context.Context, itemID, givenTo shared.ID) ([]work.Kudos, error)
}

// MoveLeftovers answers what a collection's move to another hub leaves pointing back at the hub it
// leaves (UC-WRK-39, navigation concept §5.3): nothing refuses the move for them, so the preview
// says so.
type MoveLeftovers interface {
	// KeptReleaseEntries counts the collection's entries held by a release of the hub.
	KeptReleaseEntries(ctx context.Context, collectionID, hubID shared.ID) (int, error)
	// KeptSLAClocks counts the collection's running or paused clocks measured by a policy of the hub.
	KeptSLAClocks(ctx context.Context, collectionID, hubID shared.ID) (int, error)
}
