<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The phone's top bar (the navigation concept §9): on a tab's root the avatar, the title and the
  // marks; deeper *‹ the level above*, the title, ☆ and ⋯. The same drawing as `BrowseStack`'s bar,
  // drawn by the frame because every screen of the phone is a step of a stack - the Browse steps
  // and the places they open - and because the frame's one live region says each change.
  import type { Snippet } from 'svelte';

  import { Icon, IconButton, Menu } from '@hubtask/design-system/components';

  import type { Star } from '@hubtask/sync-engine';

  import { isStarred } from '../data/stars.ts';
  import { stars } from '../data/stars.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';
  import type { PageMenu, PageNote } from './page.svelte.ts';

  interface Props {
    label: string;
    title?: string;
    /** *‹ the level above*: its name and what pressing it does. Absent on a root. */
    back?: { readonly label: string; readonly path: string };
    onback?: (path: string) => void;
    /** The place's ☆, where it has one. */
    star?: { readonly kind: Star['kind']; readonly id: string; readonly name: string };
    menu?: PageMenu;
    /** Under the title: the page's state, a glyph and a word (a board's saving state). */
    note?: PageNote;
    /** On a root: the avatar before the title. */
    account?: Snippet;
    /** On a root: the marks after it. */
    marks?: Snippet;
    /** Deeper: the connection mark, which says offline on every screen. */
    connection?: Snippet;
  }

  const { label, title, back, onback, star, menu, note, account, marks, connection }: Props = $props();
  const starred = $derived(star ? isStarred(stars.all, star.kind, star.id) : false);
</script>

<header class="bar" aria-label={label} data-phone-bar>
  <div class="start">
    {#if back}
      <a class="back" href={back.path} data-back onclick={(event) => { if (!onback) return; event.preventDefault(); onback(back.path); }}>
        <Icon name="chevron-left" size="sm" />
        <span class="back-word">{back.label}</span>
      </a>
    {:else if account}
      {@render account()}
    {/if}
  </div>
  <!-- Named only once the screen has named itself, so that "the bar's title" is never empty. -->
  {#if title && note}
    <span class="titled">
      <span class="title" data-bar="title">{title}</span>
      <span class="note" data-bar="note">{#if note.icon}<Icon name={note.icon} size="sm" />{/if}{note.text}</span>
    </span>
  {:else if title}<span class="title" data-bar="title">{title}</span>{:else}<span class="title"></span>{/if}
  <div class="end">
    {#if back}
      {#if connection}{@render connection()}{/if}
      {#if star}
        <span class="star" data-starred={starred ? '' : undefined}>
          <IconButton icon="star" label={t(starred ? 'app.nav.unstar' : 'app.nav.star', { name: star.name })} aria-pressed={starred} onclick={() => void stars.toggle(star.kind, star.id)} />
        </span>
      {/if}
    {:else if marks}
      {@render marks()}
    {/if}
    {#if menu}
      <span class="page-menu" data-bar="menu">
        <!-- Not anchored: on a phone the page's menu is a sheet from the foot, as every menu of the page is (D-1). -->
        <Menu label={menu.label} items={menu.items} placement={{ side: 'block-end', align: 'end' }} onselect={menu.onselect}>
          {#snippet trigger(props)}
            <IconButton icon="ellipsis" label={menu.label} data-opener={menu.opener} {...props} />
          {/snippet}
        </Menu>
      </span>
    {/if}
  </div>
</header>

<style>
  /* Sticky at the top like the wider bar, under the system's own bar where a phone has one. */
  .bar {
    position: sticky;
    inset-block-start: 0;
    z-index: var(--z-sticky);
    display: grid;
    /* The title takes what is left between the way up and the buttons, never their room: the way
       up keeps two thumbs' width (its words give way), the end its buttons. */
    grid-template-columns: minmax(calc(var(--layout-target) * 2), 1fr) minmax(0, auto) minmax(min-content, 1fr);
    align-items: center;
    gap: var(--sp-050);
    min-block-size: var(--layout-appbar-height);
    padding: env(safe-area-inset-top, 0) calc(var(--sp-100) + env(safe-area-inset-right, 0)) 0 calc(var(--sp-100) + env(safe-area-inset-left, 0));
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
    background: var(--bg-surface);
  }

  .start { display: flex; align-items: center; min-inline-size: 0; }
  .end { display: flex; align-items: center; justify-content: flex-end; min-inline-size: 0; }

  /* Every control of the bar a thumb's size (§9: 44 px), the marks' included. */
  .bar :global(button) { min-inline-size: var(--layout-nav-touchrow); min-block-size: var(--layout-nav-touchrow); }
  /* An icon button is a touch target of its own size elsewhere; in the bar it is the bar's (G2). */
  .bar :global(.icon-button) { inline-size: var(--layout-nav-touchrow); block-size: var(--layout-nav-touchrow); }

  .title {
    overflow: hidden;
    font-family: var(--font-ui);
    font-size: var(--fs-100);
    font-weight: var(--fw-semibold);
    text-align: center;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* A title with its state under it: both centred, the state quieter and smaller. */
  .titled { display: grid; justify-items: center; min-inline-size: 0; }
  .titled .title { max-inline-size: 100%; }
  .note { display: inline-flex; align-items: center; gap: var(--sp-050); max-inline-size: 100%; overflow: hidden; color: var(--text-secondary); font-size: var(--fs-075); white-space: nowrap; text-overflow: ellipsis; }
  .note :global(.icon) { flex: none; }

  /* The way up: as tall as a thumb needs, its words giving way first. */
  .back {
    display: flex;
    align-items: center;
    /* Its words give way, never its press: at least a thumb's width (§7). */
    min-inline-size: var(--layout-target);
    min-block-size: var(--layout-nav-touchrow);
    padding-inline-end: var(--sp-050);
    color: var(--text-brand);
    font-weight: var(--fw-medium);
    text-decoration: none;
  }

  .back :global(.icon) { flex: none; inline-size: var(--fs-300); block-size: var(--fs-300); }

  .back-word { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  .back:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); border-radius: var(--r-sm); }

  .star, .page-menu { display: inline-flex; }
  .star[data-starred] :global(button) { color: var(--accent-star); }
  .star[data-starred] :global(svg) { fill: currentColor; }
</style>
