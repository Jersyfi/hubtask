// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	repository "github.com/Jersyfi/hubtask/core/application/repository/backup"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

// BackupImportRepository writes a tenant back in, one row at a time (backup-restore.md §8).
//
// The mirror of BackupExportRepository, and deliberately its opposite in shape: the export pages
// because it reads a whole tenant, and the import does not because it decides each row - against
// the conflict rule, against the deletion journal - and a batch would lose which of thirty rows it
// had skipped.
//
// The row travels as one jsonb value and is unpacked by `jsonb_populate_record` against the
// table's own row type. That is what keeps rule 9 true here: no byte of an archive ever becomes
// SQL text, not even a column name. A field the archive carries and the table no longer has is
// dropped by the unpacking, and a column the archive predates arrives NULL - which is what makes
// an archive from an older schema restorable at all.
type BackupImportRepository struct {
	// Generations answers whether a live document written now has a generation; nil answers no.
	Generations GenerationGate
}

// GenerationGate is the release gate of the live documents' generations (versioning-release.md §4).
type GenerationGate interface {
	KeepsGenerations(ctx context.Context) (bool, error)
}

func NewBackupImportRepository() BackupImportRepository { return BackupImportRepository{} }

var _ repository.Import = BackupImportRepository{}

// importer is one entity's three statements. See BackupImportTables.go for the table of them.
type importer struct {
	write func(ctx context.Context, queries *sqlc.Queries, payload []byte, overwrite bool) (int64, error)
	holds func(ctx context.Context, queries *sqlc.Queries, payload []byte) (bool, error)
	// clear is nil for the one entity that has none: the tenant row a restore is standing inside.
	clear func(ctx context.Context, queries *sqlc.Queries) (int64, error)
}

// Holds reports whether the tenant already has the row this data identifies.
func (r BackupImportRepository) Holds(
	ctx context.Context, table string, data map[string]any,
) (bool, error) {
	queries, entity, payload, err := r.prepare(ctx, table, data)
	if err != nil {
		return false, err
	}
	held, err := entity.holds(ctx, queries, payload)
	if err != nil {
		return false, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("asking whether %s holds a row: %w", table, err))
	}
	return held, nil
}

// Write inserts the row, or replaces it when overwrite is true.
func (r BackupImportRepository) Write(
	ctx context.Context, table string, data map[string]any, overwrite bool,
) (bool, error) {
	queries, entity, payload, err := r.prepare(ctx, table, data)
	if err != nil {
		return false, err
	}
	if table == "work_item" {
		// The trigger dates a restored entry's status from the restore rather than from its
		// creation, as a stand-in the archive's history replaces where it carries one (0357, 0381).
		if err := markRestoring(ctx); err != nil {
			return false, err
		}
	}
	write := entity.write
	if table == "realtime_document" && r.Generations != nil {
		kept, err := r.Generations.KeepsGenerations(ctx)
		if err != nil {
			return false, err
		}
		write = func(ctx context.Context, queries *sqlc.Queries, payload []byte, overwrite bool) (int64, error) {
			return queries.ImportRealtimeDocument(ctx, sqlc.ImportRealtimeDocumentParams{
				Payload: payload, Overwrite: overwrite, GateOpen: kept,
			})
		}
	}
	written, err := write(ctx, queries, payload, overwrite)
	if err != nil {
		if conflict := rowConflict(err, table, data); conflict != nil {
			return false, conflict
		}
		return false, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("importing a row into %s: %w", table, err))
	}
	return written > 0, nil
}

func markRestoring(ctx context.Context) error {
	tx, ok := txFromContext(ctx)
	if !ok {
		return shared.ErrInternal.WithDetail("postgres.scope_missing")
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('hubtask.restoring', 'on', true)`); err != nil {
		return shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("marking the restore: %w", err))
	}
	return nil
}

// rowConflict turns a unique index refusing an archive's row into the conflict it is, rather
// than into a database error the queue retries: the next attempt meets the same row.
// A container's name is the one collision with words of its own - the same code CreateContainer
// answers, so that one fact has one sentence - and any other index is named by its constraint,
// which is the schema's vocabulary and not content.
//
// A foreign key refusing the row is answered the same way: the row names something - by identity
// or by key - that neither the archive nor the workspace holds, and every attempt meets that again.
// So is a row refused for what it holds (`backup.row_refused`). The restore stops with the
// constraint named rather than writing the row without it.
func rowConflict(err error, table string, data map[string]any) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return nil
	}
	if pgErr.Code == foreignKeyViolation {
		return shared.ErrConflict.
			WithDetail("backup.row_dangles").
			WithParams(map[string]string{"constraint": pgErr.ConstraintName}).
			WithCause(fmt.Errorf("importing a row into %s: %w", table, err))
	}
	if pgErr.Code == "23514" || pgErr.Code == "23502" || strings.HasPrefix(pgErr.Code, "22") {
		// A check it fails, a column it leaves empty, a value no column takes (class 22, a zero
		// byte among them): named by the constraint, or the table where there is none.
		named := pgErr.ConstraintName
		if named == "" {
			named = table
		}
		return shared.ErrConflict.
			WithDetail("backup.row_refused").
			WithParams(map[string]string{"constraint": named}).
			WithCause(fmt.Errorf("importing a row into %s: %w", table, err))
	}
	if pgErr.Code != uniqueViolation {
		return nil
	}
	if pgErr.ConstraintName == containerNameIndex {
		name, _ := data["name"].(string)
		return shared.ErrConflict.
			WithDetail("containers.name_taken").
			WithParams(map[string]string{"name": name}).
			WithCause(fmt.Errorf("importing a row into %s: %w", table, err))
	}
	return shared.ErrConflict.
		WithDetail("backup.row_conflicts").
		WithParams(map[string]string{"constraint": pgErr.ConstraintName}).
		WithCause(fmt.Errorf("importing a row into %s: %w", table, err))
}

// Clear empties one table within the tenant.
func (r BackupImportRepository) Clear(ctx context.Context, table string) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	entity, known := importers[table]
	if !known || entity.clear == nil {
		return 0, shared.Internalf("postgres: %s cannot be cleared", table)
	}
	removed, err := entity.clear(ctx, queries)
	if err != nil {
		return 0, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("clearing %s: %w", table, err))
	}
	return int(removed), nil
}

// prepare is what all three share: the transaction, the entity's statements, and the row as jsonb.
func (r BackupImportRepository) prepare(
	ctx context.Context, table string, data map[string]any,
) (*sqlc.Queries, importer, []byte, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, importer{}, nil, err
	}
	entity, known := importers[table]
	if !known {
		// An entity this build has no statement for. A defect rather than input: the archive's
		// entity list and this table are kept in step by a test, so an unknown name here means one
		// of the two has moved without the other.
		return nil, importer{}, nil, shared.Internalf("postgres: no import statement for %s", table)
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return nil, importer{}, nil, shared.Internalf("postgres: a row of %s could not be encoded: %w", table, err)
	}
	return queries, entity, payload, nil
}

// ImportableTables answers the tables this build can write a restore into. It is what the test
// beside the archive's entity list compares against, so that an entity added to the archive
// without a statement here fails the gate rather than a restore.
func ImportableTables() []string {
	tables := make([]string, 0, len(importers))
	for table := range importers {
		tables = append(tables, table)
	}
	return tables
}
