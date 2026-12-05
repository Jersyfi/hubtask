// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package worker

import (
	"context"

	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/queue"
)

// BoardPlacing is the job of queue.KindBoardPlacement: one batch of a board's new level placed in
// the runner's transaction, so a run that fails leaves nothing and the next attempt starts where
// the last committed one ended. It repeats until the boards are placed.
type BoardPlacing struct {
	Placement work.BoardPlacement
	Clock     clock.Clock
}

var _ queue.Handler = BoardPlacing{}

func (h BoardPlacing) Run(ctx context.Context, job queue.Job) (queue.Result, error) {
	if job.TenantID.IsZero() {
		return queue.Result{}, shared.ErrInternal.WithDetail("structure.board_placement_without_tenant")
	}
	layer, _ := job.Payload["layer"].(string)
	cmd := work.BoardPlacementCommand{Layer: shared.ID(layer)}
	switch boards := job.Payload["collections"].(type) {
	case []any:
		for _, board := range boards {
			if id, ok := board.(string); ok {
				cmd.Collections = append(cmd.Collections, shared.ID(id))
			}
		}
	case []string:
		for _, id := range boards {
			cmd.Collections = append(cmd.Collections, shared.ID(id))
		}
	}
	// The system acting for the workspace: the change of level was a person's, the placement the
	// change owes is nobody's in particular.
	actor := appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: job.TenantID}
	done, err := h.Placement.Run(ctx, actor, cmd, h.Clock.Now())
	if err != nil {
		return queue.Result{}, err
	}
	return queue.Result{Repeat: !done}, nil
}
