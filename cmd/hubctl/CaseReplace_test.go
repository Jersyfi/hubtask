// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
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

// manyCases is one more case than a batch holds: two batches, each behind its own proof.
func manyCases() []domain.Request {
	received := time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC)
	cases := make([]domain.Request, reapplyBatch+1)
	for i := range cases {
		cases[i] = domain.Request{
			ID:   shared.ID(fmt.Sprintf("0192f000-0000-7000-8000-%012d", i)),
			Kind: domain.KindAccess, Status: domain.StatusReceived, Scope: domain.ScopeTenant,
			SubjectAccountID: itemID, ReceivedAt: received, DueAt: received.Add(720 * time.Hour),
		}
	}
	return cases
}

// The server spends a proof on the one request it is presented to, so each batch carries its own
// from the environment, in order (C-48).
func TestReplacingCasesSpendsOneProofPerBatch(t *testing.T) {
	recoveredCases = func(context.Context, string, shared.ID, time.Time, time.Duration) (postgres.RecoveredCases, error) {
		return postgres.RecoveredCases{Cases: manyCases()}, nil
	}
	t.Cleanup(func() { recoveredCases = postgres.ReadRecoveredCases })
	var proofs []string
	stub := serve(t, func(w http.ResponseWriter, r *http.Request) {
		proofs = append(proofs, r.Header.Get(stepUpHeader))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cases":[]}`))
	})
	env := signedIn(stub)
	env[envStepUp] = "hbt_" + "sup_first hbt_" + "sup_second"

	code, _, errOut := invokeAgainst(t, stub, env, "", "admin", "tenant", "replace-cases", replaceTenantID,
		"--recovery-point", "2026-08-16T00:00:00Z", "--from-cluster", "postgres://recovered/hubtask")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if want := []string{"hbt_" + "sup_first", "hbt_" + "sup_second"}; !slices.Equal(proofs, want) {
		t.Errorf("the batches carried %q", proofs)
	}
}

// Fewer proofs than batches is refused before anything is sent: a run cut short after its first
// batch would leave the rest unsent, and the message says how many proofs the run needs.
func TestReplacingCasesWithTooFewProofsSendsNothing(t *testing.T) {
	recoveredCases = func(context.Context, string, shared.ID, time.Time, time.Duration) (postgres.RecoveredCases, error) {
		return postgres.RecoveredCases{Cases: manyCases()}, nil
	}
	t.Cleanup(func() { recoveredCases = postgres.ReadRecoveredCases })
	sent := 0
	stub := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		sent++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cases":[]}`))
	})

	code, _, errOut := invokeAgainst(t, stub, withProof(stub), "", "admin", "tenant", "replace-cases", replaceTenantID,
		"--recovery-point", "2026-08-16T00:00:00Z", "--from-cluster", "postgres://recovered/hubtask")
	if code == exitOK || sent != 0 {
		t.Fatalf("exit %d after %d requests", code, sent)
	}
	if !strings.Contains(errOut, "2 batches") || !strings.Contains(errOut, "holds 1") {
		t.Errorf("the refusal reads %q", errOut)
	}
}

// A batch the server refuses ends the run: the error names the batch and how many went through,
// and the answers gathered before it are printed, so the operator sees what was written.
func TestReplacingCasesNamesTheBatchThatFailed(t *testing.T) {
	recoveredCases = func(context.Context, string, shared.ID, time.Time, time.Duration) (postgres.RecoveredCases, error) {
		return postgres.RecoveredCases{Cases: manyCases()}, nil
	}
	t.Cleanup(func() { recoveredCases = postgres.ReadRecoveredCases })
	sent := 0
	stub := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		sent++
		w.Header().Set("Content-Type", "application/json")
		if sent > 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":"unavailable","status":503}`))
			return
		}
		_, _ = w.Write([]byte(`{"cases":[{"id":"0192f000-0000-7000-8000-00000000aaa1","outcome":"REPLACED"}]}`))
	})
	env := signedIn(stub)
	env[envStepUp] = "hbt_" + "sup_first hbt_" + "sup_second"

	code, out, errOut := invokeAgainst(t, stub, env, "", "admin", "tenant", "replace-cases", replaceTenantID,
		"--recovery-point", "2026-08-16T00:00:00Z", "--from-cluster", "postgres://recovered/hubtask")
	if code == exitOK {
		t.Fatalf("exit %d after a refused batch", code)
	}
	if !strings.Contains(errOut, "batch 2 of 2") || !strings.Contains(errOut, "1 went through") {
		t.Errorf("the error reads %q", errOut)
	}
	if !strings.Contains(out, "0192f000-0000-7000-8000-00000000aaa1") {
		t.Errorf("the first batch's answers were not printed: %q", out)
	}
}
