// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package level_test

import (
	"context"
	"testing"

	levelservice "github.com/Jersyfi/hubtask/core/application/service/level"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Own levels gates a level of the workspace's own and a hub's (UC-WRK-47; contract §2): creating
// one through the gate, changing and deleting one in the use case at the level's own hub. A system
// level's names, icon and position need no option.
func TestOwnLevelsGatesTheWorkspacesOwnLevelsOnly(t *testing.T) {
	ctx := context.Background()
	store := &memoryLevels{}
	on := registry(store, options{})
	if _, err := (levelservice.CreateLevel{Registry: on}).Execute(ctx, member(), levelservice.CreateLevelCommand{
		Key: "epic", Shape: domain.ItemTask, Name: "Epic", Icon: "layers", Children: []string{"task"}, Standalone: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := (levelservice.CreateLevel{Registry: on}).Execute(ctx, member(), levelservice.CreateLevelCommand{
		Key: "theme", Shape: domain.ItemTask, Name: "Theme", Icon: "layers", Hub: hubA,
	}); err != nil {
		t.Fatal(err)
	}

	name := "Story"
	for label, opts := range map[string]levelservice.Options{
		"off at the workspace": options{off: map[shared.ID]bool{"": true}},
		"no answer":            nil,
	} {
		off := registry(store, opts)
		if _, err := (levelservice.ChangeLevel{Registry: off}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
			Key: "epic", Change: domain.LevelChange{Name: &name},
		}); !refused(err, module.OptionOffCode) {
			t.Errorf("%s: changing an own level: %v", label, err)
		}
		if err := (levelservice.DeleteLevel{Registry: off}).Execute(ctx, member(), "epic"); !refused(err, module.OptionOffCode) {
			t.Errorf("%s: deleting an own level: %v", label, err)
		}
		if _, err := (levelservice.ChangeLevel{Registry: off}).Execute(ctx, member(), levelservice.ChangeLevelCommand{
			Key: "task", Change: domain.LevelChange{Name: &name},
		}); err != nil {
			t.Errorf("%s: naming a system level: %v", label, err)
		}
	}

	offAtHub := registry(store, options{off: map[shared.ID]bool{hubA: true}})
	if err := (levelservice.DeleteLevel{Registry: offAtHub}).Execute(ctx, member(), "theme"); !refused(err, module.OptionOffCode) {
		t.Errorf("a hub's own level where its hub has Own levels off: %v", err)
	}
	if err := (levelservice.DeleteLevel{Registry: offAtHub}).Execute(ctx, member(), "epic"); err != nil {
		t.Errorf("the workspace's own level is judged at the workspace: %v", err)
	}
}

func TestTheLevelWritesDeclareOwnLevels(t *testing.T) {
	for _, descriptor := range []struct {
		name   string
		option module.OptionRef
	}{
		{levelservice.CreateLevel{}.Descriptor().Name, levelservice.CreateLevel{}.Descriptor().Option},
		{levelservice.DeleteLevel{}.Descriptor().Name, levelservice.DeleteLevel{}.Descriptor().Option},
	} {
		if descriptor.option != module.OwnLevels {
			t.Errorf("%s carries %v", descriptor.name, descriptor.option)
		}
	}
	if change := (levelservice.ChangeLevel{}).Descriptor(); change.Module != "" || !change.Option.IsZero() {
		t.Errorf("ChangeLevel is gated as a whole, which a system level's name is not")
	}
}
