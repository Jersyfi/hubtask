// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

// RecoveredCases is what the temporary cluster holds of one workspace's data subject cases after
// the recovery point, and where the workspace's own deletion stood.
type RecoveredCases struct {
	Cases []domain.Request
	// Deletion is the workspace's status where a deletion was requested or carried out - its
	// status, PENDING_DELETION or DELETED - and GONE where the cluster holds no such workspace;
	// empty for a workspace in use.
	Deletion string
}

// ReadRecoveredCases answers one workspace's cases received or moved after the recovery point, as
// the temporary cluster recovered to the end of the WAL archive holds them (backup-restore.md
// §8.5). Read through the transaction wrapper under the workspace's scope, with the workspace named
// in the statements too (ReadRecoveredHolds' reason).
func ReadRecoveredCases(
	ctx context.Context, dsn string, tenantID shared.ID, recoveryPoint time.Time, timeout time.Duration,
) (RecoveredCases, error) {
	if tenantID.IsZero() {
		return RecoveredCases{}, shared.ErrInternal.WithDetail("postgres.scope_missing")
	}
	cfg, err := recoveredHoldsSource(dsn, timeout)
	if err != nil {
		return RecoveredCases{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return RecoveredCases{}, shared.ErrUnavailable.WithDetail("postgres.pool_unavailable").
			WithCause(fmt.Errorf("opening the temporary cluster: %w", err))
	}
	defer pool.Close()

	var read RecoveredCases
	err = NewUnitOfWork(pool).WithinReadOnly(ctx, persistence.Scope{TenantID: tenantID},
		func(ctx context.Context) error {
			queries, err := queriesFrom(ctx)
			if err != nil {
				return err
			}
			deletion, err := queries.RecoveredWorkspaceDeletion(ctx)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				read.Deletion = "GONE"
			case err != nil:
				return shared.ErrUnavailable.WithDetail("postgres.query_failed").
					WithCause(fmt.Errorf("reading the temporary cluster's workspace: %w", err))
			case deletion.DeletedAt.Valid:
				read.Deletion = "DELETED"
			case deletion.Status == "PENDING_DELETION":
				read.Deletion = deletion.Status
			}
			rows, err := queries.RecoveredDataSubjectRequests(ctx, timestampOf(recoveryPoint))
			if err != nil {
				return shared.ErrUnavailable.WithDetail("postgres.query_failed").
					WithCause(fmt.Errorf("reading the temporary cluster's cases: %w", err))
			}
			read.Cases = make([]domain.Request, 0, len(rows))
			for _, row := range rows {
				request, err := requestFrom(sqlc.ListDataSubjectRequestsRow(row))
				if err != nil {
					return err
				}
				read.Cases = append(read.Cases, request)
			}
			return nil
		})
	if err != nil {
		return RecoveredCases{}, err
	}
	return read, nil
}
