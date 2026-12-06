// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package level_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	levelservice "github.com/Jersyfi/hubtask/core/application/service/level"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// changes keeps what a write records for offline clients.
type changes struct{ recorded *[]changelog.Change }

func (c changes) Record(_ context.Context, change changelog.Change) error {
	*c.recorded = append(*c.recorded, change)
	return nil
}

// trail keeps what a write appends to the audit trail.
type trail struct{ entries *[]audit.Entry }

func (t trail) Append(_ context.Context, entry audit.Entry) error {
	*t.entries = append(*t.entries, entry)
	return nil
}

// laddered is the level store with some levels standing in a stored ladder.
type laddered struct {
	*memoryLevels
	inLadder map[string]bool
}

func (l laddered) InLadder(_ context.Context, key string) (bool, error) { return l.inLadder[key], nil }

// closedFloor is a compatibility floor that has not reached the levels' migration.
type closedFloor struct{}

func (closedFloor) Reached(context.Context, int64) (bool, error) { return false, nil }

// hidden refuses every hub path it is asked about.
type hidden struct{ allow }

func (hidden) Permitted(_ context.Context, _ appshared.ActorContext, _ access.Request, paths [][]identity.Scope) ([]bool, error) {
	return make([]bool, len(paths)), nil
}

// recorded is a registry over a fresh store that keeps its change log and its audit trail.
func recorded(store *memoryLevels) (levelservice.Registry, *[]changelog.Change, *[]audit.Entry) {
	var log []changelog.Change
	var entries []audit.Entry
	r := registry(store, options{})
	r.Changes, r.Audit = changes{recorded: &log}, trail{entries: &entries}
	return r, &log, &entries
}

func TestTheDescriptorsDeclareWhatTheUseCaseNeeds(t *testing.T) {
	for _, tc := range []struct {
		descriptor  usecase.Descriptor
		name        string
		permission  service.Permission
		scope       string
		readOnly    bool
		destructive bool
		action      audit.Action
		required    []string
	}{
		{levelservice.ListLevels{}.Descriptor(), levelservice.ListLevelsName, "", "items:read", true, false, levelservice.ReadAction, nil},
		{levelservice.CreateLevel{}.Descriptor(), levelservice.CreateLevelName, service.PermissionStructure, "workspace:manage", false, false, levelservice.CreatedAction, []string{"key", "shape", "name", "icon"}},
		{levelservice.ChangeLevel{}.Descriptor(), levelservice.ChangeLevelName, service.PermissionStructure, "workspace:manage", false, false, levelservice.ChangedAction, []string{"key"}},
		{levelservice.PreviewLevelChange{}.Descriptor(), levelservice.PreviewLevelChangeName, service.PermissionStructure, "workspace:manage", true, false, levelservice.ReadAction, []string{"key"}},
		{levelservice.DeleteLevel{}.Descriptor(), levelservice.DeleteLevelName, service.PermissionStructure, "workspace:manage", false, true, levelservice.DeletedAction, []string{"key"}},
	} {
		d := tc.descriptor
		if d.Name != tc.name || d.Permission != tc.permission || d.TokenScope != tc.scope {
			t.Errorf("%s: name %q, permission %q, scope %q", tc.name, d.Name, d.Permission, d.TokenScope)
		}
		if d.ReadOnly != tc.readOnly || d.Destructive != tc.destructive || d.Audit.Action != tc.action || d.Handler == nil {
			t.Errorf("%s: read-only %v, destructive %v, audit %q", tc.name, d.ReadOnly, d.Destructive, d.Audit.Action)
		}
		var required []string
		for _, f := range d.Input {
			if f.Required {
				required = append(required, f.Name)
			}
		}
		if !slices.Equal(required, tc.required) {
			t.Errorf("%s: required inputs %v, want %v", tc.name, required, tc.required)
		}
	}
	for _, d := range []usecase.Descriptor{levelservice.CreateLevel{}.Descriptor(), levelservice.DeleteLevel{}.Descriptor()} {
		if d.Module != module.Workflows {
			t.Errorf("%s belongs to %q, not Workflows", d.Name, d.Module)
		}
	}
}

// The first level of a workspace's own writes the three system rows with it; every row reaches
// offline clients and only the created level the trail, its name as a fingerprint (rule 10).
func TestTheFirstOwnLevelWritesTheSystemRowsAndRecordsIt(t *testing.T) {
	ctx := context.Background()
	store := &memoryLevels{}
	r, log, entries := recorded(store)
	made, err := levelservice.CreateLevel{Registry: r}.Execute(ctx, member(), levelservice.CreateLevelCommand{
		Key: "epic", Shape: domain.ItemTask, Name: "Secret plan", Icon: "layers", Children: []string{"task"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.rows) != 4 || len(*log) != 4 || len(*entries) != 1 {
		t.Fatalf("rows %d, changes %d, audit %d; want 4, 4, 1", len(store.rows), len(*log), len(*entries))
	}
	last := (*log)[3]
	if last.EntityID != made.ID || last.Op != changelog.Upsert || last.Entity != levelservice.Target || last.Payload["rank_key"] != made.Rank {
		t.Errorf("the created level's change: %+v", last)
	}
	if _, ranked := last.Payload["rank"]; ranked {
		t.Error("the change record carries a reader's rank")
	}
	entry := (*entries)[0]
	if entry.Action != levelservice.CreatedAction || entry.TargetID != made.ID || entry.Outcome != audit.OutcomeSuccess {
		t.Errorf("the audit entry: %+v", entry)
	}
	name, _ := entry.Changes["name"].(map[string]any)
	if name["changed"] != true || name["to"] != nil {
		t.Errorf("the name reached the trail as %v", entry.Changes["name"])
	}
	if key, _ := entry.Changes["key"].(map[string]any); key["to"] != "epic" {
		t.Errorf("the key reached the trail as %v", entry.Changes["key"])
	}
}

func TestCreatingALevelIsRefused(t *testing.T) {
	unknownHub := shared.MustParseID("018f0000-0000-7000-8000-0000000000ff")
	for _, tc := range []struct {
		name string
		edit func(*levelservice.Registry)
		cmd  levelservice.CreateLevelCommand
		code string
	}{
		{"without a floor", func(r *levelservice.Registry) { r.Floor = nil }, levelservice.CreateLevelCommand{}, "levels.release_incomplete"},
		{"before the floor reached the migration", func(r *levelservice.Registry) { r.Floor = closedFloor{} }, levelservice.CreateLevelCommand{}, "levels.release_incomplete"},
		{"without a gate migration", func(r *levelservice.Registry) { r.GateMigration = 0 }, levelservice.CreateLevelCommand{}, "levels.release_incomplete"},
		{"at a hub that does not exist", nil, levelservice.CreateLevelCommand{Hub: unknownHub}, "levels.hub_unknown"},
		{"at a hub nobody can find", func(r *levelservice.Registry) { r.Hubs = nil }, levelservice.CreateLevelCommand{Hub: hubA}, "levels.hub_unknown"},
		{"with a key taken", nil, levelservice.CreateLevelCommand{Key: "story"}, "levels.key_taken"},
		{"with a child that does not exist", nil, levelservice.CreateLevelCommand{Children: []string{"saga"}}, "levels.unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, r := epicOverStory(t)
			ctx := context.Background()
			if tc.edit != nil {
				tc.edit(&r)
			}
			cmd := tc.cmd
			if cmd.Key == "" {
				cmd.Key = "theme"
			}
			cmd.Shape, cmd.Name, cmd.Icon = domain.ItemTask, "Theme", "layers"
			before := len(store.rows)
			if _, err := (levelservice.CreateLevel{Registry: r}).Execute(ctx, member(), cmd); !refused(err, tc.code) {
				t.Fatalf("got %v, want %s", err, tc.code)
			}
			if len(store.rows) != before {
				t.Error("a refused create wrote a level")
			}
		})
	}
}

// A hub's own level is listed only with its hub, and only to a reader who may read that hub.
func TestAHubsOwnLevelIsListedToItsReaders(t *testing.T) {
	ctx := context.Background()
	_, r := epicOverStory(t)
	if _, err := (levelservice.CreateLevel{Registry: r}).Execute(ctx, member(), levelservice.CreateLevelCommand{
		Key: "theme", Shape: domain.ItemTask, Name: "Theme", Icon: "layers", Hub: hubA,
	}); err != nil {
		t.Fatal(err)
	}
	keys := func(r levelservice.Registry, hub shared.ID) []string {
		page, err := levelservice.ListLevels{Registry: r}.Execute(ctx, member(), levelservice.ListLevelsQuery{Hub: hub})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, l := range page.Levels {
			out = append(out, l.Level.Key)
		}
		return out
	}
	if got := keys(r, ""); slices.Contains(got, "theme") {
		t.Errorf("without its hub: %v", got)
	}
	if got := keys(r, hubA); !slices.Contains(got, "theme") || len(got) != 6 {
		t.Errorf("with its hub: %v", got)
	}
	r.Visibility = hidden{}
	if got := keys(r, hubA); slices.Contains(got, "theme") {
		t.Errorf("to a reader who may not read the hub: %v", got)
	}
	// The theme stands at the top, above the workspace's epic: neither the epic's rank nor its
	// position leaves a gap for it, so a reader outside the hub learns nothing of it.
	r.Visibility = nil
	page, err := levelservice.ListLevels{Registry: r}.Execute(ctx, member(), levelservice.ListLevelsQuery{})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range page.Levels {
		if l.Level.Key == "epic" && (l.Rank != 0 || l.Placed != 0) {
			t.Errorf("the epic's rank %d and position %d, want 0 and 0", l.Rank, l.Placed)
		}
	}
	if _, err := (levelservice.CreateLevel{Registry: r}).Execute(ctx, member(), levelservice.CreateLevelCommand{
		Key: "theme", Shape: domain.ItemTask, Name: "Theme", Icon: "layers",
	}); !refused(err, "levels.key_taken_in_hub") {
		t.Errorf("a workspace level with the hub's key: %v", err)
	}
	reader := member()
	reader.Scopes = []string{"workspace:manage"}
	if _, err := (levelservice.ListLevels{Registry: r}).Execute(ctx, reader, levelservice.ListLevelsQuery{}); err == nil {
		t.Error("a token without items:read read the levels")
	}
}

// A level's listed position is the number its change counts, whichever hub the list was asked
// for: each level of a hub's list, its listed position sent back unchanged, stays where it is.
func TestAListedPositionSentBackLeavesTheLevelInPlace(t *testing.T) {
	ctx := context.Background()
	_, r := epicOverStory(t)
	if _, err := (levelservice.CreateLevel{Registry: r}).Execute(ctx, member(), levelservice.CreateLevelCommand{
		Key: "feature", Shape: domain.ItemTask, Name: "Feature", Icon: "layers", Hub: hubA, Position: 1,
	}); err != nil {
		t.Fatal(err)
	}
	order := func() []string {
		page, err := levelservice.ListLevels{Registry: r}.Execute(ctx, member(), levelservice.ListLevelsQuery{Hub: hubA})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, l := range page.Levels {
			out = append(out, l.Level.Key)
		}
		return out
	}
	before := order()
	if !slices.Equal(before[:3], []string{"epic", "feature", "story"}) {
		t.Fatalf("the hub's list: %v", before)
	}
	page, err := levelservice.ListLevels{Registry: r}.Execute(ctx, member(), levelservice.ListLevelsQuery{Hub: hubA})
	if err != nil {
		t.Fatal(err)
	}
	for _, listed := range page.Levels {
		at := listed.Placed
		if _, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
			Key: listed.Level.Key, Change: domain.LevelChange{Position: &at}, ExpectedVersion: listed.Level.Version,
		}); err != nil {
			t.Errorf("%s sent back at %d: %v", listed.Level.Key, at, err)
			continue
		}
		if after := order(); !slices.Equal(after, before) {
			t.Errorf("%s sent back at %d moved the order to %v, from %v", listed.Level.Key, at, after, before)
		}
	}
}

// An archive is refused while a ladder names the level; one that goes through is audited as an
// archive and drops the level from the levels in use; bringing it back is held to the bound.
func TestArchivingAndBringingBackALevel(t *testing.T) {
	ctx := context.Background()
	store, _ := epicOverStory(t)
	r, log, entries := recorded(store)
	ladders := laddered{memoryLevels: store, inLadder: map[string]bool{"epic": true}}
	r.Levels = ladders
	yes, no := true, false
	change := levelservice.ChangeLevel{Registry: r}
	if _, err := change.Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Archived: &yes},
	}); !refused(err, "levels.in_ladder") {
		t.Fatalf("an archive of a level in a ladder: %v", err)
	}
	if len(*log) != 0 || len(*entries) != 0 {
		t.Fatal("a refused archive was recorded")
	}

	ladders.inLadder["epic"] = false
	archived, err := change.Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Archived: &yes}, ExpectedVersion: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !archived.Archived() || archived.Version != 2 || len(*entries) != 1 || (*entries)[0].Action != levelservice.ArchivedAction {
		t.Fatalf("the archive: %+v, audit %+v", archived, *entries)
	}
	page, _ := levelservice.ListLevels{Registry: r}.Execute(ctx, member(), levelservice.ListLevelsQuery{})
	if len(page.Levels) != 4 {
		t.Errorf("the archived level is still listed: %d levels", len(page.Levels))
	}
	page, _ = levelservice.ListLevels{Registry: r}.Execute(ctx, member(), levelservice.ListLevelsQuery{IncludeArchived: true})
	if len(page.Levels) != 5 {
		t.Errorf("include_archived lists %d levels", len(page.Levels))
	}

	if _, err := change.Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Archived: &no}, ExpectedVersion: 1,
	}); !refused(err, "levels.version_conflict") {
		t.Errorf("a stale version: %v", err)
	}
	if _, err := (levelservice.CreateLevel{Registry: r}).Execute(ctx, member(), levelservice.CreateLevelCommand{
		Key: "theme", Shape: domain.ItemTask, Name: "Theme", Icon: "layers",
	}); err != nil {
		t.Fatal(err)
	}
	r.Settings = boundSettings{maximum: 5}
	if _, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Archived: &no},
	}); !refused(err, "levels.bound") {
		t.Errorf("bringing back a sixth level under a bound of five: %v", err)
	}
	r.Settings = boundSettings{maximum: 6}
	if back, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Archived: &no},
	}); err != nil || back.Archived() {
		t.Errorf("bringing it back under a bound of six: %+v, %v", back, err)
	}
}

func TestAChangeOfChildrenIsHeldToTheRank(t *testing.T) {
	ctx := context.Background()
	_, r := epicOverStory(t)
	for _, tc := range []struct {
		children []string
		code     string
	}{
		{[]string{"saga"}, "levels.unknown"},
		{[]string{"epic"}, "levels.rank_order"},
	} {
		children := tc.children
		if _, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
			Key: "story", Change: domain.LevelChange{Children: &children},
		}); !refused(err, tc.code) {
			t.Errorf("children %v: %v, want %s", tc.children, err, tc.code)
		}
	}
	children := []string{"task"}
	if changed, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "story", Change: domain.LevelChange{Children: &children},
	}); err != nil || !slices.Equal(changed.Children, children) {
		t.Errorf("a child ranked below: %+v, %v", changed, err)
	}
	if _, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "saga", Change: domain.LevelChange{Children: &children},
	}); !refused(err, "levels.not_found") {
		t.Errorf("an unknown level: %v", err)
	}
}

// A system level's first change gives a workspace without rows its three rows: the two it does not
// change reach offline clients unaudited, the changed one is audited.
func TestASystemLevelsFirstChangeWritesTheSystemRows(t *testing.T) {
	ctx := context.Background()
	store := &memoryLevels{}
	r, log, entries := recorded(store)
	name := "Ticket"
	changed, err := levelservice.ChangeLevel{Registry: r}.Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "task", Change: domain.LevelChange{Name: &name},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.rows) != 3 || changed.Name != name || changed.Version != 2 || changed.ID.IsZero() {
		t.Fatalf("rows %d, changed %+v", len(store.rows), changed)
	}
	if len(*log) != 3 || len(*entries) != 1 || (*entries)[0].Action != levelservice.ChangedAction {
		t.Fatalf("changes %d, audit %+v", len(*log), *entries)
	}
	if stored, _ := store.Find(ctx, "task"); stored.Name != name {
		t.Errorf("the stored row is named %q", stored.Name)
	}
	if _, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "task", Change: domain.LevelChange{Name: &name},
	}); err != nil || len(*log) != 3 {
		t.Errorf("a change that changes nothing was recorded: %v, %d changes", err, len(*log))
	}
}

func TestDeletingALevel(t *testing.T) {
	ctx := context.Background()
	store, _ := epicOverStory(t)
	r, log, entries := recorded(store)
	store.inUse = map[string]bool{"story": true}
	del := levelservice.DeleteLevel{Registry: r}
	for key, code := range map[string]string{
		"task": "levels.system_not_deletable", "story": "levels.in_use", "saga": "levels.not_found",
	} {
		if err := del.Execute(ctx, member(), key); !refused(err, code) {
			t.Errorf("deleting %s: %v, want %s", key, err, code)
		}
	}
	if len(*log) != 0 || len(*entries) != 0 {
		t.Fatal("a refused delete was recorded")
	}
	epic, _ := store.Find(ctx, "epic")
	if err := del.Execute(ctx, member(), "epic"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Find(ctx, "epic"); err == nil {
		t.Error("the level is still stored")
	}
	if len(*log) != 1 || (*log)[0].Op != changelog.Delete || (*log)[0].EntityID != epic.ID || (*log)[0].Payload != nil {
		t.Errorf("the change: %+v", *log)
	}
	if len(*entries) != 1 || (*entries)[0].Action != levelservice.DeletedAction || (*entries)[0].TargetID != epic.ID {
		t.Errorf("the audit: %+v", *entries)
	}
}

// The handlers read the contract's fields: what is sent, typed, and nothing else.
func TestTheHandlersReadTheContractsFields(t *testing.T) {
	ctx := context.Background()
	store, r := epicOverStory(t)
	create := levelservice.CreateLevel{Registry: r}.Descriptor().Handler
	out, err := create.Invoke(ctx, member(), usecase.Input{
		"key": "theme", "shape": "TASK", "name": "Theme", "plural_name": "Themes", "icon": "layers",
		"hub_id": hubA.String(), "children": []any{"task"}, "standalone": true, "nests": float64(2),
		"translations": map[string]any{"de": map[string]any{"name": "Thema", "plural_name": "Themen"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out["key"] != "theme" || out["hub_id"] != hubA.String() || out["plural_name"] != "Themes" ||
		out["nests"] != 2 || out["standalone"] != true || out["archived"] != false {
		t.Errorf("the created level: %v", out)
	}
	if de := out["translations"].(map[string]any)["de"].(map[string]any); de["name"] != "Thema" || de["plural_name"] != "Themen" {
		t.Errorf("the translations: %v", out["translations"])
	}
	if _, ranked := out["rank"]; ranked {
		t.Error("a write answers a reader's rank")
	}
	for label, in := range map[string]usecase.Input{
		"translations not an object":  {"key": "a", "shape": "TASK", "name": "A", "icon": "x", "translations": "de"},
		"a translation not an object": {"key": "a", "shape": "TASK", "name": "A", "icon": "x", "translations": map[string]any{"de": "A"}},
	} {
		if _, err := create.Invoke(ctx, member(), in); !refused(err, "levels.name_malformed") {
			t.Errorf("%s: %v", label, err)
		}
	}
	if _, err := create.Invoke(ctx, member(), usecase.Input{"key": "a", "hub_id": "nope"}); !refused(err, "shared.id_malformed") {
		t.Errorf("a malformed hub: %v", err)
	}
	if _, err := create.Invoke(ctx, member(), usecase.Input{"key": "a", "children": float64(1)}); !refused(err, "usecase.field_type_invalid") {
		t.Errorf("children not a list: %v", err)
	}

	change := levelservice.ChangeLevel{Registry: r}.Descriptor().Handler
	out, err = change.Invoke(ctx, member(), usecase.Input{
		"key": "story", "name": "Saga", "children": []any{"task"}, "nests": float64(1), "standalone": true,
		"board": true, "translations": map[string]any{}, "expected_version": float64(1),
	})
	if err != nil {
		t.Fatal(err)
	}
	if out["name"] != "Saga" || out["nests"] != 1 || out["board"] != true || out["version"] != 2 {
		t.Errorf("the changed level: %v", out)
	}
	if stored, _ := store.Find(ctx, "story"); stored.Icon != "layers" {
		t.Errorf("a field not sent changed: icon %q", stored.Icon)
	}
	if _, err := change.Invoke(ctx, member(), usecase.Input{"key": "story", "translations": 1}); !refused(err, "levels.name_malformed") {
		t.Errorf("malformed translations: %v", err)
	}
	if _, err := change.Invoke(ctx, member(), usecase.Input{"key": "story", "children": float64(1)}); !refused(err, "usecase.field_type_invalid") {
		t.Errorf("children not a list: %v", err)
	}
	if _, err := change.Invoke(ctx, member(), usecase.Input{"key": "story"}); !refused(err, "levels.update_empty") {
		t.Errorf("nothing to change: %v", err)
	}

	preview := levelservice.PreviewLevelChange{Registry: r}.Descriptor().Handler
	out, err = preview.Invoke(ctx, member(), usecase.Input{"key": "epic", "position": float64(2), "archived": false})
	if err != nil || out["parents_broken"] != 1 || out["ladders_broken"] != 0 {
		t.Errorf("the preview: %v, %v", out, err)
	}
	if _, err := preview.Invoke(ctx, member(), usecase.Input{"key": "epic", "translations": 1}); !refused(err, "levels.name_malformed") {
		t.Errorf("a preview of malformed translations: %v", err)
	}

	list := levelservice.ListLevels{Registry: r}.Descriptor().Handler
	out, err = list.Invoke(ctx, member(), usecase.Input{"limit": float64(2), "hub_id": hubA.String()})
	if err != nil {
		t.Fatal(err)
	}
	page := out["page"].(map[string]any)
	data := out["data"].([]usecase.Output)
	if len(data) != 2 || page["has_more"] != true || page["next_cursor"] == nil || out["etag"] == "" || data[0]["rank"] != 0 {
		t.Errorf("the first page: %v", out)
	}
	out, _ = list.Invoke(ctx, member(), usecase.Input{"limit": float64(100), "hub_id": hubA.String()})
	if page := out["page"].(map[string]any); page["has_more"] != false || page["next_cursor"] != nil || len(out["data"].([]usecase.Output)) != 6 {
		t.Errorf("the one page: %v", out)
	}
	if _, err := list.Invoke(ctx, member(), usecase.Input{"hub_id": "nope"}); !refused(err, "shared.id_malformed") {
		t.Errorf("a malformed hub: %v", err)
	}

	del := levelservice.DeleteLevel{Registry: r}.Descriptor().Handler
	if _, err := del.Invoke(ctx, member(), usecase.Input{"key": "theme"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Find(ctx, "theme"); err == nil {
		t.Error("the handler left the level stored")
	}
}

// A create's and a move's position count the levels the writer sees - the workspace's and the
// level's own hub's - so another hub's own levels leave no gap and stay where they stand; the list
// answers each level's position as its change counts it.
func TestAPositionCountsOnlyTheLevelsTheWriterSees(t *testing.T) {
	ctx := context.Background()
	_, r := epicOverStory(t)
	create := func(key string, shape domain.ItemType, hub shared.ID, at int) error {
		_, err := (levelservice.CreateLevel{Registry: r}).Execute(ctx, member(), levelservice.CreateLevelCommand{
			Key: key, Shape: shape, Name: key, Icon: "layers", Hub: hub, Position: at,
		})
		return err
	}
	order := func(hub shared.ID) []string {
		page, err := levelservice.ListLevels{Registry: r}.Execute(ctx, member(), levelservice.ListLevelsQuery{Hub: hub})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for i, l := range page.Levels {
			// A workspace level's position counts the workspace's levels alone, as its change does.
			placed := 0
			for _, above := range page.Levels[:i] {
				if above.Level.HubID.IsZero() || above.Level.HubID == l.Level.HubID {
					placed++
				}
			}
			if l.Placed != placed || l.Rank != i {
				t.Errorf("%s stands %d in the list, rank %d, position %d, want %d", l.Level.Key, i, l.Rank, l.Placed, placed)
			}
			out = append(out, l.Level.Key)
		}
		return out
	}
	if err := create("theme", domain.ItemTask, hubA, 0); err != nil {
		t.Fatal(err)
	}
	if err := create("initiative", domain.ItemTask, "", 0); err != nil {
		t.Fatal(err)
	}
	if got := order(""); !slices.Equal(got[:3], []string{"initiative", "epic", "story"}) {
		t.Errorf("the workspace's order: %v", got)
	}
	if got := order(hubA); !slices.Equal(got[:3], []string{"theme", "initiative", "epic"}) {
		t.Errorf("hub A's order: %v", got)
	}
	down := 1
	if _, err := (levelservice.ChangeLevel{Registry: r}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
		Key: "initiative", Change: domain.LevelChange{Position: &down},
	}); err != nil {
		t.Fatal(err)
	}
	if got := order(hubA); !slices.Equal(got[:4], []string{"theme", "epic", "initiative", "story"}) {
		t.Errorf("hub A's order after the initiative moved down: %v", got)
	}
	// A refusal names no level the writer does not see: hub B's own work package stands above the
	// workspace's activity, where a new task-shaped level cannot go.
	if err := create("bundle", domain.ItemWorkPackage, hubB, 5); err != nil {
		t.Fatal(err)
	}
	for _, at := range []int{5, 6} {
		err := create("late", domain.ItemTask, "", at)
		var refusal *shared.Error
		if !errors.As(err, &refusal) {
			t.Fatalf("a task-shaped level at %d below the work packages: %v", at, err)
		}
		if at == 5 && refusal.DetailCode != "levels.order_hidden" {
			t.Errorf("just below hub B's work package: %s, want levels.order_hidden", refusal.DetailCode)
		}
		for name, key := range refusal.Params {
			if key == "bundle" {
				t.Errorf("at %d the refusal %s names hub B's level in %s", at, refusal.DetailCode, name)
			}
		}
	}
}
