<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Save as template* (UC-CNV-12 check 1, scene templates 2): the whole board, or the one frame
  // chosen, kept under a name for everyone who makes a board in the workspace. Offered only to
  // whoever may shape the workspace (P-05, `TitleIsland`). A refusal is said in the dialog, which
  // stays as it was, so the person can change the name and try again.
  import { untrack } from 'svelte';
  import { Button, Dialog, Input, Textarea, ViewSwitcher } from '@hubtask/design-system/components';

  import { whiteboardTemplates } from '../../../data/whiteboardTemplates.svelte.ts';
  import FailureNote from '../../../frame/FailureNote.svelte';
  import { toast } from '../../../frame/toasts.svelte.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import { renderProblem, type RenderedProblem } from '../../../problem.ts';
  import BoardThumb from '../../BoardThumb.svelte';
  import { chosenFrame, coveredAway, coveredSentence, keepsOnlyCovered, keepsSentence, keptOf } from '../../savetemplate.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store, title }: { store: BoardStore; title: string } = $props();

  const frame = untrack(() => chosenFrame(store.elements, store.selected));
  const frameName = frame?.text || t('app.pages.board_frame_unnamed');
  let what = $state(frame ? 'frame' : 'board');
  // What private mode covers for this person stays out of the template, as the server leaves it out.
  const kept = $derived(keptOf(store.elements, what === 'frame' ? frame : undefined, store.covered));
  const away = $derived(coveredAway(store.elements, what === 'frame' ? frame : undefined, store.covered));
  const onlyCovered = $derived(keepsOnlyCovered(what === 'frame', kept.length, away));
  const keeps = $derived(keepsSentence(what === 'frame', kept.length, away));
  const coveredSaid = $derived(coveredSentence(what === 'frame', kept.length, away));
  let name = $state(untrack(() => (frame ? frameName : title)));
  let description = $state('');
  let isBusy = $state(false);
  let refusal = $state<RenderedProblem | undefined>(undefined);

  // A name the person typed stays when they switch what is kept; the one offered follows the choice.
  let offered = untrack(() => name);
  $effect(() => {
    const next = what === 'frame' ? frameName : title;
    untrack(() => { if (name === offered) name = next; offered = next; });
  });

  const fieldOf = (path: string) => refusal?.fields.get(path);
  // A name taken is the name's to change, so it is said under the name.
  const nameError = $derived(fieldOf('/name') ?? (refusal?.code === 'whiteboards.template_name_taken' ? refusal.message : undefined));
  const descriptionError = $derived(fieldOf('/description'));

  async function save() {
    if (!name.trim() || onlyCovered || isBusy) return;
    isBusy = true;
    refusal = undefined;
    try {
      // The server keeps the board as it is saved: what was drawn since is saved first.
      if (store.mayWrite && store.isLive) await store.keep();
      const made = await whiteboardTemplates.create({
        name: name.trim(),
        description: description.trim(),
        whiteboard_id: store.board.id,
        ...(what === 'frame' && frame ? { frame: frame.id } : {}),
      });
      store.isSavingTemplate = false;
      toast.show({ text: t('app.whiteboards.save_template_saved', { name: made.name }), tone: 'success' });
    } catch (error) {
      refusal = renderProblem(error as never, messages);
    } finally {
      isBusy = false;
    }
  }
</script>

<Dialog size="m" bind:isOpen={store.isSavingTemplate} title={t('app.whiteboards.save_template_title')} dismissLabel={t('app.links.cancel')}
  primary={{ label: t('app.whiteboards.save_template_button'), onclick: () => void save(), isBusy, busyLabel: t('app.whiteboards.save_template_busy'), disabledReason: onlyCovered ? t('app.whiteboards.save_template_only_covered') : name.trim() ? undefined : t('app.whiteboards.save_template_needs_name') }}>
  <form class="form" onsubmit={(event) => { event.preventDefault(); void save(); }}>
    <p class="intro">{t('app.whiteboards.save_template_intro')}</p>
    {#if frame}
      <div class="what">
        <span class="label">{t('app.whiteboards.save_template_what')}</span>
        <ViewSwitcher label={t('app.whiteboards.save_template_what')} views={[{ id: 'board', label: t('app.whiteboards.save_template_whole') }, { id: 'frame', label: t('app.whiteboards.save_template_frame', { name: frameName }) }]} bind:selected={what} />
      </div>
    {/if}
    <Input label={t('app.whiteboards.save_template_name')} bind:value={name} maxlength={120} isRequired error={nameError} />
    <Textarea label={t('app.whiteboards.save_template_description')} bind:value={description} maxlength={500} rows={3} error={descriptionError} />
    <div class="kept">
      <!-- Where only covered content would be kept, an empty frame drawn would be no picture of it. -->
      <span class="thumb" aria-hidden="true" data-template-kept>{#if kept.length > 0 && !onlyCovered}<BoardThumb elements={kept} />{/if}</span>
      <div class="said">
        {#if keeps}<p>{t(keeps)}</p>{/if}
        {#if coveredSaid}<p>{t(coveredSaid, { count: away })}</p>{/if}
      </div>
    </div>
    {#if refusal && !nameError && !descriptionError}
      <div role="alert"><FailureNote problem={refusal} /></div>
    {/if}
  </form>
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (store.isSavingTemplate = false)}>{t('app.links.cancel')}</Button>
  {/snippet}
</Dialog>

<style>
  .form { display: grid; gap: var(--sp-200); margin: 0; }
  .intro { margin: 0; color: var(--text-secondary); }
  .what { display: grid; gap: var(--sp-050); justify-items: start; }
  .label { font-size: var(--fs-075); font-weight: var(--fw-medium); }
  .kept { display: flex; align-items: flex-start; gap: var(--sp-150); color: var(--text-secondary); font-size: var(--fs-075); }
  .kept p { margin: 0; }
  .said { display: grid; gap: var(--sp-050); }
  .thumb {
    display: block;
    flex: none;
    inline-size: calc(var(--sp-1600) * 1.4);
    block-size: var(--sp-1000);
    padding: var(--sp-050);
    border-radius: var(--r-md);
    background: var(--bg-surface-sunken);
    overflow: hidden;
  }
</style>
