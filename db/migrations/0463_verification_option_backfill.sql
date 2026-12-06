-- The Wiki's *Verification* (specification "levels", application §3.1, data §6.1): it left
-- *Drafts and verification*, which is *Drafts* alone now. As 0460 wrote the Wiki's other options,
-- it is written ON where the Wiki is stored on, with the Wiki's hold, at the same level and place;
-- and at every hub that stores *Drafts* true, so a hub that held the joined option keeps both. The
-- drafts flag keeps what it stores. Copied, never resolved. A key that already holds a value keeps
-- it, so a rerun writes nothing.
--
-- Data only, expand-safe (rule 12): a pod of the previous release reads `module.%` by prefix and
-- resolves only the options it knows (module.Options), so it leaves the new key alone. The
-- installation level's version moves, so a screen opened on the previous release cannot save the
-- module area back over the new key.
--
-- Row level security is FORCE-d on setting_value, so a migrator that is neither superuser nor
-- BYPASSRLS gives itself a policy for the block and takes it away again, as 0460 does.
-- +goose Up
-- +goose StatementBegin
DO $verification_option$
DECLARE
  unrestricted boolean;
BEGIN
  SELECT rolsuper OR rolbypassrls INTO unrestricted FROM pg_roles WHERE rolname = current_user;
  IF NOT unrestricted THEN
    EXECUTE 'CREATE POLICY verification_backfill ON setting_value TO CURRENT_USER USING (true) WITH CHECK (true)';
  END IF;

  CREATE TEMPORARY TABLE module_option_0463 (module text NOT NULL, key text NOT NULL) ON COMMIT DROP;
  INSERT INTO module_option_0463 (module, key) VALUES
    ('module.knowledge', 'module.knowledge.verification');

  INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, allowed, set_by, updated_at)
  SELECT gen_random_uuid(), sv.tenant_id, sv.level, sv.scope_id, o.key, '"ON"', sv.hold, sv.allowed, sv.set_by, sv.updated_at
    FROM setting_value sv JOIN module_option_0463 o ON o.module = sv.key
   WHERE sv.value = 'true'::jsonb
  ON CONFLICT (tenant_id, level, scope_id, key) DO NOTHING;

  INSERT INTO plan_setting (plan_id, key, value, locked)
  SELECT ps.plan_id, o.key, '"ON"', ps.locked
    FROM plan_setting ps JOIN module_option_0463 o ON o.module = ps.key
   WHERE ps.value = 'true'::jsonb
  ON CONFLICT (plan_id, key) DO NOTHING;

  INSERT INTO instance_setting (key, value, lock_origin, updated_by, updated_at)
  SELECT o.key, '"ON"', i.lock_origin, i.updated_by, i.updated_at
    FROM instance_setting i JOIN module_option_0463 o ON o.module = i.key
   WHERE i.value = 'true'::jsonb
  ON CONFLICT (key) DO NOTHING;

  -- A hub that stores Drafts true keeps verification beside it.
  INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, allowed, set_by, updated_at)
  SELECT gen_random_uuid(), d.tenant_id, 'HUB', d.scope_id, 'module.knowledge.verification', '"ON"', 'SET', NULL, d.set_by, d.updated_at
    FROM setting_value d
   WHERE d.key = 'knowledge.drafts' AND d.level = 'HUB' AND d.value = 'true'::jsonb
  ON CONFLICT (tenant_id, level, scope_id, key) DO NOTHING;

  IF NOT unrestricted THEN
    EXECUTE 'DROP POLICY verification_backfill ON setting_value';
  END IF;

  UPDATE instance_setting
     SET value = to_jsonb(value::text::bigint + 1), updated_at = now()
   WHERE key = 'level.version';
END $verification_option$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
