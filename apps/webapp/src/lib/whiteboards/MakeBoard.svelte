<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The new board's sheet where the board does not stand yet - a template card pressed on the
  // home or in *Contents*, or *Create* outside a hub (`specification-client.md` §12.1): its answer
  // makes the board and opens it.
  import { toast } from '../frame/toasts.svelte.ts';
  import { messages, naming } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import NewBoard from './chrome/NewBoard.svelte';
  import { makeBoard } from './make.ts';
  import { boardDay, type Start } from './starts.ts';

  interface Props {
    isOpen?: boolean;
    chosen?: Start;
    hubs: readonly { readonly id: string; readonly label: string }[];
    parentPageId?: string;
    onnavigate: (path: string) => void;
  }

  let { isOpen = $bindable(true), chosen = $bindable('BLANK'), hubs, parentPageId, onnavigate }: Props = $props();

  let hubId = $state('');
  // The empty card names the board as it will be stored (`make.ts`), not in the interface's words.
  let isBusy = $state(false);

  async function make(run: () => Promise<string>) {
    if (isBusy) return;
    isBusy = true;
    try {
      const path = await run();
      isOpen = false;
      onnavigate(path);
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    } finally {
      isBusy = false;
    }
  }
</script>

<NewBoard bind:isOpen bind:chosen bind:hubId {hubs} {isBusy} blankName={naming.t('app.whiteboards.default_name', { day: boardDay(new Date(), naming.locale) })}
  onuse={(start, hub, name) => void make(() => makeBoard(hub, start, { parentPageId, templateName: name }))}
  onempty={(hub) => void make(() => makeBoard(hub, 'BLANK', { parentPageId, then: 'name' }))}
  onimport={(hub) => void make(() => makeBoard(hub, 'BLANK', { parentPageId, then: 'import' }))} />
