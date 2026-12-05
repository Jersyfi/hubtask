// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"errors"
	"testing"
	"time"

	auditrepo "github.com/Jersyfi/hubtask/core/application/repository/audit"
	objecttrail "github.com/Jersyfi/hubtask/core/application/service/audit"
	"github.com/Jersyfi/hubtask/core/application/usecase"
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

// A post's history is refused where the post is: to a reader without READ at its hub and to one
// it is not for yet; the trail is not asked for either.
func TestAPostsHistoryIsRefusedWhereThePostIs(t *testing.T) {
	f := newPostFixture()
	asked := &askedTrail{}
	history := ListPostHistory{Space: f.space, History: objecttrail.ObjectHistory{Trail: asked}}
	id := f.post(t, usecase.Input{"publish_at": start.Add(time.Hour).Format(time.RFC3339)})
	for name, reader := range map[string]shared.ID{"without READ": requester, "before it goes out": member} {
		if _, err := history.Execute(context.Background(), actorOf(reader), id, "", 0); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("a reader %s read the post's history: %v", name, err)
		}
	}
	if len(asked.asked) != 0 {
		t.Fatalf("the trail was asked: %+v", asked.asked)
	}
	if _, err := history.Execute(context.Background(), actorOf(writer), id, "", 0); err != nil || len(asked.asked) != 1 {
		t.Errorf("its writer did not read the post's history: %v, asked %+v", err, asked.asked)
	}
}
