-- A workspace's own whiteboard templates (UC-CNV-12): a board's or a frame's objects kept under a
-- name, offered to everyone who makes a board, written by whoever may shape the workspace. The
-- template's pictures and files are placed on it as a board's are, so a board made from it reads
-- them (whiteboard_template_media). Expand only: new tables nothing older reads (rule 12).
-- +goose Up
CREATE TABLE IF NOT EXISTS whiteboard_template (
  id          uuid PRIMARY KEY,
  tenant_id   uuid NOT NULL REFERENCES tenant(id) ON DELETE CASCADE,
  name        text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
  description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 500),
  scene       jsonb NOT NULL CHECK (jsonb_typeof(scene) = 'array'
                                    AND jsonb_array_length(scene) BETWEEN 1 AND 5000),
  created_by  uuid NOT NULL,
  created_at  timestamptz NOT NULL,
  updated_by  uuid NOT NULL,
  updated_at  timestamptz NOT NULL,
  deleted_at  timestamptz,
  version     integer NOT NULL DEFAULT 1,
  UNIQUE (tenant_id, id)
);
-- A deleted template frees its name; the coalesce-free form suffices: there is one scope.
CREATE UNIQUE INDEX IF NOT EXISTS whiteboard_template_name_uq
  ON whiteboard_template (tenant_id, lower(name)) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS whiteboard_template_list_idx
  ON whiteboard_template (tenant_id, lower(name), id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS whiteboard_template_created_by_ref_idx
  ON whiteboard_template (tenant_id, created_by);
CREATE INDEX IF NOT EXISTS whiteboard_template_updated_by_ref_idx
  ON whiteboard_template (tenant_id, updated_by);

ALTER TABLE whiteboard_template ENABLE ROW LEVEL SECURITY;
ALTER TABLE whiteboard_template FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON whiteboard_template;
CREATE POLICY tenant_isolation ON whiteboard_template
  USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());
GRANT SELECT, INSERT, UPDATE, DELETE ON whiteboard_template TO hubtask_app;

CREATE TABLE IF NOT EXISTS whiteboard_template_media (
  tenant_id   uuid NOT NULL,
  template_id uuid NOT NULL,
  media_id    uuid NOT NULL,
  PRIMARY KEY (tenant_id, template_id, media_id),
  CONSTRAINT whiteboard_template_media_template_fkey FOREIGN KEY (tenant_id, template_id)
    REFERENCES whiteboard_template (tenant_id, id) ON DELETE CASCADE,
  CONSTRAINT whiteboard_template_media_object_fkey FOREIGN KEY (tenant_id, media_id)
    REFERENCES media_object (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS whiteboard_template_media_object_idx
  ON whiteboard_template_media (tenant_id, media_id);

ALTER TABLE whiteboard_template_media ENABLE ROW LEVEL SECURITY;
ALTER TABLE whiteboard_template_media FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON whiteboard_template_media;
CREATE POLICY tenant_isolation ON whiteboard_template_media
  USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());
GRANT SELECT, INSERT, DELETE ON whiteboard_template_media TO hubtask_app;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
