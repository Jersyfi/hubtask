// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package worker

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/port/queue"
)

// A job without a workspace places nothing: the boards it names exist only in one.
func TestABoardPlacementWithoutATenantIsRefused(t *testing.T) {
	_, err := BoardPlacing{}.Run(t.Context(), queue.Job{Kind: queue.KindBoardPlacement})
	if err == nil {
		t.Fatal("a placement without a tenant ran")
	}
}
