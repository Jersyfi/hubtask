// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A hub's whiteboards: the paths the *Whiteboards* screen reads, and the writes, so every write
 * invalidates the same set (UC-CNV-01 … UC-CNV-03). The reads are subscriptions at the call sites.
 *
 * **A scene write is not an edit of a form.** While people draw together the live document is the
 * board; the canvas saves the scene beside it without `If-Match`, the write landing on what stands,
 * so two writers' saves never refuse each other. A title is written with the newest version known
 * of the board, its own saves' answers among them (`BoardVersions`).
 */

import type {
  Whiteboard, WhiteboardChange, WhiteboardConversion, WhiteboardConvertRequest, WhiteboardCreate, WhiteboardExport, WhiteboardRead, WhiteboardVersionList, WhiteboardVersionName, WhiteboardVersionRead,
  WhiteboardBacklinkList, WhiteboardComment, WhiteboardCommentCreate, WhiteboardMediaPlacement, WhiteboardMove,
} from '@hubtask/sync-engine';
import { SCENE_VERSION, type Element } from '@hubtask/whiteboard';

import { engine, INTENT } from './engine.ts';
import { etagFor } from './etag.ts';
import { BoardVersions, liveBoardPath, placeCarried, renameOnceMore, sceneChange } from './whiteboards.ts';

export * from './whiteboards.ts';

export const boardsPath = (hubId: string) => `/hubs/${hubId}/whiteboards`;
export const boardPath = (boardId: string) => `/whiteboards/${boardId}`;
export const boardCommentsPath = (boardId: string) => `/whiteboards/${boardId}/comments`;
/** Where a board just made opens: at once, its templates as a sheet (scene wnew). */
export const newBoardPath = (boardId: string) => `/whiteboards/${boardId}?new=1`;

/** The server's conversion stops at 25 s inside the request's 30 (`specification.md` §4.3). */
const CONVERT_TIMEOUT_MS = 32_000;

const touched = (hubId: string, boardId: string) => [boardPath(boardId), boardsPath(hubId)];

class Whiteboards {
  readonly #versions = new BoardVersions();

  /** Makes a board; every make names the version of the scene this client writes. */
  create(hubId: string, body: WhiteboardCreate): Promise<WhiteboardRead> {
    return engine.mutate<WhiteboardRead>('POST', boardsPath(hubId), { ...body, scene_version: SCENE_VERSION }, {
      idempotencyKey: INTENT,
      invalidates: [boardsPath(hubId)],
    });
  }

  rename(board: Whiteboard, title: string): Promise<WhiteboardRead> {
    const change: WhiteboardChange = { title };
    const send = (version: number) => engine.mutate<WhiteboardRead>('PATCH', boardPath(board.id), change, {
      ifMatch: `"${version}"`,
      invalidates: touched(board.hub_id, board.id),
    });
    const read = async () => {
      const state = await engine.refresh<WhiteboardRead>({ path: boardPath(board.id) });
      if (state.status !== 'ready') throw state.status === 'failed' ? state.error : new Error('board');
      return state.data;
    };
    return renameOnceMore(board.title, this.#versions.of(board), send, read).then((answered) => this.#saw(answered));
  }

  /**
   * The canvas's scene, saved beside the live document (`sceneChange`). It invalidates the hub's
   * list only: the board itself is not read again, or the screen would draw a scene over the one
   * being drawn.
   */
  saveScene(board: Whiteboard, elements: NonNullable<WhiteboardChange['elements']>, background?: WhiteboardChange['background'], colour?: WhiteboardChange['background_color']): Promise<WhiteboardRead> {
    return engine.mutate<WhiteboardRead>('PATCH', boardPath(board.id), sceneChange(elements, background, colour), {
      invalidates: [boardsPath(board.hub_id)],
    }).then((read) => this.#saw(read));
  }

  #saw(read: WhiteboardRead): WhiteboardRead {
    this.#versions.saw(read);
    return read;
  }

  /** Places the board in the content tree: under a page of its hub or at the top (UC-CNV-10 check 2). */
  move(board: Pick<Whiteboard, 'id' | 'hub_id'>, to: WhiteboardMove): Promise<Whiteboard> {
    return engine.mutate<Whiteboard>('POST', `${boardPath(board.id)}:move`, to, { invalidates: touched(board.hub_id, board.id) });
  }

  /** A new board drawn from it in its hub, its files with it; no versions or comments (a base function of every object). */
  copy(board: Pick<Whiteboard, 'id' | 'hub_id'>): Promise<WhiteboardRead> {
    return engine.mutate<WhiteboardRead>('POST', `${boardPath(board.id)}:copy`, {}, { idempotencyKey: INTENT, invalidates: [boardsPath(board.hub_id)] });
  }

  /** To another hub, after its pre-check (UC-WRK-50 check 18); both hubs' lists are stale. */
  moveToHub(board: Pick<Whiteboard, 'id' | 'hub_id' | 'version'>, targetHubId: string): Promise<Whiteboard> {
    return engine.mutate<Whiteboard>('POST', `${boardPath(board.id)}:move-to-hub`, { target_hub_id: targetHubId }, {
      idempotencyKey: INTENT,
      ifMatch: etagFor(board.version),
      invalidates: [...touched(board.hub_id, board.id), boardsPath(targetHubId)],
    });
  }

  /**
   * `leaving` when the screen showing the board leaves it at once: only the list is stale then, as
   * a page's trash (`trashInvalidates`) - the board's own reads would find it gone.
   */
  trash(board: Whiteboard, { leaving = false }: { leaving?: boolean } = {}): Promise<Whiteboard> {
    return engine.mutate<Whiteboard>('DELETE', boardPath(board.id), undefined, { invalidates: leaving ? [boardsPath(board.hub_id)] : touched(board.hub_id, board.id) });
  }

  restore(board: Pick<Whiteboard, 'id' | 'hub_id'>): Promise<Whiteboard> {
    return engine.mutate<Whiteboard>('POST', `${boardPath(board.id)}:restore`, undefined, { invalidates: touched(board.hub_id, board.id) });
  }

  /** The native document of the board, or of one frame of it. */
  exportNative(boardId: string, frame?: string): Promise<WhiteboardExport> {
    return engine.mutate<WhiteboardExport>('POST', `${boardPath(boardId)}:export`, frame ? { frame } : {}, { invalidates: [] });
  }

  /**
   * A file read as a board's objects with its report (UC-CNV-11): synchronous on the server within
   * its own 25 seconds, so the call waits a little longer than that. Nothing is put on a board.
   */
  convert(hubId: string, body: WhiteboardConvertRequest, signal?: AbortSignal): Promise<WhiteboardConversion> {
    return engine.mutate<WhiteboardConversion>('POST', `/hubs/${hubId}/whiteboards:convert`, body, {
      idempotencyKey: crypto.randomUUID(), timeoutMs: CONVERT_TIMEOUT_MS, invalidates: [], signal,
    });
  }

  /** The board's history, newest first (UC-CNV-06). */
  async versions(boardId: string): Promise<WhiteboardVersionList['data']> {
    const state = await engine.refresh<WhiteboardVersionList>({ path: `${boardPath(boardId)}/versions` });
    if (state.status === 'failed') throw state.error;
    return state.status === 'ready' ? state.data.data : [];
  }

  /** One version with its objects, to bring back. */
  async version(boardId: string, seq: number): Promise<WhiteboardVersionRead> {
    const state = await engine.refresh<WhiteboardVersionRead>({ path: `${boardPath(boardId)}/versions/${seq}` });
    if (state.status !== 'ready') throw state.status === 'failed' ? state.error : new Error('version');
    return state.data;
  }

  nameVersion(boardId: string, seq: number, name: string): Promise<{ seq: number; name: string | null }> {
    return engine.mutate('PATCH', `${boardPath(boardId)}/versions/${seq}`, { name }, { invalidates: [`${boardPath(boardId)}/versions`] });
  }

  /** Marks a version as kept right before `broughtBack` came back, and names it in the same request (UC-CNV-06 check 3). */
  markVersion(boardId: string, seq: number, broughtBack: number, name: string): Promise<{ seq: number; name: string | null }> {
    const change: WhiteboardVersionName = { name, before_restore_of: broughtBack };
    return engine.mutate('PATCH', `${boardPath(boardId)}/versions/${seq}`, change, { invalidates: [`${boardPath(boardId)}/versions`] });
  }

  /** An upload made one of the board's files, so its readers read it (UC-CNV-08). */
  placeMedia(boardId: string, mediaId: string): Promise<WhiteboardMediaPlacement> {
    return engine.mutate('POST', `${boardPath(boardId)}/media`, { media_id: mediaId }, { invalidates: [] });
  }

  /**
   * The files of a board just made from an export placed on it, and its scene saved again where an
   * office file became the board's own copy, so the board draws that copy (UC-CNV-08 check 2).
   * Answers the uploads that could not be placed.
   */
  async placeOnNew(made: WhiteboardRead, elements: readonly Element[]): Promise<string[]> {
    const placed = await placeCarried(elements, (id) => this.placeMedia(made.id, id));
    if (placed.elements.some((e, i) => e !== elements[i])) await this.saveScene(made, placed.elements as never);
    return placed.failed;
  }

  /** What points at the board: pages, entries' texts and other boards, each the reader may see (UC-CNV-07). */
  async backlinks(boardId: string): Promise<WhiteboardBacklinkList['data']> {
    const state = await engine.refresh<WhiteboardBacklinkList>({ path: `${boardPath(boardId)}/backlinks` });
    if (state.status === 'failed') throw state.error;
    return state.status === 'ready' ? state.data.data : [];
  }

  /** A thread pinned to an object or a place, or a reply (UC-CNV-09); the people it names are told. */
  addComment(boardId: string, body: WhiteboardCommentCreate): Promise<WhiteboardComment> {
    return engine.mutate<WhiteboardComment>('POST', boardCommentsPath(boardId), body, {
      idempotencyKey: INTENT,
      invalidates: [boardCommentsPath(boardId)],
    });
  }

  changeComment(comment: WhiteboardComment, change: { body?: string; resolved?: boolean }): Promise<WhiteboardComment> {
    return engine.mutate<WhiteboardComment>('PATCH', `/whiteboard-comments/${comment.id}`, change, {
      ifMatch: `"${comment.version}"`,
      invalidates: [boardCommentsPath(comment.whiteboard_id)],
    });
  }

  deleteComment(comment: WhiteboardComment): Promise<unknown> {
    return engine.mutate('DELETE', `/whiteboard-comments/${comment.id}`, undefined, {
      invalidates: [boardCommentsPath(comment.whiteboard_id)],
    });
  }

  /** The board's live document socket; the connection asks for a new one on every reconnect. */
  liveSocket(boardId: string, stated: string): WebSocket {
    return engine.liveSocket<WebSocket>(liveBoardPath(boardId), stated);
  }
}

export const whiteboards = new Whiteboards();
