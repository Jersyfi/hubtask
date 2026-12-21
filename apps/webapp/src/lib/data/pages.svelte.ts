// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A hub's pages: the paths the *Pages* screen reads, and the writes, so every write invalidates the
 * same set (UC-DOC-01 … UC-DOC-12). The reads are `resource()`s at the call sites.
 *
 * **A body write is not an edit of a form.** While writers edit together the live document is
 * the page; the editor saves its Markdown beside it without `If-Match`, the write landing on what
 * stands (`updatePage`), so two writers' saves never refuse each other. A title, an icon and the
 * marks are written with the page's version, as any record.
 */

import type {
  Page, PageChange, PageComment, PageCommentCreate, PageCreate, PageExport, PageHitList, PageLabels, PageSearch, PageArticle, PageLanguageVariant, PageMediaAttachment, PageMove, PagePublicLinkMinted, PageShare, PageSpaceDrafts, PublicLinksPolicy, CoverImagesPolicy, CoverImageSearch, CoverImageFetched, PageTrashed, PageVersionNamed, WorkItem,
} from '@hubtask/sync-engine';

import { engine, INTENT } from './engine.ts';
import { livePath, trashInvalidates, verifyInvalidates } from './pages.ts';

export * from './pages.ts';

export const pagesPath = (hubId: string) => `/hubs/${hubId}/pages`;
export const templatesPath = (hubId: string) => `/hubs/${hubId}/pages?templates=true`;
export const pagePath = (pageId: string) => `/pages/${pageId}`;
export const versionsPath = (pageId: string) => `/pages/${pageId}/versions`;
export const versionPath = (pageId: string, seq: number) => `/pages/${pageId}/versions/${seq}`;
export const pageCommentsPath = (pageId: string) => `/pages/${pageId}/comments`;
export const backlinksPath = (pageId: string) => `/pages/${pageId}/backlinks`;
export const accessPath = (pageId: string) => `/pages/${pageId}/access`;
export const languagesPath = (pageId: string) => `/pages/${pageId}/language-variants`;
export const labelsPath = (pageId: string) => `/pages/${pageId}/labels`;
export const spaceLabelsPath = (hubId: string) => `/hubs/${hubId}/page-labels`;
export const spaceDraftsPath = (hubId: string) => `/hubs/${hubId}/page-drafts`;
export const sharedPagesPath = '/pages:shared';
export const personalSpacePath = '/pages:personal';
export const publicLinksPolicyPath = '/pages:public-links';
/** The workspace's image library for covers (UC-DOC-16 check 5). */
export const coverImagesPolicyPath = '/pages:cover-images';

/** What a write to one page makes stale: the page, its space, and its history. */
const touched = (hubId: string, pageId: string) => [pagePath(pageId), `/hubs/${hubId}/pages`, versionsPath(pageId)];

/** What narrows a page search besides its words. */
export type SearchNarrowing = Pick<PageSearch, 'label' | 'author_id' | 'updated_from' | 'updated_to'>;

class Pages {
  create(hubId: string, body: PageCreate): Promise<Page> {
    return engine.mutate<Page>('POST', pagesPath(hubId), body, {
      idempotencyKey: INTENT,
      invalidates: [`/hubs/${hubId}/pages`],
    });
  }

  /** A title, an icon, a mark or the language, with the page's version. */
  change(page: Page, change: PageChange): Promise<Page> {
    return engine.mutate<Page>('PATCH', pagePath(page.id), change, {
      ifMatch: `"${page.version}"`,
      invalidates: touched(page.hub_id, page.id),
    });
  }

  /**
   * The editor's Markdown, saved beside the live document. It invalidates the history and the
   * space only: the page itself is not read again, or the screen would draw a body over the one
   * being typed.
   */
  saveBody(page: Page, body: string): Promise<Page> {
    // The first save into a space's draft is read again once, so the screen says a draft waits.
    const firstDraft = page.drafts && !page.draft && !page.unpublished;
    return engine.mutate<Page>('PATCH', pagePath(page.id), { body }, {
      invalidates: [versionsPath(page.id), backlinksPath(page.id), ...(firstDraft ? [pagePath(page.id), spaceDraftsPath(page.hub_id)] : [])],
    });
  }

  /** Publishes what waits on a page of a space with drafts (UC-DOC-15). */
  release(page: Page): Promise<Page> {
    return engine.mutate<Page>('POST', `${pagePath(page.id)}:publish`, undefined, {
      ifMatch: `"${page.version}"`,
      invalidates: [...touched(page.hub_id, page.id), spaceDraftsPath(page.hub_id)],
    });
  }

  /** Throws a page's draft away; the page stays as published. */
  discardDraft(page: Page): Promise<unknown> {
    return engine.mutate<unknown>('DELETE', `${pagePath(page.id)}/draft`, undefined, {
      invalidates: [pagePath(page.id), spaceDraftsPath(page.hub_id)],
    });
  }

  /** Switches a hub's space between the live document and drafts with publishing. */
  setDrafts(hubId: string, drafts: boolean): Promise<PageSpaceDrafts> {
    return engine.mutate<PageSpaceDrafts>('PUT', spaceDraftsPath(hubId), { drafts }, { invalidates: [spaceDraftsPath(hubId)] });
  }

  move(page: Page, to: PageMove): Promise<Page> {
    return engine.mutate<Page>('POST', `${pagePath(page.id)}:move`, to, {
      invalidates: touched(page.hub_id, page.id),
    });
  }

  /** A copy beside the page, titled as the page; the editor renames it (UC-DOC-01 check 8). */
  copy(page: Page): Promise<Page> {
    return engine.mutate<Page>('POST', `${pagePath(page.id)}:copy`, {}, {
      idempotencyKey: INTENT,
      invalidates: [`/hubs/${page.hub_id}/pages`],
    });
  }

  /**
   * To another hub, after its pre-check (UC-WRK-50 check 18): the note keeps its id, history and
   * references, the pages under it go with it; both hubs' lists are stale.
   */
  moveToHub(page: Page, targetHubId: string): Promise<Page> {
    return engine.mutate<Page>('POST', `${pagePath(page.id)}:move-to-hub`, { target_hub_id: targetHubId }, {
      idempotencyKey: INTENT,
      ifMatch: `"${page.version}"`,
      invalidates: [...touched(page.hub_id, page.id), `/hubs/${targetHubId}/pages`],
    });
  }

  /** An entry made from the note in a collection; the note stays and both point at each other (UC-DOC-19 check 6). */
  makeEntry(page: Page, collectionId: string): Promise<WorkItem> {
    return engine.mutate<WorkItem>('POST', `${pagePath(page.id)}:make-entry`, { collection_id: collectionId }, {
      idempotencyKey: INTENT,
      invalidates: [backlinksPath(page.id), '/items:query'],
    });
  }

  /** A note whose first line points at the entry, in the entry's hub; the entry is not changed (UC-DOC-19 check 6). */
  writeNoteAbout(itemId: string): Promise<Page> {
    return engine.mutate<Page>('POST', `/items/${itemId}:write-note`, {}, {
      idempotencyKey: INTENT,
      invalidates: [`/items/${itemId}/links`],
    });
  }

  /** Every label the page carries afterwards; the space's facet is stale with it. */
  setLabels(page: Page, labels: readonly string[]): Promise<PageLabels> {
    return engine.mutate<PageLabels>('POST', `${pagePath(page.id)}:label`, { labels: [...labels] }, {
      invalidates: [labelsPath(page.id), spaceLabelsPath(page.hub_id)],
    });
  }

  /**
   * `leaving` when the screen showing the page leaves it at once, `isPost` when the page holds a
   * post (see `trashInvalidates`).
   */
  trash(page: Page, { leaving = false, isPost = false }: { leaving?: boolean; isPost?: boolean } = {}): Promise<PageTrashed> {
    return engine.mutate<PageTrashed>('DELETE', pagePath(page.id), undefined, {
      invalidates: trashInvalidates(page, leaving, isPost),
    });
  }

  restore(hubId: string, pageId: string): Promise<Page> {
    return engine.mutate<Page>('POST', `${pagePath(pageId)}:restore`, {}, {
      invalidates: touched(hubId, pageId),
    });
  }

  /** Verifies the page until a moment ahead, or takes the verification away (UC-DOC-12). */
  verify(page: Page, until: string | undefined, ownerId?: string): Promise<Page> {
    return engine.mutate<Page>('POST', `${pagePath(page.id)}:verify`, {
      ...(until ? { verified_until: until } : {}),
      ...(ownerId ? { owner_id: ownerId } : {}),
    }, { invalidates: verifyInvalidates(page) });
  }

  nameVersion(page: Page, seq: number, name: string): Promise<PageVersionNamed> {
    return engine.mutate<PageVersionNamed>('PATCH', versionPath(page.id, seq), { name }, {
      invalidates: [versionsPath(page.id)],
    });
  }

  restoreVersion(page: Page, seq: number): Promise<Page> {
    return engine.mutate<Page>('POST', `${versionPath(page.id, seq)}:restore`, {}, {
      invalidates: touched(page.hub_id, page.id),
    });
  }

  addComment(pageId: string, body: PageCommentCreate): Promise<PageComment> {
    return engine.mutate<PageComment>('POST', pageCommentsPath(pageId), body, {
      idempotencyKey: INTENT,
      invalidates: [pageCommentsPath(pageId)],
    });
  }

  changeComment(comment: PageComment, change: { body?: string; resolved?: boolean }): Promise<PageComment> {
    return engine.mutate<PageComment>('PATCH', `/page-comments/${comment.id}`, change, {
      ifMatch: `"${comment.version}"`,
      invalidates: [pageCommentsPath(comment.page_id)],
    });
  }

  deleteComment(comment: PageComment): Promise<unknown> {
    return engine.mutate<unknown>('DELETE', `/page-comments/${comment.id}`, undefined, {
      invalidates: [pageCommentsPath(comment.page_id)],
    });
  }

  /** The page, or it and every page under it, as files of one format. A read: it invalidates nothing. */
  export(pageId: string, subtree: boolean, format: PageExport['format']): Promise<PageExport> {
    return engine.mutate<PageExport>('POST', `${pagePath(pageId)}:export`, { subtree, format }, { invalidates: [] });
  }

  /** The pages that match, over every space the reader may read or one hub's. A read. */
  /** Words, narrowed by a label, the first author and a window of the last change (UC-DOC-01 check 9). */
  async search(text: string, hubId?: string, limit = 20, narrow: SearchNarrowing = {}): Promise<PageHitList['data']> {
    const body: PageSearch = { text, limit, ...(hubId ? { hub_id: hubId } : {}), ...narrow };
    const state = await engine.refresh<PageHitList>({ path: '/pages:search', body });
    if (state.status === 'failed') throw state.error;
    return state.status === 'ready' ? state.data.data : [];
  }

  /**
   * Restricts who of the hub's readers may read the page to the people named - the reader among
   * them - or, without anybody, lifts the page's own restriction (UC-DOC-07).
   */
  restrict(page: Page, accountIds: readonly string[] | undefined): Promise<Page> {
    return engine.mutate<Page>('POST', `${pagePath(page.id)}:restrict`, accountIds ? { account_ids: [...accountIds] } : { lift: true }, {
      invalidates: [...touched(page.hub_id, page.id), accessPath(page.id)],
    });
  }

  /** Shares the page read-only with one person beside its hub (UC-DOC-08). */
  share(pageId: string, accountId: string): Promise<PageShare> {
    return engine.mutate<PageShare>('POST', `${pagePath(pageId)}/shares`, { account_id: accountId }, {
      idempotencyKey: INTENT,
      invalidates: [accessPath(pageId)],
    });
  }

  unshare(pageId: string, accountId: string): Promise<unknown> {
    return engine.mutate<unknown>('DELETE', `${pagePath(pageId)}/shares/${accountId}`, undefined, {
      invalidates: [accessPath(pageId), sharedPagesPath],
    });
  }

  /**
   * Makes the page's public link, replacing the one it had, and answers its token - once
   * (UC-DOC-08). Only where the workspace allows public links.
   */
  link(pageId: string): Promise<PagePublicLinkMinted> {
    return engine.mutate<PagePublicLinkMinted>('POST', `${pagePath(pageId)}/public-link`, undefined, {
      invalidates: [accessPath(pageId)],
    });
  }

  unlink(pageId: string): Promise<unknown> {
    return engine.mutate<unknown>('DELETE', `${pagePath(pageId)}/public-link`, undefined, { invalidates: [accessPath(pageId)] });
  }

  /** Publishes the page to a service's portal, where its requesters read it (UC-DOC-13). */
  publish(pageId: string, collectionId: string, withSubpages = false): Promise<PageArticle> {
    return engine.mutate<PageArticle>('POST', `${pagePath(pageId)}/articles`, { collection_id: collectionId, with_subpages: withSubpages }, {
      invalidates: [accessPath(pageId)],
    });
  }

  unpublish(pageId: string, collectionId: string): Promise<unknown> {
    return engine.mutate<unknown>('DELETE', `${pagePath(pageId)}/articles/${collectionId}`, undefined, { invalidates: [accessPath(pageId)] });
  }

  /**
   * Makes the page the variant of another of its space in one language: a portal answers it in
   * the source's place to a requester of that language (UC-DOC-13 check 4).
   */
  linkLanguage(pageId: string, sourceId: string, language: string): Promise<PageLanguageVariant> {
    return engine.mutate<PageLanguageVariant>('PUT', `${pagePath(pageId)}/language-source`, { source_page_id: sourceId, language }, {
      invalidates: [languagesPath(pageId), languagesPath(sourceId)],
    });
  }

  unlinkLanguage(pageId: string, sourceId: string): Promise<unknown> {
    return engine.mutate<unknown>('DELETE', `${pagePath(pageId)}/language-source`, undefined, {
      invalidates: [languagesPath(pageId), languagesPath(sourceId)],
    });
  }

  /** Allows or forbids public links in the workspace, inside what the plan leaves. */
  setCoverImages(library: CoverImagesPolicy['library']): Promise<CoverImagesPolicy> {
    return engine.mutate<CoverImagesPolicy>('PUT', coverImagesPolicyPath, { library }, { invalidates: [coverImagesPolicyPath] });
  }

  /** Whether the workspace offers an image library and, with a query, its pictures; the server asks it. */
  async searchCoverImages(pageId: string, query: string): Promise<CoverImageSearch> {
    const q = query.trim();
    const state = await engine.refresh<CoverImageSearch>({ path: `/pages/${pageId}/cover-images${q ? `?query=${encodeURIComponent(q)}` : ''}` });
    if (state.status === 'failed') throw state.error;
    return state.status === 'ready' ? state.data : { offered: false, pictures: [] };
  }

  /** A library's picture as a file to upload, with who made it for the cover's credit. */
  async fetchCoverImage(pageId: string, pictureId: string): Promise<{ file: File; credit: string }> {
    const got = await engine.mutate<CoverImageFetched>('POST', `/pages/${pageId}/cover-images/${encodeURIComponent(pictureId)}:fetch`, undefined);
    const bytes = Uint8Array.from(atob(got.content_base64), (c) => c.charCodeAt(0));
    const ending = got.content_type.split('/')[1] ?? 'jpg';
    return { file: new File([bytes], `cover-${pictureId}.${ending}`, { type: got.content_type }), credit: got.credit };
  }

  setPublicLinks(allowed: boolean): Promise<PublicLinksPolicy> {
    return engine.mutate<PublicLinksPolicy>('PUT', publicLinksPolicyPath, { allowed }, { invalidates: [publicLinksPolicyPath] });
  }

  /** Today's note in the reader's personal space, made with the space on first use (UC-DOC-07). */
  today(): Promise<Page> {
    return engine.mutate<Page>('POST', '/pages:today', {}, { invalidates: [personalSpacePath] });
  }

  /**
   * An upload made one of the page's pictures and files, so its readers read it (UC-DOC-14); the
   * answer names the file the page then holds, its own copy of an office file the person may only
   * read (`placed_media_id`).
   */
  attachMedia(pageId: string, mediaId: string): Promise<PageMediaAttachment> {
    return engine.mutate('POST', `${pagePath(pageId)}/media`, { media_id: mediaId }, { invalidates: [] });
  }

  /** The page's live document socket; the editor asks for a new one on every reconnect. */
  liveSocket(pageId: string): WebSocket {
    return engine.liveSocket<WebSocket>(livePath(pageId));
  }
}

export const pages = new Pages();
