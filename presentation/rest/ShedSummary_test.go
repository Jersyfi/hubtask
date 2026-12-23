// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Refusals are written as one line per scope, workspace and minute, with their count, once the
// minute has passed; a minute without a refusal writes nothing (observability-reliability.md §3.1).
func TestShedRefusalsAreSummarisedOncePerScopeAndMinute(t *testing.T) {
	const noisy = "0192f000-0000-7000-8000-00000000000a"
	lines := captureLogs(t)
	now := time.Date(2026, 12, 20, 10, 0, 5, 0, time.UTC)
	summary := NewShedSummary(func() time.Time { return now })
	for range 3 {
		summary.refused("load_shed:deferrable", "")
	}
	summary.refused("load_shed_tenant", noisy)
	summary.refused("load_shed_tenant", noisy)

	now = time.Date(2026, 12, 20, 10, 0, 59, 0, time.UTC)
	summary.Flush(t.Context())
	if got := lines(); len(got) != 0 {
		t.Fatalf("the minute was written before it ended: %+v", got)
	}
	now = time.Date(2026, 12, 20, 10, 1, 0, 0, time.UTC)
	summary.Flush(t.Context())
	got := lines()
	if len(got) != 2 {
		t.Fatalf("lines %+v, want one per scope and workspace", got)
	}
	byScope := map[string]capturedLine{}
	for _, line := range got {
		byScope[line.attrs["scope"]] = line
		if line.level != slog.LevelWarn || line.attrs["minute"] != "2026-12-20T10:00:00Z" {
			t.Errorf("line %+v, want WARN for the minute 10:00", line)
		}
	}
	if line := byScope["load_shed:deferrable"]; line.attrs["refused"] != "3" || line.attrs["tenant_id"] != "" {
		t.Errorf("the class's line %+v, want 3 refused and no workspace", line)
	}
	if line := byScope["load_shed_tenant"]; line.attrs["refused"] != "2" || line.attrs["tenant_id"] != noisy {
		t.Errorf("the workspace's line %+v, want 2 refused for %s", line, noisy)
	}

	now = time.Date(2026, 12, 20, 10, 2, 30, 0, time.UTC)
	summary.Flush(t.Context())
	if again := lines(); len(again) != 2 {
		t.Fatalf("a minute without a refusal wrote %+v", again[2:])
	}
}

// Both stages hand their refusals to the summary, the refused bearer's by the workspace it was
// refused for.
func TestBothStagesSummariseTheWorkspaceTheyRefused(t *testing.T) {
	const noisy = "0192f000-0000-7000-8000-00000000000a"
	lines := captureLogs(t)
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	summary := NewShedSummary(clock)
	refused := NewRefusedBearers(clock)
	served := 0
	routes := shedRoutes(&served)
	signIn := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := appshared.ContextWithActor(r.Context(), appshared.ActorContext{
			Kind: appshared.ActorUser, TenantID: shared.MustParseID(noisy),
		})
		TenantShedding{Next: routes, Routes: routes, Refused: refused, Summary: summary,
			Admit: func(string) (func(), error) {
				return func() {}, shared.ErrUnavailable.WithDetail("capacity.shed").
					WithParams(map[string]string{"retry_after_seconds": "5"})
			}}.ServeHTTP(w, r.WithContext(ctx))
	})
	middleware := Shedding{Next: signIn, Routes: routes, Refused: refused, Summary: summary,
		Admit: func(bool) (func(), error) { return func() {}, nil }}
	for range 2 {
		request := shedRequest(t, APIBasePath+"/items:query")
		request.Header.Set("Authorization", "Bearer noisy-token")
		response := httptest.NewRecorder()
		middleware.ServeHTTP(response, request)
		if response.Code != http.StatusServiceUnavailable {
			t.Fatalf("the query answered %d, want 503", response.Code)
		}
	}

	now = now.Add(time.Minute)
	summary.Flush(t.Context())
	got := lines()
	if len(got) != 1 || got[0].attrs["scope"] != "load_shed_tenant" ||
		got[0].attrs["tenant_id"] != noisy || got[0].attrs["refused"] != "2" {
		t.Fatalf("lines %+v, want one line of 2 refusals for %s", got, noisy)
	}
}

// At shutdown the open minute is written too: the refusals counted while the server drained would
// otherwise leave no line. Nothing is written twice.
func TestTheOpenMinuteIsWrittenAtShutdown(t *testing.T) {
	const noisy = "0192f000-0000-7000-8000-00000000000a"
	lines := captureLogs(t)
	now := time.Date(2026, 12, 20, 10, 0, 5, 0, time.UTC)
	summary := NewShedSummary(func() time.Time { return now })
	summary.refused("load_shed_tenant", noisy)
	now = time.Date(2026, 12, 20, 10, 1, 10, 0, time.UTC)
	summary.refused("load_shed_tenant", noisy)
	summary.refused("load_shed_tenant", noisy)

	summary.Close(t.Context())
	got := lines()
	if len(got) != 2 {
		t.Fatalf("lines %+v, want the ended minute and the open one", got)
	}
	refused := map[string]string{}
	for _, line := range got {
		refused[line.attrs["minute"]] = line.attrs["refused"]
	}
	if refused["2026-12-20T10:00:00Z"] != "1" || refused["2026-12-20T10:01:00Z"] != "2" {
		t.Errorf("refused per minute %v, want 1 at 10:00 and 2 at 10:01", refused)
	}

	now = now.Add(time.Minute)
	summary.Flush(t.Context())
	summary.Close(t.Context())
	if again := lines(); len(again) != 2 {
		t.Errorf("written again after Close: %+v", again[2:])
	}
}
