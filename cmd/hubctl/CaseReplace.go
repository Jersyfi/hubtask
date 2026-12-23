// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"context"
	"time"

	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/presentation/openapi"
)

// readRecoveredCases is how the temporary cluster is read; the command's tests replace it.
type readRecoveredCases func(
	ctx context.Context, dsn string, tenantID shared.ID, point time.Time, timeout time.Duration,
) (postgres.RecoveredCases, error)

var recoveredCases readRecoveredCases = postgres.ReadRecoveredCases

// caseRecord is one case as replaceCases takes it.
type caseRecord struct {
	ID               string         `json:"id"`
	Kind             string         `json:"kind"`
	Status           string         `json:"status"`
	Scope            string         `json:"scope"`
	ErasureMode      *string        `json:"erasure_mode,omitempty"`
	SubjectAccountID *string        `json:"subject_account_id,omitempty"`
	SubjectEmail     *string        `json:"subject_email,omitempty"`
	ReceivedAt       time.Time      `json:"received_at"`
	DueAt            time.Time      `json:"due_at"`
	CompletedAt      *time.Time     `json:"completed_at,omitempty"`
	HandledBy        *string        `json:"handled_by,omitempty"`
	RejectionReason  *string        `json:"rejection_reason,omitempty"`
	Notes            *string        `json:"notes,omitempty"`
	OriginalDueAt    *time.Time     `json:"original_due_at,omitempty"`
	ExtensionReason  *string        `json:"extension_reason,omitempty"`
	InformedOn       *string        `json:"informed_on,omitempty"`
	Refusal          *refusalRecord `json:"refusal,omitempty"`
}

type refusalRecord struct {
	Code   string            `json:"code"`
	Params map[string]string `json:"params"`
	At     time.Time         `json:"at"`
}

type caseReplaceRequest struct {
	RecoveryPoint time.Time    `json:"recovery_point"`
	Cases         []caseRecord `json:"cases"`
}

// adminTenantReplaceCases writes again the data subject cases of a rewound period
// (backup-restore.md §8.5), after the holds are placed again and before the erasures are carried
// out again. The cases are read from the temporary cluster recovered to the end of the WAL archive
// and sent in batches the operation accepts, each idempotent, each behind its own step-up: an
// erasure in progress is queued again and erases. Where the workspace's own deletion was requested
// or carried out after the point, the command says so: the operator decides.
func adminTenantReplaceCases(ctx context.Context, cli *CLI, args []string) error {
	const usage = "admin tenant replace-cases <id> --recovery-point <time> --from-cluster <dsn>"
	tenantID, rest, err := cli.takeID(args, usage)
	if err != nil {
		return err
	}
	flags := commandFlags(cli, "admin tenant", "replace-cases", "<id> --recovery-point <time> --from-cluster <dsn>")
	recoveryPoint := flags.String("recovery-point", "", "the moment the installation was recovered to, RFC 3339")
	fromCluster := flags.String("from-cluster", "",
		"the connection string of the temporary cluster recovered to the end of the WAL archive; "+
			"its password belongs in PGPASSWORD or a password file, not here")
	if err := parseCommand(flags, rest); err != nil {
		return err
	}
	if *recoveryPoint == "" || *fromCluster == "" {
		return usagef("admin tenant replace-cases needs --recovery-point and --from-cluster")
	}
	point, err := time.Parse(time.RFC3339, *recoveryPoint)
	if err != nil {
		return usagef("--recovery-point is not an RFC 3339 moment: %q", *recoveryPoint)
	}

	read, err := recoveredCases(ctx, *fromCluster, shared.ID(tenantID.String()), point,
		postgres.RecoveredErasuresTimeout)
	if err != nil {
		return err
	}
	if read.Deletion != "" {
		printf(cli.Err, "workspace %s stands %s in the temporary cluster; the recovery brought it back as it was at the point\n",
			tenantID, read.Deletion)
	}
	var all openapi.CaseReplaceResult
	if len(read.Cases) == 0 {
		printf(cli.Err, "the source holds no case of workspace %s received or moved after %s; nothing to write again\n",
			tenantID, point.UTC().Format(time.RFC3339))
		return cli.Emit(all, casesTable(all))
	}
	records := make([]caseRecord, 0, len(read.Cases))
	for _, request := range read.Cases {
		records = append(records, caseRecordOf(request))
	}
	client, err := cli.client()
	if err != nil {
		return err
	}
	batches := (len(records) + reapplyBatch - 1) / reapplyBatch
	err = cli.proveEach(ctx, client, "replace-cases", batches, func(n int, stepUp string) error {
		start := n * reapplyBatch
		batch := records[start:min(start+reapplyBatch, len(records))]
		var answered openapi.CaseReplaceResult
		if err := client.PostWithHeader(ctx, adminTenantsPath+"/"+tenantID.String()+":replace-cases",
			caseReplaceRequest{RecoveryPoint: point, Cases: batch}, stepUpProof(stepUp), &answered); err != nil {
			return err
		}
		all.Cases = append(all.Cases, answered.Cases...)
		return nil
	})
	if err != nil {
		// What the batches before the failed one wrote, so the operator sees it.
		if len(all.Cases) > 0 {
			_ = cli.Emit(all, casesTable(all))
		}
		return err
	}
	return cli.Emit(all, casesTable(all))
}

// caseRecordOf is one case as the operation takes it.
func caseRecordOf(request domain.Request) caseRecord {
	text := func(value string) *string {
		if value == "" {
			return nil
		}
		return &value
	}
	instant := func(at time.Time) *time.Time {
		if at.IsZero() {
			return nil
		}
		utc := at.UTC()
		return &utc
	}
	record := caseRecord{
		ID: request.ID.String(), Kind: string(request.Kind), Status: string(request.Status),
		Scope: string(request.Scope), ErasureMode: text(string(request.ErasureMode)),
		SubjectAccountID: text(request.SubjectAccountID.String()), SubjectEmail: text(request.SubjectEmail),
		ReceivedAt: request.ReceivedAt.UTC(), DueAt: request.DueAt.UTC(),
		CompletedAt: instant(request.CompletedAt), HandledBy: text(request.HandledBy.String()),
		RejectionReason: text(request.RejectionReason), Notes: text(request.Notes),
		OriginalDueAt:   instant(request.OriginalDueAt),
		ExtensionReason: text(string(request.ExtensionReason)),
	}
	if !request.InformedOn.IsZero() {
		record.InformedOn = text(request.InformedOn.String())
	}
	if !request.Refusal.IsZero() {
		record.Refusal = &refusalRecord{
			Code: request.Refusal.Code, Params: request.Refusal.ParamStrings(), At: request.Refusal.At.UTC(),
		}
	}
	return record
}

// casesTable says per case what happened.
func casesTable(result openapi.CaseReplaceResult) Table {
	rows := make([][]string, 0, len(result.Cases))
	for _, item := range result.Cases {
		code := ""
		if item.Code != nil {
			code = *item.Code
		}
		rows = append(rows, []string{item.Id.String(), string(item.Outcome), code})
	}
	return Table{Columns: []string{"id", "outcome", "code"}, Rows: rows}
}
