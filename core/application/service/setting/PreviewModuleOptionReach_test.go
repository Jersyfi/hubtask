// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting_test

import (
	"context"
	"testing"

	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

type countedPeople struct{ asked []shared.ID }

func (p *countedPeople) PeopleReaching(_ context.Context, hubID shared.ID) (int, error) {
	p.asked = append(p.asked, hubID)
	return 7, nil
}

type ownLevelObjects struct{}

func (ownLevelObjects) CountOptionReach(_ context.Context, ref module.OptionRef, hubID, _ shared.ID) (map[string]int, error) {
	if ref != module.OwnLevels {
		return map[string]int{}, nil
	}
	if hubID.IsZero() {
		return map[string]int{"levels": 3, "entries": 40}, nil
	}
	return map[string]int{"levels": 1, "entries": 12}, nil
}

// UC-WRK-50 check 8, *Hide <option>*: the preview counts the people reaching a place and the
// objects the option holds there while it is in use, nothing where it is out of use already, and
// refuses an option it does not know and a collection for an option chosen per hub.
func TestThePreviewCountsWhatHidingAnOptionHides(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	people := &countedPeople{}
	preview := settingservice.PreviewModuleOptionReach{Modules: modules, People: people, Objects: ownLevelObjects{}}

	reach, err := preview.Execute(ctx, actor(), module.OwnLevels, hub, "")
	if err != nil {
		t.Fatal(err)
	}
	if reach.On || reach.People != 0 || len(reach.Objects) != 0 {
		t.Errorf("a hub not using own levels counts %+v, want nothing", reach)
	}
	store.rows[hubAt] = map[domain.Key]domain.Entry{ownLevelsKey: {Value: module.ValueOn, Hold: domain.HoldSet}}
	out, err := preview.Descriptor().Handler.Invoke(ctx, actor(), usecase.Input{
		"module": "WORKFLOWS", "option": "own_levels", "hub_id": hub.String(),
	})
	if err != nil {
		t.Fatal(err)
	}
	objects := out["objects"].([]usecase.Output)
	if out["on"] != true || out["people"] != 7 || len(objects) != 2 || objects[0]["kind"] != "entries" ||
		objects[0]["count"] != 12 || objects[1]["kind"] != "levels" || objects[1]["count"] != 1 {
		t.Errorf("the hub's preview reads %v", out)
	}
	if len(people.asked) != 1 || people.asked[0] != hub {
		t.Errorf("the people were counted for %v, want the hub", people.asked)
	}
	if reach, err = preview.Execute(ctx, actor(), module.OwnLevels, "", ""); err != nil || !reach.On || reach.Objects["levels"] != 3 {
		t.Errorf("the workspace's preview = %+v, %v", reach, err)
	}

	if _, err := preview.Execute(ctx, actor(), module.OptionRef{Module: module.Workflows, Option: "nothing"}, "", ""); !refusedWith(err, module.OptionUnknownCode) {
		t.Errorf("an unknown option = %v, want %s", err, module.OptionUnknownCode)
	}
	if _, err := preview.Execute(ctx, actor(), module.OwnLevels, "", list); !refusedWith(err, module.OptionHubOnlyCode) {
		t.Errorf("a collection for own levels = %v, want %s", err, module.OptionHubOnlyCode)
	}
	modules.Authorizer = authorizer{refuse: true}
	refused := settingservice.PreviewModuleOptionReach{Modules: modules, People: people, Objects: ownLevelObjects{}}
	if _, err := refused.Execute(ctx, actor(), module.OwnLevels, hub, ""); err == nil {
		t.Error("a reader without the right was answered")
	}
}
