// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package goal

import (
	"context"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const (
	CopyGoalName = "CopyGoal"

	// GoalCopiedAction records a goal set as another's copy; its source is named in the entry.
	GoalCopiedAction audit.Action = "goal.copied"
)

// CopyGoal sets a new goal from another one the caller reads (contract §8): its key results, not
// its check-ins or linked entries.
type CopyGoal struct{ Steward Steward }

// Descriptor is the catalogue entry.
func (h CopyGoal) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: CopyGoalName, Permission: service.PermissionWriteItems,
		Summary: "Sets a new goal beside a goal, in its hub and under its parent, for its period or the one " +
			"given, owned by the copier and without a status; its key results come along back at their start " +
			"unless left out, its check-ins and linked entries do not. Needs READ on the goal and what " +
			"setting a goal needs.",
		SideEffects: "Writes the goal and an audit entry.", TokenScope: itemsWrite,
		Input: []usecase.Field{
			{Name: "goal_id", Kind: usecase.KindID, Required: true, Description: "The goal to copy."},
			{Name: "period_id", Kind: usecase.KindID, Description: "The copy's period; the goal's without."},
			{Name: "title", Kind: usecase.KindString, Description: "The copy's title; the goal's without."},
			{Name: "with_key_results", Kind: usecase.KindBool, Description: "Whether the key results come along; true without."},
		},
		Audit: usecase.AuditDeclaration{Action: GoalCopiedAction},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			s := h.Steward
			id, err := in.ID("goal_id")
			if err != nil {
				return nil, err
			}
			source, err := s.readable(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			f := domain.GoalFields{
				PeriodID: source.PeriodID, HubID: source.HubID, ParentID: source.ParentID, Title: source.Title,
				Description: source.Description, Status: domain.StatusNone,
			}
			if f.PeriodID, err = optionalID(in, "period_id"); err != nil {
				return nil, err
			}
			if f.PeriodID.IsZero() {
				f.PeriodID = source.PeriodID
			}
			if title := in.String("title"); title != "" {
				f.Title = title
			}
			if with, given := in["with_key_results"].(bool); !given || with {
				for _, r := range source.KeyResults {
					r.ID, r.Current = s.IDs.NewID(), r.Start
					f.KeyResults = append(f.KeyResults, r)
				}
			}
			if f, err = domain.CheckGoal(f, s.Text); err != nil {
				return nil, err
			}
			return s.create(ctx, actor, f, GoalCopiedAction,
				audit.Change{Field: "source", Classification: audit.Open, To: source.ID.String()})
		}),
	}, goalTarget)
}
