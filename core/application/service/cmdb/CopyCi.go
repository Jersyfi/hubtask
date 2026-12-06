// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package cmdb

import (
	"context"
	"maps"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/cmdb"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const CopyCiName = "CopyCi"

// CopyCi makes a new object from one the caller reads, by hand as CreateCi does (contract §8).
type CopyCi struct{ Inventory Inventory }

// Descriptor is the catalogue entry.
func (h CopyCi) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: CopyCiName, Permission: service.PermissionWriteItems,
		Summary: "Makes a new object of an object's type in its hub by hand, with its name unless one is given " +
			"and the attributes no identifier rule of its type names; its identifying values and its relations " +
			"are not copied. An object the copy's identifiers already name is named instead. Needs READ on the " +
			"object and WRITE_ITEMS on the hub.",
		SideEffects: "Writes the CI, its identifiers and an audit entry.", TokenScope: cisWrite,
		Input: []usecase.Field{
			{Name: "ci_id", Kind: usecase.KindID, Required: true, Description: "The object to copy."},
			{Name: "name", Kind: usecase.KindString, Description: "The copy's name; the object's without."},
		},
		Audit: usecase.AuditDeclaration{Action: CICreatedAction, TargetType: ciTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("ci_id")
			if err != nil {
				return nil, err
			}
			source, err := h.Inventory.placeOf(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			if err := h.Inventory.authorizeHub(ctx, actor, source.HubID, false, CIReadAction, ciTarget, id); err != nil {
				return nil, err
			}
			item := domain.Item{Ref: "item-1", Class: source.Class, Name: source.Name, Attributes: maps.Clone(source.Attributes)}
			if name := in.String("name"); name != "" {
				item.Name = name
			}
			if err := h.Inventory.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				reg, err := h.Inventory.registry(ctx)
				if err != nil {
					return err
				}
				for _, rule := range reg.classes.Resolve(source.Class).Rules {
					for _, key := range rule.Attributes {
						delete(item.Attributes, key)
					}
				}
				return nil
			}); err != nil {
				return nil, err
			}
			ci, err := h.Inventory.makeByHand(ctx, actor, source.HubID, item)
			if err != nil {
				return nil, err
			}
			return CIOutput(ci, nil), nil
		}),
	})
}
