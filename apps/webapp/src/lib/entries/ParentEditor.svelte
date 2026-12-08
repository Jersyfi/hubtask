<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The pencil beside a parent in another place (scene #s7): the field keeps the chip as #s7
  // draws it, a link to the parent, and the pencil opens the same editor an entry without a
  // parent opens from *More fields* - where the parent is removed.

  import type { Snippet } from 'svelte';

  import { Drawer, IconButton, Popover } from '@hubtask/design-system/components';

  import { viewport } from '../frame/viewport.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';

  interface Props {
    /** The control's name: "Change the parent of …". */
    label: string;
    /** The editor's title. */
    title: string;
    children: Snippet;
  }

  const { label, title, children }: Props = $props();

  let isOpen = $state(false);
</script>

{#if viewport.isCompact}
  <IconButton icon="pencil" {label} size="sm" aria-haspopup="dialog" aria-expanded={isOpen} onclick={() => (isOpen = true)} />
  <Drawer bind:isOpen edge="block-end" {title} dismissLabel={t('app.dismiss')}>{@render children()}</Drawer>
{:else}
  <Popover label={title} bind:isOpen placement={{ side: 'block-end', align: 'end' }}>
    {#snippet trigger(props)}<IconButton icon="pencil" {label} size="sm" {...props} />{/snippet}
    {@render children()}
  </Popover>
{/if}
