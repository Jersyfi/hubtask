// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package servicedesk

import (
	"context"
	"errors"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	setting "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

var portalHub = shared.MustParseID("01936f2a-7c1e-7000-8000-0000000005f9")

// leavingOut answers the collections that store an option OFF, and counts how often it is asked.
type leavingOut struct {
	ids   []shared.ID
	asked *int
}

func (l leavingOut) CollectionsStoring(_ context.Context, key setting.Key, value string) ([]shared.ID, error) {
	*l.asked++
	if option, _ := module.LookupOption(module.TypesForms); key != option.SettingKey() || value != module.ValueOff {
		return nil, errors.New("asked for another setting")
	}
	return l.ids, nil
}

// collectionsOf answers every identifier as a collection of portalHub.
type collectionsOf struct{}

func (collectionsOf) Find(_ context.Context, id shared.ID) (work.Container, error) {
	return work.Container{ID: id, TenantID: tenantID, Type: work.ContainerCollection, ParentID: portalHub}, nil
}

// productsOn answers the products on at portalHub.
type productsOn module.Set

func (p productsOn) On(_ context.Context, _ appshared.ActorContext, hubID shared.ID) (module.Set, error) {
	if hubID != portalHub {
		return nil, errors.New("asked at another hub")
	}
	return module.Set(p), nil
}

// UC-WRK-50 check 16 from the form's side: a type given a portal channel is refused module.needed
// where a collection leaving out Types and forms would offer it there while the desk is on at its
// hub - and nowhere else.
func TestAPortalChannelIsRefusedWhereACollectionLeavesOutTypesAndForms(t *testing.T) {
	ctx := context.Background()
	typed := func(rules ...work.FormChannelRule) work.EntryType {
		return work.EntryType{Key: "incident", Level: work.ItemTask, Name: "Incident", Form: work.Form{Channels: rules}}
	}
	portal := work.FormChannelRule{Channel: work.ChannelPortal}
	desk := productsOn{module.Workflows, module.ServiceDesk}
	for _, c := range []struct {
		name      string
		entryType work.EntryType
		leaving   []shared.ID
		on        productsOn
		want      string
		asked     bool
	}{
		{"a type through the portal", typed(portal), []shared.ID{collection}, desk, "module.needed", true},
		{"no collection leaves it out", typed(portal), nil, desk, "", true},
		{"the desk is off at the hub", typed(portal), []shared.ID{collection}, productsOn{module.Workflows}, "", true},
		{"a type through mail alone", typed(work.FormChannelRule{Channel: work.ChannelMail}), []shared.ID{collection}, desk, "", false},
		{"a type whose portal is closed", typed(work.FormChannelRule{Channel: work.ChannelPortal, Closed: true}), []shared.ID{collection}, desk, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			asked := 0
			forms := PortalForms{
				Collections: leavingOut{ids: c.leaving, asked: &asked}, Containers: collectionsOf{}, Modules: c.on,
			}
			err := forms.RefuseLeftOut(ctx, appshared.ActorContext{TenantID: tenantID}, c.entryType)
			var refusal *shared.Error
			switch {
			case c.want == "" && err != nil:
				t.Errorf("refused: %v", err)
			case c.want != "" && (!errors.As(err, &refusal) || refusal.DetailCode != c.want):
				t.Errorf("RefuseLeftOut = %v, want %s", err, c.want)
			case c.want != "" && (refusal.Params["module"] != module.TypesForms.String() ||
				refusal.Params["needed_by"] != (module.OptionRef{Module: module.ServiceDesk}).String()):
				t.Errorf("the refusal names %v, want Types and forms needed by the desk", refusal.Params)
			}
			if (asked > 0) != c.asked {
				t.Errorf("the collections were asked %d times; a type outside the portal asks none", asked)
			}
		})
	}
}
