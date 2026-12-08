// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package goal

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
)

// placeSwitches is the settings store as the module gate reads it: the products each place stores.
type placeSwitches struct {
	at map[setting.Level]map[setting.Key]any
}

func (placeSwitches) Above(context.Context, string) (setting.Layer, setting.Layer, error) {
	return setting.Layer{Level: setting.LevelInstance, Entries: map[setting.Key]setting.Entry{}},
		setting.Layer{Level: setting.LevelPlan, Entries: map[setting.Key]setting.Entry{}}, nil
}

func (s placeSwitches) At(_ context.Context, places []settingrepo.Place, _ string) ([]settingrepo.Stored, error) {
	var out []settingrepo.Stored
	for _, place := range places {
		for key, value := range s.at[place.Level] {
			out = append(out, settingrepo.Stored{Place: place, Key: key, Entry: setting.Entry{Value: value}})
		}
	}
	return out, nil
}

func (placeSwitches) Put(context.Context, shared.ID, settingrepo.Place, setting.Key, setting.Entry, time.Time) error {
	return errors.New("the gate writes nothing")
}

func (placeSwitches) Remove(context.Context, settingrepo.Place, setting.Key) (bool, error) {
	return false, errors.New("the gate writes nothing")
}

func (placeSwitches) HubsWithout(context.Context, setting.Key) ([]shared.ID, error) { return nil, nil }

func (placeSwitches) PinHubs(context.Context, settingrepo.HubPin, time.Time) ([]shared.ID, error) {
	return nil, nil
}

// trashDoors is the registry with the module gate, goals and dashboards found as the composition
// root finds them: live by Goal and Dashboard, in the trash by TrashedGoal and TrashedDashboard.
func trashDoors(t *testing.T, s Steward, store *memory, atHub map[setting.Key]any, descriptors ...usecase.Descriptor) *usecase.Registry {
	t.Helper()
	stored := placeSwitches{at: map[setting.Level]map[setting.Key]any{
		setting.LevelWorkspace: {module.Goals.SettingKey(): true, module.Insight.SettingKey(): true},
		setting.LevelHub:       atHub,
	}}
	gate := settingservice.ModuleGate{
		Modules: settingservice.Modules{Settings: stored, Containers: hubs{}, UnitOfWork: inline{}},
		Objects: map[string]settingservice.GateObject{
			"goal_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
				found, err := store.Goal(ctx, id)
				return found.HubID, err
			},
			"dashboard_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
				found, err := store.Dashboard(ctx, id)
				return found.HubID, err
			},
		},
		Trashed: map[string]settingservice.GateObject{
			"goal_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
				found, err := store.TrashedGoal(ctx, id)
				return found.HubID, err
			},
			"dashboard_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
				found, err := store.TrashedDashboard(ctx, id)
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

// UC-INS-21 check 3: a trashed goal and a trashed dashboard are judged at their hub through the
// registry and the module gate, so neither comes back where its hub has Goals or Insight off.
func TestARestoreIsRefusedWhereItsHubHasTheProductOff(t *testing.T) {
	for _, tc := range []struct {
		name  string
		atHub map[setting.Key]any
		goal  string
		board string
	}{
		{"both on", map[setting.Key]any{}, "", ""},
		{"Goals off at the hub", map[setting.Key]any{module.Goals.SettingKey(): false}, module.OffCode, ""},
		{"Insight off at the hub", map[setting.Key]any{module.Insight.SettingKey(): false}, "", module.OffCode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, _ := newSteward(t)
			goal := trashed(t, s, hubA)
			board := ok(t, CreateDashboard{s}.Descriptor(), ana, usecase.Input{"name": "Mine", "hub_id": hubA.String()}).String("id")
			ok(t, DeleteDashboard{s}.Descriptor(), ana, usecase.Input{"dashboard_id": board, "expected_version": 1})
			doors := trashDoors(t, s, store, tc.atHub, RestoreGoal{s}.Descriptor(), RestoreDashboard{s}.Descriptor())

			for _, c := range []struct {
				name, field, id, want string
				held                  func() bool
			}{
				{RestoreGoalName, "goal_id", goal, tc.goal, func() bool { _, held := store.trashed[shared.MustParseID(goal)]; return held }},
				{RestoreDashboardName, "dashboard_id", board, tc.board, func() bool {
					_, held := store.trashedDashboards[shared.MustParseID(board)]
					return held
				}},
			} {
				_, err := doors.Invoke(context.Background(), c.name, as(ana), usecase.Input{c.field: c.id})
				if code(err) != c.want || (c.want == "" && err != nil) {
					t.Errorf("%s: %v, want %q", c.name, err, c.want)
				}
				if held := c.held(); held != (c.want != "") {
					t.Errorf("%s: still in the trash %v, want %v", c.name, held, c.want != "")
				}
			}
		})
	}
}

// A trashed goal's and dashboard's history is judged at its hub as well: refused where the hub
// has the product off, and not found where it is on, without asking the trail. An empty want is
// not found.
func TestATrashedGoalsHistoryIsJudgedAtItsHub(t *testing.T) {
	for _, tc := range []struct {
		name  string
		atHub map[setting.Key]any
		goal  string
		board string
	}{
		{"both on", map[setting.Key]any{}, "", ""},
		{"Goals off at the hub", map[setting.Key]any{module.Goals.SettingKey(): false}, module.OffCode, ""},
		{"Insight off at the hub", map[setting.Key]any{module.Insight.SettingKey(): false}, "", module.OffCode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, _, _ := newSteward(t)
			goal := trashed(t, s, hubA)
			board := ok(t, CreateDashboard{s}.Descriptor(), ana, usecase.Input{"name": "Mine", "hub_id": hubA.String()}).String("id")
			ok(t, DeleteDashboard{s}.Descriptor(), ana, usecase.Input{"dashboard_id": board, "expected_version": 1})
			asked := &askedTrail{}
			objects := trail.ObjectHistory{Trail: asked}
			doors := trashDoors(t, s, store, tc.atHub,
				ListGoalHistory{Steward: s, History: objects}.Descriptor(), ListDashboardHistory{Steward: s, History: objects}.Descriptor())
			for name, c := range map[string]struct{ field, id, want string }{
				ListGoalHistoryName:      {"goal_id", goal, tc.goal},
				ListDashboardHistoryName: {"dashboard_id", board, tc.board},
			} {
				_, err := doors.Invoke(context.Background(), name, as(ana), usecase.Input{c.field: c.id})
				if code(err) != c.want && (c.want != "" || !errors.Is(err, shared.ErrNotFound)) {
					t.Errorf("%s: %v, want %q", name, err, c.want)
				}
			}
			if len(asked.asked) != 0 {
				t.Errorf("the trail was asked %d times", len(asked.asked))
			}
		})
	}
}
