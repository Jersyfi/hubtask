-- The four file kinds an import already takes (UC-IMP-05 checks 6 and 7, UC-IMP-01 check 10):
-- every run of MARKDOWN, HTML, DOCX or XLSX failed at the insert since the domain and the contract
-- gained them, because 0262's check names only six kinds.
--
-- Expand only (rule 12): the CHECK widens, added NOT VALID and validated in 0477 outside a
-- transaction, so the ALTER's lock is momentary. Drop and add commit together, so the column is
-- never without its check. Every row an older binary writes passes the wider check.

-- +goose Up
ALTER TABLE import_run DROP CONSTRAINT IF EXISTS import_run_kind_check;
ALTER TABLE import_run ADD CONSTRAINT import_run_kind_check
  CHECK (kind IN ('CSV','TRELLO','GOOGLE_TASKS','MICROSOFT_TODO','JIRA','CONFLUENCE',
                  'MARKDOWN','HTML','DOCX','XLSX')) NOT VALID;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
