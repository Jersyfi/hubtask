// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package sync

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/sync"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/sync"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

// The push (offline-sync.md §3.2): a device's queue of mutations, applied one at a time
// through the ordinary use cases as the pushing person, each answered on its own.
//
// Not a catalogue use case, for the pull's reason - and what it *applies* is never its own code
// path: an `ITEM_CREATE` is `CreateWorkItem` performed as the pushing person, exactly as accepting
// a suggestion is the ordinary use case performed as the accepting person. A push grants
// nothing, and somebody who could not make a change by hand cannot make it by pushing.

// pushScope is the token scope a push needs at the door. Every use case it performs checks its
// own; this is the bound on the door itself, so that a read-only token is refused before its first
// mutation rather than five hundred times.
const pushScope = "items:write"

// PushLimit is the most mutations one push may carry (api/openapi.yaml, SyncPushRequest).
const PushLimit = 500

// Catalogue is the slice of the use case registry a push writes through: run one use case by
// name. The only way this package writes anything.
type Catalogue interface {
	Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error)
}

// Mutation is one thing a device did offline, in the contract's shape.
type Mutation struct {
	OpID        shared.ID
	Kind        domain.MutationKind
	ItemID      shared.ID
	BaseVersion *int
	// Fields are per-field changes, each under its own clock (ITEM_PATCH).
	Fields map[string]FieldChange
	// Set and Element name a set change (SET_ADD, SET_REMOVE); HLC is its tag, and a creation's
	// or a deletion's reading.
	Set     string
	Element shared.ID
	HLC     string
	Payload map[string]any
	// Entity and EntityKey name what an ENTITY_* mutation is about: the entity, and its key or,
	// for a link, the identifier the device minted.
	Entity    domain.Entity
	EntityKey string
	// EntityID names a reminder, a recurrence rule, a container, a label or a bucket - assigned by
	// the device on its creation - and ContainerID the collection a label or a bucket belongs to.
	EntityID    shared.ID
	ContainerID shared.ID
}

// FieldChange is one field's new value and the reading it was written under.
type FieldChange struct {
	Value any
	HLC   string
}

// PushRequest is a device's queue.
type PushRequest struct {
	DeviceID    shared.ID
	Platform    string
	DisplayName string
	Mutations   []Mutation
}

// Result is what became of one mutation.
type Result struct {
	OpID     shared.ID
	Result   domain.ResultKind
	EntityID shared.ID
	// ServerState is the object as the server holds it after the mutation, on APPLIED and
	// MERGED, so that a client adopts the server's answer (offline-sync.md §9, requirement 5).
	ServerState map[string]any
	// PlacedElement is the element an applied SET_ADD put where it differs from the one sent.
	PlacedElement shared.ID
	Conflict      *ConflictDetail
	Error         *ResultError
}

// ConflictDetail is both versions of a free-text field that lost (offline-sync.md §5).
type ConflictDetail struct {
	Field              string
	Mine               any
	Theirs             any
	PreservedCommentID shared.ID
}

// ResultError is why a mutation was rejected: the use case's own code, which the client
// localises the way it localises any problem document.
type ResultError struct {
	Code        string
	MessageCode string
	Params      map[string]string
	Fields      []shared.FieldError
}

// PushResponse is the answer to a push: one result per mutation in the order they were sent, and
// where the log stands afterwards, saving a pull.
type PushResponse struct {
	Results    []Result
	Cursor     Position
	ServerTime time.Time
}

// StepRecorder is the slice of the history the push writes through: one step, named by the entry
// it is about (work.ActivityJournal.RecordStep).
type StepRecorder interface {
	RecordStep(ctx context.Context, actor appshared.ActorContext, tenantID, itemID, collectionID shared.ID,
		verb activity.Verb, changeSet map[string]any, at time.Time) error
}

// DisplacedFiler files the version of a free-text field that lost a merge as a system comment
// (work.AddComment.FileDisplaced).
type DisplacedFiler interface {
	FileDisplaced(ctx context.Context, actor appshared.ActorContext, itemID shared.ID, body string,
		params map[string]string) (work.Comment, error)
}

// applier applies one mutation of a kind through the catalogue and answers the result, or an
// error that ends the push - never a client's refusal, which is a result.
type applier func(ctx context.Context, actor appshared.ActorContext, m Mutation) (Result, error)

// PushChanges serves `POST /sync:push`.
type PushChanges struct {
	Stream     StreamChanges
	Devices    repository.Devices
	Ops        repository.OpLog
	Tombstones repository.Tombstones
	// Clocks is the server's clock per field, which ITEM_PATCH decides against.
	Clocks    repository.FieldClocks
	Catalogue Catalogue
	// IDs mints the push's own identity: every event a mutation of this push raises names
	// it, which is what the webhook fan-out collapses the deliveries of one push on
	// (offline-sync.md §8).
	IDs clock.IDGenerator
	// Activity writes the two steps a merge owes the history - a change with meaning that lost,
	// and a merge that displaced free text. Nil writes neither, a test's convenience.
	Activity StepRecorder
	// Displaced files the version of a free-text field that lost as a comment (§5). Nil files
	// nothing, and the conflict still carries both values.
	Displaced DisplacedFiler
	// Sets is where each set's tags are read for the OR-set merge.
	Sets Sets
	// Skew is how far a device's clock may stand from the server's before its readings are
	// replaced by server readings (offline-sync.md §4.1). Zero means the contract's five minutes.
	Skew time.Duration
}

// DefaultSkew is §4.1's default.
const DefaultSkew = 5 * time.Minute

// Push applies the queue.
func (p PushChanges) Push(
	ctx context.Context, actor appshared.ActorContext, request PushRequest,
) (PushResponse, error) {
	if err := actor.RequireScope(pushScope); err != nil {
		return PushResponse{}, err
	}
	// Every mutation is the use case a person would call, through the door a form narrows as a
	// device's push (domain-model.md §2, "Forms").
	actor.Channel = string(work.ChannelSync)
	if len(request.Mutations) > PushLimit {
		return PushResponse{}, shared.ErrValidation.
			WithDetail("sync.push_too_large").
			WithParams(map[string]string{"max": strconv.Itoa(PushLimit)}).
			WithFields(shared.FieldError{Path: "/mutations", Code: "sync.push_too_large"})
	}
	if err := p.touch(ctx, actor, request); err != nil {
		return PushResponse{}, err
	}

	// Everything applied under this context names the device: that is what lets the device skip
	// its own echo on the next pull (offline-sync.md §10).
	ctx = appshared.ContextWithDevice(ctx, request.DeviceID)
	pushID := p.IDs.NewID()

	results := make([]Result, 0, len(request.Mutations))
	for _, mutation := range request.Mutations {
		result, err := p.apply(ctx, actor, request.DeviceID, pushID, mutation)
		if err != nil {
			// Not a refusal - a refusal is a result - but a dependency that could not answer.
			// The results so far are committed and answered nowhere; the client pushes the
			// whole queue again and the operation log makes the repeat of those exact.
			return PushResponse{}, err
		}
		// The answer is what the operation log keeps and a repeat answers: no hidden mark.
		if result.ServerState != nil {
			result.ServerState = withoutHidden(result.ServerState)
		}
		results = append(results, result)
	}

	latest, err := p.Stream.latest(ctx, actor)
	if err != nil {
		return PushResponse{}, err
	}
	return PushResponse{
		Results:    results,
		Cursor:     latest,
		ServerTime: latest.IssuedAt,
	}, nil
}

// touch registers the device or records its contact, the pull's rule. A push carries no
// cursor, so the position recorded is whatever the row already holds.
func (p PushChanges) touch(ctx context.Context, actor appshared.ActorContext, request PushRequest) error {
	if p.Devices == nil {
		return nil
	}
	contact, err := domain.Contact{
		DeviceID: request.DeviceID, AccountID: actor.AccountID, CredentialID: actor.TokenID,
		Platform: request.Platform, DisplayName: request.DisplayName, Now: p.Stream.Clock.Now(),
	}.Validate()
	if err != nil {
		return err
	}
	return p.Stream.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		_, err := p.Devices.Touch(ctx, contact)
		return err
	})
}

// apply answers one mutation: from the operation log if it was seen before, otherwise by
// performing it and recording what became of it.
func (p PushChanges) apply(
	ctx context.Context, actor appshared.ActorContext, deviceID, pushID shared.ID, m Mutation,
) (Result, error) {
	if m.OpID.IsZero() || !m.OpID.IsUUIDv7() {
		// Without an operation identifier there is nothing to be idempotent about, and the
		// mutation cannot be recorded; refused without a record, which is the honest answer.
		return rejected(m, shared.ErrValidation.WithDetail("sync.op_id_required")), nil
	}
	if !m.Kind.Valid() {
		return rejected(m, shared.ErrValidation.
			WithDetail("sync.kind_unknown").
			WithParams(map[string]string{"kind": string(m.Kind)})), nil
	}

	// Seen before: the answer is the answer (SY-7).
	var stored Result
	var seen bool
	err := p.Stream.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		stored, seen, err = p.answered(ctx, m.OpID)
		return err
	})
	if err != nil {
		return Result{}, err
	}
	if seen {
		return stored, nil
	}

	bounded, err := p.bound(ctx, m)
	if err != nil {
		return rejected(m, err), nil
	}

	apply, served := p.appliers()[bounded.Kind]
	if !served {
		// A kind the contract names and this build does not apply yet. Not recorded: the client
		// keeps the mutation and a later build applies it.
		return rejected(m, shared.ErrUnavailable.
			WithDetail("sync.kind_unavailable").
			WithParams(map[string]string{"kind": string(m.Kind)})), nil
	}

	// Judged before anything is read or written: what the mutation names is either a refusal
	// worth recording or a "not yet" the client keeps, and neither needs a transaction.
	if err := p.judge(bounded); err != nil {
		if !refusal(err) {
			return rejected(m, err), nil
		}
		return p.record(ctx, actor, deviceID, rejected(m, err))
	}

	held, err := p.purged(ctx, actor, bounded)
	if err != nil {
		return Result{}, err
	}
	if held {
		return p.record(ctx, actor, deviceID, rejected(m, shared.ErrGone.WithDetail("sync.gone")))
	}

	// Every event the mutation raises names the push and carries the device's moment beside the
	// server's (offline-sync.md §8); the outbox adapter reads it, and no use case has to know.
	ctx = appshared.ContextWithPush(ctx, appshared.Push{ID: pushID, OccurredAt: momentOf(bounded)})

	// The effect and its record commit together, so that a push that dies halfway leaves neither.
	// The same operation may be on its way in another push: the reservation lets one of them apply it, and
	// the other looks again and answers what that one was told.
	var result Result
	err = p.Stream.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := p.Ops.Reserve(ctx, m.OpID); err != nil {
			return err
		}
		var err error
		// Saves applying what is on record. The answer does not depend on it: the record below would
		// find itself unwritten and undo the application.
		if stored, seen, err = p.answered(ctx, m.OpID); err != nil || seen {
			return err
		}
		if result, err = apply(ctx, actor, bounded); err != nil {
			return err
		}
		written, err := p.Ops.Record(ctx, recordOf(deviceID, result, p.Stream.Clock.Now()))
		if err != nil || written {
			return err
		}
		// Recorded without a reservation, by a refusal or by a server that takes none.
		if stored, seen, err = p.answered(ctx, m.OpID); err != nil {
			return err
		}
		return errAnsweredElsewhere
	})
	if seen && (err == nil || errors.Is(err, errAnsweredElsewhere)) {
		return stored, nil
	}
	if err == nil {
		return result, nil
	}
	if !refusal(err) {
		return Result{}, err
	}
	// The use case refused. The transaction it ran in is gone with whatever it half-did; the
	// refusal is recorded in a fresh one, so that the repeat answers the same refusal rather
	// than trying again (SY-7).
	refused, err := p.refusedPlace(ctx, actor, bounded, rejected(m, err))
	if err != nil {
		return Result{}, err
	}
	return p.record(ctx, actor, deviceID, refused)
}

// momentOf is when the device made the mutation, as far as the server honours it: the bounded
// reading of the mutation, or the latest of its fields' for a patch that carries none of its
// own. Zero when it carried no reading at all, which leaves the event at the server's time.
func momentOf(m Mutation) time.Time {
	var moment time.Time
	consider := func(raw string) {
		if raw == "" {
			return
		}
		if reading, err := shared.ParseHLC(raw); err == nil && reading.Physical.After(moment) {
			moment = reading.Physical
		}
	}
	consider(m.HLC)
	for _, field := range m.Fields {
		consider(field.HLC)
	}
	return moment
}

// errAnsweredElsewhere rolls an application back whose operation another push recorded first.
var errAnsweredElsewhere = errors.New("sync: the operation was recorded by another push")

// answered is what an operation on record was told, inside the caller's transaction.
func (p PushChanges) answered(ctx context.Context, opID shared.ID) (Result, bool, error) {
	record, found, err := p.Ops.Find(ctx, opID)
	if err != nil || !found {
		return Result{}, false, err
	}
	return resultFromRecord(record), true, nil
}

// record writes a refusal's record in its own transaction and answers the refusal - or what the
// operation was told already, where another push recorded it first.
func (p PushChanges) record(
	ctx context.Context, actor appshared.ActorContext, deviceID shared.ID, result Result,
) (Result, error) {
	err := p.Stream.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		written, err := p.Ops.Record(ctx, recordOf(deviceID, result, p.Stream.Clock.Now()))
		if err != nil || written {
			return err
		}
		stored, seen, err := p.answered(ctx, result.OpID)
		if seen {
			result = stored
		}
		return err
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

// bound parses every reading the mutation carries and applies §4.1's rule to each; a reading that
// was moved is logged with the device and the drift, never the content.
func (p PushChanges) bound(ctx context.Context, m Mutation) (Mutation, error) {
	skew := p.Skew
	if skew == 0 {
		skew = DefaultSkew
	}
	now := p.Stream.Clock.Now()
	boundOne := func(raw string) (string, error) {
		if raw == "" {
			return "", nil
		}
		reading, err := shared.ParseHLC(raw)
		if err != nil {
			return "", err
		}
		bounded, drift := domain.Bound(reading, now, skew)
		if drift > 0 {
			// The drift and nothing of the request: the device, the operation and the request
			// identifier are request values, and a log line shaped by one is the injection T-06
			// names. The correlating handler adds the request identifier from the context, the
			// request log beside it names the route and the actor, and the device is on the
			// operation log's row.
			slog.WarnContext(ctx, "a device's clock reading was bounded to server time",
				"drift", drift.String())
		}
		return bounded.String(), nil
	}

	var err error
	if m.HLC, err = boundOne(m.HLC); err != nil {
		return Mutation{}, err
	}
	if len(m.Fields) > 0 {
		fields := make(map[string]FieldChange, len(m.Fields))
		for name, field := range m.Fields {
			if field.HLC, err = boundOne(field.HLC); err != nil {
				return Mutation{}, err
			}
			fields[name] = field
		}
		m.Fields = fields
	}
	return m, nil
}

// purged asks whether the entry the mutation names is a tombstone (offline-sync.md §7): a
// mutation on a purged entry, and a creation under a purged identifier, are `sync.gone`.
func (p PushChanges) purged(ctx context.Context, actor appshared.ActorContext, m Mutation) (bool, error) {
	if p.Tombstones == nil || m.ItemID.IsZero() {
		return false, nil
	}
	var held bool
	err := p.Stream.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		held, err = p.Tombstones.Holds(ctx, "work_item", m.ItemID)
		return err
	})
	return held, err
}

// judge answers what can be said about a mutation from its shape alone - the field names of a
// patch - before it is applied. A refusal is recorded like any other; an "unavailable" is not,
// so that a later build applies what this one does not (patchable).
func (p PushChanges) judge(m Mutation) error {
	if m.Kind.OnEntity() {
		return judgeEntity(m)
	}
	switch m.Kind {
	case domain.ItemPatch:
		for field := range m.Fields {
			if err := patchable(field); err != nil {
				return err
			}
		}
	case domain.ReminderPatch, domain.RecurrencePatch, domain.ContainerPatch, domain.LabelPatch, domain.BucketPatch:
		family, _, _ := domain.FamilyOf(m.Kind)
		for field := range m.Fields {
			if err := family.Judge(field); err != nil {
				return err
			}
		}
	case domain.SetAdd, domain.SetRemove:
		if m.Set == string(work.SetWatchers) {
			// In the contract's enum, and no use case writes a watcher yet: "not yet" rather than
			// "never", so that a client keeps the mutation for a build that does.
			return shared.ErrUnavailable.
				WithDetail("sync.set_unavailable").
				WithParams(map[string]string{"set": m.Set})
		}
		if _, served := p.Sets.owner(work.SetName(m.Set)); !served {
			return shared.ErrValidation.
				WithDetail("sync.set_unknown").
				WithParams(map[string]string{"set": m.Set}).
				WithFields(shared.FieldError{Path: "/set", Code: "sync.set_unknown"})
		}
	}
	return nil
}

// appliers is the table of kinds this build applies. A table in code rather than a name on the
// mutation, for the suggestion package's reason: a stored use case name would be a stored
// capability. Every kind the contract names is here.
func (p PushChanges) appliers() map[domain.MutationKind]applier {
	appliers := map[domain.MutationKind]applier{
		domain.ItemCreate:    p.create,
		domain.ItemPatch:     p.patch,
		domain.ItemDelete:    p.trash,
		domain.Move:          p.move,
		domain.SetAdd:        p.setChange,
		domain.SetRemove:     p.setChange,
		domain.CommentAdd:    p.comment,
		domain.TemplateApply: p.template,
		domain.EntityUpsert:  p.entity,
		domain.EntityPatch:   p.entity,
		domain.EntityDelete:  p.entity,
	}
	for kind := range places {
		appliers[kind] = p.placeMove
	}
	for _, kind := range domain.MutationKinds() {
		if _, _, found := domain.FamilyOf(kind); found {
			appliers[kind] = p.familyRecord
		}
	}
	return appliers
}

// create is `CreateWorkItem` with the client's identifier: the payload is the use case's input,
// and the identifier is written after it so that the payload cannot move it.
func (p PushChanges) create(ctx context.Context, actor appshared.ActorContext, m Mutation) (Result, error) {
	if _, named := m.Payload[work.FieldPartOfID]; named {
		return Result{}, shared.ErrValidation.
			WithDetail("sync.field_not_mergeable").
			WithParams(map[string]string{"field": work.FieldPartOfID}).
			WithFields(shared.FieldError{Path: "/payload/" + work.FieldPartOfID, Code: "sync.field_not_mergeable"})
	}
	in := inputOf(m.Payload)
	in["id"] = m.ItemID.String()
	out, err := p.Catalogue.Invoke(ctx, "CreateWorkItem", actor, in)
	if err != nil {
		return Result{}, err
	}
	return Result{OpID: m.OpID, Result: domain.Applied, EntityID: m.ItemID, ServerState: out}, nil
}

// trash is `TrashWorkItem`. A device deleting an entry that is already in the trash is somebody
// making sure, and the use case answers it as it answers a repeated call over the API.
func (p PushChanges) trash(ctx context.Context, actor appshared.ActorContext, m Mutation) (Result, error) {
	if m.ItemID.IsZero() {
		return Result{}, shared.ErrValidation.WithDetail("sync.item_required")
	}
	out, err := p.Catalogue.Invoke(ctx, "TrashWorkItem", actor, usecase.Input{"item_id": m.ItemID.String()})
	if err != nil {
		return Result{}, err
	}
	return Result{OpID: m.OpID, Result: domain.Applied, EntityID: m.ItemID, ServerState: out}, nil
}

// comment is `AddComment` with the client's identifier for the comment, taken from the payload's
// `id`, on the entry the mutation names.
func (p PushChanges) comment(ctx context.Context, actor appshared.ActorContext, m Mutation) (Result, error) {
	if m.ItemID.IsZero() {
		return Result{}, shared.ErrValidation.WithDetail("sync.item_required")
	}
	in := inputOf(m.Payload)
	in["item_id"] = m.ItemID.String()
	out, err := p.Catalogue.Invoke(ctx, "AddComment", actor, in)
	if err != nil {
		return Result{}, err
	}
	commentID, _ := out["id"].(string)
	return Result{OpID: m.OpID, Result: domain.Applied, EntityID: shared.ID(commentID), ServerState: out}, nil
}

// inputOf is the payload as the catalogue's input. Copied, so that what an applier adds never
// reaches the mutation the results are answered from.
func inputOf(payload map[string]any) usecase.Input {
	in := make(usecase.Input, len(payload)+1)
	for field, value := range payload {
		in[field] = value
	}
	return in
}

// refusal reports whether an error is the client's - a refusal that is a result rather than a
// dependency that could not answer.
func refusal(err error) bool {
	switch shared.AsError(err).Category {
	case shared.CategoryValidation, shared.CategoryNotFound, shared.CategoryConflict,
		shared.CategoryForbidden, shared.CategoryGone:
		return true
	}
	return false
}

// rejected is the result of a refusal.
func rejected(m Mutation, err error) Result {
	failure := shared.AsError(err)
	code := failure.DetailCode
	if code == "" {
		code = failure.Code
	}
	entityID := m.ItemID
	if !m.EntityID.IsZero() {
		entityID = m.EntityID
	}
	return Result{
		OpID: m.OpID, Result: domain.Rejected, EntityID: entityID,
		Error: &ResultError{Code: failure.Code, MessageCode: code, Params: failure.Params, Fields: failure.Fields},
	}
}

// recordOf is the result as the operation log keeps it.
func recordOf(deviceID shared.ID, result Result, at time.Time) repository.OpRecord {
	return repository.OpRecord{
		OpID: result.OpID, DeviceID: deviceID, Result: result.Result, EntityID: result.EntityID,
		Response: resultOutput(result), AppliedAt: at,
	}
}

// withoutHidden is an entry's state as the replica holds it: without the mark of what its collection
// hides, which a client derives from the container's structure (offline-sync.md §4.2). A mark stored
// in the replica would go stale at the next change of that structure, which reaches no entry record.
func withoutHidden(state map[string]any) map[string]any {
	if _, marked := state["hidden"]; !marked {
		return state
	}
	copied := make(map[string]any, len(state))
	for key, value := range state {
		if key != "hidden" {
			copied[key] = value
		}
	}
	return copied
}

// resultOutput is the result in the contract's field names - what the operation log stores and
// what a repeat answers, so that the two cannot differ.
func resultOutput(result Result) map[string]any {
	out := map[string]any{
		"op_id":        result.OpID.String(),
		"result":       string(result.Result),
		"entity_id":    nil,
		"server_state": nil,
		"conflict":     nil,
		"error":        nil,
	}
	if !result.PlacedElement.IsZero() {
		out["placed_element"] = result.PlacedElement.String()
	}
	if !result.EntityID.IsZero() {
		out["entity_id"] = result.EntityID.String()
	}
	if result.ServerState != nil {
		out["server_state"] = withoutHidden(result.ServerState)
	}
	if result.Conflict != nil {
		conflict := map[string]any{
			"field": result.Conflict.Field, "mine": result.Conflict.Mine, "theirs": result.Conflict.Theirs,
			"preserved_comment_id": nil,
		}
		if !result.Conflict.PreservedCommentID.IsZero() {
			conflict["preserved_comment_id"] = result.Conflict.PreservedCommentID.String()
		}
		out["conflict"] = conflict
	}
	if result.Error != nil {
		failure := map[string]any{"code": result.Error.Code, "message_code": result.Error.MessageCode}
		if len(result.Error.Params) > 0 {
			failure["params"] = paramsOutput(result.Error.Params)
		}
		if len(result.Error.Fields) > 0 {
			fields := make([]any, 0, len(result.Error.Fields))
			for _, field := range result.Error.Fields {
				entry := map[string]any{"path": field.Path, "code": field.Code}
				if len(field.Params) > 0 {
					entry["params"] = paramsOutput(field.Params)
				}
				fields = append(fields, entry)
			}
			failure["field_errors"] = fields
		}
		out["error"] = failure
	}
	return out
}

// paramsOutput and paramsOf hold a message's values in the JSON shape the log stores, so that the
// answer and its repeat read the same.
func paramsOutput(params map[string]string) map[string]any {
	out := make(map[string]any, len(params))
	for key, value := range params {
		out[key] = value
	}
	return out
}

func paramsOf(raw any) map[string]string {
	values, ok := raw.(map[string]any)
	if !ok || len(values) == 0 {
		return nil
	}
	out := make(map[string]string, len(values))
	for key, value := range values {
		if text, ok := value.(string); ok {
			out[key] = text
		}
	}
	return out
}

// resultFromRecord reads a stored result back. The record's own columns are the truth for the
// fields they hold; the response carries what the columns do not.
func resultFromRecord(record repository.OpRecord) Result {
	result := Result{OpID: record.OpID, Result: record.Result, EntityID: record.EntityID}
	if state, ok := record.Response["server_state"].(map[string]any); ok {
		result.ServerState = state
	}
	if placed, ok := record.Response["placed_element"].(string); ok {
		result.PlacedElement = shared.ID(placed)
	}
	if conflict, ok := record.Response["conflict"].(map[string]any); ok {
		detail := &ConflictDetail{Mine: conflict["mine"], Theirs: conflict["theirs"]}
		detail.Field, _ = conflict["field"].(string)
		if id, ok := conflict["preserved_comment_id"].(string); ok {
			detail.PreservedCommentID = shared.ID(id)
		}
		result.Conflict = detail
	}
	if failure, ok := record.Response["error"].(map[string]any); ok {
		code, _ := failure["code"].(string)
		message, _ := failure["message_code"].(string)
		result.Error = &ResultError{Code: code, MessageCode: message, Params: paramsOf(failure["params"])}
		fields, _ := failure["field_errors"].([]any)
		for _, raw := range fields {
			field, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			path, _ := field["path"].(string)
			fieldCode, _ := field["code"].(string)
			result.Error.Fields = append(result.Error.Fields,
				shared.FieldError{Path: path, Code: fieldCode, Params: paramsOf(field["params"])})
		}
	}
	return result
}

// Encode is how the presentation layer spells the cursor after a push.
func (p PushChanges) Encode(position Position) string { return p.Stream.Encode(position) }
