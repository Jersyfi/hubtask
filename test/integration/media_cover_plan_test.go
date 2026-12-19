// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The seven statements that ask whether a page's image cover names a file, against
// page_image_cover_idx (migration 0478): each, as sqlc sends it, is planned as the application's
// role with sequential scans off, and reads the workspace's image covers once - a CTE that scans
// the index - rather than once per file. Under row level security `cover->>'key' = …` is no index
// condition (known-traps.md, "A function under row-level security"), so a per-file subquery would
// read every image cover of the workspace for every file.
func TestTheMediaStatementsReadTheImageCoversOnceThroughTheirIndex(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hub, _ := hubWithCollection(ctx, t, tenantA, authorA)
	for range 3 {
		if _, err := adminPool(ctx, t).Exec(ctx, `
			INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at, updated_by, updated_at, cover)
			VALUES ($1, $2, $3, 'Cover', 'a', $4, $5, $4, $5,
			        jsonb_build_object('source', 'IMAGE', 'key', $6::text, 'position', 50))`,
			freshID(t).String(), tenantA.String(), hub.String(), authorA.String(),
			raceAt.Add(-time.Hour), freshID(t).String()); err != nil {
			t.Fatal(err)
		}
	}
	pool := appPool(ctx, t)
	once := regexp.MustCompile(`(?m)CTE covers\n\s+->\s+(Index Scan using page_image_cover_idx on page pc|` +
		`Bitmap Heap Scan on page pc\n(.*\n)*?\s+->\s+Bitmap Index Scan on page_image_cover_idx)`)
	for file, names := range map[string][]string{
		"../../infrastructure/postgres/sqlc/Media.sql.go": {
			"deleteMediaObjectRow", "recountMediaReferences", "reviveReferencedMediaObjects", "takeMediaOrphans",
		},
		"../../infrastructure/postgres/sqlc/Privacy.sql.go": {"mediaUploadedBy", "markMediaForErasure", "erasedMediumUnnamed"},
	} {
		generated, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("reading the generated statements: %v", err)
		}
		for _, name := range names {
			t.Run(name, func(t *testing.T) {
				plan := genericPlan(ctx, t, pool, tenantA, generated, name)
				if !once.MatchString(plan) || strings.Count(plan, " on page pc") != 1 {
					t.Errorf("%s does not read the image covers once through page_image_cover_idx:\n%s", name, plan)
				}
			})
		}
	}
}
