// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package backup

import (
	"context"
	"testing"
	"time"

	adminrepo "github.com/Jersyfi/hubtask/core/application/repository/admin"
	"github.com/Jersyfi/hubtask/core/application/service/platform"
	"github.com/Jersyfi/hubtask/core/domain/event"
	domain "github.com/Jersyfi/hubtask/core/domain/model/backup"
	identity "github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// platformLog keeps the installation events a restore wrote, deduplicated by key as the table is.
type platformLog struct {
	events []event.Envelope
	keys   map[string]bool
}

func (l *platformLog) Append(_ context.Context, envelope event.Envelope, key string) (bool, error) {
	if key != "" {
		if l.keys == nil {
			l.keys = map[string]bool{}
		}
		if l.keys[key] {
			return false, nil
		}
		l.keys[key] = true
	}
	l.events = append(l.events, envelope)
	return true, nil
}

func (l *platformLog) After(context.Context, int64, int) ([]adminrepo.PlatformEvent, error) {
	return nil, nil
}
func (l *platformLog) ForgetReference(context.Context) error              { return nil }
func (l *platformLog) Sweep(context.Context, time.Time, int) (int, error) { return 0, nil }

// transactionsWorkspace answers the row of the transaction's workspace.
type transactionsWorkspace struct{}

func (transactionsWorkspace) Find(ctx context.Context) (adminrepo.TenantRecord, error) {
	scope, _ := ctx.Value(scopeKey{}).(persistence.Scope)
	return adminrepo.TenantRecord{ID: scope.TenantID, Status: identity.TenantActive, Version: 4}, nil
}

func eventApplier(h *applyHarness, tenancy env.TenancyMode) (Applier, *platformLog) {
	log := &platformLog{}
	applier := h.applier()
	applier.UnitOfWork = scopedWork{}
	applier.Platform = platform.Recorder{
		Events: log, Workspaces: transactionsWorkspace{}, IDs: ids{next: runID}, Tenancy: tenancy,
	}
	return applier, log
}

// A platform learns of a restore: one `restored` about the workspace a restore in place wrote, one
// `created` about the workspace a restore into a new one made, and nothing for a dry run or in
// single mode, where nothing reads the events.
func TestARestoreTellsThePlatform(t *testing.T) {
	cases := []struct {
		name    string
		tenancy env.TenancyMode
		change  func(*domain.Restore)
		want    event.Type
		about   shared.ID
	}{
		{name: "in place", tenancy: env.TenancyMulti, change: func(*domain.Restore) {},
			want: event.WorkspaceRestored, about: tenantID},
		{name: "replacing the workspace", tenancy: env.TenancyMulti,
			change: func(r *domain.Restore) { r.Mode = domain.RestoreReplaceTenant },
			want:   event.WorkspaceRestored, about: tenantID},
		{name: "into a new workspace", tenancy: env.TenancyMulti,
			change: func(r *domain.Restore) { r.Mode, r.TenantID = domain.RestoreNewTenant, mintedTenant },
			want:   event.WorkspaceCreated, about: mintedTenant},
		{name: "a dry run", tenancy: env.TenancyMulti, change: func(r *domain.Restore) { r.DryRun = true }},
		{name: "single mode", tenancy: env.TenancySingle, change: func(*domain.Restore) {}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newApplyHarness(t, containerRows)
			applier, log := eventApplier(h, c.tenancy)
			if _, err := applier.Apply(context.Background(), h.accept(t, c.change)); err != nil {
				t.Fatalf("restoring: %v", err)
			}
			if c.want == "" {
				if len(log.events) != 0 {
					t.Errorf("wrote %d events, want none", len(log.events))
				}
				return
			}
			if len(log.events) != 1 || log.events[0].Type != c.want || log.events[0].TenantID != c.about {
				t.Fatalf("wrote %+v, want one %s about %s", log.events, c.want, c.about)
			}
			if !log.keys["restore:"+restoreID.String()] {
				t.Errorf("the event was keyed %v, want the restore's identifier", log.keys)
			}
		})
	}
}

// The same restore applied twice, as a retried job applies it, tells the platform once: the event
// is keyed by the restore.
func TestARestoreAppliedTwiceTellsThePlatformOnce(t *testing.T) {
	h := newApplyHarness(t, containerRows)
	applier, log := eventApplier(h, env.TenancyMulti)
	restore := h.accept(t, func(*domain.Restore) {})
	for range 2 {
		if _, err := applier.Apply(context.Background(), restore); err != nil {
			t.Fatalf("restoring: %v", err)
		}
	}
	if len(log.events) != 1 || log.events[0].Type != event.WorkspaceRestored {
		t.Errorf("wrote %+v, want one %s", log.events, event.WorkspaceRestored)
	}
}
