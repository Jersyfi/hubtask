// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package planning

import (
	"context"
	"errors"
	"testing"

	auditrepo "github.com/Jersyfi/hubtask/core/application/repository/audit"
	trail "github.com/Jersyfi/hubtask/core/application/service/audit"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// askedTrail records what a history asked of the trail.
type askedTrail struct {
	auditrepo.Trail
	asked []auditrepo.Filter
}

func (a *askedTrail) Query(_ context.Context, filter auditrepo.Filter) (auditrepo.RecordPage, error) {
	a.asked = append(a.asked, filter)
	return auditrepo.RecordPage{}, nil
}

// A sprint's and a release's history are refused where the sprint or the release is: to a reader
// without READ at its place and while it is in the trash; the trail is not asked for either.
func TestASprintsAndAReleasesHistoryAreRefusedWhereTheyAre(t *testing.T) {
	f, _ := releaseFixture()
	ctx := context.Background()
	asked := &askedTrail{}
	objects := trail.ObjectHistory{Trail: asked}
	sprints := ListSprintHistory{Planner: f.planner, History: objects}
	releases := ListReleaseHistory{Planner: f.planner, History: objects}
	sprint, release := planSprint(t, f, "Sprint 1", "2026-11-02"), planRelease(t, f, "4.2")
	reads := map[string]func() error{
		"the sprint": func() error { _, err := sprints.Execute(ctx, actor(), sprint.ID, "", 0); return err },
		"the release": func() error {
			_, err := releases.Execute(ctx, actor(), release.ID, "", 0)
			return err
		},
	}
	f.gate.deny = true
	for name, read := range reads {
		if err := read(); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s's history was read without READ at its place: %v", name, err)
		}
	}
	f.gate.deny = false
	if err := (DeleteSprint{Planner: f.planner}).Execute(ctx, actor(), sprint.ID); err != nil {
		t.Fatal(err)
	}
	if err := (DeleteRelease{Planner: f.planner}).Execute(ctx, actor(), release.ID); err != nil {
		t.Fatal(err)
	}
	for name, read := range reads {
		if err := read(); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s's history was read in the trash: %v", name, err)
		}
	}
	if len(asked.asked) != 0 {
		t.Fatalf("the trail was asked: %+v", asked.asked)
	}
	open := planSprint(t, f, "Sprint 2", "2026-11-16")
	if _, err := sprints.Execute(ctx, actor(), open.ID, "", 0); err != nil || len(asked.asked) != 1 {
		t.Errorf("a reader did not read a sprint's history: %v, asked %+v", err, asked.asked)
	}
}
