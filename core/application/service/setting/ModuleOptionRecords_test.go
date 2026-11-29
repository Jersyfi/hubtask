// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting_test

import (
	"context"
	"slices"
	"testing"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// typesFormsKey is where Types and forms is stored.
const typesFormsKey = domain.Key("module.workflows.types_forms")

// recordedPlaces names the place of each change recorded, in order, with what it is filed under.
func recordedPlaces(log *changes) (places, containers []shared.ID) {
	for _, change := range log.recorded {
		places = append(places, change.EntityID)
		containers = append(containers, change.ContainerID)
	}
	return places, containers
}

// collectionOptionsOnly fails where a collection's record carries an option a collection cannot
// store: contract §16 files there the collection-marked options alone.
func collectionOptionsOnly(t *testing.T, payload map[string]any) {
	t.Helper()
	for _, raw := range payload["modules"].([]any) {
		row := raw.(map[string]any)
		key, _ := module.Parse(row["module"].(string))
		var want []string
		for _, option := range key.Options() {
			if option.Collection {
				want = append(want, option.Key)
			}
		}
		var got []string
		for _, option := range row["options"].([]any) {
			got = append(got, option.(map[string]any)["option"].(string))
		}
		if !slices.Equal(got, want) {
			t.Errorf("a collection's record carries %s's options %v, want %v", key, got, want)
		}
	}
}

// Premise 123, contract §16: an option's write records the place it wrote - a workspace's also each
// hub it gave its value as its own - so every device holding the place reads its modules again; a
// collection's record is filed under the collection, naming its hub, with its collection-marked
// options alone.
func TestAnOptionsWriteIsRecordedWhereItWasWritten(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	using := shared.MustParseID("018f0000-0000-7000-8000-000000000011")
	store.hubs = []shared.ID{using}
	log := &changes{}
	modules.Changes, modules.HLC = log, hlc{}
	set := settingservice.SetModuleOption{Modules: modules}

	if _, err := set.Execute(ctx, actor(), switchOption(module.ValueOn, "", "")); err != nil {
		t.Fatal(err)
	}
	places, containers := recordedPlaces(log)
	if !slices.Equal(places, []shared.ID{tenant, using}) || !slices.Equal(containers, []shared.ID{"", using}) {
		t.Fatalf("a workspace's write recorded %v under %v, want the workspace's and the hub it kept", places, containers)
	}
	if log.recorded[0].Entity != settingservice.Entity || log.recorded[0].Op != changelog.Upsert {
		t.Errorf("the workspace's record is %+v", log.recorded[0])
	}

	log.recorded = nil
	if _, err := set.Execute(ctx, actor(), switchOption(module.ValueOn, hub, "")); err != nil {
		t.Fatal(err)
	}
	if places, containers = recordedPlaces(log); !slices.Equal(places, []shared.ID{hub}) || !slices.Equal(containers, []shared.ID{hub}) {
		t.Fatalf("a hub's write recorded %v under %v, want the hub's under it", places, containers)
	}
	if row := switchOf(t, log.recorded[0].Payload, module.Workflows); !optionOn(row, module.OwnLevels.Option) {
		t.Errorf("the hub's record says %v of the option it switched on", row)
	}

	log.recorded = nil
	store.rows[hubAt][typesFormsKey] = domain.Entry{Value: module.ValueOn, Hold: domain.HoldSet}
	modules.PortalTypes = portalTypes{}
	leaveOut := settingservice.SetModuleOptionCommand{Option: module.TypesForms, Value: module.ValueOff, CollectionID: list}
	if _, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), leaveOut); err != nil {
		t.Fatal(err)
	}
	if places, containers = recordedPlaces(log); !slices.Equal(places, []shared.ID{list}) || !slices.Equal(containers, []shared.ID{list}) {
		t.Fatalf("a collection's write recorded %v under %v, want the collection's under it", places, containers)
	}
	record := log.recorded[0].Payload
	if record["hub_id"] != hub.String() || record["collection_id"] != list.String() {
		t.Errorf("the collection's record names %v and %v, want its hub and itself", record["hub_id"], record["collection_id"])
	}
	collectionOptionsOnly(t, record)
	if row := switchOf(t, record, module.Workflows); optionOn(row, module.TypesForms.Option) {
		t.Errorf("the collection's record says %v of the option it left out", row)
	}
}

// Premise 123: a standard set's save records the workspace and each hub it kept as it was.
func TestAStandardSetIsRecordedForTheOtherDevices(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	using := shared.MustParseID("018f0000-0000-7000-8000-000000000011")
	store.hubs = []shared.ID{using}
	log := &changes{}
	modules.Changes, modules.HLC = log, hlc{}

	if _, err := (settingservice.SetModuleStandardSet{Modules: modules}).Execute(ctx, actor(), module.Workflows,
		map[string]string{module.OwnLevels.Option: module.ValueOn}); err != nil {
		t.Fatal(err)
	}
	if places, containers := recordedPlaces(log); !slices.Equal(places, []shared.ID{tenant, using}) ||
		!slices.Equal(containers, []shared.ID{"", using}) {
		t.Errorf("a standard set recorded %v under %v, want the workspace's and the hub it kept", places, containers)
	}
}

// Choice 299's proposal: a device starting from nothing is handed a collection's record only where
// the collection stores an option of its own; the rest answer as their hub.
func TestOnlyACollectionStoringAnOptionHasARecord(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	other := shared.MustParseID("018f0000-0000-7000-8000-000000000004")
	store.rows[settingrepo.Place{Level: domain.LevelCollection, ScopeID: list}] = map[domain.Key]domain.Entry{
		typesFormsKey: {Value: module.ValueOff, Hold: domain.HoldSet},
	}
	collections := []work.Container{
		{ID: list, TenantID: tenant, Type: work.ContainerCollection, ParentID: hub},
		{ID: other, TenantID: tenant, Type: work.ContainerCollection, ParentID: hub},
	}

	records, err := modules.CollectionRecords(ctx, actor(), collections)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[list] == nil {
		t.Fatalf("records for %v, want the collection storing an option alone", records)
	}
	if records[list]["collection_id"] != list.String() || records[list]["hub_id"] != hub.String() {
		t.Errorf("the record names %v and %v", records[list]["hub_id"], records[list]["collection_id"])
	}
	collectionOptionsOnly(t, records[list])
	if row := switchOf(t, records[list], module.Workflows); optionOn(row, module.TypesForms.Option) {
		t.Errorf("the record says %v of the option the collection left out", row)
	}
}

func optionOn(row map[string]any, key string) bool {
	for _, raw := range row["options"].([]any) {
		if option := raw.(map[string]any); option["option"] == key {
			on, _ := option["on"].(bool)
			return on
		}
	}
	return false
}
