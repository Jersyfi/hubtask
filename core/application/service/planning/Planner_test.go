// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package planning

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	planrepo "github.com/Jersyfi/hubtask/core/application/repository/planning"
	deskrepo "github.com/Jersyfi/hubtask/core/application/repository/servicedesk"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/servicedesk"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

var (
	tenantID   = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000001")
	accountID  = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000002")
	hubID      = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000010")
	collection = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000011")
	design     = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000101")
	build      = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000102")
	launch     = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000103")
	secret     = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000104")
	dependsOn  = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000201")
	duplicates = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000202")
	toSecret   = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000203")
	launchDep  = shared.MustParseID("01936f2a-7c1e-7000-8000-000000000204")
)

type inline struct{}

func (inline) Within(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

func (inline) WithinReadOnly(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

// gate allows everything but the entries it hides and the permission it refuses, and records what
// was asked.
type gate struct {
	hidden map[shared.ID]bool
	deny   bool
	refuse service.Permission
	asked  []access.Request
}

func (g *gate) Authorize(_ context.Context, _ appshared.ActorContext, request access.Request) error {
	g.asked = append(g.asked, request)
	if g.deny {
		return shared.ErrNotFound
	}
	if g.refuse != "" && request.Permission == g.refuse {
		return shared.ErrForbidden
	}
	return nil
}

func (g *gate) Permitted(_ context.Context, _ appshared.ActorContext, _ access.Request, paths [][]identity.Scope) ([]bool, error) {
	out := make([]bool, len(paths))
	for i, path := range paths {
		out[i] = !g.hidden[shared.ID(path[len(path)-1].ID)]
	}
	return out, nil
}

func at(text string) *time.Time {
	t, _ := time.Parse(time.DateOnly, text)
	return &t
}

type plans struct {
	entries   []planrepo.PlanEntry
	schedules map[shared.ID]planrepo.EntrySchedule
	timings   map[shared.ID]domain.Timing
}

func (p *plans) Entries(context.Context, shared.ID, int) ([]planrepo.PlanEntry, error) {
	return p.entries, nil
}

func (p *plans) Schedules(_ context.Context, ids []shared.ID) (map[shared.ID]planrepo.EntrySchedule, error) {
	out := map[shared.ID]planrepo.EntrySchedule{}
	for _, id := range ids {
		if s, ok := p.schedules[id]; ok {
			out[id] = s
		}
	}
	return out, nil
}

func (p *plans) SetSchedule(_ context.Context, s planrepo.EntrySchedule) error {
	p.schedules[s.EntryID] = s
	return nil
}

func (p *plans) SetTiming(_ context.Context, id shared.ID, t domain.Timing) error {
	p.timings[id] = t
	return nil
}

type links struct {
	workrepo.EntryLinks
	all []work.EntryLink
}

func (l links) Touching(context.Context, []shared.ID, int) ([]work.EntryLink, error) {
	return l.all, nil
}

func (l links) Find(_ context.Context, id shared.ID) (work.EntryLink, error) {
	for _, link := range l.all {
		if link.ID == id {
			return link, nil
		}
	}
	return work.EntryLink{}, shared.ErrNotFound
}

type linkTypes struct{ workrepo.LinkTypes }

func (linkTypes) List(context.Context) ([]work.LinkType, error) { return nil, nil }

type references struct {
	workrepo.References
	summaries []workrepo.EntrySummary
}

func (r references) Entries(_ context.Context, ids []shared.ID) ([]workrepo.EntrySummary, error) {
	var out []workrepo.EntrySummary
	for _, s := range r.summaries {
		if slices.Contains(ids, s.ID) {
			out = append(out, s)
		}
	}
	return out, nil
}

type containers struct{ workrepo.Containers }

func (containers) Find(_ context.Context, id shared.ID) (work.Container, error) {
	if id == hubID {
		return work.Container{ID: id, TenantID: tenantID, Type: work.ContainerHub}, nil
	}
	return work.Container{ID: id, TenantID: tenantID, Type: work.ContainerCollection, ParentID: hubID}, nil
}

type items struct{ workrepo.Items }

func (items) Find(_ context.Context, id shared.ID) (work.WorkItem, error) {
	return work.WorkItem{ID: id, TenantID: tenantID, CollectionID: collection}, nil
}

type sink struct{ entries []audit.Entry }

func (s *sink) Append(_ context.Context, e audit.Entry) error {
	s.entries = append(s.entries, e)
	return nil
}

type catalogue struct{ calls []usecase.Input }

func (c *catalogue) Invoke(_ context.Context, name string, _ appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	c.calls = append(c.calls, in)
	switch name {
	case updateWorkItemName:
		return usecase.Output{}, nil
	case createPageName:
		return usecase.Output{"id": notesPage.String()}, nil
	}
	return nil, errors.New("unexpected " + name)
}

type baselines struct {
	count int
	taken []domain.Baseline
	found domain.Baseline
	// noticed is the baselines whose exception was recorded.
	noticed map[shared.ID]bool
}

func (b *baselines) NoticeException(_ context.Context, id shared.ID, _ time.Time) (bool, error) {
	if b.noticed == nil {
		b.noticed = map[shared.ID]bool{}
	}
	first := !b.noticed[id]
	b.noticed[id] = true
	return first, nil
}

func (b *baselines) Count(context.Context, shared.ID) (int, error) { return b.count, nil }
func (b *baselines) Take(_ context.Context, baseline domain.Baseline, _ int) (int, error) {
	b.taken = append(b.taken, baseline)
	return 3, nil
}
func (b *baselines) List(context.Context, shared.ID) ([]domain.Baseline, error) { return b.taken, nil }
func (b *baselines) Find(context.Context, shared.ID) (domain.Baseline, error)   { return b.found, nil }
func (b *baselines) Delete(context.Context, shared.ID) error                    { return nil }

type ids struct{ n int }

func (i *ids) NewID() shared.ID {
	i.n++
	return shared.MustParseID("01936f2a-7c1e-7000-8000-00000000090" + string(rune('0'+i.n)))
}

type fixture struct {
	planner   Planner
	gate      *gate
	plans     *plans
	audit     *sink
	catalogue *catalogue
	baselines *baselines
}

// newFixture is the relaunch: "design" (manual, Mon 2 - Wed 4) is waited on by "build" (automatic,
// two days, drawn far too late) and by "launch" (automatic milestone); "secret" is out of the
// reader's reach and waits on "design" too. A duplicates link schedules nothing.
func newFixture() fixture {
	g := &gate{hidden: map[shared.ID]bool{secret: true}}
	p := &plans{
		schedules: map[shared.ID]planrepo.EntrySchedule{},
		timings:   map[shared.ID]domain.Timing{},
		entries: []planrepo.PlanEntry{
			{ID: design, CollectionID: collection, HubID: hubID, Title: "Approve the design", StartAt: at("2026-11-02"), DueAt: at("2026-11-04"), Mode: domain.Manual, Version: 3},
			{ID: build, CollectionID: collection, HubID: hubID, StartAt: at("2026-11-20"), DueAt: at("2026-11-23"), Mode: domain.Automatic, Version: 5},
			{ID: launch, CollectionID: collection, HubID: hubID, DueAt: at("2026-12-01"), Mode: domain.Automatic, Milestone: true, Version: 1},
			{ID: secret, CollectionID: collection, HubID: hubID, StartAt: at("2026-11-02"), DueAt: at("2026-11-02"), Mode: domain.Manual},
		},
	}
	all := []work.EntryLink{
		{ID: dependsOn, Type: work.LinkTypeDependsOn, SourceID: build, TargetID: design, Timing: domain.Timing{Kind: domain.FinishToStart}},
		{ID: launchDep, Type: work.LinkTypeDependsOn, SourceID: launch, TargetID: build, Timing: domain.Timing{Kind: domain.FinishToStart}},
		{ID: toSecret, Type: work.LinkTypeBlocks, SourceID: design, TargetID: secret, Timing: domain.Timing{Kind: domain.FinishToStart}},
		{ID: duplicates, Type: work.LinkTypeDuplicates, SourceID: launch, TargetID: design, Timing: domain.Timing{Kind: domain.FinishToStart}},
	}
	s, c, b := &sink{}, &catalogue{}, &baselines{}
	return fixture{
		gate: g, plans: p, audit: s, catalogue: c, baselines: b,
		planner: Planner{
			Plans: p, Baselines: b, Items: items{}, Containers: containers{}, LinkTypes: linkTypes{},
			Links: links{all: all}, References: references{}, Catalogue: c, Authorizer: g, Reader: g,
			Audit: s, UnitOfWork: inline{}, Clock: clock.Fixed(time.Date(2026, 10, 30, 9, 0, 0, 0, time.UTC)),
			IDs: &ids{},
		},
	}
}

func actor() appshared.ActorContext {
	return appshared.ActorContext{TenantID: tenantID, AccountID: accountID, Kind: appshared.ActorUser, Scopes: []string{itemsRead, itemsWrite}}
}

func entryOf(t *testing.T, out usecase.Output, id shared.ID) usecase.Output {
	t.Helper()
	for _, e := range out["entries"].([]usecase.Output) {
		if e["item_id"] == id.String() {
			return e
		}
	}
	return nil
}

// UC-PLN-02 check 3, UC-PLN-03 checks 1 and 2: the plan proposes the automatic moves, keeps the
// manual entry, measures the float and names the critical path - without the entry the reader may
// not see.
func TestAPlanIsScheduledForItsReader(t *testing.T) {
	f := newFixture()
	read := ReadPlanSchedule{Planner: f.planner}
	scheduled, err := read.Execute(context.Background(), actor(), ScheduleQuery{PlanID: hubID})
	if err != nil {
		t.Fatal(err)
	}
	out := scheduled.Output()
	if asked := f.gate.asked[0]; asked.Permission != service.PermissionRead || asked.TargetID != hubID {
		t.Errorf("asked %+v, want READ at the plan", asked)
	}
	if b := entryOf(t, out, build); b["start"] != "2026-11-05" || b["finish"] != "2026-11-06" || b["moved"] != true {
		t.Errorf("build = %v, want Thursday and Friday, moved", b)
	}
	// UC-PLN-05 check 3: a milestone reads one date and milestone: true.
	if l := entryOf(t, out, launch); l["start"] != "2026-11-06" || l["finish"] != "2026-11-06" || l["milestone"] != true || l["duration_days"] != 0 {
		t.Errorf("launch = %v, want the milestone on the Friday build finishes", l)
	}
	if d := entryOf(t, out, design); d["title"] != "Approve the design" || d["parent_id"] != nil || d["collection_id"] != collection.String() {
		t.Errorf("design = %v, want its title, no parent and its collection for the chart", d)
	}
	if d := entryOf(t, out, design); d["moved"] != false || d["critical"] != true {
		t.Errorf("design = %v", d)
	}
	if entryOf(t, out, secret) != nil {
		t.Error("an entry out of reach was scheduled for the reader")
	}
	if deps := out["dependencies"].([]usecase.Output); len(deps) != 2 {
		t.Errorf("dependencies = %v, want the two among visible entries, no duplicates link", deps)
	}
	if path := out["critical_path"].([]string); !slices.Equal(path, []string{design.String(), build.String(), launch.String()}) {
		t.Errorf("critical path = %v", path)
	}
}

// A plan's entries answer the level they stand on (application.md §2.6, the roadmap's level): an
// own level by its key, a system level by its shape's key.
func TestAPlansEntriesAnswerTheirLevel(t *testing.T) {
	f := newFixture()
	f.plans.entries[0].Type, f.plans.entries[0].Level = work.ItemTask, "epic"
	f.plans.entries[1].Type = work.ItemTask
	f.plans.entries[2].Type = work.ItemWorkPackage
	scheduled, err := ReadPlanSchedule{Planner: f.planner}.Execute(context.Background(), actor(), ScheduleQuery{PlanID: hubID})
	if err != nil {
		t.Fatal(err)
	}
	out := scheduled.Output()
	for id, want := range map[shared.ID]string{design: "epic", build: "task", launch: "work_package"} {
		if got := entryOf(t, out, id)["level"]; got != want {
			t.Errorf("entry %s answers level %v, want %s", id, got, want)
		}
	}
}

type namedCalendars struct {
	deskrepo.Calendars
	rows map[string]servicedesk.Calendar
}

func (c namedCalendars) Find(_ context.Context, key string) (servicedesk.Calendar, error) {
	found, ok := c.rows[key]
	if !ok {
		return servicedesk.Calendar{}, shared.ErrNotFound
	}
	return found, nil
}

// UC-PLN-02 check 2: an automatic entry is placed on the working days of the business calendar
// the plan names - its holiday skipped, its duration in working days kept -, and on Monday to
// Friday when it names none.
func TestAPlanCountsOnTheCalendarItNames(t *testing.T) {
	var week calendar.Week
	for _, day := range []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday} {
		week[day] = []calendar.Span{{From: 8 * 60, To: 18 * 60}}
	}
	office, err := calendar.New(calendar.Spec{Zone: "UTC", Week: week, Holidays: []calendar.Date{{Year: 2026, Month: time.November, Day: 5}}})
	if err != nil {
		t.Fatal(err)
	}
	f := newFixture()
	f.planner.Calendars = namedCalendars{rows: map[string]servicedesk.Calendar{"office": {Key: "office", Calendar: office}}}
	read := ReadPlanSchedule{Planner: f.planner}

	plain, err := read.Execute(context.Background(), actor(), ScheduleQuery{PlanID: hubID})
	if err != nil {
		t.Fatal(err)
	}
	if b := entryOf(t, plain.Output(), build); b["start"] != "2026-11-05" || b["finish"] != "2026-11-06" {
		t.Errorf("on Monday to Friday build = %v, want Thursday and Friday", b)
	}
	named, err := read.Execute(context.Background(), actor(), ScheduleQuery{PlanID: hubID, Calendar: "office"})
	if err != nil {
		t.Fatal(err)
	}
	if b := entryOf(t, named.Output(), build); b["start"] != "2026-11-06" || b["finish"] != "2026-11-09" || b["duration_days"] != 2 {
		t.Errorf("on the office calendar build = %v, want Friday and Monday, two working days", b)
	}
	if _, err := read.Execute(context.Background(), actor(), ScheduleQuery{PlanID: hubID, Calendar: "nowhere"}); err == nil {
		t.Error("a calendar the workspace does not hold was counted on")
	}
}

// UC-PLN-02 check 4: only the accepted moves are applied, each through UpdateWorkItem with the
// version read.
func TestOnlyAcceptedMovesAreApplied(t *testing.T) {
	f := newFixture()
	apply := ApplyPlanSchedule{Planner: f.planner}
	applied, err := apply.Execute(context.Background(), actor(), ApplyPlanScheduleCommand{
		ScheduleQuery: ScheduleQuery{PlanID: hubID, Zone: "Europe/Berlin"}, ItemIDs: []shared.ID{build},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.catalogue.calls) != 1 || len(applied.Moved) != 1 {
		t.Fatalf("calls = %v", f.catalogue.calls)
	}
	call := f.catalogue.calls[0]
	if call["item_id"] != build.String() || call["start_at"] != "2026-11-05T00:00:00+01:00" ||
		call["due_at"] != "2026-11-06T00:00:00+01:00" || call["due_date_only"] != true ||
		call["due_time_zone"] != "Europe/Berlin" || call["expected_version"] != 5 {
		t.Errorf("update = %v", call)
	}
	if asked := f.gate.asked[0]; asked.Permission != service.PermissionWriteItems {
		t.Errorf("asked %+v, want WRITE_ITEMS at the plan", asked)
	}
	if _, err := apply.Execute(context.Background(), actor(), ApplyPlanScheduleCommand{ScheduleQuery: ScheduleQuery{PlanID: hubID}}); err == nil {
		t.Error("a schedule was applied with nothing accepted")
	}
}

// UC-PLN-02 check 4: an automatic milestone that moves keeps being a point - its due date moves,
// and it is given no start.
func TestAMovedMilestoneIsGivenNoStart(t *testing.T) {
	f := newFixture()
	if _, err := (ApplyPlanSchedule{Planner: f.planner}).Execute(context.Background(), actor(), ApplyPlanScheduleCommand{
		ScheduleQuery: ScheduleQuery{PlanID: hubID, Zone: "Europe/Berlin"}, ItemIDs: []shared.ID{build, launch},
	}); err != nil {
		t.Fatal(err)
	}
	var moved usecase.Input
	for _, call := range f.catalogue.calls {
		if call["item_id"] == launch.String() {
			moved = call
		}
	}
	if moved == nil {
		t.Fatalf("the milestone did not move: %v", f.catalogue.calls)
	}
	if _, given := moved["start_at"]; given || moved["due_at"] == nil {
		t.Errorf("the milestone was moved as %v, want its due date alone", moved)
	}
}

// UC-PLN-02 check 1: a dependency takes a kind and a lag; a link nobody waits on takes none, and
// the waiting entry's writer sets it.
func TestADependencysTimingIsSetOnTheWaitingEnd(t *testing.T) {
	f := newFixture()
	set := SetDependencyTiming{Planner: f.planner}
	link, err := set.Execute(context.Background(), actor(), SetDependencyTimingCommand{
		LinkID: dependsOn, Timing: domain.Timing{Kind: domain.StartToStart, LagDays: -2},
	})
	if err != nil || link.Timing != (domain.Timing{Kind: domain.StartToStart, LagDays: -2}) {
		t.Fatalf("link = %+v, err = %v", link, err)
	}
	if f.plans.timings[dependsOn].LagDays != -2 {
		t.Error("the timing was not written")
	}
	if asked := f.gate.asked[0]; asked.Permission != service.PermissionWriteItems || asked.TargetID != build {
		t.Errorf("asked %+v, want WRITE_ITEMS on the waiting entry", asked)
	}
	var e *shared.Error
	if _, err := set.Execute(context.Background(), actor(), SetDependencyTimingCommand{
		LinkID: duplicates, Timing: domain.Timing{Kind: domain.FinishToFinish},
	}); !errors.As(err, &e) || e.DetailCode != "links.timing_without_dependency" {
		t.Errorf("a duplicates link took a timing: %v", err)
	}
	if _, err := set.Execute(context.Background(), actor(), SetDependencyTimingCommand{
		LinkID: dependsOn, Timing: domain.Timing{Kind: domain.FinishToStart, LagDays: 1000},
	}); !errors.As(err, &e) || e.DetailCode != "planning.lag_out_of_range" {
		t.Errorf("a lag past the bound: %v", err)
	}
}

type changes struct{ recorded []changelog.Change }

func (c *changes) Record(_ context.Context, change changelog.Change) error {
	c.recorded = append(c.recorded, change)
	return nil
}

type hlc struct{}

func (hlc) Next() shared.HLC { return shared.HLC{} }

// UC-PLN-02 check 2 offline: an entry's new mode is filed for offline devices under its collection.
func TestAnEntrysModeIsToldToOfflineDevices(t *testing.T) {
	f := newFixture()
	log := &changes{}
	f.planner.Changes, f.planner.HLC = log, hlc{}
	automatic := domain.Automatic
	if _, err := (SetEntryScheduling{Planner: f.planner}).Execute(context.Background(), actor(), SetEntrySchedulingCommand{ItemID: design, Mode: &automatic}); err != nil {
		t.Fatal(err)
	}
	if len(log.recorded) != 1 {
		t.Fatalf("recorded %d changes, want one", len(log.recorded))
	}
	got := log.recorded[0]
	if got.Entity != ScheduleEntity || got.EntityID != design || got.ContainerID != collection || got.Payload["mode"] != "AUTOMATIC" {
		t.Errorf("change = %+v", got)
	}
}

// UC-PLN-05 check 1: an entry is made a milestone and automatic; what is left out stays.
func TestAnEntrysModeAndMilestoneAreSet(t *testing.T) {
	f := newFixture()
	set := SetEntryScheduling{Planner: f.planner}
	automatic, yes := domain.Automatic, true
	if _, err := set.Execute(context.Background(), actor(), SetEntrySchedulingCommand{ItemID: design, Mode: &automatic}); err != nil {
		t.Fatal(err)
	}
	got, err := set.Execute(context.Background(), actor(), SetEntrySchedulingCommand{ItemID: design, Milestone: &yes})
	if err != nil || got.Mode != domain.Automatic || !got.Milestone {
		t.Errorf("schedule = %+v, err = %v", got, err)
	}
	bad := domain.Mode("SOMETIMES")
	if _, err := set.Execute(context.Background(), actor(), SetEntrySchedulingCommand{ItemID: design, Mode: &bad}); err == nil {
		t.Error("an unknown mode was accepted")
	}
}

// UC-PLN-04 checks 1 and 2: a baseline is taken under a name up to the limit, and compared without
// the entries the reader may not see.
func TestABaselineIsTakenAndComparedForItsReader(t *testing.T) {
	f := newFixture()
	take := TakeBaseline{Planner: f.planner}
	baseline, err := take.Execute(context.Background(), actor(), TakeBaselineCommand{PlanID: hubID, Name: "Agreed with the board"})
	if err != nil || baseline.EntryCount != 3 || baseline.TakenBy != accountID {
		t.Fatalf("baseline = %+v, err = %v", baseline, err)
	}
	if len(f.audit.entries) != 1 || f.audit.entries[0].Action != BaselineTakenAction {
		t.Errorf("audit = %+v", f.audit.entries)
	}
	f.baselines.count = domain.MaxBaselinesPerPlan
	var e *shared.Error
	if _, err := take.Execute(context.Background(), actor(), TakeBaselineCommand{PlanID: hubID, Name: "One more"}); !errors.As(err, &e) || e.DetailCode != "baselines.limit" {
		t.Errorf("a twenty-first baseline: %v", err)
	}

	f.baselines.found = domain.Baseline{ID: baseline.ID, PlanID: hubID, Entries: []domain.BaselineEntry{
		{EntryID: design, StartAt: at("2026-11-02"), DueAt: at("2026-11-03")},
		{EntryID: secret, StartAt: at("2026-11-01"), DueAt: at("2026-11-01")},
	}}
	f.planner.References = references{summaries: []workrepo.EntrySummary{{ID: secret, CollectionID: collection, HubID: hubID}}}
	comparison, err := CompareBaseline{Planner: f.planner}.Execute(context.Background(), actor(), baseline.ID)
	if err != nil {
		t.Fatal(err)
	}
	var seen []shared.ID
	for _, v := range comparison.Variances {
		seen = append(seen, v.EntryID)
		if v.EntryID == design && (v.FinishVarianceDays == nil || *v.FinishVarianceDays != 1) {
			t.Errorf("design slipped %v, want 1 day", v.FinishVarianceDays)
		}
	}
	if slices.Contains(seen, secret) {
		t.Error("an entry out of reach was compared")
	}
	if !slices.Contains(seen, build) {
		t.Error("an entry added since is missing")
	}

	f.gate.deny = true
	if _, err := (ListBaselines{Planner: f.planner}).Execute(context.Background(), actor(), hubID); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("somebody who may not read the plan listed its baselines: %v", err)
	}
}

// UC-PLN-04 check 2: a slip is counted in days of the reader's zone: a due half an hour before
// midnight UTC moved an hour later is the same day in Berlin, and no slip there.
func TestABaselineSlipIsCountedInTheReadersDays(t *testing.T) {
	f := newFixture()
	late := time.Date(2026, 11, 3, 23, 30, 0, 0, time.UTC)
	f.baselines.found = domain.Baseline{ID: design, PlanID: hubID, Entries: []domain.BaselineEntry{
		{EntryID: design, StartAt: at("2026-11-02"), DueAt: &late},
	}}
	reader := actor()
	reader.TimeZone = "Europe/Berlin"
	comparison, err := CompareBaseline{Planner: f.planner}.Execute(context.Background(), reader, design)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range comparison.Variances {
		if v.EntryID == design && (v.FinishVarianceDays == nil || *v.FinishVarianceDays != 0) {
			t.Errorf("design slipped %v days in Berlin, want 0", v.FinishVarianceDays)
		}
	}
}

// UC-PLN-02 check 7: the plan answers an entry it cannot place by its title, so the chart can tray
// it, and says which placed entries have only a due date, which the chart draws as a point.
func TestAPlanAnswersItsUndatedEntriesAndItsDueOnlyOnes(t *testing.T) {
	f := newFixture()
	undated := shared.MustParseID("01936f2a-7c1e-7000-8000-000000000105")
	dueOnly := shared.MustParseID("01936f2a-7c1e-7000-8000-000000000106")
	f.plans.entries = append(f.plans.entries,
		planrepo.PlanEntry{ID: undated, CollectionID: collection, HubID: hubID, Title: "Write the brief", Mode: domain.Manual},
		planrepo.PlanEntry{ID: dueOnly, CollectionID: collection, HubID: hubID, Title: "Send the invoice", DueAt: at("2026-11-12"), Mode: domain.Manual},
	)
	scheduled, err := ReadPlanSchedule{Planner: f.planner}.Execute(context.Background(), actor(), ScheduleQuery{PlanID: hubID})
	if err != nil {
		t.Fatal(err)
	}
	out := scheduled.Output()
	tray, _ := out["undated"].([]usecase.Output)
	if len(tray) != 1 || tray[0]["item_id"] != undated.String() || tray[0]["title"] != "Write the brief" {
		t.Errorf("undated = %v, want the brief with its title", out["undated"])
	}
	if e := entryOf(t, out, dueOnly); e == nil || e["due_only"] != true {
		t.Errorf("the due-only entry = %v, want due_only", e)
	}
	if e := entryOf(t, out, design); e == nil || e["due_only"] != false {
		t.Errorf("the dated entry = %v, want not due_only", e)
	}
}

// UC-PLN-02 (the view's *Release* grouping): each entry of the schedule names the release it ships
// with, and an entry in none names none.
func TestAPlanEntryNamesItsRelease(t *testing.T) {
	f := newFixture()
	store := newReleaseStore()
	release := shared.MustParseID("01936f2a-7c1e-7000-8000-000000000107")
	store.members[release] = []planrepo.ReleaseMember{{EntryID: design}}
	f.planner.Releases = store
	scheduled, err := ReadPlanSchedule{Planner: f.planner}.Execute(context.Background(), actor(), ScheduleQuery{PlanID: hubID})
	if err != nil {
		t.Fatal(err)
	}
	out := scheduled.Output()
	if e := entryOf(t, out, design); e == nil || e["release_id"] != release.String() {
		t.Errorf("the design = %v, want its release", e)
	}
	if e := entryOf(t, out, build); e == nil || e["release_id"] != nil {
		t.Errorf("the build = %v, want no release", e)
	}
}
