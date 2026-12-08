<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One option of a product: its name and one line, its switch at the end (design-system.md §4,
  // wave 3; scenes #s10f, #s10h, #s10j).
  //
  // Where the option cannot be changed here, the row says why in words under its name, never in a
  // bubble: a level above that locked it carries its tag with a lock, and an option this place may
  // not use is greyed with the same tag and reason. The switch stays focusable and
  // points at that sentence (the reason group of reason.ts), so it draws no bubble of its own.
  import StateLozenge from './StateLozenge.svelte';
  import Switch from './Switch.svelte';
  import { provideReasonGroup } from './reason.ts';

  interface Props {
    /** The option's name, resolved: *Drafts*, *Verification*. */
    label: string;
    /** One line under the name: what it needs, what it does. */
    help?: string;
    checked?: boolean;
    onchange?: (checked: boolean) => void;
    /** The mark of what holds the value, drawn as a tag with a lock: *Locked by the workspace*, *Not allowed*. */
    lockLabel?: string;
    /** Why it cannot be changed here, a sentence shown beside the switch. With it, the switch is unavailable. */
    reason?: string;
    /** Whether this place may use the option at all. Not allowed, the row is greyed. */
    isAllowed?: boolean;
    /** What it needs, resolved with its dash, after the name on the same line: *— needs Estimates* (#s10h). */
    need?: string;
    /** The column's word after the switch, where a table of options heads it: *Allowed* (#s10h). */
    switchWord?: string;
  }

  let { label, help, checked = $bindable(false), onchange, lockLabel, reason, isAllowed = true, need, switchWord }: Props = $props();

  const instanceId = $props.id();
  const uid = `option-${instanceId}`;
  const helpId = `${uid}-help`;
  const reasonId = `${uid}-reason`;
  const needId = `${uid}-need`;
  const wordId = `${uid}-word`;
  provideReasonGroup(() => ({ id: reasonId, reason }));
  const describedBy = $derived(
    [switchWord ? wordId : undefined, need ? needId : undefined, help ? helpId : undefined, reason !== undefined ? reasonId : undefined].filter(Boolean).join(' ') || undefined,
  );
</script>

<div class="option-row" data-not-allowed={isAllowed ? undefined : ''}>
  <div class="text">
    <span class="head">
      <span class="name">{label}</span>
      {#if need}<span id={needId} class="need">{need}</span>{/if}
      {#if lockLabel}<StateLozenge label={lockLabel} icon="lock" shape="tag" />{/if}
    </span>
    {#if help}<span id={helpId} class="line">{help}</span>{/if}
    {#if reason !== undefined}<span id={reasonId} class="line reason">{reason}</span>{/if}
  </div>
  <span class="control">
    <Switch
      {label}
      isLabelHidden
      bind:checked
      disabledReason={reason}
      aria-describedby={describedBy}
      onchange={(event) => onchange?.((event.currentTarget as HTMLInputElement).checked)}
    />
    {#if switchWord}<span id={wordId} class="word">{switchWord}</span>{/if}
  </span>
</div>

<style>
  /* The scenes' option row: the words take the room, the switch keeps its place at the end; rows
     of a list are parted by a hairline. */
  .option-row {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    min-block-size: var(--density-control-md-min);
    padding-block: var(--sp-050);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
  }
  .option-row:last-child { border-block-end: 0; }
  /* A reason is a second line: the switch stands by the name, not in the middle of the words. */
  .option-row:has(.reason) { align-items: flex-start; }
  .option-row:has(.reason) .control { margin-block-start: var(--sp-050); }

  .text { display: flex; flex: 1 1 auto; flex-direction: column; min-inline-size: 0; }
  .head { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050) var(--sp-100); }

  .name {
    color: var(--text-primary);
    font-size: var(--fs-090);
    font-weight: var(--fw-semibold);
    overflow-wrap: break-word;
  }

  .line {
    color: var(--text-secondary);
    font-size: var(--fs-075);
    line-height: var(--lh-snug);
  }

  .control { display: inline-flex; flex: none; align-items: center; gap: var(--sp-100); margin-inline-start: auto; }

  /* The need on the name's line, quiet; the column's word after the switch, as #s10h draws both. */
  .need { color: var(--text-secondary); font-size: var(--fs-090); }
  .word { color: var(--text-primary); font-size: var(--fs-090); }
  .option-row[data-not-allowed] .word { color: var(--text-subtle); }

  /* Not allowed here: the name greyed, the lozenge and the reason say why in words (rule 3). */
  .option-row[data-not-allowed] .name { color: var(--text-subtle); }
</style>
