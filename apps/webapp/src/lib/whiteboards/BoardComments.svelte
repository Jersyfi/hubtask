<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A board's comments beside the canvas (UC-CNV-09, scene comments): the open or the resolved
  // threads, those naming the reader alone if asked, each headed by what it is pinned to. The thread
  // open shows its replies and its verbs; another counts its replies and opens on a press. Whoever
  // may draw replies and resolves; only its author rewrites a comment in place or takes it back. A
  // reader reads them and writes none. A new thread is written at the pane's foot (`CommentComposer`).

  import { tick, untrack } from 'svelte';
  import { Avatar, Button, Icon, IconButton, Inline, Stack, Textarea, ViewSwitcher } from '@hubtask/design-system/components';
  import type { WhiteboardComment } from '@hubtask/sync-engine';
  import type { ElementKind } from '@hubtask/whiteboard';

  import PersonPicker from '../people/PersonPicker.svelte';
  import { actor } from '../data/account.svelte.ts';
  import { accounts } from '../data/accounts.svelte.ts';
  import { commentParts, mentionWord, mentionsBack, namesMe, peopleNamed, rewritable, threadsOf, whiteboards } from '../data/whiteboards.svelte.ts';
  import type { Named } from '../data/whiteboards.ts';
  import { toast } from '../frame/toasts.svelte.ts';
  import { formatDateTime, formatRelative } from '../i18n/datetime.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import FailureState from '../frame/FailureState.svelte';
  import { renderProblem, type RenderedProblem } from '../problem.ts';
  import { kindIcon } from './import/kinds.ts';

  interface Props {
    boardId: string;
    writable: boolean;
    comments: readonly WhiteboardComment[];
    /** What a thread is pinned to: an object's kind and words, or nothing for a place. */
    at: (comment: WhiteboardComment) => { kind: ElementKind; words: string } | undefined;
    /** The thread opened from its pin on the canvas. */
    open: string | undefined;
    withResolved: boolean;
    /** The thread the board's address asked for is not among them. */
    isGone: boolean;
    /** The comments' read failed, in words, said as a list that could not be read, with *Try again*. */
    failed?: RenderedProblem;
    onretry?: () => void;
    onshow: (comment: WhiteboardComment) => void;
  }

  let { boardId, writable, comments, at, open = $bindable(), withResolved = $bindable(), isGone = $bindable(), failed, onretry, onshow }: Props = $props();

  const me = $derived(actor.account?.id);
  /** Only the threads that name the reader. */
  let isOnlyMine = $state(false);
  const all = $derived(threadsOf(comments, true));
  const counts = $derived({ open: all.filter((each) => !each.thread.resolved).length, done: all.filter((each) => each.thread.resolved).length });
  const threads = $derived(all.filter(({ thread, replies }) =>
    thread.resolved === withResolved && (!isOnlyMine || (me !== undefined && namesMe([thread, ...replies], me)))));
  let replyTo = $state<string | undefined>(undefined);
  let replyDraft = $state('');
  let namingReply = $state('');
  /** The people chosen into the reply, shown as @Name and sent as their address, as a rewrite is. */
  let replyNamed = $state<Named[]>([]);
  /** The comment its author rewrites in place, its words with each person as @Name, and who it names (UC-CNV-09 check 7). */
  let rewriting = $state<{ id: string; named: Named[] } | undefined>(undefined);
  let rewriteDraft = $state('');
  let namingRewrite = $state('');

  $effect(() => {
    const ids = [...comments.map((each) => each.author_id), ...peopleNamed(comments)];
    untrack(() => accounts.resolve(ids));
  });

  $effect(() => {
    const person = namingReply;
    if (!person) return;
    untrack(() => {
      // The field shows a word for a person this device cannot name yet; the comment stores no name
      // for them, so each reader's app words it in its own language.
      const name = accounts.nameOf(person) || t('app.people.unnamed');
      replyDraft = `${replyDraft}${replyDraft && !replyDraft.endsWith(' ') ? ' ' : ''}@${name} `;
      replyNamed = [...replyNamed.filter((each) => each.person !== person), { person, name, stored: accounts.nameOf(person) ?? '' }];
      namingReply = '';
    });
  });

  // A person chosen into a rewrite joins those it names; the server tells only the people it adds.
  $effect(() => {
    const person = namingRewrite;
    if (!person) return;
    untrack(() => {
      const name = accounts.nameOf(person) || t('app.people.unnamed');
      rewriteDraft = `${rewriteDraft}${rewriteDraft && !rewriteDraft.endsWith(' ') ? ' ' : ''}@${name} `;
      if (rewriting) rewriting = { ...rewriting, named: [...rewriting.named.filter((each) => each.person !== person), { person, name, stored: accounts.nameOf(person) ?? '' }] };
      namingRewrite = '';
    });
  });

  async function act(run: () => Promise<unknown>): Promise<boolean> {
    try {
      await run();
      return true;
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
      return false;
    }
  }

  async function reply(thread: WhiteboardComment) {
    if (replyDraft.trim() === '') return;
    if (await act(() => whiteboards.addComment(boardId, { body: mentionsBack(replyDraft.trim(), replyNamed), parent_id: thread.id }))) {
      replyNamed = [];
      replyTo = undefined;
      replyDraft = '';
    }
  }

  function startRewrite(comment: WhiteboardComment) {
    const { words, named } = rewritable(comment.body, mentioned);
    rewriting = { id: comment.id, named };
    rewriteDraft = words;
  }

  async function rewrite(comment: WhiteboardComment) {
    const body = mentionsBack(rewriteDraft.trim(), rewriting?.named ?? []);
    if (body === '') return;
    if (body === comment.body.trim() || await act(() => whiteboards.changeComment(comment, { body }))) await stopRewrite(comment.id);
  }

  /** The field gives way to the comment; the focus goes back to *Edit*, which opened it. */
  async function stopRewrite(id: string) {
    rewriting = undefined;
    rewriteDraft = '';
    await tick();
    document.querySelector<HTMLElement>(`[data-board-comment="${id}"] button[data-board-rewrite-open]`)?.focus();
  }

  /** The words selected when a press on a thread began: a press that ends a new selection opens nothing. */
  let selectedAtPress = '';
  function selectedByPress(): boolean {
    const now = getSelection();
    return !!now && !now.isCollapsed && now.toString() !== selectedAtPress;
  }

  function show(thread: WhiteboardComment) {
    open = thread.id;
    isGone = false;
    onshow(thread);
  }

  /** A kind in words; one from a newer Hubtask as such. */
  const kindName = (kind: string) => (messages.has(`app.whiteboards.kind_${kind.toLowerCase()}`) ? t(`app.whiteboards.kind_${kind.toLowerCase()}`) : t('app.whiteboards.kind_unknown'));

  /** A stored mention in this reader's words. */
  const mentioned = (person: string, stored: string) => mentionWord((each) => accounts.nameOf(each), t('app.people.unnamed'))(person, stored);
  /** A person by their name, for their face; `nameOf` says "You" of the reader. */
  const personOf = (id: string | null) => (id ? (accounts.nameOf(id) ?? t('app.people.unnamed')) : t('app.people.unnamed'));
  const nameOf = (id: string | null) => (id && id === me ? t('app.whiteboards.comment_you') : personOf(id));
</script>

<!-- Scene comments: *Open · 3 | Resolved · 5* as the segmented control - no counts while the read
     has failed -, *Only to me* beside it; a
     thread a card headed by what it is pinned to, the open one ringed. -->
<Stack gap="150">
  <Inline gap="100" align="center" justify="between">
    <ViewSwitcher label={t('app.whiteboards.comments_shown')}
      views={failed
        ? [{ id: 'open', label: t('app.whiteboards.comments_open_plain') }, { id: 'done', label: t('app.whiteboards.comments_done_plain') }]
        : [{ id: 'open', label: t('app.whiteboards.comments_open_count', { count: String(counts.open) }) }, { id: 'done', label: t('app.whiteboards.comments_done_count', { count: String(counts.done) }) }]}
      selected={withResolved ? 'done' : 'open'} onselect={(id) => (withResolved = id === 'done')} />
    <Button size="sm" tone="subtle" icon="at-sign" aria-pressed={isOnlyMine} onclick={() => (isOnlyMine = !isOnlyMine)}>{t('app.whiteboards.comments_to_me')}</Button>
  </Inline>
  {#if failed}<FailureState problem={failed} onRetry={onretry} />{/if}
  {#if isGone}<p class="quiet gone" data-board-thread-gone>{t('app.comments.address_gone')}</p>{/if}
  <ol class="threads" aria-label={t('app.whiteboards.comments_list')}>
    {#each threads as { thread, replies } (thread.id)}
      {@const isOpen = open === thread.id}
      {@const pinned = at(thread)}
      <!-- A press anywhere on a folded thread opens it, but on a control inside or at the end of a
           text selection; the keys open it by its head. -->
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
      <li class="thread" class:open={isOpen} class:resolved={thread.resolved} data-board-thread={thread.id}
        onpointerdown={() => (selectedAtPress = getSelection()?.toString() ?? '')}
        onclick={isOpen ? undefined : (event) => { if (!(event.target instanceof Element && event.target.closest('a, button, input, textarea')) && !selectedByPress()) show(thread); }}>
        <button type="button" class="at" aria-expanded={isOpen} onclick={() => show(thread)}>
          <Icon name={(pinned && kindIcon(pinned.kind)) || 'message-circle'} size="sm" />
          <span>{pinned ? (pinned.words ? t('app.whiteboards.comment_at_words', { words: pinned.words }) : kindName(pinned.kind)) : t('app.whiteboards.comment_at_place')}</span>
        </button>
        {#each isOpen ? [thread, ...replies] : [thread] as comment (comment.id)}
          <div class="comment" data-board-comment={comment.id}>
            <Avatar name={personOf(comment.author_id)} size="sm" />
            <div class="body">
              <p class="meta"><strong class="name">{nameOf(comment.author_id)}</strong> · <span title={formatDateTime(comment.created_at, messages.locale)}>{formatRelative(comment.created_at, messages.locale)}</span>{#if comment.edited_at && !comment.deleted}{' · '}<span title={formatDateTime(comment.edited_at, messages.locale)}>{t('app.whiteboards.comment_edited')}</span>{/if}</p>
              {#if rewriting?.id === comment.id}
                <!-- The author's field takes the comment's place, *Cancel* and *Save* under it (scene comments). -->
                <Stack gap="050">
                  <Textarea label={t('app.whiteboards.comment_rewrite')} isLabelHidden rows={3} bind:value={rewriteDraft} data-board-rewrite />
                  <PersonPicker label={t('app.whiteboards.comment_name')} noneLabel={t('app.person_picker.choose')} bind:value={namingRewrite} />
                  <Inline gap="050" justify="end">
                    <Button size="sm" tone="subtle" onclick={() => void stopRewrite(comment.id)}>{t('app.links.cancel')}</Button>
                    <Button size="sm" tone="primary" disabledReason={rewriteDraft.trim() === '' ? t('app.whiteboards.comment_needs_words') : undefined} onclick={() => void rewrite(comment)}>{t('app.whiteboards.comment_save')}</Button>
                  </Inline>
                </Stack>
              {:else}
                <p class="text">
                  {#if comment.deleted}
                    {t('app.whiteboards.comment_removed')}
                  {:else}
                    {#each commentParts(comment.body) as part, i (i)}
                      {#if 'person' in part}<span class="person">@{mentioned(part.person, part.name)}</span>{:else}{part.text}{/if}
                    {/each}
                  {/if}
                </p>
              {/if}
            </div>
            {#if isOpen && comment.author_id === me && !comment.deleted && writable && rewriting?.id !== comment.id}
              <span class="own">
                <IconButton size="sm" tone="subtle" icon="pencil" label={t('app.whiteboards.comment_rewrite')} onclick={() => startRewrite(comment)} data-board-rewrite-open />
                <IconButton size="sm" tone="subtle" icon="trash" label={t('app.whiteboards.comment_delete')} onclick={() => act(() => whiteboards.deleteComment(comment))} />
              </span>
            {/if}
          </div>
        {/each}
        {#if !isOpen && replies.length > 0}
          <button type="button" class="replies" onclick={() => show(thread)}>{t('app.whiteboards.comment_replies', { count: replies.length })}</button>
        {/if}
        {#if isOpen && writable && !thread.deleted}
          <div class="verbs">
            <Button size="sm" tone="subtle" onclick={() => { replyTo = thread.id; replyDraft = ''; replyNamed = []; }}>{t('app.whiteboards.comment_reply')}</Button>
            <Button size="sm" tone="subtle" icon={thread.resolved ? 'rotate-ccw' : 'check'} onclick={() => act(() => whiteboards.changeComment(thread, { resolved: !thread.resolved }))}>
              {thread.resolved ? t('app.whiteboards.comment_reopen') : t('app.whiteboards.comment_resolve')}
            </Button>
          </div>
        {/if}
        {#if isOpen && replyTo === thread.id}
          <Stack gap="050">
            <Textarea label={t('app.whiteboards.comment_reply')} isLabelHidden rows={2} bind:value={replyDraft} />
            <PersonPicker label={t('app.whiteboards.comment_name')} noneLabel={t('app.person_picker.choose')} bind:value={namingReply} />
            <Inline gap="050" justify="end">
              <Button size="sm" tone="subtle" onclick={() => (replyTo = undefined)}>{t('app.links.cancel')}</Button>
              <Button size="sm" tone="primary" disabledReason={replyDraft.trim() === '' ? t('app.whiteboards.comment_needs_words') : undefined} onclick={() => void reply(thread)}>{t('app.whiteboards.comment_send')}</Button>
            </Inline>
          </Stack>
        {/if}
      </li>
    {:else}
      <!-- A failed read is no empty board: its failure stands above, alone. -->
      {#if !failed}<li class="quiet none">{isOnlyMine ? t('app.whiteboards.no_comments_to_me') : withResolved ? t('app.whiteboards.no_comments_done') : counts.done > 0 ? t('app.whiteboards.no_comments_open') : t('app.whiteboards.no_comments')}</li>{/if}
    {/each}
  </ol>
</Stack>

<style>
  .quiet { margin: 0; color: var(--text-secondary); }
  .gone { font-size: var(--fs-090); }
  .none { padding: var(--sp-200) 0; text-align: center; font-size: var(--fs-090); }
  .threads { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-150); }
  .thread { display: grid; gap: var(--sp-100); padding: var(--sp-150); border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-lg); background: var(--bg-surface); }
  .thread:not(.open) { cursor: pointer; }
  .thread.open { border-color: var(--accent-primary); box-shadow: 0 0 0 var(--bw-hairline) var(--accent-primary); }
  .thread.resolved .text { color: var(--text-secondary); }
  .at, .replies { justify-self: start; display: inline-flex; align-items: center; gap: var(--sp-050); margin: 0; padding: 0; border: 0; background: none; font: inherit; font-size: var(--fs-075); cursor: pointer; }
  .at { color: var(--text-secondary); text-align: start; }
  .at:hover { color: var(--text-primary); }
  .replies { color: var(--text-brand); font-weight: var(--fw-semibold); }
  .at:focus-visible, .replies:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--bw-ring); border-radius: var(--r-sm); }
  .comment { display: grid; grid-template-columns: auto 1fr auto; align-items: start; gap: var(--sp-100); }
  .body { display: grid; gap: var(--sp-025); min-inline-size: 0; }
  .meta { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .name { color: var(--text-primary); font-weight: var(--fw-semibold); }
  .text { margin: 0; font-size: var(--fs-090); white-space: pre-wrap; overflow-wrap: anywhere; }
  /* A chip stays whole on its line where its name fits one. */
  .person { display: inline-block; max-inline-size: 100%; padding: 0 var(--sp-025); border-radius: var(--r-sm); background: var(--accent-primary-subtle); color: var(--text-brand); font-weight: var(--fw-semibold); }
  .own { display: flex; gap: var(--sp-025); }
  .verbs { display: flex; flex-wrap: wrap; gap: var(--sp-025); margin-inline-start: calc(-1 * var(--sp-050)); }
</style>
