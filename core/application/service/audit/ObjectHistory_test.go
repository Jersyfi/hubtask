// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package audit

import (
	"encoding/json"
	"strings"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/audit"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	port "github.com/Jersyfi/hubtask/core/port/audit"
)

// An object's history asks the trail for that object's successful acts, narrowed to the codes
// named, and pages as asked within the ceiling.
func TestAnObjectsHistoryAsksTheTrailForItsSuccessfulActs(t *testing.T) {
	trail := &trailStore{}
	_, err := ObjectHistory{Trail: trail}.Read(t.Context(), HistoryQuery{
		TargetType: "post", TargetID: targetID, Cursor: "c1", Size: 1000,
		Actions: []port.Action{"post.created", "post.changed", "post.published"},
	})
	if err != nil {
		t.Fatalf("the read failed: %v", err)
	}
	if len(trail.asked) != 1 {
		t.Fatalf("asked the trail %d times", len(trail.asked))
	}
	asked := trail.asked[0]
	if asked.TargetType != "post" || asked.TargetID != targetID || asked.Outcome != port.OutcomeSuccess {
		t.Errorf("asked %+v, want the post's successful acts", asked)
	}
	if asked.ActionPrefix != "post.created" || strings.Join(asked.ActionAlso, ",") != "post.changed,post.published" {
		t.Errorf("asked the actions %q and %v", asked.ActionPrefix, asked.ActionAlso)
	}
	if asked.Page.Cursor != "c1" || asked.Page.Size != maxHistoryPageSize {
		t.Errorf("asked the page %+v, want the cursor and the ceiling", asked.Page)
	}
}

// What a history answers of an entry: the action, who and when, the fields as the entry keeps
// them. Not the request's context, the actor's label, the outcome or the hashes - those are the
// trail's, read whole only by an owner, an administrator or an auditor.
func TestAnObjectsHistoryAnswersNoMoreThanTheActAndItsFields(t *testing.T) {
	page := Page{Records: []repository.Record{record("0192f000-0000-7000-8000-0000000000e1", 1, func(*repository.Record) {})}}
	out, err := json.Marshal(HistoryOutput(page))
	if err != nil {
		t.Fatalf("the answer does not marshal: %v", err)
	}
	text := string(out)
	for _, kept := range []string{`"action":"container.created"`, `"field":"status"`, `"from":"OPEN"`, accountID.String()} {
		if !strings.Contains(text, kept) {
			t.Errorf("the answer lacks %s: %s", kept, text)
		}
	}
	for _, left := range []string{"Anna Beispiel", "198.51.100", "req-1", "hash", "outcome", "Weekly shop", "hbt_pat_secret", "label"} {
		if strings.Contains(text, left) {
			t.Errorf("the answer carries %q: %s", left, text)
		}
	}
}

// valueFingerprints keys each value apart, as the sink's keyed fingerprint does.
type valueFingerprints struct{}

func (valueFingerprints) Fingerprint(_ shared.ID, value string) string { return "fp:" + value }

// A change records every field of the object as it stood before and after; a history names only
// those that moved: the same open value on both sides, or a sensitive one whose fingerprints agree
// - both absent where it was empty before and after - is no step a person reads.
func TestAnObjectsHistoryNamesOnlyTheFieldsThatMoved(t *testing.T) {
	stored := record("0192f000-0000-7000-8000-0000000000e2", 1, func(r *repository.Record) {
		r.Entry = port.KeyFingerprints(port.Entry{
			TenantID: tenantID, OccurredAt: now, Action: "sprint.updated", Outcome: port.OutcomeSuccess,
			Changes: port.Changes(
				port.Change{Field: "name", Classification: port.Sensitive, From: "Sprint 1", To: "Sprint 1"},
				port.Change{Field: "goal", Classification: port.Sensitive, From: "", To: ""},
				port.Change{Field: "description", Classification: port.Sensitive, From: "Old", To: "New"},
				port.Change{Field: "start_on", Classification: port.Open, From: "2026-11-02", To: "2026-11-02"},
				port.Change{Field: "end_on", Classification: port.Open, From: "2026-11-13", To: "2026-11-16"},
				port.Change{Field: "release_on", Classification: port.Open, To: "2026-12-23"},
			),
		}, valueFingerprints{})
	})
	out := HistoryOutput(Page{Records: []repository.Record{stored}})
	steps, _ := out["data"].([]usecase.Output)
	if len(steps) != 1 {
		t.Fatalf("answered %d steps", len(steps))
	}
	changes, _ := steps[0]["changes"].([]map[string]any)
	var named []string
	for _, change := range changes {
		named = append(named, change["field"].(string))
	}
	if got := strings.Join(named, ","); got != "description,end_on,release_on" {
		t.Errorf("the history named %s, want description,end_on,release_on", got)
	}
}
