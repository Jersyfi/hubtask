// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package suggestion is the application layer of what AI proposed.
//
// Three use cases and one rule that shapes all of them: **accepting is an ordinary write**. There
// is no path in this package that changes an entry — what `AcceptSuggestion` does is call the use
// case a person would call, with that person as the actor, so the permission check, the validation,
// the event, the history entry and the metric are the ones that would have happened anyway. A
// suggestion cannot grant anybody anything, which is not a promise this package makes but a
// consequence of it having no other way to write.
package suggestion

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	agentdomain "github.com/Jersyfi/hubtask/core/domain/model/agent"

	repository "github.com/Jersyfi/hubtask/core/application/repository/suggestion"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/suggestion"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	ListSuggestionsName   = "ListSuggestions"
	AcceptSuggestionName  = "AcceptSuggestion"
	DismissSuggestionName = "DismissSuggestion"

	// suggestionsScope is the registry's scope. A suggestion is about an entry, so reading and
	// answering them travels with the entry's own scope rather than having a third one: somebody
	// who may write items may answer proposals about them.
	suggestionsRead  = "items:read"
	suggestionsWrite = "items:write"

	suggestionTarget = "ai_suggestion"
)

// The audit codes. Creating one is the producer's; answering one is a person's, and the two
// answers are separate actions because "accepted" and "turned down" are different facts about a
// workspace's relationship with its AI.
const (
	SuggestionRecordedAction  audit.Action = "ai.suggestion_recorded"
	SuggestionsReadAction     audit.Action = "ai.suggestions_read"
	SuggestionAcceptedAction  audit.Action = "ai.suggestion_accepted"
	SuggestionDismissedAction audit.Action = "ai.suggestion_dismissed"
)

// Catalogue is the slice of the use case registry accepting needs: run one use case by name.
//
// An interface rather than the registry, for the bulk's reason exactly - the registry is built
// *from* these descriptors, so a direct dependency would be a cycle the composition root cannot
// wire - and for one more that matters here: what this package can do to a workspace is exactly
// what it can name, and a narrow seam is what makes that reviewable.
type Catalogue interface {
	Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error)
}

// Authorizer is the application layer's one question.
type Authorizer interface {
	Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error
}

// Targets is how a suggestion's target is checked: does it exist, may this actor see it, and what
// does it look like now.
//
// The digest is the target's own, computed by whoever produced the suggestion and recomputed here.
// It lives behind a port rather than in this package because what makes a work item's state is the
// work item's business - a suggestion has no opinion about which fields count.
type Targets interface {
	// Digest answers the fingerprint of the target's current state, or an error wrapping
	// shared.ErrNotFound when it is gone. Reading it is what proves the actor may see the target
	// at all, which is why there is no separate visibility question.
	Digest(ctx context.Context, actor appshared.ActorContext, targetType domain.TargetType, targetID shared.ID) ([]byte, error)
	// Subject reads the same, and answers whose an entry is beside the fingerprint: what a
	// permission question along the entry's own path needs (entryRequest).
	Subject(ctx context.Context, actor appshared.ActorContext, targetType domain.TargetType, targetID shared.ID) (Subject, error)
}

// Cases is what the three use cases share.
type Cases struct {
	Suggestions repository.Suggestions
	Targets     Targets
	Authorizer  Authorizer
	// Catalogue is how an acceptance writes. The only way this package writes anything.
	Catalogue  Catalogue
	Audit      audit.Sink
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	// Requests holds the words a question is asked with where it has no material of its own to
	// read, and IDs names the row. Both nil in a build that asks no such question.
	Requests repository.Requests
	IDs      clock.IDGenerator
	// Material is the same source the producer reads, asked at the asking so that a question
	// with nothing to work with - an empty entry, or one whose content is kept out of AI - is
	// refused now rather than queued for nothing, and a person who keeps their own content out is
	// told no AI action is theirs. Nil skips both, a build without the rule.
	Material Sources
	// Containers is how a listing checks that a proposed destination is still in the shared set.
	// Nil answers a proposal's destination as it was stored.
	Containers ContainerFinder
	// Marks keeps the provenance of what an acceptance wrote beyond the suggestion's own retention
	// (ai-first.md §2.1, AI-2); nil keeps none.
	Marks MarkWriter
}

// MarkWriter writes an accepted AI value's mark inside the acceptance's transaction.
type MarkWriter interface {
	InsertMark(ctx context.Context, m agentdomain.Mark) error
}

// ContainerFinder reads one container inside the caller's transaction, judging no permission.
type ContainerFinder interface {
	Find(ctx context.Context, id shared.ID) (work.Container, error)
}

// ListSuggestions answers what stands against one entry.
type ListSuggestions struct{ Cases Cases }

// ListQuery is the input, typed.
type ListQuery struct {
	TargetType domain.TargetType
	TargetID   shared.ID
	Status     domain.Status
	Cursor     string
	Size       int
}

// Execute answers one page.
func (h ListSuggestions) Execute(
	ctx context.Context, actor appshared.ActorContext, query ListQuery,
) (repository.Page, error) {
	c := h.Cases
	if query.TargetType == domain.TargetAccount {
		// A draft for the person who asked is theirs alone, wherever they hold their role: the
		// check is that they are the account (`ownDraft`, read below as the target's digest), not a
		// permission at the workspace a hub's administrator may not hold. Which kinds the page
		// holds is the token's: each kind is read under its own scope (`ownScope`).
		if err := ownAccount(actor, query.TargetID); err != nil {
			return repository.Page{}, err
		}
		if err := actor.RequireAnyScope(automationScope, suggestionsRead); err != nil {
			return repository.Page{}, err
		}
	} else if query.TargetType == domain.TargetWorkItem {
		// About an entry: read along the entry's own path, so that a role held on its hub, its
		// collection or the entry itself counts - a reader of one hub reads its proposals, a
		// summary of a discussion included (UC-AI-04 check 8). The read is the visibility question
		// and refuses as reading the entry does.
		var subject Subject
		if err := c.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			subject, err = c.Targets.Subject(ctx, actor, query.TargetType, query.TargetID)
			return err
		}); err != nil {
			return repository.Page{}, err
		}
		request := readsEntry(subject, query.TargetID, SuggestionsReadAction, query.TargetID)
		request.TokenScope = suggestionsRead
		if err := c.Authorizer.Authorize(ctx, actor, request); err != nil {
			return repository.Page{}, err
		}
	} else if err := c.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionRead,
		Path:       pathOfTarget(query.TargetType, query.TargetID),
		Action:     SuggestionsReadAction,
		TokenScope: suggestionsRead,
		TargetType: suggestionTarget,
		TargetID:   query.TargetID,
	}); err != nil {
		return repository.Page{}, err
	}
	if !query.TargetType.Valid() {
		return repository.Page{}, shared.ErrValidation.
			WithDetail("suggestions.target_type_unknown").
			WithFields(shared.FieldError{Path: "/target_type", Code: "suggestions.target_type_unknown"})
	}
	if query.Status != "" && !query.Status.Valid() {
		return repository.Page{}, shared.ErrValidation.
			WithDetail("suggestions.status_unknown").
			WithFields(shared.FieldError{Path: "/status", Code: "suggestions.status_unknown"})
	}

	var page repository.Page
	err := c.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		// The target is read first, and that read is the visibility check: a suggestion about an
		// entry is exactly as readable as the entry, and asking the entry is how that stays one
		// rule rather than two. An entry the actor cannot see answers not-found, which is what it
		// would answer for the entry itself.
		if _, err := c.Targets.Digest(ctx, actor, query.TargetType, query.TargetID); err != nil {
			return err
		}
		found, err := c.Suggestions.List(ctx, repository.Query{
			TargetType: query.TargetType, TargetID: query.TargetID,
			Status: query.Status, Cursor: query.Cursor, Size: query.Size,
		})
		if err != nil {
			return err
		}
		page = found
		if query.TargetType == domain.TargetAccount {
			page.Items = ownKinds(actor, page.Items)
		}
		return c.narrowDestinations(ctx, page.Items)
	})
	if err != nil {
		return repository.Page{}, err
	}
	return page, nil
}

// narrowDestinations leaves a jumble proposal's destination out of the answer where it has left the
// shared set since it was proposed - trashed, archived by its own stamp or its hub's, or its hub
// made private. Every destination is chosen from the shared set, which every reader of the jumble
// may read, so this is a defence rather than the rule: an identifier of a container a reader has
// no way to see is not answered to them (security.md T-04), and a destination nobody may create in
// any more is not offered as one.
func (c Cases) narrowDestinations(ctx context.Context, proposals []domain.Suggestion) error {
	if c.Containers == nil {
		return nil
	}
	for i, proposal := range proposals {
		if proposal.TargetType != domain.TargetJumbleEntry {
			continue
		}
		id, named := proposal.Payload[collectionKey].(string)
		if !named {
			continue
		}
		stays, err := c.stillShared(ctx, id)
		if err != nil {
			return err
		}
		if stays {
			continue
		}
		payload := make(map[string]any, len(proposal.Payload))
		for key, value := range proposal.Payload {
			if key != collectionKey {
				payload[key] = value
			}
		}
		proposals[i].Payload = payload
	}
	return nil
}

// stillShared reports whether a collection is still one everybody who may convert may write in.
func (c Cases) stillShared(ctx context.Context, id string) (bool, error) {
	parsed, err := shared.ParseID(id)
	if err != nil {
		return false, nil
	}
	collection, err := c.Containers.Find(ctx, parsed)
	if errors.Is(err, shared.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if collection.Type != work.ContainerCollection || collection.IsTrashed() || collection.IsEffectivelyArchived() {
		return false, nil
	}
	hub, err := c.Containers.Find(ctx, collection.ParentID)
	if errors.Is(err, shared.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !hub.Private, nil
}

// AcceptSuggestion applies what was proposed, as the accepting person's own write.
type AcceptSuggestion struct{ Cases Cases }

// Execute accepts one.
func (h AcceptSuggestion) Execute(
	ctx context.Context, actor appshared.ActorContext, id shared.ID, overrides map[string]any,
) (domain.Suggestion, error) {
	accepted, _, err := h.Accept(ctx, actor, id, overrides)
	return accepted, err
}

// Accept is Execute with what accepting created, where it created one thing - a template, a rule -
// so that a client lands on it as it would after creating it by hand.
func (h AcceptSuggestion) Accept(
	ctx context.Context, actor appshared.ActorContext, id shared.ID, overrides map[string]any,
) (domain.Suggestion, shared.ID, error) {
	var taken taking
	accepted, err := h.Cases.decideAs(ctx, actor, id, domain.StatusAccepted, overrides, &taken)
	return accepted, taken.Created, err
}

// Take accepts the entries of an ENTRIES proposal that `keys` names - nil takes every entry left -
// and answers the proposal as it now stands with the entries created, in its order. The proposal
// stays PROPOSED with the rest until none is left (UC-AI-09 check 3).
func (h AcceptSuggestion) Take(
	ctx context.Context, actor appshared.ActorContext, id shared.ID, overrides map[string]any,
	keys []string,
) (domain.Suggestion, []shared.ID, error) {
	taken := taking{Take: keys}
	accepted, err := h.Cases.decideAs(ctx, actor, id, domain.StatusAccepted, overrides, &taken)
	return accepted, taken.CreatedIDs, err
}

// taking is what one acceptance was asked to take, and what it did.
type taking struct {
	// Take names the entries of an ENTRIES proposal to take now; nil takes every one left. Any
	// other kind is taken whole, and naming entries of it is refused.
	Take []string
	// Created is what accepting created, where it created one thing - a template, a rule.
	Created shared.ID
	// CreatedIDs are the entries an ENTRIES acceptance created, in the proposal's order.
	CreatedIDs []shared.ID
	// Left is what remains of an ENTRIES proposal once part of it was taken; nil where nothing
	// does, and the proposal is then accepted.
	Left map[string]any
}

// DismissSuggestion turns one down.
type DismissSuggestion struct{ Cases Cases }

// Execute dismisses one.
func (h DismissSuggestion) Execute(
	ctx context.Context, actor appshared.ActorContext, id shared.ID,
) (domain.Suggestion, error) {
	return h.Cases.decide(ctx, actor, id, domain.StatusDismissed, nil)
}

// decide is both answers, because everything except the one line that applies is shared: the
// permission, the freshness, the once-only rule, the audit entry.
func (c Cases) decide(
	ctx context.Context, actor appshared.ActorContext, id shared.ID, status domain.Status,
	overrides map[string]any,
) (domain.Suggestion, error) {
	return c.decideAs(ctx, actor, id, status, overrides, nil)
}

// ownDraft is the one question about a draft made for the person who asked: are you that person,
// holding the token scope its kind is answered under (`ownScope`). Anybody else - an owner, an
// auditor, another workspace's account - is answered that there is no such suggestion, as for an
// entry they cannot see.
func ownDraft(actor appshared.ActorContext, accountID shared.ID, kind domain.Kind) error {
	if err := ownAccount(actor, accountID); err != nil {
		return err
	}
	return actor.RequireScope(ownScope(kind, suggestionsWrite))
}

// ownAccount is the first half of it: the account is the actor's own, or there is no such
// suggestion.
func ownAccount(actor appshared.ActorContext, accountID shared.ID) error {
	if accountID.IsZero() || accountID != actor.AccountID {
		return shared.ErrNotFound.WithDetail("suggestions.not_found")
	}
	return nil
}

// ownScope is the token scope a suggestion about its asker is read or answered under. A rule draft
// is configuration, so it travels with automation's scope; anything else for the asker - an answer
// to a question, entries made from a text - is no configuration and travels with the suggestions'
// own scope.
func ownScope(kind domain.Kind, suggestionsScope string) string {
	if kind == domain.KindRule {
		return automationScope
	}
	return suggestionsScope
}

// ownKinds keeps of a page about the asker the suggestions whose kind the token may read: a token
// for automation sees its drafts and nothing else, a token for items its answers and no draft.
func ownKinds(actor appshared.ActorContext, proposals []domain.Suggestion) []domain.Suggestion {
	kept := proposals[:0]
	for _, proposal := range proposals {
		if actor.HasScope(ownScope(proposal.Kind, suggestionsRead)) {
			kept = append(kept, proposal)
		}
	}
	return kept
}

// targetOf answers what a suggestion is about, and whether it was found: which question decides
// who may answer it depends on that, so it is read first. A suggestion that is not found answers
// as before - the ordinary permission, and then the not-found of the read.
func (c Cases) targetOf(
	ctx context.Context, actor appshared.ActorContext, id shared.ID,
) (domain.TargetType, shared.ID, domain.Kind, bool) {
	var targetType domain.TargetType
	var target shared.ID
	var kind domain.Kind
	found := false
	_ = c.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		proposal, err := c.Suggestions.Find(ctx, id)
		if err != nil {
			return err
		}
		targetType, target, kind, found = proposal.TargetType, proposal.TargetID, proposal.Kind, true
		return nil
	})
	return targetType, target, kind, found
}

func (c Cases) decideAs(
	ctx context.Context, actor appshared.ActorContext, id shared.ID, status domain.Status,
	overrides map[string]any, taken *taking,
) (domain.Suggestion, error) {
	action := SuggestionAcceptedAction
	if status == domain.StatusDismissed {
		action = SuggestionDismissedAction
	}
	targetType, target, kind, found := c.targetOf(ctx, actor, id)
	// The fingerprint of an entry read for the permission question, so that it is not read twice
	// before the answer's transaction.
	var readDigest []byte
	if found && targetType == domain.TargetAccount {
		if err := ownDraft(actor, target, kind); err != nil {
			return domain.Suggestion{}, err
		}
	} else if found && targetType == domain.TargetWorkItem {
		// About an entry: what changing it asks, along its own path - with "assigned only" measured
		// against its stored assignee (domain-model.md §3.2). The read refuses an entry the caller
		// cannot see as reading it does.
		var subject Subject
		if err := c.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			subject, err = c.Targets.Subject(ctx, actor, targetType, target)
			return err
		}); err != nil {
			return domain.Suggestion{}, err
		}
		request := writesEntry(subject, target, action, id)
		request.TokenScope = suggestionsWrite
		if err := c.Authorizer.Authorize(ctx, actor, request); err != nil {
			return domain.Suggestion{}, err
		}
		readDigest = subject.Digest
	} else if err := c.Authorizer.Authorize(ctx, actor, access.Request{
		// Answering a proposal about an entry needs what changing the entry needs. Dismissing
		// asks the same, deliberately: a workspace where anybody who can read can clear somebody
		// else's inbox of proposals is one where the inbox is not theirs.
		Permission: service.PermissionWriteItems,
		Path:       pathOfTarget(targetType, target),
		Action:     action,
		TokenScope: suggestionsWrite,
		TargetType: suggestionTarget,
		TargetID:   id,
	}); err != nil {
		return domain.Suggestion{}, err
	}

	// The entry is read once before the answer's transaction opens: the reader records its refusal
	// where it is asked from, and inside the read-write transaction below, which that refusal rolls
	// back, the DENIED entry went with it. The read inside stays, because freshness is judged again
	// in the transaction that writes the answer - the entry may change in between.
	if err := c.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		proposal, err := c.Suggestions.Find(ctx, id)
		if err != nil {
			return err
		}
		digest := readDigest
		if digest == nil {
			if digest, err = c.Targets.Digest(ctx, actor, proposal.TargetType, proposal.TargetID); err != nil {
				return err
			}
		}
		if status == domain.StatusAccepted && !proposal.Fresh(digest) {
			return domain.ErrStale
		}
		return nil
	}); err != nil {
		return domain.Suggestion{}, err
	}

	// Accepting performs the write use case inside this transaction, so its refusal - recorded
	// where it is asked - would be rolled back by the refusal itself. The authoriser holds such
	// entries until the transaction has ended.
	writing, refusals := access.HoldRefusals(ctx)
	defer refusals.Record(ctx)

	var answered domain.Suggestion
	err := c.UnitOfWork.Within(writing, actor.PersistenceScope(), func(ctx context.Context) error {
		proposal, err := c.Suggestions.Find(ctx, id)
		if err != nil {
			return err
		}

		digest, err := c.Targets.Digest(ctx, actor, proposal.TargetType, proposal.TargetID)
		if err != nil {
			return err
		}
		// A stale proposal is refused for acceptance and still dismissed (UC-AI-04 check 3): it no
		// longer fits the entry, and clearing it is the one answer left that changes nothing.
		if status == domain.StatusAccepted && !proposal.Fresh(digest) {
			return domain.ErrStale
		}

		decided, err := proposal.Decide(status, actor.AccountID, c.Clock.Now())
		if err != nil {
			return err
		}
		if taken != nil && taken.Take != nil && proposal.Kind != domain.KindEntries {
			// Only a list of entries is taken in part; anything else is one proposal.
			return shared.ErrValidation.WithDetail("suggestions.take_not_for_kind").
				WithFields(shared.FieldError{Path: "/take", Code: "suggestions.take_not_for_kind"})
		}

		if status == domain.StatusAccepted {
			// The whole design, in one call. The ordinary use case, the accepting person as the
			// actor, and therefore the ordinary permission check - somebody who could not make
			// this change by hand cannot make it by accepting.
			if err := c.apply(ctx, actor, proposal, overrides, taken); err != nil {
				return err
			}
			if err := c.mark(ctx, actor, proposal, overrides, taken); err != nil {
				return err
			}
		}
		if taken != nil && taken.Left != nil {
			// Part of a list was taken: the rest stays proposed, for the person to take or turn
			// down, and the trail records the taking as an acceptance that left the rest open.
			narrowed, err := proposal.Narrow(taken.Left)
			if err != nil {
				return err
			}
			written, err := c.Suggestions.Narrow(ctx, narrowed, proposal.Version)
			if err != nil {
				return err
			}
			if !written {
				return domain.ErrAlreadyDecided
			}
			answered = narrowed
			return c.record(ctx, actor, action, narrowed)
		}

		written, err := c.Suggestions.Decide(ctx, decided, proposal.Version)
		if err != nil {
			return err
		}
		if !written {
			// Two people answering one proposal. The first wins and the second is told, rather
			// than the second silently overwriting a decision somebody has already acted on.
			return domain.ErrAlreadyDecided
		}
		answered = decided
		return c.record(ctx, actor, action, decided)
	})
	if err != nil {
		return domain.Suggestion{}, err
	}
	return answered, nil
}

// mark keeps, for each object an acceptance wrote, which of its fields came from AI, the model
// and prompt behind them, and who accepted them when - never a value. What the person overrode
// is theirs, not the model's, and is left out of the fields.
func (c Cases) mark(
	ctx context.Context, actor appshared.ActorContext, proposal domain.Suggestion, overrides map[string]any, taken *taking,
) error {
	if c.Marks == nil || c.IDs == nil {
		return nil
	}
	fields := make([]string, 0, len(proposal.Payload))
	for key := range proposal.Payload {
		if _, overridden := overrides[key]; !overridden {
			fields = append(fields, key)
		}
	}
	targets := []struct {
		kind string
		id   shared.ID
	}{{string(proposal.TargetType), proposal.TargetID}}
	if taken != nil {
		if !taken.Created.IsZero() {
			targets = append(targets, struct {
				kind string
				id   shared.ID
			}{string(proposal.Kind), taken.Created})
		}
		for _, id := range taken.CreatedIDs {
			targets = append(targets, struct {
				kind string
				id   shared.ID
			}{string(domain.TargetWorkItem), id})
		}
	}
	model := proposal.Model
	if model == "" {
		model = "unknown"
	}
	for _, target := range targets {
		if target.id.IsZero() {
			continue
		}
		m, err := agentdomain.NewMark(agentdomain.Mark{
			ID: c.IDs.NewID(), TargetType: target.kind, TargetID: target.id, Fields: fields, SuggestionID: proposal.ID, AgentID: proposal.AgentID,
			Model: model, PromptID: proposal.PromptID, PromptVersion: proposal.PromptVersion,
			AcceptedBy: actor.AccountID, AcceptedAt: c.Clock.Now(),
		})
		if err != nil {
			return err
		}
		if err := c.Marks.InsertMark(ctx, m); err != nil {
			return err
		}
	}
	return nil
}

// accepted is what accepting one shape of proposal does.
//
// A table in code rather than a use case name on the row, and that is a security decision: a stored
// use-case name would be a stored capability, and a producer that could write one could point an
// acceptance at anything within the accepter's rights. Here the payload is data and the use case is
// code, which is the only arrangement in which "a suggestion grants nothing" is structural.
type accepted struct {
	// Applier is the use case the payload is handed to, or the one a walk calls per node.
	Applier string
	// Walk marks a proposal the acceptance walks itself rather than merging into one input.
	Walk bool
	// Beside marks a walk whose nodes are created side by side in the proposal's collection,
	// rather than down a tree under the target: entries made from a pasted text (`make`).
	Beside bool
	// Refusal is the detail code for a shape nothing accepts. A shape with one is not a gap in
	// this build - it is a proposal whose answer is somebody's decision, and dismissing closes it.
	Refusal string
	// TargetKey is the input the target travels under where it is not the target type's usual
	// one: a template's collection is its `scope_id`, not a `container_id` CreateTemplate would
	// refuse. Empty takes `targetKeys`.
	TargetKey string
	// NoTarget marks an applier the target is never handed to: a rule drafted for the person who
	// asked is about them, and their account is no input of CreateRule's.
	NoTarget bool
	// Creates marks an applier that creates one thing, whose identifier the acceptance answers.
	Creates bool
}

// acceptance says, for every shape of proposal this build can produce, what accepting it does.
//
// One declaration rather than three conditions and a map, because `Produce` narrows a proposal to
// what the acceptance can take and the gate compares the two: a shape whose handling is spelled in
// an `if` is a shape neither of them can read. `apply` dispatches on this and on nothing else,
// which is what keeps the declaration honest - a row nothing obeys would be a row written to make a
// gate green.
//
// The combinations this build does not produce are absent rather than wrong, and a caller meeting a
// gap is told it is not built rather than that the suggestion is invalid - the distinction
// `deferredActions` draws for automation kinds.
var acceptance = map[applierKey]accepted{
	{domain.TargetWorkItem, domain.KindFields}: {Applier: updateWorkItemName},
	// Accepting a proposal about a jumble entry is converting it, which is why the
	// acceptance takes overrides: a model cannot name a destination collection, and
	// ConvertJumbleEntry requires one.
	{domain.TargetJumbleEntry, domain.KindFields}: {Applier: "ConvertJumbleEntry"},
	// A decomposition is not one call but a walk: one CreateWorkItem per node, in order,
	// each with the accepting person's rights at its destination.
	{domain.TargetWorkItem, domain.KindDecomposition}: {
		Applier: createWorkItemName, Walk: true,
	},
	// A summary of how a collection stands is something to read. There is nowhere to put
	// it: a collection's description says what it is *for*, not how its week went, and writing a
	// status into it would overwrite the one with the other.
	{domain.TargetContainer, domain.KindFields}: {Refusal: "suggestions.nothing_to_apply"},
	// A template drafted for a collection is defined by CreateTemplate as the accepting person: the
	// payload is the template's input, the scope is the target, and the rights asked are the ones
	// defining a template asks for - STRUCTURE at the collection.
	{domain.TargetContainer, domain.KindTemplate}: {Applier: createTemplateName, TargetKey: "scope_id", Creates: true},
	// A rule drafted from the asker's sentence is written by CreateRule as the accepting person -
	// who is the asker, since nobody else reads the draft - and so it is stored switched off. The
	// draft carries no name and no `run_as`: the overrides do, as the person sets them.
	{domain.TargetAccount, domain.KindRule}: {Applier: createRuleName, NoTarget: true, Creates: true},
	// Entries made from the asker's pasted text are created one CreateWorkItem each, as the
	// accepting person - who is the asker - in the collection and at the level the proposal names,
	// all of them or the ones taken.
	{domain.TargetAccount, domain.KindEntries}: {
		Applier: createWorkItemName, Walk: true, Beside: true, NoTarget: true,
	},
	// The one kind nothing accepts. Not "not built yet": there is nothing to build. A
	// duplicate is two entries and a decision about them - archive one, trash one, move one under
	// the other - and which of those somebody means is theirs to say, through the use case that
	// owns it.
	{domain.TargetWorkItem, domain.KindDuplicates}: {Refusal: "suggestions.decided_by_hand"},
	// An answer to the asker's question performs no action (UC-AI-08 check 5): what it implies -
	// a filter - is the person's to save as a view, through the use case that owns views.
	{domain.TargetAccount, domain.KindAnswer}: {Refusal: "suggestions.nothing_to_apply"},
}

// draftableActions is what a rule drafted from a sentence may do (UC-AUT-10 check 2): entry-level
// kinds, each field classified. An allowlist rather than everything served less a list of
// exceptions, because a use case added to the catalogue tomorrow is one nobody has asked whether
// a model may configure - and the answer to a question nobody asked is no.
//
// A field of an allowed kind that a draft may set picks from a set the model was shown (a person, a
// collection, a label), from a closed enum (an entry type), or is bounded text. Every other field
// the kind declares for a rule is in Never; `item_id` and `entry_id` are the run's (automation.md
// §2.2). `test/architecture/draftableactions_test.go` holds the table to the catalogue: every kind
// served, none destructive, every field classified.
//
// What is deliberately absent: telling people (no notification kind is built, UC-AUT-09), anything
// that names an address (an outbound request or a webhook), anything destructive, asking AI, and a
// branch.
var draftableActions = map[string]draftable{
	"ADD_LABEL":          {Fields: map[string]fieldUse{"label_id": useLabel}},
	"REMOVE_LABEL":       {Fields: map[string]fieldUse{"label_id": useLabel}},
	"ASSIGN_WORK_ITEM":   {Fields: map[string]fieldUse{"account_id": usePerson}},
	"UNASSIGN_WORK_ITEM": {},
	"COMPLETE_WORK_ITEM": {},
	"REOPEN_WORK_ITEM":   {},
	"CLEAR_DUE_DATE":     {},
	"MOVE_WORK_ITEM": {
		Fields: map[string]fieldUse{"target_collection_id": useCollection},
		Never:  []string{"target_parent_id", "target_bucket_id", "before_item_id", "order_key", "target_level"},
	},
	"CREATE_WORK_ITEM": {
		Fields: map[string]fieldUse{
			"collection_id": useCollection, "assignee_id": usePerson, "type": useItemType,
			"title": useText, "notes": useText,
		},
		Never: []string{
			"parent_id", "bucket_id", "content_language", "auto_assign", "start_at", "due_at",
			"due_date_only", "due_time_zone", "calendar_uid", "label_ids", "custom_fields", "cover",
			"before_item_id", "member_ids", "amount", "entry_type", "level", "part_of_id",
		},
	},
	"ADD_COMMENT": {
		Fields: map[string]fieldUse{"body": useText},
		Never:  []string{"parent_comment_id", "internal"},
	},
	"CONVERT_JUMBLE_ENTRY": {
		Fields: map[string]fieldUse{"collection_id": useCollection, "type": useItemType, "title": useText},
		Never:  []string{"bucket_id", "level", "parent_id"},
	},
}

// runSupplied are the fields a run fills in itself (automation.md §2.2), never drafted.
var runSupplied = []string{"item_id", "entry_id", "event_id"}

// draftable is one kind a draft may use, and how each of its fields is drafted.
type draftable struct {
	Fields map[string]fieldUse
	Never  []string
}

func (d draftable) fieldNames() []string {
	names := make([]string, 0, len(d.Fields))
	for name := range d.Fields {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// fieldUse is how one field of a draftable kind is drafted.
type fieldUse string

const (
	usePerson     fieldUse = "a person shown"
	useCollection fieldUse = "a collection shown"
	useLabel      fieldUse = "a label shown"
	useItemType   fieldUse = "an entry type"
	useText       fieldUse = "text"
)

func (u fieldUse) describe() string { return string(u) }

// DraftableActions is the table, for the gate that holds it to the catalogue: per kind, the fields
// a draft sets, the fields it never sets, and the fields the run supplies.
func DraftableActions() map[string]struct{ Drafted, Never []string } {
	table := make(map[string]struct{ Drafted, Never []string }, len(draftableActions))
	for kind, how := range draftableActions {
		table[kind] = struct{ Drafted, Never []string }{
			Drafted: how.fieldNames(),
			Never:   append(append([]string(nil), how.Never...), runSupplied...),
		}
	}
	return table
}

// The use cases this package calls for something other than applying a payload: the breakdown's
// walk (`plant`) and a jumble entry's subtasks (`grow`), which are the same walk over two shapes,
// and the move onto a board column (`place`).
//
// Named here rather than written at the call site for `appliers`' reason: what this package can do
// to a workspace is exactly what it can name, and a short list is what makes that reviewable.
const (
	createWorkItemName = "CreateWorkItem"
	moveWorkItemName   = "MoveWorkItem"
	addLabelName       = "AddLabel"
	setCustomFieldName = "SetCustomField"
	setDueDateName     = "SetDueDate"
	updateWorkItemName = "UpdateWorkItem"
	createTemplateName = "CreateTemplate"
	createRuleName     = "CreateRule"
)

// under is the level a jumble entry's subtasks land at, under what the conversion made: the first
// entry of the default profile's CHILDREN row (domain-model.md §2), read downwards. A task may also
// hold activities directly, and the titles still become work packages under it - a title implied
// by an arrival is a piece of work rather than a single step, and choosing per title would be this
// package deciding what nobody proposed.
//
// A table rather than a read of the workspace's own profiles, because it is a *default* and not an
// authority: a workspace that narrowed what may sit under a task gets its refusal from the domain
// where every other create gets it, with the entry and whatever was created before it standing.
// Asking the profiles here would be this package deciding what the domain decides.
//
// An activity takes no children at all, which is why it is absent rather than mapped to itself.
//
// The candidates are in order, and the first the target collection offers is taken: a collection
// whose structure offers tasks and activities but no work packages gets the titles as activities,
// and one that offers tasks alone gets none (domain-model.md §2) - planting them at a hidden level
// would be refused at every one.
var under = map[work.ItemType][]work.ItemType{
	work.ItemTask:        {work.ItemWorkPackage, work.ItemActivity},
	work.ItemWorkPackage: {work.ItemActivity},
}

type applierKey struct {
	target domain.TargetType
	kind   domain.Kind
}

// apply performs the acceptance, and does nothing else.
func (c Cases) apply(
	ctx context.Context, actor appshared.ActorContext, proposal domain.Suggestion,
	overrides map[string]any, taken *taking,
) error {
	how, served := acceptance[applierKey{proposal.TargetType, proposal.Kind}]
	if !served {
		return shared.ErrUnavailable.
			WithDetail("suggestions.acceptance_not_built").
			WithParams(map[string]string{
				"target_type": string(proposal.TargetType), "kind": string(proposal.Kind),
			})
	}
	if how.Refusal != "" {
		// Nothing accepts this shape, and that is an answer rather than a gap. Dismissing closes
		// the proposal.
		return shared.ErrValidation.WithDetail(how.Refusal)
	}
	name := how.Applier
	if how.Walk {
		if how.Beside {
			return c.make(ctx, actor, name, proposal, overrides, taken)
		}
		return c.plant(ctx, actor, name, proposal, overrides)
	}

	// What the acceptance grows itself never reaches the applier's input: `subtasks` is a walk,
	// and the registry would refuse a key `ConvertJumbleEntry` does not declare.
	grows := grown[applierKey{proposal.TargetType, proposal.Kind}]

	in := usecase.Input{}
	told := toldKeys[proposal.PromptID]
	for field, value := range proposal.Payload {
		if grows[field] || told[field] {
			continue
		}
		in[field] = value
	}
	// What the person changed or added before accepting, laid over the proposal. It is their own
	// input, checked by the use case with their own rights - exactly as if they had made the call
	// themselves - and it is what lets a jumble proposal be accepted at all, since a model cannot
	// name a destination collection.
	for field, value := range overrides {
		in[field] = value
	}
	// The target is the suggestion's, and it is written *after* both, so neither the payload nor
	// the overrides can move it. A proposal about one entry able to change another would be a
	// stored capability, and the registry would refuse nothing about it: `item_id` is a field
	// UpdateWorkItem declares, and `entry_id` one ConvertJumbleEntry does.
	if !how.NoTarget {
		targetKey := how.TargetKey
		if targetKey == "" {
			targetKey = targetKeys[proposal.TargetType]
		}
		in[targetKey] = proposal.TargetID.String()
	}

	// An applier that would be handed nothing but the target is not called. Every key a
	// classification proposes about a work item is grown - the labels, the column, the custom
	// fields are each their own use case - so `UpdateWorkItem` would be asked to update nothing
	// and would refuse, and a refusal there would be the acceptance failing for a proposal that
	// is whole. The jumble's applier is a conversion rather than an update and always runs: the
	// overrides carry its destination, so its input is never the target alone.
	out := usecase.Output{}
	if len(in) > 1 || proposal.TargetType != domain.TargetWorkItem {
		var err error
		out, err = c.Catalogue.Invoke(ctx, name, actor, in)
		if err != nil {
			return err
		}
		if how.Creates && taken != nil {
			taken.Created, _ = shared.ParseID(out.String("id"))
		}
	}
	// What the acceptance performs itself, once the applier has written the rest.
	//
	// The entry's own fields go first, because a refusal in either is the answer and there is no
	// reason to create children under an entry whose acceptance is about to be turned down.
	if grows[notesKey] {
		if err := c.describe(ctx, actor, proposal, out); err != nil {
			return err
		}
	}
	if grows[dueKey] {
		if err := c.date(ctx, actor, proposal, out); err != nil {
			return err
		}
	}
	if grows["subtasks"] {
		if err := c.grow(ctx, actor, proposal, in, out); err != nil {
			return err
		}
	}
	if grows[labelsKey] {
		if err := c.tag(ctx, actor, proposal); err != nil {
			return err
		}
	}
	if grows[fieldsKey] {
		if err := c.fill(ctx, actor, proposal); err != nil {
			return err
		}
	}
	if grows[bucketKey] {
		return c.place(ctx, actor, proposal)
	}
	return nil
}

// describe writes the notes a proposal made for an entry a conversion just created.
//
// `ConvertJumbleEntry` takes a title and no notes, so without this a proposal's notes would be
// dropped by the narrowing and every jumble suggestion would pay a provider for a paragraph nobody
// reads - which is most of what reading an arriving mail is for. They are written by
// `UpdateWorkItem`, which is the use case that owns an entry's own fields, as the accepting person.
//
// Only for a jumble entry: `UpdateWorkItem` declares `notes`, so a proposal about a work item hands
// them to the applier and this never runs.
//
// **A refusal is the answer**, for `date`'s reason: the notes are part of what was accepted, and
// the acceptance is one transaction.
func (c Cases) describe(
	ctx context.Context, actor appshared.ActorContext, proposal domain.Suggestion,
	out usecase.Output,
) error {
	written, held := proposal.Payload[notesKey].(string)
	if !held || strings.TrimSpace(written) == "" {
		return nil
	}
	// The item the conversion answered, never the payload's and never the overrides', for
	// `place`'s reason.
	converted, err := shared.ParseID(out.String("target_item_id"))
	if err != nil {
		return nil
	}
	_, err = c.Catalogue.Invoke(ctx, updateWorkItemName, actor, usecase.Input{
		"item_id": converted.String(), notesKey: written,
	})
	return err
}

// date puts the due date a proposal named on the entry, through the use case that owns due dates.
//
// A calendar date and not an instant: the model was asked for a day and answered one, so what is
// written is an all-day due date in a named zone, which is what the domain means by `DateOnly` -
// "a date in that zone, never a midnight that shifts with the viewer".
//
// The zone is the **accepting** person's. An all-day date is a calendar day rather than a moment,
// so the day it names does not move; what the zone decides is where that day begins for whoever
// reads it, and that is the person reading it. Where nobody has a zone - a workspace that set no
// default either - it is UTC, which is the same zone the material was dated in, so the date a model
// was shown and the date that is written are read the same way round.
//
// **A refusal is the answer**, as it is for the column: the due date is part of what was accepted.
// The whole acceptance is one transaction, so a refusal here leaves nothing half-applied.
func (c Cases) date(
	ctx context.Context, actor appshared.ActorContext, proposal domain.Suggestion,
	out usecase.Output,
) error {
	written, held := proposal.Payload[dueKey].(string)
	if !held || strings.TrimSpace(written) == "" {
		return nil
	}

	zone := time.UTC
	if actor.TimeZone != "" {
		if loaded, err := time.LoadLocation(actor.TimeZone); err == nil {
			zone = loaded
		}
	}
	// The shape was checked when the answer was read, so a date that does not parse here is a
	// payload somebody edited in the database rather than a model's answer. Refused, not repaired.
	day, err := time.ParseInLocation(dateLayout, strings.TrimSpace(written), zone)
	if err != nil {
		return shared.ErrValidation.WithDetail("suggestions.due_date_unreadable")
	}

	// The entry the date goes on: the suggestion's own, or - for a converted jumble entry - the
	// item the conversion answered. Never the payload's and never the overrides', for `place`'s
	// reason: a proposal able to name the entry it dates would be a proposal about one entry
	// dating another.
	itemID := proposal.TargetID.String()
	if proposal.TargetType == domain.TargetJumbleEntry {
		converted, err := shared.ParseID(out.String("target_item_id"))
		if err != nil {
			return nil
		}
		itemID = converted.String()
	}

	_, err = c.Catalogue.Invoke(ctx, setDueDateName, actor, usecase.Input{
		"item_id":       itemID,
		"due_at":        day.Format(time.RFC3339),
		"due_date_only": true,
		"due_time_zone": zone.String(),
	})
	return err
}

// fill writes the values a classification proposed for the fields a collection declared.
//
// One ordinary `SetCustomField` per key, as the accepting person, because that is how a custom
// field is written: one key per call, since the merge rule is per key. `UpdateWorkItem` has no such
// input, and the value was already checked against the definition by the same code this call runs -
// so what is written here is what a person filling the form by hand would have been allowed to
// write.
//
// In key order, so that two acceptances of the same proposal do the same thing in the same
// sequence: a map's own order is nobody's, and an audit trail that shuffles is one nobody can
// compare.
//
// A refusal is the answer, as it is for the column and the labels.
func (c Cases) fill(
	ctx context.Context, actor appshared.ActorContext, proposal domain.Suggestion,
) error {
	values, held := proposal.Payload[fieldsKey].(map[string]any)
	if !held {
		return nil
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		if _, err := c.Catalogue.Invoke(ctx, setCustomFieldName, actor, usecase.Input{
			// The entry is the suggestion's, for `place`'s reason.
			"item_id": proposal.TargetID.String(),
			"key":     key,
			"value":   values[key],
		}); err != nil {
			return err
		}
	}
	return nil
}

// tag puts the labels a classification chose on the entry.
//
// One ordinary `AddLabel` each, as the accepting person, because a label is a set entry and not a
// field: `UpdateWorkItem` - the use case that applies the rest of a FIELDS proposal - has no such
// input, and never should. The identifiers are ones the material offered, so each is a label of the
// entry's own collection, which is what `AddLabel` requires.
//
// A refusal is the answer, as it is for the column: the labels are part of what was accepted.
func (c Cases) tag(
	ctx context.Context, actor appshared.ActorContext, proposal domain.Suggestion,
) error {
	chosen, held := proposal.Payload[labelsKey].([]any)
	if !held {
		return nil
	}
	for _, entry := range chosen {
		labelID, isText := entry.(string)
		if !isText || strings.TrimSpace(labelID) == "" {
			continue
		}
		if _, err := c.Catalogue.Invoke(ctx, addLabelName, actor, usecase.Input{
			// The entry is the suggestion's, for `place`'s reason.
			"item_id":  proposal.TargetID.String(),
			"label_id": labelID,
		}); err != nil {
			return err
		}
	}
	return nil
}

// place puts the entry in the column a classification chose.
//
// Through `MoveWorkItem`, which is the use case that owns putting an entry somewhere: a card going
// into another column is a move, and the permission check, the history entry and the event a
// person reads should be a move's. `UpdateWorkItem` declares `bucket_id` and would have written it
// - that is why the key is in `grown` rather than left to the applier, and this is the whole of the
// difference.
//
// **A refusal is the answer**, which is where this differs from the walk under a converted entry.
// The column is part of what was accepted rather than something the acceptance grew afterwards, so
// somebody who may not move the entry has not half-accepted a classification - they have been
// refused one, and the labels go back with it.
func (c Cases) place(
	ctx context.Context, actor appshared.ActorContext, proposal domain.Suggestion,
) error {
	bucketID, chosen := proposal.Payload[bucketKey].(string)
	if !chosen || strings.TrimSpace(bucketID) == "" {
		return nil
	}
	_, err := c.Catalogue.Invoke(ctx, moveWorkItemName, actor, usecase.Input{
		// The entry is the suggestion's, never the payload's: a proposal able to name the entry it
		// moves would be a proposal about one entry moving another.
		"item_id":          proposal.TargetID.String(),
		"target_bucket_id": bucketID,
	})
	return err
}

// grow creates the work a jumble entry implied, under the item the conversion just made.
//
// `plant`'s walk over a different shape: one ordinary `CreateWorkItem` per title, in order, with
// the accepting person's rights and the ordering keys `Ordering.go` produces. What it is not is a
// second write path - the entry was converted by the use case that owns that, and each child is
// created by the use case that owns creating.
//
// **A refusal here leaves the conversion standing**, which is where this differs from `plant`. A
// breakdown is the whole proposal, so a first node refused means nothing was accepted and the
// refusal is the answer; a converted entry is the acceptance, and the titles under it are what the
// material implied. Somebody who converted a note and got the conversion undone because the third
// title was too long would reasonably think the feature broken. What they get instead is the entry,
// the children that were created, and the rest on their next read.
func (c Cases) grow(
	ctx context.Context, actor appshared.ActorContext, proposal domain.Suggestion,
	in usecase.Input, out usecase.Output,
) error {
	titles, _ := proposal.Payload["subtasks"].([]any)
	if len(titles) == 0 {
		return nil
	}

	// The item the conversion made, read off its answer. Never the payload's and never the
	// overrides': a proposal able to name the parent of what it grows would be a proposal about
	// one entry growing children under another.
	parentID, err := shared.ParseID(out.String("target_item_id"))
	if err != nil {
		return nil
	}

	// What the entry became decides what may sit under it. TASK unless the person accepting said
	// otherwise, which is `ConvertJumbleEntry`'s own default.
	became := work.ItemTask
	if named, held := in["type"].(string); held && strings.TrimSpace(named) != "" {
		became = work.ItemType(named)
	}
	shape := shapeOf(ctx, c.Catalogue, actor, in)
	childType, takesChildren := work.ItemType(""), false
	for _, candidate := range under[became] {
		if shape.Offers(candidate) {
			childType, takesChildren = candidate, true
			break
		}
	}
	if !takesChildren {
		// An entry converted to an activity has nowhere to put them. Not an error: the conversion
		// is what was accepted, and inventing a level for the titles would put work where nobody
		// proposed it.
		return nil
	}

	nodes := make([]any, 0, len(titles))
	for _, title := range titles {
		nodes = append(nodes, map[string]any{"type": string(childType), "title": title})
	}
	// No overrides. What a person changed before accepting - the destination collection, the
	// title, the board column - is the *entry's*, and laying it over every child would give them
	// all one title and put children on a board only the entry belongs to.
	created := 0
	_ = c.plantUnder(ctx, actor, createWorkItemName, parentID, nodes, nil, &created)
	return nil
}

// plant creates the tree a decomposition proposes, one ordinary create at a time.
//
// Depth first and in order, because the order is what a person read when they accepted: a
// breakdown whose pieces arrived shuffled is not the breakdown they saw.
//
// **A partial result is a success, not a rollback**, and that is the decision worth naming. Each
// node is its own create with its own permission check, and a refusal at the third child is a
// fact about that child rather than about the two already standing - a person who accepted a
// breakdown and got nothing because the fifth activity had a title one character too long would
// reasonably think the feature broken. What they get instead is what was created, and the refusal
// that stopped it. Nothing is created at all only when the *first* node is refused, and then the
// refusal is the answer.
func (c Cases) plant(
	ctx context.Context, actor appshared.ActorContext, name string,
	proposal domain.Suggestion, overrides map[string]any,
) error {
	children, _ := proposal.Payload["children"].([]any)
	if len(children) == 0 {
		return shared.ErrInternal.WithDetail("suggestions.payload_empty")
	}

	created := 0
	err := c.plantUnder(ctx, actor, name, proposal.TargetID, children, overrides, &created)
	if err != nil && created == 0 {
		return err
	}
	// A refusal after something was created is reported through the log rather than the answer:
	// the acceptance happened, and what did not is the caller's next read of the entry's children.
	return nil
}

// plantUnder creates one level and recurses into what each node carries.
func (c Cases) plantUnder(
	ctx context.Context, actor appshared.ActorContext, name string, parentID shared.ID,
	nodes []any, overrides map[string]any, created *int,
) error {
	for _, entry := range nodes {
		node, isNode := entry.(map[string]any)
		if !isNode {
			return shared.ErrInternal.WithDetail("suggestions.payload_malformed")
		}

		in := usecase.Input{
			"type":  node["type"],
			"title": node["title"],
		}
		if notes, held := node["notes"]; held {
			in["notes"] = notes
		}
		// The overrides apply to every node - what a person changes before accepting a breakdown
		// is a property of the breakdown, like the collection it lands in, rather than of one
		// piece of it.
		for field, value := range overrides {
			in[field] = value
		}
		// The parent is this walk's, never the node's. A node naming its own parent would be a
		// proposal about one entry able to grow children under another.
		in["parent_id"] = parentID.String()

		out, err := c.Catalogue.Invoke(ctx, name, actor, in)
		if err != nil {
			return err
		}
		*created++

		grandchildren, _ := node["children"].([]any)
		if len(grandchildren) == 0 {
			continue
		}
		childID, err := shared.ParseID(out.String("id"))
		if err != nil {
			return err
		}
		if err := c.plantUnder(ctx, actor, name, childID, grandchildren, overrides, created); err != nil {
			return err
		}
	}
	return nil
}

// targetKeys is what each target kind is called in the input of the use case that acts on it.
var targetKeys = map[domain.TargetType]string{
	domain.TargetWorkItem:    "item_id",
	domain.TargetJumbleEntry: "entry_id",
}

// record writes the trail entry for a decision.
//
// The provenance travels with it - the model, the prompt version, the kind - because "who decided
// this" is only half an answer without "and on whose suggestion". What never travels is the
// payload: it is a proposal about somebody's entry and therefore their content (rule 10), and the
// change it caused is in the entry's own history, where it belongs.
func (c Cases) record(
	ctx context.Context, actor appshared.ActorContext,
	action audit.Action, decided domain.Suggestion,
) error {
	return c.Audit.Append(ctx, audit.Entry{
		TenantID:   actor.TenantID,
		OccurredAt: c.Clock.Now(),
		Action:     action,
		Outcome:    audit.OutcomeSuccess,
		Severity:   audit.SeverityInfo,
		ActorKind:  actor.Kind,
		ActorID:    actor.AccountID,
		ActorLabel: actor.AccountName,
		TargetType: suggestionTarget,
		TargetID:   decided.ID,
		Context:    audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(
			audit.Change{Field: "status", Classification: audit.Open,
				To: string(decided.Status), From: string(domain.StatusProposed)},
			audit.Change{Field: "kind", Classification: audit.Open, To: string(decided.Kind)},
			audit.Change{Field: "model", Classification: audit.Open, To: decided.Model},
			audit.Change{Field: "prompt_version", Classification: audit.Open,
				To: decided.PromptVersion},
		),
	})
}

// suggestionOutput is the read shape, and it carries the provenance because the provenance is what
// a suggestion is for.
func suggestionOutput(proposal domain.Suggestion) usecase.Output {
	out := usecase.Output{
		"id":             proposal.ID.String(),
		"target_type":    string(proposal.TargetType),
		"target_id":      proposal.TargetID.String(),
		"kind":           string(proposal.Kind),
		"status":         string(proposal.Status),
		"payload":        proposal.Payload,
		"source":         string(proposal.Source),
		"model":          proposal.Model,
		"prompt_id":      proposal.PromptID,
		"prompt_version": proposal.PromptVersion,
		"produced_at":    proposal.ProducedAt,
		"created_at":     proposal.CreatedAt,
		"version":        proposal.Version,
		"dropped_nodes":  proposal.DroppedNodes,
	}
	if !proposal.DecidedAt.IsZero() {
		out["decided_at"] = proposal.DecidedAt
		out["decided_by"] = proposal.DecidedBy.String()
	}
	return out
}

func (h ListSuggestions) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ListSuggestionsName,
		Permission: service.PermissionRead,
		Summary: "What AI has proposed about one entry, newest first. Nothing here has changed " +
			"anything: a suggestion is a record carrying the model, the prompt version and the " +
			"moment it was produced, and it becomes a change only when somebody accepts it.",
		SideEffects: "None. Reads only.",
		TokenScope:  suggestionsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{Name: "target_type", Kind: usecase.KindString, Required: true,
				Enum:        targetTypeNames(),
				Description: "What the suggestions are about."},
			{Name: "target_id", Kind: usecase.KindID, Required: true,
				Description: "The entry. It is read first, so a suggestion is exactly as readable as its target."},
			{Name: "status", Kind: usecase.KindString, Enum: statusNames(),
				Description: "Narrows to one state. Omitted answers what is still standing."},
			{Name: "cursor", Kind: usecase.KindString, Description: "The page to continue from."},
			{Name: "page_size", Kind: usecase.KindInt, Description: "How many to answer."},
		},
		Audit: usecase.AuditDeclaration{
			Action: SuggestionsReadAction, TargetType: suggestionTarget,
			Severity: audit.SeverityInfo, Required: false,
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h ListSuggestions) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	targetID, err := in.ID("target_id")
	if err != nil {
		return nil, err
	}
	page, err := h.Execute(ctx, actor, ListQuery{
		TargetType: domain.TargetType(in.String("target_type")),
		TargetID:   targetID,
		Status:     domain.Status(in.String("status")),
		Cursor:     in.String("cursor"),
		Size:       in.Int("page_size"),
	})
	if err != nil {
		return nil, err
	}

	items := make([]usecase.Output, 0, len(page.Items))
	for _, proposal := range page.Items {
		items = append(items, suggestionOutput(proposal))
	}
	return usecase.Output{
		"items": items, "next_cursor": page.NextCursor, "has_more": page.HasMore,
	}, nil
}

func (h AcceptSuggestion) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Permission: service.PermissionWriteItems,
		Name:       AcceptSuggestionName,
		Summary: "Applies what was proposed, as the accepting person's own write: the ordinary " +
			"use case, with the ordinary permission check and the ordinary history entry. A " +
			"suggestion made against an entry that has since been rewritten is stale and is " +
			"refused rather than applied to a state it was not made from.",
		SideEffects: "Performs the change through the use case that owns it, marks the " +
			"suggestion accepted, and writes two audit entries: the acceptance and the write.",
		TokenScope: suggestionsWrite,
		Input: []usecase.Field{
			{Name: "suggestion_id", Kind: usecase.KindID, Required: true,
				Description: "The proposal to accept."},
			{Name: "overrides", Kind: usecase.KindObject,
				Description: "What the person changed or added before accepting, laid over the " +
					"proposal key by key. A jumble proposal needs the destination collection here, " +
					"because a model cannot know which collections a workspace has; a RULE draft " +
					"needs name and run_as, and any other key it carries replaces the draft's whole. " +
					"For an ENTRIES proposal they are laid over every entry taken."},
			{Name: "take", Kind: usecase.KindList,
				Description: "For an ENTRIES proposal only: the keys of the entries to create now. " +
					"Absent takes every entry left; the proposal stays proposed with the rest until " +
					"none is left. The created entries are answered in created_ids."},
		},
		Audit: usecase.AuditDeclaration{
			Action: SuggestionAcceptedAction, TargetType: suggestionTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "The change the acceptance performs writes the entry's history itself; a " +
				"second entry would describe the same change twice.",
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h AcceptSuggestion) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	id, err := in.ID("suggestion_id")
	if err != nil {
		return nil, err
	}
	// The registry has already checked that an object arrived, so what is left is reading it -
	// what is *in* it is the target use case's judgement, exactly as a query's filter tree is the
	// grammar's (usecase.KindObject).
	overrides, _ := in["overrides"].(map[string]any)
	keys, err := in.StringList("take")
	if err != nil {
		return nil, err
	}
	taken := taking{Take: keys}
	accepted, err := h.Cases.decideAs(ctx, actor, id, domain.StatusAccepted, overrides, &taken)
	if err != nil {
		return nil, err
	}
	out := suggestionOutput(accepted)
	if !taken.Created.IsZero() {
		out["created_id"] = taken.Created.String()
	}
	if accepted.Kind == domain.KindEntries {
		ids := make([]any, 0, len(taken.CreatedIDs))
		for _, created := range taken.CreatedIDs {
			ids = append(ids, created.String())
		}
		out["created_ids"] = ids
	}
	return out, nil
}

func (h DismissSuggestion) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Permission: service.PermissionWriteItems,
		Name:       DismissSuggestionName,
		Summary: "Turns a proposal down. A state and not a deletion, so \"what was proposed and " +
			"turned down\" has an answer, and the retention engine ages it out by rule.",
		SideEffects: "Marks the suggestion dismissed and writes an audit entry. Changes nothing else.",
		TokenScope:  suggestionsWrite,
		Input: []usecase.Field{
			{Name: "suggestion_id", Kind: usecase.KindID, Required: true,
				Description: "The proposal to dismiss."},
		},
		Audit: usecase.AuditDeclaration{
			Action: SuggestionDismissedAction, TargetType: suggestionTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "Turning a proposal down changes no entry, and the item history is keyed on an entry.",
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h DismissSuggestion) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	id, err := in.ID("suggestion_id")
	if err != nil {
		return nil, err
	}
	dismissed, err := h.Execute(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	return suggestionOutput(dismissed), nil
}

// The enums the descriptors declare come from the domain's own closed sets rather than from a copy
// of them: a declared value the domain refuses is a written refusal nobody can reach.
func targetTypeNames() []string {
	names := make([]string, 0, len(domain.TargetTypes()))
	for _, value := range domain.TargetTypes() {
		names = append(names, string(value))
	}
	return names
}

func statusNames() []string {
	names := make([]string, 0, len(domain.Statuses()))
	for _, value := range domain.Statuses() {
		names = append(names, string(value))
	}
	return names
}
