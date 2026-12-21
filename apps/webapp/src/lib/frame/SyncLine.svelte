<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The frame's **one mark** about the copy and the server (ADR-0063 decision 5):
  // `SyncStatus` in the app bar, fed by the stream's state `live` already reads and by
  // `engine.queue()` through `queue`. Every word it shows is
  // resolved here, and the moments go through the formats of `lib/i18n`. The conflict a refused
  // change may carry opens the resolver, which is the one write this line can lead to - an
  // ordinary PATCH of the notes, performed by `notes.rewrite`.
  //
  // What it does **not** carry is the manifest that could not be read. That moved to `NoticeMark`
  // (ADR-0065 decision 4): it is a statement about the application rather than about this copy's
  // changes, and - the half that decides it - this line is drawn only with a session, while the
  // manifest is read before anybody signs in. A retry behind a mark that is not on the screen is
  // no retry.

  import { ConflictResolver, SyncStatus, type Connection, type RefusedChange } from '@hubtask/design-system/components';

  import { viewport } from './viewport.svelte.ts';

  import { engine } from '../data/engine.ts';
  import { live } from '../data/live.svelte.ts';
  import { queue, type ListedRefusal } from '../data/queue.svelte.ts';
  import RefusedDraft from './RefusedDraft.svelte';
  import { refusalActs } from '../data/queueplaces.ts';
  import { formatDateTime, formatRelative } from '../i18n/datetime.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { session } from '../session.svelte.ts';
  import { items } from '../data/items.svelte.ts';
  import { commentAddress } from '../data/comments.ts';

  $effect(() => {
    if (!session.isSignedIn) return;
    return queue.start();
  });

  // The mark's three words, from the store's four states: `off` is drawn by nobody - the line is
  // only rendered with a session - and `offline` is the device's own answer, which is what the
  // struck cloud of ADR-0063 decision 5 is for.
  // `paused` - the server up, the stream refused at its cap - draws the reconnecting mark and says
  // what it is.
  const connection = $derived<Connection>(
    live.state === 'live' ? 'connected' : live.state === 'reconnecting' || live.state === 'paused' ? 'reconnecting' : 'offline',
  );
  const connectionLabel = $derived(live.state === 'paused' ? t('app.sync.paused') : t(`app.sync.${connection}`));

  /** When the copy last synchronised: the store's position, read once per change of the queue. */
  let syncedAt = $state<number | undefined>(undefined);
  $effect(() => {
    void queue.count;
    void live.state;
    void engine.storage?.get<{ at: number }>('meta', 'position').then((position) => {
      syncedAt = position?.at;
    });
  });

  /** The refused change opened as a draft (user-experience.md §5.11), where one is open. */
  let drafting = $state<ListedRefusal | undefined>(undefined);
  let isDraftOpen = $state(false);

  /** The kept files being sent again: each button shows that it works until the row leaves. */
  let sending = $state<ReadonlySet<string>>(new Set());
  const sendAgain = async (id: string): Promise<void> => {
    if (sending.has(id)) return;
    sending = new Set([...sending, id]);
    try {
      await queue.sendFileAgain(id);
    } finally {
      sending = new Set([...sending].filter((each) => each !== id));
    }
  };

  // The acts on a refused change (`refusalActs`): a file kept for a full workspace is sent again or
  // dismissed, a change that kept its mutation opens as a draft, any other is dismissed.
  const refused = $derived<readonly RefusedChange[]>(
    queue.refused.map((change) => {
      const { resolve } = refusalActs(change.record, change.href);
      return {
        id: change.id,
        what: change.what,
        where: change.where,
        reason: change.reason,
        href: change.href,
        ...(resolve === 'send_again'
          ? { resolveLabel: t('app.sync.send_again'), onResolve: () => void sendAgain(change.id), isResolving: sending.has(change.id), dismissible: true }
          : resolve === 'open_as_draft'
          ? {
              resolveLabel: t('app.sync.open_as_draft'),
              onResolve: () => {
                drafting = change;
                isDraftOpen = true;
              },
            }
          : {}),
      };
    }),
  );

  /** A conflict on the notes, shown from the list: the entry, and both versions. */
  let resolving = $state<{ itemId: string; conflictId: string; mine: string; theirs: string; preservedCommentId?: string } | undefined>(undefined);
  let isResolverOpen = $state(false);

  const conflicts = $derived<readonly RefusedChange[]>(
    queue.conflicts.filter((conflict) => conflict.field === 'notes').map((conflict) => ({
      id: `conflict-${conflict.id}`,
      what: t('app.sync.what.patch.notes'),
      where: items.find(conflict.itemId)?.title ?? t('app.sync.what.patch.notes'),
      reason: t('app.sync.conflict.strip'),
      href: `/items/${conflict.itemId}`,
      resolveLabel: t('app.sync.conflict.show'),
      onResolve: () => {
        resolving = {
          itemId: conflict.itemId,
          conflictId: conflict.id,
          mine: String(conflict.mine ?? ''),
          theirs: String(conflict.theirs ?? ''),
          preservedCommentId: conflict.preservedCommentId,
        };
        isResolverOpen = true;
      },
    })),
  );

  /**
   * The surface's heading: the most pressing of the six states the concept draws - a conflict, a
   * refusal, offline, reconnecting, sending, all synchronised (design-system.md §11.6).
   */
  const heading = $derived.by((): { headline: string; tone: 'ok' | 'busy' | 'warn' | 'bad' } => {
    if (conflicts.length > 0) return { headline: t('app.sync.state.conflict', { count: conflicts.length }), tone: 'warn' };
    if (refused.length > 0) return { headline: t('app.sync.state.refused', { count: refused.length }), tone: 'bad' };
    if (connection === 'offline') return { headline: t('app.sync.state.offline'), tone: 'warn' };
    if (live.state === 'paused') return { headline: t('app.sync.state.paused'), tone: 'warn' };
    if (connection === 'reconnecting') return { headline: t('app.sync.state.reconnecting'), tone: 'warn' };
    if (queue.count > 0) return { headline: t('app.sync.state.busy'), tone: 'busy' };
    return { headline: t('app.sync.state.ok'), tone: 'ok' };
  });

  // Its link to the kept version closes the dialog without deciding, as the entry's strip does.
  let resolver = $state<HTMLElement | undefined>(undefined);
  let isFollowing = false;
  $effect(() => {
    const node = resolver;
    if (!node) return;
    const follow = (event: MouseEvent) => {
      if (!(event.target as Element | null)?.closest('a[href]')) return;
      isFollowing = true;
      isResolverOpen = false;
    };
    node.addEventListener('click', follow, true);
    return () => node.removeEventListener('click', follow, true);
  });

  function closed(): void {
    if (isFollowing) isFollowing = false;
    else void keep();
  }

  async function keep(): Promise<void> {
    isResolverOpen = false;
    if (resolving) await queue.dismissConflict(resolving.conflictId);
    resolving = undefined;
  }

  /** "Write mine again": an ordinary PATCH of the notes from the current version, nothing else. */
  async function rewrite(): Promise<void> {
    if (!resolving) return;
    const { itemId, conflictId, mine } = resolving;
    isResolverOpen = false;
    resolving = undefined;
    await items.rewriteNotes(itemId, mine);
    await queue.dismissConflict(conflictId);
  }
</script>

{#if session.isSignedIn}
  <SyncStatus
    {connection}
    {connectionLabel}
    headline={heading.headline}
    tone={heading.tone}
    onRetry={() => void engine.push()}
    retryLabel={t('app.sync.retry')}
    openLabel={t('app.sync.open')}
    pendingCount={queue.count}
    pendingLabel={queue.count > 0 ? t('app.sync.pending', { count: queue.count }) : undefined}
    oldestLabel={queue.oldestAt !== undefined ? t('app.sync.oldest', { moment: formatRelative(new Date(queue.oldestAt).toISOString(), messages.locale) }) : undefined}
    syncedLabel={syncedAt !== undefined ? t('app.sync.synced', { moment: formatDateTime(new Date(syncedAt).toISOString(), messages.locale) }) : undefined}
    queued={queue.queued}
    refused={[...conflicts, ...refused]}
    listLabel={t('app.sync.panel')}
    emptyLabel={t('app.sync.empty')}
    dismissLabel={t('app.sync.dismiss')}
    onDismiss={(id) => (id.startsWith('conflict-') ? queue.dismissConflict(id.slice('conflict-'.length)) : queue.dismiss(id))}
    isSheet={viewport.isCompact}
  />
  {#if drafting}<RefusedDraft refusal={drafting} bind:isOpen={isDraftOpen} />{/if}
  {#if resolving}
    <div class="resolver" bind:this={resolver}>
    <ConflictResolver
      bind:isOpen={isResolverOpen}
      title={t('app.sync.conflict.title')}
      fieldLabel={t('app.sync.conflict.field')}
      theirs={resolving.theirs}
      theirsLabel={t('app.sync.conflict.theirs')}
      mine={resolving.mine}
      mineLabel={t('app.sync.conflict.mine')}
      preservedHref={resolving.preservedCommentId ? commentAddress(resolving.itemId, resolving.preservedCommentId) : undefined}
      preservedLabel={resolving.preservedCommentId ? t('app.sync.conflict.preserved') : undefined}
      keepLabel={t('app.sync.conflict.keep')}
      rewriteLabel={t('app.sync.conflict.rewrite')}
      dismissLabel={t('app.workspace.cancel')}
      onKeep={closed}
      onRewrite={rewrite}
    />
    </div>
  {/if}
{/if}

<style>
  /* Only a hook for the link's click; it draws nothing of its own. */
  .resolver { display: contents; }
</style>
