// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package workflow_test

import (
	"context"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/workflow"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// approvalsAt answers Approvals as in use at the hubs named, and records where it was asked.
type approvalsAt struct {
	inUse []shared.ID
	asked []shared.ID
}

func (a *approvalsAt) RequireOption(_ context.Context, _ appshared.ActorContext, hub, _ shared.ID, ref module.OptionRef) error {
	a.asked = append(a.asked, hub)
	if ref != module.Approvals || !slices.Contains(a.inUse, hub) {
		return module.OptionRefusal(ref, module.OptionOffCode)
	}
	return nil
}

func approvalShape() work.WorkflowShape {
	shape := serviceShape(false)
	shape.Steps = []work.WorkflowStep{
		{Key: "start", From: []string{"todo"}, To: "doing"},
		{Key: "finish", From: []string{"doing"}, To: "done", Approval: &work.StepApproval{
			Levels: []work.ApprovalLevel{{Roles: []string{"OWNER"}, Rule: work.ApprovalAny}},
		}},
	}
	return shape
}

// Application §3.4: the designer writes a step's approval only where Approvals is in use at the
// workflow's place - a hub's, or the workspace's for its own -, refused module.option_off at the
// step otherwise, and without anything to ask; a shape without one is written as before.
func TestAStepApprovalIsWrittenOnlyWhereApprovalsIsInUse(t *testing.T) {
	plain := serviceShape(false)
	plain.Steps = []work.WorkflowStep{{Key: "start", From: []string{"todo"}, To: "doing"}}

	f := newDesk()
	if _, err := (workflow.CreateWorkflow{Desk: f.desk}).ExecuteAt(t.Context(), actor(), hub, "asked", "Asked", approvalShape()); detail(err) != module.OptionOffCode {
		t.Fatalf("without anything to ask: %v, want %s", err, module.OptionOffCode)
	}
	options := &approvalsAt{}
	f.desk.Options = options
	_, err := (workflow.CreateWorkflow{Desk: f.desk}).ExecuteAt(t.Context(), actor(), hub, "asked", "Asked", approvalShape())
	if detail(err) != module.OptionOffCode || !slices.Equal(options.asked, []shared.ID{hub}) {
		t.Fatalf("out of use at the hub: %v, asked at %v", err, options.asked)
	}
	created, err := workflow.CreateWorkflow{Desk: f.desk}.ExecuteAt(t.Context(), actor(), hub, "plain", "Plain", plain)
	if err != nil {
		t.Fatalf("a shape without an approval: %v", err)
	}
	draft := approvalShape()
	if _, err := (workflow.SaveWorkflowDraft{Desk: f.desk}).Execute(t.Context(), actor(), workflow.SaveWorkflowDraftCommand{
		Key: created.Key, Shape: &draft,
	}); detail(err) != module.OptionOffCode {
		t.Fatalf("a draft with an approval out of use: %v, want %s", err, module.OptionOffCode)
	}
	options.inUse = []shared.ID{hub}
	if _, err := (workflow.SaveWorkflowDraft{Desk: f.desk}).Execute(t.Context(), actor(), workflow.SaveWorkflowDraftCommand{
		Key: created.Key, Shape: &draft,
	}); err != nil {
		t.Fatalf("a draft with an approval in use: %v", err)
	}
	if _, err := (workflow.CreateWorkflow{Desk: f.desk}).ExecuteAt(t.Context(), actor(), "", "ours", "Ours", approvalShape()); detail(err) != module.OptionOffCode {
		t.Fatalf("the workspace's own, out of use there: %v, want %s", err, module.OptionOffCode)
	}
}

// A copy writes the shape in force into the hub, so it is held as the designer is: a step's
// approval is copied only where Approvals is in use at the hub, refused module.option_off at the
// step otherwise; a source without one is copied as before.
func TestACopyBringsAStepApprovalOnlyWhereApprovalsIsInUse(t *testing.T) {
	f := newDesk()
	options := &approvalsAt{inUse: []shared.ID{""}}
	f.desk.Options = options
	if _, err := (workflow.CreateWorkflow{Desk: f.desk}).ExecuteAt(t.Context(), actor(), "", "approved", "Approved", approvalShape()); err != nil {
		t.Fatal(err)
	}
	copyHere := workflow.CopyWorkflowHere{Desk: f.desk}
	options.asked = nil
	_, err := copyHere.Execute(t.Context(), actor(), workflow.CopyWorkflowHereCommand{SourceKey: "approved", HubID: hub, Key: "ours"})
	if detail(err) != module.OptionOffCode || !slices.Equal(options.asked, []shared.ID{hub}) {
		t.Fatalf("copied with Approvals out of use at the hub: %v, asked at %v", err, options.asked)
	}
	options.inUse = append(options.inUse, hub)
	if _, err := copyHere.Execute(t.Context(), actor(), workflow.CopyWorkflowHereCommand{SourceKey: "approved", HubID: hub, Key: "ours"}); err != nil {
		t.Fatalf("copied with Approvals in use: %v", err)
	}
}
