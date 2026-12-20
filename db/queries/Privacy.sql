-- Data subject rights (data-protection.md §4). The tables have stood since `0001_init`;
-- these are the first statements over them.
--
-- The tenant is never a parameter. It comes from the transaction's own context through
-- current_tenant_id(), which is the value row level security compares against (ADR-0010) - and
-- that holds for the installation-wide case as well: it opens one transaction per tenant rather
-- than one query across tenants.

-- name: InsertDataSubjectRequest :exec
INSERT INTO data_subject_request (
  id, tenant_id, subject_account_id, subject_email, kind, status, scope,
  erasure_mode, received_at, due_at, handled_by, target_id, notes
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.narg('subject_account_id'), sqlc.narg('subject_email'),
  sqlc.arg('kind'), sqlc.arg('status'), sqlc.arg('scope'),
  sqlc.narg('erasure_mode'), sqlc.arg('received_at'), sqlc.arg('due_at'),
  sqlc.narg('handled_by'), sqlc.narg('target_id'), sqlc.narg('notes')
);

-- name: FindDataSubjectRequest :one
SELECT id, subject_account_id, subject_email, kind, status, scope, erasure_mode,
       received_at, due_at, completed_at, handled_by, rejection_reason,
       target_id, result_archive, notes, original_due_at, extension_reason, informed_on,
       refusal_code, refusal_params, refused_at
FROM data_subject_request
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id();

-- name: UpdateDataSubjectRequest :execrows
-- The whole case as the domain decided it, written back in one statement.
--
-- Every column the state machine can move is here and no others: a case carries a person's request
-- and the answer to it, and an update that could write `received_at` or the subject would be one
-- that can rewrite what somebody asked for.
UPDATE data_subject_request SET
  status           = sqlc.arg('status'),
  erasure_mode     = sqlc.narg('erasure_mode'),
  handled_by       = sqlc.narg('handled_by'),
  rejection_reason = sqlc.narg('rejection_reason'),
  completed_at     = sqlc.narg('completed_at'),
  target_id        = sqlc.narg('target_id'),
  result_archive   = sqlc.narg('result_archive'),
  subject_account_id = sqlc.narg('subject_account_id'),
  notes            = sqlc.narg('notes'),
  refusal_code     = sqlc.narg('refusal_code'),
  refusal_params   = sqlc.narg('refusal_params'),
  refused_at       = sqlc.narg('refused_at')
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id();

-- name: BlockDataSubjectRequest :execrows
-- The job could not carry the case on: it waits with the refusal's code, counts and moment.
--
-- Only from IN_PROGRESS, checked where the write happens: a case an owner rejected or the job
-- completed meanwhile is not set waiting again, and its zero rows say that another writer moved it.
UPDATE data_subject_request SET
  status         = 'BLOCKED',
  refusal_code   = sqlc.arg('refusal_code'),
  refusal_params = sqlc.arg('refusal_params'),
  refused_at     = sqlc.arg('refused_at')
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id() AND status = 'IN_PROGRESS';

-- name: ExtendDataSubjectRequest :execrows
-- Extends the deadline once (Art. 12(3), data-protection.md §4.1).
--
-- Its own statement rather than a field of UpdateDataSubjectRequest, so that no write but this one
-- can move a deadline. The conditions are the domain's, checked again where the write happens: two
-- extensions of one case, or an extension racing a completion, leave exactly one winner, and the
-- loser's zero rows are read back to say which condition failed. `now` is the caller's clock rather
-- than the database's (rule 4). The original deadline is the stored one, taken in the same
-- statement.
UPDATE data_subject_request SET
  original_due_at  = due_at,
  due_at           = sqlc.arg('due_at'),
  extension_reason = sqlc.arg('extension_reason'),
  informed_on      = sqlc.arg('informed_on')
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id()
  AND original_due_at IS NULL
  AND status IN ('RECEIVED','IN_PROGRESS','BLOCKED')
  AND due_at > sqlc.arg('now')::timestamptz;

-- name: ListDataSubjectRequests :many
-- One page of the cases, the soonest deadline first.
--
-- By deadline rather than by receipt, because that is the order the work has to be done in: a case
-- recorded yesterday with a week to run is more urgent than one recorded last month with three.
-- The open ones alone unless the caller asks for the closed ones too - "what do we owe" is what
-- this list answers.
--
-- Served by dsr_open_v2_idx (tenant_id, status, due_at) for the open half, which is the half that is
-- read.
SELECT id, subject_account_id, subject_email, kind, status, scope, erasure_mode,
       received_at, due_at, completed_at, handled_by, rejection_reason,
       target_id, result_archive, notes, original_due_at, extension_reason, informed_on,
       refusal_code, refusal_params, refused_at
FROM data_subject_request
WHERE tenant_id = current_tenant_id()
  AND (sqlc.arg('include_closed')::boolean OR status IN ('RECEIVED','IN_PROGRESS','BLOCKED'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind')::text)
  AND (sqlc.narg('due_before')::timestamptz IS NULL OR due_at < sqlc.narg('due_before')::timestamptz)
  AND (
    sqlc.narg('cursor_due_at')::timestamptz IS NULL
    OR (due_at, id) > (sqlc.narg('cursor_due_at')::timestamptz, sqlc.narg('cursor_id')::uuid)
  )
ORDER BY due_at ASC, id ASC
LIMIT sqlc.arg('page_size');

-- name: OverdueRequestCount :one
-- How many open cases are past their deadline, and how soon the next one falls due.
--
-- The reading behind alert A-19 (data-protection.md §4): "without deadline monitoring, the right
-- gets violated in practice even though the feature exists". Two numbers rather than a list,
-- because a gauge is what an alert evaluates and the list is a page somebody reads.
SELECT
  count(*) FILTER (WHERE due_at < sqlc.arg('now')::timestamptz) AS overdue,
  count(*) AS open_cases,
  min(due_at) AS next_due_at
FROM data_subject_request
WHERE tenant_id = current_tenant_id()
  AND status IN ('RECEIVED','IN_PROGRESS','BLOCKED');

-- name: InsertConsentRecord :exec
-- A consent record is never updated in place: what an operator has to be able to show is not "is
-- this allowed now" but "was it allowed then", so a change is a new row and the old one keeps the
-- period it covered.
INSERT INTO consent_record (id, tenant_id, account_id, purpose, granted, granted_at, revoked_at, source)
VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.narg('account_id'), sqlc.arg('purpose'),
  sqlc.arg('granted'), sqlc.arg('granted_at'), sqlc.narg('revoked_at'), sqlc.narg('source')
);

-- name: RevokeConsent :execrows
-- Ends every standing consent of one account for one purpose.
--
-- The moment is only written where there is none: when the processing stopped is the fact being
-- kept, and a second withdrawal must not move it.
UPDATE consent_record SET revoked_at = sqlc.arg('revoked_at')
WHERE tenant_id = current_tenant_id()
  AND purpose = sqlc.arg('purpose')
  AND account_id IS NOT DISTINCT FROM sqlc.narg('account_id')
  AND granted
  AND revoked_at IS NULL;

-- name: LatestConsent :one
SELECT id, account_id, purpose, granted, granted_at, revoked_at, source
FROM consent_record
WHERE tenant_id = current_tenant_id()
  AND purpose = sqlc.arg('purpose')
  AND account_id IS NOT DISTINCT FROM sqlc.narg('account_id')
ORDER BY granted_at DESC
LIMIT 1;

-- name: StandingWithdrawals :many
-- The people whose newest record for one purpose is a withdrawal: who keeps their content out of
-- AI, for the consent register and for the prompt builder alike. The newest record decides, so a
-- consent given again after a withdrawal ends it. The names and addresses are what the prompt
-- builder replaces in what remains; the register answers only the name.
SELECT a.id AS account_id, a.display_name, a.email, a.sign_in_name,
       latest.granted_at AS since, latest.source
FROM (
  SELECT DISTINCT ON (c.account_id) c.account_id, c.granted, c.granted_at, c.source
  FROM consent_record c
  WHERE c.tenant_id = current_tenant_id()
    AND c.purpose = sqlc.arg('purpose')
    AND c.account_id IS NOT NULL
  ORDER BY c.account_id, c.granted_at DESC, c.id DESC
) latest
JOIN account a ON a.tenant_id = current_tenant_id() AND a.id = latest.account_id
WHERE NOT latest.granted
  AND a.deleted_at IS NULL
ORDER BY lower(a.display_name) COLLATE hubtask_name, a.id;

-- name: AiNoticedAt :one
-- When a person last acknowledged that their objection to AI stopped taking effect.
SELECT noticed_at FROM ai_objection_notice
WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: RecordAiNotice :exec
-- The acknowledgement moves only forwards: a late, retried request must not make an earlier
-- notice pending again.
INSERT INTO ai_objection_notice (tenant_id, account_id, noticed_at)
VALUES (current_tenant_id(), sqlc.arg('account_id'), sqlc.arg('noticed_at'))
ON CONFLICT (tenant_id, account_id)
DO UPDATE SET noticed_at = GREATEST(ai_objection_notice.noticed_at, EXCLUDED.noticed_at);

-- name: SetAccountStatus :execrows
-- One column, for the reason UpdateAccountPreferences writes three: the status decides whether an
-- account may act at all, and a statement that could write anything else while setting it is one
-- that can change what somebody may do by accident.
UPDATE account SET status = sqlc.arg('status'), updated_at = sqlc.arg('updated_at'), version = version + 1
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id() AND deleted_at IS NULL;

-- name: LockAccountStatus :one
-- The status a restriction starts from, with the row locked until the transaction ends: an erasure
-- or an accepted invitation that changed it between the decision and the write would otherwise be
-- written over (data-protection.md §4). Redeeming or accepting an invitation clears its token, so
-- a token still there is an invitation nobody accepted.
SELECT status, (redemption_token_hash IS NOT NULL)::boolean AS invitation_open FROM account
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id() AND deleted_at IS NULL
FOR UPDATE;

-- name: InsertAuditPseudonym :exec
-- The substitution the audit trail reads at the boundary (audit.md §6). Idempotent on the actor:
-- an erasure that is retried records the same pseudonym rather than a second one.
INSERT INTO audit_pseudonym (tenant_id, actor_id, pseudonym, reason, created_at)
VALUES (current_tenant_id(), sqlc.arg('actor_id'), sqlc.arg('pseudonym'), sqlc.arg('reason'), sqlc.arg('created_at'))
ON CONFLICT (tenant_id, actor_id) DO NOTHING;

-- name: AuditPseudonyms :many
-- The pseudonyms of a set of actors, for a page of the trail that has just been read.
--
-- Asked for the actors on the page rather than read whole: a workspace that has answered a hundred
-- erasures has a hundred rows here, and a page has at most a few dozen distinct actors.
SELECT actor_id, pseudonym
FROM audit_pseudonym
WHERE tenant_id = current_tenant_id() AND actor_id = ANY(sqlc.arg('actor_ids')::uuid[]);

-- name: SubjectTenants :many
-- The workspaces of this installation in which one person is a member.
--
-- The one cross-tenant question in the system (data-protection.md §4), answered by a function that
-- returns tenant identifiers and nothing else - never a name, never a row of anybody's data. What
-- follows is one ordinary transaction per tenant, under that tenant's own context
-- (db/migrations/0044_privacy_requests.sql).
SELECT subject_tenants AS tenant_id FROM subject_tenants(sqlc.arg('subject_email')::text);

-- ===================== The erasure (Art. 17, QS-19) =========================
-- Every statement below serves one storage location from the data catalogue
-- (data-protection.md §5). They are separate rather than one procedure because the two modes use
-- different subsets of them, and because what each one removed has to be counted for the record.

-- name: AnonymiseAccount :execrows
-- The mode that keeps the authorship: the row stays, and everything of the person's in it goes.
--
-- The display name becomes a marker rather than an empty string, because the audit trail and the
-- item history both carry a denormalised label and a workspace reading "  " where somebody used to
-- be is worse than one reading "former user". `status` is what stops every automatic decision from
-- then on (identity.AccountStatus.ProcessingAllowed).
UPDATE account SET
  display_name     = sqlc.arg('marker'),
  email            = NULL,
  sign_in_name     = NULL,
  external_subject = NULL,
  -- The directory's identifier of the person (migration 0263): personal, so it goes too.
  external_id      = NULL,
  password_hash    = NULL,
  start_password_at = NULL,
  terms_url        = NULL,
  terms_version    = NULL,
  terms_agreed_at  = NULL,
  locale           = NULL,
  time_zone        = NULL,
  week_start       = NULL,
  avatar_media_id  = NULL,
  status           = 'ANONYMIZED',
  updated_at       = sqlc.arg('updated_at'),
  version          = version + 1
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id();

-- name: DiscardIntakeOf :execrows
-- What the person sent in by mail or captured themselves, and the address it came from.
--
-- `jumble_entry` is matched by address as well as by account, because an address is all an inbound
-- mail carries; `created_by` names the account a capture came from. The catalogue's path for it is
-- `RETENTION` - 90 days - and an erasure that left the person's own address and text sitting there
-- for those 90 days would be an erasure in name (PG-2).
DELETE FROM jumble_entry
WHERE tenant_id = current_tenant_id()
  AND (created_by = sqlc.arg('account_id')
       OR lower(sender) = (SELECT lower(a.email) FROM account a WHERE a.id = sqlc.arg('account_id')));

-- name: ReleaseIntakeOf :execrows
-- The same in the mode that keeps the workspace's content: the text stays and stops being anybody's
-- - the address goes where it is the person's, the account where it is theirs, each on its own.
UPDATE jumble_entry
SET sender = CASE
      WHEN lower(sender) = (SELECT lower(a.email) FROM account a WHERE a.id = sqlc.arg('account_id'))
      THEN NULL ELSE sender END,
    created_by = CASE WHEN created_by = sqlc.arg('account_id') THEN NULL ELSE created_by END
WHERE tenant_id = current_tenant_id()
  AND (created_by = sqlc.arg('account_id')
       OR lower(sender) = (SELECT lower(a.email) FROM account a WHERE a.id = sqlc.arg('account_id')));

-- name: DeleteMailReceiptsOfAccount :execrows
-- The mail intake's log of the person's address, in both modes, as the address path removes it
-- (DeleteMailReceiptsFrom): a receipt is the address and a subject. Before the account is
-- anonymised, which clears the address this matches by.
DELETE FROM mail_receipt
WHERE tenant_id = current_tenant_id()
  AND lower(sender) = (SELECT lower(a.email) FROM account a WHERE a.id = sqlc.arg('account_id'));

-- name: DeletePersonalRulesOfAccount :execrows
-- The person's own rules (scope PERSON, migration 0319): their configuration, gone with them
-- whatever the mode, their runs by the cascade; before the account itself, which their run_as holds.
DELETE FROM automation_rule
WHERE tenant_id = current_tenant_id() AND scope_type = 'PERSON' AND scope_id = sqlc.arg('account_id');

-- name: AutomationsRunningAs :one
-- What stands in the way of a full deletion, counted before it is attempted.
--
-- `automation_rule.run_as` is the one reference to an account this schema declares `ON DELETE
-- RESTRICT`, and deliberately so (ADR-0024): a rule that acts as somebody must not quietly start
-- acting as nobody. So an erasure that would leave such a rule behind is refused with a reason
-- rather than attempted and failed on a foreign key - PG-2 found the second, which reached the
-- caller as a dependency error and told them nothing.
-- A person's own rules (PERSON) are not counted: they go with the person (DeletePersonalRulesOfAccount).
SELECT count(*) FROM automation_rule
WHERE tenant_id = current_tenant_id() AND run_as = sqlc.arg('account_id') AND scope_type <> 'PERSON';

-- name: IntegrationsRunningAs :one
-- The integrations that act as one account and would fail on every run once it is gone, counted
-- before a full deletion as the rules are: none has a foreign key to refuse it. A connector or
-- hook switched off takes a new run_as when it is switched on again; an agent keeps its owner, so
-- every agent but a retired one counts - a drafted or suspended one can be put live again.
SELECT
  (SELECT count(*) FROM cmdb_connector c
     WHERE c.tenant_id = current_tenant_id() AND c.enabled AND c.run_as = sqlc.arg('account_id'))::int AS connectors,
  (SELECT count(*) FROM code_hook h
     WHERE h.tenant_id = current_tenant_id() AND h.enabled AND h.run_as = sqlc.arg('account_id'))::int AS hooks,
  (SELECT count(*) FROM agent a
     WHERE a.tenant_id = current_tenant_id() AND a.owner_id = sqlc.arg('account_id')
       AND a.status <> 'RETIRED')::int AS agents;

-- name: ReownSwitchedOffIntegrations :one
-- Before a full deletion: the switched-off connectors and code hooks that would run as the person
-- and their retired agents move to another owner of the workspace, and stay off - an erasure does
-- not decide to delete the workspace's integrations, nor to switch one on (data-protection.md §4).
-- Each updated row's version moves, so an editor's stale write is refused.
WITH connectors AS (
  UPDATE cmdb_connector c SET run_as = sqlc.arg('to_account'), updated_at = sqlc.arg('now'), version = c.version + 1
  WHERE c.tenant_id = current_tenant_id() AND NOT c.enabled AND c.run_as = sqlc.arg('from_account')
  RETURNING 1
), hooks AS (
  UPDATE code_hook h SET run_as = sqlc.arg('to_account'), updated_at = sqlc.arg('now')
  WHERE h.tenant_id = current_tenant_id() AND NOT h.enabled AND h.run_as = sqlc.arg('from_account')
  RETURNING 1
), agents AS (
  UPDATE agent a SET owner_id = sqlc.arg('to_account'), updated_at = sqlc.arg('now'), version = a.version + 1
  WHERE a.tenant_id = current_tenant_id() AND a.status = 'RETIRED' AND a.owner_id = sqlc.arg('from_account')
  RETURNING 1
)
SELECT (SELECT count(*) FROM connectors)::int AS connectors,
       (SELECT count(*) FROM hooks)::int AS hooks,
       (SELECT count(*) FROM agents)::int AS agents;

-- name: IntegrationsNamingAccount :one
-- Every connector, hook and agent that still names the account, switched on or off: what a full
-- deletion must have moved before the account row goes (0376's foreign keys refuse it otherwise).
SELECT
  (SELECT count(*) FROM cmdb_connector c
     WHERE c.tenant_id = current_tenant_id() AND c.run_as = sqlc.arg('account_id'))::int AS connectors,
  (SELECT count(*) FROM code_hook h
     WHERE h.tenant_id = current_tenant_id() AND h.run_as = sqlc.arg('account_id'))::int AS hooks,
  (SELECT count(*) FROM agent a
     WHERE a.tenant_id = current_tenant_id() AND a.owner_id = sqlc.arg('account_id'))::int AS agents;

-- name: DeleteAccount :execrows
-- The mode that takes the person with them. The cascades of `0001_init` do the rest: memberships,
-- group memberships, item memberships, tokens, calendar feeds, sync devices, consents and
-- notifications all name the account with ON DELETE CASCADE, and assignments are set to NULL.
DELETE FROM account WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id();

-- name: DeleteCredentialsOfAccount :execrows
-- Every credential the person holds, whichever mode is chosen. An anonymised account keeps its row
-- and must not keep a token that still works.
DELETE FROM access_token WHERE account_id = sqlc.arg('account_id');

-- name: DeleteFeedsOfAccount :execrows
DELETE FROM calendar_feed WHERE account_id = sqlc.arg('account_id');

-- name: DeleteDevicesOfAccount :execrows
DELETE FROM sync_device WHERE account_id = sqlc.arg('account_id');

-- name: EndInvitationOfAccount :execrows
-- An invitation is a way in like a token: an erasure ends one nobody accepted, so that an account a
-- hold keeps as an invitation cannot be redeemed or accepted into one that may act (§4.1).
UPDATE account SET redemption_token_hash = NULL, redemption_expires_at = sqlc.arg('at')
WHERE id = sqlc.arg('account_id') AND status = 'INVITED';

-- name: DeletePasskeysOfAccount :execrows
-- A passkey is a way in like a token: an anonymised account keeps its row and none of its
-- credentials (identity.md §23.5). An account a hold keeps keeps its passkeys (§4.1).
DELETE FROM webauthn_credential WHERE account_id = sqlc.arg('account_id');

-- name: DeletePasswordHistoryOfAccount :execrows
-- Every earlier password of an account that ends; TrimPasswordHistory keeps the newest ten.
DELETE FROM account_password_history
WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: RevokeOauthGrantsOfAccount :execrows
-- Every app grant of an account that ends, revoked as a withdrawal by the person would be.
UPDATE oauth_grant SET revoked_at = sqlc.arg('revoked_at')
WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id') AND revoked_at IS NULL;

-- name: DeleteFileStoreConnectionsOfAccount :execrows
-- The person's logins on their file servers act for them elsewhere and go in every erasure, a kept
-- account's included: no hold reaches them (data-protection.md §4.1).
DELETE FROM file_store_connection
WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeleteFileStoreAuthorizationsOfAccount :execrows
-- A file store authorisation the person began and did not finish, for the reason above.
DELETE FROM file_store_authorization
WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeleteCalendarPushAuthorizationsOfAccount :execrows
-- A calendar authorisation the person began and did not finish, for the reason above. Its feed has
-- no key to it, so removing the feed does not remove it.
DELETE FROM calendar_push_authorization
WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeleteNotificationsOfAccount :execrows
-- What was sent to them, and what was about to be. A notification carries a person's name in the
-- rendering rather than in the row, but the row says who was told what and when.
DELETE FROM notification WHERE tenant_id = current_tenant_id() AND recipient_id = sqlc.arg('account_id');

-- name: DeleteMailUndeliverableOfAccount :execrows
-- The mark of an address the mail server refused holds that address; an anonymised account keeps
-- its row, so the mark does not go by the cascade.
DELETE FROM mail_undeliverable WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeleteAiDraftsOfAccount :execrows
-- What AI drafted for the person alone: a suggestion about their own account (a rule drafted from
-- their sentence). Suggestions about entries stay - they are about the workspace's content, and
-- the retention sweep ages them out.
DELETE FROM ai_suggestion
WHERE tenant_id = current_tenant_id() AND target_type = 'ACCOUNT' AND target_id = sqlc.arg('account_id');

-- name: ClearTimeNotesOfAccount :one
-- A person's erasure keeps their time - day, minutes, entry, kind, billable, the week and its
-- decision - so that what accounting sums stays (accepted.md B): what goes is the words, the notes
-- on their records and a rejection's reason on their weeks. The account identifier stays, and is
-- the pseudonym once the account is anonymised or gone.
WITH notes AS (
  UPDATE time_record SET note = ''
  WHERE time_record.tenant_id = current_tenant_id() AND time_record.account_id = sqlc.arg('subject')::uuid
    AND time_record.note <> ''
  RETURNING 1
), reasons AS (
  UPDATE timesheet SET reason = ''
  WHERE timesheet.tenant_id = current_tenant_id() AND timesheet.account_id = sqlc.arg('subject')::uuid
    AND timesheet.reason <> ''
  RETURNING 1
)
SELECT ((SELECT count(*) FROM notes) + (SELECT count(*) FROM reasons))::bigint AS cleared;

-- name: DeleteTimerOfAccount :execrows
-- A running timer is not time anybody recorded: it goes with the person.
DELETE FROM time_timer WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeleteKudosOfAccount :execrows
-- Kudos the person gave and received: an acknowledgement between two people, about both of them,
-- and evidence of nothing.
DELETE FROM kudos
WHERE tenant_id = current_tenant_id()
  AND (given_by = sqlc.arg('account_id') OR given_to = sqlc.arg('account_id'));

-- name: DeleteDigestsOfAccount :execrows
-- A digest is mail about to be sent to the person, like a notification.
DELETE FROM dashboard_digest WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeletePrivateDashboardsOfAccount :execrows
-- A PRIVATE dashboard is seen by its owner alone; a shared one is the workspace's and keeps a bare
-- owner reference. A trashed one goes too: the trash keeps nothing of the person longer.
DELETE FROM dashboard
WHERE tenant_id = current_tenant_id() AND owner_id = sqlc.arg('account_id') AND sharing = 'PRIVATE';

-- name: DeleteDelegationsOfAccount :execrows
-- Both directions: approvals must neither wait on nor be routed to somebody who is gone.
DELETE FROM approval_delegation
WHERE tenant_id = current_tenant_id()
  AND (account_id = sqlc.arg('account_id') OR delegate_id = sqlc.arg('account_id'));

-- name: DeleteChatLinksOfAccount :execrows
-- A chat account linked to the person names them on the platform (migration 0328).
DELETE FROM chat_link WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeletePersonSettingsOfAccount :execrows
-- The person's own settings (level PERSON, scope_id the account): their configuration, which no
-- foreign key takes with the account.
DELETE FROM setting_value
WHERE tenant_id = current_tenant_id() AND level = 'PERSON' AND scope_id = sqlc.arg('account_id');

-- name: DeletePostReadsOfAccount :execrows
-- Which posts the person has seen (UC-DOC-18 check 6): personal data kept with the post, erased with
-- the person.
DELETE FROM post_read WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeletePostConfirmationsOfAccount :execrows
-- The read confirmations the person gave (UC-DOC-18 check 6).
DELETE FROM post_confirmation WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeletePostFollowsOfAccount :execrows
-- The hubs whose posts the person follows (B-5): erased with the person.
DELETE FROM post_follow WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: DeletePostReactionsOfAccount :execrows
-- The reactions the person gave in a post's discussion (UC-DOC-18 check 6).
DELETE FROM post_reaction WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id');

-- name: KudosOfAccount :many
-- The kudos the person gave and received, for their own copy of their data, a page at a time in the
-- key's order. Never kudos between two other people.
SELECT item_id, given_by, given_to, given_at FROM kudos
WHERE tenant_id = current_tenant_id()
  AND (given_by = sqlc.arg('account_id') OR given_to = sqlc.arg('account_id'))
  AND (item_id, given_by, given_to) > (sqlc.arg('after_item')::uuid, sqlc.arg('after_by')::uuid,
                                       sqlc.arg('after_to')::uuid)
ORDER BY item_id, given_by, given_to
LIMIT sqlc.arg('batch')::int;

-- name: DeleteAiRequestsOfAccount :execrows
-- The words a person asked with that a job still holds.
DELETE FROM ai_request WHERE tenant_id = current_tenant_id() AND asked_by = sqlc.arg('account_id');

-- name: MediaUploadedBy :many
-- The files the person uploaded that nothing kept names: the recount's sources (Media.sql), the
-- person's own picture excepted, which the erasure clears in the same
-- transaction. A file attached to an entry, a kept intake entry's or a colleague's version, shown
-- as a cover, a logo, a picture or placed on a board, a template, a page or an inventory object is
-- the workspace's content - somebody else's work refers to it - and removing it would erase a third
-- party's material along with the person's. It stays, under an uploader's identifier that names a
-- former user or nobody.
WITH covers AS MATERIALIZED (
  -- A page's image cover, trashed pages included: read once through page_image_cover_idx,
  -- because under row level security ->> is no index condition.
  SELECT pc.cover->>'key' AS key FROM page pc
  WHERE pc.tenant_id = current_tenant_id() AND pc.cover->>'source' = 'IMAGE'
), intake AS MATERIALIZED (
  -- An intake entry's attachments: read once through jumble_entry_attachments_idx, because
  -- under row level security no array operator is an index condition.
  SELECT unnest(j.attachments) AS id FROM jumble_entry j
  WHERE j.tenant_id = current_tenant_id() AND j.attachments <> '{}'
)
SELECT m.id, m.storage_key
FROM media_object m
WHERE m.tenant_id = current_tenant_id()
  AND m.created_by = sqlc.arg('created_by')
  AND NOT EXISTS (SELECT 1 FROM item_attachment a WHERE a.tenant_id = m.tenant_id AND a.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM work_item w WHERE w.tenant_id = m.tenant_id AND w.cover_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM intake ji WHERE ji.id = m.id)
  AND NOT EXISTS (SELECT 1 FROM account p
                  WHERE p.avatar_media_id = m.id AND p.id <> sqlc.arg('created_by'))
  AND NOT EXISTS (SELECT 1 FROM container d WHERE d.tenant_id = m.tenant_id AND d.logo_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM workspace_picture w WHERE w.tenant_id = m.tenant_id AND w.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_media b WHERE b.tenant_id = m.tenant_id AND b.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_template_media t
                  WHERE t.tenant_id = m.tenant_id AND t.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM page_media g WHERE g.tenant_id = m.tenant_id AND g.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM cmdb_ci_media c WHERE c.tenant_id = m.tenant_id AND c.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM media_version v
                  WHERE v.tenant_id = m.tenant_id AND v.earlier_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM import_run r
                  WHERE r.tenant_id = m.tenant_id AND r.media_id = m.id
                    AND r.status IN ('PENDING', 'RUNNING'))
  AND NOT EXISTS (SELECT 1 FROM covers ic WHERE ic.key = m.id::text);

-- name: LockMediaForErasure :many
-- The erasure's files, locked in id order before it decides again: a placement that claimed one
-- commits first, and one that claims after it finds the row marked (ClaimMediaObject). The pass's
-- strength and order (LockMediaBatch): a holding's foreign-key check (KEY SHARE) does not wait on
-- it, and every claim takes its rows ascending, so no wait closes a circle.
SELECT id FROM media_object
WHERE tenant_id = current_tenant_id() AND id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY id
FOR NO KEY UPDATE;

-- name: MarkMediaForErasure :many
-- The erasure's decision taken again, in a statement after the lock, so it sees every placement
-- that committed since MediaUploadedBy: a file something now holds stays live and keeps its bytes;
-- the rest is marked, so that no placement claims it while its bytes go (data-protection.md §5).
-- The person's own picture is cleared by now, so every source is asked.
WITH covers AS MATERIALIZED (
  -- A page's image cover, trashed pages included: read once through page_image_cover_idx,
  -- because under row level security ->> is no index condition.
  SELECT pc.cover->>'key' AS key FROM page pc
  WHERE pc.tenant_id = current_tenant_id() AND pc.cover->>'source' = 'IMAGE'
    AND pc.cover->>'key' = ANY(sqlc.arg('ids')::uuid[]::text[])
), intake AS MATERIALIZED (
  -- An intake entry's attachments: read once through jumble_entry_attachments_idx, because
  -- under row level security no array operator is an index condition.
  SELECT e.id FROM (
    SELECT unnest(j.attachments) AS id FROM jumble_entry j
    WHERE j.tenant_id = current_tenant_id() AND j.attachments <> '{}'
  ) e
  WHERE e.id = ANY(sqlc.arg('ids')::uuid[])
)
UPDATE media_object m SET deleted_at = COALESCE(m.deleted_at, sqlc.arg('at'))
WHERE m.tenant_id = current_tenant_id() AND m.id = ANY(sqlc.arg('ids')::uuid[])
  AND NOT EXISTS (SELECT 1 FROM item_attachment a WHERE a.tenant_id = m.tenant_id AND a.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM work_item w WHERE w.tenant_id = m.tenant_id AND w.cover_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM intake ji WHERE ji.id = m.id)
  AND NOT EXISTS (SELECT 1 FROM account p WHERE p.avatar_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM container d WHERE d.tenant_id = m.tenant_id AND d.logo_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM workspace_picture w WHERE w.tenant_id = m.tenant_id AND w.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_media b WHERE b.tenant_id = m.tenant_id AND b.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_template_media t
                  WHERE t.tenant_id = m.tenant_id AND t.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM page_media g WHERE g.tenant_id = m.tenant_id AND g.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM cmdb_ci_media c WHERE c.tenant_id = m.tenant_id AND c.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM media_version v
                  WHERE v.tenant_id = m.tenant_id AND v.earlier_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM import_run r
                  WHERE r.tenant_id = m.tenant_id AND r.media_id = m.id
                    AND r.status IN ('PENDING', 'RUNNING'))
  AND NOT EXISTS (SELECT 1 FROM covers ic WHERE ic.key = m.id::text)
RETURNING m.id, m.storage_key;

-- name: ErasedMediumUnnamed :many
-- An erased file asked once more, after LockMediaForErasure, before its bytes and again before its
-- row go: still marked, and nothing names it. A pass may have revived it since the mark.
WITH covers AS MATERIALIZED (
  -- A page's image cover, trashed pages included: read once through page_image_cover_idx,
  -- because under row level security ->> is no index condition.
  SELECT pc.cover->>'key' AS key FROM page pc
  WHERE pc.tenant_id = current_tenant_id() AND pc.cover->>'source' = 'IMAGE'
    AND pc.cover->>'key' = sqlc.arg('id')::uuid::text
), intake AS MATERIALIZED (
  -- An intake entry's attachments: read once through jumble_entry_attachments_idx, because
  -- under row level security no array operator is an index condition.
  SELECT e.id FROM (
    SELECT unnest(j.attachments) AS id FROM jumble_entry j
    WHERE j.tenant_id = current_tenant_id() AND j.attachments <> '{}'
  ) e
  WHERE e.id = sqlc.arg('id')::uuid
)
SELECT m.id FROM media_object m
WHERE m.tenant_id = current_tenant_id() AND m.id = sqlc.arg('id') AND m.deleted_at IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM item_attachment a WHERE a.tenant_id = m.tenant_id AND a.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM work_item w WHERE w.tenant_id = m.tenant_id AND w.cover_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM intake ji WHERE ji.id = m.id)
  AND NOT EXISTS (SELECT 1 FROM account p WHERE p.avatar_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM container d WHERE d.tenant_id = m.tenant_id AND d.logo_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM workspace_picture w WHERE w.tenant_id = m.tenant_id AND w.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_media b WHERE b.tenant_id = m.tenant_id AND b.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_template_media t
                  WHERE t.tenant_id = m.tenant_id AND t.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM page_media g WHERE g.tenant_id = m.tenant_id AND g.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM cmdb_ci_media c WHERE c.tenant_id = m.tenant_id AND c.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM media_version v
                  WHERE v.tenant_id = m.tenant_id AND v.earlier_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM import_run r
                  WHERE r.tenant_id = m.tenant_id AND r.media_id = m.id
                    AND r.status IN ('PENDING', 'RUNNING'))
  AND NOT EXISTS (SELECT 1 FROM covers ic WHERE ic.key = m.id::text);

-- name: DeleteMediaObject :execrows
-- Only a row still marked, after ErasedMediumUnnamed in the same transaction.
DELETE FROM media_object
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id') AND deleted_at IS NOT NULL;

-- What an attached medium keeps is the file and the identifier of whoever uploaded it. After a
-- full deletion that identifier points at nobody, which is the position `audit_log.actor_id` is in
-- as well - and `audit_pseudonym` is what answers "who was this" for both. Rewriting the column
-- would be a second mechanism for one question.

-- ===================== What a legal hold keeps (data-protection.md §4.1) =====

-- name: LockDataSubjectRequest :one
-- Taken first by the erasure and by the remainder, so one case has one writer at a time: a retried
-- erasure and a remainder seeded by a release in between would otherwise both decide what is kept.
SELECT id FROM data_subject_request
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id()
FOR UPDATE;

-- name: ErasureContributions :many
-- The person's rows that sit on an entry, with where the entry is: what a hold on the workspace, a
-- hub, a collection, an entry or another person is judged against. Their comments, the entries
-- assigned to them, the entries they created - and what they wrote outside entries: page and board
-- comments (with the hub), goal check-ins and portfolio updates (in no hub), the drafts of pages
-- they edited last (the page's identifier, with the hub), their replies under a post (with the hub).
SELECT 'COMMENT'::text AS kind, c.id, w.id AS item_id, w.path, w.collection_id,
       col.parent_id AS hub_id, w.created_by AS item_created_by
FROM comment c
JOIN work_item w ON w.tenant_id = c.tenant_id AND w.id = c.item_id
JOIN container col ON col.tenant_id = w.tenant_id AND col.id = w.collection_id
WHERE c.tenant_id = current_tenant_id() AND c.author_id = sqlc.arg('account_id')
UNION ALL
SELECT 'ASSIGNMENT'::text, w.id, w.id, w.path, w.collection_id, col.parent_id, w.created_by
FROM work_item w
JOIN container col ON col.tenant_id = w.tenant_id AND col.id = w.collection_id
WHERE w.tenant_id = current_tenant_id() AND w.assignee_id = sqlc.arg('account_id')
  AND w.deleted_at IS NULL
UNION ALL
SELECT 'ENTRY'::text, w.id, w.id, w.path, w.collection_id, col.parent_id, w.created_by
FROM work_item w
JOIN container col ON col.tenant_id = w.tenant_id AND col.id = w.collection_id
WHERE w.tenant_id = current_tenant_id() AND w.created_by = sqlc.arg('account_id')
UNION ALL
SELECT 'PAGE_COMMENT'::text, pc.id, NULL::uuid, ''::text, NULL::uuid, p.hub_id, NULL::uuid
FROM page_comment pc
JOIN page p ON p.tenant_id = pc.tenant_id AND p.id = pc.page_id
WHERE pc.tenant_id = current_tenant_id() AND pc.author_id = sqlc.arg('account_id')
UNION ALL
SELECT 'WHITEBOARD_COMMENT'::text, bc.id, NULL::uuid, ''::text, NULL::uuid, b.hub_id, NULL::uuid
FROM whiteboard_comment bc
JOIN whiteboard b ON b.tenant_id = bc.tenant_id AND b.id = bc.whiteboard_id
WHERE bc.tenant_id = current_tenant_id() AND bc.author_id = sqlc.arg('account_id')
UNION ALL
SELECT 'GOAL_CHECK_IN'::text, gc.id, NULL::uuid, ''::text, NULL::uuid, NULL::uuid, NULL::uuid
FROM goal_check_in gc
WHERE gc.tenant_id = current_tenant_id() AND gc.author_id = sqlc.arg('account_id')
UNION ALL
SELECT 'PORTFOLIO_UPDATE'::text, pu.id, NULL::uuid, ''::text, NULL::uuid, NULL::uuid, NULL::uuid
FROM portfolio_update pu
WHERE pu.tenant_id = current_tenant_id() AND pu.author_id = sqlc.arg('account_id')
UNION ALL
SELECT 'PAGE_DRAFT'::text, d.page_id, NULL::uuid, ''::text, NULL::uuid, p.hub_id, NULL::uuid
FROM page_draft d
JOIN page p ON p.tenant_id = d.tenant_id AND p.id = d.page_id
WHERE d.tenant_id = current_tenant_id() AND d.updated_by = sqlc.arg('account_id')
UNION ALL
SELECT 'POST_REPLY'::text, r.id, NULL::uuid, ''::text, NULL::uuid, po.hub_id, NULL::uuid
FROM post_reply r
JOIN post po ON po.tenant_id = r.tenant_id AND po.page_id = r.page_id
WHERE r.tenant_id = current_tenant_id() AND r.author_id = sqlc.arg('account_id');

-- name: DeleteCommentsOf :execrows
-- The person's comments a hold does not keep, by identifier: the ones that were read, judged and
-- given their journal entries - no others.
DELETE FROM comment
WHERE tenant_id = current_tenant_id() AND author_id = sqlc.arg('author_id')
  AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: DeletePageCommentsOf :many
-- The person's page comments a hold does not keep, by identifier, that nobody answered: a comment
-- with replies is blanked instead (BlankPageCommentsOf), because removing it would take the
-- replies of others with it by cascade.
DELETE FROM page_comment pc
WHERE pc.tenant_id = current_tenant_id() AND pc.author_id = sqlc.arg('author_id')
  AND pc.id = ANY(sqlc.arg('ids')::uuid[])
  AND NOT EXISTS (
    SELECT 1 FROM page_comment r WHERE r.tenant_id = pc.tenant_id AND r.parent_id = pc.id)
RETURNING pc.id;

-- name: BlankPageCommentsOf :execrows
-- What is left of the person's page comments named once the unanswered ones are gone: the words,
-- the quote and the author go, and the comment stays a removed one so its replies keep their thread.
UPDATE page_comment
SET body = '', quote = '', author_id = NULL, edited_at = NULL,
    deleted_at = COALESCE(deleted_at, sqlc.arg('at')), version = version + 1
WHERE tenant_id = current_tenant_id() AND author_id = sqlc.arg('author_id')
  AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: DeletePostRepliesOf :many
-- As DeletePageCommentsOf, for the replies under a post: one answered is blanked instead.
DELETE FROM post_reply pr
WHERE pr.tenant_id = current_tenant_id() AND pr.author_id = sqlc.arg('author_id')
  AND pr.id = ANY(sqlc.arg('ids')::uuid[])
  AND NOT EXISTS (
    SELECT 1 FROM post_reply r WHERE r.tenant_id = pr.tenant_id AND r.parent_id = pr.id)
RETURNING pr.id;

-- name: BlankPostRepliesOf :execrows
-- As BlankPageCommentsOf, for the replies under a post.
UPDATE post_reply
SET body = '', author_id = NULL, edited_at = NULL,
    deleted_at = COALESCE(deleted_at, sqlc.arg('at')), version = version + 1
WHERE tenant_id = current_tenant_id() AND author_id = sqlc.arg('author_id')
  AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: DeleteWhiteboardCommentsOf :many
-- As DeletePageCommentsOf, for a board's comments.
DELETE FROM whiteboard_comment bc
WHERE bc.tenant_id = current_tenant_id() AND bc.author_id = sqlc.arg('author_id')
  AND bc.id = ANY(sqlc.arg('ids')::uuid[])
  AND NOT EXISTS (
    SELECT 1 FROM whiteboard_comment r WHERE r.tenant_id = bc.tenant_id AND r.parent_id = bc.id)
RETURNING bc.id;

-- name: BlankWhiteboardCommentsOf :execrows
-- As BlankPageCommentsOf, for a board's comments.
UPDATE whiteboard_comment
SET body = '', author_id = NULL, edited_at = NULL,
    deleted_at = COALESCE(deleted_at, sqlc.arg('at')), version = version + 1
WHERE tenant_id = current_tenant_id() AND author_id = sqlc.arg('author_id')
  AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: DeleteCheckInsOf :many
-- The person's goal check-ins a hold does not keep, by identifier.
DELETE FROM goal_check_in
WHERE tenant_id = current_tenant_id() AND author_id = sqlc.arg('author_id')
  AND id = ANY(sqlc.arg('ids')::uuid[])
RETURNING id;

-- name: DeletePortfolioUpdatesOf :many
-- The person's portfolio updates a hold does not keep, by identifier.
DELETE FROM portfolio_update
WHERE tenant_id = current_tenant_id() AND author_id = sqlc.arg('author_id')
  AND id = ANY(sqlc.arg('ids')::uuid[])
RETURNING id;

-- name: DeletePageDraftsOf :many
-- The drafts the person edited last that a hold does not keep, by page. The published page stays.
DELETE FROM page_draft
WHERE tenant_id = current_tenant_id() AND updated_by = sqlc.arg('author_id')
  AND page_id = ANY(sqlc.arg('ids')::uuid[])
RETURNING page_id;

-- name: ClearAssignmentsOn :execrows
-- The person's assignments a hold does not keep: the entry goes back to nobody.
UPDATE work_item SET assignee_id = NULL, updated_at = sqlc.arg('updated_at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND assignee_id = sqlc.arg('account_id') AND deleted_at IS NULL
  AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: UpsertErasureKept :exec
-- What one hold keeps for one case, now. A row that was erased or blocked and keeps something again
-- is pending again; when it was first recorded stays.
INSERT INTO erasure_kept (
  tenant_id, request_id, hold_id, hold_scope, hold_scope_id,
  account, entries, comments, assignments, intake, recorded_at
) VALUES (
  current_tenant_id(), sqlc.arg('request_id'), sqlc.arg('hold_id'), sqlc.arg('hold_scope'),
  sqlc.narg('hold_scope_id'), sqlc.arg('account'), sqlc.arg('entries'), sqlc.arg('comments'),
  sqlc.arg('assignments'), sqlc.arg('intake'), sqlc.arg('recorded_at')
)
ON CONFLICT (tenant_id, request_id, hold_id) DO UPDATE SET
  hold_scope = EXCLUDED.hold_scope, hold_scope_id = EXCLUDED.hold_scope_id,
  account = EXCLUDED.account, entries = EXCLUDED.entries, comments = EXCLUDED.comments,
  assignments = EXCLUDED.assignments, intake = EXCLUDED.intake,
  erased_at = NULL, blocked_code = NULL, blocked_params = NULL;

-- name: EraseErasureKept :execrows
-- Every pending row of the case whose hold keeps nothing any more: its part has been erased.
UPDATE erasure_kept SET erased_at = sqlc.arg('erased_at'), blocked_code = NULL, blocked_params = NULL
WHERE tenant_id = current_tenant_id() AND request_id = sqlc.arg('request_id') AND erased_at IS NULL
  AND NOT (hold_id = ANY(sqlc.arg('still_keeping')::uuid[]));

-- name: BlockErasureKept :execrows
-- The remainder could not be carried out: every pending row of the case says why until it is.
UPDATE erasure_kept SET blocked_code = sqlc.arg('blocked_code'), blocked_params = sqlc.arg('blocked_params')
WHERE tenant_id = current_tenant_id() AND request_id = sqlc.arg('request_id') AND erased_at IS NULL;

-- name: ErasureKeptOf :many
SELECT request_id, hold_id, hold_scope, hold_scope_id, account, entries, comments, assignments,
       intake, recorded_at, erased_at, blocked_code, blocked_params
FROM erasure_kept
WHERE tenant_id = current_tenant_id() AND request_id = ANY(sqlc.arg('request_ids')::uuid[])
ORDER BY recorded_at, hold_id;

-- name: PendingErasureKept :many
-- The cases something is still kept for, and under which hold - all of them, or one hold's.
SELECT request_id, hold_id
FROM erasure_kept
WHERE tenant_id = current_tenant_id() AND erased_at IS NULL
  AND (sqlc.narg('hold_id')::uuid IS NULL OR hold_id = sqlc.narg('hold_id')::uuid)
ORDER BY request_id, hold_id;

-- name: CountIntakeOf :one
-- How much of the intake carries the person's address or names them as its submitter: what a hold
-- on the workspace keeps of it.
SELECT count(*) FROM jumble_entry
WHERE tenant_id = current_tenant_id()
  AND (created_by = sqlc.arg('account_id')
       OR lower(sender) = (SELECT lower(a.email) FROM account a WHERE a.id = sqlc.arg('account_id')));

-- name: RestrictedPeople :many
-- Whose processing is restricted (Art. 18, data-protection.md §4): every account whose status is
-- RESTRICTED, and every account a legal hold still keeps contributions of - the subject of an
-- erasure case with a part not yet erased (§4.1), whatever its status: an invited or disabled one
-- keeps its status, which RESTRICTED would turn into one that may act, and an anonymised one has no
-- other mark. Not every anonymised account: what an erasure anonymised without a hold is the
-- workspace's content. The names and the address are what a prompt builder replaces in what
-- remains; an anonymised account has none left.
SELECT a.id AS account_id, a.display_name, a.email, a.sign_in_name
FROM account a
WHERE a.tenant_id = current_tenant_id()
  AND a.deleted_at IS NULL
  AND (a.status = 'RESTRICTED'
    OR EXISTS (
      SELECT 1 FROM erasure_kept k
      JOIN data_subject_request r ON r.tenant_id = k.tenant_id AND r.id = k.request_id
      WHERE k.tenant_id = current_tenant_id() AND k.erased_at IS NULL
        AND r.subject_account_id = a.id))
ORDER BY a.id;

-- name: ErasureKeepsAccount :one
-- Whether a case still keeps this account because of a hold. Its restriction stands until the rest
-- of the erasure has run.
SELECT EXISTS (
  SELECT 1 FROM erasure_kept k
  JOIN data_subject_request r ON r.tenant_id = k.tenant_id AND r.id = k.request_id
  WHERE k.tenant_id = current_tenant_id() AND k.account AND k.erased_at IS NULL
    AND r.subject_account_id = sqlc.arg('account_id')
) AS kept;

-- name: InsertRecoveredErasureCase :execrows
-- An erasure case a point-in-time recovery rewound away, written again as it stood at the end of the
-- archive (backup-restore.md §8.5 step 5): its own identifier, moments, deadline and extension, open
-- until the erasure has run again. Nothing when the workspace holds the case already - the caller
-- then compares what it holds.
INSERT INTO data_subject_request (
  id, tenant_id, subject_account_id, subject_email, kind, status, scope, erasure_mode,
  received_at, due_at, handled_by, notes, original_due_at, extension_reason, informed_on
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.narg('subject_account_id'), sqlc.narg('subject_email'),
  'ERASURE', 'IN_PROGRESS', 'TENANT', sqlc.arg('erasure_mode'),
  sqlc.arg('received_at'), sqlc.arg('due_at'), sqlc.narg('handled_by'), sqlc.narg('notes'),
  sqlc.narg('original_due_at'), sqlc.narg('extension_reason'), sqlc.narg('informed_on')
)
ON CONFLICT (id) DO NOTHING;

-- name: CompleteReappliedErasure :execrows
-- Completes a case whose erasure ran again, at the moment it was first completed - but only while it
-- is open: the rewound job of the same case may run beside the operator's re-run, and the one that
-- completes second must find it completed rather than complete it twice. A case that waited is open
-- too: its erasure ran before the rewind, and the completion clears why it waited.
UPDATE data_subject_request SET
  status             = 'COMPLETED',
  erasure_mode       = sqlc.arg('erasure_mode'),
  completed_at       = sqlc.arg('completed_at'),
  subject_account_id = sqlc.narg('subject_account_id'),
  refusal_code       = NULL,
  refusal_params     = NULL,
  refused_at         = NULL
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id()
  AND status IN ('RECEIVED', 'IN_PROGRESS', 'BLOCKED');

-- name: InsertRecoveredCase :execrows
-- A data subject case of any kind a point-in-time recovery rewound away, written again as it stood
-- at the end of the archive (backup-restore.md §8.5): its own identifier, state, moments, deadline,
-- extension and refusal. Nothing when the identifier is taken - the caller then compares.
INSERT INTO data_subject_request (
  id, tenant_id, subject_account_id, subject_email, kind, status, scope, erasure_mode,
  received_at, due_at, completed_at, handled_by, rejection_reason, notes, original_due_at,
  extension_reason, informed_on, refusal_code, refusal_params, refused_at
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.narg('subject_account_id'), sqlc.narg('subject_email'),
  sqlc.arg('kind'), sqlc.arg('status'), sqlc.arg('scope'), sqlc.narg('erasure_mode'),
  sqlc.arg('received_at'), sqlc.arg('due_at'), sqlc.narg('completed_at'), sqlc.narg('handled_by'),
  sqlc.narg('rejection_reason'), sqlc.narg('notes'), sqlc.narg('original_due_at'),
  sqlc.narg('extension_reason'), sqlc.narg('informed_on'), sqlc.narg('refusal_code'),
  sqlc.narg('refusal_params'), sqlc.narg('refused_at')
)
ON CONFLICT (id) DO NOTHING;

-- name: AdvanceRecoveredCase :execrows
-- Moves a case the recovered workspace holds to the later state it had at the end of the archive,
-- only while it still stands in the state the caller compared: a writer in between wins.
UPDATE data_subject_request SET
  status             = sqlc.arg('status'),
  erasure_mode       = sqlc.narg('erasure_mode'),
  due_at             = sqlc.arg('due_at'),
  completed_at       = sqlc.narg('completed_at'),
  handled_by         = sqlc.narg('handled_by'),
  rejection_reason   = sqlc.narg('rejection_reason'),
  notes              = sqlc.narg('notes'),
  original_due_at    = sqlc.narg('original_due_at'),
  extension_reason   = sqlc.narg('extension_reason'),
  informed_on        = sqlc.narg('informed_on'),
  refusal_code       = sqlc.narg('refusal_code'),
  refusal_params     = sqlc.narg('refusal_params'),
  refused_at         = sqlc.narg('refused_at')
WHERE id = sqlc.arg('id') AND tenant_id = current_tenant_id() AND status = sqlc.arg('held_status');

-- name: RecoveredDataSubjectRequests :many
-- The cases of the transaction's workspace that a rewind to the recovery point took or set back, as
-- the temporary cluster recovered to the end of the WAL archive holds them (backup-restore.md
-- §8.5): received, completed or set waiting after the point, or named by a case's trail entry after
-- it. An erasure completed after the point is left out: carrying out the erasures again writes and
-- completes it (RecoveredErasureCases). The workspace is named in the statement as well as by row
-- level security (RecoveredLegalHolds' reason).
SELECT r.id, r.subject_account_id, r.subject_email, r.kind, r.status, r.scope, r.erasure_mode,
       r.received_at, r.due_at, r.completed_at, r.handled_by, r.rejection_reason, r.target_id,
       r.result_archive, r.notes, r.original_due_at, r.extension_reason, r.informed_on,
       r.refusal_code, r.refusal_params, r.refused_at
FROM data_subject_request r
WHERE r.tenant_id = current_tenant_id()
  AND NOT (r.kind = 'ERASURE' AND r.status = 'COMPLETED' AND r.completed_at > sqlc.arg('recovery_point'))
  AND (r.received_at > sqlc.arg('recovery_point')
    OR r.completed_at > sqlc.arg('recovery_point')
    OR r.refused_at > sqlc.arg('recovery_point')
    OR EXISTS (
      SELECT 1 FROM audit_log a
      WHERE a.tenant_id = r.tenant_id AND a.action LIKE 'dsr.%'
        AND a.target_type = 'data_subject_request' AND a.target_id = r.id
        AND a.occurred_at > sqlc.arg('recovery_point')))
ORDER BY r.received_at, r.id;

-- name: RecoveredWorkspaceDeletion :one
-- Where the workspace's deletion stood at the end of the archive, read from the temporary cluster:
-- a rewind brings back a workspace whose deletion was requested or carried out after the point,
-- and the operator decides about it (backup-restore.md §8.5).
SELECT status::text AS status, purge_after, deleted_at
FROM tenant WHERE id = current_tenant_id();

-- name: SubjectAccountExists :one
-- Whether the recovered workspace has the account an erasure is about. One created after the
-- recovery point went with the rewind, and there is nothing of it to erase.
SELECT EXISTS (
  SELECT 1 FROM account WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('account_id')
) AS present;

-- name: RecoveredErasureCases :many
-- The erasure cases of the transaction's workspace completed after the recovery point, as the
-- temporary cluster recovered to the end of the WAL archive holds them (backup-restore.md §8.5
-- step 5). The workspace is named in the statement as well as by row level security, because the
-- operator may connect with a role that bypasses the policy (RecoveredLegalHolds' reason).
--
-- A full deletion's case no longer names its subject once the account went. `erased_accounts` are
-- the accounts the erasure removed: the journal's account row written with the same clock reading as
-- the case's `dsr.erased` entry. The caller takes exactly one, and reports none or several rather
-- than guess.
SELECT r.id, r.subject_account_id, r.subject_email, r.erasure_mode, r.received_at, r.due_at,
       r.completed_at, r.handled_by, r.notes, r.original_due_at, r.extension_reason, r.informed_on,
       coalesce((
         SELECT array_agg(DISTINCT j.entity_id ORDER BY j.entity_id)
         FROM audit_log a
         JOIN deletion_journal j
           ON j.tenant_id = a.tenant_id AND j.deleted_at = a.occurred_at
          AND j.entity = 'account' AND j.reason = 'DSR_ERASURE'
         WHERE a.tenant_id = r.tenant_id AND a.action = 'dsr.erased'
           AND a.target_type = 'data_subject_request' AND a.target_id = r.id
       ), '{}')::uuid[] AS erased_accounts
FROM data_subject_request r
WHERE r.tenant_id = current_tenant_id() AND r.kind = 'ERASURE' AND r.status = 'COMPLETED'
  AND r.completed_at > sqlc.arg('recovery_point')
ORDER BY r.completed_at, r.id;
