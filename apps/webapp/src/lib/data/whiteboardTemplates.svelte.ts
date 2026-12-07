// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The workspace's own board templates (UC-CNV-12): the path every screen reads, and the writes, so
 * each write invalidates that one list. The reads are subscriptions at the call sites.
 */

import type {
  WhiteboardTemplate, WhiteboardTemplateChange, WhiteboardTemplateCreate, WhiteboardTemplateRead,
} from '@hubtask/sync-engine';

import { engine, INTENT } from './engine.ts';

/** A workspace keeps at most 200, the list's largest page: one read holds them all (`specification.md` §7.1). */
export const templatesPath = '/whiteboard-templates?size=200';
const templatePath = (id: string) => `/whiteboard-templates/${id}`;

class WhiteboardTemplates {
  /** One template with its objects, to make or draw a board from. */
  async read(id: string): Promise<WhiteboardTemplateRead> {
    const state = await engine.refresh<WhiteboardTemplateRead>({ path: templatePath(id) });
    if (state.status !== 'ready') throw state.status === 'failed' ? state.error : new Error('template');
    return state.data;
  }

  /** Reads the list again, as after a refused write whose version was stale. */
  async reread(): Promise<void> {
    await engine.refresh({ path: templatesPath });
  }

  create(body: WhiteboardTemplateCreate): Promise<WhiteboardTemplateRead> {
    return engine.mutate<WhiteboardTemplateRead>('POST', '/whiteboard-templates', body, { idempotencyKey: INTENT, invalidates: [templatesPath] });
  }

  change(template: WhiteboardTemplate, change: WhiteboardTemplateChange): Promise<WhiteboardTemplate> {
    return engine.mutate<WhiteboardTemplate>('PATCH', templatePath(template.id), change, { ifMatch: `"${template.version}"`, invalidates: [templatesPath] });
  }

  async remove(template: WhiteboardTemplate): Promise<void> {
    await engine.mutate('DELETE', templatePath(template.id), undefined, { ifMatch: `"${template.version}"`, invalidates: [templatesPath] });
  }
}

export const whiteboardTemplates = new WhiteboardTemplates();
