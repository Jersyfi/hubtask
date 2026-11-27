// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package worker

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/queue"
)

// A job without a workspace moves nothing: the entries it names exist only in one.
func TestALevelMoveWithoutATenantIsRefused(t *testing.T) {
	_, err := LevelMoving{}.Run(t.Context(), queue.Job{Kind: queue.KindLevelMove})
	if err == nil {
		t.Fatal("a level move without a tenant ran")
	}
}

// The moves a write queues come back out of the payload as they went in.
func TestALevelMovesStepsSurviveItsPayload(t *testing.T) {
	collection := shared.MustParseID("0192f000-0000-7000-8000-000000000901")
	steps := []queue.LevelMoveStep{{Collection: collection, Shape: "TASK", From: "story", To: "task", Board: true}}
	request := queue.LevelMove(shared.MustParseID("0192f000-0000-7000-8000-000000000900"), collection, steps)
	got := queue.LevelMoveSteps(request.Payload)
	if len(got) != 1 || got[0] != steps[0] {
		t.Errorf("read back %+v, want %+v", got, steps)
	}
	if request.Kind != queue.KindLevelMove || request.DedupeKey == "" {
		t.Errorf("request %+v", request)
	}
}

// A level removed again with another target is another job: the dedupe key names where the
// entries go, so the second change does not join the walk of the first.
func TestALevelMoveToAnotherTargetIsAnotherJob(t *testing.T) {
	tenant := shared.MustParseID("0192f000-0000-7000-8000-000000000900")
	collection := shared.MustParseID("0192f000-0000-7000-8000-000000000901")
	step := queue.LevelMoveStep{Collection: collection, Shape: "TASK", From: "story", To: "task"}
	first := queue.LevelMove(tenant, collection, []queue.LevelMoveStep{step})
	step.To = "feature"
	if again := queue.LevelMove(tenant, collection, []queue.LevelMoveStep{step}); again.DedupeKey == first.DedupeKey {
		t.Errorf("both moves share the key %q", first.DedupeKey)
	}
}
