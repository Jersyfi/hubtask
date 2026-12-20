<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Help and shortcuts* (UC-WRK-27 check 3, ux-inventory.md §E1): every keyboard shortcut, read
  // from the one list (`lib/shortcuts.ts`), and the tour, which was a row of the account group of
  // its own. `?` opens it, and so do the account group and the palette. *Getting help* comes first:
  // the details a support request needs, copied in one press (user-experience.md §5.8).

  import { untrack } from 'svelte';
  import { Button, Dialog, Kbd, Stack } from '@hubtask/design-system/components';

  import { accounts } from '../data/accounts.svelte.ts';
  import { actor } from '../data/account.svelte.ts';
  import { manifest } from '../data/capabilities.svelte.ts';
  import { people } from '../data/people.svelte.ts';
  import { mayReadWorkspace } from '../data/capability.svelte.ts';
  import { workspace } from '../data/workspace.svelte.ts';
  import { BOARD_SHORTCUTS, SHORTCUTS, keyNameCode, type BoardPlace, type Scope, type Shortcut } from '../shortcuts.ts';
  import { recentReferences, supportDetails } from '../support.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { toast } from './toasts.svelte.ts';
  import { productOf } from '../navigation.ts';

  interface Props {
    isOpen: boolean;
    /** Starts the tour again, once this has closed. */
    ontour: () => void;
    /** The product whose home is open, whose own tour is offered beside (user-experience.md §3.4). */
    product?: string;
    onproducttour?: (module: string) => void;
  }

  let { isOpen = $bindable(false), ontour, product, onproducttour }: Props = $props();
  const productRow = $derived(product ? productOf(product) : undefined);

  const SCOPES: readonly Scope[] = ['everywhere', 'palette', 'list', 'selection'];
  /**
   * The board's keys under the places they act, in the columns the `keys` scene draws them (W-12):
   * the tools and the board, the chosen objects, the writing field and the frames pane. The dialog is an L (the
   * dialog ladder ends there), too narrow for three: two stand side by side where two fit, the
   * third under the first, and one under another below that.
   */
  const COLUMNS: readonly (readonly BoardPlace[])[] = [['tools', 'board'], ['chosen', 'cell', 'find'], ['writing', 'frames', 'presenting']];
  /** A line under a place's heading, where the scene draws one. */
  const PLACE_NOTE: Partial<Record<BoardPlace, string>> = { tools: 'app.shortcuts.board_c_note', writing: 'app.shortcuts.board_writing_note' };

  // Where this workspace's people ask and read, set by the workspace or the installation above it;
  // a contact is a page or an address to write to.
  const support = $derived(manifest.value?.legal?.support_url);
  const docs = $derived(manifest.value?.legal?.docs_url);
  const supportWord = $derived(support?.startsWith('mailto:') ? support.slice('mailto:'.length) : support);

  // The workspace's short name, read while the dialog is open where the reader may read it; any
  // other reader copies a dash.
  $effect(() => {
    if (!isOpen || mayReadWorkspace() !== true) return;
    return untrack(() => workspace.open());
  });

  // Who administers this workspace: its owners and administrators, by name, a few at most - a
  // person to ask. A group holding the role is not a person, so it is left out.
  const ADMINISTRATORS_SHOWN = 3;
  $effect(() => {
    if (!isOpen) return;
    return untrack(() => people.openScope({ scopeType: 'TENANT' }));
  });
  const administrators = $derived(isOpen
    ? [...new Set(people.along({})
      .filter((each) => each.scope_type === 'TENANT' && (each.role === 'OWNER' || each.role === 'ADMIN') && each.account_id)
      .map((each) => each.account_id as string))]
    : []);
  $effect(() => accounts.resolve(administrators));
  const administratorNames = $derived(administrators
    .map((id) => accounts.nameOf(id))
    .filter((name): name is string => !!name)
    .slice(0, ADMINISTRATORS_SHOWN));

  function copyDetails() {
    const text = supportDetails({
      version: manifest.value?.product_version,
      workspace: workspace.workspace?.slug,
      route: `${location.pathname}${location.search}`,
      references: recentReferences(),
      labels: {
        version: t('app.help.detail_version'),
        workspace: t('app.help.detail_workspace'),
        route: t('app.help.detail_route'),
        references: t('app.help.detail_references'),
      },
    });
    void navigator.clipboard
      .writeText(text)
      .then(() => toast.show({ text: t('app.help.copied'), tone: 'success' }))
      .catch(() => {
        // A clipboard the browser refuses is said nowhere: the dialog stays, and so does the button.
      });
  }

  /** A key as drawn, its name in the reader's language where it is a word. */
  function keyName(key: string): string {
    const code = keyNameCode(key);
    return code ? t(code) : key;
  }

  function takeTour() {
    isOpen = false;
    // After the dialog has returned focus: the tour's first step takes it from there.
    queueMicrotask(ontour);
  }

  function takeProductTour(module: string) {
    isOpen = false;
    queueMicrotask(() => onproducttour?.(module));
  }
</script>

{#snippet list(shortcuts: readonly Shortcut[], isKeyByKey = false)}
  <dl class="list">
    {#each shortcuts as shortcut (shortcut.id)}
      <div class="row">
        <dt>{t(shortcut.code)}</dt>
        <dd>
          {#each shortcut.drawn as keys, index (keys)}
            {#if index > 0}<span class="or">{t('app.shortcuts.or')}</span>{/if}
            {#if isKeyByKey}
              <!-- The board's ways are drawn a key at a time, as the `keys` scene draws them. -->
              <span class="way">{#each keys.split(' ') as key, at (at)}<Kbd>{keyName(key)}</Kbd>{/each}</span>
            {:else}
              <Kbd>{keys}</Kbd>
            {/if}
          {/each}
        </dd>
      </div>
    {/each}
  </dl>
{/snippet}

<Dialog size="l" title={t('app.help.label')} dismissLabel={t('app.palette.close')} bind:isOpen>
  <Stack gap="300">
    <section aria-labelledby="help-support">
      <h3 class="group" id="help-support">{t('app.help.support_title')}</h3>
      <Stack gap="100">
        <p class="body">{t(support ? 'app.help.support_body_contact' : 'app.help.support_body')}</p>
        {#if support || docs || administratorNames.length > 0}
          <dl class="contacts" data-help-contacts>
            {#if administratorNames.length > 0}
              <div data-help-administrators>
                <dt>{t('app.help.administered_by')}</dt>
                <dd>{new Intl.ListFormat(messages.locale, { type: 'conjunction' }).format(administratorNames)}{administrators.length > ADMINISTRATORS_SHOWN ? ` ${t('app.help.and_more', { count: String(administrators.length - ADMINISTRATORS_SHOWN) })}` : ''}</dd>
              </div>
            {/if}
            {#if support}
              <div><dt>{t('app.help.support_contact')}</dt><dd><a href={support} target="_blank" rel="noopener">{supportWord}</a></dd></div>
            {/if}
            {#if docs}
              <div><dt>{t('app.help.documentation')}</dt><dd><a href={docs} target="_blank" rel="noopener">{docs}</a></dd></div>
            {/if}
          </dl>
        {/if}
        <div><Button icon="copy" onclick={copyDetails}>{t('app.help.copy_details')}</Button></div>
      </Stack>
    </section>
    {#each SCOPES as scope (scope)}
      <section aria-labelledby={`shortcuts-${scope}`}>
        <h3 class="group" id={`shortcuts-${scope}`}>{t(`app.shortcuts.group.${scope}`)}</h3>
        {@render list(SHORTCUTS.filter((each) => each.scope === scope))}
      </section>
    {/each}
    <section aria-labelledby="shortcuts-board" data-help-board>
      <h3 class="board" id="shortcuts-board">{t('app.shortcuts.group.board')}</h3>
      <div class="places">
        {#each COLUMNS as column, index (index)}
          <div class="column">
            {#each column as place (place)}
              <section aria-labelledby={`shortcuts-board-${place}`}>
                <h4 class="group" id={`shortcuts-board-${place}`}>{t(`app.shortcuts.place.${place}`)}</h4>
                {#if PLACE_NOTE[place]}<p class="body note">{t(PLACE_NOTE[place])}</p>{/if}
                {@render list(BOARD_SHORTCUTS.filter((each) => each.place === place), true)}
              </section>
            {/each}
          </div>
        {/each}
      </div>
      <p class="body without" data-help-without-key>{t('app.shortcuts.board_without_key')}</p>
    </section>
    <div class="tours">
      <!-- *again* only once the account took it: a newcomer starts it here first. -->
      <Button icon="compass" onclick={takeTour}>{t(actor.account?.onboarding_completed_at ? 'app.help.tour_again' : 'app.help.tour')}</Button>
      {#if productRow && onproducttour}
        <Button icon="compass" data-product-tour={productRow.module} onclick={() => takeProductTour(productRow.module)}>
          {t('app.product_tour.start', { product: t(productRow.code) })}
        </Button>
      {/if}
    </div>
  </Stack>
</Dialog>

<style>
  .tours { display: flex; flex-wrap: wrap; gap: var(--sp-100); }
  .board { margin: 0 0 var(--sp-150); font-size: var(--fs-200); font-weight: var(--fw-semibold); }
  /* At most two columns, each at least a third of an L dialog: two where the width holds two, one
     under another below that, as on a phone. */
  .places {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, max(calc(var(--layout-dialog-l) / 3), calc((100% - var(--sp-300)) / 2))), 1fr));
    gap: var(--sp-300);
    align-items: start;
  }
  /* Each row sized by itself, as the scene draws it; a long way to press wraps rather than
     squeezing what it does. */
  .places .list { display: block; }
  .places .row { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-200); border-block-start: var(--bw-hairline) solid var(--border-subtle); }
  .places .row:first-child { border-block-start: 0; }
  .places dt, .places dd { border-block-start: 0; }
  .places dt { flex: 1 1 auto; min-inline-size: var(--sp-1000); padding-inline-end: 0; }
  .places dd { flex: 0 1 auto; flex-wrap: wrap; white-space: normal; }
  .column { display: grid; gap: var(--sp-300); }
  .way { display: inline-flex; gap: var(--sp-025); white-space: nowrap; }
  .without { margin-block-start: var(--sp-300); font-size: var(--fs-075); }
  .note { margin-block-end: var(--sp-100); }
  .group {
    margin: 0 0 var(--sp-050);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
    color: var(--text-secondary);
  }

  /* Two columns that hold: what it does at the start, wrapping where it must; the keys at the end,
     never broken across lines, so every key of the dialog stands on one edge. */
  .list { margin: 0; display: grid; grid-template-columns: minmax(0, 1fr) auto; }

  .row { display: contents; }

  dt,
  dd {
    padding-block: var(--sp-100);
    border-block-start: var(--bw-hairline) solid var(--border-subtle);
  }

  .row:first-child > dt,
  .row:first-child > dd { border-block-start: 0; }

  dt { margin: 0; padding-inline-end: var(--sp-300); color: var(--text-primary); font-size: var(--fs-100); }

  dd {
    margin: 0;
    display: inline-flex;
    align-items: center;
    justify-content: end;
    gap: var(--sp-050);
    white-space: nowrap;
  }

  .or { color: var(--text-subtle); font-size: var(--fs-075); }

  .body { margin: 0; color: var(--text-secondary); font-size: var(--fs-100); }

  .contacts { margin: 0; display: grid; gap: var(--sp-050); font-size: var(--fs-100); }
  .contacts > div { display: flex; flex-wrap: wrap; gap: var(--sp-100); }
  /* Not the shortcut rows' cells above: no rule between them, and an address may wrap. */
  .contacts dt,
  .contacts dd { display: block; padding: 0; border: 0; white-space: normal; }
  .contacts dt { color: var(--text-secondary); }
  .contacts dd { margin: 0; overflow-wrap: anywhere; }

</style>
