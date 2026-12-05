// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting_test

import (
	"context"
	"testing"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// bundlesAt answers the bundles each place's applied templates name, and where it was asked.
type bundlesAt struct {
	at    map[shared.ID]map[module.Key]string
	asked []shared.ID
}

func (b *bundlesAt) Bundles(_ context.Context, place shared.ID) (map[module.Key]string, error) {
	b.asked = append(b.asked, place)
	return b.at[place], nil
}

// ModuleState.bundle (contract §10): the template@version that switched a product on at the place
// it is read at; a product the template named but that is off there now names none.
func TestAModulesStateNamesTheBundleThatSwitchedItOnThere(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	hub := shared.MustParseID("018f0000-0000-7000-8000-0000000000d1")
	bundles := &bundlesAt{at: map[shared.ID]map[module.Key]string{
		hub: {module.Planning: "scrum@3", module.Time: "scrum@3"},
	}}
	modules.Bundles = bundles
	modules.Containers = everyHub{}
	store.rows[settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: tenant}] = map[domain.Key]domain.Entry{
		module.Planning.SettingKey(): {Value: true, Hold: domain.HoldSet},
		module.Time.SettingKey():     {Value: true, Hold: domain.HoldSet},
	}
	hubRow := settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}
	store.rows[hubRow] = map[domain.Key]domain.Entry{
		module.Planning.SettingKey(): {Value: true, Hold: domain.HoldSet},
		module.Time.SettingKey():     {Value: false, Hold: domain.HoldSet},
	}
	out, err := settingservice.ListModules{Modules: modules}.Descriptor().Handler.Invoke(ctx, actor(), usecase.Input{"hub_id": hub.String()})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]any{}
	for _, row := range out["modules"].([]usecase.Output) {
		bundle, has := row["bundle"]
		if !has {
			t.Fatalf("%v answers no bundle", row["module"])
		}
		seen[row["module"].(string)] = bundle
	}
	if seen[string(module.Planning)] != "scrum@3" {
		t.Errorf("Planning's bundle %v, want scrum@3", seen[string(module.Planning)])
	}
	if seen[string(module.Time)] != nil || seen[string(module.Knowledge)] != nil {
		t.Errorf("a product off, or on without a bundle, names %v and %v", seen[string(module.Time)], seen[string(module.Knowledge)])
	}
	if len(bundles.asked) != 1 || bundles.asked[0] != hub {
		t.Errorf("the bundles were asked at %v, want the hub once", bundles.asked)
	}
}
