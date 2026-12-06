<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A new thread, written at the comments pane's foot (UC-CNV-09, scene comments): pinned at the
  // chosen object or where the comment tool was pressed, else in the middle of the view; its field
  // says that C and a press pin one at a place. A person is named by choosing them.

  import { untrack } from 'svelte';
  import { Button, Inline, Textarea } from '@hubtask/design-system/components';

  import PersonPicker from '../people/PersonPicker.svelte';
  import { accounts } from '../data/accounts.svelte.ts';
  import { mentionsBack, whiteboards } from '../data/whiteboards.svelte.ts';
  import type { Named } from '../data/whiteboards.ts';
  import { toast } from '../frame/toasts.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';

  interface Props {
    boardId: string;
    /** Where the new thread is pinned: the chosen object, or a place. */
    pin: () => { element_id?: string; x: number; y: number };
    /** What the new thread stands at, in words: the object chosen, or the view. */
    pinLabel: string;
    /** The thread was written: its own pin stands now. */
    onsent?: () => void;
    /** Escape in the field: true where it gave a pending pin up, so the pane stays open. */
    onescape?: () => boolean;
  }

  const { boardId, pin, pinLabel, onsent, onescape }: Props = $props();

  function onkeydown(event: KeyboardEvent) {
    if (event.key !== 'Escape' || event.defaultPrevented || !onescape?.()) return;
    event.stopPropagation();
    event.preventDefault();
  }

  let draft = $state('');
  let naming = $state('');
  /** The people chosen into the draft, each shown as @Name and sent as their address (as a rewrite is). */
  let named = $state<Named[]>([]);

  $effect(() => {
    const person = naming;
    if (!person) return;
    untrack(() => {
      // The field shows a word for a person this device cannot name yet; the comment stores no name
      // for them, so each reader's app words it in its own language.
      const name = accounts.nameOf(person) || t('app.people.unnamed');
      draft = `${draft}${draft && !draft.endsWith(' ') ? ' ' : ''}@${name} `;
      named = [...named.filter((each) => each.person !== person), { person, name, stored: accounts.nameOf(person) ?? '' }];
      naming = '';
    });
  });

  async function add() {
    if (draft.trim() === '') return;
    try {
      await whiteboards.addComment(boardId, { body: mentionsBack(draft.trim(), named), ...pin() });
      draft = '';
      named = [];
      onsent?.();
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    }
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="composer" data-board-composer {onkeydown}>
  <Textarea label={t('app.whiteboards.comment_new')} isLabelHidden placeholder={t('app.whiteboards.comment_new_hint')} rows={draft === '' ? 1 : 3} bind:value={draft} />
  {#if draft !== ''}
    <PersonPicker label={t('app.whiteboards.comment_name')} noneLabel={t('app.person_picker.choose')} bind:value={naming} />
    <Inline gap="050" align="center" justify="between">
      <p class="quiet">{pinLabel}</p>
      <Button size="sm" tone="primary" disabledReason={draft.trim() === '' ? t('app.whiteboards.comment_needs_words') : undefined} onclick={() => void add()}>{t('app.whiteboards.comment_send')}</Button>
    </Inline>
  {/if}
</div>

<style>
  .composer { display: grid; flex: 1 1 100%; gap: var(--sp-100); }
  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
</style>
