// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package sync_test

import (
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/sync"
)

// The kinds' table: each kind the contract names is in the closed set, in the contract's order
// (api/openapi.yaml, SyncMutation.kind), and only the vocabulary's three name an entity.
func TestTheKindsAreTheContractsInItsOrder(t *testing.T) {
	want := []sync.MutationKind{
		"ITEM_CREATE", "ITEM_PATCH", "ITEM_DELETE", "SET_ADD", "SET_REMOVE", "MOVE", "COMMENT_ADD",
		"REMINDER_CREATE", "REMINDER_PATCH", "REMINDER_DELETE",
		"RECURRENCE_CREATE", "RECURRENCE_PATCH", "RECURRENCE_DELETE",
		"TEMPLATE_APPLY",
		"CONTAINER_CREATE", "CONTAINER_PATCH", "CONTAINER_DELETE",
		"LABEL_CREATE", "LABEL_PATCH", "LABEL_DELETE",
		"BUCKET_CREATE", "BUCKET_PATCH", "BUCKET_DELETE",
		"ENTITY_UPSERT", "ENTITY_PATCH", "ENTITY_DELETE",
		"PAGE_MOVE", "WHITEBOARD_MOVE", "CONTAINER_REORDER",
	}
	if got := sync.MutationKinds(); !slices.Equal(got, want) {
		t.Errorf("the closed set is %v, want %v", got, want)
	}
	for _, kind := range want {
		onEntity := kind == "ENTITY_UPSERT" || kind == "ENTITY_PATCH" || kind == "ENTITY_DELETE"
		if kind.OnEntity() != onEntity {
			t.Errorf("%s: names an entity %v, want %v", kind, kind.OnEntity(), onEntity)
		}
	}
}
