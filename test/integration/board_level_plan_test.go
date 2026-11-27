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
)

// The six board statements against the board's level indexes (data.md §5, measurement
// board_on_level): each statement, as sqlc sends it, is planned with sequential scans off, and
// its plan reads one of wi_board_on_level_bucket_idx and wi_board_on_level_status_idx. The
// statements move and count trashed entries too, so the indexes carry no `deleted_at IS NULL`.
func TestTheBoardStatementsReadTheBoardLevelIndexes(t *testing.T) {
	ctx := context.Background()
	generated, err := os.ReadFile("../../infrastructure/postgres/sqlc/Structure.sql.go")
	if err != nil {
		t.Fatalf("reading the generated statements: %v", err)
	}
	pool := appPool(ctx, t)
	for _, name := range []string{
		"placeWorkItemsByStatus", "placeWorkItemsByCompletion", "placeUnplacedWorkItems",
		"countBoardCells", "setWorkItemStatusInColumn", "completeWorkItemsInColumn",
	} {
		t.Run(name, func(t *testing.T) {
			found := regexp.MustCompile("(?s)const " + name + " = `(.*?)`").FindSubmatch(generated)
			if found == nil {
				t.Fatalf("no statement %s", name)
			}
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			if _, err := tx.Exec(ctx, `SET LOCAL enable_seqscan = off`); err != nil {
				t.Fatal(err)
			}
			if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantB.String()); err != nil {
				t.Fatal(err)
			}
			results, err := tx.Conn().PgConn().Exec(ctx, "EXPLAIN (GENERIC_PLAN) "+string(found[1])).ReadAll()
			if err != nil {
				t.Fatalf("planning: %v", err)
			}
			var plan strings.Builder
			for _, result := range results {
				for _, row := range result.Rows {
					plan.Write(row[0])
					plan.WriteString("\n")
				}
			}
			if !strings.Contains(plan.String(), "wi_board_on_level_") {
				t.Errorf("%s reads no board level index:\n%s", name, plan.String())
			}
		})
	}
}
