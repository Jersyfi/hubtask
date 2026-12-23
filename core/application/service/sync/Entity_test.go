// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package sync

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/sync"
)

var linkMinted = shared.ID("01936f2a-7c1e-7000-8000-0000000011b1")

func pushOne(t *testing.T, f pushFixture, m Mutation) Result {
	t.Helper()
	response, err := f.push.Push(t.Context(), pusher(), PushRequest{DeviceID: device, Mutations: []Mutation{m}})
	if err != nil {
		t.Fatalf("pushing: %v", err)
	}
	if len(response.Results) != 1 {
		t.Fatalf("%d results, want one", len(response.Results))
	}
	return response.Results[0]
}

func callNames(f pushFixture) []string {
	names := make([]string, 0, len(f.catalogue.calls))
	for _, call := range f.catalogue.calls {
		names = append(names, call.name)
	}
	return names
}

// An upsert of a type the server does not hold is its creation, under the device's key, through
// the use case a person would call - the change is asked first and answers "not found".
func TestAnUpsertOfAnUnknownEntityCreatesIt(t *testing.T) {
	f := pushing(t)
	f.catalogue.errs["ChangeEntryType"] = shared.ErrNotFound.WithDetail("entry_types.not_found")
	f.catalogue.outputs["CreateEntryType"] = usecase.Output{"id": "01936f2a-7c1e-7000-8000-0000000011c1", "key": "risk", "version": 1}

	result := pushOne(t, f, Mutation{
		OpID: opA, Kind: domain.EntityUpsert, Entity: domain.EntityEntryType, EntityKey: "risk",
		Payload: map[string]any{"key": "moved", "level": "TASK", "name": "Risk", "icon": "alert", "color_token": "red"},
	})
	if result.Result != domain.Applied || result.ServerState["key"] != "risk" || result.EntityID != "01936f2a-7c1e-7000-8000-0000000011c1" {
		t.Errorf("the result is %+v", result)
	}
	if names := callNames(f); len(names) != 2 || names[0] != "ChangeEntryType" || names[1] != "CreateEntryType" {
		t.Fatalf("called %v", names)
	}
	create := f.catalogue.calls[1].in
	// The key is the mutation's: the payload cannot move it. A creation keeps the level.
	if create["key"] != "risk" || create["level"] != "TASK" {
		t.Errorf("the creation's input was %v", create)
	}
	if record, found := f.ops.records[opA]; !found || record.Result != domain.Applied {
		t.Errorf("the record is %+v (found=%v)", record, found)
	}
}

// The versioned rule: an upsert of an entity the server holds changes it against the device's base
// version and leaves out what only a creation sets; the server's direction stands.
func TestAnUpsertOfAHeldEntityChangesItAgainstItsBase(t *testing.T) {
	f := pushing(t)
	f.catalogue.outputs["ChangeLinkType"] = usecase.Output{"key": "feeds", "name": "Feeds", "version": 4}
	base := 3

	result := pushOne(t, f, Mutation{
		OpID: opA, Kind: domain.EntityUpsert, Entity: domain.EntityLinkType, EntityKey: "feeds", BaseVersion: &base,
		Payload: map[string]any{"name": "Feeds", "direction": "SYMMETRIC", "cardinality": "ONE", "expected_version": 99},
	})
	if result.Result != domain.Applied || result.ServerState["version"] != 4 {
		t.Errorf("the result is %+v", result)
	}
	if names := callNames(f); len(names) != 1 || names[0] != "ChangeLinkType" {
		t.Fatalf("called %v", names)
	}
	in := f.catalogue.calls[0].in
	if in["key"] != "feeds" || in["name"] != "Feeds" || in["expected_version"] != 3 {
		t.Errorf("the change's input was %v", in)
	}
	if _, sent := in["direction"]; sent {
		t.Errorf("a creation-only field reached the change: %v", in)
	}
}

// A stale base is refused with the entity's own conflict and recorded, so that a repeat answers the
// same; the device adopts the server's copy from the log.
func TestAPatchOnAStaleBaseIsRejectedWithTheEntitysConflict(t *testing.T) {
	f := pushing(t)
	f.catalogue.errs["ChangeRole"] = shared.ErrVersionConflict.WithDetail("roles.version_conflict")
	base := 2

	m := Mutation{
		OpID: opA, Kind: domain.EntityPatch, Entity: domain.EntityCustomRole, EntityKey: "auditor", BaseVersion: &base,
		Payload: map[string]any{"name": "Auditor", "permissions": []any{"READ"}},
	}
	result := pushOne(t, f, m)
	if result.Result != domain.Rejected || result.Error == nil || result.Error.MessageCode != "roles.version_conflict" {
		t.Errorf("the result is %+v", result)
	}
	if f.catalogue.calls[0].in["expected_version"] != 2 {
		t.Errorf("the base did not reach the change: %v", f.catalogue.calls[0].in)
	}
	again := pushOne(t, f, m)
	if again.Result != domain.Rejected || len(f.catalogue.calls) != 1 {
		t.Errorf("the repeat answered %+v after %d calls", again, len(f.catalogue.calls))
	}
}

// The presence rule: a link is drawn under the device's identifier, a deletion of one already gone
// is applied, and a link is never patched.
func TestALinkIsAPresence(t *testing.T) {
	f := pushing(t)
	f.catalogue.outputs["LinkEntries"] = usecase.Output{"id": linkMinted.String(), "type": "depends_on"}
	f.catalogue.errs["UnlinkEntries"] = shared.ErrNotFound.WithDetail("links.not_found")

	drawn := pushOne(t, f, Mutation{
		OpID: opA, Kind: domain.EntityUpsert, Entity: domain.EntityEntryLink, EntityKey: linkMinted.String(),
		Payload: map[string]any{"item_id": itemX.String(), "target_id": collectionA.String(), "type": "depends_on"},
	})
	if drawn.Result != domain.Applied || drawn.EntityID != linkMinted || f.catalogue.calls[0].in["id"] != linkMinted.String() {
		t.Errorf("drawn %+v with %v", drawn, f.catalogue.calls[0].in)
	}

	gone := pushOne(t, f, Mutation{OpID: opB, Kind: domain.EntityDelete, Entity: domain.EntityEntryLink, EntityKey: linkMinted.String()})
	if gone.Result != domain.Applied || gone.EntityID != linkMinted || f.catalogue.calls[1].in["link_id"] != linkMinted.String() {
		t.Errorf("removed %+v with %v", gone, f.catalogue.calls[1].in)
	}

	patched := pushOne(t, f, Mutation{
		OpID: shared.ID("01936f2a-7c1e-7000-8000-000000000f03"), Kind: domain.EntityPatch,
		Entity: domain.EntityEntryLink, EntityKey: linkMinted.String(),
	})
	if patched.Result != domain.Rejected || patched.Error.MessageCode != "sync.entity_not_patchable" || len(f.catalogue.calls) != 2 {
		t.Errorf("a patch answered %+v", patched)
	}
}

func TestAnEntityMutationNamesAKnownEntityAndItsKey(t *testing.T) {
	cases := map[string]struct {
		m    Mutation
		code string
	}{
		"an unknown entity": {Mutation{OpID: opA, Kind: domain.EntityUpsert, Entity: "custom_field", EntityKey: "x"}, "sync.entity_unknown"},
		"no key":            {Mutation{OpID: opA, Kind: domain.EntityDelete, Entity: domain.EntityWorkflow}, "sync.entity_key_required"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := pushing(t)
			result := pushOne(t, f, c.m)
			if result.Result != domain.Rejected || result.Error.MessageCode != c.code || len(f.catalogue.calls) != 0 {
				t.Errorf("answered %+v after %d calls", result, len(f.catalogue.calls))
			}
		})
	}
}

// UC-TIM-01 check 9: a timer started, stopped and discarded offline is pushed as the caller's own
// timer - a start through StartTimer with the device's moment, a stop through StopTimer, a discard
// through DiscardTimer - and its key reaches no use case.
func TestATimerQueuedOfflineIsStartedStoppedAndDiscarded(t *testing.T) {
	f := pushing(t)
	f.catalogue.outputs["StartTimer"] = usecase.Output{"running": true, "started_at": "2026-11-02T09:00:00Z"}
	started := pushOne(t, f, Mutation{
		OpID: opA, Kind: domain.EntityUpsert, Entity: domain.EntityTimer, EntityKey: "own",
		Payload: map[string]any{"work_type": "development", "started_at": "2026-11-02T09:00:00Z"},
	})
	if started.Result != domain.Applied || started.EntityID != pusher().AccountID || started.ServerState["running"] != true {
		t.Fatalf("the start is %+v, want the timer running under the caller's account", started)
	}
	if names := callNames(f); len(names) != 1 || names[0] != "StartTimer" {
		t.Fatalf("a start called %v, want StartTimer alone", names)
	}
	if in := f.catalogue.calls[0].in; in["started_at"] != "2026-11-02T09:00:00Z" || len(in) != 2 {
		t.Errorf("the start's input was %v, want the payload and no key", in)
	}

	f = pushing(t)
	f.catalogue.outputs["StopTimer"] = usecase.Output{"id": "01936f2a-7c1e-7000-8000-0000000011d1", "minutes": 51}
	stopped := pushOne(t, f, Mutation{
		OpID: opB, Kind: domain.EntityPatch, Entity: domain.EntityTimer, EntityKey: "own",
		Payload: map[string]any{"stopped_at": "2026-11-02T09:51:00Z", "zone": "Europe/Berlin"},
	})
	if stopped.Result != domain.Applied || callNames(f)[0] != "StopTimer" || stopped.ServerState != nil || stopped.EntityID != pusher().AccountID {
		t.Fatalf("the stop is %+v, called %v", stopped, callNames(f))
	}
	if in := f.catalogue.calls[0].in; in["stopped_at"] != "2026-11-02T09:51:00Z" || in["zone"] != "Europe/Berlin" || len(in) != 2 {
		t.Errorf("the stop's input was %v", in)
	}

	f = pushing(t)
	f.catalogue.errs["DiscardTimer"] = shared.ErrNotFound.WithDetail("timers.not_running")
	discarded := pushOne(t, f, Mutation{OpID: opA, Kind: domain.EntityDelete, Entity: domain.EntityTimer, EntityKey: "own"})
	if discarded.Result != domain.Applied || callNames(f)[0] != "DiscardTimer" || len(f.catalogue.calls[0].in) != 0 {
		t.Errorf("a discard of a timer already gone is %+v with %v", discarded, f.catalogue.calls)
	}
}

// user-experience.md §5.11: time recorded, corrected, changed and deleted offline is pushed through
// the use cases a person calls online - LogTime without the client's key, CorrectTimeRecord on the
// record `corrects` names, UpdateTimeRecord and DeleteTimeRecord on the key at the base version -
// and a recording is answered under the server's identifier.
func TestTimeRecordedOfflineIsSentThroughItsUseCases(t *testing.T) {
	const minted, server, approved = "01936f2a-7c1e-7000-8000-0000000012a1", "01936f2a-7c1e-7000-8000-0000000012a2", "01936f2a-7c1e-7000-8000-0000000012a3"
	version := 3

	f := pushing(t)
	f.catalogue.outputs["LogTime"] = usecase.Output{"id": server, "minutes": 45, "version": 1}
	logged := pushOne(t, f, Mutation{
		OpID: opA, Kind: domain.EntityUpsert, Entity: domain.EntityTimeRecord, EntityKey: minted,
		Payload: map[string]any{"day": "2026-11-02", "minutes": 45, "work_type": "development"},
	})
	if logged.Result != domain.Applied || logged.EntityID != shared.ID(server) || logged.ServerState["minutes"] != 45 {
		t.Fatalf("the recording is %+v", logged)
	}
	if names := callNames(f); len(names) != 1 || names[0] != "LogTime" {
		t.Fatalf("a recording called %v, want LogTime alone", names)
	}
	if in := f.catalogue.calls[0].in; in["record_id"] != nil || in["minutes"] != 45 || len(in) != 3 {
		t.Errorf("the recording's input was %v, want the payload and no key", in)
	}

	f = pushing(t)
	f.catalogue.outputs["CorrectTimeRecord"] = usecase.Output{"id": server}
	corrected := pushOne(t, f, Mutation{
		OpID: opB, Kind: domain.EntityUpsert, Entity: domain.EntityTimeRecord, EntityKey: minted,
		Payload: map[string]any{"corrects": approved, "day": "2026-11-03", "minutes": -15},
	})
	if corrected.Result != domain.Applied || callNames(f)[0] != "CorrectTimeRecord" {
		t.Fatalf("the correction is %+v, called %v", corrected, callNames(f))
	}
	if in := f.catalogue.calls[0].in; in["record_id"] != approved || in["corrects"] != nil || in["minutes"] != -15 {
		t.Errorf("the correction's input was %v", in)
	}

	f = pushing(t)
	f.catalogue.outputs["UpdateTimeRecord"] = usecase.Output{"id": server, "minutes": 30}
	changed := pushOne(t, f, Mutation{
		OpID: opA, Kind: domain.EntityPatch, Entity: domain.EntityTimeRecord, EntityKey: server, BaseVersion: &version,
		Payload: map[string]any{"minutes": 30},
	})
	if changed.Result != domain.Applied || callNames(f)[0] != "UpdateTimeRecord" {
		t.Fatalf("the change is %+v, called %v", changed, callNames(f))
	}
	if in := f.catalogue.calls[0].in; in["record_id"] != server || in["expected_version"] != version {
		t.Errorf("the change's input was %v", in)
	}

	f = pushing(t)
	deleted := pushOne(t, f, Mutation{OpID: opB, Kind: domain.EntityDelete, Entity: domain.EntityTimeRecord, EntityKey: server, BaseVersion: &version})
	if deleted.Result != domain.Applied || callNames(f)[0] != "DeleteTimeRecord" {
		t.Fatalf("the deletion is %+v, called %v", deleted, callNames(f))
	}
	if in := f.catalogue.calls[0].in; in["record_id"] != server || in["expected_version"] != version {
		t.Errorf("the deletion's input was %v", in)
	}
}

// UC-TIM-01 check 9, offline-sync.md §4.4: a stop queued offline that finds no timer running, or
// a running one started more than the skew bound after the stop's moment - another timer, started
// since - is settled: MERGED, nothing changed, the other timer left running. The use case's own
// refusal is what an online stop answers, so the settling is the push's.
func TestAStaleTimerStopIsSettledAndLeavesTheOtherTimer(t *testing.T) {
	for _, code := range []string{"timers.not_running", "timers.not_started"} {
		t.Run(code, func(t *testing.T) {
			f := pushing(t)
			f.catalogue.errs["StopTimer"] = shared.ErrValidation.WithDetail(code).
				WithParams(map[string]string{"started_at": "2026-11-02T10:51:00Z"})
			if code == "timers.not_running" {
				f.catalogue.errs["StopTimer"] = shared.ErrNotFound.WithDetail(code)
			}
			stopped := pushOne(t, f, Mutation{
				OpID: opB, Kind: domain.EntityPatch, Entity: domain.EntityTimer, EntityKey: "own",
				Payload: map[string]any{"stopped_at": "2026-11-02T09:51:00Z", "zone": "Europe/Berlin"},
			})
			if stopped.Result != domain.Merged || stopped.Error != nil || stopped.ServerState != nil || stopped.EntityID != pusher().AccountID {
				t.Errorf("a stale stop answered %+v, want MERGED without a state", stopped)
			}
			for _, name := range callNames(f) {
				if name != "StopTimer" {
					t.Errorf("a stale stop called %s", name)
				}
			}
		})
	}

	// Any other refusal of a stop stays a refusal.
	f := pushing(t)
	f.catalogue.errs["StopTimer"] = shared.ErrValidation.WithDetail("timers.ran_too_long")
	stopped := pushOne(t, f, Mutation{
		OpID: opB, Kind: domain.EntityPatch, Entity: domain.EntityTimer, EntityKey: "own",
		Payload: map[string]any{"stopped_at": "2026-11-02T09:51:00Z", "zone": "Europe/Berlin"},
	})
	if stopped.Result != domain.Rejected || stopped.Error.MessageCode != "timers.ran_too_long" {
		t.Errorf("a stop run too long answered %+v, want REJECTED", stopped)
	}
}

// offline-sync.md §4.4: the running timer began within the skew bound after the stop's moment, so
// the stop may be the person's stop of that very timer on a device whose clock is behind - started
// 09:00, stopped two minutes later on a device five minutes slow: its `timers.not_started` stays a
// refusal the person sees, as does one whose start or moment the push cannot read.
func TestAStopOfTheRunningTimerFromASlowClockStaysRefused(t *testing.T) {
	for name, c := range map[string]struct{ started, stopped string }{
		"started three minutes after the stop": {"2026-11-02T09:00:00Z", "2026-11-02T08:57:00Z"},
		"started at the bound after the stop":  {"2026-11-02T09:02:00Z", "2026-11-02T08:57:00Z"},
		"a refusal that names no start":        {"", "2026-11-02T08:57:00Z"},
		"a stop that carries no moment":        {"2026-11-02T09:00:00Z", ""},
	} {
		t.Run(name, func(t *testing.T) {
			f := pushing(t)
			refusal := shared.ErrValidation.WithDetail("timers.not_started")
			if c.started != "" {
				refusal = refusal.WithParams(map[string]string{"started_at": c.started})
			}
			f.catalogue.errs["StopTimer"] = refusal
			payload := map[string]any{"zone": "Europe/Berlin"}
			if c.stopped != "" {
				payload["stopped_at"] = c.stopped
			}
			stopped := pushOne(t, f, Mutation{
				OpID: opB, Kind: domain.EntityPatch, Entity: domain.EntityTimer, EntityKey: "own", Payload: payload,
			})
			if stopped.Result != domain.Rejected || stopped.Error == nil || stopped.Error.MessageCode != "timers.not_started" {
				t.Errorf("a stop of the running timer answered %+v, want REJECTED timers.not_started", stopped)
			}
		})
	}
}
