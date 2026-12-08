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

// LevelMoving is the job of queue.KindLevelMove: one batch of a removed level's entries moved to
// the level named, in the runner's transaction, so a run that fails leaves nothing and the next
// attempt starts where the last committed one ended. It repeats until every move is done.
type LevelMoving struct {
	Apply work.ApplyLadderChange
	Clock clock.Clock
}

var _ queue.Handler = LevelMoving{}

func (h LevelMoving) Run(ctx context.Context, job queue.Job) (queue.Result, error) {
	if job.TenantID.IsZero() {
		return queue.Result{}, shared.ErrInternal.WithDetail("structure.level_move_without_tenant")
	}
	// The system acting for the workspace, as BoardPlacing does: the change of the ladder was a
	// person's, the moves it owes are nobody's in particular.
	actor := appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: job.TenantID}
	layer, boards := queue.LevelMoveBoards(job.Payload)
	cmd := work.LevelMoveCommand{Moves: queue.LevelMoveSteps(job.Payload), Layer: layer, Boards: boards}
	done, err := h.Apply.Run(ctx, actor, cmd, h.Clock.Now())
	if err != nil {
		return queue.Result{}, err
	}
	return queue.Result{Repeat: !done}, nil
}
