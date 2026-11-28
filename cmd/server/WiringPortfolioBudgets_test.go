// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	timeservice "github.com/Jersyfi/hubtask/core/application/service/timekeeping"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// A portfolio reads a project's budget through Time's ReadBudget as the reader (premise 82), past
// the registry: the handler the steward gets is the module gate's, so a budget where the plan's hub
// leaves Rates and budgets out is never answered (choice 232). A gate that finds nothing in use
// refuses it before the handler runs.
func TestAPortfoliosBudgetIsReadThroughTheModuleGate(t *testing.T) {
	ran := false
	descriptor := timeservice.ReadBudget{}.Descriptor()
	descriptor.Handler = usecase.HandlerFunc(func(context.Context, appshared.ActorContext, usecase.Input) (usecase.Output, error) {
		ran = true
		return usecase.Output{}, nil
	})
	actor := appshared.ActorContext{TenantID: shared.MustParseID("01936f2a-7c1e-7000-8000-000000000a01")}
	_, err := portfolioBudgets(settingservice.ModuleGate{}, descriptor).Invoke(context.Background(), actor,
		usecase.Input{"plan_id": "01936f2a-7c1e-7000-8000-000000000a02"})
	if ran || !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("the budget passed a gate that finds nothing in use: ran %v, %v", ran, err)
	}

	parsed, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatalf("parsing main.go: %v", err)
	}
	wired := ""
	ast.Inspect(parsed, func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if !ok || exprString(literal.Type) != "goalservice.Steward" {
			return true
		}
		for _, element := range literal.Elts {
			field, ok := element.(*ast.KeyValueExpr)
			if !ok || exprString(field.Key) != "Budgets" {
				continue
			}
			if call, ok := field.Value.(*ast.CallExpr); ok {
				wired = exprString(call.Fun)
			}
		}
		return true
	})
	if wired != "portfolioBudgets" {
		t.Fatalf("the steward's Budgets is %q, want portfolioBudgets", wired)
	}
}
