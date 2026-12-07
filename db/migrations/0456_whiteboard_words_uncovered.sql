-- The words on a board that search reads (UC-CNV-01 check 25) leave out an object private mode
-- covers (`covered_by`, specification-client.md §10.2): a search's passage would otherwise show
-- another person's covered words to everyone who may read the hub. One index cannot answer the
-- maker differently from the others, so a covered object's words are found by nobody until they
-- are revealed, which saves the scene without `covered_by` and fills the words again. Otherwise as
-- migration 0452 wrote the function. A new migration rather than a correction of 0452, though 0452
-- is not merged: databases this branch ran on already hold 0452 and would never see a correction.
--
-- Safe for rolling updates (rule 12): the function keeps its signature and the trigger calls it
-- alike for every pod's writes. The boards that hold a covered object now are written anew here;
-- private mode is rare, so they are few, and only their two derived columns change: no trigger
-- fires and no version moves.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION whiteboard_words_of(scene jsonb) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT left(coalesce(string_agg(words.w, E'\n' ORDER BY words.o, words.r, words.c), ''), 262144)
  FROM (
    SELECT e.o, 0::bigint AS r, 0::bigint AS c, e.v ->> 'text' AS w
      FROM jsonb_array_elements(scene) WITH ORDINALITY AS e(v, o)
     WHERE coalesce(e.v ->> 'text', '') <> '' AND coalesce(e.v ->> 'covered_by', '') = ''
    UNION ALL
    SELECT e.o, rw.r, cl.c, cl.w
      FROM jsonb_array_elements(scene) WITH ORDINALITY AS e(v, o),
           jsonb_array_elements(CASE WHEN jsonb_typeof(e.v -> 'cells') = 'array'
                                     THEN e.v -> 'cells' ELSE '[]'::jsonb END) WITH ORDINALITY AS rw(cells, r),
           jsonb_array_elements_text(CASE WHEN jsonb_typeof(rw.cells) = 'array'
                                          THEN rw.cells ELSE '[]'::jsonb END) WITH ORDINALITY AS cl(w, c)
     WHERE e.v ->> 'kind' = 'TABLE' AND cl.w <> '' AND coalesce(e.v ->> 'covered_by', '') = ''
  ) AS words
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $uncover$
DECLARE
  unrestricted boolean;
BEGIN
  -- A migrator without BYPASSRLS would see no board through the tenant policy: it gives itself one
  -- for this transaction's update, as 0453's walk does.
  SELECT rolsuper OR rolbypassrls INTO unrestricted FROM pg_roles WHERE rolname = current_user;
  IF NOT unrestricted THEN
    EXECUTE 'CREATE POLICY search_words_uncover ON whiteboard TO CURRENT_USER USING (true) WITH CHECK (true)';
  END IF;
  UPDATE whiteboard
     SET search_words = whiteboard_words_of(scene),
         search_document = setweight(to_tsvector('simple', coalesce(title, '')), 'A')
                        || setweight(to_tsvector('simple', whiteboard_words_of(scene)), 'B')
   WHERE scene @? '$[*] ? (@.covered_by != "")';
  IF NOT unrestricted THEN
    EXECUTE 'DROP POLICY search_words_uncover ON whiteboard';
  END IF;
END $uncover$;
-- +goose StatementEnd
