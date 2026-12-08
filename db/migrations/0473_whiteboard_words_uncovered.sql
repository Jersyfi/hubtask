-- The words on a board that search reads (UC-CNV-01 check 25) leave out an object private mode
-- covers (`covered_by`, specification-client.md §10.2; a note, a shape or a text): a search's
-- passage would otherwise show another person's covered words to everyone who may read the hub.
-- One index cannot answer the maker differently from the others, so a covered object's words are
-- found by nobody until they are revealed, which saves the scene without `covered_by` and fills
-- the words again.
--
-- No board is written anew: no released version stores a covered object, so every board a
-- database holds when this runs has the words the new function gives. Safe for rolling updates
-- (rule 12): the function keeps its signature and the trigger calls it alike for every pod's
-- writes. During the rollout a pod of the version before knows no `covered_by` and drops it on a
-- save, so a note covered and saved through such a pod is uncovered and indexed; nothing is built
-- against that.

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
     WHERE e.v ->> 'kind' = 'TABLE' AND cl.w <> ''
  ) AS words
$$;
-- +goose StatementEnd
