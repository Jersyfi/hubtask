<script lang="ts" module>
  import { template, type Element, type TemplateName } from '@hubtask/whiteboard';

  /** A template's objects centred on the board's origin, in the reader's words. */
  export function startElements(name: TemplateName, words: (key: string) => string, newId: () => string): Element[] {
    return template(name, { at: { x: 0, y: 0 }, words, newId });
  }
</script>

<script lang="ts">
  // The board templates (user-experience.md §5.2, `specification-client.md` §12.3) in two looks:
  // the workspace's own first, then the shipped ones (`specification.md` §7.1). As a gallery: radios
  // drawn as `ChoiceCards` with their drawings, and nothing lands until the dialog's own act
  // (SC 3.2.2). As tiles (the home and *Contents*): each card is one button whose press is the act.

  import { ChoiceCards, type ChoiceCardGroup } from '@hubtask/design-system/components';
  import { TEMPLATES } from '@hubtask/whiteboard';

  import { t } from '../i18n/i18n.svelte.ts';
  import BoardThumb from './BoardThumb.svelte';
  import { ownTemplates } from './ownTemplates.svelte.ts';
  import { isNewStart, shippedOf, workspaceIdOf, workspaceStart, type Start } from './starts.ts';

  interface Props {
    chosen?: Start;
    /** Whether *Blank* is offered: a new board, not a template put on one already drawn. */
    withBlank?: boolean;
    /** The cards offered, in this order, where not every one is (the home's row). */
    only?: readonly Start[];
    look?: 'gallery' | 'tiles';
    /** A press of a tile starts from it. */
    onpick?: (choice: Start, name: string) => void;
  }

  let { chosen = $bindable('BLANK'), withBlank = true, only, look = 'gallery', onpick }: Props = $props();

  const own = ownTemplates();
  const offered = $derived<readonly Start[]>(only ?? [...(withBlank ? ['BLANK' as const] : []), ...own.list.map((each) => workspaceStart(each.id)), ...TEMPLATES]);
  let counter = 0;
  const previewId = () => `preview-${++counter}`;
  const previews = $derived(
    new Map(offered.map((each) => {
      const name = shippedOf(each);
      return [each, name ? startElements(name, (key) => t(`app.whiteboards.word_${key}`), previewId) : []] as const;
    })),
  );
  const objectsOf = (each: Start) => {
    const id = workspaceIdOf(each);
    return id ? own.drawnOf(id) : (previews.get(each) ?? []);
  };
  const nameOf = (each: Start) => {
    const id = workspaceIdOf(each);
    if (id) return own.list.find((one) => one.id === id)?.name ?? '';
    return t(`app.whiteboards.start_${each.toLowerCase()}`);
  };
  const hintOf = (each: Start) => {
    const id = workspaceIdOf(each);
    if (id) return own.list.find((one) => one.id === id)?.description || undefined;
    return t(`app.whiteboards.start_${each.toLowerCase()}_hint`);
  };
  const card = (each: Start) => ({ value: each, label: nameOf(each), summary: hintOf(each), isBlank: each === 'BLANK', chips: isNewStart(each) ? [t('app.whiteboards.new_chip')] : undefined });
  // The gallery's two groups, as the new board's sheet draws them; blank stands first.
  const groups = $derived<ChoiceCardGroup[]>([
    { label: t('app.whiteboards.new_group_workspace', { count: String(own.list.length) }), options: offered.filter((each) => each === 'BLANK' ? own.list.length > 0 : workspaceIdOf(each) !== undefined).map(card) },
    { label: t('app.whiteboards.new_group_shipped', { count: String(TEMPLATES.length) }), options: offered.filter((each) => each === 'BLANK' ? own.list.length === 0 : shippedOf(each) !== undefined).map(card) },
  ].filter((group) => group.options.length > 0));
</script>

{#if look === 'tiles'}
  <ul class="tiles" class:row={only !== undefined} aria-label={t('app.whiteboards.templates')}>
    {#each offered as each (each)}
      {@const objects = objectsOf(each)}
      {@const hint = hintOf(each)}
      <li data-board-start={each}>
        <button type="button" class="tile" aria-pressed={onpick ? undefined : chosen === each} onclick={() => { chosen = each; onpick?.(each, nameOf(each)); }}>
          <span class="preview" aria-hidden="true">{#if objects.length > 0}<BoardThumb elements={objects} />{/if}</span>
          <span class="name">{nameOf(each)}{#if isNewStart(each)} <span class="chip">{t('app.whiteboards.new_chip')}</span>{/if}</span>
          {#if only === undefined && hint}<span class="hint">{hint}</span>{/if}
        </button>
      </li>
    {/each}
  </ul>
{:else}
  <ChoiceCards
    label={t('app.whiteboards.templates')}
    isLabelHidden
    mark="tick"
    layout="grid"
    {groups}
    bind:value={() => chosen, (next) => (chosen = next as Start)}
  >
    {#snippet picture(value)}
      {@const objects = objectsOf(value as Start)}
      {#if objects.length > 0}<BoardThumb elements={objects} />{/if}
    {/snippet}
  </ChoiceCards>
{/if}

<style>
  .tiles {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, calc(var(--sp-1600) * 1.4)), 1fr));
    gap: var(--sp-150);
    margin: 0;
    padding: 0;
    list-style: none;
  }
    .tile {
    display: grid;
    grid-template-rows: auto auto 1fr;
    align-content: start;
    gap: var(--sp-025);
    inline-size: 100%;
    block-size: 100%;
    padding: var(--sp-100);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: pointer;
    transition: border-color var(--motion-state-duration) var(--motion-state-easing), box-shadow var(--motion-state-duration) var(--motion-state-easing);
  }
  .tile:hover { border-color: var(--border-default); box-shadow: var(--shadow-raised); }
  .tile[aria-pressed='true'] { border-color: var(--accent-primary); box-shadow: 0 0 0 var(--bw-hairline) var(--accent-primary); }
  .tile:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--bw-ring); }
  .preview {
    display: block;
    block-size: var(--sp-1000);
    margin-block-end: var(--sp-100);
    padding: var(--sp-050);
    border-radius: var(--r-md);
    background: var(--bg-surface-sunken);
    overflow: hidden;
  }
  .name { font-weight: var(--fw-semibold); }
  .chip { padding-inline: var(--sp-050); border-radius: var(--r-sm); background: var(--accent-primary-subtle); color: var(--accent-primary); font-size: var(--fs-075); font-weight: var(--fw-medium); }
  .hint { color: var(--text-secondary); font-size: var(--fs-075); }
</style>
