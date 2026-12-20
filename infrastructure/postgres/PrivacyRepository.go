// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	repository "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

// Data subject rights, stored (data-protection.md §4).
//
// Nothing here names a tenant: the transaction the caller opened decided that, and row level
// security applies it to every statement (ADR-0010). That holds for the installation-wide case as
// well - what crosses the boundary is a list of tenant identifiers, and the collection that follows
// opens one ordinary transaction per tenant.
type PrivacyRepository struct {
	cursors security.CursorCodec
}

func NewPrivacyRepository(cursors security.CursorCodec) PrivacyRepository {
	return PrivacyRepository{cursors: cursors}
}

var (
	_ repository.Requests     = PrivacyRepository{}
	_ repository.Consents     = PrivacyRepository{}
	_ repository.Subjects     = PrivacyRepository{}
	_ repository.Pseudonyms   = PrivacyRepository{}
	_ repository.Erasure      = PrivacyRepository{}
	_ repository.Restrictions = PrivacyRepository{}
	_ repository.OwnKudos     = PrivacyRepository{}
)

// Insert records a new case.
func (r PrivacyRepository) Insert(ctx context.Context, request domain.Request) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}

	id, err := uuidOf(request.ID)
	if err != nil {
		return err
	}
	subject, err := optionalUUID(request.SubjectAccountID)
	if err != nil {
		return err
	}
	handler, err := optionalUUID(request.HandledBy)
	if err != nil {
		return err
	}
	target, err := optionalUUID(request.TargetID)
	if err != nil {
		return err
	}

	if err := queries.InsertDataSubjectRequest(ctx, sqlc.InsertDataSubjectRequestParams{
		ID: id, SubjectAccountID: subject, SubjectEmail: optionalText(request.SubjectEmail),
		Kind: string(request.Kind), Status: string(request.Status), Scope: string(request.Scope),
		ErasureMode: optionalText(string(request.ErasureMode)),
		ReceivedAt:  timestampOf(request.ReceivedAt), DueAt: timestampOf(request.DueAt),
		HandledBy: handler, TargetID: target, Notes: optionalText(request.Notes),
	}); err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("recording a data subject request: %w", err))
	}
	return nil
}

// Find answers one case.
func (r PrivacyRepository) Find(ctx context.Context, id shared.ID) (domain.Request, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return domain.Request{}, err
	}
	key, err := uuidOf(id)
	if err != nil {
		return domain.Request{}, err
	}

	row, err := queries.FindDataSubjectRequest(ctx, key)
	switch {
	case IsNoRows(err):
		return domain.Request{}, shared.ErrNotFound.
			WithDetail(domain.CodeRequestNotFound).
			WithParams(map[string]string{"request_id": id.String()})
	case err != nil:
		return domain.Request{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading a data subject request: %w", err))
	}
	return requestFrom(sqlc.ListDataSubjectRequestsRow(row))
}

// Save writes a case back after the domain has moved it.
func (r PrivacyRepository) Save(ctx context.Context, request domain.Request) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}

	id, err := uuidOf(request.ID)
	if err != nil {
		return false, err
	}
	handler, err := optionalUUID(request.HandledBy)
	if err != nil {
		return false, err
	}
	target, err := optionalUUID(request.TargetID)
	if err != nil {
		return false, err
	}
	subject, err := optionalUUID(request.SubjectAccountID)
	if err != nil {
		return false, err
	}

	code, params, at, err := refusalColumns(request.Refusal)
	if err != nil {
		return false, err
	}

	rows, err := queries.UpdateDataSubjectRequest(ctx, sqlc.UpdateDataSubjectRequestParams{
		ID: id, Status: string(request.Status),
		ErasureMode:      optionalText(string(request.ErasureMode)),
		HandledBy:        handler,
		RejectionReason:  optionalText(request.RejectionReason),
		CompletedAt:      optionalInstant(request.CompletedAt),
		TargetID:         target,
		ResultArchive:    optionalText(request.ResultArchive),
		SubjectAccountID: subject,
		Notes:            optionalText(request.Notes),
		RefusalCode:      code, RefusalParams: params, RefusedAt: at,
	})
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing a data subject request: %w", err))
	}
	return rows > 0, nil
}

// Block sets a case waiting with its refusal, guarded on its being in progress.
func (r PrivacyRepository) Block(ctx context.Context, request domain.Request) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	id, err := uuidOf(request.ID)
	if err != nil {
		return false, err
	}
	code, params, at, err := refusalColumns(request.Refusal)
	if err != nil {
		return false, err
	}
	if code == nil {
		return false, shared.Internalf("postgres: a case set waiting without its reason")
	}
	rows, err := queries.BlockDataSubjectRequest(ctx, sqlc.BlockDataSubjectRequestParams{
		ID: id, RefusalCode: code, RefusalParams: params, RefusedAt: at,
	})
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("blocking a data subject request: %w", err))
	}
	return rows > 0, nil
}

// refusalColumns writes a refusal as its three columns, all null for none.
func refusalColumns(refusal domain.Refusal) (*string, []byte, pgtype.Timestamptz, error) {
	if refusal.IsZero() {
		return nil, nil, pgtype.Timestamptz{}, nil
	}
	params, err := json.Marshal(refusal.Params)
	if err != nil {
		return nil, nil, pgtype.Timestamptz{}, shared.Internalf("postgres: a refusal's counts: %v", err)
	}
	code := refusal.Code
	return &code, params, timestampOf(refusal.At), nil
}

// refusalFrom reads the three columns back; a row without a code has no refusal.
func refusalFrom(code *string, params []byte, at pgtype.Timestamptz) (domain.Refusal, error) {
	if code == nil {
		return domain.Refusal{}, nil
	}
	counts := map[string]int{}
	if err := json.Unmarshal(params, &counts); err != nil {
		return domain.Refusal{}, shared.Internalf("postgres: a stored refusal's counts: %v", err)
	}
	return domain.Refusal{Code: *code, Params: counts, At: timeFrom(at)}, nil
}

// Extend writes an extension, guarded on the conditions the domain checked.
func (r PrivacyRepository) Extend(
	ctx context.Context, request domain.Request, now time.Time,
) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	id, err := uuidOf(request.ID)
	if err != nil {
		return false, err
	}

	reason := string(request.ExtensionReason)
	rows, err := queries.ExtendDataSubjectRequest(ctx, sqlc.ExtendDataSubjectRequestParams{
		ID: id, DueAt: timestampOf(request.DueAt), ExtensionReason: &reason,
		InformedOn: dateOf(request.InformedOn), Now: timestampOf(now),
	})
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("extending a data subject request: %w", err))
	}
	return rows > 0, nil
}

// List answers one page of the cases, soonest deadline first.
func (r PrivacyRepository) List(
	ctx context.Context, filter repository.Filter,
) (repository.Page, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return repository.Page{}, err
	}
	boundary, err := requestCursor(r.cursors, filter.Cursor)
	if err != nil {
		return repository.Page{}, err
	}

	rows, err := queries.ListDataSubjectRequests(ctx, sqlc.ListDataSubjectRequestsParams{
		IncludeClosed: filter.IncludeClosed,
		Status:        optionalText(string(filter.Status)),
		Kind:          optionalText(string(filter.Kind)),
		DueBefore:     timestampOf(filter.DueBefore),
		CursorDueAt:   boundary.dueAt,
		CursorID:      boundary.id,
		PageSize:      pageProbe(filter.Size),
	})
	if err != nil {
		return repository.Page{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the data subject requests: %w", err))
	}

	requests := make([]domain.Request, 0, len(rows))
	for _, row := range rows {
		request, err := requestFrom(row)
		if err != nil {
			return repository.Page{}, err
		}
		requests = append(requests, request)
	}

	kept, info := pageOf(requests, filter.Size, r.cursors, func(request domain.Request) security.Position {
		return security.At(request.DueAt.UTC().Format(time.RFC3339Nano), request.ID)
	})
	return repository.Page{
		Requests: kept,
		Info:     repository.PageInfo{NextCursor: info.NextCursor, HasMore: info.HasMore},
	}, nil
}

// Deadlines is the reading behind alert A-19.
func (r PrivacyRepository) Deadlines(
	ctx context.Context, now time.Time,
) (repository.Deadlines, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return repository.Deadlines{}, err
	}

	row, err := queries.OverdueRequestCount(ctx, timestampOf(now))
	if err != nil {
		return repository.Deadlines{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("counting the open data subject requests: %w", err))
	}

	deadlines := repository.Deadlines{Overdue: int(row.Overdue), Open: int(row.OpenCases)}
	if next, ok := row.NextDueAt.(time.Time); ok {
		deadlines.NextDueAt = next.UTC()
	}
	return deadlines, nil
}

// Withdraw ends every standing consent of an account for a purpose.
func (r PrivacyRepository) Withdraw(
	ctx context.Context, accountID shared.ID, purpose string, at time.Time,
) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	account, err := optionalUUID(accountID)
	if err != nil {
		return 0, err
	}

	rows, err := queries.RevokeConsent(ctx, sqlc.RevokeConsentParams{
		RevokedAt: timestampOf(at), Purpose: purpose, AccountID: account,
	})
	if err != nil {
		return 0, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("withdrawing a consent: %w", err))
	}
	return int(rows), nil
}

// Record writes one consent record.
func (r PrivacyRepository) Record(ctx context.Context, consent domain.Consent) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}

	id, err := uuidOf(consent.ID)
	if err != nil {
		return err
	}
	account, err := optionalUUID(consent.AccountID)
	if err != nil {
		return err
	}

	if err := queries.InsertConsentRecord(ctx, sqlc.InsertConsentRecordParams{
		ID: id, AccountID: account, Purpose: consent.Purpose, Granted: consent.Granted,
		GrantedAt: timestampOf(consent.GrantedAt), RevokedAt: optionalInstant(consent.RevokedAt),
		Source: optionalText(consent.Source),
	}); err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("recording a consent: %w", err))
	}
	return nil
}

// Latest answers the most recent record for an account and a purpose.
func (r PrivacyRepository) Latest(
	ctx context.Context, accountID shared.ID, purpose string,
) (domain.Consent, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return domain.Consent{}, err
	}
	account, err := optionalUUID(accountID)
	if err != nil {
		return domain.Consent{}, err
	}

	row, err := queries.LatestConsent(ctx, sqlc.LatestConsentParams{
		Purpose: purpose, AccountID: account,
	})
	switch {
	case IsNoRows(err):
		return domain.Consent{}, shared.ErrNotFound.WithDetail(domain.CodeConsentNotFound)
	case err != nil:
		return domain.Consent{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading a consent: %w", err))
	}

	id, err := idFrom(row.ID)
	if err != nil {
		return domain.Consent{}, err
	}
	consentAccount, err := optionalID(row.AccountID)
	if err != nil {
		return domain.Consent{}, err
	}
	return domain.Consent{
		ID: id, AccountID: consentAccount, Purpose: row.Purpose, Granted: row.Granted,
		GrantedAt: timeFrom(row.GrantedAt), RevokedAt: timeFrom(row.RevokedAt),
		Source: stringFrom(row.Source),
	}, nil
}

// SetStatus writes an account's status.
func (r PrivacyRepository) SetStatus(
	ctx context.Context, id shared.ID, status string, at time.Time,
) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	key, err := uuidOf(id)
	if err != nil {
		return false, err
	}

	rows, err := queries.SetAccountStatus(ctx, sqlc.SetAccountStatusParams{
		ID: key, Status: sqlc.AccountStatus(status), UpdatedAt: timestampOf(at),
	})
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("setting an account status: %w", err))
	}
	return rows > 0, nil
}

// LockStatus answers an account's status with its row locked. Another workspace's account is hidden
// by row level security and answers as not found.
func (r PrivacyRepository) LockStatus(
	ctx context.Context, id shared.ID,
) (repository.LockedAccount, bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return repository.LockedAccount{}, false, err
	}
	key, err := uuidOf(id)
	if err != nil {
		return repository.LockedAccount{}, false, err
	}

	row, err := queries.LockAccountStatus(ctx, key)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return repository.LockedAccount{}, false, nil
	case err != nil:
		return repository.LockedAccount{}, false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("locking an account's status: %w", err))
	}
	return repository.LockedAccount{
		Status: identity.AccountStatus(row.Status), InvitationOpen: row.InvitationOpen,
	}, true, nil
}

// Tenants answers the workspaces in which one address is a member.
//
// The one cross-tenant read in this adapter, and it is a function call rather than a query: it
// answers identifiers and nothing else, and `SET LOCAL app.tenant_id` is not relaxed for it
// (db/migrations/0044_privacy_requests.sql).
func (r PrivacyRepository) Tenants(ctx context.Context, email string) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := queries.SubjectTenants(ctx, email)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the workspaces of a data subject: %w", err))
	}

	tenants := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		tenant, err := idFrom(row)
		if err != nil {
			return nil, err
		}
		tenants = append(tenants, tenant)
	}
	return tenants, nil
}

// Assign maps one actor to one pseudonym.
func (r PrivacyRepository) Assign(
	ctx context.Context, actorID shared.ID, pseudonym, reason string, at time.Time,
) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	actor, err := uuidOf(actorID)
	if err != nil {
		return err
	}

	if err := queries.InsertAuditPseudonym(ctx, sqlc.InsertAuditPseudonymParams{
		ActorID: actor, Pseudonym: pseudonym, Reason: reason, CreatedAt: timestampOf(at),
	}); err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("recording an audit pseudonym: %w", err))
	}
	return nil
}

// For answers the pseudonyms of the actors named.
func (r PrivacyRepository) For(
	ctx context.Context, actorIDs []shared.ID,
) (map[shared.ID]string, error) {
	pseudonyms := map[shared.ID]string{}
	if len(actorIDs) == 0 {
		return pseudonyms, nil
	}

	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}

	keys := make([]pgtype.UUID, 0, len(actorIDs))
	for _, actorID := range actorIDs {
		key, err := uuidOf(actorID)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}

	rows, err := queries.AuditPseudonyms(ctx, keys)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the audit pseudonyms: %w", err))
	}
	for _, row := range rows {
		actor, err := idFrom(row.ActorID)
		if err != nil {
			return nil, err
		}
		pseudonyms[actor] = row.Pseudonym
	}
	return pseudonyms, nil
}

// requestBoundary is a decoded cursor: the deadline and the case the page continues after.
type requestBoundary struct {
	dueAt pgtype.Timestamptz
	id    pgtype.UUID
}

func requestCursor(cursors security.CursorCodec, cursor string) (requestBoundary, error) {
	if cursor == "" {
		return requestBoundary{}, nil
	}

	position, err := cursors.Decode(cursor)
	if err != nil {
		return requestBoundary{}, err
	}
	dueAt, err := time.Parse(time.RFC3339Nano, position.SortKey())
	if err != nil {
		return requestBoundary{}, shared.ErrValidation.
			WithDetail("shared.cursor_invalid").WithCause(err)
	}
	id, err := uuidOf(position.ID)
	if err != nil {
		return requestBoundary{}, err
	}
	return requestBoundary{dueAt: timestampOf(dueAt), id: id}, nil
}

// requestFrom maps one row onto the case.
func requestFrom(row sqlc.ListDataSubjectRequestsRow) (domain.Request, error) {
	id, err := idFrom(row.ID)
	if err != nil {
		return domain.Request{}, err
	}
	subject, err := optionalID(row.SubjectAccountID)
	if err != nil {
		return domain.Request{}, err
	}
	handler, err := optionalID(row.HandledBy)
	if err != nil {
		return domain.Request{}, err
	}
	target, err := optionalID(row.TargetID)
	if err != nil {
		return domain.Request{}, err
	}
	refusal, err := refusalFrom(row.RefusalCode, row.RefusalParams, row.RefusedAt)
	if err != nil {
		return domain.Request{}, err
	}

	return domain.Request{
		ID: id, Kind: domain.Kind(row.Kind), Status: domain.Status(row.Status),
		Scope: domain.Scope(row.Scope), SubjectAccountID: subject,
		SubjectEmail: stringFrom(row.SubjectEmail),
		ErasureMode:  domain.ErasureMode(stringFrom(row.ErasureMode)),
		ReceivedAt:   timeFrom(row.ReceivedAt), DueAt: timeFrom(row.DueAt),
		CompletedAt: timeFrom(row.CompletedAt), HandledBy: handler,
		RejectionReason: stringFrom(row.RejectionReason),
		TargetID:        target, ResultArchive: stringFrom(row.ResultArchive),
		Notes:           stringFrom(row.Notes),
		OriginalDueAt:   timeFrom(row.OriginalDueAt),
		ExtensionReason: domain.ExtensionReason(stringFrom(row.ExtensionReason)),
		InformedOn:      dayFrom(row.InformedOn),
		Refusal:         refusal,
	}, nil
}

// dateOf and dayFrom carry a calendar day through a `date` column, which pgx reads and writes as
// midnight UTC: the day's own fields, never an instant converted through a zone.
func dateOf(day domain.Day) pgtype.Date {
	if day.IsZero() {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: day.Midnight(), Valid: true}
}

func dayFrom(value pgtype.Date) domain.Day {
	if !value.Valid {
		return domain.Day{}
	}
	return domain.DayOf(value.Time, time.UTC)
}

// optionalInstant is timestampOf for a moment that may be absent: the zero time reaches the column
// as NULL rather than as a moment in 1970.
func optionalInstant(value time.Time) pgtype.Timestamptz {
	if value.IsZero() {
		return pgtype.Timestamptz{}
	}
	return timestampOf(value)
}

// The erasure, one storage location at a time (data-protection.md §5).

// Anonymise keeps the row and takes everything of the person's out of it.
func (r PrivacyRepository) Anonymise(
	ctx context.Context, accountID shared.ID, marker string, at time.Time,
) (bool, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return false, err
	}

	rows, err := queries.AnonymiseAccount(ctx, sqlc.AnonymiseAccountParams{
		ID: id, Marker: marker, UpdatedAt: timestampOf(at),
	})
	if err != nil {
		return false, erasureFailed("anonymising an account", err)
	}
	// The account's unfinished steps go with its identifiers: an address waiting for its
	// confirmation is the person's, and a link that still worked would give the erased row one.
	if _, err := queries.DeleteAccountPending(ctx, id); err != nil {
		return false, erasureFailed("removing an account's pending steps", err)
	}
	return rows > 0, nil
}

// Delete removes the account and lets the cascades take the rest.
func (r PrivacyRepository) Delete(ctx context.Context, accountID shared.ID) (bool, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return false, err
	}

	rows, err := queries.DeleteAccount(ctx, id)
	if err != nil {
		return false, erasureFailed("deleting an account", err)
	}
	return rows > 0, nil
}

// RevokeCredentials removes every token, feed, device and passkey of the person, and ends their
// open invitation.
func (r PrivacyRepository) RevokeCredentials(
	ctx context.Context, accountID shared.ID, at time.Time,
) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}

	removed := int64(0)
	for what, remove := range map[string]func(context.Context, pgtype.UUID) (int64, error){
		"the access tokens":  queries.DeleteCredentialsOfAccount,
		"the calendar feeds": queries.DeleteFeedsOfAccount,
		"the sync devices":   queries.DeleteDevicesOfAccount,
	} {
		rows, err := remove(ctx, id)
		if err != nil {
			return 0, erasureFailed("removing "+what+" of an account", err)
		}
		removed += rows
	}
	rows, err := queries.EndInvitationOfAccount(ctx, sqlc.EndInvitationOfAccountParams{
		AccountID: id, At: timestampOf(at),
	})
	if err != nil {
		return 0, erasureFailed("ending the invitation of an account", err)
	}
	return int(removed + rows), nil
}

// EndSignIn is the erasure's sign-in step (data-protection.md §4.1). Every statement stays in the
// transaction's workspace by row level security.
func (r PrivacyRepository) EndSignIn(
	ctx context.Context, accountID shared.ID, accountEnds bool, at time.Time,
) (repository.SignInEnded, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return repository.SignInEnded{}, err
	}
	var ended repository.SignInEnded
	count := func(into *int, what string, rows int64, err error) error {
		if err != nil {
			return erasureFailed("ending "+what+" of an account", err)
		}
		*into += int(rows)
		return nil
	}

	for what, remove := range map[string]func(context.Context, pgtype.UUID) (int64, error){
		"the file store connections":    queries.DeleteFileStoreConnectionsOfAccount,
		"the file store authorisations": queries.DeleteFileStoreAuthorizationsOfAccount,
		"the calendar authorisations":   queries.DeleteCalendarPushAuthorizationsOfAccount,
	} {
		rows, err := remove(ctx, id)
		if err := count(&ended.Connections, what, rows, err); err != nil {
			return repository.SignInEnded{}, err
		}
	}
	if !accountEnds {
		return ended, nil
	}

	for _, step := range []struct {
		what   string
		into   *int
		remove func(context.Context, pgtype.UUID) (int64, error)
	}{
		{"the second factor", &ended.SecondFactors, queries.DisableMfa},
		{"the recovery codes", &ended.RecoveryCodes, queries.DeleteRecoveryCodes},
		{"the earlier passwords", &ended.Passwords, queries.DeletePasswordHistoryOfAccount},
		{"the provider links", &ended.ProviderLinks, queries.UnlinkAccountIdentities},
		{"the passkeys", &ended.Passkeys, queries.DeletePasskeysOfAccount},
	} {
		rows, err := step.remove(ctx, id)
		if err := count(step.into, step.what, rows, err); err != nil {
			return repository.SignInEnded{}, err
		}
	}
	rows, err := queries.RevokeAllSessionsForAccount(ctx, sqlc.RevokeAllSessionsForAccountParams{
		AccountID: id, RevokedAt: timestampOf(at),
	})
	if err := count(&ended.Sessions, "the open sessions", rows, err); err != nil {
		return repository.SignInEnded{}, err
	}
	rows, err = queries.RevokeOauthGrantsOfAccount(ctx, sqlc.RevokeOauthGrantsOfAccountParams{
		AccountID: id, RevokedAt: timestampOf(at),
	})
	if err := count(&ended.AppGrants, "the app grants", rows, err); err != nil {
		return repository.SignInEnded{}, err
	}
	return ended, nil
}

// DiscardNotifications removes what was sent to them and what was about to be, and the mark of an
// address the mail server refused. The count is of the notifications.
func (r PrivacyRepository) DiscardNotifications(
	ctx context.Context, accountID shared.ID,
) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}

	rows, err := queries.DeleteNotificationsOfAccount(ctx, id)
	if err != nil {
		return 0, erasureFailed("removing the notifications of an account", err)
	}
	if _, err := queries.DeleteMailUndeliverableOfAccount(ctx, id); err != nil {
		return 0, erasureFailed("removing the undeliverable mark of an account", err)
	}
	return int(rows), nil
}

// DiscardPersonalRules removes the person's own rules, and their runs by the cascade.
func (r PrivacyRepository) DiscardPersonalRules(ctx context.Context, accountID shared.ID) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}
	rows, err := queries.DeletePersonalRulesOfAccount(ctx, id)
	if err != nil {
		return 0, erasureFailed("removing the own rules of an account", err)
	}
	return int(rows), nil
}

// DiscardAiDrafts removes what AI drafted for the person alone, and the words they asked with.
func (r PrivacyRepository) DiscardAiDrafts(ctx context.Context, accountID shared.ID) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}
	drafts, err := queries.DeleteAiDraftsOfAccount(ctx, id)
	if err != nil {
		return 0, erasureFailed("removing the AI drafts of an account", err)
	}
	asked, err := queries.DeleteAiRequestsOfAccount(ctx, id)
	if err != nil {
		return 0, erasureFailed("removing the held AI requests of an account", err)
	}
	return int(drafts + asked), nil
}

// DiscardKudos removes the kudos the person gave and received.
func (r PrivacyRepository) DiscardKudos(ctx context.Context, accountID shared.ID) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}
	rows, err := queries.DeleteKudosOfAccount(ctx, id)
	if err != nil {
		return 0, erasureFailed("removing the kudos of an account", err)
	}
	return int(rows), nil
}

// DiscardArrangements removes the person's digests, private dashboards, delegations, chat links, own
// settings, and which posts they saw, confirmed and reacted to.
func (r PrivacyRepository) DiscardArrangements(ctx context.Context, accountID shared.ID) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}
	removed := int64(0)
	for what, remove := range map[string]func(context.Context, pgtype.UUID) (int64, error){
		"the digests":            queries.DeleteDigestsOfAccount,
		"the private dashboards": queries.DeletePrivateDashboardsOfAccount,
		"the delegations":        queries.DeleteDelegationsOfAccount,
		"the chat links":         queries.DeleteChatLinksOfAccount,
		"the own settings":       queries.DeletePersonSettingsOfAccount,
		// What the person saw, confirmed and reacted to under posts (UC-DOC-18 check 6), and the
		// hubs whose posts they follow.
		"the posts seen":      queries.DeletePostReadsOfAccount,
		"the confirmations":   queries.DeletePostConfirmationsOfAccount,
		"the reactions given": queries.DeletePostReactionsOfAccount,
		"the posts followed":  queries.DeletePostFollowsOfAccount,
	} {
		rows, err := remove(ctx, id)
		if err != nil {
			return 0, erasureFailed("removing "+what+" of an account", err)
		}
		removed += rows
	}
	return int(removed), nil
}

// PseudonymiseTime clears the words on the person's time and removes their running timer.
func (r PrivacyRepository) PseudonymiseTime(ctx context.Context, accountID shared.ID) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}
	cleared, err := queries.ClearTimeNotesOfAccount(ctx, id)
	if err != nil {
		return 0, erasureFailed("clearing the notes on an account's time", err)
	}
	timers, err := queries.DeleteTimerOfAccount(ctx, id)
	if err != nil {
		return 0, erasureFailed("removing an account's running timer", err)
	}
	return int(cleared + timers), nil
}

// kudosPage bounds one read of a person's kudos; the copy pages through all of them.
const kudosPage = 500

// KudosOf hands the kudos the person gave and received to yield, a page at a time.
func (r PrivacyRepository) KudosOf(ctx context.Context, accountID shared.ID, yield func(work.Kudos) error) error {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return err
	}
	var after []string
	for {
		rows, err := queries.KudosOfAccount(ctx, sqlc.KudosOfAccountParams{
			AccountID: id,
			AfterItem: cursorUUID(after, 0), AfterBy: cursorUUID(after, 1), AfterTo: cursorUUID(after, 2),
			Batch: kudosPage,
		})
		if err != nil {
			return erasureFailed("reading the kudos of an account", err)
		}
		for _, row := range rows {
			kudos, err := kudosOf(row)
			if err != nil {
				return err
			}
			if err := yield(kudos); err != nil {
				return err
			}
			after = []string{kudos.ItemID.String(), kudos.GivenBy.String(), kudos.GivenTo.String()}
		}
		if len(rows) < kudosPage {
			return nil
		}
	}
}

func kudosOf(row sqlc.KudosOfAccountRow) (work.Kudos, error) {
	itemID, err := idFrom(row.ItemID)
	if err != nil {
		return work.Kudos{}, err
	}
	givenBy, err := idFrom(row.GivenBy)
	if err != nil {
		return work.Kudos{}, err
	}
	givenTo, err := idFrom(row.GivenTo)
	if err != nil {
		return work.Kudos{}, err
	}
	return work.Kudos{ItemID: itemID, GivenBy: givenBy, GivenTo: givenTo, GivenAt: timeFrom(row.GivenAt)}, nil
}

// DiscardIntake removes what the person sent in by mail or captured into the jumble.
func (r PrivacyRepository) DiscardIntake(ctx context.Context, accountID shared.ID) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}

	rows, err := queries.DiscardIntakeOf(ctx, id)
	if err != nil {
		return 0, erasureFailed("removing the intake of an account", err)
	}
	receipts, err := queries.DeleteMailReceiptsOfAccount(ctx, id)
	if err != nil {
		return 0, erasureFailed("removing the mail receipts of an account", err)
	}
	return int(rows + receipts), nil
}

// ReleaseIntake keeps the text and takes the person's address and account off it.
func (r PrivacyRepository) ReleaseIntake(ctx context.Context, accountID shared.ID) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}

	rows, err := queries.ReleaseIntakeOf(ctx, id)
	if err != nil {
		return 0, erasureFailed("releasing the intake of an account", err)
	}
	receipts, err := queries.DeleteMailReceiptsOfAccount(ctx, id)
	if err != nil {
		return 0, erasureFailed("removing the mail receipts of an account", err)
	}
	return int(rows + receipts), nil
}

// AutomationsRunningAs counts the rules that act as the person.
func (r PrivacyRepository) AutomationsRunningAs(
	ctx context.Context, accountID shared.ID,
) (int, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return 0, err
	}

	count, err := queries.AutomationsRunningAs(ctx, id)
	if err != nil {
		return 0, erasureFailed("counting the rules that act as an account", err)
	}
	return int(count), nil
}

// IntegrationsRunningAs counts the switched-on integrations that act as the person.
func (r PrivacyRepository) IntegrationsRunningAs(
	ctx context.Context, accountID shared.ID,
) (repository.IntegrationsAs, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return repository.IntegrationsAs{}, err
	}
	row, err := queries.IntegrationsRunningAs(ctx, id)
	if err != nil {
		return repository.IntegrationsAs{}, erasureFailed("counting the integrations that act as an account", err)
	}
	return repository.IntegrationsAs{
		Connectors: int(row.Connectors), Hooks: int(row.Hooks), Agents: int(row.Agents),
	}, nil
}

// ReownSwitchedOffIntegrations moves the switched-off integrations of one account to another.
func (r PrivacyRepository) ReownSwitchedOffIntegrations(
	ctx context.Context, from, to shared.ID, at time.Time,
) (repository.IntegrationsAs, error) {
	queries, fromID, err := r.accountQuery(ctx, from)
	if err != nil {
		return repository.IntegrationsAs{}, err
	}
	toID, err := uuidOf(to)
	if err != nil {
		return repository.IntegrationsAs{}, err
	}
	row, err := queries.ReownSwitchedOffIntegrations(ctx, sqlc.ReownSwitchedOffIntegrationsParams{
		ToAccount: toID, FromAccount: fromID, Now: timestampOf(at),
	})
	if err != nil {
		return repository.IntegrationsAs{}, erasureFailed("moving the switched-off integrations of an account", err)
	}
	return repository.IntegrationsAs{
		Connectors: int(row.Connectors), Hooks: int(row.Hooks), Agents: int(row.Agents),
	}, nil
}

// IntegrationsNaming counts every integration that still names the account.
func (r PrivacyRepository) IntegrationsNaming(
	ctx context.Context, accountID shared.ID,
) (repository.IntegrationsAs, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return repository.IntegrationsAs{}, err
	}
	row, err := queries.IntegrationsNamingAccount(ctx, id)
	if err != nil {
		return repository.IntegrationsAs{}, erasureFailed("counting the integrations that name an account", err)
	}
	return repository.IntegrationsAs{
		Connectors: int(row.Connectors), Hooks: int(row.Hooks), Agents: int(row.Agents),
	}, nil
}

// OrphanedMedia answers the uploads nothing points at any more.
func (r PrivacyRepository) OrphanedMedia(
	ctx context.Context, accountID shared.ID,
) ([]repository.Medium, error) {
	queries, id, err := r.accountQuery(ctx, accountID)
	if err != nil {
		return nil, err
	}

	rows, err := queries.MediaUploadedBy(ctx, id)
	if err != nil {
		return nil, erasureFailed("reading the media of an account", err)
	}

	media := make([]repository.Medium, 0, len(rows))
	for _, row := range rows {
		mediaID, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		media = append(media, repository.Medium{ID: mediaID, StorageKey: row.StorageKey})
	}
	return media, nil
}

// MarkMedia locks the media, then marks those nothing holds and answers them. Two statements on
// purpose: the second's snapshot is taken after every placement holding a row has committed.
func (r PrivacyRepository) MarkMedia(
	ctx context.Context, media []repository.Medium, at time.Time,
) ([]repository.Medium, error) {
	if len(media) == 0 {
		return nil, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]shared.ID, 0, len(media))
	for _, medium := range media {
		ids = append(ids, medium.ID)
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return nil, err
	}
	if _, err := queries.LockMediaForErasure(ctx, keys); err != nil {
		return nil, erasureFailed("locking the media of an account", err)
	}
	rows, err := queries.MarkMediaForErasure(ctx, sqlc.MarkMediaForErasureParams{At: timestampOf(at), Ids: keys})
	if err != nil {
		return nil, erasureFailed("marking the media of an account", err)
	}
	marked := make([]repository.Medium, 0, len(rows))
	for _, row := range rows {
		mediaID, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		marked = append(marked, repository.Medium{ID: mediaID, StorageKey: row.StorageKey})
	}
	return marked, nil
}

// Unnamed locks the medium and asks again, in a statement after the lock.
func (r PrivacyRepository) Unnamed(ctx context.Context, mediaID shared.ID) (bool, error) {
	queries, id, err := r.lockErased(ctx, mediaID)
	if err != nil {
		return false, err
	}
	rows, err := queries.ErasedMediumUnnamed(ctx, id)
	if err != nil {
		return false, erasureFailed("asking about an erased medium", err)
	}
	return len(rows) == 1, nil
}

// DiscardMedium removes the medium's row if, under its lock, it is still marked and nothing names
// it.
func (r PrivacyRepository) DiscardMedium(ctx context.Context, mediaID shared.ID) (bool, error) {
	unnamed, err := r.Unnamed(ctx, mediaID)
	if err != nil || !unnamed {
		return false, err
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return false, err
	}
	removed, err := queries.DeleteMediaObject(ctx, id)
	if err != nil {
		return false, erasureFailed("removing a medium", err)
	}
	return removed == 1, nil
}

// lockErased locks one erased medium's row, as MarkMedia locks them all.
func (r PrivacyRepository) lockErased(
	ctx context.Context, mediaID shared.ID,
) (*sqlc.Queries, pgtype.UUID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, pgtype.UUID{}, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return nil, pgtype.UUID{}, err
	}
	if _, err := queries.LockMediaForErasure(ctx, []pgtype.UUID{id}); err != nil {
		return nil, pgtype.UUID{}, erasureFailed("locking an erased medium", err)
	}
	return queries, id, nil
}

// accountQuery is the two lines every statement above starts with.
func (r PrivacyRepository) accountQuery(
	ctx context.Context, accountID shared.ID,
) (*sqlc.Queries, pgtype.UUID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, pgtype.UUID{}, err
	}
	id, err := uuidOf(accountID)
	if err != nil {
		return nil, pgtype.UUID{}, err
	}
	return queries, id, nil
}

// erasureFailed keeps the driver's message out of the answer, for the reason rule 10 gives: a
// message from a driver carries the values of the statement, and here those are a person's.
func erasureFailed(what string, cause error) error {
	return shared.ErrUnavailable.
		WithDetail("postgres.query_failed").
		WithCause(fmt.Errorf("%s: %w", what, cause))
}

// Standing answers every person whose newest record for a purpose is a withdrawal.
func (r PrivacyRepository) Standing(ctx context.Context, purpose string) ([]repository.Objector, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := queries.StandingWithdrawals(ctx, purpose)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading standing withdrawals: %w", err))
	}
	objectors := make([]repository.Objector, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row.AccountID)
		if err != nil {
			return nil, err
		}
		objectors = append(objectors, repository.Objector{
			AccountID: id, DisplayName: row.DisplayName,
			Email: stringFrom(row.Email), SignInName: stringFrom(row.SignInName),
			Since: timeFrom(row.Since), Source: stringFrom(row.Source),
		})
	}
	return objectors, nil
}

// RestrictedPeople answers whose processing is restricted.
func (r PrivacyRepository) RestrictedPeople(ctx context.Context) ([]domain.RestrictedPerson, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := queries.RestrictedPeople(ctx)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading whose processing is restricted: %w", err))
	}
	people := make([]domain.RestrictedPerson, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row.AccountID)
		if err != nil {
			return nil, err
		}
		people = append(people, domain.RestrictedPerson{
			AccountID: id, DisplayName: row.DisplayName,
			Email: stringFrom(row.Email), SignInName: stringFrom(row.SignInName),
		})
	}
	return people, nil
}

// NoticedAt answers when a person last acknowledged that their objection stopped taking effect.
func (r PrivacyRepository) NoticedAt(ctx context.Context, accountID shared.ID) (time.Time, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return time.Time{}, err
	}
	account, err := uuidOf(accountID)
	if err != nil {
		return time.Time{}, err
	}
	at, err := queries.AiNoticedAt(ctx, account)
	switch {
	case IsNoRows(err):
		return time.Time{}, nil
	case err != nil:
		return time.Time{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading an AI notice: %w", err))
	}
	return timeFrom(at), nil
}

// Notice records an acknowledgement.
func (r PrivacyRepository) Notice(ctx context.Context, accountID shared.ID, at time.Time) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	account, err := uuidOf(accountID)
	if err != nil {
		return err
	}
	if err := queries.RecordAiNotice(ctx, sqlc.RecordAiNoticeParams{
		AccountID: account, NoticedAt: timestampOf(at),
	}); err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("recording an AI notice: %w", err))
	}
	return nil
}
