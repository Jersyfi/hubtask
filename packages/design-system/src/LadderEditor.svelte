<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script module lang="ts">
  import type { IconName } from './icons/index.ts';

  /** A level on the ladder, its answers and its controls' names, resolved. */
  export interface Rung {
    key: string;
    name: string;
    /** `TASK`, `WORK_PACKAGE` or `ACTIVITY`: the shape the level stands on. */
    shape: string;
    /** One of the ten label tokens, the caller's (premise 227). */
    colorToken?: string;
    /** The entry types the level offers, as tiles beside it (scene #s4's Story); absent, none are drawn. */
    types?: readonly { key: string; name: string; icon: IconName; colorToken?: string }[];
    /** The level allowed directly below; absent, nothing is. */
    below?: { name: string; shape: string; colorToken?: string };
    canStandAlone: boolean;
    canNest: boolean;
    isBoard: boolean;
    /** "Insert a level above Epic"; "Take Epic out of this ladder". */
    insertLabel: string;
    removeLabel: string;
  }

  /** A rung's answer a column holds. */
  export type RungColumn = 'below' | 'standalone' | 'nests' | 'board';
</script>

<script lang="ts">
  // A hub's or a collection's ladder: its levels in order, each with what may stand below it,
  // whether it stands alone, whether it nests and whether it is the level in the columns
  // (design-system.md §4, wave 3; scenes #s3, #s4).
  //
  // A level goes in above any rung - so above, between - or below the last through the foot's
  // button. A ladder holds one to eight levels; a ninth is refused in words beside the button, not
  // in a bubble, and so is whatever else the caller was refused. Each rung is a group named by its
  // level, so its switches are named by the column alone.
  import type { Snippet } from 'svelte';
  import Button from './Button.svelte';
  import Callout from './Callout.svelte';
  import Icon from './Icon.svelte';
  import IconButton from './IconButton.svelte';
  import LevelChip from './LevelChip.svelte';
  import Switch from './Switch.svelte';
  import { canAddRung, isBoardShape, labelTokenOr } from './levels.ts';
  import { provideReasonGroup } from './reason.ts';

  interface Props {
    rungs: readonly Rung[];
    /** The column heads, resolved: *Level*, *Allowed below*, *Stands alone*, *Under itself*, *In the columns*. */
    heads: { level: string; below: string; standalone: string; nests: string; board: string };
    /** What *Allowed below* says where nothing is: *nothing*. */
    nothingLabel: string;
    /** What a rung that may not be the board's level says in its place: *Work levels only*. */
    boardOnlyLabel: string;
    /** The word beside the chosen one: *Board level*. */
    boardLevelLabel: string;
    /** The foot: *Add a level from the workspace*, and *3 of 8 levels in this ladder*. */
    addLabel: string;
    countLabel: string;
    /** Why a ninth level is refused, said beside the button once the ladder holds eight. */
    fullReason: string;
    /** A refusal the caller met, said under the ladder as it came. */
    refusal?: string;
    /** Where each answer comes from, after its control: a `SourceChip`. */
    source?: Snippet<[Rung, RungColumn]>;
    /**
     * The rung's start where the ladder's order is not the caller's to change: a grip whose menu
     * holds the rung's acts (scene #s4). Without it, the start inserts a level above the rung.
     */
    grip?: Snippet<[Rung, number]>;
    /** Why nothing of the ladder can be changed here - a lock above, said by the caller as text. */
    disabledReason?: string;
    /** Why the only rung cannot be taken out; its remove mark is held and the reason said in the foot. */
    lastReason?: string;
    /** The foot's act in place of the button, given the reason a ninth level is refused: a menu of levels to add. */
    add?: Snippet<[string | undefined]>;
    onInsert?: (index: number) => void;
    onRemove?: (key: string) => void;
    onStandAlone?: (key: string, value: boolean) => void;
    onNest?: (key: string, value: boolean) => void;
    onBoard?: (key: string) => void;
  }

  const { rungs, heads, nothingLabel, boardOnlyLabel, boardLevelLabel, addLabel, countLabel, fullReason, refusal, source, grip, add, disabledReason, lastReason, onInsert, onRemove, onStandAlone, onNest, onBoard }: Props = $props();

  const instanceId = $props.id();
  const uid = `ladder-${instanceId}`;
  const fullId = `${uid}-full`;
  const isFull = $derived(!canAddRung(rungs.length));
  const refusedFor = $derived(disabledReason ?? (isFull ? fullReason : undefined));
  const isLast = $derived(disabledReason === undefined && rungs.length <= 1 && lastReason !== undefined);
  const removeReason = $derived(disabledReason ?? (isLast ? lastReason : undefined));
  provideReasonGroup(() => ({ id: fullId, reason: refusedFor }));
</script>

<div class="ladder-editor">
  <div class="box">
  <div class="heads" aria-hidden="true">
    <span></span><span>{heads.level}</span><span>{heads.below}</span><span>{heads.standalone}</span><span>{heads.nests}</span><span>{heads.board}</span><span></span>
  </div>
  <ol class="rungs">
    {#each rungs as rung, index (rung.key)}
      <li class="rung" data-board={rung.isBoard ? '' : undefined} role="group" aria-labelledby={`${uid}-${rung.key}`}>
        <span class="insert">
          {#if grip}{@render grip(rung, index)}{:else}<IconButton icon="plus" label={rung.insertLabel} size="sm" disabledReason={refusedFor} onclick={() => onInsert?.(index)} />{/if}
        </span>
        <span class="level">
          <span id={`${uid}-${rung.key}`}><LevelChip name={rung.name} shape={rung.shape} colorToken={rung.colorToken} /></span>
          {#each rung.types ?? [] as type (type.key)}<span class="type" data-token={labelTokenOr(type.colorToken)} role="img" aria-label={type.name}><Icon name={type.icon} size="sm" /></span>{/each}
        </span>
        <span class="cell" data-column="below">
          <span class="cell-head">{heads.below}</span>
          {#if rung.below}<LevelChip name={rung.below.name} shape={rung.below.shape} colorToken={rung.below.colorToken} />{:else}<span class="quiet">{nothingLabel}</span>{/if}
          {#if source}{@render source(rung, 'below')}{/if}
        </span>
        <span class="cell" data-column="standalone">
          <span class="cell-head" aria-hidden="true">{heads.standalone}</span>
          <Switch label={heads.standalone} isLabelHidden {disabledReason} checked={rung.canStandAlone} onchange={(event) => onStandAlone?.(rung.key, (event.currentTarget as HTMLInputElement).checked)} />
          {#if source}{@render source(rung, 'standalone')}{/if}
        </span>
        <span class="cell" data-column="nests">
          <span class="cell-head" aria-hidden="true">{heads.nests}</span>
          <Switch label={heads.nests} isLabelHidden {disabledReason} checked={rung.canNest} onchange={(event) => onNest?.(rung.key, (event.currentTarget as HTMLInputElement).checked)} />
          {#if source}{@render source(rung, 'nests')}{/if}
        </span>
        <span class="cell" data-column="board">
          <span class="cell-head" aria-hidden="true">{heads.board}</span>
          {#if isBoardShape(rung.shape)}
            <label class="choice">
              <input class="board" type="radio" name={`${uid}-board`} aria-label={heads.board} aria-disabled={disabledReason === undefined ? undefined : 'true'} aria-describedby={disabledReason === undefined ? undefined : fullId} checked={rung.isBoard} onclick={(event) => { if (disabledReason !== undefined) event.preventDefault(); }} onchange={() => onBoard?.(rung.key)} />
              {#if rung.isBoard}<b aria-hidden="true">{boardLevelLabel}</b>{/if}
            </label>
          {:else}
            <span class="choice quiet"><span class="no-board" aria-hidden="true"></span>{boardOnlyLabel}</span>
          {/if}
          {#if source && isBoardShape(rung.shape)}{@render source(rung, 'board')}{/if}
        </span>
        <span class="remove"><IconButton icon="x" label={rung.removeLabel} size="sm" disabledReason={removeReason} onclick={() => onRemove?.(rung.key)} /></span>
      </li>
    {/each}
  </ol>
  </div>
  <div class="foot">
    {#if add}{@render add(refusedFor)}{:else}<Button size="sm" icon="plus" disabledReason={refusedFor} onclick={() => onInsert?.(rungs.length)}>{addLabel}</Button>{/if}
    <span class="count">{countLabel}</span>
    {#if isLast}<span class="count">{lastReason}</span>{/if}
  </div>
  {#if disabledReason !== undefined}<div id={fullId}><Callout tone="info" icon="lock">{disabledReason}</Callout></div>
  {:else if isFull}<div id={fullId}><Callout tone="danger">{fullReason}</Callout></div>{/if}
  {#if refusal}<Callout tone="danger">{refusal}</Callout>{/if}
</div>

<style>
  /* The scenes' ladder: a table of rungs whose heads and cells share one set of columns, rows
     parted by hairlines, the board's rung tinted. */
  .ladder-editor {
    --ladder-columns: var(--sp-400) minmax(0, 4fr) minmax(0, 3fr) minmax(0, 3fr) minmax(0, 3fr) minmax(0, 3fr) var(--sp-400);
    display: flex;
    flex-direction: column;
    gap: var(--sp-150);
    min-inline-size: 0;
  }

  .heads,
  .rung {
    display: grid;
    grid-template-columns: var(--ladder-columns);
    align-items: center;
    column-gap: var(--sp-100);
    padding-inline: var(--sp-100);
  }

  .heads {
    min-block-size: var(--density-control-md-min);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
    background: var(--bg-surface-hover);
    color: var(--text-secondary);
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    text-transform: uppercase;
  }

  .box {
    overflow: hidden;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
  }

  .rungs { margin: 0; padding: 0; list-style: none; }

  .rung {
    min-block-size: var(--sp-600);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
  }
  .rung:last-child { border-block-end: 0; }
  .rung[data-board] { background: var(--accent-primary-subtle); }

  .level { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050); min-inline-size: 0; }
  /* A type the level offers: a tile in the type's colour, its name for a reader (scene #s4). */
  .type {
    display: inline-grid;
    place-items: center;
    inline-size: var(--sp-250);
    block-size: var(--sp-250);
    border-radius: var(--r-xs);
    background: var(--type-bg);
    color: var(--type-fg);
  }
  .type[data-token='slate'] { --type-bg: var(--label-slate-bg); --type-fg: var(--label-slate-fg); }
  .type[data-token='blue'] { --type-bg: var(--label-blue-bg); --type-fg: var(--label-blue-fg); }
  .type[data-token='teal'] { --type-bg: var(--label-teal-bg); --type-fg: var(--label-teal-fg); }
  .type[data-token='green'] { --type-bg: var(--label-green-bg); --type-fg: var(--label-green-fg); }
  .type[data-token='lime'] { --type-bg: var(--label-lime-bg); --type-fg: var(--label-lime-fg); }
  .type[data-token='amber'] { --type-bg: var(--label-amber-bg); --type-fg: var(--label-amber-fg); }
  .type[data-token='orange'] { --type-bg: var(--label-orange-bg); --type-fg: var(--label-orange-fg); }
  .type[data-token='red'] { --type-bg: var(--label-red-bg); --type-fg: var(--label-red-fg); }
  .type[data-token='magenta'] { --type-bg: var(--label-magenta-bg); --type-fg: var(--label-magenta-fg); }
  .type[data-token='violet'] { --type-bg: var(--label-violet-bg); --type-fg: var(--label-violet-fg); }

  /* The answer, and where it comes from under it. */
  .cell { display: flex; flex-direction: column; align-items: flex-start; gap: var(--sp-050); min-inline-size: 0; padding-block: var(--sp-100); }
  /* The column's name: drawn on a phone; above that the table's head shows it, and the name stays
     for a reader only where the answer is no control that names itself (Allowed below). */
  .cell-head {
    position: absolute;
    inline-size: var(--sp-025);
    block-size: var(--sp-025);
    margin: calc(var(--sp-025) * -1);
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .quiet { color: var(--text-secondary); font-size: var(--fs-075); }

  .choice { display: inline-flex; align-items: center; gap: var(--sp-100); }
  .choice b { color: var(--text-primary); font-weight: var(--fw-semibold); }
  /* A rung that may not be the board's level: the radio's place, empty and quiet, then why. */
  .no-board {
    inline-size: var(--sp-200);
    block-size: var(--sp-200);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-full);
  }

  /* The scenes' radio, drawn from the theme's tokens: a ring, filled with the accent round a dot
     of the surface once chosen - the word beside it says so too (rule 3). */
  .board {
    appearance: none;
    flex: none;
    inline-size: var(--sp-200);
    block-size: var(--sp-200);
    margin: 0;
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-full);
    background: var(--bg-surface);
    cursor: pointer;
  }
  .board:checked {
    border-color: var(--accent-primary);
    background: var(--accent-primary);
    box-shadow: inset 0 0 0 var(--sp-050) var(--bg-surface);
  }
  .board:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  .remove { display: inline-flex; justify-content: flex-end; }
  /* The scene's remove marks stand quiet but the one of the rung at hand: full under the pointer
     and while focus is in the rung. */
  .rung:not(:hover):not(:focus-within) .remove :global(.icon-button:not([aria-disabled='true'])) { color: var(--text-subtle); }

  .foot { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100) var(--sp-150); }
  .count { color: var(--text-secondary); font-size: var(--fs-075); }

  /* On a phone each rung is a card of its own: the level with its two acts on the first line,
     each answer on a line under its head. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .heads { display: none; }
    .rung {
      grid-template-columns: auto minmax(0, 1fr) auto;
      grid-template-areas: 'insert level remove';
      row-gap: var(--sp-050);
      padding-block: var(--sp-100);
    }
    .insert { grid-area: insert; }
    .level { grid-area: level; }
    .remove { grid-area: remove; }
    /* The head takes what is left and wraps its own words, so the answer and its source keep one
       line and every source stands at the line's end, in every rung alike. */
    .cell {
      display: grid;
      grid-column: 1 / -1;
      grid-template-columns: minmax(0, 1fr);
      grid-auto-columns: auto;
      grid-auto-flow: column;
      align-items: center;
      column-gap: var(--sp-100);
      min-block-size: var(--density-control-md-min);
      padding-block: 0;
    }
    .cell-head { position: static; inline-size: auto; block-size: auto; margin: 0; overflow: visible; clip-path: none; white-space: normal; color: var(--text-secondary); font-size: var(--fs-075); }
  }
</style>
