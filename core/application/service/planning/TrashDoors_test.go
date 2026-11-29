// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package planning

import (
	"context"
	"errors"
	"testing"
	"time"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	trail "github.com/Jersyfi/hubtask/core/application/service/audit"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	setting "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// optionsStored is the settings store as the module gate reads it: Planning on at the workspace,
// and the options each place stores.
type optionsStored struct {
	at map[setting.Level]map[setting.Key]any
}

func (optionsStored) Above(context.Context, string) (setting.Layer, setting.Layer, error) {
	return setting.Layer{Level: setting.LevelInstance, Entries: map[setting.Key]setting.Entry{}},
		setting.Layer{Level: setting.LevelPlan, Entries: map[setting.Key]setting.Entry{}}, nil
}

func (o optionsStored) At(_ context.Context, places []settingrepo.Place, _ string) ([]settingrepo.Stored, error) {
	var out []settingrepo.Stored
	for _, place := range places {
		for key, value := range o.at[place.Level] {
			out = append(out, settingrepo.Stored{Place: place, Key: key, Entry: setting.Entry{Value: value}})
		}
	}
	return out, nil
}

func (optionsStored) Put(context.Context, shared.ID, settingrepo.Place, setting.Key, setting.Entry, time.Time) error {
	return errors.New("the gate writes nothing")
}

func (optionsStored) Remove(context.Context, settingrepo.Place, setting.Key) (bool, error) {
	return false, errors.New("the gate writes nothing")
}

func (optionsStored) HubsWithout(context.Context, setting.Key) ([]shared.ID, error) { return nil, nil }

func (optionsStored) PinHubs(context.Context, settingrepo.HubPin, time.Time) ([]shared.ID, error) {
	return nil, nil
}

func optionKey(ref module.OptionRef) setting.Key {
	option, _ := module.LookupOption(ref)
	return option.SettingKey()
}

// trashDoors is the registry with the module gate, its objects found as the composition root finds
// them: live by Find, in the trash by Trashed.
func trashDoors(t *testing.T, f fixture, sprints *sprintStore, releases *releaseStore, hub string, descriptors ...usecase.Descriptor) *usecase.Registry {
	t.Helper()
	stored := optionsStored{at: map[setting.Level]map[setting.Key]any{
		setting.LevelWorkspace: {
			module.Planning.SettingKey(): true,
			optionKey(module.Sprints):    module.ValueOn, optionKey(module.Releases): module.ValueOn,
		},
		setting.LevelHub: {optionKey(module.Sprints): hub, optionKey(module.Releases): hub},
	}}
	gate := settingservice.ModuleGate{
		Modules: settingservice.Modules{Settings: stored, Containers: containers{}, UnitOfWork: inline{}},
		Objects: map[string]settingservice.GateObject{
			"sprint_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
				found, err := sprints.Find(ctx, id)
				return found.CollectionID, err
			},
			"release_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
				found, err := releases.Find(ctx, id)
				return found.HubID, err
			},
		},
		Trashed: map[string]settingservice.GateObject{
			"sprint_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
				found, err := sprints.Trashed(ctx, id)
				return found.CollectionID, err
			},
			"release_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
				found, err := releases.Trashed(ctx, id)
				return found.HubID, err
			},
		},
	}
	registry, err := usecase.NewRegistry(gate.Wrap(nil), descriptors...)
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

// UC-PLN-07, UC-PLN-08: through the registry and the module gate, a member who writes entries
// brings a trashed sprint and a trashed release back where Sprints and Releases are in use; where
// the hub leaves them out, the restore is refused there.
func TestATrashedSprintAndReleaseAreRestoredThroughTheGate(t *testing.T) {
	for _, tc := range []struct {
		name, hub, want string
	}{
		{"in use", module.ValueOn, ""},
		{"out of use at the hub", module.ValueOff, module.OptionOffCode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, store := releaseFixture()
			sprints := f.planner.Sprints.(*sprintStore)
			ctx := context.Background()
			sprint := planSprint(t, f, "Sprint 1", "2026-11-02")
			release := planRelease(t, f, "2.4")
			if err := (DeleteSprint{Planner: f.planner}).Execute(ctx, actor(), sprint.ID); err != nil {
				t.Fatal(err)
			}
			if err := (DeleteRelease{Planner: f.planner}).Execute(ctx, actor(), release.ID); err != nil {
				t.Fatal(err)
			}
			doors := trashDoors(t, f, sprints, store, tc.hub,
				RestoreSprint{Planner: f.planner}.Descriptor(), RestoreRelease{Planner: f.planner}.Descriptor())
			for name, in := range map[string]usecase.Input{
				RestoreSprintName:  {"sprint_id": sprint.ID.String()},
				RestoreReleaseName: {"release_id": release.ID.String()},
			} {
				_, err := doors.Invoke(ctx, name, actor(), in)
				if got := detail(err); got != tc.want || (tc.want == "" && err != nil) {
					t.Errorf("%s: %v, want %q", name, err, tc.want)
				}
			}
			_, sprintBack := sprints.sprints[sprint.ID]
			_, releaseBack := store.releases[release.ID]
			if back := tc.want == ""; sprintBack != back || releaseBack != back {
				t.Errorf("sprint back %v, release back %v, want %v", sprintBack, releaseBack, back)
			}
		})
	}
}

// A trashed sprint's and release's history is not found through the registry and the gate, where
// Sprints and Releases are in use: the gate finds where they were, and the history's read leaves
// the trash out. The trail is not asked.
func TestATrashedSprintsAndReleasesHistoryIsNotFoundThroughTheGate(t *testing.T) {
	f, store := releaseFixture()
	sprints := f.planner.Sprints.(*sprintStore)
	ctx := context.Background()
	asked := &askedTrail{}
	objects := trail.ObjectHistory{Trail: asked}
	sprint := planSprint(t, f, "Sprint 1", "2026-11-02")
	release := planRelease(t, f, "2.4")
	if err := (DeleteSprint{Planner: f.planner}).Execute(ctx, actor(), sprint.ID); err != nil {
		t.Fatal(err)
	}
	if err := (DeleteRelease{Planner: f.planner}).Execute(ctx, actor(), release.ID); err != nil {
		t.Fatal(err)
	}
	doors := trashDoors(t, f, sprints, store, module.ValueOn,
		ListSprintHistory{Planner: f.planner, History: objects}.Descriptor(),
		ListReleaseHistory{Planner: f.planner, History: objects}.Descriptor())
	for name, in := range map[string]usecase.Input{
		ListSprintHistoryName:  {"sprint_id": sprint.ID.String()},
		ListReleaseHistoryName: {"release_id": release.ID.String()},
	} {
		if _, err := doors.Invoke(ctx, name, actor(), in); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s of a trashed object: %v, want not found", name, err)
		}
	}
	if len(asked.asked) != 0 {
		t.Errorf("the trail was asked %d times", len(asked.asked))
	}
}

// A restore writes: a member who reads the collection and the hub but lacks WRITE_ITEMS there
// brings back neither a sprint nor a release, and both stay in the trash.
func TestRestoringASprintOrAReleaseNeedsWriteItems(t *testing.T) {
	f, store := releaseFixture()
	sprints := f.planner.Sprints.(*sprintStore)
	ctx := context.Background()
	sprint := planSprint(t, f, "Sprint 1", "2026-11-02")
	release := planRelease(t, f, "2.4")
	if err := (DeleteSprint{Planner: f.planner}).Execute(ctx, actor(), sprint.ID); err != nil {
		t.Fatal(err)
	}
	if err := (DeleteRelease{Planner: f.planner}).Execute(ctx, actor(), release.ID); err != nil {
		t.Fatal(err)
	}
	f.gate.refuse = service.PermissionWriteItems
	if _, err := (RestoreSprint{Planner: f.planner}).Execute(ctx, actor(), sprint.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a reader restored a sprint: %v", err)
	}
	if _, err := (RestoreRelease{Planner: f.planner}).Execute(ctx, actor(), release.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a reader restored a release: %v", err)
	}
	if _, held := sprints.bin[sprint.ID]; !held {
		t.Error("the sprint left the trash")
	}
	if _, held := store.bin[release.ID]; !held {
		t.Error("the release left the trash")
	}
}
