-- The Knowledge context's pages (migration 0238, M3). The tenant is the transaction's in every
-- statement (ADR-0010).

-- name: InsertPage :exec
INSERT INTO page (
  id, tenant_id, hub_id, parent_id, title, body, icon, order_key, template, content_language,
  created_by, created_at, updated_by, updated_at, version, daily_for
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.arg('hub_id'), sqlc.narg('parent_id'), sqlc.arg('title'),
  sqlc.arg('body'), sqlc.arg('icon'), sqlc.arg('order_key'), sqlc.arg('template'),
  sqlc.narg('content_language'), sqlc.arg('created_by'), sqlc.arg('at'), sqlc.arg('created_by'),
  sqlc.arg('at'), 1, sqlc.narg('daily_for')
);

-- name: FindPage :one
SELECT id, hub_id, parent_id, title, body, icon, order_key, template, content_language,
       owner_id, verified_until, verified_at, verified_by, archived_at, deleted_at,
       created_by, created_at, updated_by, updated_at, version, restricted, daily_for, cover
FROM page
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id');

-- name: FindPageForUpdate :one
SELECT id, hub_id, parent_id, title, body, icon, order_key, template, content_language,
       owner_id, verified_until, verified_at, verified_by, archived_at, deleted_at,
       created_by, created_at, updated_by, updated_at, version, restricted, daily_for, cover
FROM page
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')
FOR UPDATE;

-- name: UpdatePage :execrows
-- Optimistic: zero rows is a page changed meanwhile.
UPDATE page SET
  parent_id = sqlc.narg('parent_id'), title = sqlc.arg('title'), body = sqlc.arg('body'),
  icon = sqlc.arg('icon'), order_key = sqlc.arg('order_key'), template = sqlc.arg('template'),
  content_language = sqlc.narg('content_language'), owner_id = sqlc.narg('owner_id'),
  verified_until = sqlc.narg('verified_until'), verified_at = sqlc.narg('verified_at'),
  verified_by = sqlc.narg('verified_by'), archived_at = sqlc.narg('archived_at'),
  deleted_at = sqlc.narg('deleted_at'), updated_by = sqlc.arg('updated_by'),
  updated_at = sqlc.arg('updated_at'), version = version + 1, cover = sqlc.narg('cover'),
  -- Who trashed it is TrashPageSubtree's to write; a page no longer trashed names nobody.
  deleted_by_type = CASE WHEN sqlc.narg('deleted_at')::timestamptz IS NULL THEN NULL ELSE deleted_by_type END,
  deleted_by_id = CASE WHEN sqlc.narg('deleted_at')::timestamptz IS NULL THEN NULL ELSE deleted_by_id END
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id') AND version = sqlc.arg('expected_version');

-- name: ListHubPages :many
-- A space's tree without the bodies, at most a bound past the space's limit; a body's head is
-- read for the row's excerpt alone.
SELECT id, hub_id, parent_id, title, icon, order_key, template, content_language,
       owner_id, verified_until, verified_at, verified_by, archived_at, deleted_at,
       created_by, created_at, updated_by, updated_at, version, restricted, daily_for,
       left(body, 1000)::text AS body_head
FROM page
WHERE page.tenant_id = current_tenant_id() AND page.hub_id = sqlc.arg('hub_id')
  AND deleted_at IS NULL
  AND (sqlc.arg('include_archived')::boolean OR archived_at IS NULL)
  AND (NOT sqlc.arg('templates_only')::boolean OR template)
  -- Without the Wiki, a hub's notes alone: no template, no language variant.
  AND (NOT sqlc.arg('flat')::boolean OR (NOT template AND language_source_id IS NULL))
  -- A post's page stands among the hub's posts, not in its tree.
  AND NOT EXISTS (SELECT 1 FROM post po WHERE po.tenant_id = page.tenant_id AND po.page_id = page.id)
ORDER BY parent_id NULLS FIRST, order_key, id
LIMIT sqlc.arg('batch');

-- name: ListTrashedHubPages :many
SELECT id, hub_id, parent_id, title, icon, order_key, template, content_language,
       owner_id, verified_until, verified_at, verified_by, archived_at, deleted_at,
       created_by, created_at, updated_by, updated_at, version, restricted, daily_for,
       left(body, 1000)::text AS body_head
FROM page
WHERE tenant_id = current_tenant_id() AND hub_id = sqlc.arg('hub_id') AND deleted_at IS NOT NULL
ORDER BY deleted_at DESC, id
LIMIT sqlc.arg('batch');

-- name: PageAncestors :many
-- The page's ancestors, nearest first, bounded by the tree's depth.
WITH RECURSIVE up (id, parent_id, title, depth) AS (
  SELECT p.id, p.parent_id, p.title, 0 FROM page p
   WHERE p.tenant_id = current_tenant_id() AND p.id = sqlc.arg('id')
  UNION ALL
  SELECT p.id, p.parent_id, p.title, up.depth + 1 FROM page p
    JOIN up ON p.id = up.parent_id
   WHERE p.tenant_id = current_tenant_id() AND up.depth < 16
)
SELECT up.id, up.title FROM up WHERE up.depth > 0 ORDER BY up.depth;

-- name: PageSubtree :many
-- The page and every page under it, the page first, bodies included, bounded.
WITH RECURSIVE down (id, depth) AS (
  SELECT p.id, 0 FROM page p WHERE p.tenant_id = current_tenant_id() AND p.id = sqlc.arg('id')
  UNION ALL
  SELECT p.id, down.depth + 1 FROM page p
    JOIN down ON p.parent_id = down.id
   WHERE p.tenant_id = current_tenant_id() AND down.depth < 16
     AND (sqlc.arg('include_trashed')::boolean OR p.deleted_at IS NULL)
)
SELECT p.id, p.hub_id, p.parent_id, p.title, p.body, p.icon, p.order_key, p.template, p.content_language,
       p.owner_id, p.verified_until, p.verified_at, p.verified_by, p.archived_at, p.deleted_at,
       p.created_by, p.created_at, p.updated_by, p.updated_at, p.version, p.restricted, p.daily_for, p.cover
FROM page p JOIN down ON down.id = p.id
WHERE p.tenant_id = current_tenant_id()
ORDER BY down.depth, p.order_key, p.id
LIMIT sqlc.arg('batch');

-- name: LastSiblingOrderKey :one
SELECT coalesce(max(order_key), '')::text FROM page
WHERE tenant_id = current_tenant_id() AND hub_id = sqlc.arg('hub_id') AND deleted_at IS NULL
  AND parent_id IS NOT DISTINCT FROM sqlc.narg('parent_id');

-- name: CountHubPages :one
SELECT count(*) FROM page WHERE tenant_id = current_tenant_id() AND hub_id = sqlc.arg('hub_id');

-- name: TrashPageSubtree :execrows
-- Marks the page and the pages under it trashed at one moment, which is what a restore brings back.
WITH RECURSIVE down (id, depth) AS (
  SELECT p.id, 0 FROM page p WHERE p.tenant_id = current_tenant_id() AND p.id = sqlc.arg('id')
  UNION ALL
  SELECT p.id, down.depth + 1 FROM page p JOIN down ON p.parent_id = down.id
   WHERE p.tenant_id = current_tenant_id() AND p.deleted_at IS NULL AND down.depth < 16
)
UPDATE page AS t SET deleted_at = sqlc.arg('at'), updated_by = sqlc.arg('by'), updated_at = sqlc.arg('at'),
  deleted_by_type = NULLIF(sqlc.arg('by_type')::text, ''), deleted_by_id = sqlc.arg('by'), version = t.version + 1
WHERE t.tenant_id = current_tenant_id() AND t.id IN (SELECT id FROM down) AND t.deleted_at IS NULL;

-- name: MovePageSubtreeToHub :execrows
-- Writes the target hub on the page and every page under it, trashed ones included, so that none is
-- left in a space its parent has left; a daily note is one of its old space alone. A template's
-- page keeps its mark in the hub it now stands in (configuration.md §6).
WITH RECURSIVE down (id, depth) AS (
  SELECT p.id, 0 FROM page p WHERE p.tenant_id = current_tenant_id() AND p.id = sqlc.arg('id')
  UNION ALL
  SELECT p.id, down.depth + 1 FROM page p JOIN down ON p.parent_id = down.id
   WHERE p.tenant_id = current_tenant_id() AND down.depth < 16
), marks AS (
  UPDATE template_page AS m SET hub_id = sqlc.arg('hub_id')
  WHERE m.tenant_id = current_tenant_id() AND m.page_id IN (SELECT id FROM down)
)
UPDATE page AS t SET hub_id = sqlc.arg('hub_id'), daily_for = NULL, updated_by = sqlc.arg('by'),
  updated_at = sqlc.arg('at'), version = t.version + 1
WHERE t.tenant_id = current_tenant_id() AND t.id IN (SELECT id FROM down);

-- name: RestorePageSubtree :execrows
-- Brings back the page and the pages trashed with it - at the same moment - and not a page under
-- it that was trashed on its own before.
WITH RECURSIVE down (id, depth) AS (
  SELECT p.id, 0 FROM page p WHERE p.tenant_id = current_tenant_id() AND p.id = sqlc.arg('id')
  UNION ALL
  SELECT p.id, down.depth + 1 FROM page p JOIN down ON p.parent_id = down.id
   WHERE p.tenant_id = current_tenant_id() AND p.deleted_at = sqlc.arg('trashed_at')::timestamptz AND down.depth < 16
)
UPDATE page AS t SET deleted_at = NULL, updated_by = sqlc.arg('by'), updated_at = sqlc.arg('at'),
  deleted_by_type = NULL, deleted_by_id = NULL, version = t.version + 1
WHERE t.tenant_id = current_tenant_id() AND t.id IN (SELECT id FROM down)
  AND t.deleted_at = sqlc.arg('trashed_at')::timestamptz;

-- name: SearchPages :many
-- The pages a text finds in the spaces named, ranked, narrowed to a label, the person who wrote a
-- page first and a window of its last change; without a text, the pages the label or the author
-- names, newest first, with no passage. Archived and trashed pages stay out. Among equally good
-- hits a page verified at the moment comes first: the order changes, not what is found (E-8).
-- page.verified and page.owner narrow as the keys of one kind do (SearchKinds.sql).
SELECT p.id, p.hub_id, p.parent_id, p.title, p.icon, p.updated_at, p.verified_until, p.created_at, p.created_by,
       (CASE WHEN sqlc.arg('text')::text = '' THEN 0
             ELSE ts_rank_cd(p.search_document, q.query) END)::float8 AS rank,
       (CASE WHEN sqlc.arg('text')::text = '' THEN ''
             ELSE ts_headline(hubtask_text_config(p.content_language), p.body, q.query,
                    'MaxFragments=1, MaxWords=24, MinWords=8, StartSel=«, StopSel=»') END)::text AS excerpt
FROM page p,
     LATERAL (SELECT websearch_to_tsquery(hubtask_text_config(p.content_language), sqlc.arg('text')::text)
                  || websearch_to_tsquery('simple', sqlc.arg('text')::text) AS query) q
WHERE p.tenant_id = current_tenant_id() AND p.hub_id = ANY(sqlc.arg('hub_ids')::uuid[])
  AND p.deleted_at IS NULL AND p.archived_at IS NULL
  -- A post is found as a post, where its audience and moment are judged, never as a page.
  AND NOT EXISTS (SELECT 1 FROM post po WHERE po.tenant_id = p.tenant_id AND po.page_id = p.id)
  AND (sqlc.arg('text')::text = '' OR p.search_document @@ q.query)
  AND (sqlc.narg('label')::text IS NULL OR EXISTS (
        SELECT 1 FROM page_label l
         WHERE l.tenant_id = p.tenant_id AND l.page_id = p.id AND l.label = sqlc.narg('label')::text))
  AND (sqlc.narg('author_id')::uuid IS NULL OR p.created_by = sqlc.narg('author_id')::uuid)
  AND (sqlc.narg('updated_from')::timestamptz IS NULL OR p.updated_at >= sqlc.narg('updated_from')::timestamptz)
  AND (sqlc.narg('updated_to')::timestamptz IS NULL OR p.updated_at < sqlc.narg('updated_to')::timestamptz)
  AND (sqlc.narg('verified')::boolean IS NULL
       OR (p.verified_until IS NOT NULL AND p.verified_until > sqlc.arg('at')::timestamptz) = sqlc.narg('verified')::boolean)
  AND (sqlc.narg('owner_negated')::boolean IS NULL
       OR (coalesce(p.owner_id = ANY(sqlc.arg('owner_values')::uuid[]), false)
           OR (sqlc.arg('owner_none')::boolean AND p.owner_id IS NULL))
          <> sqlc.narg('owner_negated')::boolean)
ORDER BY rank DESC, (p.verified_until IS NOT NULL AND p.verified_until > sqlc.arg('at')::timestamptz) DESC,
         p.updated_at DESC, p.id
LIMIT sqlc.arg('batch');

-- name: PageLabels :many
-- The labels of the pages among the identifiers, alphabetical within each page.
SELECT page_id, label FROM page_label
WHERE tenant_id = current_tenant_id() AND page_id = ANY(sqlc.arg('page_ids')::uuid[])
ORDER BY page_id, label;

-- name: ClearPageLabels :execrows
DELETE FROM page_label WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id');

-- name: AddPageLabels :execrows
INSERT INTO page_label (tenant_id, page_id, label)
SELECT current_tenant_id(), sqlc.arg('page_id')::uuid, l
FROM unnest(sqlc.arg('labels')::text[]) AS l
ON CONFLICT (tenant_id, page_id, label) DO NOTHING;

-- name: SpaceLabels :many
-- Each live page's labels in a space, for its facet; which of the pages the reader may read is the
-- use case's question (rule 2), so the rows name their page.
SELECT l.page_id, l.label
FROM page_label l JOIN page p ON p.tenant_id = l.tenant_id AND p.id = l.page_id
WHERE l.tenant_id = current_tenant_id() AND p.hub_id = sqlc.arg('hub_id')
  AND p.deleted_at IS NULL AND p.archived_at IS NULL
ORDER BY l.page_id, l.label
LIMIT sqlc.arg('batch');

-- name: PageSummaries :many
-- The pages among the identifiers that are not trashed, for a reference's resolution.
SELECT id, hub_id, title, icon, archived_at, verified_until, restricted
FROM page
WHERE tenant_id = current_tenant_id() AND id = ANY(sqlc.arg('ids')::uuid[]) AND deleted_at IS NULL;

-- name: PageBacklinks :many
-- The texts that point at an object: pages through page_reference, entries and their comments
-- through entry_reference. A trashed page or entry points nowhere.
SELECT 'PAGE'::text AS source_kind, r.page_id AS source_id, p.hub_id AS hub_id,
       '00000000-0000-0000-0000-000000000000'::uuid AS entry_id, r.strength
FROM page_reference r JOIN page p ON p.tenant_id = r.tenant_id AND p.id = r.page_id
WHERE r.tenant_id = current_tenant_id() AND r.target_kind = sqlc.arg('target_kind')
  AND r.target_id = sqlc.arg('target_id') AND p.deleted_at IS NULL
UNION ALL
SELECT r.source_kind, r.source_id, '00000000-0000-0000-0000-000000000000'::uuid AS hub_id,
       r.entry_id, r.strength
FROM entry_reference r JOIN work_item w ON w.tenant_id = r.tenant_id AND w.id = r.entry_id
WHERE r.tenant_id = current_tenant_id() AND r.target_kind = sqlc.arg('target_kind')
  AND r.target_id = sqlc.arg('target_id') AND w.deleted_at IS NULL
LIMIT sqlc.arg('batch');

-- name: LastPageVersion :one
SELECT seq, title, body, author_id, name, restored, created_at FROM page_version
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id')
ORDER BY seq DESC LIMIT 1;

-- name: InsertPageVersion :exec
INSERT INTO page_version (tenant_id, page_id, seq, title, body, author_id, name, restored, created_at)
VALUES (current_tenant_id(), sqlc.arg('page_id'), sqlc.arg('seq'), sqlc.arg('title'), sqlc.arg('body'),
  sqlc.narg('author_id'), sqlc.arg('name'), sqlc.arg('restored'), sqlc.arg('at'));

-- name: FoldPageVersion :exec
UPDATE page_version SET title = sqlc.arg('title'), body = sqlc.arg('body'), created_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id') AND seq = sqlc.arg('seq');

-- name: NamePageVersion :execrows
UPDATE page_version SET name = sqlc.arg('name')
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id') AND seq = sqlc.arg('seq');

-- name: ListPageVersions :many
-- A page's history newest first, without the bodies.
SELECT seq, title, author_id, name, restored, created_at, octet_length(body)::int AS size FROM page_version
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id')
  AND (sqlc.arg('before')::int = 0 OR seq < sqlc.arg('before')::int)
ORDER BY seq DESC LIMIT sqlc.arg('batch');

-- name: FindPageVersion :one
SELECT seq, title, body, author_id, name, restored, created_at FROM page_version
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id') AND seq = sqlc.arg('seq');

-- name: InsertPageComment :exec
INSERT INTO page_comment (id, tenant_id, page_id, parent_id, author_id, body, anchor, quote, created_at, version)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('page_id'), sqlc.narg('parent_id'), sqlc.arg('author_id'),
  sqlc.arg('body'), sqlc.arg('anchor'), sqlc.arg('quote'), sqlc.arg('at'), 1);

-- name: FindPageComment :one
SELECT id, page_id, parent_id, author_id, body, anchor, quote, resolved_at, resolved_by,
       created_at, edited_at, deleted_at, version
FROM page_comment
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id');

-- name: ListPageComments :many
SELECT id, page_id, parent_id, author_id, body, anchor, quote, resolved_at, resolved_by,
       created_at, edited_at, deleted_at, version
FROM page_comment
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id')
ORDER BY created_at, id
LIMIT sqlc.arg('batch');

-- name: UpdatePageComment :execrows
UPDATE page_comment SET body = sqlc.arg('body'), resolved_at = sqlc.narg('resolved_at'),
  resolved_by = sqlc.narg('resolved_by'), edited_at = sqlc.narg('edited_at'),
  deleted_at = sqlc.narg('deleted_at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id') AND version = sqlc.arg('expected_version');

-- name: PageChainRestrictions :many
-- For each page among the identifiers, every restricted page on its way up (itself included) with
-- the people it names; a restricted page naming nobody answers one row without an account.
WITH RECURSIVE up (page_id, above_id, parent_id, restricted, depth) AS (
  SELECT p.id, p.id, p.parent_id, p.restricted, 0 FROM page p
   WHERE p.tenant_id = current_tenant_id() AND p.id = ANY(sqlc.arg('ids')::uuid[])
  UNION ALL
  SELECT up.page_id, p.id, p.parent_id, p.restricted, up.depth + 1 FROM page p
    JOIN up ON p.id = up.parent_id
   WHERE p.tenant_id = current_tenant_id() AND up.depth < 16
)
SELECT up.page_id, up.above_id, r.account_id
FROM up
LEFT JOIN page_restriction r
  ON r.tenant_id = current_tenant_id() AND r.page_id = up.above_id
WHERE up.restricted
ORDER BY up.page_id, up.above_id, r.account_id;

-- name: PageRestrictedTo :many
-- The people one page's own restriction names.
SELECT account_id FROM page_restriction
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id')
ORDER BY granted_at, account_id;

-- name: DropPageRestriction :exec
DELETE FROM page_restriction WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id');

-- name: InsertPageRestriction :exec
INSERT INTO page_restriction (tenant_id, page_id, account_id, granted_by, granted_at)
SELECT current_tenant_id(), sqlc.arg('page_id'), a, sqlc.arg('granted_by'), sqlc.arg('at')
FROM unnest(sqlc.arg('account_ids')::uuid[]) AS a
ON CONFLICT (tenant_id, page_id, account_id) DO NOTHING;

-- name: SetPageRestricted :execrows
-- The flag alone; the page's version moves, so that an editor holding it reads it again.
UPDATE page SET restricted = sqlc.arg('restricted'), updated_by = sqlc.arg('updated_by'),
  updated_at = sqlc.arg('updated_at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id') AND version = sqlc.arg('expected_version');

-- name: InsertPageShare :execrows
INSERT INTO page_share (tenant_id, page_id, account_id, granted_by, granted_at)
VALUES (current_tenant_id(), sqlc.arg('page_id'), sqlc.arg('account_id'), sqlc.arg('granted_by'), sqlc.arg('at'))
ON CONFLICT (tenant_id, page_id, account_id) DO NOTHING;

-- name: DeletePageShare :execrows
DELETE FROM page_share
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id') AND account_id = sqlc.arg('account_id');

-- name: PageShares :many
SELECT page_id, account_id, granted_by, granted_at FROM page_share
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id')
ORDER BY granted_at, account_id
LIMIT sqlc.arg('batch');

-- name: IsPageSharedWith :one
SELECT EXISTS (
  SELECT 1 FROM page_share
  WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id') AND account_id = sqlc.arg('account_id')
) AS shared;

-- name: PagesSharedWith :many
-- The living pages shared with a person, newest share first.
SELECT p.id, p.hub_id, p.title, p.icon, p.archived_at, p.verified_until, p.restricted
FROM page_share s JOIN page p ON p.tenant_id = s.tenant_id AND p.id = s.page_id
WHERE s.tenant_id = current_tenant_id() AND s.account_id = sqlc.arg('account_id') AND p.deleted_at IS NULL
ORDER BY s.granted_at DESC, p.id
LIMIT sqlc.arg('batch');

-- name: FindPersonalSpace :one
SELECT ps.hub_id FROM personal_space ps
JOIN container c ON c.tenant_id = ps.tenant_id AND c.id = ps.hub_id
WHERE ps.tenant_id = current_tenant_id() AND ps.account_id = sqlc.arg('account_id') AND c.deleted_at IS NULL;

-- name: ClaimPersonalSpace :one
-- The first claim wins; a later one answers the hub already named, or the one it claims when the
-- named hub has gone.
INSERT INTO personal_space (tenant_id, account_id, hub_id, created_at)
VALUES (current_tenant_id(), sqlc.arg('account_id'), sqlc.arg('hub_id'), sqlc.arg('at'))
ON CONFLICT (tenant_id, account_id) DO UPDATE SET hub_id = EXCLUDED.hub_id, created_at = EXCLUDED.created_at
  WHERE NOT EXISTS (
    SELECT 1 FROM container c
    WHERE c.tenant_id = personal_space.tenant_id AND c.id = personal_space.hub_id AND c.deleted_at IS NULL
  )
RETURNING hub_id;

-- name: FindDailyNote :one
SELECT id FROM page
WHERE tenant_id = current_tenant_id() AND hub_id = sqlc.arg('hub_id') AND daily_for = sqlc.arg('day')
  AND deleted_at IS NULL;

-- name: PutPagePublicLink :exec
-- One link per page: a new token replaces the old, which stops answering.
INSERT INTO page_public_link (tenant_id, page_id, token_hash, created_by, created_at)
VALUES (current_tenant_id(), sqlc.arg('page_id'), sqlc.arg('token_hash'), sqlc.arg('created_by'), sqlc.arg('at'))
ON CONFLICT (tenant_id, page_id) DO UPDATE SET
  token_hash = EXCLUDED.token_hash, created_by = EXCLUDED.created_by, created_at = EXCLUDED.created_at;

-- name: FindPagePublicLink :one
SELECT page_id, created_by, created_at FROM page_public_link
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id');

-- name: FindPagePublicLinkByHash :one
-- The unauthenticated route's lookup: bounded to the token's tenant by row level security.
SELECT page_id, created_by, created_at FROM page_public_link
WHERE token_hash = sqlc.arg('token_hash');

-- name: DeletePagePublicLink :execrows
DELETE FROM page_public_link WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id');

-- name: PublishPageArticle :execrows
-- Publishing again the same way changes nothing; the other way changes only whether it is a space.
INSERT INTO page_article (tenant_id, page_id, collection_id, published_by, published_at, with_subpages)
VALUES (current_tenant_id(), sqlc.arg('page_id'), sqlc.arg('collection_id'), sqlc.arg('published_by'), sqlc.arg('at'),
        sqlc.arg('with_subpages'))
ON CONFLICT (tenant_id, page_id, collection_id) DO UPDATE SET with_subpages = EXCLUDED.with_subpages
WHERE page_article.with_subpages IS DISTINCT FROM EXCLUDED.with_subpages;

-- name: UnpublishPageArticle :execrows
DELETE FROM page_article
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id') AND collection_id = sqlc.arg('collection_id');

-- name: PageArticles :many
-- Where a page is published, with what its readers made of it.
SELECT a.collection_id, a.published_by, a.published_at, a.views, a.with_subpages,
       count(r.account_id) FILTER (WHERE r.helpful)::bigint AS helpful,
       count(r.account_id) FILTER (WHERE NOT r.helpful)::bigint AS unhelpful
FROM page_article a
LEFT JOIN page_article_rating r
  ON r.tenant_id = a.tenant_id AND r.page_id = a.page_id AND r.collection_id = a.collection_id
WHERE a.tenant_id = current_tenant_id() AND a.page_id = sqlc.arg('page_id')
GROUP BY a.collection_id, a.published_by, a.published_at, a.views, a.with_subpages
ORDER BY a.published_at, a.collection_id;

-- name: PageArticleSource :many
-- The publication a page is read through in a service: the page itself where it is published,
-- else the nearest page above it shared as a space; none for neither. Its openings and ratings
-- are the publication's.
WITH RECURSIVE up (id, parent_id, depth) AS (
  SELECT p.id, p.parent_id, 0 FROM page p
  WHERE p.tenant_id = current_tenant_id() AND p.id = sqlc.arg('page_id')
  UNION ALL
  SELECT p.id, p.parent_id, up.depth + 1 FROM page p
  JOIN up ON p.tenant_id = current_tenant_id() AND p.id = up.parent_id
  WHERE up.depth < 16
)
SELECT a.page_id FROM up
JOIN page_article a ON a.tenant_id = current_tenant_id() AND a.page_id = up.id
  AND a.collection_id = sqlc.arg('collection_id')
WHERE up.depth = 0 OR a.with_subpages
ORDER BY up.depth
LIMIT 1;

-- name: PortalKnowledge :many
-- What a service's portal shares: each publication, and under a space every live page a
-- requester reads, parents before children in their order. A page behind a restriction or
-- archived is left out with everything under it; language variants are read in their source's
-- place, never listed. At most 500 pages under one space.
WITH RECURSIVE reach (root_id, page_id, parent_id, depth, path) AS (
  SELECT a.page_id, a.page_id, NULL::uuid, 0, ARRAY[]::text[]
  FROM page_article a
  JOIN page s ON s.tenant_id = a.tenant_id AND s.id = a.page_id
  WHERE a.tenant_id = current_tenant_id() AND a.collection_id = sqlc.arg('collection_id')
    AND s.deleted_at IS NULL AND s.archived_at IS NULL AND NOT page_behind_restriction(s.id)
  UNION ALL
  SELECT r.root_id, c.id, c.parent_id, r.depth + 1, r.path || (c.order_key || c.id::text)
  FROM reach r
  JOIN page_article a ON a.tenant_id = current_tenant_id() AND a.page_id = r.root_id
    AND a.collection_id = sqlc.arg('collection_id') AND a.with_subpages
  JOIN page c ON c.tenant_id = current_tenant_id() AND c.parent_id = r.page_id
    AND c.deleted_at IS NULL AND c.archived_at IS NULL AND NOT c.restricted
    AND c.language_source_id IS NULL AND NOT c.template
  WHERE r.depth < 16
), ranked AS (
  SELECT r.*, row_number() OVER (PARTITION BY r.root_id ORDER BY r.path) AS place
  FROM reach r
)
SELECT r.root_id, r.page_id, r.parent_id, p.title, p.icon, a.with_subpages, r.depth
FROM ranked r
JOIN page p ON p.tenant_id = current_tenant_id() AND p.id = r.page_id
JOIN page_article a ON a.tenant_id = current_tenant_id() AND a.page_id = r.root_id
  AND a.collection_id = sqlc.arg('collection_id')
WHERE r.place <= 501
ORDER BY a.published_at, r.root_id, r.path;

-- name: SearchPageArticles :many
-- The live articles of one service a text finds, ranked - the pages under a space among them;
-- with no text, the most read. A page behind a restriction is never an article a requester
-- reads. Each article is offered in the first of `languages` (lower case, preferred first) a
-- live, unrestricted variant of its page is written in, else as the page itself, and is found by
-- the words of the text it is offered in.
WITH RECURSIVE reach (page_id, views, spread, depth) AS (
  SELECT a.page_id, a.views, a.with_subpages, 0
  FROM page_article a
  WHERE a.tenant_id = current_tenant_id() AND a.collection_id = sqlc.arg('collection_id')
  UNION ALL
  -- Under a space (PO-4): live pages, stopping at one restricted or archived.
  SELECT c.id, 0::bigint, true, r.depth + 1
  FROM reach r
  JOIN page c ON c.tenant_id = current_tenant_id() AND c.parent_id = r.page_id
    AND c.deleted_at IS NULL AND c.archived_at IS NULL AND NOT c.restricted
    AND c.language_source_id IS NULL AND NOT c.template
  WHERE r.spread AND r.depth < 16
), articles AS (
  SELECT DISTINCT ON (r.page_id) r.page_id, r.views
  FROM reach r
  JOIN page s ON s.tenant_id = current_tenant_id() AND s.id = r.page_id
  WHERE s.deleted_at IS NULL AND s.archived_at IS NULL AND NOT page_behind_restriction(s.id)
  ORDER BY r.page_id, r.views DESC
), chosen AS (
  SELECT DISTINCT ON (r.page_id) r.page_id AS article_id, r.views, p.title, p.icon, p.updated_at,
         p.body, p.content_language, p.search_document,
         -- A tag left behind on the page itself, once a variant of a source since purged, is none.
         (CASE WHEN p.id <> r.page_id THEN p.language_variant END)::text AS language_variant
  FROM articles r
  JOIN page p ON p.tenant_id = current_tenant_id()
    AND (p.id = r.page_id
         OR (p.language_source_id = r.page_id AND p.deleted_at IS NULL AND p.archived_at IS NULL
             AND lower(p.language_variant) = ANY(sqlc.arg('languages')::text[])
             AND NOT page_behind_restriction(p.id)))
  ORDER BY r.page_id,
           coalesce(CASE WHEN p.id <> r.page_id
                         THEN array_position(sqlc.arg('languages')::text[], lower(p.language_variant)) END,
                    cardinality(sqlc.arg('languages')::text[]) + 1)
)
SELECT c.article_id AS id, c.title, c.icon, c.updated_at,
       coalesce(c.language_variant, c.content_language, '')::text AS content_language,
       CASE WHEN sqlc.arg('text')::text = '' THEN ''::text
            ELSE ts_headline(hubtask_text_config(c.content_language), c.body, q.query,
                   'MaxFragments=1, MaxWords=24, MinWords=8, StartSel=«, StopSel=»')::text END AS excerpt
FROM chosen c,
     LATERAL (SELECT websearch_to_tsquery(hubtask_text_config(c.content_language), sqlc.arg('text')::text)
                  || websearch_to_tsquery('simple', sqlc.arg('text')::text) AS query) q
WHERE sqlc.arg('text')::text = '' OR c.search_document @@ q.query
ORDER BY CASE WHEN sqlc.arg('text')::text = '' THEN 0 ELSE ts_rank_cd(c.search_document, q.query) END DESC,
         c.views DESC, c.updated_at DESC, c.article_id
LIMIT sqlc.arg('batch');

-- name: PageLanguageLink :one
-- The page a page is a language variant of, and under which tag; both null for none.
SELECT language_source_id, language_variant FROM page
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('page_id');

-- name: PageLanguageVariants :many
-- The pages that are language variants of a page, trashed ones left out.
SELECT id, language_variant::text AS language FROM page
WHERE tenant_id = current_tenant_id() AND language_source_id = sqlc.arg('source_id')
  AND deleted_at IS NULL AND language_variant IS NOT NULL
ORDER BY lower(language_variant), id;

-- name: CountPageLanguageLinksAcross :one
-- The language links, trashed pages included, between a page among the ids and one outside them:
-- a variant outside them of a page among them, or a page among them whose source is outside.
SELECT count(*)::int FROM page p
WHERE p.tenant_id = current_tenant_id() AND p.language_source_id IS NOT NULL
  AND (p.id = ANY(sqlc.arg('ids')::uuid[])) <> (p.language_source_id = ANY(sqlc.arg('ids')::uuid[]));

-- name: SetPageLanguageLink :execrows
-- Links a page to its source under a tag, or unlinks it with both null.
UPDATE page SET language_source_id = sqlc.narg('source_id'), language_variant = sqlc.narg('language')
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('page_id');

-- name: CountPageArticleView :execrows
UPDATE page_article SET views = views + 1
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id') AND collection_id = sqlc.arg('collection_id');

-- name: RatePageArticle :exec
INSERT INTO page_article_rating (tenant_id, page_id, collection_id, account_id, helpful, rated_at)
VALUES (current_tenant_id(), sqlc.arg('page_id'), sqlc.arg('collection_id'), sqlc.arg('account_id'), sqlc.arg('helpful'), sqlc.arg('at'))
ON CONFLICT (tenant_id, page_id, collection_id, account_id) DO UPDATE SET helpful = EXCLUDED.helpful, rated_at = EXCLUDED.rated_at;

-- name: AttachPageMedia :exec
-- A media object a page holds; holding it twice is once.
INSERT INTO page_media (tenant_id, page_id, media_id)
VALUES (current_tenant_id(), sqlc.arg('page_id'), sqlc.arg('media_id'))
ON CONFLICT DO NOTHING;

-- name: CountPageMedia :one
-- The pictures and files a page holds for its body: the file its image cover names is held too,
-- and never counts against the page's limit.
SELECT count(*)::int FROM page_media pm
WHERE pm.tenant_id = current_tenant_id() AND pm.page_id = sqlc.arg('page_id')
  AND NOT EXISTS (
    SELECT 1 FROM page p
    WHERE p.tenant_id = current_tenant_id() AND p.id = pm.page_id
      AND p.cover->>'source' = 'IMAGE' AND p.cover->>'key' = pm.media_id::text);

-- name: FindPageDraft :one
SELECT unpublished, title, body, updated_by, updated_at FROM page_draft
WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id');

-- name: PutPageDraft :exec
INSERT INTO page_draft (tenant_id, page_id, unpublished, title, body, updated_by, updated_at)
VALUES (current_tenant_id(), sqlc.arg('page_id'), sqlc.arg('unpublished'), sqlc.narg('title'), sqlc.narg('body'),
        sqlc.arg('updated_by'), sqlc.arg('updated_at'))
ON CONFLICT (tenant_id, page_id) DO UPDATE SET
  unpublished = EXCLUDED.unpublished, title = EXCLUDED.title, body = EXCLUDED.body,
  updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at;

-- name: DeletePageDraft :execrows
DELETE FROM page_draft WHERE tenant_id = current_tenant_id() AND page_id = sqlc.arg('page_id');

-- name: CountPendingPageDrafts :one
-- The drafts of published pages in a hub's space; a trashed page's draft waits for nobody.
SELECT count(*)::int FROM page_draft d
JOIN page p ON p.tenant_id = d.tenant_id AND p.id = d.page_id
WHERE d.tenant_id = current_tenant_id() AND NOT d.unpublished
  AND p.hub_id = sqlc.arg('hub_id') AND p.deleted_at IS NULL;

-- The pages whose verification still runs, after one id: the pass that re-arms their review
-- clocks after a restore. A date already past is left alone - a restore catches up no reminder
-- (backup-restore.md §8.4), and the page shows itself due for review.
-- name: ListPagesUnderReview :many
SELECT id, verified_until::timestamptz AS verified_until
FROM page
WHERE tenant_id = current_tenant_id() AND deleted_at IS NULL
  AND verified_until > sqlc.arg('now') AND id > sqlc.arg('after_id')::uuid
ORDER BY id LIMIT sqlc.arg('max_rows');

-- name: CountTranslationsReach :one
-- What leaving the Wiki's Translations out hides at the workspace, or at one hub: the language
-- variants outside the trash, at a hub those of its pages.
SELECT count(*)::int AS variants FROM page p
WHERE p.tenant_id = current_tenant_id() AND p.language_source_id IS NOT NULL AND p.deleted_at IS NULL
  AND (sqlc.narg('hub_id')::uuid IS NULL OR p.hub_id = sqlc.narg('hub_id')::uuid);

-- name: CountPageCommentsReach :one
-- What leaving the Wiki's Comments out hides at the workspace, or at one hub: the comments not
-- taken back on pages outside the trash, and the threads among them still open.
SELECT count(*)::int AS comments,
       count(*) FILTER (WHERE c.parent_id IS NULL AND c.resolved_at IS NULL)::int AS open
FROM page_comment c
JOIN page p ON p.tenant_id = c.tenant_id AND p.id = c.page_id AND p.deleted_at IS NULL
WHERE c.tenant_id = current_tenant_id() AND c.deleted_at IS NULL
  AND (sqlc.narg('hub_id')::uuid IS NULL OR p.hub_id = sqlc.narg('hub_id')::uuid);

-- name: CountDraftsReach :one
-- What leaving the Wiki's Drafts out hides at the workspace, or at one hub: the drafts waiting, a
-- page never published among them, on pages outside the trash.
SELECT count(*)::int AS drafts FROM page_draft d
JOIN page p ON p.tenant_id = d.tenant_id AND p.id = d.page_id AND p.deleted_at IS NULL
WHERE d.tenant_id = current_tenant_id()
  AND (sqlc.narg('hub_id')::uuid IS NULL OR p.hub_id = sqlc.narg('hub_id')::uuid);

-- name: CountVerificationReach :one
-- What leaving the Wiki's Verification out hides at the workspace, or at one hub: the pages
-- outside the trash with a verification.
SELECT count(*)::int AS verified FROM page p
WHERE p.tenant_id = current_tenant_id() AND p.verified_until IS NOT NULL AND p.deleted_at IS NULL
  AND (sqlc.narg('hub_id')::uuid IS NULL OR p.hub_id = sqlc.narg('hub_id')::uuid);

-- name: CountPublicLinksReach :one
-- What leaving the Wiki's Sharing outside out hides at the workspace, or at one hub: the public
-- links of pages outside the trash.
SELECT count(*)::int AS links FROM page_public_link l
JOIN page p ON p.tenant_id = l.tenant_id AND p.id = l.page_id AND p.deleted_at IS NULL
WHERE l.tenant_id = current_tenant_id()
  AND (sqlc.narg('hub_id')::uuid IS NULL OR p.hub_id = sqlc.narg('hub_id')::uuid);

-- name: CountHelpArticlesReach :one
-- What leaving the Wiki's Help articles out hides at the workspace, or at one hub: the articles
-- of pages outside the trash and their ratings, at a hub those published to its services.
SELECT count(*)::int AS articles,
       coalesce(sum((SELECT count(*) FROM page_article_rating r
                     WHERE r.tenant_id = a.tenant_id AND r.page_id = a.page_id
                       AND r.collection_id = a.collection_id)), 0)::int AS ratings
FROM page_article a
JOIN page p ON p.tenant_id = a.tenant_id AND p.id = a.page_id AND p.deleted_at IS NULL
WHERE a.tenant_id = current_tenant_id()
  AND (sqlc.narg('hub_id')::uuid IS NULL OR a.collection_id IN (
    SELECT c.id FROM container c
    WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid));

-- name: ListPagesToReviewByHub :many
-- The hub list's review count (Container.viewer.pages_to_review): in the hubs named, the pages the
-- owner owns whose verification ran out by `now`, as the hub's page list shows them to review -
-- neither trashed, archived, a template, a daily note nor a post's page. Named, not counted: a
-- restriction may shut the owner out, and the application decides that.
SELECT id, hub_id
FROM page
WHERE page.tenant_id = current_tenant_id() AND page.hub_id = ANY(sqlc.arg('hub_ids')::uuid[])
  AND owner_id = sqlc.arg('owner_id')::uuid
  AND verified_until <= sqlc.arg('now')::timestamptz
  AND deleted_at IS NULL AND archived_at IS NULL AND NOT template AND daily_for IS NULL
  AND NOT EXISTS (SELECT 1 FROM post po WHERE po.tenant_id = page.tenant_id AND po.page_id = page.id);
