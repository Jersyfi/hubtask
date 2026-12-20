// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	domain "github.com/Jersyfi/hubtask/core/domain/model/jumble"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// A file a jumble entry lists is held by the jumble, which placing reads at the workspace (C-47);
// another file is not, and another workspace's question sees no entry of this one.
func TestAFileAJumbleEntryListsIsHeldByTheJumble(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	listed := boardUpload(ctx, t, tenantA, authorA)
	other := boardUpload(ctx, t, tenantA, authorA)
	seedJumbleEntry(ctx, t, tenantA, func(in *domain.NewEntryInput) {
		in.Attachments = []shared.ID{listed}
	})

	for name, tc := range map[string]struct {
		tenant shared.ID
		file   shared.ID
		want   bool
	}{
		"listed":                 {tenantA, listed, true},
		"not listed":             {tenantA, other, false},
		"from another workspace": {tenantB, listed, false},
	} {
		if err := read(ctx, t, tc.tenant, func(ctx context.Context) error {
			held, err := mediaRepo().HeldByJumble(ctx, tc.file)
			if err != nil || held != tc.want {
				t.Errorf("%s: held %v, %v; want %v", name, held, err, tc.want)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
}
