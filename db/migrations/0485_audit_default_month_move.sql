-- Entries that landed in the catch-all partition move into their month (UC-AUD-07 check 3):
-- the default is detached, the month's partition made, each workspace's rows of the month copied
-- whole (seq and hash included, so the chain is untouched) and deleted from the detached default
-- under the purge marker naming that workspace, and the default attached again. PostgreSQL will not
-- create a month's partition while the default holds rows of it; this is the only order that works.
-- Each workspace is read as itself, as 0484's drop does, so it works under FORCE on a managed
-- database. With no month given, it takes the oldest month the default holds that the instance
-- journal does not record as left over; where the owner may read across workspaces, a month only
-- rows of a workspace no longer in tenant hold is found too. Such rows make the attach refuse; the
-- move is then undone whole, nothing deleted, and the answer says left_over.
-- The month and the workspaces with entries of it are found first, without a lock on the trail.
-- Then the trail is taken exclusively in one step: every audit write takes the trail before its
-- partition, so a write waits for the move and never deadlocks with it, and a reader waits too.
-- A workspace that wrote into the month between the search and the lock makes the attach refuse;
-- the search then runs once more under the lock and the move once more. The lock is awaited a
-- second at most; the call then fails with lock_not_available, the writes queued behind it go on,
-- and the leader tries again the next hour. A session reading the default by its name makes it
-- fail at once with the same error, since the trail is held by then.
--
-- Forward-only and safe for a rolling update: a new function, which a pod of the previous release
-- never calls.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION move_audit_default_month(month date)
RETURNS TABLE (moved_month date, moved bigint, outcome text)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp SET lock_timeout = '1s' AS $$
DECLARE
  caller   text := coalesce(current_setting('app.tenant_id', true), '');
  across   boolean;
  everyone uuid[];
  present  uuid[] := '{}';
  found    uuid[];
  has_rows boolean;
  again    boolean := false;
  skipped  date[];
  one      uuid;
  oldest   timestamptz;
  first    timestamptz;
  starts   timestamptz;
  ends     timestamptz;
  n        bigint;
  total    bigint;
BEGIN
  IF to_regclass('public.audit_log_default') IS NULL THEN
    RETURN;
  END IF;
  SELECT r.rolsuper OR r.rolbypassrls INTO across FROM pg_roles r WHERE r.rolname = current_user;
  SELECT coalesce(array_agg(t.id ORDER BY t.id), '{}') INTO everyone FROM tenant t;

  IF month IS NULL THEN
    -- A month whose latest journal record is left_over waits for an operator (RB-A34).
    SELECT coalesce(array_agg(l.month), '{}') INTO skipped
    FROM (
      SELECT DISTINCT ON (e.details->>'month') (e.details->>'month')::date AS month, e.action
      FROM instance_event e
      WHERE e.action IN ('retention.default_month_left_over', 'retention.default_month_moved')
        AND e.details->>'table' = 'audit_log'
      ORDER BY e.details->>'month', e.occurred_at DESC
    ) l
    WHERE l.action = 'retention.default_month_left_over';
    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      SELECT min(d.occurred_at) INTO first FROM audit_log_default d
      WHERE d.tenant_id = one
        AND NOT (date_trunc('month', d.occurred_at)::date = ANY (skipped));
      IF first IS NOT NULL AND (oldest IS NULL OR first < oldest) THEN
        oldest := first;
      END IF;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    IF across THEN
      SELECT min(d.occurred_at) INTO first FROM audit_log_default d
      WHERE NOT (d.tenant_id = ANY (everyone))
        AND NOT (date_trunc('month', d.occurred_at)::date = ANY (skipped));
      IF first IS NOT NULL AND (oldest IS NULL OR first < oldest) THEN
        oldest := first;
      END IF;
    END IF;
    IF oldest IS NULL THEN
      RETURN;
    END IF;
    starts := date_trunc('month', oldest);
  ELSE
    starts := date_trunc('month', month);
  END IF;
  ends := starts + interval '1 month';

  -- A month that has its partition holds nothing in the default: PostgreSQL routes it there.
  IF to_regclass(format('public.%I', 'audit_log_' || to_char(starts, 'YYYY_MM'))) IS NOT NULL THEN
    RETURN;
  END IF;

  LOOP
    found := '{}';
    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      SELECT EXISTS (SELECT 1 FROM audit_log_default d
                     WHERE d.tenant_id = one AND d.occurred_at >= starts AND d.occurred_at < ends)
        INTO has_rows;
      IF has_rows THEN
        found := found || one;
      END IF;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    IF again AND found <@ present THEN
      -- Under the lock nothing was written: the attach refused a gone workspace's row.
      moved_month := starts::date; moved := 0; outcome := 'left_over';
      RETURN NEXT;
      RETURN;
    END IF;
    present := found;

    -- Every audit write takes the trail first and its partition after it; the move takes the
    -- trail exclusively in one step, the same order, so a write waits for it and never deadlocks.
    -- Taken after the search: a workspace that writes into the month meanwhile is missed, the
    -- attach then refuses, and the search runs once more under the lock, where nothing changes.
    LOCK TABLE ONLY audit_log IN ACCESS EXCLUSIVE MODE;
    -- Only who reads the default by its name holds it now: the move gives way at once rather than
    -- wait under the trail's lock, and holds the default across the retry the block's undo frees.
    LOCK TABLE audit_log_default IN ACCESS EXCLUSIVE MODE NOWAIT;
    BEGIN
      ALTER TABLE audit_log DETACH PARTITION audit_log_default;
      PERFORM ensure_audit_partition(starts::date);

      total := 0;
      FOREACH one IN ARRAY present LOOP
        PERFORM set_config('app.tenant_id', one::text, true);
        INSERT INTO audit_log
        SELECT d.* FROM audit_log_default d
        WHERE d.tenant_id = one AND d.occurred_at >= starts AND d.occurred_at < ends;
        GET DIAGNOSTICS n = ROW_COUNT;
        IF n > 0 THEN
          PERFORM set_config('hubtask.trail_purge', one::text, true);
          DELETE FROM audit_log_default d
          WHERE d.tenant_id = one AND d.occurred_at >= starts AND d.occurred_at < ends;
          PERFORM set_config('hubtask.trail_purge', '', true);
          total := total + n;
        END IF;
      END LOOP;
      PERFORM set_config('app.tenant_id', caller, true);

      ALTER TABLE audit_log ATTACH PARTITION audit_log_default DEFAULT;
      EXIT;
    EXCEPTION WHEN check_violation THEN
      -- A row of the month the copy did not reach. Everything in the block is undone, the default
      -- attached as it was, nothing deleted; the lock on the trail stays.
      PERFORM set_config('app.tenant_id', caller, true);
      PERFORM set_config('hubtask.trail_purge', '', true);
      IF again THEN
        moved_month := starts::date; moved := 0; outcome := 'left_over';
        RETURN NEXT;
        RETURN;
      END IF;
      again := true;
      SELECT coalesce(array_agg(t.id ORDER BY t.id), '{}') INTO everyone FROM tenant t;
    END;
  END LOOP;
  moved_month := starts::date; moved := total; outcome := 'moved';
  RETURN NEXT;
END $$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION move_audit_default_month(date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION move_audit_default_month(date) TO hubtask_app;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
