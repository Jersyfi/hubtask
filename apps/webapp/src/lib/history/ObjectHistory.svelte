<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *History* of an object that keeps none of its own (concept §7.3): a goal, a dashboard, a
  // sprint, a release, a time record, a post's settings. Opened from the object's ⋯; a panel at
  // the side beside the object, a sheet on a phone. The history is read only while it is open.
  import { Drawer, Sheet } from '@hubtask/design-system/components';

  import { viewport } from '../frame/viewport.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';
  import ObjectHistoryFeed from './ObjectHistoryFeed.svelte';
  import type { HistoryKind } from './objecthistory.ts';

  interface Props {
    kind: HistoryKind;
    id: string;
    /** The object's name, for the history's label. */
    name: string;
    /** The heading; *History* where not given. */
    title?: string;
    isOpen?: boolean;
    /** Another object a step names, by the name this screen knows: a hub, a kind of work, an entry. */
    nameOf?: (field: string, value: string) => string | undefined;
  }

  let { kind, id, name, title, isOpen = $bindable(false), nameOf = () => undefined }: Props = $props();
  const heading = $derived(title ?? t('app.history.title'));
</script>

{#snippet feed()}
  {#if isOpen}{#key id}<ObjectHistoryFeed {kind} {id} {name} {nameOf} />{/key}{/if}
{/snippet}

{#if viewport.isCompact}
  <Sheet bind:isOpen title={heading} closeLabel={t('app.dismiss')} grabLabel={t('app.dismiss')}>{@render feed()}</Sheet>
{:else}
  <Drawer bind:isOpen edge="inline-end" title={heading} dismissLabel={t('app.dismiss')}>{@render feed()}</Drawer>
{/if}
