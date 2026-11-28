// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package agent

import (
	"context"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

var hubOf = shared.MustParseID("01936f2a-7c1e-7000-8000-0000000000a1")

// everyAct answers Agents' Every act approved where an act's input places it.
type everyAct struct {
	inUse, unplaced bool
	asked           []string
}

func (e *everyAct) OptionAtPlace(
	_ context.Context, _ appshared.ActorContext, d usecase.Descriptor, in usecase.Input, ref module.OptionRef,
) (bool, bool, error) {
	e.asked = append(e.asked, d.Name+" "+in.String("hub_id")+" "+ref.String())
	return e.inUse && ref == module.ApproveEveryAct, !e.unplaced, nil
}

// Application §3.6: with Every act approved in use where the act is, every act but a read waits for
// a person whatever the agent's policy says; where the act's place cannot be found, or nothing can
// say, it waits too. Out of use, the policy decides.
func TestEveryActWaitsForAPersonWhereEveryActApprovedIsInUse(t *testing.T) {
	f := newFixture()
	a := f.register(t, usecase.Input{"kind": "EXTERNAL", "policy": map[string]any{"reversible": "ALLOW"}})
	f.live(t, a)
	write := usecase.Descriptor{Name: "UpdateWorkItem"}
	read := usecase.Descriptor{Name: "GetWorkItem", ReadOnly: true}
	actor := appshared.ActorContext{Kind: appshared.ActorAIAgent, TenantID: tenantID, AccountID: a.AccountID}
	in := usecase.Input{"hub_id": hubOf.String()}
	run := func(products ActOptions, d usecase.Descriptor) string {
		t.Helper()
		desk := f.desk
		desk.Products = products
		next := usecase.HandlerFunc(func(context.Context, appshared.ActorContext, usecase.Input) (usecase.Output, error) {
			return usecase.Output{}, nil
		})
		_, err := Gate{Desk: desk}.Wrap(nil)(d, next).Invoke(context.Background(), actor, in)
		if err != nil && code(err) == "" {
			t.Fatal(err)
		}
		return code(err)
	}
	inUse := &everyAct{inUse: true}
	if got := run(inUse, write); got != "agents.approval_required" {
		t.Errorf("an allowed write where every act is approved = %q, want it held", got)
	}
	if len(inUse.asked) != 1 || inUse.asked[0] != "UpdateWorkItem "+hubOf.String()+" agents.approve_every_act" {
		t.Errorf("asked %v, want the act's own operation and input", inUse.asked)
	}
	if got := run(inUse, read); got != "" {
		t.Errorf("a read where every act is approved = %q, want it run", got)
	}
	if got := run(&everyAct{unplaced: true}, write); got != "agents.approval_required" {
		t.Errorf("a write nobody can place = %q, want it held", got)
	}
	if got := run(nil, write); got != "agents.approval_required" {
		t.Errorf("a write with nothing to ask = %q, want it held", got)
	}
	if got := run(&everyAct{}, write); got != "" {
		t.Errorf("an allowed write where the option is out of use = %q, want it run", got)
	}
}
