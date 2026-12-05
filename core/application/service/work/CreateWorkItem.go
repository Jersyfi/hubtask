// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	metarepo "github.com/Jersyfi/hubtask/core/application/repository/meta"
	"github.com/Jersyfi/hubtask/core/application/repository/outbox"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/text"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	CreateWorkItemName = "CreateWorkItem"
	itemTarget         = "item"
	itemsWrite         = "items:write"

	// ItemCreatedAction is the audit code. Stable: an auditor filters on it and a SIEM rule
	// matches on it (audit.md §2).
	ItemCreatedAction audit.Action = "item.created"
)

// Ownership is the slice of the authorisation service the create path needs beyond Authorizer:
// whether the role the actor holds writes only what is assigned to them.
//
// Its own interface rather than a method on Authorizer, for the reason that split Visibility off: a
// use case declaring a dependency it does not use is a use case whose test has to satisfy it
// anyway, and creation is the only write that has to know this.
type Ownership interface {
	WritesOnlyWhatIsAssigned(
		ctx context.Context, actor appshared.ActorContext, path []identity.Scope,
	) (bool, error)
}

// CreateWorkItemCommand is the input, typed.
//
// The fields are the ones this use case owns or dispatches - the assignee, the due date, the
// labels, the members, the cover and the custom fields each into the writer that owns them. A
// field the catalogue does not declare is refused rather than accepted and dropped: a request
// carrying one comes back naming it (usecase.field_unknown) instead of returning a 201 for an item
// that is not what the caller asked for.
type CreateWorkItemCommand struct {
	// ID is the identifier the client minted, or empty for one the server mints. A device
	// creating an entry offline assigns its own UUIDv7 so that the entry has its final identity
	// at once and a repeated push is idempotent (offline-sync.md §3.2, §9); through the API a
	// caller may do the same, and one that does is held to the same rule.
	ID   shared.ID
	Type domain.ItemType
	// CollectionID may be left empty when ParentID is given: an item's collection is the one its
	// parent is in, and making a client repeat it is making it possible to contradict.
	CollectionID shared.ID
	ParentID     shared.ID
	// PartOfID is a parent in another place, set in the same transaction; never with ParentID.
	PartOfID shared.ID
	Title    string
	Notes    string
	// Amount is how much of it, empty for none: only where the collection's structure in force
	// carries AMOUNT for the type (ensureAmountOffered).
	Amount string
	// BucketID is the column of the collection's board the entry starts in, empty for none.
	BucketID shared.ID
	// AssigneeID creates the entry already on somebody: the same checks and the same
	// records as :assign, in the same transaction as the creation. Empty for nobody.
	AssigneeID shared.ID
	// AutoAssign asks the collection's assignment policy to hand the new entry out, explicitly -
	// an enabled policy applies itself without this flag. Contradicts AssigneeID and is refused
	// beside it: a named person and a policy cannot both decide one scalar.
	AutoAssign bool
	// ContentLanguage is the language the entry is written in, and empty takes the creator's
	// locale (i18n-l10n.md §5). What it decides is the text search configuration the entry is
	// indexed under, which is the whole of why it is worth carrying (ADR-0034).
	ContentLanguage string
	// StartAt is when the work begins, nil for no start - the create's own field, a plain
	// attribute beside the notes.
	StartAt *time.Time
	// CalendarUID is the UID a calendar client chose for the entry it is making, and empty for
	// every other creation (offline-sync.md §4.2). The tree answers the entry at that address
	// from then on; nothing else reads it, and nothing ever changes it.
	CalendarUID string
	// Due creates the entry already carrying a due date: the same validation and the same
	// records as PUT /items/{id}/due, in the same transaction as the creation - the way an
	// explicit assignee reuses the :assign machinery. Nil for none.
	Due *domain.DueDate
	// LabelIDs creates the entry already carrying labels of its collection, and MemberIDs already
	// on a member list. Each goes through the writer that owns the set, with the same guards and
	// the same four records as the standalone route, in the same transaction as the creation. Empty
	// for none.
	LabelIDs  []shared.ID
	MemberIDs []shared.ID
	// CustomFields creates the entry already carrying values, each judged against the definition in
	// force for its collection and each written as its own change - the per-key merge rule the
	// standalone route exists to keep. Nil for none.
	CustomFields map[string]any
	// Cover creates the entry already covered: a colour token or an image, with the rules and the
	// records of `PUT /items/{id}/cover`, in the same transaction as the creation. Nil for an entry
	// with no cover. `ItemID` is filled at the dispatch - the caller of a create does not know the
	// identifier yet, which is half of why this field had to be written here rather than left to a
	// second request.
	Cover *CoverCommand
	// BeforeItemID is the sibling the new entry is ranked in front of, and empty puts it at the
	// end. It is the move's own anchor, answered by the same neighbours query and the same
	// refusal - a sibling that is not at this level is `items.before_item_not_in_level` rather
	// than a silent append, because a client that asked for a position and got the end of the list
	// has been ignored.
	BeforeItemID shared.ID
	// EntryType is the key of the entry's type, empty for its level's system type (UC-FLW-01
	// check 3).
	EntryType string
	// Level is the key of a level of the collection's ladder of the shape Type names; empty takes
	// the ladder's default there (concept §4.2), where an old client's type=TASK lands.
	Level string
}

// CreateWorkItem creates a task, a work package, or an activity.
//
// It is the second walking skeleton, and it owes what CreateContainer owes: the permission check
// before the transaction, the invariants in the domain, and inside one transaction the row, the
// event, the change log entry for offline clients and the audit entry.
//
// What is new here is that the rules are data. Which type may sit under which, and how deep, come
// from the capability profiles through the hierarchy service (ADR-0006) - so this file, like that
// one, names none of the three levels.
// ItemQuota is the §4 items ceiling, asked before an entry is created. The slice the
// work package needs of quota.Guard.
type ItemQuota interface {
	Items(ctx context.Context, tenant string, adding int64) error
}

type CreateWorkItem struct {
	Items      repository.Items
	Quota      ItemQuota
	Buckets    repository.Buckets
	Containers repository.Containers
	Profiles   metarepo.CapabilityProfiles
	// Gate is what the entry's collection offers it: the refusal before a write of what it
	// hides, and the mark on the answer (domain-model.md §2).
	Gate       EntryGate
	Authorizer Authorizer
	Ownership  Ownership
	Events     outbox.Events
	Changes    changelog.ChangeLog
	Audit      audit.Sink
	Activity   ActivityJournal
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
	HLC        clock.HLCSource
	// PartOf judges and writes a parent in another place the create names (part_of_id), as
	// setEntryPartOf does.
	PartOf PartOfWriter
	// AutoAssign is the machinery behind :auto-assign, reused whole: the create path is
	// its second caller - the policy that applies itself to what a collection creates, and the
	// explicit `auto_assign` ask - and its Assignment writer is also how an explicit assignee is
	// written, with the same guards and the same four records as :assign.
	AutoAssign AutoAssignWorkItem
	// DueDates is the writer the declared due fields dispatch into, reused whole for the same
	// reason.
	DueDates DueDateWriter
	// Labels and Members are the writers the two set fields dispatch into, reused whole: a label
	// put on at creation is the same OR-set element, the same events and the same audit entry as
	// one put on a moment later.
	Labels  ItemLabelWriter
	Members ItemMemberWriter
	// Covers is the writer the declared cover dispatches into, reused whole for the same reason:
	// one place decides what a cover may be, what an image has to be before it may become one, and
	// what the change owes.
	Covers CoverWriter
	// CustomFields is the use case the declared values dispatch into, one key at a time. Whole
	// rather than a slice of it, because what judges a value is the definition in force for the
	// entry's collection, and that resolution is the thing that may not be duplicated.
	CustomFields SetCustomField
	// Text brings the title and the notes to normal form C on the way in (i18n-l10n.md §5).
	Text text.Normalizer
	// Structure resolves the collection's structure in force, which decides whether it offers an
	// amount (ensureAmountOffered).
	Structure StructureResolver
	// Flow refuses an entry created into a column past the first without its required fields,
	// where the collection applies that (FlowGate).
	Flow FlowGate
	// EntryTypes is the workspace's type registry: which type a new entry may take, and what that
	// type takes from its level's profile (UC-FLW-01). Nil in a build without it: every entry is
	// then its level's system type.
	EntryTypes repository.EntryTypes
	// Workflow gives a new entry the initial status of the workflow its collection runs for its
	// type (UC-FLW-02). A build without it runs none.
	Workflow WorkflowGate
	// Boards keeps the new entry's column agreeing with where it stands (domain-model.md §3.5a).
	Boards Boards
	// Options answers whether Workflows' Types and forms is in use at the entry's place, which a
	// type other than the level's own needs. Nil refuses every such type.
	Options LadderOptions
}

// Execute creates the item and returns it, together with what automatic assignment did when it
// ran - nil when it did not, which is a different answer from "it ran and found nobody".
func (h CreateWorkItem) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd CreateWorkItemCommand,
) (domain.WorkItem, *AutoAssignOutcome, error) {
	// The collection has to be known before the permission question can be asked, because the
	// answer depends on it: a membership held at the hub applies downwards, and a path that named
	// only the collection would ignore it and refuse somebody who does have the right
	// (domain-model.md §3.2). So this read comes first - it decides nothing, it only says which
	// path the question is about.
	collection, path, err := h.scopeOf(ctx, actor, cmd)
	if err != nil {
		return domain.WorkItem{}, nil, err
	}
	collectionID := collection.ID

	// Before the transaction, deliberately: a refusal writes an audit entry, and an entry written
	// inside this transaction would be rolled back together with the refusal (audit.md §7).
	request := access.Request{
		Permission: service.PermissionWriteItems,
		Path:       path,
		Action:     ItemCreatedAction,
		TokenScope: itemsWrite,
		TargetType: itemTarget,
		// The item does not exist yet, so the refusal names the collection it would have been
		// created in, and the subject names no entry: there is nothing to share and nothing
		// assigned, so the path ends at the container (access.ItemSubject).
		TargetID: collectionID,
		On:       access.ItemSubject{Does: service.ItemCreate},
	}
	if actor.Channel == string(domain.ChannelPortal) {
		// A request raised through the portal asks REQUEST at the collection (UC-SVC-05); the
		// portal's own use case is the one caller that sets this channel.
		request.Permission, request.On = service.PermissionRequest, access.ItemSubject{}
	}
	if err := h.Authorizer.Authorize(ctx, actor, request); err != nil {
		return domain.WorkItem{}, nil, err
	}
	if err := h.Gate.levelReleased(ctx, cmd.Level); err != nil {
		return domain.WorkItem{}, nil, err
	}
	partOf, err := h.partOfOf(ctx, actor, cmd)
	if err != nil {
		return domain.WorkItem{}, nil, err
	}

	// Whose the new entry has to be. A role narrowed to what is assigned to it creates on itself,
	// or the entry would be out of its reach the moment it existed - which is what keeps "assigned
	// only" true at every moment rather than suspended for one call (domain-model.md §3.2).
	cmd, err = h.assignToCreator(ctx, actor, path, cmd)
	if err != nil {
		return domain.WorkItem{}, nil, err
	}

	// Whether and how the new entry gets an assignee is decided before the transaction, for the
	// reasons the manual path decides it there: the second person's visibility and the pool's
	// eligibility read through the authorisation service, which opens transactions of its own.
	plan, err := h.assignmentPlan(ctx, actor, collection, cmd)
	if err != nil {
		return domain.WorkItem{}, nil, err
	}
	// Whether every named member can see the entry they are put on: asked before the
	// transaction for the reason the assignment plan is, and refused by the element.
	if err := h.Members.ensureMembersCanSee(ctx, actor, cmd.MemberIDs, collection); err != nil {
		return domain.WorkItem{}, nil, err
	}

	var created domain.WorkItem
	var outcome *AutoAssignOutcome
	err = h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		// The items ceiling (multi-tenancy.md §4), inside the transaction so the count and
		// the write see the same database. Nil skips: fixtures predate the wall, and the
		// composition root always wires it.
		if h.Quota != nil {
			if err := h.Quota.Items(ctx, actor.TenantID.String(), 1); err != nil {
				return err
			}
		}

		// One reading of the clock for the whole write. Two would let the row say it was created
		// at one moment and the event say another, and the difference would show up as an item
		// whose `created_at` is not the `time` of the event announcing it.
		now := h.Clock.Now()

		item, err := h.build(ctx, actor, cmd, collectionID, now)
		if err != nil {
			return err
		}
		if h.Workflow.Wired() {
			collection, err := findCollection(ctx, h.Containers, item.CollectionID)
			if err != nil {
				return err
			}
			if item.Status, err = h.Workflow.initialStatus(ctx, collection, item); err != nil {
				return err
			}
		}
		// The column agrees with where the entry stands (domain-model.md §3.5a): under a workflow
		// it shows the initial status; without one, an entry created into the done column is done.
		coupled, err := h.Boards.couple(ctx, domain.WorkItem{Type: item.Type, CollectionID: item.CollectionID}, item, actor.AccountID, now)
		if err != nil {
			return err
		}
		item.BucketID = coupled.BucketID
		if item, err = h.Items.Insert(ctx, item); err != nil {
			return err
		}
		if coupled.Completion.IsCompleted && !item.Completion.IsCompleted {
			done := item.Completed(actor.AccountID, now)
			if err := h.Items.SetCompletion(ctx, done, item.Version); err != nil {
				return err
			}
			done.Version = item.Version + 1
			item = done
		}
		if partOf != nil {
			if item, err = h.placePartOf(ctx, collection, item, partOf.parent, now); err != nil {
				return err
			}
		}

		// One snapshot, two recipients - the event outwards as a public contract, the change log
		// to synchronising clients (offline-sync.md §10). They describe the same state, and
		// building it twice is how the two come to disagree.
		announcement, err := event.NewItemCreated(
			h.IDs.NewID(), item, event.Actor{Kind: actor.Kind, ID: actor.AccountID},
			now, event.Cause{})
		if err != nil {
			return err
		}
		if err := h.Events.Append(ctx, announcement); err != nil {
			return err
		}
		snapshot := announcement.Payload
		if partOf != nil {
			snapshot = maps.Clone(snapshot)
			snapshot[PartOfCollectionKey] = partOf.collection.String()
		}
		if err := h.recordChange(ctx, item, actor, snapshot); err != nil {
			return err
		}
		if err := h.recordAudit(ctx, item, actor, now); err != nil {
			return err
		}
		// The first step of the entry's own history. No change set: nothing moved, the entry came
		// into being, and everything a reader would want beside the verb is on the entry itself.
		err = h.Activity.record(ctx, actor, item, activity.ItemCreated, verbIsTheChange(), now)
		if err != nil {
			return err
		}

		created = item
		if plan != nil {
			// The entry exists; now it lands on somebody, with the same records the standalone
			// assignment writes - the second event is what a notification reacts to (the
			// notifications subscribe to item.assigned, not to every create), and it is why the
			// assignment is not baked into the inserted row.
			if created, outcome, err = plan.apply(ctx, actor, item, now); err != nil {
				return err
			}
		}
		if cmd.Due != nil {
			// And its due date, through the writer that owns the trio: the same reasoning
			// as the assignment above - the scheduler reacts to item.due_changed, not to every
			// create - and the same records whichever door a due date arrives through. A type
			// whose profile does not carry DUE_DATE refuses here, and the refusal takes the
			// whole creation with it: a merge of one request half-applied is a state nobody
			// asked for.
			profile, err := h.Gate.gatedProfile(ctx, h.Profiles, collection, created)
			if err != nil {
				return err
			}
			wantedDue, dueChanges, err := created.WithDueDate(cmd.Due, profile, now)
			if err != nil {
				return err
			}
			if len(dueChanges) > 0 {
				if created, err = h.DueDates.write(
					ctx, actor, created, wantedDue, dueChanges, 0, profile, now,
				); err != nil {
					return err
				}
			}
		}
		// And its cover, through the writer that owns it: a type whose profile
		// carries no COVER, a malformed token or an image the media context will not stand
		// behind refuses here and takes the creation with it.
		if cmd.Cover != nil {
			profile, err := h.Gate.gatedProfile(ctx, h.Profiles, collection, created)
			if err != nil {
				return err
			}
			asked := *cmd.Cover
			asked.ItemID = created.ID
			covered, err := h.Covers.setWithin(ctx, actor, created, profile, asked, now)
			if err != nil {
				return err
			}
			created = covered
		}
		// And its custom field values, one key at a time through the use case that owns them.
		// Sorted, so that a document with several keys writes its changes in one order whatever
		// order the request's map was read in - two runs of one request would otherwise announce
		// the same facts in different sequences.
		// What the type's form starts a new entry with - its channel's presets, its defaults - for
		// every field the request left out, written as if the request had carried it.
		starting, err := h.Gate.Forms.starting(ctx, actor, collection, created, cmd.CustomFields)
		if err != nil {
			return err
		}
		if len(starting) > 0 {
			merged := make(map[string]any, len(cmd.CustomFields)+len(starting))
			for key, value := range cmd.CustomFields {
				merged[key] = value
			}
			for key, value := range starting {
				if value == nil {
					// A field the channel hides, with neither preset nor default: what was
					// sent for it is not the form's (Form.Starting).
					delete(merged, key)
					continue
				}
				merged[key] = value
			}
			cmd.CustomFields = merged
		}
		if len(cmd.CustomFields) > 0 {
			profile, err := h.Gate.gatedProfile(ctx, h.Profiles, collection, created)
			if err != nil {
				return err
			}
			keys := make([]string, 0, len(cmd.CustomFields))
			for key := range cmd.CustomFields {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				filled, err := h.CustomFields.setWithin(
					ctx, actor, created, collection, profile, key, cmd.CustomFields[key], now,
				)
				if err != nil {
					return err
				}
				created = filled
			}
		}
		// And its labels and its members, through the writers that own the two sets: a label from
		// another collection, or a type whose profile carries no LABELS, refuses here and takes the
		// creation with it, as the due date does.
		for position, labelID := range cmd.LabelIDs {
			if err := h.Labels.addWithin(ctx, actor, created, collection, labelID, position, now); err != nil {
				return err
			}
		}
		for position, accountID := range cmd.MemberIDs {
			if err := h.Members.addWithin(ctx, actor, created, collection, accountID, position, now); err != nil {
				return err
			}
		}
		// Last, with every value the request carried already on the entry: the type's form - a
		// channel it closes, a required field, a validation - refuses the creation whole, and so
		// does a column past the first without its required fields.
		if err := h.Gate.Forms.checkCreate(ctx, actor, collection, created); err != nil {
			return err
		}
		return h.Flow.ensureMayEnter(ctx, h.Gate.Structure, collection, created, created.BucketID)
	})
	if err != nil {
		return domain.WorkItem{}, nil, err
	}
	return created, outcome, nil
}

// createAssignment is the decided plan: exactly one of the two fields is set.
type createAssignment struct {
	h        CreateWorkItem
	assignee shared.ID
	pool     *eligiblePool
	// asked is a policy the caller asked for rather than one that applies itself.
	asked bool
}

// assignToCreator makes the new entry the creator's, where the role they hold requires it.
//
// Not optional, and not the caller's to override: re-assigning is a write on an entry that is not
// yet theirs, and it is not a permission this role holds. So naming somebody else is refused rather
// than quietly corrected - a create that silently landed somewhere other than where the client
// asked would be worse than a refusal - and asking a policy to hand the entry out is refused for
// the same reason, since a policy can land it on anybody.
//
// Where the type's profile does not carry ASSIGNMENT, the write below refuses: such a type cannot
// be owned, and a role that may only write what it owns therefore cannot create one. That falls out
// of the capability profile rather than being decided here (I-W3, ADR-0006).
func (h CreateWorkItem) assignToCreator(
	ctx context.Context, actor appshared.ActorContext, path []identity.Scope,
	cmd CreateWorkItemCommand,
) (CreateWorkItemCommand, error) {
	onlyOwn, err := h.Ownership.WritesOnlyWhatIsAssigned(ctx, actor, path)
	if err != nil || !onlyOwn {
		return cmd, err
	}

	if cmd.AutoAssign || (!cmd.AssigneeID.IsZero() && cmd.AssigneeID != actor.AccountID) {
		return CreateWorkItemCommand{}, shared.ErrForbidden.
			WithDetail("items.assignee_must_be_the_creator").
			WithFields(shared.FieldError{
				Path: "/assignee_id", Code: "items.assignee_must_be_the_creator",
			})
	}

	cmd.AssigneeID = actor.AccountID
	return cmd, nil
}

// assignmentPlan reads the command's two assignment fields against the collection's policy and
// decides what - if anything - will put an assignee on the new entry. Nil means the entry is
// created on nobody, which is what a plain create has always meant.
func (h CreateWorkItem) assignmentPlan(
	ctx context.Context, actor appshared.ActorContext, collection domain.Container,
	cmd CreateWorkItemCommand,
) (*createAssignment, error) {
	if cmd.AutoAssign && !cmd.AssigneeID.IsZero() {
		return nil, shared.ErrValidation.
			WithDetail("items.assignee_conflicts_auto_assign").
			WithFields(shared.FieldError{
				Path: "/auto_assign", Code: "items.assignee_conflicts_auto_assign",
			})
	}

	if !cmd.AssigneeID.IsZero() {
		// The person named must be able to see what they are being given - the check that makes
		// an assignment mean anything, asked here exactly as :assign asks it.
		if err := ensureAccountCanSee(
			ctx, h.AutoAssign.Assignment.Visibility, actor, cmd.AssigneeID, collection,
		); err != nil {
			return nil, err
		}
		return &createAssignment{h: h, assignee: cmd.AssigneeID}, nil
	}

	policy := collection.AutoAssign
	if cmd.AutoAssign {
		if policy == nil {
			return nil, autoAssignUnavailableError()
		}
	} else if policy == nil || !policy.Enabled {
		// No explicit ask and no policy that applies itself: the two ways a policy is reached,
		// and neither is this create.
		return nil, nil
	}

	pool, err := h.AutoAssign.eligible(ctx, actor, collection, *policy)
	if err != nil {
		return nil, err
	}
	return &createAssignment{h: h, pool: &pool, asked: cmd.AutoAssign}, nil
}

// apply runs inside the create's transaction, on the row the create just wrote.
func (p *createAssignment) apply(
	ctx context.Context, actor appshared.ActorContext, item domain.WorkItem, now time.Time,
) (domain.WorkItem, *AutoAssignOutcome, error) {
	if p.pool != nil {
		// A policy that applies itself does not apply in a collection that hides assignees: the
		// entry is created on nobody and the outcome says why. Asked for, it is refused like any
		// write of a hidden value.
		if !p.asked {
			profile, err := p.h.AutoAssign.Assignment.Gate.gatedProfileFor(
				ctx, p.h.AutoAssign.Assignment.Profiles, item)
			if err != nil {
				return domain.WorkItem{}, nil, err
			}
			if slices.Contains(profile.Hidden, domain.CapabilityAssignment) {
				return item, &AutoAssignOutcome{Strategy: p.pool.strategy, Code: "items.capability_hidden"}, nil
			}
		}
		written, outcome, err := p.h.AutoAssign.apply(
			ctx, actor, AssignmentCommand{ItemID: item.ID}, *p.pool)
		if err != nil {
			return domain.WorkItem{}, nil, err
		}
		return written, &outcome, nil
	}

	w := p.h.AutoAssign.Assignment
	profile, err := w.Gate.gatedProfileFor(ctx, w.Profiles, item)
	if err != nil {
		return domain.WorkItem{}, nil, err
	}
	if err := item.EnsureAssignable(profile); err != nil {
		return domain.WorkItem{}, nil, err
	}
	// A rule creating an entry for a restricted person makes it unassigned, as automatic
	// assignment leaves an entry nobody eligible could take (UC-PRV-04 checks 3 and 4).
	if restricted, err := restrictedUnderRule(ctx, w.Accounts, actor, p.assignee); err != nil || restricted {
		return item, nil, err
	}
	written, err := w.write(ctx, actor, item, item.Assigned(p.assignee, now),
		0, profile, assigning, now, byHand)
	return written, nil, err
}

// scopeOf resolves which collection the item will live in, and the authorisation path to it.
//
// Read-only and outside the write transaction, because its answer is needed before the permission
// check. Nothing it reads is trusted afterwards: the state that decides whether the write may
// happen is read again inside the transaction that writes, since anything read before it can have
// changed by the time it commits.
func (h CreateWorkItem) scopeOf(
	ctx context.Context, actor appshared.ActorContext, cmd CreateWorkItemCommand,
) (domain.Container, []identity.Scope, error) {
	var collection domain.Container

	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		collectionID := cmd.CollectionID

		if collectionID.IsZero() {
			if cmd.ParentID.IsZero() {
				// Neither was given, so there is nothing to place the item against. Its own code
				// rather than the one for a collection that is really a hub: the fix here is to
				// send a field, not to send a different value.
				return shared.ErrValidation.
					WithDetail("items.collection_or_parent_required").
					WithFields(shared.FieldError{
						Path: "/collection_id", Code: "items.collection_or_parent_required",
					})
			}
			parent, err := h.findParent(ctx, cmd.ParentID)
			if err != nil {
				return err
			}
			collectionID = parent.CollectionID
		}

		found, err := h.findCollection(ctx, collectionID)
		if err != nil {
			return err
		}
		collection = found
		return nil
	})
	if err != nil {
		return domain.Container{}, nil, err
	}

	// The path runs from the tenant downwards: the hub the collection sits in, then the collection
	// itself. A membership held at any of them counts, which is what "the effective permission is the
	// highest role along the path" means. Built by containerPath, which the read side needs for the
	// same reason - two copies of this would eventually disagree about one level.
	return collection, containerPath(collection), nil
}

// levelOfType is the level an entry of a named type lands on where the create names none (choice
// 790): the type's own level where it has one, else the first level the ladder allows here whose
// rung offers the type - so a template's sample story lands on the Story level, not on the Epic
// level above it. Empty leaves the ladder's default, which then answers as it always did.
func (h CreateWorkItem) levelOfType(
	ctx context.Context, collection domain.Container, parent *domain.WorkItem, hierarchy service.Hierarchy,
	shape domain.ItemType, key string,
) (string, error) {
	if h.EntryTypes != nil {
		rows, err := h.EntryTypes.List(ctx)
		if err != nil {
			return "", err
		}
		if t, found := domain.NewEntryTypes(rows).Find(key); found && t.LevelKey != "" {
			if _, offered := hierarchy.Rung(t.LevelKey); offered {
				return t.LevelKey, nil
			}
		}
	}
	offer, err := h.Gate.placing(ctx, collection, parent)
	if err != nil || !offer.wired {
		return "", err
	}
	chosen, err := hierarchy.DefaultLevelWhere(parent, shape, func(rung domain.Level) bool {
		return slices.Contains(offer.entryTypesOn(shape, rung.LevelKey()), key)
	})
	if err != nil {
		return "", nil
	}
	return chosen, nil
}

// build reads the state the placement depends on and turns the command into an item. It runs
// inside the write transaction, so what it checked is still true when the row is written.
func (h CreateWorkItem) build(
	ctx context.Context, actor appshared.ActorContext, cmd CreateWorkItemCommand,
	collectionID shared.ID, now time.Time,
) (domain.WorkItem, error) {
	collection, err := h.findCollection(ctx, collectionID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	if err := collection.EnsureAcceptsItems(); err != nil {
		return domain.WorkItem{}, err
	}

	parent, err := h.parentOf(ctx, cmd.ParentID, collection.ID)
	if err != nil {
		return domain.WorkItem{}, err
	}

	hierarchy, err := h.hierarchy(ctx, collection)
	if err != nil {
		return domain.WorkItem{}, err
	}
	profile, err := hierarchy.Profile(cmd.Type)
	if err != nil {
		return domain.WorkItem{}, err
	}
	asked := cmd.Level
	if asked == "" && cmd.EntryType != "" {
		if asked, err = h.levelOfType(ctx, collection, parent, hierarchy, cmd.Type, cmd.EntryType); err != nil {
			return domain.WorkItem{}, err
		}
	}
	placement, level, err := placeOn(ctx, h.Items, hierarchy, parent, asked, cmd.Type)
	if err != nil {
		return domain.WorkItem{}, err
	}
	// The installation's hierarchy says where the type may sit at all; the collection's structure
	// says whether it offers that level here, and which of the type's fields (domain-model.md §2).
	// Asked after placement, so that an impossible place is answered as one rather than as hidden.
	offer, err := h.Gate.placing(ctx, collection, parent)
	if err != nil {
		return domain.WorkItem{}, err
	}
	if err := offer.requireLevel(cmd.Type, "/type"); err != nil {
		return domain.WorkItem{}, err
	}
	profile = offer.narrow(profile, level)
	if err := requireTypesForms(ctx, h.Options, actor, cmd.EntryType, hubOf(collection), collection.ID); err != nil {
		return domain.WorkItem{}, err
	}
	entryType, profile, err := chooseEntryType(
		ctx, h.EntryTypes, cmd.Type, cmd.EntryType, parent, profile, offer.entryTypesOn(cmd.Type, level), hubOf(collection),
	)
	if err != nil {
		return domain.WorkItem{}, err
	}

	if strings.TrimSpace(cmd.Amount) != "" {
		if err := ensureAmountOffered(ctx, h.Structure, collection, cmd.Type, level); err != nil {
			return domain.WorkItem{}, err
		}
	}

	if cmd.BucketID.IsZero() && placement.ParentID.IsZero() && level == hierarchy.BoardLevel() && profile.Allows(domain.CapabilityBucket) {
		landed, err := landingColumn(ctx, h.Structure, h.Buckets, collection)
		if err != nil {
			return domain.WorkItem{}, err
		}
		cmd.BucketID = landed
	}
	if !cmd.BucketID.IsZero() {
		// Checked against the collection the entry is being created in, before the constructor
		// checks the capability: a column of another collection's board is a reference nothing
		// renders (I-W6).
		if err := ensureBucketOnBoard(ctx, h.Buckets, collection.ID, cmd.BucketID); err != nil {
			return domain.WorkItem{}, err
		}
	}

	id := cmd.ID
	if id.IsZero() {
		id = h.IDs.NewID()
	} else if !id.IsUUIDv7() {
		return domain.WorkItem{}, shared.ErrValidation.
			WithDetail("sync.id_not_uuidv7").
			WithFields(shared.FieldError{Path: "/id", Code: "sync.id_not_uuidv7"})
	}

	orderKey, err := h.itemOrderKey(ctx, collection.ID, placement.ParentID, cmd.BeforeItemID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	item, err := domain.NewWorkItem(domain.NewWorkItemInput{
		ID:           id,
		TenantID:     actor.TenantID,
		CollectionID: collection.ID,
		Type:         cmd.Type,
		ParentID:     placement.ParentID,
		Title:        cmd.Title,
		Notes:        cmd.Notes,
		Amount:       cmd.Amount,
		BucketID:     cmd.BucketID,
		// The creator's locale where the client said nothing, which is what i18n-l10n.md §5 asks
		// for. A guess rather than knowledge, and the honest kind: somebody writing in their own
		// language is the common case, and an entry that stated no language at all would be
		// indexed word by word - which is the worse guess of the two.
		ContentLanguage: languageOr(cmd.ContentLanguage, actor.Locale),
		StartAt:         cmd.StartAt,
		CalendarUID:     cmd.CalendarUID,
		Profile:         profile,
		Path:            placement.PathOf(id),
		Depth:           placement.Depth,
		OrderKey:        orderKey,
		CreatedBy:       actor.AccountID,
		Now:             now,
		Text:            h.Text,
	})
	item.EntryType = entryType
	item.Level = domain.StoredLevel(level)
	return item, err
}

// languageOr answers the stated language, or the fallback where nothing was stated.
func languageOr(stated, fallback string) string {
	if strings.TrimSpace(stated) != "" {
		return stated
	}
	return fallback
}

// hierarchy builds the rules in force: the profiles this tenant sees - the system defaults with
// its own overrides where it has them - and the defaults themselves as the topology (ADR-0006).
//
// Both are needed rather than one. See NewHierarchy: read off a narrowed set alone, "which types
// sit directly under a collection" comes out wrong, and a tenant that took a task's children away
// would find work packages allowed at the top level.
func (h CreateWorkItem) hierarchy(ctx context.Context, collection domain.Container) (service.Hierarchy, error) {
	return Ladders{Profiles: h.Profiles, Structure: h.Structure}.For(ctx, collection)
}

// parentOf reads the item the new one will sit under, or nil when it will sit under the
// collection directly.
func (h CreateWorkItem) parentOf(
	ctx context.Context, parentID, collectionID shared.ID,
) (*domain.WorkItem, error) {
	if parentID.IsZero() {
		return nil, nil
	}

	parent, err := h.findParent(ctx, parentID)
	if err != nil {
		return nil, err
	}
	if parent.CollectionID != collectionID {
		// Invariant I-W3: an item's references live in the same collection. It is also what keeps
		// the permission check honest - the right was asked for at one collection, and a parent
		// somewhere else would place the item under a different one.
		return nil, shared.ErrValidation.
			WithDetail("items.parent_not_in_collection").
			WithParams(map[string]string{"parent_id": parentID.String()}).
			WithFields(shared.FieldError{Path: "/parent_id", Code: "items.parent_not_in_collection"})
	}
	return &parent, nil
}

// findCollection reads the container the item belongs to. Not found and belonging to another
// tenant are one answer, because anything else confirms that another tenant's data exists
// (multi-tenancy.md §2).
func (h CreateWorkItem) findCollection(ctx context.Context, id shared.ID) (domain.Container, error) {
	collection, err := h.Containers.Find(ctx, id)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return domain.Container{}, shared.ErrNotFound.
				WithDetail("items.collection_not_found").
				WithParams(map[string]string{"collection_id": id.String()}).
				WithFields(shared.FieldError{
					Path: "/collection_id", Code: "items.collection_not_found",
				})
		}
		return domain.Container{}, err
	}
	return collection, nil
}

func (h CreateWorkItem) findParent(ctx context.Context, id shared.ID) (domain.WorkItem, error) {
	parent, err := h.Items.Find(ctx, id)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return domain.WorkItem{}, shared.ErrNotFound.
				WithDetail("items.parent_not_found").
				WithParams(map[string]string{"parent_id": id.String()}).
				WithFields(shared.FieldError{Path: "/parent_id", Code: "items.parent_not_found"})
		}
		return domain.WorkItem{}, err
	}
	return parent, nil
}

// itemOrderKey ranks the new item: in front of the sibling the caller named, or after the last one.
//
// The anchored half is the move's `rankAt` with nothing moving out of the way, and deliberately so
// - one meaning of "before this entry" across creating and moving, one refusal when the sibling is
// somewhere else, and one place where a fractional index is computed from two neighbours
// (offline-sync.md §4.2).
func (h CreateWorkItem) itemOrderKey(
	ctx context.Context, collectionID, parentID, beforeID shared.ID,
) (string, error) {
	if beforeID.IsZero() {
		return h.nextItemOrderKey(ctx, collectionID, parentID)
	}

	// Nothing is excluded: the entry being placed is not in the table yet, and the query reads a
	// zero identifier as "leave every row in the level".
	previous, next, err := h.Items.Neighbours(
		ctx, repository.Level{CollectionID: collectionID, ParentID: parentID}, beforeID, "",
	)
	if err != nil {
		return "", err
	}
	if next == "" {
		// The sibling named is not at this level - another collection, another parent, or nothing
		// at all. Its own answer rather than a silent append, which is what the move says too.
		return "", shared.ErrValidation.
			WithDetail("items.before_item_not_in_level").
			WithParams(map[string]string{"before_item_id": beforeID.String()}).
			WithFields(shared.FieldError{
				Path: "/before_item_id", Code: "items.before_item_not_in_level",
			})
	}
	return service.OrderKeyBetween(previous, next)
}

// nextItemOrderKey ranks the new item after its last sibling.
func (h CreateWorkItem) nextItemOrderKey(
	ctx context.Context, collectionID, parentID shared.ID,
) (string, error) {
	last, err := h.Items.LastOrderKey(ctx, collectionID, parentID)
	if err != nil {
		return "", err
	}
	return service.OrderKeyAfter(last)
}

// recordChange writes what an offline client has to be told (offline-sync.md §3.1), and states
// the merge rule for every field it carries - the Definition of Done asks for one per new field.
//
// `title`, `notes` and `content_language` are scalar attributes: last writer wins per field,
// decided by the HLC. `calendar_uid` is server-side and never merged: written once by the create,
// it reaches a device inside the UPSERT like the provenance fields do (offline-sync.md §4.2).
// `order_key` is a fractional index and merges by itself. `parent_id`, `path` and `depth` are the
// hierarchy, which is last writer wins with cycle detection on the server - a move that would
// make a cycle is rejected rather than merged (offline-sync.md §4.2). `completion` is the status
// field with meaning, where a reopen is never silently discarded. `version` and `collection_id`
// are decided server-side and never merged: one is derived, the other changes only through a move,
// which is a use case of its own.
func (h CreateWorkItem) recordChange(
	ctx context.Context, item domain.WorkItem, actor appshared.ActorContext, snapshot map[string]any,
) error {
	return h.Changes.Record(ctx, changelog.Change{
		TenantID: item.TenantID,
		Entity:   itemTarget,
		EntityID: item.ID,
		Op:       changelog.Upsert,
		// The visibility filter a pull applies. An item is visible to a device subscribed to its
		// collection, at every level of the subtree - which is why the collection is denormalised
		// onto the row rather than resolved through the parent chain.
		ContainerID: item.CollectionID,
		ActorID:     actor.AccountID,
		HLC:         h.HLC.Next(),
		Payload:     snapshot,
	})
}

// namedPartOf is the parent in another place a create names, read and judged readable before the
// transaction.
type namedPartOf struct {
	parent     domain.WorkItem
	collection shared.ID
}

// partOfOf reads the parent in another place the create names, nil where it names none: never
// with a tree parent, readable or not found, not in the trash, and only once the release is
// complete.
func (h CreateWorkItem) partOfOf(ctx context.Context, actor appshared.ActorContext, cmd CreateWorkItemCommand) (*namedPartOf, error) {
	if cmd.PartOfID.IsZero() {
		return nil, nil
	}
	if !cmd.ParentID.IsZero() {
		return nil, shared.ErrConflict.WithDetail("items.parent_has_part_of").
			WithFields(shared.FieldError{Path: "/part_of_id", Code: "items.parent_has_part_of"})
	}
	if h.PartOf.Parts == nil || h.PartOf.Permits == nil {
		return nil, shared.ErrInternal.WithCause(errors.New("a parent in another place is not wired"))
	}
	parent, collection, err := h.PartOf.readableParent(ctx, actor, cmd.PartOfID)
	if err != nil {
		return nil, err
	}
	if parent.DeletedAt != nil {
		return nil, shared.ErrConflict.WithDetail("items.parent_trashed").
			WithFields(shared.FieldError{Path: "/part_of_id", Code: "items.parent_trashed"})
	}
	if err := h.PartOf.Gate.Release.requireRelease(ctx); err != nil {
		return nil, err
	}
	return &namedPartOf{parent: parent, collection: collection.ID}, nil
}

// placePartOf judges the parent against the new entry (D-10) and writes it, in the create's
// transaction; the entry answers its version after the write.
func (h CreateWorkItem) placePartOf(
	ctx context.Context, collection domain.Container, item, parent domain.WorkItem, now time.Time,
) (domain.WorkItem, error) {
	chain, ended, err := h.PartOf.Parts.Chain(ctx, parent.ID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	hierarchy, err := Ladders{Profiles: h.Profiles, Structure: h.Gate.Structure}.For(ctx, collection)
	if err != nil {
		return domain.WorkItem{}, err
	}
	if err := hierarchy.PartOfAllowed(item, parent, chain, ended); err != nil {
		return domain.WorkItem{}, err
	}
	next := item
	next.PartOf, next.UpdatedAt = parent.ID, now
	if err := h.PartOf.Parts.SetPartOf(ctx, next, item.Version); err != nil {
		return domain.WorkItem{}, err
	}
	next.Version = item.Version + 1
	return next, nil
}

// recordAudit writes the evidence, inside the same transaction as the change (test AT-5).
//
// The title is user content, so it is recorded as a fingerprint rather than as itself (rule 10,
// audit.md §4): enough to see that two entries concern the same title, not enough to read it. The
// notes are not recorded at all - a fingerprint of a free text field answers no question an
// auditor asks, and hashing it is a claim that it might.
func (h CreateWorkItem) recordAudit(
	ctx context.Context, item domain.WorkItem, actor appshared.ActorContext, now time.Time,
) error {
	var parent any
	if !item.ParentID.IsZero() {
		parent = item.ParentID.String()
	}

	return h.Audit.Append(ctx, audit.Entry{
		TenantID:   item.TenantID,
		OccurredAt: now,
		Action:     ItemCreatedAction,
		Outcome:    audit.OutcomeSuccess,
		Severity:   audit.SeverityInfo,
		ActorKind:  actor.Kind,
		ActorID:    actor.AccountID,
		ActorLabel: actor.AccountName,
		TargetType: itemTarget,
		TargetID:   item.ID,
		Context:    audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(
			audit.Change{Field: "type", Classification: audit.Open, To: string(item.Type)},
			audit.Change{Field: "collection_id", Classification: audit.Open, To: item.CollectionID.String()},
			audit.Change{Field: "parent_id", Classification: audit.Open, To: parent},
			audit.Change{Field: "depth", Classification: audit.Open, To: strconv.Itoa(item.Depth)},
			audit.Change{Field: "title", Classification: audit.Sensitive, To: item.Title},
		),
	})
}

// ItemOutput is the shape every channel returns: the field names of the contract
//
// Exported because the lifecycle context answers an entry too: `:retain` hands back the entry it
// took out of a retention period, and a second mapper for the same shape would be a second place
// for a field to be forgotten. It is a pure function over the aggregate - no ports, no decisions -
// which is what makes one service package reading another's a definition rather than a dependency.
// (api/openapi.yaml, schema WorkItem), so that a REST response, an MCP tool result and an
// automation action result describe the item in the same words.
func ItemOutput(item domain.WorkItem) usecase.Output {
	out := usecase.Output{
		"id":            item.ID.String(),
		"type":          string(item.Type),
		"collection_id": item.CollectionID.String(),
		"parent_id":     nil,
		"path":          item.Path,
		"depth":         item.Depth,
		"title":         item.Title,
		// Always present, as null for an entry with none: a list draws the amount before every
		// title, and a key that appeared only once somebody typed one is a special case.
		"amount": stringOrNil(item.Amount),
		// Read off the item rather than written out as three nulls. A create never produces a
		// completed item, and the read side returns this same projection for one that is
		// - a completion that reported itself open would be a lie a client acts on.
		"completion": map[string]any{
			"is_completed": item.Completion.IsCompleted,
			"completed_at": timeOrNil(item.Completion.CompletedAt),
			"completed_by": idOrNil(item.Completion.CompletedBy),
		},
		// How often it went from open to done, which a list ranks what it can bring back by.
		"completion_count": item.CompletionCount,
		// Always present, as null for an entry on no board. A field that appeared only once
		// somebody had dragged the card into a column is one a client cannot read unconditionally.
		"bucket_id": idOrNil(item.BucketID),
		// The same, for the same reason: null for an entry nobody is on. The member list is not
		// here - it is a set beside the row, read through its own endpoint, exactly as the labels
		// are.
		"assignee_id": idOrNil(item.AssigneeID),
		// Always present, as null for an entry with none, for the reason the bucket is: a field
		// that appeared only once somebody had chosen a picture is one a client cannot read
		// unconditionally.
		"cover": coverOutput(item.Cover),
		// Always present, as an empty object for an entry carrying none: a client renders a form
		// from the definitions and reads the values from here, and null would make it special-case
		// the ordinary case.
		"custom_fields": customFieldsOutput(item.CustomFields),
		"order_key":     item.OrderKey,
		// The schedule, always present and null for an entry that has none. The flag rides
		// along even then: a client renders "all day or not" unconditionally, and the stored
		// default is false.
		"start_at":      timeOrNil(item.StartAt),
		"due_at":        dueTimeOrNil(item.Due),
		"due_date_only": item.Due != nil && item.Due.DateOnly,
		"due_time_zone": dueZoneOrNil(item.Due),
		// Always present, as null for an entry whose language nobody stated: a client's language
		// picker reads it back to show what the entry is indexed under, and a missing key would
		// read as "this server does not know about languages".
		"content_language": stringOrNil(item.ContentLanguage),
		// Always present, as null for an entry no calendar client made: the address the tree
		// answers the entry at, where a client chose one (offline-sync.md §4.2).
		"calendar_uid": stringOrNil(item.CalendarUID),
		"archived_at":  timeOrNil(item.ArchivedAt),
		"deleted_at":   timeOrNil(item.DeletedAt),
		"created_by":   item.CreatedBy.String(),
		"created_at":   item.CreatedAt,
		"updated_at":   item.UpdatedAt,
		"version":      item.Version,
		// The entry's number in its collection - with the collection's handle, its ticket key
		// (ADR-0094). Null only before the store has drawn one.
		"number": int64OrNil(item.Number),
		// The key of the entry's type, its level's own where it has none (UC-FLW-01).
		"entry_type": entryTypeKeyOf(item),
		// The key of the level it stands on, its shape's system level where it has none.
		"level": item.EffectiveLevel(),
		// Its status in the workflow its collection runs for its type, null where none runs
		// (UC-FLW-02).
		"status": stringOrNil(item.Status),
	}
	if !item.ParentID.IsZero() {
		out["parent_id"] = item.ParentID.String()
	}
	if item.Notes != "" {
		out["notes"] = item.Notes
	}
	if !item.OriginJumbleID.IsZero() {
		// Provenance: which jumble entry this item came from. Present only where it is
		// true, because most items were never in the jumble at all.
		out["origin_jumble_id"] = item.OriginJumbleID.String()
	}
	if !item.RecurrenceRuleID.IsZero() {
		// Which series the entry belongs to - the template and every occurrence alike, so
		// it says that a series is involved and not which end.
		out["recurrence_rule_id"] = item.RecurrenceRuleID.String()
	}
	if !item.RecurrenceSourceID.IsZero() {
		// Which end: only an occurrence carries the entry it was copied from, so a row can mark
		// the two differently and an occurrence can link up to its template.
		out["recurrence_source_id"] = item.RecurrenceSourceID.String()
	}
	if item.Retention != nil {
		// §6: an entry in a running retention period says what is coming, when, and under which
		// rule - and whether it can be taken out, which is what a client puts a button behind.
		announced := map[string]any{
			"action":     item.Retention.Action,
			"policy_id":  item.Retention.PolicyID.String(),
			"can_retain": !item.Retention.RetentionBlocked(),
		}
		if !item.Retention.EffectiveAt.IsZero() {
			announced["effective_at"] = item.Retention.EffectiveAt
		}
		if item.Retention.RetentionBlocked() {
			// What is stopping it. There is no date on a blocked entry and nothing to take it out
			// of: the rule is not waiting, it is being overruled.
			announced["blocked_by"] = item.Retention.BlockedBy
		}
		out["retention"] = announced
	}
	return out
}

// dueTimeOrNil and dueZoneOrNil spell the trio's optional halves the way every other optional
// field of the projection is spelled: null for an entry that has none.
func dueTimeOrNil(due *domain.DueDate) any {
	if due == nil {
		return nil
	}
	return due.At
}

func dueZoneOrNil(due *domain.DueDate) any {
	if due == nil || due.TimeZone == "" {
		return nil
	}
	return due.TimeZone
}

// Descriptor is the catalogue entry. Registering it is what makes the use case reachable through
// REST, MCP and automation at once (arc42 §4).
func (h CreateWorkItem) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       CreateWorkItemName,
		Permission: service.PermissionWriteItems,
		Summary: "Creates an entry on a level of the collection's ladder, over one of three shapes - " +
			"work, part or step. The ladder says which levels stand alone and which sit under which. " +
			"Which combinations are permitted is configured per workspace rather than fixed, " +
			"so a refusal names the reason rather than the rule.",
		SideEffects: "Writes the item, announces " + string(event.ItemCreated) +
			", records a change for offline clients, and writes an audit entry. When an assignee " +
			"is named or an assignment policy applies, additionally writes the assignment with " +
			"everything :assign writes, " + string(event.ItemAssigned) + " included.",
		TokenScope: itemsWrite,
		Input: []usecase.Field{
			{
				Name: "id", Kind: usecase.KindID,
				CallerOnly: true,
				Description: "The identifier the caller minted, a UUIDv7. Offline clients assign " +
					"their own so that an entry created away from the server has its final " +
					"identity at once; leave it out and the server mints one.",
			},
			{
				Name: "type", Kind: usecase.KindString, Required: true,
				Enum: []string{
					string(domain.ItemTask), string(domain.ItemWorkPackage), string(domain.ItemActivity),
				},
				Description: "The shape: TASK is work, WORK_PACKAGE a part, ACTIVITY a step; level names the level of it.",
			},
			{
				Name: "title", Kind: usecase.KindString, Required: true,
				Description: "Up to 500 characters, on one line. Longer text belongs in the notes.",
			},
			{
				Name: "collection_id", Kind: usecase.KindID,
				Description: "The collection the item belongs to. May be omitted when parent_id " +
					"is given: the collection is then the parent's.",
			},
			{
				Name: "parent_id", Kind: usecase.KindID,
				Description: "The item this one sits in. Omitted for a task, which sits in the collection.",
			},
			{
				Name: "notes", Kind: usecase.KindString,
				Description: "Markdown, not rendered by the server. Only for types whose profile " +
					"carries the NOTES capability; on one that does not, sending it is refused " +
					"rather than ignored.",
			},
			{
				Name: "amount", Kind: usecase.KindString,
				Description: "How much of it - \"2\", \"1 kg\" - beside the title: one line, at most " +
					"40 characters, empty for none. Only where the collection's structure carries " +
					"AMOUNT for the type; elsewhere it is refused rather than ignored.",
			},
			{
				Name: "part_of_id", Kind: usecase.KindID,
				Description: "A parent in another collection, set in the same transaction. Not " +
					"together with parent_id; refused as setEntryPartOf refuses it.",
			},
			{
				Name: "level", Kind: usecase.KindString,
				Description: "The key of a level of the collection's ladder, of the shape type names. " +
					"Omitted: under a parent the first level the ladder allows there for that shape, " +
					"without one its first standalone level of that shape; with an entry_type named, its " +
					"own level where it has one, else the first such level that offers it.",
			},
			{
				Name: "entry_type", Kind: usecase.KindString,
				Description: "The key of a type of the entry's level the workspace offers; omitted is " +
					"the level's own. An archived type, another level's, or one the parent's type " +
					"does not allow underneath is refused. A type other than the level's own needs " +
					"Workflows' option Types and forms in use at the collection's hub.",
			},
			{
				Name: "bucket_id", Kind: usecase.KindID,
				Description: "The column of the collection's board the entry starts in. It has to " +
					"be on this collection's board, and only a type whose profile carries BUCKET " +
					"has one - a board belongs to a collection, so only the entries directly in it " +
					"have a place on it.",
			},
			{
				Name: "content_language", Kind: usecase.KindString,
				Description: "The language the title and the notes are written in, as a BCP 47 " +
					"tag: it decides which text search configuration the entry is indexed under. " +
					"Omitted takes the creator's locale. A language this installation cannot " +
					"index is stored and indexed word by word rather than refused; " +
					"/meta/capabilities lists the ones it can under text_languages.",
			},
			{
				Name: "assignee_id", Kind: usecase.KindID,
				Description: "The account to put the new entry on, with the same rules as " +
					":assign: the person has to be able to see the entry, and one who cannot is " +
					"refused rather than stored. Cannot be combined with auto_assign - a named " +
					"person and a policy cannot both decide one field.",
			},
			{
				Name: "auto_assign", Kind: usecase.KindBool,
				Description: "Hand the new entry out by the collection's assignment policy, " +
					"explicitly. Refused when the collection has no policy. Without this flag an " +
					"enabled policy applies itself anyway; a policy that is not enabled runs only " +
					"when this asks. The response's auto_assign object says what happened - " +
					"including that nobody was eligible, which leaves the entry unassigned rather " +
					"than failing the creation.",
			},
			{
				Name: "start_at", Kind: usecase.KindString, Format: usecase.FormatDateTime,
				Description: "When the work begins, RFC 3339 - the timeline view's field. " +
					"Omitted for an entry with no start.",
			},
			{
				Name: "calendar_uid", Kind: usecase.KindString,
				Description: "The UID a calendar client knows the entry by, for an entry made " +
					"through one: the CalDAV tree answers it at that address from then on. Set " +
					"once, never changed, unique in the workspace; up to 255 characters of a " +
					"URL path segment. Leave it out for an entry no calendar client made.",
			},
			{
				Name: "due_at", Kind: usecase.KindString, Format: usecase.FormatDateTime,
				Description: "When the entry is due, RFC 3339, with the same rules as the due " +
					"date route: the entry is created already carrying it, and the scheduler " +
					"hears " + string(event.ItemDueChanged) + " beside the create.",
			},
			{
				Name: "due_date_only", Kind: usecase.KindBool,
				Description: "True for an all-day due date: due_at is read as a date in " +
					"due_time_zone, never as an instant. Refused without due_at.",
			},
			{
				Name: "due_time_zone", Kind: usecase.KindString,
				Description: "The IANA time zone the due date is local to, such as " +
					"Europe/Berlin. Refused without due_at.",
			},
			{
				Name: "label_ids", Kind: usecase.KindIDList,
				Description: "Labels of the entry's collection to put on it as it is created, " +
					"with the rules of PUT /items/{id}/labels/{labelId}: only a type whose " +
					"profile carries LABELS, and only labels of this collection. A refusal " +
					"names the element and takes the whole creation with it.",
			},
			{
				Name: "custom_fields", Kind: usecase.KindObject,
				Description: "The custom field values the entry is created with, as a map of " +
					"key to value, with the rules of PUT /items/{id}/custom-fields/{key}: a key " +
					"nothing defines in the collection's scope, a definition this type does not " +
					"carry, or a value of the wrong kind refuses the whole creation. Each key is " +
					"written as its own change, which is the per-key merge rule offline " +
					"synchronisation depends on.",
			},
			{
				Name: "cover", Kind: usecase.KindObject,
				Description: "The cover the entry is created with: {kind: COLOR, color_token} " +
					"or {kind: IMAGE, media_id}, with the rules of PUT /items/{id}/cover. Only a " +
					"type whose profile carries COVER has one; a token the design system does " +
					"not name, or an image the media context will not stand behind, refuses the " +
					"whole creation rather than creating an entry without the cover asked for.",
			},
			{
				Name: "before_item_id", Kind: usecase.KindID,
				Description: "The sibling to rank the new entry in front of, at the level it is " +
					"created at. Omitted puts it at the end. A sibling that is not at that " +
					"level is refused by name rather than appended silently, which is what a " +
					"move says too.",
			},
			{
				Name: "member_ids", Kind: usecase.KindIDList,
				Description: "Accounts to put on the entry's member list as it is created, with " +
					"the rules of PUT /items/{id}/members/{accountId}: only a type whose " +
					"profile carries MEMBERS, and only people who can see the entry. A refusal " +
					"names the element and takes the whole creation with it.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemCreatedAction, TargetType: itemTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{Verb: activity.ItemCreated},
		Handler:  usecase.HandlerFunc(h.invoke),
	}
}

// invoke is the adapter between the catalogue's untyped input and the typed command. It is the
// only place that mapping happens, for all three channels.
func (h CreateWorkItem) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	id, err := in.ID("id")
	if err != nil {
		return nil, err
	}
	collectionID, err := in.ID("collection_id")
	if err != nil {
		return nil, err
	}
	parentID, err := in.ID("parent_id")
	if err != nil {
		return nil, err
	}
	bucketID, err := in.ID("bucket_id")
	if err != nil {
		return nil, err
	}
	partOfID, err := in.ID("part_of_id")
	if err != nil {
		return nil, err
	}
	assigneeID, err := in.ID("assignee_id")
	if err != nil {
		return nil, err
	}
	labelIDs, err := in.IDList("label_ids")
	if err != nil {
		return nil, err
	}
	memberIDs, err := in.IDList("member_ids")
	if err != nil {
		return nil, err
	}
	beforeItemID, err := in.ID("before_item_id")
	if err != nil {
		return nil, err
	}
	cover, err := coverOf(in)
	if err != nil {
		return nil, err
	}
	customFields, err := customFieldsOf(in)
	if err != nil {
		return nil, err
	}

	cmd := CreateWorkItemCommand{
		ID:              id,
		Type:            domain.ItemType(in.String("type")),
		CollectionID:    collectionID,
		ParentID:        parentID,
		PartOfID:        partOfID,
		Title:           in.String("title"),
		Notes:           in.String("notes"),
		Amount:          in.String("amount"),
		EntryType:       in.String("entry_type"),
		Level:           in.String("level"),
		BucketID:        bucketID,
		AssigneeID:      assigneeID,
		AutoAssign:      in.Bool("auto_assign"),
		ContentLanguage: in.String("content_language"),
		CalendarUID:     in.String("calendar_uid"),
		LabelIDs:        labelIDs,
		MemberIDs:       memberIDs,
		BeforeItemID:    beforeItemID,
		Cover:           cover,
		CustomFields:    customFields,
	}
	if raw := in.String("start_at"); raw != "" {
		startAt, err := parseInstantField(raw, "start_at")
		if err != nil {
			return nil, err
		}
		cmd.StartAt = &startAt
	}
	// The trio parses whenever any of its members was sent, so a qualifier without its date is
	// refused here by the same rule the route applies - not silently dropped.
	if in.Present("due_at") || in.Present("due_date_only") || in.Present("due_time_zone") {
		if cmd.Due, err = dueDateOf(in); err != nil {
			return nil, err
		}
	}

	item, outcome, err := h.Execute(ctx, actor, cmd)
	if err != nil {
		return nil, err
	}

	out, err := h.Gate.Answer(ctx, h.UnitOfWork, actor, item)
	if err != nil {
		return nil, err
	}
	if outcome != nil {
		out = outcome.output(out)
	}
	return out, nil
}

// customFieldsOutput is how the entry's custom field document reaches a projection. A copy, because
// a projection that handed out the aggregate's own map would let a caller change what was stored.
func customFieldsOutput(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[key] = value
	}
	return out
}

// atListElement moves a refusal's field findings under the list element that caused it: a label
// the standalone route refuses at `/label_id` was, on a create, the second entry of `/label_ids`,
// and a client puts the message under the control that sent it (api-guidelines.md §3). Anything
// that is not a validation error passes through as it is.
// customFieldsOf reads the values document the catalogue only checked the shape of. What each
// value may be is the definition's question, and the definition is data a tenant wrote.
func customFieldsOf(in usecase.Input) (map[string]any, error) {
	raw, sent := in["custom_fields"]
	if !sent || raw == nil {
		return nil, nil
	}
	values, isDocument := raw.(map[string]any)
	if !isDocument {
		return nil, shared.ErrValidation.
			WithDetail("items.custom_fields_malformed").
			WithFields(shared.FieldError{Path: "/custom_fields", Code: "items.custom_fields_malformed"})
	}
	return values, nil
}

// coverOf reads the cover document the catalogue only checked the shape of.
//
// The members are read one by one rather than through a JSON round trip, for the reason the filter
// tree is: the catalogue's input is a map that came from three channels, and a marshal-unmarshal
// here would be a fourth spelling of the same document. What each member may be is the domain's
// question - `NewCover` refuses a contradiction - and this only says which member is which.
func coverOf(in usecase.Input) (*CoverCommand, error) {
	raw, sent := in["cover"]
	if !sent || raw == nil {
		return nil, nil
	}
	document, isDocument := raw.(map[string]any)
	if !isDocument {
		return nil, shared.ErrValidation.
			WithDetail("items.cover_malformed").
			WithFields(shared.FieldError{Path: "/cover", Code: "items.cover_malformed"})
	}
	cmd := CoverCommand{
		Kind:       domain.CoverKind(coverText(document, "kind")),
		ColorToken: coverText(document, "color_token"),
	}
	if raw := coverText(document, "media_id"); raw != "" {
		mediaID, err := shared.ParseID(raw)
		if err != nil {
			return nil, shared.ErrValidation.
				WithDetail("items.cover_media_id_malformed").
				WithFields(shared.FieldError{
					Path: "/cover/media_id", Code: "items.cover_media_id_malformed",
				})
		}
		cmd.MediaID = mediaID
	}
	return &cmd, nil
}

// coverText reads one member as a string, and reads anything else as absent: a number where a
// token belongs is a contradiction the domain names, not something to guess the spelling of.
func coverText(document map[string]any, member string) string {
	text, isText := document[member].(string)
	if !isText {
		return ""
	}
	return strings.TrimSpace(text)
}

// atField re-reports a writer's field findings under the name the create's own request used: a
// refusal that said `/kind` on `PUT /items/{id}/cover` is, on a create, something inside `/cover`.
func atField(err error, field string) error {
	var typed *shared.Error
	if !errors.As(err, &typed) || len(typed.Fields) == 0 {
		return err
	}
	fields := make([]shared.FieldError, 0, len(typed.Fields))
	for _, each := range typed.Fields {
		fields = append(fields, shared.FieldError{
			Path: field + each.Path, Code: each.Code, Params: each.Params,
		})
	}
	return typed.WithFields(fields...)
}

func atListElement(err error, list string, position int) error {
	var typed *shared.Error
	if !errors.As(err, &typed) || len(typed.Fields) == 0 {
		return err
	}
	fields := make([]shared.FieldError, 0, len(typed.Fields))
	for _, field := range typed.Fields {
		fields = append(fields, shared.FieldError{
			Path: list + "/" + strconv.Itoa(position), Code: field.Code, Params: field.Params,
		})
	}
	return typed.WithFields(fields...)
}
