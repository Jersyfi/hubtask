// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/automation"
)

// UC-WRK-50 check 9 and security-performance.md §2 against PostgreSQL: where the workspace or its
// plan holds OFF for an option, an attempt to use it is refused module.option_off through REST
// (and hubctl, which is REST), MCP and an automation action alike, and writes nothing. The
// installation's level is not seeded here: its row would reach every other test's workspace.
func TestAnOptionHeldOffIsRefusedThroughEveryDoor(t *testing.T) {
	ctx := context.Background()
	registry := levelsDoorsCatalogueFor(ctx, t)
	for _, above := range []string{"WORKSPACE", "PLAN"} {
		t.Run(above, func(t *testing.T) {
			tenant, owner, hub, _ := levelsWorkspace(ctx, t)
			admin := adminPool(ctx, t)
			holdOff := []struct {
				sql  string
				args []any
			}{{`INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, updated_at)
			    VALUES (gen_random_uuid(), $1, 'WORKSPACE', $1, 'module.workflows.own_levels', '"OFF"', now())`,
				[]any{tenant.String()}}}
			if above == "PLAN" {
				plan := freshID(t)
				holdOff = []struct {
					sql  string
					args []any
				}{
					{`INSERT INTO plan (id, name, display_name, created_at, updated_at) VALUES ($1, $2, 'Plan', now(), now())`,
						[]any{plan.String(), "lock-" + strings.ReplaceAll(plan.String(), "-", "")[:30]}},
					{`INSERT INTO plan_setting (plan_id, key, value, locked) VALUES ($1, 'module.workflows.own_levels', '"OFF"', false)`,
						[]any{plan.String()}},
					{`UPDATE tenant SET plan_id = $1 WHERE id = $2`, []any{plan.String(), tenant.String()}},
				}
			}
			for _, step := range holdOff {
				if _, err := admin.Exec(ctx, step.sql, step.args...); err != nil {
					t.Fatalf("holding the option off: %v", err)
				}
			}
			level := func(key string) map[string]any {
				return map[string]any{"key": key, "shape": "TASK", "name": "Epic", "icon": "flag",
					"hub_id": hub.String(), "children": []any{"task"}, "standalone": true, "position": 0}
			}
			suffix := strings.ReplaceAll(freshID(t).String(), "-", "")[20:]

			body, _ := json.Marshal(level("rest_" + suffix))
			answer := overRESTAs(ctx, t, registry, owner, http.MethodPost, "/levels", string(body))
			if answer.Code != http.StatusForbidden || problemOf(t, answer).DetailCode != module.OptionOffCode {
				t.Errorf("REST answered %d: %s", answer.Code, answer.Body)
			}
			if failed, _, raw := mcpCall(ctx, t, registry, owner, "create_level", level("mcp_"+suffix)); !failed ||
				!strings.Contains(raw, module.OptionOffCode) {
				t.Errorf("MCP answered %s", raw)
			}
			rule := owner
			rule.Kind = appshared.ActorAutomation
			_, err := automation.NewActionDispatcher(registry).Dispatch(ctx, rule, automation.Action{
				Kind: "CREATE_LEVEL", Params: level("rule_" + suffix),
			}, nil)
			var refusal *shared.Error
			if !errors.As(err, &refusal) || refusal.DetailCode != module.OptionOffCode {
				t.Errorf("the automation action answered %v, want %s", err, module.OptionOffCode)
			}

			var written int
			if err := admin.QueryRow(ctx, `SELECT count(*) FROM level WHERE tenant_id = $1`, tenant.String()).Scan(&written); err != nil {
				t.Fatal(err)
			}
			if written != 0 {
				t.Errorf("the refused doors wrote %d levels", written)
			}
		})
	}
}
