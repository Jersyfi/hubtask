// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting_test

import (
	"context"
	"testing"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// UC-WRK-50 check 10: the administrator saves a product's standard set in one write; a hub using
// the product keeps what it had, and the set holds only what is allowed.
func TestTheStandardSetIsSavedWholeAndLeavesTheHubsUsingTheProduct(t *testing.T) {
	ctx := context.Background()
	modules, store, sink := fixture()
	workflowsOn(store)
	using := shared.MustParseID("018f0000-0000-7000-8000-000000000031")
	store.hubs = []shared.ID{using}
	save := settingservice.SetModuleStandardSet{Modules: modules}

	rows, err := save.Execute(ctx, actor(), module.Workflows, map[string]string{module.OwnLevels.Option: module.ValueOn})
	if err != nil {
		t.Fatal(err)
	}
	if row := optionRow(t, rows, module.OwnLevels); row.Resolution.Effective != module.ValueOn || row.Resolution.Source != domain.LevelWorkspace {
		t.Errorf("own levels after the save = %+v, want ON from the workspace", row)
	}
	if got := store.rows[settingrepo.Place{Level: domain.LevelHub, ScopeID: using}][ownLevelsKey].Value; got != module.ValueOff {
		t.Errorf("the hub using the product stores %v, want what it had, OFF", got)
	}
	if last := sink.entries[len(sink.entries)-1]; last.Action != settingservice.StandardSetChangedAction {
		t.Errorf("the trail's last entry is %s", last.Action)
	}

	refusals := []struct {
		name string
		set  map[string]string
		code string
	}{
		{"an option the product does not have", map[string]string{"nothing": module.ValueOn}, module.OptionUnknownCode},
		{"OFF, which is the allowance's", map[string]string{module.OwnLevels.Option: module.ValueOff}, module.OptionValueInvalidCode},
	}
	for _, refusal := range refusals {
		if _, err := save.Execute(ctx, actor(), module.Workflows, refusal.set); !refusedWith(err, refusal.code) {
			t.Errorf("%s = %v, want %s", refusal.name, err, refusal.code)
		}
	}
	store.rows[workspaceAt][ownLevelsKey] = domain.Entry{Value: module.ValueOff, Hold: domain.HoldSet}
	if _, err := save.Execute(ctx, actor(), module.Workflows, map[string]string{module.OwnLevels.Option: module.ValueOn}); !refusedWith(err, "setting.not_allowed") {
		t.Errorf("a set naming an option not allowed = %v, want setting.not_allowed", err)
	}
	store.rows[workspaceAt][ownLevelsKey] = domain.Entry{Value: module.ValueOn, Hold: domain.HoldSet}
	store.instance.Entries[ownLevelsKey] = domain.Entry{Value: module.ValueOn, Hold: domain.HoldLock}
	if _, err := save.Execute(ctx, actor(), module.Workflows, map[string]string{module.OwnLevels.Option: module.ValueAvailable}); !refusedWith(err, "setting.locked") {
		t.Errorf("a set under the installation's lock = %v, want setting.locked", err)
	}
}
