// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package servicedesk

import (
	"context"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/servicedesk"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	workdomain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// PortalForms refuses a form that would bring a type to the portal of a collection leaving out
// Types and forms while the desk is on at its hub (UC-WRK-50 check 16): the option's write refuses
// leaving it out once a type reaches the portal, and this refuses the other order. It reads inside
// the caller's unit of work and authorises nothing (workflow.PortalNeed).
type PortalForms struct {
	Collections settingrepo.StoringCollections
	Containers  interface {
		Find(ctx context.Context, id shared.ID) (workdomain.Container, error)
	}
	// Modules answers the products on at a hub (setting.Modules).
	Modules interface {
		On(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) (module.Set, error)
	}
	Gate work.EntryGate
}

// RefuseLeftOut refuses module.needed where the type, with its form, is in the portal catalogue
// of a collection that stores Types and forms OFF and whose hub has the desk on.
func (p PortalForms) RefuseLeftOut(ctx context.Context, actor appshared.ActorContext, entryType workdomain.EntryType) error {
	types := []workdomain.EntryType{entryType}
	if p.Collections == nil || !domain.InCatalogue(domain.RequestCatalogue(types, nil, nil, ""), entryType.Key) {
		return nil
	}
	option, _ := module.LookupOption(module.TypesForms)
	leaving, err := p.Collections.CollectionsStoring(ctx, option.SettingKey(), module.ValueOff)
	if err != nil {
		return err
	}
	for _, id := range leaving {
		collection, err := p.Containers.Find(ctx, id)
		if err != nil {
			return err
		}
		offered, err := p.Gate.OfferedTaskTypes(ctx, collection)
		if err != nil {
			return err
		}
		if !domain.InCatalogue(domain.RequestCatalogue(types, offered, nil, ""), entryType.Key) {
			continue
		}
		on, err := p.Modules.On(ctx, actor, collection.ParentID)
		if err != nil {
			return err
		}
		if on.Has(module.ServiceDesk) {
			return shared.ErrConflict.WithDetail("module.needed").
				WithFields(shared.FieldError{Path: "/form/channels", Code: "module.needed"}).
				WithParams(map[string]string{
					"module": module.TypesForms.String(), "needed_by": module.OptionRef{Module: module.ServiceDesk}.String(),
				})
		}
	}
	return nil
}
