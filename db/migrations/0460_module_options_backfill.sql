-- The products' options (specification "levels", data §6.1, §6.2; UC-WRK-50 check 13): every
-- option of a product is written ON where the product is stored on, with the product's hold, at the
-- same level and place, so nothing a place has today disappears. A hub that stores nothing inherits
-- its workspace's row, as it does for the product. Copied, never resolved: resolving in SQL would
-- copy setting.Resolve into a migration that then drifts. Besides that rule:
--   - Agents' *Every act approved* is written AVAILABLE above the hubs, never at a hub, so each
--     workspace's agent policies keep deciding as before;
--   - help articles only where the desk is on for that place as well;
--   - *Types and forms* also where a structure layer names entry types;
--   - Insight wherever Goals is stored, as 0444 copied Posts from Knowledge;
--   - the four flag options are not written.
-- A key that already holds a value keeps it, so a rerun writes nothing.
--
-- Data only, expand-safe (rule 12): a pod of the previous release reads `module.%` by prefix and
-- skips a key it cannot parse (module.OfSettingKey). The installation level's version moves, so a
-- screen opened on the previous release cannot save the module area back over the new keys.
--
-- Row level security is FORCE-d on setting_value, tenant and container, so a migrator that is
-- neither superuser nor BYPASSRLS would copy nothing and report success; it gives itself a policy
-- for the block and takes it away again, as 0444 does.
-- +goose Up
-- +goose StatementBegin
DO $module_options$
DECLARE
  unrestricted boolean;
BEGIN
  SELECT rolsuper OR rolbypassrls INTO unrestricted FROM pg_roles WHERE rolname = current_user;
  IF NOT unrestricted THEN
    EXECUTE 'CREATE POLICY module_options_backfill ON setting_value TO CURRENT_USER USING (true) WITH CHECK (true)';
    EXECUTE 'CREATE POLICY module_options_backfill ON tenant TO CURRENT_USER USING (true) WITH CHECK (true)';
    EXECUTE 'CREATE POLICY module_options_backfill ON container TO CURRENT_USER USING (true) WITH CHECK (true)';
  END IF;

  CREATE TEMPORARY TABLE module_option_0460 (module text NOT NULL, key text NOT NULL) ON COMMIT DROP;
  INSERT INTO module_option_0460 (module, key) VALUES
    ('module.workflows', 'module.workflows.types_forms'),
    ('module.workflows', 'module.workflows.approvals'),
    ('module.workflows', 'module.workflows.own_levels'),
    ('module.planning', 'module.planning.estimates'),
    ('module.planning', 'module.planning.sprints'),
    ('module.planning', 'module.planning.releases'),
    ('module.planning', 'module.planning.baselines'),
    ('module.knowledge', 'module.knowledge.comments'),
    ('module.knowledge', 'module.knowledge.translations'),
    ('module.whiteboard', 'module.whiteboard.comments'),
    ('module.whiteboard', 'module.whiteboard.sessions'),
    ('module.service_desk', 'module.service_desk.promises'),
    ('module.service_desk', 'module.service_desk.reply_templates'),
    ('module.service_desk', 'module.service_desk.satisfaction'),
    ('module.service_desk', 'module.service_desk.organisations'),
    ('module.assets', 'module.assets.discovery'),
    ('module.assets', 'module.assets.attestation'),
    ('module.assets', 'module.assets.register'),
    ('module.assets', 'module.assets.software'),
    ('module.time', 'module.time.timesheets'),
    ('module.time', 'module.time.capacity'),
    ('module.time', 'module.time.rates_budgets'),
    ('module.goals', 'module.goals.portfolios');

  -- Every option ON where its product is stored on.
  INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, allowed, set_by, updated_at)
  SELECT gen_random_uuid(), sv.tenant_id, sv.level, sv.scope_id, o.key, '"ON"', sv.hold, sv.allowed, sv.set_by, sv.updated_at
    FROM setting_value sv JOIN module_option_0460 o ON o.module = sv.key
   WHERE sv.value = 'true'::jsonb
  ON CONFLICT (tenant_id, level, scope_id, key) DO NOTHING;

  INSERT INTO plan_setting (plan_id, key, value, locked)
  SELECT ps.plan_id, o.key, '"ON"', ps.locked
    FROM plan_setting ps JOIN module_option_0460 o ON o.module = ps.key
   WHERE ps.value = 'true'::jsonb
  ON CONFLICT (plan_id, key) DO NOTHING;

  INSERT INTO instance_setting (key, value, lock_origin, updated_by, updated_at)
  SELECT o.key, '"ON"', i.lock_origin, i.updated_by, i.updated_at
    FROM instance_setting i JOIN module_option_0460 o ON o.module = i.key
   WHERE i.value = 'true'::jsonb
  ON CONFLICT (key) DO NOTHING;

  -- Help articles where Knowledge is stored on and the desk is on for the same place.
  INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, allowed, set_by, updated_at)
  SELECT gen_random_uuid(), k.tenant_id, k.level, k.scope_id, 'module.knowledge.help_articles', '"ON"', k.hold, k.allowed, k.set_by, k.updated_at
    FROM setting_value k
    LEFT JOIN setting_value d ON d.tenant_id = k.tenant_id AND d.level = k.level AND d.scope_id = k.scope_id
                             AND d.key = 'module.service_desk'
    LEFT JOIN setting_value w ON w.tenant_id = k.tenant_id AND w.level = 'WORKSPACE' AND w.scope_id = k.tenant_id
                             AND w.key = 'module.service_desk'
   WHERE k.key = 'module.knowledge' AND k.value = 'true'::jsonb AND k.level IN ('WORKSPACE', 'HUB')
     AND (d.value = 'true'::jsonb OR (k.level = 'HUB' AND d.id IS NULL AND w.value = 'true'::jsonb))
  ON CONFLICT (tenant_id, level, scope_id, key) DO NOTHING;

  INSERT INTO plan_setting (plan_id, key, value, locked)
  SELECT k.plan_id, 'module.knowledge.help_articles', '"ON"', k.locked
    FROM plan_setting k
    JOIN plan_setting d ON d.plan_id = k.plan_id AND d.key = 'module.service_desk' AND d.value = 'true'::jsonb
   WHERE k.key = 'module.knowledge' AND k.value = 'true'::jsonb
  ON CONFLICT (plan_id, key) DO NOTHING;

  INSERT INTO instance_setting (key, value, lock_origin, updated_by, updated_at)
  SELECT 'module.knowledge.help_articles', '"ON"', k.lock_origin, k.updated_by, k.updated_at
    FROM instance_setting k
    JOIN instance_setting d ON d.key = 'module.service_desk' AND d.value = 'true'::jsonb
   WHERE k.key = 'module.knowledge' AND k.value = 'true'::jsonb
  ON CONFLICT (key) DO NOTHING;

  -- Every act approved: AVAILABLE above the hubs wherever Agents is stored on, a workspace whose
  -- hub alone stores it included.
  INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, allowed, set_by, updated_at)
  SELECT gen_random_uuid(), a.tenant_id, 'WORKSPACE', a.tenant_id, 'module.agents.approve_every_act', '"AVAILABLE"', 'SET', NULL, NULL, max(a.updated_at)
    FROM setting_value a
   WHERE a.key = 'module.agents' AND a.value = 'true'::jsonb AND a.level IN ('WORKSPACE', 'HUB')
   GROUP BY a.tenant_id
  ON CONFLICT (tenant_id, level, scope_id, key) DO NOTHING;

  INSERT INTO plan_setting (plan_id, key, value, locked)
  SELECT plan_id, 'module.agents.approve_every_act', '"AVAILABLE"', false
    FROM plan_setting
   WHERE key = 'module.agents' AND value = 'true'::jsonb
  ON CONFLICT (plan_id, key) DO NOTHING;

  INSERT INTO instance_setting (key, value, lock_origin, updated_by, updated_at)
  SELECT 'module.agents.approve_every_act', '"AVAILABLE"', 'OPEN', updated_by, updated_at
    FROM instance_setting
   WHERE key = 'module.agents' AND value = 'true'::jsonb
  ON CONFLICT (key) DO NOTHING;

  -- Types and forms where a structure layer names entry types.
  INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, allowed, set_by, updated_at)
  SELECT gen_random_uuid(), t.id, 'WORKSPACE', t.id, 'module.workflows.types_forms', '"ON"', 'SET', NULL, NULL, now()
    FROM tenant t
   WHERE jsonb_typeof(t.settings #> '{structure,settings,entry_types}') = 'object'
  ON CONFLICT (tenant_id, level, scope_id, key) DO NOTHING;

  INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, allowed, set_by, updated_at)
  SELECT gen_random_uuid(), c.tenant_id, c.type::text, c.id, 'module.workflows.types_forms', '"ON"', 'SET', NULL, NULL, now()
    FROM container c
   WHERE jsonb_typeof(c.policies #> '{structure,settings,entry_types}') = 'object'
  ON CONFLICT (tenant_id, level, scope_id, key) DO NOTHING;

  -- Insight wherever Goals is stored, its value and hold with it.
  INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, allowed, set_by, updated_at)
  SELECT gen_random_uuid(), tenant_id, level, scope_id, 'module.insight', value, hold, allowed, set_by, updated_at
    FROM setting_value
   WHERE key = 'module.goals'
  ON CONFLICT (tenant_id, level, scope_id, key) DO NOTHING;

  INSERT INTO plan_setting (plan_id, key, value, locked)
  SELECT plan_id, 'module.insight', value, locked
    FROM plan_setting
   WHERE key = 'module.goals'
  ON CONFLICT (plan_id, key) DO NOTHING;

  INSERT INTO instance_setting (key, value, lock_origin, updated_by, updated_at)
  SELECT 'module.insight', value, lock_origin, updated_by, updated_at
    FROM instance_setting
   WHERE key = 'module.goals'
  ON CONFLICT (key) DO NOTHING;

  IF NOT unrestricted THEN
    EXECUTE 'DROP POLICY module_options_backfill ON setting_value';
    EXECUTE 'DROP POLICY module_options_backfill ON tenant';
    EXECUTE 'DROP POLICY module_options_backfill ON container';
  END IF;

  UPDATE instance_setting
     SET value = to_jsonb(value::text::bigint + 1), updated_at = now()
   WHERE key = 'level.version';
END $module_options$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
