-- The workspace's levels (UC-WRK-47, concept "levels" §4): the rungs an entry stands on, each of one
-- shape (the enum item_type). The three system levels - keyed task, work_package, activity - are
-- declared in the domain and gain rows only with the workspace's first level of its own, in that
-- create's transaction, so no path that creates, restores or imports a workspace seeds anything.
--
-- The rank is one order over every level of the workspace, hubs' own included: a fractional key
-- compared COLLATE "C", so an insert or a move writes the row that moves and no other.
--
-- work_item gains the entry's level and its parent in another place, both without a constraint
-- here: one catalogue change under one brief lock and no scan. Their references and CHECKs are
-- added NOT VALID in 0455 and validated in 0456 and 0457, after 0453 built the indexes they need.
--
-- Expand only and safe for a rolling update (rule 12): a process of the previous release neither
-- reads nor writes the new table or columns.

-- +goose Up
SET LOCAL lock_timeout = '5s';

CREATE TABLE IF NOT EXISTS level (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenant(id) ON DELETE CASCADE,
  -- The hub it is defined at; null is the whole workspace (as entry_type.hub_id).
  hub_id        uuid,
  key           text NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]{0,49}$'),
  system        boolean NOT NULL DEFAULT false,
  -- The shape, spelled as entry_type.level spells it.
  shape         text NOT NULL CHECK (shape IN ('TASK', 'WORK_PACKAGE', 'ACTIVITY')),
  -- A person's content (rule 10); empty only on a system level nobody named.
  name          text NOT NULL CHECK (char_length(name) <= 60 AND (system OR btrim(name) <> '')),
  plural_name   text NOT NULL DEFAULT '' CHECK (char_length(plural_name) <= 60),
  translations  jsonb NOT NULL DEFAULT '{}'::jsonb
                  CHECK (jsonb_typeof(translations) = 'object' AND pg_column_size(translations) <= 65536),
  icon          text NOT NULL CHECK (icon ~ '^[a-z][a-z0-9-]{0,39}$'),
  rank_key      text NOT NULL CHECK (char_length(rank_key) BETWEEN 1 AND 64),
  children      text[] NOT NULL DEFAULT '{}' CHECK (cardinality(children) <= 30),
  standalone    boolean NOT NULL DEFAULT false,
  nests         smallint NOT NULL DEFAULT 0 CHECK (nests BETWEEN 0 AND 11),
  board         boolean NOT NULL DEFAULT false,
  archived_at   timestamptz,
  created_at    timestamptz NOT NULL,
  updated_at    timestamptz NOT NULL,
  version       integer NOT NULL DEFAULT 1,
  UNIQUE (tenant_id, id),
  CONSTRAINT level_key_uq UNIQUE (tenant_id, key),
  CONSTRAINT level_hub_fkey FOREIGN KEY (tenant_id, hub_id)
    REFERENCES container (tenant_id, id) ON DELETE CASCADE,
  CONSTRAINT level_system_check
    CHECK (NOT system OR (key = lower(shape) AND hub_id IS NULL AND archived_at IS NULL)),
  CONSTRAINT level_board_shape_check CHECK (NOT board OR shape = 'TASK'),
  CONSTRAINT level_step_childless_check CHECK (shape <> 'ACTIVITY' OR cardinality(children) = 0)
);
CREATE UNIQUE INDEX IF NOT EXISTS level_system_uq ON level (tenant_id, shape) WHERE system;
CREATE INDEX IF NOT EXISTS level_hub_idx ON level (tenant_id, hub_id) WHERE hub_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS level_rank_idx ON level (tenant_id, rank_key COLLATE "C");

ALTER TABLE level ENABLE ROW LEVEL SECURITY;
ALTER TABLE level FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON level
  USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());
GRANT SELECT, INSERT, UPDATE, DELETE ON level TO hubtask_app;

COMMENT ON COLUMN entry_type.level IS 'The shape of the type''s entries (item_type), not a level of the table level.';
COMMENT ON COLUMN setting_value.level IS 'The settings layer (WORKSPACE, HUB, COLLECTION, PERSON), not a level of the table level.';

-- The ids on an entry's materialised path, its own last: the ancestors a grouping by a level reads.
CREATE OR REPLACE FUNCTION work_item_path_ids(path text) RETURNS uuid[]
  LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT
  AS 'SELECT string_to_array(btrim($1, ''/''), ''/'')::uuid[]';

-- Only a workspace's own level is stored; null is the system level of the entry's shape.
ALTER TABLE work_item ADD COLUMN IF NOT EXISTS level text, ADD COLUMN IF NOT EXISTS part_of_id uuid;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
