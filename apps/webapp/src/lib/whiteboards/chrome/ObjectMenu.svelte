<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The object's menu (the concept's §6.2): opened by a right click, a long press or Shift+F10 at
  // the point, it holds the acts of the bar and of its ⋯ in one list, each with its key.
  import { ContextMenu } from '@hubtask/design-system/components';
  import { isKnownKind } from '@hubtask/whiteboard';

  import { t } from '../../i18n/i18n.svelte.ts';
  import { actsOf, runAct, waitingOnce } from '../objectacts.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store, room }: { store: BoardStore; room: HTMLElement | null } = $props();
  const chosen = $derived(store.chosen);
  // Before the live document arrives the reason stands once, as the menu's first row, and the acts
  // that would change the board are disabled without a line each (§3).
  const items = $derived(store.menu ? waitingOnce(actsOf(store, store.menu), store.connectingReason) : []);
  const label = $derived(store.selected.length > 1
    ? t('app.whiteboards.several', { count: String(store.selected.length) })
    : t(`app.whiteboards.kind_${chosen && isKnownKind(chosen.kind) ? chosen.kind.toLowerCase() : 'unknown'}`));
</script>

<ContextMenu {label} {items} point={store.menu?.at ?? { x: 0, y: 0 }} isByKeyboard={!!store.menu?.isByKeyboard} isOpen={!!store.menu && store.writable && store.selected.length > 0} {room}
  onselect={(id) => runAct(store, id)} onClose={() => (store.menu = undefined)} />

<style>
  /* An act that waits for the live document says so in the menu's first row alone. */
  :global([data-context-menu] [aria-disabled='true'] > .reason:empty) { display: none; }
</style>
