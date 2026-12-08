// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"fmt"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/automation"
	"github.com/Jersyfi/hubtask/core/domain/event"
	rules "github.com/Jersyfi/hubtask/core/domain/model/automation"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/queue"
)

type ruleBook struct{ rules []rules.Rule }

func (b ruleBook) ForEventType(_ context.Context, of event.Type) ([]rules.Rule, error) {
	var found []rules.Rule
	for _, rule := range b.rules {
		if rule.Trigger.Kind == rules.TriggerEvent && rule.Trigger.EventType == of {
			found = append(found, rule)
		}
	}
	return found, nil
}

func (ruleBook) ByTriggerKind(context.Context, rules.TriggerKind) ([]rules.Rule, error) {
	return nil, nil
}

type ruleJobs struct{ queued []queue.Request }

func (j *ruleJobs) Enqueue(_ context.Context, request queue.Request) (shared.ID, error) {
	j.queued = append(j.queued, request)
	return shared.MustParseID("0192f000-0000-7000-8000-000000000990"), nil
}

type thePlace struct{}

func (thePlace) Find(context.Context, shared.ID) (domain.Container, error) {
	return domain.Container{ID: collectionID, TenantID: tenantID, Type: domain.ContainerCollection, ParentID: hubID}, nil
}

// UC-WRK-47 check 8: a rule on completion runs for the ancestor twelve levels above the completed
// leaf - the rolled-up completion is announced at depth 1, the rule is queued for it, and the
// engine's loop bound does not stop it.
func TestARuleOnCompletionRunsForTheTwelfthAncestor(t *testing.T) {
	h := newCompletionHarness(domain.CompletionRollup)
	chain := make([]shared.ID, 12)
	for i := range chain {
		chain[i] = shared.MustParseID(fmt.Sprintf("0192f000-0000-7000-8000-%012d", 950+i))
		parent := shared.ID("")
		if i > 0 {
			parent = chain[i-1]
		}
		h.items.stored[chain[i]] = completionItem(chain[i], domain.ItemTask, parent)
		h.summarise(chain[i], 1, 1)
	}
	if _, err := (CompleteWorkItem{Completion: h.writer}).
		Execute(t.Context(), actorFixture(), CompletionCommand{ItemID: chain[11]}); err != nil {
		t.Fatalf("completing the leaf: %v", err)
	}

	var top *event.Envelope
	for i, envelope := range h.events.appended {
		if envelope.Subject == "item/"+chain[0].String() {
			top = &h.events.appended[i]
		}
	}
	if top == nil {
		t.Fatal("the twelfth ancestor's completion was not announced")
	}
	rule := rules.Rule{
		ID: shared.MustParseID("0192f000-0000-7000-8000-000000000980"), TenantID: tenantID,
		Scope: rules.Scope{Type: rules.ScopeTenant}, Enabled: true,
		Trigger: rules.Trigger{Kind: rules.TriggerEvent, EventType: event.ItemCompleted},
		Actions: []rules.Action{{Kind: "ADD_LABEL"}},
	}
	queued := &ruleJobs{}
	matcher := automation.MatchRules{Rules: ruleBook{rules: []rules.Rule{rule}}, Containers: thePlace{},
		Jobs: queued, Clock: clock.Fixed(now)}
	if err := matcher.Deliver(t.Context(), *top); err != nil {
		t.Fatalf("delivering the ancestor's completion: %v", err)
	}

	if len(queued.queued) != 1 {
		t.Fatalf("%d runs queued for the ancestor's completion, want one", len(queued.queued))
	}
	job := queued.queued[0]
	if job.Payload["rule_id"] != rule.ID.String() || job.Payload["event_id"] != top.ID.String() {
		t.Errorf("the run names rule %v and event %v", job.Payload["rule_id"], job.Payload["event_id"])
	}
	depth, _ := job.Payload["causation_depth"].(int)
	if depth != 1 || rules.TooDeep(depth) {
		t.Errorf("the run is queued at depth %d, which the engine refuses: %v", depth, rules.TooDeep(depth))
	}
}
