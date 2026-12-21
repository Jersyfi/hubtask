<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The same board as a list (work surface §3, P-13): every object under the frame it stands in,
  // in reading order, for the keyboard and a screen reader. *Show* returns to the surface on it.
  import { Button, Checkbox } from '@hubtask/design-system/components';
  import type { ReferenceTarget } from '@hubtask/sync-engine';
  import { gridOf, hasHead, plainOf, tableShape, type Chip, type Element } from '@hubtask/whiteboard';

  import { t } from '../i18n/i18n.svelte.ts';
  import { cardKind, cardState } from './cards.ts';
  import { connectorLine, listOfBoard } from './list.ts';
  import { kindCode } from './bars.ts';

  interface Props {
    elements: readonly Element[];
    frames: readonly Element[];
    cardOf: (e: Element) => ReferenceTarget | undefined;
    votes: ReadonlyMap<string, number>;
    /** The counts are this person's own votes, while a vote shown at the end runs (§10.2). */
    isOwnVotes?: boolean;
    pins: readonly { thread: { element_id?: string | null }; count: number }[];
    writable: boolean;
    wordsOf: (e: Element) => string;
    /** A chip's name, as the board draws it. */
    chipName: (ref: Chip) => string;
    onshow: (id: string) => void;
    ontick: (e: Element) => void;
  }

  const { elements, frames, cardOf, votes, isOwnVotes = false, pins, writable, wordsOf, chipName, onshow, ontick }: Props = $props();

  /** A table's name in the list, so two tables are told apart: its head row's first words, else its size. */
  function tableName(e: Element): string {
    const { rows, cols } = tableShape(e);
    const words = hasHead(e) ? (gridOf(e)[0] ?? []).map((cell) => plainOf(cell, chipName, true)).filter((cell) => cell.trim() !== '').join(', ') : '';
    const size = t('app.whiteboards.table_size', { rows: String(rows), cols: String(cols) });
    return words ? `${[...words].length > 60 ? `${[...words].slice(0, 60).join('').trimEnd()}…` : words} · ${size}` : size;
  }

  const groups = $derived(listOfBoard(elements, frames));
  const byId = $derived(new Map(elements.map((e) => [e.id, e])));

  /** What an object is called in the list: a card by its key and title, or why it has none; any other by its words. */
  function wordsOfRow(e: Element): string {
    const card = e.kind === 'CARD' ? cardOf(e) : undefined;
    if (!card) return wordsOf(e);
    const words = cardState(card) === 'trashed' ? t('app.whiteboards.card_trashed') : (card.available ? card.title : undefined) ?? t('app.whiteboards.card_unavailable');
    return `${card.key ?? ''} ${words}`.trim();
  }

  /** A row's turn and lock, said where the board draws them (§13). */
  function stateOf(e: Element): string[] {
    const turned = Math.round(e.rotation ?? 0) % 360;
    return [...(turned !== 0 ? [t('app.whiteboards.list_rotated', { degrees: String(turned) })] : []), ...(e.locked ? [t('app.whiteboards.locked')] : [])];
  }
  const commentsOn = (id: string) => pins.filter((pin) => pin.thread.element_id === id).reduce((sum, pin) => sum + pin.count, 0);
</script>

<div class="list" data-board-list>
  {#each groups as group (group.frame?.id ?? '')}
    <section class="group" aria-labelledby={`board-list-${group.frame?.id ?? 'loose'}`}>
      <h2 class="group-title" id={`board-list-${group.frame?.id ?? 'loose'}`}>
        {group.frame ? group.frame.text || t('app.whiteboards.kind_frame') : t('app.whiteboards.list_loose')}
        <span class="count">{group.items.length}</span>
      </h2>
      <ul class="rows">
        {#each group.items as e (e.id)}
          {@const card = e.kind === 'CARD' ? cardOf(e) : undefined}
          {#if e.kind === 'TABLE'}
            <!-- A table reads as a table (§7.6): its head row as column headers where it has one. -->
            {@const grid = gridOf(e)}
            {@const head = hasHead(e)}
            <li class="row table-row">
              <span class="kind">{t('app.whiteboards.kind_table')}</span>
              <span class="words">{tableName(e)}</span>
              {#each stateOf(e) as said (said)}<span class="meta">{said}</span>{/each}
              <Button size="sm" tone="subtle" onclick={() => onshow(e.id)}>{t('app.whiteboards.list_show')}</Button>
              <div class="cells-scroll">
                <!-- A board's own table in ARIA's roles: a routed view draws its lists as DataTable, and this is a board's words, not a list. -->
                <div class="cells" role="table" aria-label={`${t('app.whiteboards.kind_table')}: ${tableName(e)}`} data-board-list-table>
                  {#if head}
                    <div class="line" role="row">{#each grid[0] ?? [] as cell, c (c)}<span class="cell head" role="columnheader">{plainOf(cell, chipName, true)}</span>{/each}</div>
                  {/if}
                  {#each head ? grid.slice(1) : grid as row, r (r)}
                    <div class="line" role="row">{#each row as cell, c (c)}<span class="cell" role="cell">{plainOf(cell, chipName, true)}</span>{/each}</div>
                  {/each}
                </div>
              </div>
            </li>
          {:else if e.kind === 'CONNECTOR'}
            {@const line = connectorLine(e, (id) => { const end = byId.get(id); return end ? wordsOfRow(end) : undefined; })}
            <li class="row">
              <span class="kind">{t(kindCode(e.kind))}</span>
              <span class="words" title={line}>{line}</span>
              {#each stateOf(e) as said (said)}<span class="meta">{said}</span>{/each}
              <Button size="sm" tone="subtle" onclick={() => onshow(e.id)}>{t('app.whiteboards.list_show')}</Button>
            </li>
          {:else}
          {@const words = wordsOfRow(e) || '—'}
          <li class="row">
            {#if card?.available && card.kind === 'ENTRY' && writable}
              <Checkbox label={card.title ?? ''} checked={card.completed ?? false} isLabelHidden onchange={() => ontick(e)} />
            {/if}
            <span class="kind">{t(e.kind === 'CARD' ? `app.whiteboards.kind_card_${cardKind(e).toLowerCase()}` : kindCode(e.kind))}</span>
            <span class="words" title={words}>{words}</span>
            {#if votes.get(e.id)}<span class="meta">{isOwnVotes ? t('app.whiteboards.votes_mine', { count: votes.get(e.id) ?? 0 }) : t('app.whiteboards.votes_on', { count: String(votes.get(e.id)) })}</span>{/if}
            {#if commentsOn(e.id) > 0}<span class="meta">{t('app.whiteboards.comments_open', { count: commentsOn(e.id) })}</span>{/if}
            {#each stateOf(e) as said (said)}<span class="meta">{said}</span>{/each}
            <Button size="sm" tone="subtle" onclick={() => onshow(e.id)}>{t('app.whiteboards.list_show')}</Button>
          </li>
          {/if}
        {/each}
      </ul>
    </section>
  {:else}
    <p class="quiet">{t('app.whiteboards.blank_read')}</p>
  {/each}
</div>

<style>
  .list {
    position: absolute;
    inset: 0;
    overflow-y: auto;
    padding: calc(var(--sp-600) + var(--sp-200)) var(--sp-300) calc(var(--sp-600) + var(--sp-300));
    /* Below all that stands above it - the islands, the session bar (`--list-start`, the board's). */
    padding-block-start: max(calc(var(--sp-600) + var(--sp-200)), calc(var(--list-start, var(--sp-600)) + var(--sp-200)));
    background: var(--bg-surface);
    display: grid;
    /* One column no wider than the list: a long title is cut, never pushing past its edge. */
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: var(--sp-300);
  }
  .group { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--sp-100); max-inline-size: var(--layout-reading); margin-inline: auto; inline-size: 100%; }
  .group-title { margin: 0; display: flex; gap: var(--sp-100); align-items: baseline; font-size: var(--fs-200); font-weight: var(--fw-semibold); }
  .count { color: var(--text-subtle); font-size: var(--fs-075); font-weight: var(--fw-regular); }
  .rows { margin: 0; padding: 0; list-style: none; display: grid; grid-template-columns: minmax(0, 1fr); }
  .row {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    min-block-size: var(--density-control-md-min);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
  }
  .kind { flex: none; color: var(--text-subtle); font-size: var(--fs-075); white-space: nowrap; }
  .table-row { flex-wrap: wrap; justify-content: space-between; padding-block: var(--sp-100); }
  .cells-scroll { flex: 1 1 100%; overflow-x: auto; }
  .cells { display: table; border-collapse: collapse; font-size: var(--fs-090); }
  .line { display: table-row; }
  .cell { display: table-cell; padding: var(--sp-050) var(--sp-100); border: var(--bw-hairline) solid var(--border-default); text-align: start; vertical-align: top; white-space: pre-wrap; }
  .cell.head { background: var(--bg-surface-sunken); font-weight: var(--fw-semibold); }
  .words { flex: 1 1 auto; min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { color: var(--text-secondary); font-size: var(--fs-075); }
  .quiet { margin: 0; color: var(--text-secondary); }
</style>
