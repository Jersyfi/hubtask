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

// The seven statements that ask whether a page's image cover or an intake entry names a file,
// against page_image_cover_idx (migration 0478) and jumble_entry_attachments_idx (migration 0479):
// each, as sqlc sends it, is planned as the application's role with sequential scans off, and reads
// the workspace's image covers and the entries that carry files once - a CTE that scans the index -
// rather than once per file. Under row level security neither `cover->>'key' = …` nor an array
// operator is an index condition (known-traps.md, "A function under row-level security"), so a
// per-file subquery would read every image cover or intake entry of the workspace for every file.
// The recount counts a person's picture and a waiting import's file per file, which no hashed
// subplan can stand in for, so it asks through their own indexes (migration 0480).
func TestTheMediaStatementsReadTheImageCoversAndIntakeOnceThroughTheirIndexes(t *testing.T) {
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
	// Most entries carry no file, as quick captures do; on statistics where most do, the tenant's
	// own index is as good, and the plan would depend on what the tests before had written. In a
	// workspace of their own, so no other test counts them.
	captures := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Captures')`,
		captures.String(), slugOf(captures)); err != nil {
		t.Fatal(err)
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO jumble_entry (id, tenant_id, channel, attachments)
		SELECT gen_random_uuid(), $1, 'QUICK_CAPTURE',
		       CASE WHEN g % 100 = 0 THEN ARRAY[gen_random_uuid()] ELSE '{}' END
		FROM generate_series(1, 1000) g`, captures.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `ANALYZE jumble_entry`); err != nil {
		t.Fatal(err)
	}
	pool := appPool(ctx, t)
	once := regexp.MustCompile(`(?m)CTE covers\n\s+->\s+(Index Scan using page_image_cover_idx on page pc|` +
		`Bitmap Heap Scan on page pc\n(.*\n)*?\s+->\s+Bitmap Index Scan on page_image_cover_idx)`)
	intakeOnce := regexp.MustCompile(`(?m)CTE intake\n(.*\n)*?\s+->\s+(Index Scan using jumble_entry_attachments_idx on jumble_entry j|` +
		`Bitmap Heap Scan on jumble_entry j\n(.*\n)*?\s+->\s+Bitmap Index Scan on jumble_entry_attachments_idx)`)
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
				if !intakeOnce.MatchString(plan) || strings.Count(plan, " on jumble_entry ") != 1 {
					t.Errorf("%s does not read the intake entries once through jumble_entry_attachments_idx:\n%s", name, plan)
				}
				for _, index := range []string{"account_avatar_media_idx", "import_run_waiting_media_idx"} {
					if name == "recountMediaReferences" && !strings.Contains(plan, " "+index+" ") {
						t.Errorf("%s does not ask through %s (migration 0480):\n%s", name, index, plan)
					}
				}
			})
		}
	}
}
