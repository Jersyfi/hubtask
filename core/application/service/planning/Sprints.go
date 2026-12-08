// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package planning

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	planrepo "github.com/Jersyfi/hubtask/core/application/repository/planning"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const (
	CreateSprintName         = "CreateSprint"
	UpdateSprintName         = "UpdateSprint"
	ListSprintsName          = "ListSprints"
	ReadSprintName           = "ReadSprint"
	DeleteSprintName         = "DeleteSprint"
	RestoreSprintName        = "RestoreSprint"
	AddSprintEntriesName     = "AddSprintEntries"
	RemoveSprintEntriesName  = "RemoveSprintEntries"
	StartSprintName          = "StartSprint"
	CloseSprintName          = "CloseSprint"
	ReadSprintBacklogName    = "ReadSprintBacklog"
	ReadVelocityName         = "ReadVelocity"
	ListMyRunningSprintsName = "ListMyRunningSprints"
)

const sprintTarget = "sprint"

// The stable audit codes of sprints (audit.md §2). A sprint's name and goal are a person's words
// and go as fingerprints (rule 10).
const (
	SprintCreatedAction        audit.Action = "sprint.created"
	SprintUpdatedAction        audit.Action = "sprint.updated"
	SprintDeletedAction        audit.Action = "sprint.deleted"
	SprintRestoredAction       audit.Action = "sprint.restored"
	SprintStartedAction        audit.Action = "sprint.started"
	SprintClosedAction         audit.Action = "sprint.closed"
	SprintEntriesAddedAction   audit.Action = "sprint.entries_added"
	SprintEntriesRemovedAction audit.Action = "sprint.entries_removed"
	SprintReadAction           audit.Action = "sprint.read"
	VelocityReadAction         audit.Action = "sprint.velocity_read"
	maxSprintsListed                        = 200
	maxBacklog                              = 500
	// maxMySprints bounds *Today*'s Sprint band: a person is in few sprints at once.
	maxMySprints = 20
)

// SprintOutput is a sprint as every door returns it (schema Sprint).
func SprintOutput(s domain.Sprint) usecase.Output {
	return usecase.Output{
		"id": s.ID.String(), "collection_id": s.CollectionID.String(), "name": s.Name, "goal": s.Goal,
		"start_on": s.StartOn.String(), "end_on": s.EndOn.String(), "state": string(s.State), "unit": string(s.Unit),
		"committed_value": s.CommittedValue, "committed_count": s.CommittedCount,
		"completed_value": s.CompletedValue, "completed_count": s.CompletedCount,
		"started_at": timeOrNil(s.StartedAt), "closed_at": timeOrNil(s.ClosedAt), "version": s.Version,
	}
}

// EstimateOutput is an estimate, or null for an entry without one.
func EstimateOutput(e domain.Estimate, ok bool) any {
	if !ok {
		return nil
	}
	var size any
	if e.Size != "" {
		size = e.Size
	}
	return usecase.Output{"unit": string(e.Unit), "value": e.Value, "size": size}
}

func parseDay(in usecase.Input, field string) (domain.Day, error) {
	raw := in.String(field)
	at, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return 0, invalid("/"+field, "sprints.date_invalid")
	}
	return domain.DayFrom(at.Year(), at.Month(), at.Day()), nil
}

// collection reads the collection a sprint belongs to and asks the permission at it; a hub has no
// sprints.
func (p Planner) collection(
	ctx context.Context, actor appshared.ActorContext, id shared.ID, permission service.Permission,
	action audit.Action, scope string,
) (work.Container, error) {
	if id.IsZero() {
		return work.Container{}, invalid("/collection_id", "sprints.collection_required")
	}
	container, err := p.plan(ctx, actor, id, permission, action, scope)
	if err != nil {
		return work.Container{}, err
	}
	if container.Type != work.ContainerCollection {
		return work.Container{}, invalid("/collection_id", "sprints.collection_required")
	}
	return container, nil
}

// sprint reads a sprint and asks the permission at its collection.
func (p Planner) sprint(
	ctx context.Context, actor appshared.ActorContext, id shared.ID, permission service.Permission,
	action audit.Action, scope string,
) (domain.Sprint, error) {
	if id.IsZero() {
		return domain.Sprint{}, invalid("/sprint_id", "sprints.id_required")
	}
	var sprint domain.Sprint
	if err := p.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := p.Sprints.Find(ctx, id)
		sprint = found
		return err
	}); err != nil {
		return domain.Sprint{}, err
	}
	if _, err := p.plan(ctx, actor, sprint.CollectionID, permission, action, scope); err != nil {
		return domain.Sprint{}, err
	}
	return sprint, nil
}

// calendar answers the working days and the zone a sprint's days are counted in.
func (p Planner) calendar(ctx context.Context, actor appshared.ActorContext, key, zoneName string) (domain.Workdays, *time.Location, error) {
	zone := time.UTC
	if zoneName != "" {
		loaded, err := time.LoadLocation(zoneName)
		if err != nil {
			return nil, nil, invalid("/zone", "planning.zone_unknown")
		}
		zone = loaded
	}
	if key == "" {
		return weekdays{}, zone, nil
	}
	if p.Calendars == nil {
		return nil, nil, invalid("/calendar", "calendars.not_found")
	}
	var days domain.Workdays
	err := p.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := p.Calendars.Find(ctx, key)
		if err != nil {
			return err
		}
		days, zone = found.Calendar, found.Calendar.Zone()
		return nil
	})
	return days, zone, err
}

func sprintFields(s domain.Sprint) domain.SprintFields {
	return domain.SprintFields{Name: s.Name, Goal: s.Goal, StartOn: s.StartOn, EndOn: s.EndOn, Unit: s.Unit}
}

// CreateSprint plans a sprint of a collection: its name, goal, days and the unit it counts in
// (PLN-06).
type CreateSprint struct{ Planner Planner }

// Execute plans the sprint.
func (h CreateSprint) Execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, fields domain.SprintFields) (domain.Sprint, error) {
	collection, err := h.Planner.collection(ctx, actor, collectionID, service.PermissionWriteItems, SprintCreatedAction, itemsWrite)
	if err != nil {
		return domain.Sprint{}, err
	}
	now := h.Planner.Clock.Now()
	sprint, err := domain.NewSprint(domain.NewSprintInput{
		ID: h.Planner.IDs.NewID(), TenantID: actor.TenantID, CollectionID: collection.ID, CreatedBy: actor.AccountID,
		Fields: fields, Now: now, Text: h.Planner.Text,
	})
	if err != nil {
		return domain.Sprint{}, err
	}
	err = h.Planner.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.Planner.Sprints.Insert(ctx, sprint); err != nil {
			return err
		}
		if err := h.Planner.sprintChanged(ctx, actor, sprint); err != nil {
			return err
		}
		return h.Planner.record(ctx, actor, SprintCreatedAction, sprintTarget, sprint.ID, now,
			audit.Change{Field: "collection_id", Classification: audit.Open, To: collection.ID.String()},
			audit.Change{Field: "name", Classification: audit.Sensitive, To: sprint.Name},
			audit.Change{Field: "goal", Classification: audit.Sensitive, To: sprint.Goal},
			audit.Change{Field: "start_on", Classification: audit.Open, To: sprint.StartOn.String()},
			audit.Change{Field: "end_on", Classification: audit.Open, To: sprint.EndOn.String()})
	})
	if err != nil {
		return domain.Sprint{}, err
	}
	return sprint, nil
}

func sprintFieldInputs(required bool) []usecase.Field {
	return []usecase.Field{
		{Name: "name", Kind: usecase.KindString, Required: required, Description: "Up to 120 characters, on one line."},
		{Name: "goal", Kind: usecase.KindString, Description: "What the sprint is for, up to 500 characters."},
		{Name: "start_on", Kind: usecase.KindString, Required: required, Description: "The first day, YYYY-MM-DD."},
		{Name: "end_on", Kind: usecase.KindString, Required: required, Description: "The last day, YYYY-MM-DD; at most 92 days after the first."},
		{Name: "unit", Kind: usecase.KindString, Enum: []string{"POINTS", "HOURS"}, Description: "What the commitment and velocity count; POINTS without, T-shirt sizes among them."},
	}
}

// Descriptor is the catalogue entry.
func (h CreateSprint) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: CreateSprintName, Permission: service.PermissionWriteItems,
		Option: module.Sprints,
		Summary: "Plans a sprint of a collection: a name, a goal, its first and last day and whether it counts " +
			"points or hours. It starts PLANNED; entries join it before or while it runs.",
		SideEffects: "Writes the sprint and an audit entry.",
		TokenScope:  itemsWrite,
		Input: append([]usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection - the team's board - the sprint belongs to."},
		}, sprintFieldInputs(true)...),
		Audit:    usecase.AuditDeclaration{Action: SprintCreatedAction},
		Activity: usecase.ActivityDeclaration{Exempt: "a sprint is planned beside the entries and changes none."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collection, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			start, err := parseDay(in, "start_on")
			if err != nil {
				return nil, err
			}
			end, err := parseDay(in, "end_on")
			if err != nil {
				return nil, err
			}
			sprint, err := h.Execute(ctx, actor, collection, domain.SprintFields{
				Name: in.String("name"), Goal: in.String("goal"), StartOn: start, EndOn: end,
				Unit: domain.EstimateUnit(in.String("unit")),
			})
			if err != nil {
				return nil, err
			}
			return SprintOutput(sprint), nil
		}),
	}, sprintTarget)
}

// UpdateSprint changes a sprint's name, goal, days or unit (PLN-06). A running sprint keeps its
// first day and unit; a closed one does not change.
type UpdateSprint struct{ Planner Planner }

// UpdateSprintCommand is the input, typed; a nil field keeps what stands.
type UpdateSprintCommand struct {
	SprintID       shared.ID
	Name, Goal     *string
	StartOn, EndOn *domain.Day
	Unit           *domain.EstimateUnit
	Version        int
}

// Execute changes the sprint.
func (h UpdateSprint) Execute(ctx context.Context, actor appshared.ActorContext, cmd UpdateSprintCommand) (domain.Sprint, error) {
	sprint, err := h.Planner.sprint(ctx, actor, cmd.SprintID, service.PermissionWriteItems, SprintUpdatedAction, itemsWrite)
	if err != nil {
		return domain.Sprint{}, err
	}
	if cmd.Version != 0 && cmd.Version != sprint.Version {
		return domain.Sprint{}, shared.ErrVersionConflict.WithDetail("sprints.version_conflict")
	}
	before := sprint
	fields := sprintFields(sprint)
	if cmd.Name != nil {
		fields.Name = *cmd.Name
	}
	if cmd.Goal != nil {
		fields.Goal = *cmd.Goal
	}
	if cmd.StartOn != nil {
		fields.StartOn = *cmd.StartOn
	}
	if cmd.EndOn != nil {
		fields.EndOn = *cmd.EndOn
	}
	if cmd.Unit != nil {
		fields.Unit = *cmd.Unit
	}
	now := h.Planner.Clock.Now()
	if err := sprint.Change(fields, now, h.Planner.Text); err != nil {
		return domain.Sprint{}, err
	}
	err = h.Planner.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.Planner.Sprints.Update(ctx, sprint, before.Version); err != nil {
			return err
		}
		changed := sprint
		changed.Version = before.Version + 1
		if err := h.Planner.sprintChanged(ctx, actor, changed); err != nil {
			return err
		}
		return h.Planner.record(ctx, actor, SprintUpdatedAction, sprintTarget, sprint.ID, now,
			audit.Change{Field: "name", Classification: audit.Sensitive, From: before.Name, To: sprint.Name},
			audit.Change{Field: "goal", Classification: audit.Sensitive, From: before.Goal, To: sprint.Goal},
			audit.Change{Field: "start_on", Classification: audit.Open, From: before.StartOn.String(), To: sprint.StartOn.String()},
			audit.Change{Field: "end_on", Classification: audit.Open, From: before.EndOn.String(), To: sprint.EndOn.String()},
			audit.Change{Field: "unit", Classification: audit.Open, From: string(before.Unit), To: string(sprint.Unit)})
	})
	if err != nil {
		return domain.Sprint{}, err
	}
	sprint.Version = before.Version + 1
	return sprint, nil
}

// Descriptor is the catalogue entry.
func (h UpdateSprint) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: UpdateSprintName, Permission: service.PermissionWriteItems,
		Option: module.Sprints,
		Summary: "Changes a sprint's name, goal, days or unit; a field left out keeps what stands. A running " +
			"sprint keeps its first day and unit (sprints.running_start_fixed); a closed one is history (sprints.closed).",
		SideEffects: "Writes the sprint and an audit entry.",
		TokenScope:  itemsWrite,
		Input: append(append([]usecase.Field{
			{Name: "sprint_id", Kind: usecase.KindID, Required: true, Description: "The sprint."},
		}, sprintFieldInputs(false)...),
			usecase.Field{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read; a stale one is a conflict."}),
		Audit:    usecase.AuditDeclaration{Action: SprintUpdatedAction},
		Activity: usecase.ActivityDeclaration{Exempt: "a sprint's own fields change no entry."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("sprint_id")
			if err != nil {
				return nil, err
			}
			cmd := UpdateSprintCommand{SprintID: id, Name: in.OptionalString("name"), Goal: in.OptionalString("goal"), Version: in.Int("expected_version")}
			for field, target := range map[string]**domain.Day{"start_on": &cmd.StartOn, "end_on": &cmd.EndOn} {
				if in.Present(field) {
					day, err := parseDay(in, field)
					if err != nil {
						return nil, err
					}
					*target = &day
				}
			}
			if in.Present("unit") {
				unit := domain.EstimateUnit(in.String("unit"))
				cmd.Unit = &unit
			}
			sprint, err := h.Execute(ctx, actor, cmd)
			if err != nil {
				return nil, err
			}
			return SprintOutput(sprint), nil
		}),
	}, sprintTarget)
}

// ListSprints reads a collection's sprints, the latest first (PLN-06).
type ListSprints struct{ Planner Planner }

// Execute lists them.
func (h ListSprints) Execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, state domain.SprintState) ([]domain.Sprint, error) {
	out, _, err := h.execute(ctx, actor, collectionID, state)
	return out, err
}

// sprintTemplates are the templates that work in sprints: a collection that or whose hub took one
// runs sprints before its first is planned (user-experience.md §2.4, "Scrum on the sprint board").
var sprintTemplates = []string{"scrum_team"}

// execute lists the sprints and says whether the collection runs sprints at all.
func (h ListSprints) execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, state domain.SprintState) ([]domain.Sprint, bool, error) {
	if state != "" && state != domain.SprintPlanned && state != domain.SprintActive && state != domain.SprintClosed {
		return nil, false, invalid("/state", "sprints.state_unknown")
	}
	container, err := h.Planner.collection(ctx, actor, collectionID, service.PermissionRead, SprintReadAction, itemsRead)
	if err != nil {
		return nil, false, err
	}
	var out []domain.Sprint
	runs := false
	err = h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if out, err = h.Planner.Sprints.List(ctx, collectionID, state, maxSprintsListed); err != nil {
			return err
		}
		if runs = len(out) > 0; runs {
			return nil
		}
		if state != "" {
			ever, err := h.Planner.Sprints.List(ctx, collectionID, "", 1)
			if err != nil {
				return err
			}
			if runs = len(ever) > 0; runs {
				return nil
			}
		}
		if h.Planner.Templates == nil {
			return nil
		}
		for _, place := range []shared.ID{collectionID, container.ParentID} {
			if place.IsZero() {
				continue
			}
			keys, err := h.Planner.Templates.TemplatesTaken(ctx, place)
			if err != nil {
				return err
			}
			if slices.ContainsFunc(keys, func(key string) bool { return slices.Contains(sprintTemplates, key) }) {
				runs = true
				return nil
			}
		}
		return nil
	})
	return out, runs, err
}

// Descriptor is the catalogue entry.
func (h ListSprints) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListSprintsName, Permission: service.PermissionRead,
		Option:      module.Sprints,
		Summary:     "Lists a collection's sprints, the latest first, at most 200: their days, state, goal, commitment and result.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead, ReadOnly: true,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection."},
			{Name: "state", Kind: usecase.KindString, Enum: []string{"PLANNED", "ACTIVE", "CLOSED"}, Description: "Only sprints in this state; every state without."},
		},
		Audit: usecase.AuditDeclaration{Action: SprintReadAction},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collection, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			sprints, runs, err := h.execute(ctx, actor, collection, domain.SprintState(in.String("state")))
			if err != nil {
				return nil, err
			}
			data := make([]usecase.Output, 0, len(sprints))
			for _, s := range sprints {
				data = append(data, SprintOutput(s))
			}
			return usecase.Output{"data": data, "runs_sprints": runs}, nil
		}),
	}, sprintTarget)
}

// SprintView is a sprint with the entries its reader may see and its burndown.
type SprintView struct {
	Sprint    domain.Sprint
	Entries   []SprintViewEntry
	Burndown  []domain.BurndownPoint
	Estimates map[shared.ID]domain.Estimate
}

// SprintViewEntry is one visible membership with its entry's title, and whether it is open in a
// status a workflow of the workspace counts as begun.
type SprintViewEntry struct {
	domain.SprintEntry
	Title   string
	Started bool
}

// visibleMembers answers the members a reader may see, with their titles.
func (p Planner) visibleMembers(ctx context.Context, actor appshared.ActorContext, members []planrepo.SprintMember) ([]SprintViewEntry, error) {
	ids := make([]shared.ID, 0, len(members))
	for _, m := range members {
		ids = append(ids, m.EntryID)
	}
	titles := map[shared.ID]string{}
	statuses := map[shared.ID]string{}
	var rows []work.Workflow
	if len(ids) > 0 {
		if err := p.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			summaries, err := p.References.Entries(ctx, ids)
			if err != nil {
				return err
			}
			for _, s := range summaries {
				titles[s.ID] = s.Title
				statuses[s.ID] = s.Status
			}
			if p.Workflows != nil {
				rows, err = p.Workflows.List(ctx)
			}
			return err
		}); err != nil {
			return nil, err
		}
	}
	paths := make([][]identity.Scope, 0, len(members))
	for _, m := range members {
		paths = append(paths, entryPath(m.HubID, m.CollectionID, m.EntryID))
	}
	visible, err := p.permitted(ctx, actor, paths)
	if err != nil {
		return nil, err
	}
	begun := work.NewWorkflows(rows).Started()
	out := make([]SprintViewEntry, 0, len(members))
	for i, m := range members {
		if visible[i] {
			status := statuses[m.EntryID]
			started := !m.Done && status != "" && slices.Contains(begun, status)
			out = append(out, SprintViewEntry{SprintEntry: m.SprintEntry, Title: titles[m.EntryID], Started: started})
		}
	}
	return out, nil
}

// ReadSprint reads a sprint with the entries its reader may see, their estimates and outcomes,
// and its burndown day by day (PLN-06, PLN-07). An entry the reader may not see is left out of
// the list and the burndown; the commitment and result are the sprint's own record.
type ReadSprint struct{ Planner Planner }

// Execute reads the sprint.
func (h ReadSprint) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, calendarKey, zoneName string) (SprintView, error) {
	sprint, err := h.Planner.sprint(ctx, actor, id, service.PermissionRead, SprintReadAction, itemsRead)
	if err != nil {
		return SprintView{}, err
	}
	days, zone, err := h.Planner.calendar(ctx, actor, calendarKey, zoneName)
	if err != nil {
		return SprintView{}, err
	}
	var members []planrepo.SprintMember
	if err := h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		members, err = h.Planner.Sprints.Entries(ctx, sprint.ID, domain.MaxSprintEntries)
		return err
	}); err != nil {
		return SprintView{}, err
	}
	entries, err := h.Planner.visibleMembers(ctx, actor, members)
	if err != nil {
		return SprintView{}, err
	}
	ids := make([]shared.ID, 0, len(entries))
	plain := make([]domain.SprintEntry, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.EntryID)
		plain = append(plain, e.SprintEntry)
	}
	var estimates map[shared.ID]domain.Estimate
	if err := h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		estimates, err = h.Planner.Sprints.Estimates(ctx, ids)
		return err
	}); err != nil {
		return SprintView{}, err
	}
	today := domain.DayOf(h.Planner.Clock.Now(), zone)
	return SprintView{
		Sprint: sprint, Entries: entries, Estimates: estimates,
		Burndown: domain.Burndown(sprint, plain, estimates, days, zone, today),
	}, nil
}

// Output is the shape every door returns (schema SprintDetail).
func (v SprintView) Output() usecase.Output {
	entries := make([]usecase.Output, 0, len(v.Entries))
	for _, e := range v.Entries {
		var outcome any
		if e.Outcome != "" {
			outcome = string(e.Outcome)
		}
		estimate, ok := v.Estimates[e.EntryID]
		entries = append(entries, usecase.Output{
			"item_id": e.EntryID.String(), "title": e.Title, "added_at": e.AddedAt.UTC(), "removed_at": timeOrNil(e.RemovedAt),
			"committed": e.Committed, "outcome": outcome, "done": e.Done, "started": e.Started, "completed_at": timeOrNil(e.CompletedAt),
			"estimate": EstimateOutput(estimate, ok),
		})
	}
	burndown := make([]usecase.Output, 0, len(v.Burndown))
	for _, p := range v.Burndown {
		burndown = append(burndown, usecase.Output{"day": p.Day.String(), "remaining": p.Remaining, "scope": p.Scope, "ideal": p.Ideal})
	}
	return usecase.Output{"sprint": SprintOutput(v.Sprint), "entries": entries, "burndown": burndown}
}

// Descriptor is the catalogue entry.
func (h ReadSprint) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ReadSprintName, Permission: service.PermissionRead,
		Option: module.Sprints,
		Summary: "Reads a sprint with every entry in it or once in it the caller may see - when it joined and " +
			"left, whether it was committed, its estimate, whether it is done and what became of it at the " +
			"close - and the burndown: each day's work left, the scope and the ideal line over working days.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead, ReadOnly: true,
		Input: []usecase.Field{
			{Name: "sprint_id", Kind: usecase.KindID, Required: true, Description: "The sprint."},
			{Name: "calendar", Kind: usecase.KindString, Description: "A business calendar's key whose working days the ideal line counts; Monday to Friday without."},
			{Name: "zone", Kind: usecase.KindString, Description: "The IANA time zone the days are local to when no calendar names one; UTC without."},
		},
		Audit: usecase.AuditDeclaration{Action: SprintReadAction},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("sprint_id")
			if err != nil {
				return nil, err
			}
			view, err := h.Execute(ctx, actor, id, in.String("calendar"), in.String("zone"))
			if err != nil {
				return nil, err
			}
			return view.Output(), nil
		}),
	}, sprintTarget)
}

// ListMyRunningSprints reads the running sprints anywhere in the workspace that hold an entry
// assigned to the reader, the soonest to end first (UC-WRK-34 check 8). A sprint is judged on one
// of the reader's entries in it, so a collection the reader no longer reads stays out.
type ListMyRunningSprints struct{ Planner Planner }

// Execute lists them.
func (h ListMyRunningSprints) Execute(ctx context.Context, actor appshared.ActorContext) ([]planrepo.MySprint, error) {
	var mine []planrepo.MySprint
	if err := h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		mine, err = h.Planner.Sprints.Mine(ctx, actor.AccountID, maxMySprints)
		return err
	}); err != nil {
		return nil, err
	}
	paths := make([][]identity.Scope, 0, len(mine))
	for _, m := range mine {
		paths = append(paths, entryPath(m.HubID, m.Sprint.CollectionID, m.EntryID))
	}
	visible, err := h.Planner.permitted(ctx, actor, paths)
	if err != nil {
		return nil, err
	}
	out := make([]planrepo.MySprint, 0, len(mine))
	inUse := map[shared.ID]bool{}
	for i, m := range mine {
		if !visible[i] {
			continue
		}
		on, asked := inUse[m.Sprint.CollectionID]
		if !asked {
			if on, err = h.Planner.sprintsAt(ctx, actor, m.HubID, m.Sprint.CollectionID); err != nil {
				return nil, err
			}
			inUse[m.Sprint.CollectionID] = on
		}
		if on {
			out = append(out, m)
		}
	}
	return out, nil
}

// sprintsAt answers whether Sprints is in use at a sprint's collection: an operation judged at
// the workspace still leaves out what a hub that leaves Sprints out holds. A refusal is no
// failure; without the port nothing is in use.
func (p Planner) sprintsAt(ctx context.Context, actor appshared.ActorContext, hub, collection shared.ID) (bool, error) {
	if p.Options == nil {
		return false, nil
	}
	err := p.Options.RequireOption(ctx, actor, hub, collection, module.Sprints)
	if errors.Is(err, shared.ErrForbidden) {
		return false, nil
	}
	return err == nil, err
}

// Descriptor is the catalogue entry.
func (h ListMyRunningSprints) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name:              ListMyRunningSprintsName,
		Option:            module.Sprints,
		JudgedAtWorkspace: "a person's own running sprints, across hubs.",
		Summary: "Lists the running sprints anywhere in the workspace that hold an entry assigned to the caller, the " +
			"soonest to end first, at most 20, each with its hub and how many of the caller's entries it holds.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead, ReadOnly: true,
		Audit: usecase.AuditDeclaration{Action: SprintReadAction},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, _ usecase.Input) (usecase.Output, error) {
			mine, err := h.Execute(ctx, actor)
			if err != nil {
				return nil, err
			}
			data := make([]usecase.Output, 0, len(mine))
			for _, m := range mine {
				data = append(data, usecase.Output{"sprint": SprintOutput(m.Sprint), "hub_id": m.HubID.String(), "my_entries": m.Entries})
			}
			return usecase.Output{"data": data}, nil
		}),
	}, sprintTarget)
}

// DeleteSprint puts a planned sprint in the trash; its entries return to the backlog untouched
// (PLN-06). A running or closed sprint is the team's record and stays.
type DeleteSprint struct{ Planner Planner }

// Execute trashes it.
func (h DeleteSprint) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID) error {
	sprint, err := h.Planner.sprint(ctx, actor, id, service.PermissionWriteItems, SprintDeletedAction, itemsWrite)
	if err != nil {
		return err
	}
	if sprint.State != domain.SprintPlanned {
		return shared.ErrConflict.WithDetail("sprints.not_planned")
	}
	now := h.Planner.Clock.Now()
	return h.Planner.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		locked, err := h.Planner.Sprints.Lock(ctx, sprint.ID)
		if err != nil {
			return err
		}
		if locked.State != domain.SprintPlanned {
			return shared.ErrConflict.WithDetail("sprints.not_planned")
		}
		open, _, err := h.Planner.openMembers(ctx, sprint.ID)
		if err != nil {
			return err
		}
		if err := h.Planner.Sprints.Trash(ctx, sprint.ID, actor.AccountID, actor.Kind, now); err != nil {
			return err
		}
		if err := h.Planner.membershipsChanged(ctx, actor, sprint.CollectionID, "", false, entryIDs(open)); err != nil {
			return err
		}
		if err := h.Planner.changed(ctx, actor, SprintEntity, sprint.ID, sprint.CollectionID, nil); err != nil {
			return err
		}
		return h.Planner.record(ctx, actor, SprintDeletedAction, sprintTarget, sprint.ID, now,
			audit.Change{Field: "collection_id", Classification: audit.Open, From: sprint.CollectionID.String()})
	})
}

// Descriptor is the catalogue entry.
func (h DeleteSprint) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: DeleteSprintName, Permission: service.PermissionWriteItems,
		Option: module.Sprints,
		Summary: "Puts a planned sprint in the trash; its entries go back to the backlog unchanged. A running " +
			"or closed sprint is the team's record and is not deleted (sprints.not_planned).",
		SideEffects: "Trashes the sprint, ends its memberships and writes an audit entry.",
		TokenScope:  itemsWrite,
		Input: []usecase.Field{
			{Name: "sprint_id", Kind: usecase.KindID, Required: true, Description: "The sprint."},
		},
		Audit:    usecase.AuditDeclaration{Action: SprintDeletedAction},
		Activity: usecase.ActivityDeclaration{Exempt: "deleting a planned sprint changes no entry."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("sprint_id")
			if err != nil {
				return nil, err
			}
			return usecase.Output{}, h.Execute(ctx, actor, id)
		}),
	}, sprintTarget)
}

// RestoreSprint brings a trashed sprint back, planned and without the entries it held: they went
// back to the backlog when it went.
type RestoreSprint struct{ Planner Planner }

// Execute restores it.
func (h RestoreSprint) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID) (domain.Sprint, error) {
	if id.IsZero() {
		return domain.Sprint{}, invalid("/sprint_id", "sprints.id_required")
	}
	var sprint domain.Sprint
	if err := h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := h.Planner.Sprints.Trashed(ctx, id)
		sprint = found
		return err
	}); err != nil {
		return domain.Sprint{}, err
	}
	if _, err := h.Planner.plan(ctx, actor, sprint.CollectionID, service.PermissionWriteItems, SprintRestoredAction, itemsWrite); err != nil {
		return domain.Sprint{}, err
	}
	now := h.Planner.Clock.Now()
	sprint.Version++
	err := h.Planner.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.Planner.Sprints.Restore(ctx, sprint.ID, now); err != nil {
			return err
		}
		if err := h.Planner.changed(ctx, actor, SprintEntity, sprint.ID, sprint.CollectionID, SprintOutput(sprint)); err != nil {
			return err
		}
		return h.Planner.record(ctx, actor, SprintRestoredAction, sprintTarget, sprint.ID, now,
			audit.Change{Field: "collection_id", Classification: audit.Open, To: sprint.CollectionID.String()})
	})
	if err != nil {
		return domain.Sprint{}, err
	}
	return sprint, nil
}

// Descriptor is the catalogue entry.
func (h RestoreSprint) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: RestoreSprintName, Permission: service.PermissionWriteItems,
		Option: module.Sprints, InTrash: true,
		Summary: "Brings a sprint back from the trash, planned and without entries: the entries it held " +
			"went back to the backlog when it went.",
		SideEffects: "Restores the sprint and writes an audit entry.",
		TokenScope:  itemsWrite,
		Input: []usecase.Field{
			{Name: "sprint_id", Kind: usecase.KindID, Required: true, Description: "The sprint."},
		},
		Audit:    usecase.AuditDeclaration{Action: SprintRestoredAction},
		Activity: usecase.ActivityDeclaration{Exempt: "restoring a sprint changes no entry."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("sprint_id")
			if err != nil {
				return nil, err
			}
			sprint, err := h.Execute(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			return SprintOutput(sprint), nil
		}),
	}, sprintTarget)
}

// AddSprintEntries puts entries of the sprint's collection into it (PLN-06). An entry is in one
// open sprint at a time; one joining a running sprint is not part of its commitment.
type AddSprintEntries struct{ Planner Planner }

// Execute adds them, all or none.
func (h AddSprintEntries) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, items []shared.ID) (domain.Sprint, error) {
	sprint, err := h.Planner.sprint(ctx, actor, id, service.PermissionWriteItems, SprintEntriesAddedAction, itemsWrite)
	if err != nil {
		return domain.Sprint{}, err
	}
	if !sprint.Open() {
		return domain.Sprint{}, shared.ErrConflict.WithDetail("sprints.closed")
	}
	if err := checkBatch(items); err != nil {
		return domain.Sprint{}, err
	}
	if err := h.Planner.entriesOf(ctx, actor, sprint.CollectionID, items); err != nil {
		return domain.Sprint{}, err
	}
	now := h.Planner.Clock.Now()
	err = h.Planner.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		locked, err := h.Planner.lockOpen(ctx, sprint.ID)
		if err != nil {
			return err
		}
		sprint = locked
		open, err := h.Planner.Sprints.OpenMemberships(ctx, items)
		if err != nil {
			return err
		}
		already := map[shared.ID]bool{}
		for _, m := range open {
			if m.SprintID != sprint.ID {
				return shared.ErrConflict.WithDetail("sprints.entry_in_another_sprint").
					WithParams(map[string]string{"item_id": m.EntryID.String()})
			}
			already[m.EntryID] = true
		}
		added := make([]shared.ID, 0, len(items))
		for _, item := range items {
			if !already[item] {
				already[item] = true
				added = append(added, item)
			}
		}
		// Its start and close read at most MaxSprintEntries rows; one more would be left out of
		// both. A row that left and joins again is counted twice here, never too few.
		held, err := h.Planner.Sprints.Count(ctx, sprint.ID)
		if err != nil {
			return err
		}
		if held+len(added) > domain.MaxSprintEntries {
			return shared.ErrValidation.WithDetail("sprints.full").
				WithParams(map[string]string{"maximum": strconv.Itoa(domain.MaxSprintEntries)})
		}
		for _, item := range added {
			if err := h.Planner.Sprints.Add(ctx, sprint.ID, item, now, false); err != nil {
				return err
			}
		}
		if err := h.Planner.membershipsChanged(ctx, actor, sprint.CollectionID, sprint.ID, false, added); err != nil {
			return err
		}
		return h.Planner.record(ctx, actor, SprintEntriesAddedAction, sprintTarget, sprint.ID, now,
			audit.Change{Field: "entries", Classification: audit.Open, To: strconv.Itoa(len(added))})
	})
	return sprint, err
}

// lockOpen reads a sprint again under its row lock inside the caller's transaction, as every
// change of a sprint does: a start, close or delete made since the first read is seen, not undone,
// and a sprint closed meanwhile takes no entry in or out.
func (p Planner) lockOpen(ctx context.Context, id shared.ID) (domain.Sprint, error) {
	sprint, err := p.Sprints.Lock(ctx, id)
	if err != nil {
		return domain.Sprint{}, err
	}
	if !sprint.Open() {
		return domain.Sprint{}, shared.ErrConflict.WithDetail("sprints.closed")
	}
	return sprint, nil
}

// checkBatch bounds the entries one call names.
func checkBatch(items []shared.ID) error {
	if len(items) == 0 {
		return invalid("/item_ids", "sprints.entries_required")
	}
	if len(items) > work.MaxBulkOperations {
		return shared.ErrValidation.WithDetail("sprints.too_many_entries").
			WithParams(map[string]string{"maximum": strconv.Itoa(work.MaxBulkOperations)})
	}
	return nil
}

// entriesOf checks that every entry named lives in the collection and that the actor may change
// it; one out of reach answers as not found (T-04).
func (p Planner) entriesOf(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, items []shared.ID) error {
	var summaries []workrepo.EntrySummary
	if err := p.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		summaries, err = p.References.Entries(ctx, items)
		return err
	}); err != nil {
		return err
	}
	found := make(map[shared.ID]workrepo.EntrySummary, len(summaries))
	for _, s := range summaries {
		found[s.ID] = s
	}
	paths := make([][]identity.Scope, 0, len(items))
	for _, item := range items {
		s := found[item]
		paths = append(paths, entryPath(s.HubID, s.CollectionID, item))
	}
	visible, err := p.permitted(ctx, actor, paths)
	if err != nil {
		return err
	}
	for i, item := range items {
		s, ok := found[item]
		if !ok || !visible[i] {
			return appshared.ItemNotFound(item)
		}
		if s.CollectionID != collectionID {
			return invalid("/item_ids", "sprints.entry_elsewhere")
		}
	}
	return nil
}

// Descriptor is the catalogue entry.
func (h AddSprintEntries) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: AddSprintEntriesName, Permission: service.PermissionWriteItems,
		Option: module.Sprints,
		Summary: "Puts entries of the sprint's collection into a planned or running sprint, all or none, at most " +
			"500; a sprint holds at most 1000 (sprints.full). An entry is in one open sprint at a time (sprints.entry_in_another_sprint); one joining a " +
			"running sprint widens its scope, not its commitment.",
		SideEffects: "Writes the memberships and an audit entry.",
		TokenScope:  itemsWrite,
		Input: []usecase.Field{
			{Name: "sprint_id", Kind: usecase.KindID, Required: true, Description: "The sprint."},
			{Name: "item_ids", Kind: usecase.KindIDList, Required: true, Description: "The entries, of the sprint's collection."},
		},
		Audit:    usecase.AuditDeclaration{Action: SprintEntriesAddedAction},
		Activity: usecase.ActivityDeclaration{Exempt: "a membership is the sprint's; the entry itself does not change."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("sprint_id")
			if err != nil {
				return nil, err
			}
			items, err := in.IDList("item_ids")
			if err != nil {
				return nil, err
			}
			sprint, err := h.Execute(ctx, actor, id, items)
			if err != nil {
				return nil, err
			}
			return SprintOutput(sprint), nil
		}),
	}, sprintTarget)
}

// RemoveSprintEntries takes entries out of a planned or running sprint, back to the backlog
// (PLN-06). The sprint remembers when they left; its burndown counts them until then.
type RemoveSprintEntries struct{ Planner Planner }

// Execute removes them.
func (h RemoveSprintEntries) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, items []shared.ID) (domain.Sprint, error) {
	sprint, err := h.Planner.sprint(ctx, actor, id, service.PermissionWriteItems, SprintEntriesRemovedAction, itemsWrite)
	if err != nil {
		return domain.Sprint{}, err
	}
	if !sprint.Open() {
		return domain.Sprint{}, shared.ErrConflict.WithDetail("sprints.closed")
	}
	if err := checkBatch(items); err != nil {
		return domain.Sprint{}, err
	}
	now := h.Planner.Clock.Now()
	err = h.Planner.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if _, err := h.Planner.lockOpen(ctx, sprint.ID); err != nil {
			return err
		}
		removed := make([]shared.ID, 0, len(items))
		for _, item := range items {
			ok, err := h.Planner.Sprints.Remove(ctx, sprint.ID, item, now)
			if err != nil {
				return err
			}
			if ok {
				removed = append(removed, item)
			}
		}
		if err := h.Planner.membershipsChanged(ctx, actor, sprint.CollectionID, "", false, removed); err != nil {
			return err
		}
		return h.Planner.record(ctx, actor, SprintEntriesRemovedAction, sprintTarget, sprint.ID, now,
			audit.Change{Field: "entries", Classification: audit.Open, To: strconv.Itoa(len(removed))})
	})
	return sprint, err
}

// Descriptor is the catalogue entry.
func (h RemoveSprintEntries) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: RemoveSprintEntriesName, Permission: service.PermissionWriteItems,
		Option: module.Sprints,
		Summary: "Takes entries out of a planned or running sprint and back to the backlog, at most 500; an entry " +
			"not in it is passed over. The sprint keeps when each left.",
		SideEffects: "Writes the memberships and an audit entry.",
		TokenScope:  itemsWrite,
		Input: []usecase.Field{
			{Name: "sprint_id", Kind: usecase.KindID, Required: true, Description: "The sprint."},
			{Name: "item_ids", Kind: usecase.KindIDList, Required: true, Description: "The entries."},
		},
		Audit:    usecase.AuditDeclaration{Action: SprintEntriesRemovedAction},
		Activity: usecase.ActivityDeclaration{Exempt: "a membership is the sprint's; the entry itself does not change."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("sprint_id")
			if err != nil {
				return nil, err
			}
			items, err := in.IDList("item_ids")
			if err != nil {
				return nil, err
			}
			sprint, err := h.Execute(ctx, actor, id, items)
			if err != nil {
				return nil, err
			}
			return SprintOutput(sprint), nil
		}),
	}, sprintTarget)
}

// openMembers reads a sprint's open memberships with their estimates.
func (p Planner) openMembers(ctx context.Context, sprintID shared.ID) ([]domain.SprintEntry, map[shared.ID]domain.Estimate, error) {
	members, err := p.Sprints.Entries(ctx, sprintID, domain.MaxSprintEntries)
	if err != nil {
		return nil, nil, err
	}
	open := make([]domain.SprintEntry, 0, len(members))
	ids := make([]shared.ID, 0, len(members))
	for _, m := range members {
		if m.RemovedAt == nil && m.Outcome == "" {
			open = append(open, m.SprintEntry)
			ids = append(ids, m.EntryID)
		}
	}
	estimates, err := p.Sprints.Estimates(ctx, ids)
	return open, estimates, err
}

// StartSprint runs a planned sprint and records the commitment: its entries and their estimate
// sum now (PLN-06). One sprint runs per collection at a time.
type StartSprint struct{ Planner Planner }

// Execute starts it.
func (h StartSprint) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID) (domain.Sprint, error) {
	sprint, err := h.Planner.sprint(ctx, actor, id, service.PermissionWriteItems, SprintStartedAction, itemsWrite)
	if err != nil {
		return domain.Sprint{}, err
	}
	now := h.Planner.Clock.Now()
	err = h.Planner.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		locked, err := h.Planner.Sprints.Lock(ctx, sprint.ID)
		if err != nil {
			return err
		}
		sprint = locked
		entries, estimates, err := h.Planner.openMembers(ctx, sprint.ID)
		if err != nil {
			return err
		}
		version := sprint.Version
		if err := sprint.Start(entries, estimates, now); err != nil {
			return err
		}
		if err := h.Planner.Sprints.Update(ctx, sprint, version); err != nil {
			return err
		}
		if err := h.Planner.Sprints.Commit(ctx, sprint.ID); err != nil {
			return err
		}
		sprint.Version = version + 1
		if err := h.Planner.sprintChanged(ctx, actor, sprint); err != nil {
			return err
		}
		if err := h.Planner.membershipsChanged(ctx, actor, sprint.CollectionID, sprint.ID, true, entryIDs(entries)); err != nil {
			return err
		}
		return h.Planner.record(ctx, actor, SprintStartedAction, sprintTarget, sprint.ID, now,
			audit.Change{Field: "committed_count", Classification: audit.Open, To: strconv.Itoa(sprint.CommittedCount)},
			audit.Change{Field: "committed_value", Classification: audit.Open, To: strconv.FormatFloat(sprint.CommittedValue, 'f', -1, 64)})
	})
	if err != nil {
		return domain.Sprint{}, err
	}
	return sprint, nil
}

// Descriptor is the catalogue entry.
func (h StartSprint) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: StartSprintName, Permission: service.PermissionWriteItems,
		Option: module.Sprints,
		Summary: "Starts a planned sprint and records the commitment - how many entries it holds and their " +
			"estimate sum in its unit. One sprint runs per collection at a time (sprints.another_running).",
		SideEffects: "Writes the sprint, marks its entries committed and writes an audit entry.",
		TokenScope:  itemsWrite,
		Input: []usecase.Field{
			{Name: "sprint_id", Kind: usecase.KindID, Required: true, Description: "The sprint."},
		},
		Audit:    usecase.AuditDeclaration{Action: SprintStartedAction},
		Activity: usecase.ActivityDeclaration{Exempt: "starting a sprint changes no entry."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("sprint_id")
			if err != nil {
				return nil, err
			}
			sprint, err := h.Execute(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			return SprintOutput(sprint), nil
		}),
	}, sprintTarget)
}

// CloseSprint ends a running sprint: what is done is its result; every unfinished entry moves into
// the planned sprint named, or back to the backlog without one (PLN-06).
type CloseSprint struct{ Planner Planner }

// CloseSprintResult is the closed sprint and where its unfinished entries went.
type CloseSprintResult struct {
	Sprint   domain.Sprint
	Carried  []shared.ID
	Returned []shared.ID
	CarryTo  shared.ID
}

// Execute closes it.
func (h CloseSprint) Execute(ctx context.Context, actor appshared.ActorContext, id, carryTo shared.ID) (CloseSprintResult, error) {
	sprint, err := h.Planner.sprint(ctx, actor, id, service.PermissionWriteItems, SprintClosedAction, itemsWrite)
	if err != nil {
		return CloseSprintResult{}, err
	}
	if !carryTo.IsZero() {
		if carryTo == sprint.ID {
			return CloseSprintResult{}, invalid("/carry_to_sprint_id", "sprints.carry_to_itself")
		}
		var next domain.Sprint
		if err := h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			found, err := h.Planner.Sprints.Find(ctx, carryTo)
			next = found
			return err
		}); err != nil {
			return CloseSprintResult{}, err
		}
		if next.CollectionID != sprint.CollectionID || next.State != domain.SprintPlanned {
			return CloseSprintResult{}, invalid("/carry_to_sprint_id", "sprints.carry_to_not_planned")
		}
	}
	now := h.Planner.Clock.Now()
	result := CloseSprintResult{CarryTo: carryTo}
	err = h.Planner.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		locked, err := h.Planner.Sprints.Lock(ctx, sprint.ID)
		if err != nil {
			return err
		}
		sprint = locked
		if !carryTo.IsZero() {
			next, err := h.Planner.Sprints.Lock(ctx, carryTo)
			if err != nil {
				return err
			}
			if next.State != domain.SprintPlanned {
				return invalid("/carry_to_sprint_id", "sprints.carry_to_not_planned")
			}
		}
		entries, estimates, err := h.Planner.openMembers(ctx, sprint.ID)
		if err != nil {
			return err
		}
		version := sprint.Version
		outcomes, err := sprint.Close(entries, estimates, !carryTo.IsZero(), now)
		if err != nil {
			return err
		}
		if err := h.carryFits(ctx, carryTo, outcomes); err != nil {
			return err
		}
		if err := h.Planner.Sprints.Update(ctx, sprint, version); err != nil {
			return err
		}
		sprint.Version = version + 1
		var done, carried, returned []shared.ID
		for _, e := range entries {
			switch outcomes[e.EntryID] {
			case domain.OutcomeDone:
				done = append(done, e.EntryID)
			case domain.OutcomeCarried:
				carried = append(carried, e.EntryID)
			default:
				returned = append(returned, e.EntryID)
			}
		}
		for outcome, ids := range map[domain.SprintOutcome][]shared.ID{
			domain.OutcomeDone: done, domain.OutcomeCarried: carried, domain.OutcomeReturned: returned,
		} {
			if err := h.Planner.Sprints.SetOutcomes(ctx, sprint.ID, outcome, ids); err != nil {
				return err
			}
		}
		if err := h.Planner.Sprints.ReturnOpen(ctx, sprint.ID); err != nil {
			return err
		}
		for _, item := range carried {
			if err := h.Planner.Sprints.Add(ctx, carryTo, item, now, false); err != nil {
				return err
			}
		}
		if err := h.Planner.sprintChanged(ctx, actor, sprint); err != nil {
			return err
		}
		if err := h.Planner.membershipsChanged(ctx, actor, sprint.CollectionID, carryTo, false, carried); err != nil {
			return err
		}
		if err := h.Planner.membershipsChanged(ctx, actor, sprint.CollectionID, "", false, append(done, returned...)); err != nil {
			return err
		}
		result.Carried, result.Returned = carried, returned
		return h.Planner.record(ctx, actor, SprintClosedAction, sprintTarget, sprint.ID, now,
			audit.Change{Field: "completed_count", Classification: audit.Open, To: strconv.Itoa(sprint.CompletedCount)},
			audit.Change{Field: "completed_value", Classification: audit.Open, To: strconv.FormatFloat(sprint.CompletedValue, 'f', -1, 64)},
			audit.Change{Field: "carried", Classification: audit.Open, To: strconv.Itoa(len(carried))},
			audit.Change{Field: "returned", Classification: audit.Open, To: strconv.Itoa(len(returned))})
	})
	if err != nil {
		return CloseSprintResult{}, err
	}
	result.Sprint = sprint
	return result, nil
}

// carryFits refuses carrying more unfinished entries into a sprint than it can hold.
func (h CloseSprint) carryFits(ctx context.Context, carryTo shared.ID, outcomes map[shared.ID]domain.SprintOutcome) error {
	carried := 0
	for _, outcome := range outcomes {
		if outcome == domain.OutcomeCarried {
			carried++
		}
	}
	if carried == 0 {
		return nil
	}
	held, err := h.Planner.Sprints.Count(ctx, carryTo)
	if err != nil {
		return err
	}
	if held+carried > domain.MaxSprintEntries {
		return shared.ErrValidation.WithDetail("sprints.full").
			WithParams(map[string]string{"maximum": strconv.Itoa(domain.MaxSprintEntries)}).
			WithFields(shared.FieldError{Path: "/carry_to_sprint_id", Code: "sprints.full"})
	}
	return nil
}

func entryIDs(entries []domain.SprintEntry) []shared.ID {
	ids := make([]shared.ID, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.EntryID)
	}
	return ids
}

func idStrings(ids []shared.ID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

// Descriptor is the catalogue entry.
func (h CloseSprint) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: CloseSprintName, Permission: service.PermissionWriteItems,
		Option: module.Sprints,
		Summary: "Closes a running sprint and records its result - the entries done and their estimate sum. " +
			"Every unfinished entry moves into the planned sprint of the same collection named, or back to " +
			"the backlog without one. A closed sprint is history.",
		SideEffects: "Writes the sprint, each entry's outcome, the carried entries' new memberships and an audit entry.",
		TokenScope:  itemsWrite,
		Input: []usecase.Field{
			{Name: "sprint_id", Kind: usecase.KindID, Required: true, Description: "The sprint."},
			{Name: "carry_to_sprint_id", Kind: usecase.KindID, Description: "A planned sprint of the same collection the unfinished entries move into; the backlog without."},
		},
		Audit:    usecase.AuditDeclaration{Action: SprintClosedAction},
		Activity: usecase.ActivityDeclaration{Exempt: "closing a sprint changes no entry; the memberships are the sprints'."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("sprint_id")
			if err != nil {
				return nil, err
			}
			var carryTo shared.ID
			if in.Present("carry_to_sprint_id") {
				if carryTo, err = in.ID("carry_to_sprint_id"); err != nil {
					return nil, err
				}
			}
			result, err := h.Execute(ctx, actor, id, carryTo)
			if err != nil {
				return nil, err
			}
			var to any
			if !result.CarryTo.IsZero() {
				to = result.CarryTo.String()
			}
			return usecase.Output{
				"sprint": SprintOutput(result.Sprint), "carried": idStrings(result.Carried),
				"returned": idStrings(result.Returned), "carried_to": to,
			}, nil
		}),
	}, sprintTarget)
}

// BacklogEntry is an open entry of a collection that no open sprint holds, with its estimate.
type BacklogEntry struct {
	ID       shared.ID
	Title    string
	Estimate domain.Estimate
	Has      bool
	// Group is the parent the entry is grouped under on the board's level, UNAVAILABLE for one the
	// reader cannot read, empty for none or a backlog without a board level.
	Group string
}

// ReadSprintBacklog reads a collection's backlog for planning a sprint: its open entries the
// reader may see that no open sprint holds and no entry of the collection is the parent of, in the
// collection's order, with their estimates (PLN-06, PLN-07).
type ReadSprintBacklog struct{ Planner Planner }

// Execute reads the backlog.
func (h ReadSprintBacklog) Execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID) ([]BacklogEntry, error) {
	if _, err := h.Planner.collection(ctx, actor, collectionID, service.PermissionRead, SprintReadAction, itemsRead); err != nil {
		return nil, err
	}
	var entries []planrepo.PlanEntry
	if err := h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		entries, err = h.Planner.Plans.Entries(ctx, collectionID, domain.MaxEntries)
		return err
	}); err != nil {
		return nil, err
	}
	paths := make([][]identity.Scope, 0, len(entries))
	for _, e := range entries {
		paths = append(paths, entryPath(e.HubID, e.CollectionID, e.ID))
	}
	visible, err := h.Planner.permitted(ctx, actor, paths)
	if err != nil {
		return nil, err
	}
	level, onLevel := "", false
	if h.Planner.Boards != nil {
		if err := h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			level, err = h.Planner.Boards.Level(ctx, collectionID)
			return err
		}); err != nil {
			return nil, err
		}
		onLevel = true
	}
	// Without a board level a work package travels with its parent: the backlog offers the top
	// level of the collection.
	inCollection := make(map[shared.ID]bool, len(entries))
	readable := make(map[shared.ID]bool, len(entries))
	for i, e := range entries {
		inCollection[e.ID] = true
		readable[e.ID] = visible[i]
	}
	open := make([]planrepo.PlanEntry, 0, len(entries))
	for i, e := range entries {
		if !visible[i] || e.Done {
			continue
		}
		if onLevel && (e.Type != work.ItemTask || e.Level != level) || !onLevel && inCollection[e.ParentID] {
			continue
		}
		open = append(open, e)
	}
	groups := map[shared.ID]string{}
	if onLevel {
		open, groups = byParent(open, entries, readable)
	}
	ids := make([]shared.ID, 0, len(open))
	for _, e := range open {
		ids = append(ids, e.ID)
	}
	var (
		held      []planrepo.OpenMembership
		estimates map[shared.ID]domain.Estimate
	)
	if err := h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if held, err = h.Planner.Sprints.OpenMemberships(ctx, ids); err != nil {
			return err
		}
		estimates, err = h.Planner.Sprints.Estimates(ctx, ids)
		return err
	}); err != nil {
		return nil, err
	}
	inSprint := make(map[shared.ID]bool, len(held))
	for _, m := range held {
		inSprint[m.EntryID] = true
	}
	out := make([]BacklogEntry, 0, len(open))
	for _, e := range open {
		if inSprint[e.ID] {
			continue
		}
		if len(out) == maxBacklog {
			break
		}
		estimate, ok := estimates[e.ID]
		out = append(out, BacklogEntry{ID: e.ID, Title: e.Title, Estimate: estimate, Has: ok, Group: groups[e.ID]})
	}
	return out, nil
}

// groups answers the backlog's groups in its order, each parent's with its head and progress read
// in one batch; UNAVAILABLE has no head (application.md §2.5, §2.6).
func (h ReadSprintBacklog) groups(ctx context.Context, actor appshared.ActorContext, backlog []BacklogEntry) ([]usecase.Output, error) {
	var keys []string
	var parents []shared.ID
	for _, b := range backlog {
		if b.Group == "" || slices.Contains(keys, b.Group) {
			continue
		}
		keys = append(keys, b.Group)
		if b.Group != view.GroupUnavailable {
			parents = append(parents, shared.MustParseID(b.Group))
		}
	}
	heads := map[shared.ID]usecase.Output{}
	if h.Planner.Heads != nil && len(parents) > 0 {
		var err error
		if heads, err = h.Planner.Heads.Heads(ctx, actor, parents); err != nil {
			return nil, err
		}
	}
	groups := make([]usecase.Output, 0, len(keys))
	for _, key := range keys {
		group := usecase.Output{"key": key}
		if key != view.GroupUnavailable {
			if head, ok := heads[shared.MustParseID(key)]; ok {
				group["head"] = head
			}
		}
		groups = append(groups, group)
	}
	return groups, nil
}

// byParent orders the board level's entries by their parent, the parents in the collection's order
// and the entries in theirs; a parent the reader cannot read, or one outside the read, is the one
// UNAVAILABLE group, and the entries without a parent come last (application.md §2.6).
func byParent(open, entries []planrepo.PlanEntry, readable map[shared.ID]bool) ([]planrepo.PlanEntry, map[shared.ID]string) {
	rank := make(map[shared.ID]int, len(entries))
	for i, e := range entries {
		rank[e.ID] = i
	}
	groups := make(map[shared.ID]string, len(open))
	position := func(e planrepo.PlanEntry) int {
		switch {
		case e.ParentID.IsZero():
			return len(entries) + 1
		case !readable[e.ParentID]:
			return len(entries)
		}
		return rank[e.ParentID]
	}
	for _, e := range open {
		switch {
		case e.ParentID.IsZero():
		case readable[e.ParentID]:
			groups[e.ID] = e.ParentID.String()
		default:
			groups[e.ID] = view.GroupUnavailable
		}
	}
	sorted := slices.Clone(open)
	slices.SortStableFunc(sorted, func(a, b planrepo.PlanEntry) int { return position(a) - position(b) })
	return sorted, groups
}

// Descriptor is the catalogue entry.
func (h ReadSprintBacklog) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ReadSprintBacklogName, Permission: service.PermissionRead,
		Option: module.Sprints,
		Summary: "Reads a collection's backlog for planning a sprint: its open entries the caller may see that no " +
			"planned or running sprint holds, at most 500, each with its estimate - the board's level grouped by parent " +
			"(group: the parent, UNAVAILABLE, or null last; groups: each parent's head with its progress), else the top level " +
			"in the collection's order.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead, ReadOnly: true,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection."},
		},
		Audit: usecase.AuditDeclaration{Action: SprintReadAction},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collection, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			backlog, err := h.Execute(ctx, actor, collection)
			if err != nil {
				return nil, err
			}
			data := make([]usecase.Output, 0, len(backlog))
			for _, b := range backlog {
				var group any
				if b.Group != "" {
					group = b.Group
				}
				data = append(data, usecase.Output{"item_id": b.ID.String(), "title": b.Title, "estimate": EstimateOutput(b.Estimate, b.Has), "group": group})
			}
			groups, err := h.groups(ctx, actor, backlog)
			if err != nil {
				return nil, err
			}
			return usecase.Output{"data": data, "groups": groups}, nil
		}),
	}, sprintTarget)
}

// ReadVelocity reads how much a team got done in its latest closed sprints, and the average of
// the latest three (PLN-07).
type ReadVelocity struct{ Planner Planner }

// Execute reads the velocity.
func (h ReadVelocity) Execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID) (domain.Velocity, error) {
	if _, err := h.Planner.collection(ctx, actor, collectionID, service.PermissionRead, VelocityReadAction, itemsRead); err != nil {
		return domain.Velocity{}, err
	}
	var closed []domain.Sprint
	if err := h.Planner.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		closed, err = h.Planner.Sprints.List(ctx, collectionID, domain.SprintClosed, domain.MaxVelocitySprints)
		return err
	}); err != nil {
		return domain.Velocity{}, err
	}
	return domain.VelocityOf(closed), nil
}

// Descriptor is the catalogue entry.
func (h ReadVelocity) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ReadVelocityName, Permission: service.PermissionRead,
		Option: module.Sprints,
		Summary: "Reads a collection's velocity: its latest closed sprints, at most 20, newest first, each with " +
			"what it committed and completed, and the average completed of the latest three in the unit the " +
			"newest counted.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead, ReadOnly: true,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection."},
		},
		Audit: usecase.AuditDeclaration{Action: VelocityReadAction},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collection, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			v, err := h.Execute(ctx, actor, collection)
			if err != nil {
				return nil, err
			}
			sprints := make([]usecase.Output, 0, len(v.Sprints))
			for _, s := range v.Sprints {
				sprints = append(sprints, SprintOutput(s))
			}
			return usecase.Output{"unit": string(v.Unit), "average": v.Average, "sprints": sprints}, nil
		}),
	}, sprintTarget)
}
