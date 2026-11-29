<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The island of steps at the foot's start: undo and redo, each with its keys in its tooltip;
  // redo under Insert on a phone. A step that cannot be taken says why instead of hiding.
  import { CanvasIsland, IconButton, Tooltip } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import { command } from '../commands.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const steps = $derived(viewport.isCompact ? [command('history.undo')] : [command('history.undo'), command('history.redo')]);
</script>

<CanvasIsland corner="bottom-start" class="island bottom-left" label={t('app.whiteboards.history_steps')}>
  {#each steps as step (step.id)}
    {@const reason = step.reason?.(store)}
    {#if reason}
      <IconButton size="sm" icon={step.icon} tone="subtle" label={t(step.label)} aria-keyshortcuts={step.aria} disabledReason={t(reason)} />
    {:else}
      <Tooltip text={t(step.label)} keys={step.keys}>
        <IconButton size="sm" icon={step.icon} tone="subtle" label={t(step.label)} aria-keyshortcuts={step.aria} onclick={() => step.run(store)} />
      </Tooltip>
    {/if}
  {/each}
</CanvasIsland>
