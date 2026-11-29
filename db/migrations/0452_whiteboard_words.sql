-- The words on a board, for search (UC-CNV-01 check 25), and the references of the version-2
-- scene: a card's anchor and a table's cells. search_words is every text of the scene in drawing
-- order, a table's cells row by row, bounded so that its tsvector stays under PostgreSQL's limit;
-- search_document is the title (A) and the words (B) under 'simple', since a board has no
-- content language. Both are the trigger's; nothing writes them by hand but 0453's backfill of
-- the boards written before. Expand only (rule 12).
-- +goose Up
ALTER TABLE whiteboard ADD COLUMN IF NOT EXISTS search_words text NOT NULL DEFAULT '';
ALTER TABLE whiteboard ADD COLUMN IF NOT EXISTS search_document tsvector;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION whiteboard_words_of(scene jsonb) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT left(coalesce(string_agg(words.w, E'\n' ORDER BY words.o, words.r, words.c), ''), 262144)
  FROM (
    SELECT e.o, 0::bigint AS r, 0::bigint AS c, e.v ->> 'text' AS w
      FROM jsonb_array_elements(scene) WITH ORDINALITY AS e(v, o)
     WHERE coalesce(e.v ->> 'text', '') <> ''
    UNION ALL
    SELECT e.o, rw.r, cl.c, cl.w
      FROM jsonb_array_elements(scene) WITH ORDINALITY AS e(v, o),
           jsonb_array_elements(CASE WHEN jsonb_typeof(e.v -> 'cells') = 'array'
                                     THEN e.v -> 'cells' ELSE '[]'::jsonb END) WITH ORDINALITY AS rw(cells, r),
           jsonb_array_elements_text(CASE WHEN jsonb_typeof(rw.cells) = 'array'
                                          THEN rw.cells ELSE '[]'::jsonb END) WITH ORDINALITY AS cl(w, c)
     WHERE e.v ->> 'kind' = 'TABLE' AND cl.w <> ''
  ) AS words
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION whiteboard_search_document() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
  words text := whiteboard_words_of(NEW.scene);
BEGIN
  -- A save that moved, coloured or resized objects changes no words: the stored words and their
  -- tsvector are kept as they are, and no to_tsvector runs.
  IF TG_OP = 'UPDATE' AND words = OLD.search_words AND NEW.title IS NOT DISTINCT FROM OLD.title THEN
    NEW.search_words := OLD.search_words;
    NEW.search_document := OLD.search_document;
    RETURN NEW;
  END IF;
  NEW.search_words := words;
  NEW.search_document := setweight(to_tsvector('simple', coalesce(NEW.title, '')), 'A')
                      || setweight(to_tsvector('simple', words), 'B');
  RETURN NEW;
END $$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS whiteboard_search_document ON whiteboard;
CREATE TRIGGER whiteboard_search_document BEFORE INSERT OR UPDATE OF title, scene ON whiteboard
  FOR EACH ROW EXECUTE FUNCTION whiteboard_search_document();

-- The prefix query of the search's lowered words, every one required; a word without a letter
-- or a digit is left out. Built from bound values, so no byte of them becomes SQL text (rule 9).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION hubtask_prefix_query(terms text[]) RETURNS tsquery
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT to_tsquery('simple', coalesce(string_agg(
           '''' || replace(replace(t, '\', '\\'), '''', '''''') || ''':*', ' & '), ''))
    FROM unnest(terms) AS t
   WHERE t ~ '[[:alnum:]]'
$$;
-- +goose StatementEnd

-- The references of a scene (0240's function, replaced): a card's anchor is kept, and a table's
-- cells are read for their `hubtask:` links as an object's text is.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION whiteboard_reference_of_scene() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  DELETE FROM whiteboard_reference WHERE tenant_id = NEW.tenant_id AND whiteboard_id = NEW.id;
  IF NEW.deleted_at IS NULL THEN
    INSERT INTO whiteboard_reference (tenant_id, whiteboard_id, target_kind, target_id, anchor, strength)
    SELECT NEW.tenant_id, NEW.id, found.target_kind, found.target_id, found.anchor,
           (array_agg(found.strength ORDER BY found.rank DESC))[1]
    FROM (
      SELECT e #>> '{target,kind}' AS target_kind, (e #>> '{target,id}')::uuid AS target_id,
             coalesce(e #>> '{target,anchor}', '') AS anchor, 'CARD' AS strength, 1 AS rank
        FROM jsonb_array_elements(NEW.scene) AS e
       WHERE e ->> 'kind' = 'CARD' AND e #>> '{target,id}' IS NOT NULL
      UNION ALL
      SELECT r.target_kind, r.target_id, r.anchor, r.strength,
             CASE r.strength WHEN 'EMBED' THEN 2 WHEN 'CARD' THEN 1 ELSE 0 END
        FROM (SELECT e ->> 'text' AS t FROM jsonb_array_elements(NEW.scene) AS e
              UNION ALL
              SELECT cl.t FROM jsonb_array_elements(NEW.scene) AS e,
                     jsonb_array_elements(CASE WHEN jsonb_typeof(e -> 'cells') = 'array'
                                               THEN e -> 'cells' ELSE '[]'::jsonb END) AS rw(cells),
                     jsonb_array_elements_text(CASE WHEN jsonb_typeof(rw.cells) = 'array'
                                                    THEN rw.cells ELSE '[]'::jsonb END) AS cl(t)
               WHERE e ->> 'kind' = 'TABLE') AS texts,
             entry_references_of(texts.t) AS r
       WHERE position('hubtask:' IN coalesce(texts.t, '')) > 0
    ) AS found
    WHERE NOT (found.target_kind = 'WHITEBOARD' AND found.target_id = NEW.id AND found.anchor = '')
    GROUP BY found.target_kind, found.target_id, found.anchor;
  END IF;
  RETURN NULL;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
