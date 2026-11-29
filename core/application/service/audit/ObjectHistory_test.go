// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package audit

import (
	"encoding/json"
	"strings"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/audit"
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
