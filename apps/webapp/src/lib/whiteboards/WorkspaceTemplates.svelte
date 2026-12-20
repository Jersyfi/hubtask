<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The workspace's own templates as the administration lists them (UC-CNV-12 checks 3 and 4,
  // `specification-client.md` §12.3, scene admin 3): name, who made it and when; *Rename* and
  // *Remove* only for whoever may shape the workspace (P-05). Each write carries the version read
  // (If-Match): a conflict is said and the list read again. *Remove* asks first and names the
  // template (P-04); the boards made from it keep everything (`specification.md` §7.1).
  import { tick, untrack } from 'svelte';
  import { Button, Dialog, Input, Textarea } from '@hubtask/design-system/components';
  import type { WhiteboardTemplate } from '@hubtask/sync-engine';

  import { accounts } from '../data/accounts.svelte.ts';
  import { holdsHere } from '../data/capability.svelte.ts';
  import { whiteboardTemplates } from '../data/whiteboardTemplates.svelte.ts';
  import FailureNote from '../frame/FailureNote.svelte';
  import { toast } from '../frame/toasts.svelte.ts';
  import { formatDay } from '../i18n/datetime.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem, type RenderedProblem } from '../problem.ts';
  import { ownTemplates } from './ownTemplates.svelte.ts';

  const own = ownTemplates();
  const mayShape = $derived(holdsHere('STRUCTURE') === true);
  $effect(() => {
    const ids = own.list.map((each) => each.created_by).filter((id): id is string => !!id);
    untrack(() => accounts.resolve(ids));
  });
  const madeBy = (each: WhiteboardTemplate) =>
    [accounts.nameOf(each.created_by), formatDay(each.created_at, messages.locale)].filter(Boolean).join(' · ');

  let renaming = $state<WhiteboardTemplate | undefined>(undefined);
  let removing = $state<WhiteboardTemplate | undefined>(undefined);
  let name = $state('');
  let description = $state('');
  let isBusy = $state(false);
  let refusal = $state<RenderedProblem | undefined>(undefined);
  /** Whether a conflict read the template again: the dialog then shows it as it is now. */
  let isReread = $state(false);
  let list = $state<HTMLElement | undefined>(undefined);
  let none = $state<HTMLElement | undefined>(undefined);
  /** A removed template and its row, until the list read again no longer holds it. */
  let gone = $state<{ id: string; at: number } | undefined>(undefined);
  // Its place goes to the next row's first action, or the last row's, or the sentence that none is
  // kept: the focus never falls to the page when the dialog closes (WAI-ARIA APG, Dialog).
  $effect(() => {
    const removed = gone;
    if (!removed || own.list.some((each) => each.id === removed.id)) return;
    untrack(() => {
      gone = undefined;
      void tick().then(() => {
        const acts = list?.querySelectorAll<HTMLElement>('li .acts button:first-child') ?? [];
        (acts.length > 0 ? acts[Math.min(removed.at, acts.length - 1)] : none)?.focus();
      });
    });
  });

  function startRenaming(each: WhiteboardTemplate) {
    refusal = undefined;
    name = each.name;
    description = each.description;
    renaming = each;
  }

  /** A write refused: said in the dialog; a conflict reads the list again, so the next try carries its version. */
  async function refused(error: unknown) {
    refusal = renderProblem(error as never, messages);
    if (refusal.code === 'whiteboards.template_not_found') {
      const message = refusal.message;
      const at = own.list.findIndex((each) => each.id === (renaming?.id ?? removing?.id));
      gone = at < 0 ? undefined : { id: own.list[at]!.id, at };
      renaming = undefined;
      removing = undefined;
      refusal = undefined;
      toast.show({ text: message, tone: 'danger' });
      await whiteboardTemplates.reread();
      return;
    }
    isReread = refusal.code === 'whiteboards.template_version_conflict';
    if (isReread) {
      await whiteboardTemplates.reread();
      const id = renaming?.id ?? removing?.id;
      const now = own.list.find((each) => each.id === id);
      if (renaming && now) { renaming = now; name = now.name; description = now.description; }
      if (removing && now) removing = now;
    }
  }

  async function rename() {
    const template = renaming;
    if (!template || !name.trim() || isBusy) return;
    isBusy = true;
    refusal = undefined;
    try {
      const changed = await whiteboardTemplates.change(template, { name: name.trim(), description: description.trim() });
      renaming = undefined;
      toast.show({ text: t('app.whiteboards.templates_renamed', { name: changed.name }), tone: 'success' });
    } catch (error) {
      await refused(error);
    } finally {
      isBusy = false;
    }
  }

  async function remove() {
    const template = removing;
    if (!template || isBusy) return;
    isBusy = true;
    refusal = undefined;
    try {
      await whiteboardTemplates.remove(template);
      gone = { id: template.id, at: own.list.findIndex((each) => each.id === template.id) };
      removing = undefined;
      toast.show({ text: t('app.whiteboards.templates_removed', { name: template.name }), tone: 'success' });
    } catch (error) {
      await refused(error);
    } finally {
      isBusy = false;
    }
  }

  const nameError = $derived(refusal?.fields.get('/name') ?? (refusal?.code === 'whiteboards.template_name_taken' ? refusal.message : undefined));
  const descriptionError = $derived(refusal?.fields.get('/description'));
</script>

{#if own.list.length === 0}
  <p class="none" tabindex="-1" bind:this={none}>{t('app.whiteboards.templates_none')}</p>
{:else}
  <ul class="templates" aria-label={t('app.whiteboards.templates_own')} bind:this={list}>
    {#each own.list as each (each.id)}
      <li data-workspace-template={each.id}>
        <span class="what">
          <span class="name">{each.name}</span>
          <span class="meta">{madeBy(each)}</span>
        </span>
        {#if mayShape}
          <span class="acts">
            <Button tone="subtle" size="sm" aria-label={t('app.whiteboards.templates_rename_named', { name: each.name })} onclick={() => startRenaming(each)}>{t('app.whiteboards.templates_rename')}</Button>
            <Button tone="danger" size="sm" aria-label={t('app.whiteboards.templates_remove_named', { name: each.name })} onclick={() => { refusal = undefined; removing = each; }}>{t('app.whiteboards.templates_remove')}</Button>
          </span>
        {/if}
      </li>
    {/each}
  </ul>
{/if}

{#if renaming}
  <Dialog size="s" isOpen onClose={() => (renaming = undefined)} title={t('app.whiteboards.templates_rename_title')} dismissLabel={t('app.links.cancel')}
    primary={{ label: t('app.whiteboards.templates_rename'), onclick: () => void rename(), isBusy, disabledReason: name.trim() ? undefined : t('app.whiteboards.save_template_needs_name') }}>
    <form class="form" onsubmit={(event) => { event.preventDefault(); void rename(); }}>
      <Input label={t('app.whiteboards.save_template_name')} bind:value={name} maxlength={120} isRequired error={nameError} />
      <Textarea label={t('app.whiteboards.save_template_description')} bind:value={description} maxlength={500} rows={3} error={descriptionError} />
      {#if refusal && !nameError && !descriptionError}<div role="alert"><FailureNote problem={refusal} />{#if isReread}<p class="body">{t('app.whiteboards.templates_reread')}</p>{/if}</div>{/if}
    </form>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (renaming = undefined)}>{t('app.links.cancel')}</Button>
    {/snippet}
  </Dialog>
{/if}

{#if removing}
  <Dialog size="s" isOpen isAlert onClose={() => (removing = undefined)} title={t('app.whiteboards.templates_remove_title', { name: removing.name })}
    primary={{ label: t('app.whiteboards.templates_remove'), tone: 'danger', onclick: () => void remove(), isBusy }}>
    <p class="body">{t('app.whiteboards.templates_remove_body')}</p>
    {#if refusal}<div role="alert"><FailureNote problem={refusal} />{#if isReread}<p class="body">{t('app.whiteboards.templates_reread')}</p>{/if}</div>{/if}
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (removing = undefined)}>{t('app.links.cancel')}</Button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .none, .body { margin: 0; color: var(--text-secondary); }
  .templates { display: grid; margin: 0; padding: 0; list-style: none; }
  .templates li { display: flex; align-items: center; gap: var(--sp-150); padding-block: var(--sp-100); }
  .templates li + li { border-block-start: var(--bw-hairline) solid var(--border-subtle); }
  .what { display: grid; flex: 1; min-inline-size: 0; }
  .name { overflow: hidden; font-weight: var(--fw-medium); text-overflow: ellipsis; white-space: nowrap; }
  .meta { color: var(--text-secondary); font-size: var(--fs-075); }
  .acts { display: flex; flex: none; gap: var(--sp-050); }
  .form { display: grid; gap: var(--sp-200); margin: 0; }
</style>
