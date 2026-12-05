-- In a label a backslash escapes any one character, a line end too (specification.md §2.4): the
-- pattern of `entry_references_of` opens with `(?s)`, so that its `.` matches every character
-- whatever the default, as reference.Extract's `(?s:.)` and the web app's `[^]` do. Before, Go's
-- `.` did not match `\n` and JavaScript's matched none of `\n`, `\r`, U+2028 and U+2029, so the
-- trigger kept a backlink the server and the web app did not see. A label holds at most 500 units
-- (a character, or a backslash and the character after it), reference.MaxLabelLength, written
-- `{0,250}` twice since PostgreSQL bounds a repetition at 255; the web app's backtracking search
-- needs the bound to stay linear, and the three grammars agree only if all three hold it.
-- Otherwise as migration 0454 wrote it. A new migration rather than a correction of 0454, though 0454 is not merged: databases
-- this branch ran on already hold 0454 and would never see a correction of it.
--
-- Safe for rolling updates (rule 12): the function keeps its signature, and older code calls it
-- alike. It answers differently for a backslash before a line end and for a label past 500 units;
-- texts already stored keep the references they were written with until they are next written. No
-- backfill.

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
      '(?s)\\[*_~`\[\]()\\-]|(!?)\[((?:(?:[^\]\\]|\\.){0,250}){0,2})\]\(hubtask:([a-z]+)/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})(?:#([A-Za-z0-9_-]{1,64}))?\)',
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
