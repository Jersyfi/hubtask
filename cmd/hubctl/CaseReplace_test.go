// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// The cases read from the temporary cluster go to the workspace's operation with the recovery
// point and the step-up proof, a waiting case with its reason; a workspace whose deletion stood in
// the cluster is named to the operator, who decides about it.
func TestReplacingCasesSendsTheClustersCases(t *testing.T) {
	received := time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC)
	var askedDSN string
	var askedTenant shared.ID
	recoveredCases = func(
		_ context.Context, dsn string, tenantID shared.ID, _ time.Time, timeout time.Duration,
	) (postgres.RecoveredCases, error) {
		askedDSN, askedTenant = dsn, tenantID
		if timeout <= 0 {
			t.Error("the read has no bound")
		}
		return postgres.RecoveredCases{Deletion: "PENDING_DELETION", Cases: []domain.Request{{
			ID: erasureCaseID, Kind: domain.KindErasure, Status: domain.StatusBlocked,
			Scope: domain.ScopeTenant, SubjectAccountID: itemID, ErasureMode: domain.ModeAnonymize,
			ReceivedAt: received, DueAt: received.Add(720 * time.Hour),
			Refusal: domain.Refusal{Code: "privacy.erasure_blocked_by_rule", Params: map[string]int{"rules": 2},
				At: received.Add(time.Hour)},
		}}}, nil
	}
	t.Cleanup(func() { recoveredCases = postgres.ReadRecoveredCases })
	stub := serveJSON(t, http.StatusOK, `{"cases":[{"id":"`+erasureCaseID+`","outcome":"REPLACED"}]}`)

	const dsn = "postgres://hubtask_app@recovered.hubtask.svc:5432/hubtask"
	code, out, errOut := invokeAgainst(t, stub, withProof(stub), "",
		"admin", "tenant", "replace-cases", replaceTenantID,
		"--recovery-point", "2026-08-16T00:00:00Z", "--from-cluster", dsn)
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if askedDSN != dsn || askedTenant != replaceTenantID {
		t.Errorf("read %q for %q", askedDSN, askedTenant)
	}
	if want := "/admin/tenants/" + replaceTenantID + ":replace-cases"; !strings.HasSuffix(stub.request.URL.Path, want) {
		t.Errorf("posted to %s", stub.request.URL.Path)
	}
	if proof := stub.request.Header.Get(stepUpHeader); proof != stepUpToken {
		t.Errorf("the proof did not travel: %q", proof)
	}
	var sent struct {
		RecoveryPoint string           `json:"recovery_point"`
		Cases         []map[string]any `json:"cases"`
	}
	if err := json.Unmarshal([]byte(stub.body), &sent); err != nil {
		t.Fatalf("the body is not JSON: %v", err)
	}
	if len(sent.Cases) != 1 || sent.Cases[0]["status"] != "BLOCKED" || sent.RecoveryPoint != "2026-08-16T00:00:00Z" {
		t.Fatalf("sent %s", stub.body)
	}
	refusal, _ := sent.Cases[0]["refusal"].(map[string]any)
	if params, _ := refusal["params"].(map[string]any); params["rules"] != "2" {
		t.Errorf("the reason travelled as %v", refusal)
	}
	if !strings.Contains(errOut, "PENDING_DELETION") || !strings.Contains(out, "REPLACED") {
		t.Errorf("out %q, err %q", out, errOut)
	}
}
