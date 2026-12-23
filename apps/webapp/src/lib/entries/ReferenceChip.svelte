<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A reference as the reader sees it (UC-PLN-01 checks 4 and 7): a mention is the entry's key and
  // title, a card adds its state and due date. **What the reader may not see is "not available to
  // you" and nothing else** - the resolver answered no title for it, and none is invented here.
  // What the server says is in the trash reads *In the trash*, still without a title.
  // In a list every strength is one row: what a card adds is the list's to draw.

  import { Icon } from '@hubtask/design-system/components';
  import type { ReferenceStrength, ReferenceTarget } from '@hubtask/sync-engine';

  import { targetLabel, unavailableWords } from '../data/links.ts';
  import { formatDue } from '../i18n/datetime.ts';
  import { actor } from '../data/account.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';

  interface Props {
    target: ReferenceTarget | undefined;
    strength?: ReferenceStrength;
    /** One tight line of a list (§6.9 links): the key quiet, the title cut to the line, no underline at rest. */
    row?: boolean;
  }

  const { target, strength = 'MENTION', row = false }: Props = $props();

  const label = $derived(targetLabel(target));
  const unavailable = $derived(unavailableWords(target, 'app.links.unavailable', t));
  const href = $derived(
    !target?.available
      ? undefined
      : target.kind === 'ENTRY'
        ? `/items/${target.id}`
        : target.kind === 'COLLECTION'
          ? `/collections/${target.id}`
          : target.kind === 'PAGE'
            ? `/pages/${target.id}`
            : target.kind === 'HUB'
              ? `/hubs/${target.id}`
              : target.kind === 'CI'
                ? `/cis/${target.id}`
                : undefined,
  );
</script>

{#if label === undefined}
  <span class="reference" data-unavailable data-trashed={unavailable.trashed ? '' : undefined} data-strength={strength}>
    <Icon name={unavailable.trashed ? 'trash' : 'lock'} size="sm" />
    <span>{unavailable.words}</span>
  </span>
{:else if row}
  {@const title = target?.title ?? ''}
  {#if href}
    <a class="reference line" {href} data-strength={strength}>{#if target?.key}<span class="key">{target.key}</span>{/if}<span class="title">{title}</span></a>
  {:else}
    <span class="reference line" data-strength={strength}>{#if target?.key}<span class="key">{target.key}</span>{/if}<span class="title">{title}</span></span>
  {/if}
{:else if strength === 'MENTION'}
  {#if href}<a class="reference" {href} data-strength="MENTION">{label}</a>{:else}<span class="reference">{label}</span>{/if}
{:else}
  <span class="reference card" data-strength={strength} data-completed={target?.completed ? '' : undefined}>
    {#if href}<a {href}>{label}</a>{:else}<span>{label}</span>{/if}
    {#if target?.kind === 'ENTRY'}
      <span class="meta">{t('app.mentions.card_state', { completed: String(target.completed === true) })}</span>
      {#if target.due_at}<span class="meta">{formatDue(target.due_at, messages.locale, actor.zone)}</span>{/if}
    {/if}
  </span>
{/if}

<style>
  .reference {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-050);
  }

  .reference[data-unavailable] { color: var(--text-subtle); }

  .line {
    display: flex;
    align-items: baseline;
    gap: var(--sp-100);
    min-inline-size: 0;
    color: var(--text-primary);
    font-size: var(--fs-075);
    text-decoration: none;
  }
  a.line:hover .title { text-decoration: underline; }
  a.line:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); border-radius: var(--r-sm); }

  .key {
    flex: none;
    color: var(--text-secondary);
    font-family: var(--font-mono);
    font-variant-numeric: tabular-nums;
  }

  .title { min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  .card {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--sp-100);
    padding-block: var(--sp-050);
    padding-inline: var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-md);
    background: var(--bg-surface);
  }

  .card[data-completed] a { text-decoration: line-through; }

  .meta { color: var(--text-secondary); font-size: var(--fs-075); }
</style>
