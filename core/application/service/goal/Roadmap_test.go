// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package goal

import (
	"context"
	"slices"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// plans answers each project's plan as ReadPlanSchedule would: Launch an epic with a task under
// it, Merger one entry.
type plans struct{}

func (plans) Invoke(_ context.Context, _ appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	switch in.String("plan_id") {
	case listA.String():
		return usecase.Output{"finish": "2026-11-20", "entries": []usecase.Output{
			{"item_id": entry2.String(), "title": "b", "parent_id": entry1.String(), "start": "2026-11-02", "finish": "2026-11-06", "level": "task"},
			{"item_id": entry1.String(), "title": "a", "parent_id": nil, "start": "2026-11-02", "finish": "2026-11-20", "critical": true, "level": "epic"},
			{"item_id": entryX.String(), "title": "x", "parent_id": nil, "start": "2026-11-02", "finish": "2026-11-03", "external": true, "level": "task"},
		}}, nil
	case listS.String():
		return usecase.Output{"finish": "2026-12-01", "entries": []usecase.Output{
			{"item_id": entryS.String(), "title": "s", "parent_id": nil, "start": "2026-11-23", "finish": "2026-12-01", "level": "task"},
		}}, nil
	}
	return usecase.Output{"entries": []usecase.Output{}}, nil
}

// entryX stands outside Launch's plan, named by a dependency.
var entryX = shared.MustParseID("0192f000-0000-7000-8000-0000000000e9")

// UC-GOL-03 check 11 (S0 choice 6): on a chosen level the bars are the plan's entries on that
// level, whatever their parent; an entry outside the plan is none. Without one, the top level.
func TestARoadmapDrawsTheEntriesOfAChosenLevel(t *testing.T) {
	s, _, _, _ := newSteward(t)
	s.Schedules = plans{}
	created := ok(t, CreatePortfolio{s}.Descriptor(), ana, usecase.Input{
		"name": "Programme", "items": []any{
			map[string]any{"container_id": listA.String()},
			map[string]any{"container_id": listS.String()},
		},
	})
	barsOf := func(road usecase.Output) []string {
		var ids []string
		for _, lane := range road["lanes"].([]usecase.Output) {
			for _, project := range lane["projects"].([]usecase.Output) {
				for _, bar := range project["bars"].([]usecase.Output) {
					ids = append(ids, bar["item_id"].(string))
				}
			}
		}
		return ids
	}
	onTasks := ok(t, ReadPortfolioRoadmap{s}.Descriptor(), ana, usecase.Input{"portfolio_id": created.String("id"), "level": "task"})
	if got := barsOf(onTasks); !slices.Equal(got, []string{entry2.String(), entryS.String()}) {
		t.Errorf("bars on the task level %v, want the task under the epic and Merger's task", got)
	}
	onEpics := ok(t, ReadPortfolioRoadmap{s}.Descriptor(), ana, usecase.Input{"portfolio_id": created.String("id"), "level": "epic"})
	if got := barsOf(onEpics); !slices.Equal(got, []string{entry1.String()}) {
		t.Errorf("bars on the epic level %v, want the epic alone", got)
	}
	top := ok(t, ReadPortfolioRoadmap{s}.Descriptor(), ana, usecase.Input{"portfolio_id": created.String("id")})
	if got := barsOf(top); !slices.Equal(got, []string{entry1.String(), entryS.String()}) {
		t.Errorf("bars without a level %v, want the entries without a parent", got)
	}
}

// headsRead answers the group heads PartsReading would: each readable id with its progress, and
// counts the calls.
type headsRead struct {
	asked [][]shared.ID
	hide  map[shared.ID]bool
}

func (h *headsRead) Heads(_ context.Context, _ appshared.ActorContext, ids []shared.ID) (map[shared.ID]usecase.Output, error) {
	h.asked = append(h.asked, slices.Clone(ids))
	out := map[shared.ID]usecase.Output{}
	for _, id := range ids {
		if h.hide[id] {
			continue
		}
		out[id] = usecase.Output{"id": id.String(), "available": true, "progress": map[string]any{"done": 1, "total": 2}}
	}
	return out, nil
}

// application.md §2.5: each bar is an entry and answers its progress, read for every project's bars
// in one batch for the reader; a bar whose entry the batch does not answer has none.
func TestARoadmapsBarsCarryTheirProgress(t *testing.T) {
	s, _, _, _ := newSteward(t)
	s.Schedules = plans{}
	heads := &headsRead{hide: map[shared.ID]bool{entryS: true}}
	s.Heads = heads
	created := ok(t, CreatePortfolio{s}.Descriptor(), ana, usecase.Input{
		"name": "Programme", "items": []any{
			map[string]any{"container_id": listA.String()},
			map[string]any{"container_id": listS.String()},
		},
	})
	road := ok(t, ReadPortfolioRoadmap{s}.Descriptor(), ana, usecase.Input{"portfolio_id": created.String("id")})
	if len(heads.asked) != 1 || !slices.Equal(heads.asked[0], []shared.ID{entry1, entryS}) {
		t.Fatalf("progress asked %v, want every bar in one batch", heads.asked)
	}
	var progress []any
	for _, lane := range road["lanes"].([]usecase.Output) {
		for _, project := range lane["projects"].([]usecase.Output) {
			for _, bar := range project["bars"].([]usecase.Output) {
				progress = append(progress, bar["progress"])
			}
		}
	}
	if len(progress) != 2 || progress[0] == nil || progress[1] != nil {
		t.Errorf("progress %v, want the epic's and none for the bar not answered", progress)
	}
}

// UC-GOL-03 checks 10-12 (planning.md §2): a lane per hub, a bar per top-level entry, a reader
// sees only the projects and the lanes they may read, and nothing is written.
func TestARoadmapDrawsALanePerHubAndABarPerTopLevelEntry(t *testing.T) {
	s, _, _, _ := newSteward(t)
	s.Schedules = plans{}
	created := ok(t, CreatePortfolio{s}.Descriptor(), ana, usecase.Input{
		"name": "Programme", "items": []any{
			map[string]any{"container_id": listA.String(), "start_on": "2026-10-01", "end_on": "2026-12-31"},
			map[string]any{"container_id": listS.String()},
		},
	})
	id := created.String("id")
	road := ok(t, ReadPortfolioRoadmap{s}.Descriptor(), ana, usecase.Input{"portfolio_id": id})
	lanes := road["lanes"].([]usecase.Output)
	if len(lanes) != 2 || lanes[0]["hub_id"] != hubA.String() || lanes[0]["name"] != "Product" || lanes[1]["name"] != "Board" {
		t.Fatalf("lanes %v", lanes)
	}
	project := lanes[0]["projects"].([]usecase.Output)[0]
	bars := project["bars"].([]usecase.Output)
	if len(bars) != 1 || bars[0]["item_id"] != entry1.String() || bars[0]["critical"] != true {
		t.Fatalf("Launch's bars %v", bars)
	}
	if project["finish"] != "2026-11-20" || road["start"] != "2026-10-01" || road["finish"] != "2026-12-31" {
		t.Fatalf("the roadmap's range %v … %v, Launch ends %v", road["start"], road["finish"], project["finish"])
	}
	asBen := ok(t, ReadPortfolioRoadmap{s}.Descriptor(), ben, usecase.Input{"portfolio_id": id})
	if lanes := asBen["lanes"].([]usecase.Output); len(lanes) != 1 || lanes[0]["hub_id"] != hubA.String() {
		t.Fatalf("Ben sees the lanes %v", lanes)
	}
	// Read only: the roadmap moves no bar, a bar moves on its project's plan.
	if d := (ReadPortfolioRoadmap{s}).Descriptor(); !d.ReadOnly || d.Permission != service.PermissionRead {
		t.Fatalf("the roadmap is %+v, not a read", d)
	}
}
