-- An escaped bracket neither starts nor ends a reference (specification.md §2.4): the grammar of
-- `entry_references_of` consumes an escape pair - a backslash before a character of §2.4's escape
-- row - as a match of its own and ignores it, so `[\](hubtask:entry/<id>)` and an imported
-- file's escaped words keep no hidden backlink, and a label may hold an escaped `]`. It is the
-- grammar of reference.Extract; otherwise as migration 0244 wrote it. The groups shift by one: the
-- label is a group of its own.
--
-- Safe for rolling updates (rule 12): the function only collects fewer false references and one
-- more true kind of label; older code calls it alike. No backfill: a text's references are written
-- again when the text is next written, as 0244 did. Nothing a person wrote changes.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION entry_references_of(body text)
RETURNS TABLE (target_kind text, target_id uuid, anchor text, strength text)
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT found.kind, found.id, found.anchor,
         (array_agg(found.strength ORDER BY found.rank DESC))[1]
  FROM (
    SELECT upper(m[3]) AS kind, lower(m[4])::uuid AS id, coalesce(m[5], '') AS anchor,
           CASE WHEN m[1] <> '!' THEN 'MENTION'
                WHEN upper(m[3]) IN ('VIEW', 'DASHBOARD', 'WHITEBOARD') THEN 'EMBED'
                ELSE 'CARD' END AS strength,
           CASE WHEN m[1] <> '!' THEN 0
                WHEN upper(m[3]) IN ('VIEW', 'DASHBOARD', 'WHITEBOARD') THEN 2
                ELSE 1 END AS rank
    FROM regexp_matches(
      coalesce(body, ''),
      '\\[*_~`\[\]()\\-]|(!?)\[((?:[^\]\\]|\\.)*)\]\(hubtask:([a-z]+)/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})(?:#([A-Za-z0-9_-]{1,64}))?\)',
      'g') AS m
    WHERE m[3] IS NOT NULL
      AND upper(m[3]) IN ('ENTRY', 'HUB', 'COLLECTION', 'VIEW', 'PAGE', 'WHITEBOARD', 'DASHBOARD', 'GOAL', 'SPRINT', 'CI')
  ) AS found
  GROUP BY found.kind, found.id, found.anchor
  LIMIT 200
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
