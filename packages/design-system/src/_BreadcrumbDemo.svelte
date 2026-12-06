<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Breadcrumb from './Breadcrumb.svelte';
  import ProductTile from './ProductTile.svelte';
  import type { Crumb } from './structure.ts';
  import Stack from './Stack.svelte';

  const { mode = 'six' }: { mode?: 'three' | 'six' | 'twelve' | 'long' | 'marks' } = $props();

  // A hub, a collection and the levels of a product team's ladder (scene #s7).
  const three: Crumb[] = [
    { id: 'hub', label: 'Mobile app', href: '/hubs/mobile' },
    { id: 'collection', label: 'App development', href: '/collections/app' },
    { id: 'epic', label: 'Checkout redesign' },
  ];
  const six: Crumb[] = [
    { id: 'hub', label: 'Mobile app', href: '/hubs/mobile' },
    { id: 'collection', label: 'App development', href: '/collections/app' },
    { id: 'initiative', label: 'Faster checkout everywhere', href: '/items/initiative' },
    { id: 'epic', label: 'Checkout redesign', href: '/items/epic' },
    { id: 'story', label: 'Pay with a saved card', href: '/items/story' },
    { id: 'subtask', label: 'Store the card token safely' },
  ];
  // A phase nesting in itself, twelve deep under its collection (L-3): fourteen crumbs.
  const twelve: Crumb[] = [
    { id: 'hub', label: 'Office move', href: '/hubs/office' },
    { id: 'collection', label: 'Move plan', href: '/collections/plan' },
    ...Array.from({ length: 11 }, (_, index) => ({ id: `phase-${index + 1}`, label: `Phase ${index + 1}`, href: `/items/phase-${index + 1}` })),
    { id: 'activity', label: 'Label the crates by room' },
  ];

  // Scene #s7's trail into a story: the hub's tile before the hub, the epic's level tile before
  // the epic.
  const marked: Crumb[] = [
    { id: 'hub', label: 'Mobile app', href: '/hubs/mobile' },
    { id: 'collection', label: 'App development', href: '/collections/app' },
    { id: 'epic', label: 'Checkout redesign', href: '/items/epic' },
    { id: 'story', label: 'Pay with a saved card' },
  ];

  // German, and every label at its longest: rule 4's growth applied to the component whose whole
  // job is to fit a path into one line.
  const long: Crumb[] = [
    { id: 'hub', label: 'Privater Arbeitsbereich', href: '/hubs/private' },
    { id: 'collection', label: 'Wohnungssanierung 2026', href: '/collections/renovation' },
    { id: 'task', label: 'Küchenumbau und Elektroinstallation', href: '/items/kitchen' },
    { id: 'package', label: 'Elektroarbeiten', href: '/items/electrics' },
    { id: 'activity', label: 'Steckdose am Fenster versetzen lassen', href: '/items/socket' },
    { id: 'step', label: 'Dose setzen und anschließen' },
  ];
</script>

{#snippet markOf(crumb: Crumb)}
  {#if crumb.id === 'hub'}<ProductTile icon="house" color="orange" size="sm" />
  {:else if crumb.id === 'epic'}<ProductTile icon="zap" color="violet" size="sm" />{/if}
{/snippet}

<Stack gap="200">
  {#if mode === 'marks'}
    <Breadcrumb label="Where you are" trail={marked} expandLabel="Show the levels in between" mark={markOf} />
  {:else if mode === 'three'}
    <Breadcrumb label="Where you are" trail={three} expandLabel="Show the levels in between" />
  {:else if mode === 'twelve'}
    <Breadcrumb label="Where you are" trail={twelve} expandLabel="Show the levels in between" />
  {:else if mode === 'long'}
    <Breadcrumb label="Wo Sie sind" trail={long} expandLabel="Zwischenebenen anzeigen" />
  {:else}
    <Breadcrumb label="Where you are" trail={six} expandLabel="Show the levels in between" />
  {/if}
</Stack>
