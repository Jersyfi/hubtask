// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { WorkItem } from '@hubtask/sync-engine';

import { containers } from '../data/containers.svelte.ts';
import { boardShapeIn, statusLabel, workflows } from '../data/workflows.svelte.ts';
import { groupTone } from '../servicedesk/queues.ts';

/**
 * An entry's state as a row in another place draws it (#s7, #s8): its status in its own place's
 * workflow, or *Open* and *Done* where that place runs none. The caller opens `workflows`.
 */
export function entryStateOf(
  item: WorkItem,
  t: (code: string) => string,
): { readonly label: string; readonly tone: 'success' | 'info' | 'neutral' } {
  const hubId = item.collection_id ? (containers.find(item.collection_id)?.parent_id ?? undefined) : undefined;
  const workflow = item.collection_id ? boardShapeIn(workflows.list, item.collection_id, hubId) : undefined;
  const status = item.status ? workflow?.statuses.find((each) => each.key === item.status) : undefined;
  if (status) return { label: statusLabel(status, t), tone: groupTone(status.category) };
  return item.completion?.is_completed ? { label: t('app.view.done'), tone: 'success' } : { label: t('app.view.open'), tone: 'info' };
}
