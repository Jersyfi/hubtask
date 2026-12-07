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
  // A workspace template's line names who made it (scene home 4); `query` narrows the cards to
  // those whose name or line holds the words (scene templates 1).

  import { untrack } from 'svelte';
  import { ChoiceCards, type ChoiceCardGroup } from '@hubtask/design-system/components';
  import { TEMPLATES } from '@hubtask/whiteboard';

  import { accounts } from '../data/accounts.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';
  import BoardThumb from './BoardThumb.svelte';
  import { ownTemplates } from './ownTemplates.svelte.ts';
  import { heldChoice, isNewStart, shippedOf, templateMatches, workspaceIdOf, workspaceStart, type Start } from './starts.ts';

  interface Props {
    chosen?: Start;
    /** Whether *Blank* is offered: a new board, not a template put on one already drawn. */
    withBlank?: boolean;
    /** The cards offered, in this order, where not every one is (the home's row). */
    only?: readonly Start[];
    look?: 'gallery' | 'tiles';
    /** A press of a tile starts from it. */
    onpick?: (choice: Start, name: string) => void;
    /** The words the person searches by; none offers every card. */
    query?: string;
    /** Where the workspace's templates are managed: a link at the head of their group. */
    manage?: { label: string; href: string };
    /** What the chosen card puts: its name, its frames and its objects (the gallery's footer); none while it is hidden. */
    summary?: { name: string; frames: number; objects: number };
    /** The name an empty board gets, drawn on *Empty*'s card as the new board's sheet draws it. */
    blankName?: string;
  }

  let { chosen = $bindable('BLANK'), withBlank = true, only, look = 'gallery', onpick, query = '', manage, summary = $bindable(), blankName }: Props = $props();

  // Only the cards drawn are read whole (`offered` below); a gallery is a dialog's, which offers the list as it stands now.
  const own = ownTemplates({ drawn: () => offered.map(workspaceIdOf).filter((id): id is string => id !== undefined), fresh: untrack(() => look) === 'gallery' });
  const all = $derived<readonly Start[]>(only ?? [...(withBlank ? ['BLANK' as const] : []), ...own.list.map((each) => workspaceStart(each.id)), ...TEMPLATES]);
  $effect(() => {
    const ids = own.list.map((each) => each.created_by).filter((id): id is string => !!id);
    untrack(() => accounts.resolve(ids));
  });
  let counter = 0;
  const previewId = () => `preview-${++counter}`;
  const previews = $derived(
    new Map(all.map((each) => {
      const name = shippedOf(each);
      return [each, name ? startElements(name, (key) => t(`app.whiteboards.word_${key}`), previewId) : []] as const;
    })),
  );
  const objectsOf = (each: Start) => {
    const id = workspaceIdOf(each);
    return id ? own.drawnOf(id) : (previews.get(each) ?? []);
  };
  // *Empty* in the new board's sheet's words (`chrome/NewBoard.svelte`).
  const nameOf = (each: Start) => {
    const id = workspaceIdOf(each);
    if (id) return own.list.find((one) => one.id === id)?.name ?? '';
    if (each === 'BLANK') return t('app.whiteboards.new_blank');
    return t(`app.whiteboards.start_${each.toLowerCase()}`);
  };
  const hintOf = (each: Start) => {
    if (each === 'BLANK') return blankName ? t('app.whiteboards.new_blank_named', { name: blankName }) : undefined;
    const id = workspaceIdOf(each);
    const one = id ? own.list.find((template) => template.id === id) : undefined;
    if (one) return [accounts.nameOf(one.created_by), one.description].filter(Boolean).join(' · ') || undefined;
    if (id) return undefined;
    return t(`app.whiteboards.start_${each.toLowerCase()}_hint`);
  };
  const offered = $derived(all.filter((each) => each === 'BLANK' || templateMatches(query, nameOf(each), hintOf(each))));
  // A chosen card gone without a search is no choice either: the gallery holds the first one offered,
  // once the workspace's list is read, as the new board's sheet does.
  $effect(() => {
    if (look !== 'gallery' || !own.isReady) return;
    const held = heldChoice(chosen, offered, query);
    if (held !== chosen) untrack(() => (chosen = held));
  });
  // A card the search hides is no choice: nothing is summed up, so nothing is offered to be put.
  $effect(() => {
    const objects = objectsOf(chosen);
    const id = workspaceIdOf(chosen);
    const count = id && objects.length === 0 ? (own.list.find((one) => one.id === id)?.element_count ?? 0) : objects.length;
    summary = chosen === 'BLANK' || !offered.includes(chosen) ? undefined : { name: nameOf(chosen), frames: objects.filter((e) => e.kind === 'FRAME').length, objects: count };
  });
  const card = (each: Start) => ({ value: each, label: nameOf(each), summary: hintOf(each), isBlank: each === 'BLANK', chips: isNewStart(each) ? [t('app.whiteboards.new_chip')] : undefined });
  // The gallery's two groups, as the new board's sheet draws them; blank stands first.
  // A group's head counts what it offers, the search's matches while one is typed.
  const ownOffered = $derived(offered.filter((each) => workspaceIdOf(each) !== undefined).length);
  const shippedOffered = $derived(offered.filter((each) => shippedOf(each) !== undefined).length);
  const groups = $derived<ChoiceCardGroup[]>([
    { label: t('app.whiteboards.new_group_workspace', { count: String(ownOffered) }), options: offered.filter((each) => each === 'BLANK' ? own.list.length > 0 : workspaceIdOf(each) !== undefined).map(card) },
    { label: t('app.whiteboards.new_group_shipped', { count: String(shippedOffered) }), options: offered.filter((each) => each === 'BLANK' ? own.list.length === 0 : shippedOf(each) !== undefined).map(card) },
  ].filter((group) => group.options.length > 0));
</script>

{#snippet tileList(starts: readonly Start[], label: string)}
  <ul class="tiles" class:row={only !== undefined} aria-label={label}>
    {#each starts as each (each)}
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
{/snippet}

{#snippet manageLink()}
  {#if manage}<a class="manage" href={manage.href} data-templates-manage>{manage.label}</a>{/if}
{/snippet}

{#if offered.length === 0}
  <p class="none" role="status">{t('app.whiteboards.templates_none_found', { query: query.trim() })}</p>
{:else if look === 'tiles' && only !== undefined}
  {@render tileList(offered, t('app.whiteboards.templates'))}
{:else if look === 'tiles'}
  <!-- The two groups with their heads, as the home's tab draws them (scene home 4). -->
  {#each groups as group, i (group.label)}
    <section class="group" aria-label={group.label}>
      <div class="head">
        <h2 class="group-label">{group.label}</h2>
        {#if i === 0 && own.list.length > 0}{@render manageLink()}{/if}
      </div>
      {@render tileList(group.options.map((option) => option.value as Start), group.label)}
    </section>
  {/each}
{:else}
  {#if own.list.length > 0}<div class="manage-row">{@render manageLink()}</div>{/if}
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
  .group { display: grid; gap: var(--sp-100); }
  .group + .group { margin-block-start: var(--sp-300); }
  .head { display: flex; align-items: baseline; justify-content: space-between; gap: var(--sp-150); }
  .group-label { margin: 0; color: var(--text-subtle); font-size: var(--fs-065); font-weight: var(--fw-semibold); text-transform: uppercase; }
  .manage, .none { font-size: var(--fs-075); }
  .none { margin: 0; color: var(--text-secondary); }
  .manage-row { display: flex; justify-content: flex-end; }
  .chip { padding-inline: var(--sp-050); border-radius: var(--r-sm); background: var(--accent-primary-subtle); color: var(--accent-primary); font-size: var(--fs-075); font-weight: var(--fw-medium); }
  .hint { color: var(--text-secondary); font-size: var(--fs-075); }
</style>
