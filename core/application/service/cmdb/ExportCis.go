// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package cmdb

import (
	"context"
	"strconv"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/cmdb"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	ExportCisName = "ExportCis"

	// CIsExportedAction records a hub's objects leaving as a file: a bulk read, recorded as the
	// entries' export is (audit.md §2).
	CIsExportedAction audit.Action = "cmdb.cis_exported"

	// containerTarget is the hub an export reads, as the entries' export names it.
	containerTarget = "container"

	// exportPage is how many objects one read of the walk takes.
	exportPage = 500
)

// ExportCis answers every object of a hub, up to max_export_rows, for a file.
type ExportCis struct{ Inventory Inventory }

// Descriptor is the catalogue entry. No Module: exporting is the base's (P-03), so Assets off
// keeps nobody from the objects of a hub they read.
func (h ExportCis) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name: ExportCisName, Permission: service.PermissionRead,
		Summary: "Every object of a hub in the list's order, for a file: narrowed to an object type and its " +
			"descendants when one is given, merged duplicates left out, retired and disposed ones only when " +
			"asked. Bounded at max_export_rows; a result that reached the cap says so. Needs no product.",
		SideEffects: "Writes an audit entry, because an export is a bulk read. Changes nothing.",
		TokenScope:  cisRead, ReadOnly: true,
		Input: []usecase.Field{
			{Name: "hub_id", Kind: usecase.KindID, Required: true, Description: "The hub whose inventory it is."},
			{Name: "class_key", Kind: usecase.KindString, Description: "An object type; its descendants are included."},
			{Name: "include_retired", Kind: usecase.KindBool, Description: "Also the objects in the stages RETIRED and DISPOSED."},
		},
		Audit: usecase.AuditDeclaration{
			Action: CIsExportedAction, TargetType: containerTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{Exempt: cisExempt},
		Handler:  usecase.HandlerFunc(h.invoke),
	}
}

func (h ExportCis) invoke(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	hub, err := in.ID("hub_id")
	if err != nil {
		return nil, err
	}
	if err := h.Inventory.authorizeHub(ctx, actor, hub, false, CIsExportedAction, containerTarget, hub); err != nil {
		return nil, err
	}
	var rows []usecase.Output
	truncated := false
	err = h.Inventory.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.Inventory.hub(ctx, hub); err != nil {
			return err
		}
		classes, err := h.classesUnder(ctx, in.String("class_key"))
		if err != nil {
			return err
		}
		rows, truncated, err = h.walk(ctx, hub, classes, in.Bool("include_retired"))
		return err
	})
	if err != nil {
		return nil, err
	}
	now := h.Inventory.Clock.Now()
	if err := h.Inventory.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return h.Inventory.Audit.Append(ctx, audit.Entry{
			TenantID: actor.TenantID, OccurredAt: now, Action: CIsExportedAction,
			Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
			ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
			TargetType: containerTarget, TargetID: hub,
			Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
			Changes: audit.Changes(
				audit.Change{Field: "rows", Classification: audit.Open, To: strconv.Itoa(len(rows))},
				audit.Change{Field: "truncated", Classification: audit.Open, To: strconv.FormatBool(truncated)},
			),
		})
	}); err != nil {
		return nil, err
	}
	return usecase.Output{"generated_at": now.UTC(), "count": len(rows), "truncated": truncated, "rows": rows}, nil
}

// classesUnder names the object type and its descendants; none for no type.
func (h ExportCis) classesUnder(ctx context.Context, key string) ([]string, error) {
	if key == "" {
		return nil, nil
	}
	reg, err := h.Inventory.registry(ctx)
	if err != nil {
		return nil, err
	}
	if _, ok := reg.classes.Find(key); !ok {
		return nil, invalid("/class_key", "cmdb.class_unknown", "key", key)
	}
	var classes []string
	for _, c := range reg.classes.All() {
		if reg.classes.IsA(c.Key, key) {
			classes = append(classes, c.Key)
		}
	}
	return classes, nil
}

// walk reads the hub's objects page by page up to the cap; a further one kept says truncated.
func (h ExportCis) walk(ctx context.Context, hub shared.ID, classes []string, retired bool) ([]usecase.Output, bool, error) {
	rows := []usecase.Output{}
	var after shared.ID
	for {
		page, err := h.Inventory.Store.ListCIs(ctx, hub, classes, after, exportPage)
		if err != nil {
			return nil, false, err
		}
		for _, ci := range page {
			if !ci.MergedInto.IsZero() || (!retired && (ci.Stage == domain.StageRetired || ci.Stage == domain.StageDisposed)) {
				continue
			}
			if len(rows) == view.MaxExportRows {
				return rows, true, nil
			}
			rows = append(rows, CIOutput(ci, nil))
		}
		if len(page) < exportPage {
			return rows, false, nil
		}
		after = page[len(page)-1].ID
	}
}
