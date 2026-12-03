// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package level_test

import (
	"context"
	"errors"
	"testing"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	levelservice "github.com/Jersyfi/hubtask/core/application/service/level"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// epicOverStory is a workspace with epic and story above the system levels, and one story whose
// parent in another place is an epic.
func epicOverStory(t *testing.T) (*memoryLevels, levelservice.Registry) {
	t.Helper()
	store := &memoryLevels{parts: []domain.LevelPair{
		{ChildShape: domain.ItemTask, ChildLevel: "story", ParentShape: domain.ItemTask, ParentLevel: "epic"},
	}}
	r := registry(store, options{})
	for i, key := range []string{"epic", "story"} {
		if _, err := (levelservice.CreateLevel{Registry: r}).Execute(context.Background(), member(), levelservice.CreateLevelCommand{
			Key: key, Shape: domain.ItemTask, Name: key, Icon: "layers", Position: i,
		}); err != nil {
			t.Fatal(err)
		}
	}
	return store, r
}

// UC-WRK-47 check 16: the preview counts what a move would break and writes nothing; the move
// itself is refused while a parent in another place would rank below what it holds.
func TestAMoveThatBreaksAParentIsPreviewedAndRefused(t *testing.T) {
	ctx := context.Background()
	store, r := epicOverStory(t)
	store.ladders = []domain.StoredLadder{
		{Rungs: []domain.LadderRung{{Level: "epic"}, {Level: "story"}, {Level: "task"}}},
		{Rungs: []domain.LadderRung{{Level: "story"}, {Level: "task"}}},
	}
	down := 1
	preview, err := levelservice.PreviewLevelChange{Registry: r}.Execute(ctx, member(), "epic", domain.LevelChange{Position: &down})
	if err != nil {
		t.Fatal(err)
	}
	if preview.PartsBroken != 1 || preview.LaddersBroken != 1 {
		t.Fatalf("preview %+v, want one parent and one ladder", preview)
	}
	before := store.rows[3].Rank
	_, err = levelservice.ChangeLevel{Registry: r}.Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Position: &down},
	})
	var refusal *shared.Error
	if !errors.As(err, &refusal) || refusal.DetailCode != "levels.rank_breaks_parents" || refusal.Params["count"] != "1" ||
		!errors.Is(err, shared.ErrConflict) {
		t.Fatalf("the move: %v", err)
	}
	if store.rows[3].Rank != before {
		t.Error("the refused move wrote a rank")
	}

	// A move that inverts no pair with a parent breaks nothing and goes through.
	store.parts = nil
	if preview, err := (levelservice.PreviewLevelChange{Registry: r}).Execute(ctx, member(), "epic", domain.LevelChange{Position: &down}); err != nil || preview.PartsBroken != 0 {
		t.Fatalf("without parents: %+v, %v", preview, err)
	}
	if _, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Position: &down},
	}); err != nil {
		t.Fatalf("the move without parents: %v", err)
	}
}

func TestThePreviewRefusesAsTheChangeWould(t *testing.T) {
	ctx := context.Background()
	_, r := epicOverStory(t)
	far := 5
	if _, err := (levelservice.PreviewLevelChange{Registry: r}).Execute(ctx, member(), "task", domain.LevelChange{Position: &far}); !refused(err, "levels.system_rank") {
		t.Errorf("a system level out of its shape: %v", err)
	}
	if _, err := (levelservice.PreviewLevelChange{Registry: r}).Execute(ctx, member(), "nope", domain.LevelChange{Position: &far}); !refused(err, "levels.not_found") {
		t.Errorf("an unknown level: %v", err)
	}
	off := registry(&memoryLevels{}, options{off: map[shared.ID]bool{"": true}})
	if _, err := (levelservice.PreviewLevelChange{Registry: off}).Execute(ctx, member(), "epic", domain.LevelChange{}); !refused(err, "module.option_off") {
		t.Errorf("an own level with Own levels off: %v", err)
	}
}

// contract §2: the list pages its levels and tags each page; the tag changes with a level shown.
func TestTheLevelsListPagesAndTags(t *testing.T) {
	ctx := context.Background()
	_, r := epicOverStory(t)
	list := levelservice.ListLevels{Registry: r}
	whole, err := list.Execute(ctx, member(), levelservice.ListLevelsQuery{})
	if err != nil || len(whole.Levels) != 5 || whole.Next != "" || whole.ETag == "" {
		t.Fatalf("the whole list: %+v, %v", whole, err)
	}
	var keys []string
	cursor := ""
	for range 5 {
		page, err := list.Execute(ctx, member(), levelservice.ListLevelsQuery{Cursor: cursor, Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range page.Levels {
			keys = append(keys, l.Level.Key)
		}
		if cursor = page.Next; cursor == "" {
			break
		}
	}
	if len(keys) != 5 || keys[0] != "epic" || keys[1] != "story" || keys[2] != "task" {
		t.Fatalf("paged %v", keys)
	}
	again, _ := list.Execute(ctx, member(), levelservice.ListLevelsQuery{})
	if again.ETag != whole.ETag {
		t.Error("the tag changed with nothing changed")
	}
	name := "Saga"
	if _, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Name: &name},
	}); err != nil {
		t.Fatal(err)
	}
	if changed, _ := list.Execute(ctx, member(), levelservice.ListLevelsQuery{}); changed.ETag == whole.ETag {
		t.Error("the tag kept its value over a renamed level")
	}
	if _, err := list.Execute(ctx, member(), levelservice.ListLevelsQuery{Cursor: "!!"}); !refused(err, "shared.cursor_invalid") {
		t.Errorf("a malformed cursor: %v", err)
	}
}

// boundSettings answers structure.max_levels from the installation.
type boundSettings struct {
	settingrepo.Settings
	maximum int
}

func (b boundSettings) Above(context.Context, string) (setting.Layer, setting.Layer, error) {
	return setting.Layer{Level: setting.LevelInstance, Entries: map[setting.Key]setting.Entry{
			domain.MaxLevelsKey: {Value: b.maximum, Hold: setting.HoldSet},
		}}, setting.Layer{Level: setting.LevelPlan, Entries: map[setting.Key]setting.Entry{}},
		nil
}

// contract §2: an installation allowing five levels refuses the sixth levels.bound.
func TestTheInstallationsBoundOnLevelsIsHeld(t *testing.T) {
	ctx := context.Background()
	_, r := epicOverStory(t)
	r.Settings = boundSettings{maximum: 5}
	_, err := levelservice.CreateLevel{Registry: r}.Execute(ctx, member(), levelservice.CreateLevelCommand{
		Key: "theme", Shape: domain.ItemTask, Name: "Theme", Icon: "layers",
	})
	var refusal *shared.Error
	if !errors.As(err, &refusal) || refusal.DetailCode != "levels.bound" || refusal.Params["maximum"] != "5" {
		t.Fatalf("the sixth level: %v", err)
	}
	r.Settings = boundSettings{maximum: 6}
	if _, err := (levelservice.CreateLevel{Registry: r}).Execute(ctx, member(), levelservice.CreateLevelCommand{
		Key: "theme", Shape: domain.ItemTask, Name: "Theme", Icon: "layers",
	}); err != nil {
		t.Fatalf("under a bound of six: %v", err)
	}
}

// readsOnly lets the caller read one collection alone.
type readsOnly struct {
	allow
	collection shared.ID
}

func (r readsOnly) Permitted(_ context.Context, _ appshared.ActorContext, _ access.Request, paths [][]identity.Scope) ([]bool, error) {
	out := make([]bool, len(paths))
	for i, path := range paths {
		out[i] = path[len(path)-1] == identity.CollectionScope(r.collection)
	}
	return out, nil
}

// T-36: the parents a change of rank would break are counted only where the caller may read the
// entry, in the preview and in the refusal; one the caller may not read still refuses the change,
// and is named by no number.
func TestAChangeOfRankCountsOnlyTheEntriesItsWriterMayRead(t *testing.T) {
	ctx := context.Background()
	store, r := epicOverStory(t)
	elsewhere := shared.MustParseID("018f0000-0000-7000-8000-000000000c02")
	store.parts = append(store.parts, store.parts[0])
	store.partIn = []shared.ID{storiesIn, elsewhere}
	r.Visibility = readsOnly{collection: storiesIn}
	down := 1
	preview, err := levelservice.PreviewLevelChange{Registry: r}.Execute(ctx, member(), "epic", domain.LevelChange{Position: &down})
	if err != nil || preview.PartsBroken != 1 {
		t.Fatalf("preview %+v, %v; want the one entry the caller reads", preview, err)
	}
	_, err = levelservice.ChangeLevel{Registry: r}.Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Position: &down},
	})
	var refusal *shared.Error
	if !errors.As(err, &refusal) || refusal.DetailCode != "levels.rank_breaks_parents" || refusal.Params["count"] != "1" {
		t.Fatalf("the change: %v", err)
	}

	r.Visibility = readsOnly{collection: shared.MustParseID("018f0000-0000-7000-8000-000000000c03")}
	if preview, err := (levelservice.PreviewLevelChange{Registry: r}).Execute(ctx, member(), "epic", domain.LevelChange{Position: &down}); err != nil || preview.PartsBroken != 0 {
		t.Fatalf("a caller reading neither: %+v, %v", preview, err)
	}
	_, err = levelservice.ChangeLevel{Registry: r}.Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Position: &down},
	})
	if !errors.As(err, &refusal) || refusal.DetailCode != "levels.rank_breaks_parents" || refusal.Params["count"] != "0" {
		t.Fatalf("a change breaking only what the caller cannot read: %v", err)
	}
}

// UC-WRK-47 check 16: the list says whether own levels wait for the next update, so the editor
// says so before a write is refused.
func TestTheLevelsListSaysWhetherOwnLevelsWaitForTheNextUpdate(t *testing.T) {
	ctx := context.Background()
	_, r := epicOverStory(t)
	for _, tc := range []struct {
		name    string
		floor   func(*levelservice.Registry)
		waiting bool
	}{
		{"the floor reached the levels' migration", func(*levelservice.Registry) {}, false},
		{"the floor below it", func(r *levelservice.Registry) { r.Floor = closedFloor{} }, true},
		{"without a floor", func(r *levelservice.Registry) { r.Floor = nil }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry := r
			tc.floor(&registry)
			page, err := (levelservice.ListLevels{Registry: registry}).Execute(ctx, member(), levelservice.ListLevelsQuery{})
			if err != nil || page.ReleaseWaiting != tc.waiting {
				t.Fatalf("waiting %v, %v; want %v", page.ReleaseWaiting, err, tc.waiting)
			}
			out, err := (levelservice.ListLevels{Registry: registry}).Descriptor().Handler.Invoke(ctx, member(), usecase.Input{})
			if err != nil || out["release_waiting"] != tc.waiting {
				t.Fatalf("the answer's release_waiting %v, %v", out["release_waiting"], err)
			}
		})
	}
}

// ladders_broken counts only the ladders of places the caller reads, as parents_broken counts only
// readable parts: a hub's ladder its writer cannot read leaves no number (T-36).
func TestAPreviewCountsOnlyTheLaddersTheCallerReads(t *testing.T) {
	ctx := context.Background()
	store, r := epicOverStory(t)
	breaking := []domain.LadderRung{{Level: "epic"}, {Level: "story"}, {Level: "task"}}
	store.ladders = []domain.StoredLadder{
		{Rungs: breaking},
		{Rungs: breaking, Place: domain.Container{ID: hubA, Type: domain.ContainerHub}},
		{Rungs: breaking, Place: domain.Container{ID: lena, ParentID: hubA, Type: domain.ContainerCollection}},
	}
	down := 1
	count := func() int {
		preview, err := levelservice.PreviewLevelChange{Registry: r}.Execute(ctx, member(), "epic", domain.LevelChange{Position: &down})
		if err != nil {
			t.Fatal(err)
		}
		return preview.LaddersBroken
	}
	if got := count(); got != 3 {
		t.Errorf("a reader of every place counts %d ladders, want 3", got)
	}
	r.Visibility = hidden{}
	if got := count(); got != 1 {
		t.Errorf("a reader of no hub counts %d ladders, want the workspace's 1", got)
	}
}
