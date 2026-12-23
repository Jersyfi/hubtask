// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package identity

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

type acknowledgedNotices struct{ acknowledged []shared.ID }

func (n *acknowledgedNotices) Record(context.Context, shared.ID, string, string, time.Time) error {
	return nil
}

func (n *acknowledgedNotices) Of(context.Context, shared.ID) ([]identity.AddressChangeNotice, error) {
	return nil, nil
}

func (n *acknowledgedNotices) Acknowledge(_ context.Context, account shared.ID) error {
	n.acknowledged = append(n.acknowledged, account)
	return nil
}

// The descriptor declares the entry required and the event matrix says every time: each
// acknowledgement leaves one, a second one too, and no address of either side is in it.
func TestAnAcknowledgementOfTheAddressNoticesLeavesAnEntryEveryTime(t *testing.T) {
	notices := &acknowledgedNotices{}
	sink := &auditSink{}
	use := AcknowledgeAddressNotices{
		Notices: notices, Audit: sink, UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now),
	}
	actor := appshared.ActorContext{
		TenantID:  shared.ID("01936f2a-7c1e-7000-8000-000000000001"),
		AccountID: shared.ID("01936f2a-7c1e-7000-8000-000000000002"),
		Kind:      appshared.ActorUser,
		Scopes:    []string{accountsWrite},
	}
	for range 2 {
		if err := use.Execute(t.Context(), actor); err != nil {
			t.Fatal(err)
		}
	}
	if len(notices.acknowledged) != 2 {
		t.Errorf("acknowledged %v, want the caller's twice", notices.acknowledged)
	}
	if len(sink.entries) != 2 {
		t.Fatalf("audit %+v, want one entry per acknowledgement", sink.entries)
	}
	entry := sink.entries[0]
	if entry.Action != AddressNoticesAcknowledgedAction || entry.TenantID != actor.TenantID ||
		entry.TargetType != accountTarget || entry.TargetID != actor.AccountID ||
		entry.ActorID != actor.AccountID || !entry.OccurredAt.Equal(now) {
		t.Errorf("entry %+v, want the acknowledgement of the caller's own account", entry)
	}
	if len(entry.Changes) != 0 {
		t.Errorf("the entry carries %v, want no address in it", entry.Changes)
	}
	if entry.TargetLabel != "" || strings.Contains(fmt.Sprintf("%+v", entry.Context), "@") {
		t.Errorf("the entry is labelled %q with context %+v, want no address in either",
			entry.TargetLabel, entry.Context)
	}
}
