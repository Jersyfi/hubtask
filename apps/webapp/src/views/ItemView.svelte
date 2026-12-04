<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One entry, at the address the board and the search results already linked to: its head, the
  // whole subtree under it, its details beside its text, and its history (ADR-0061 decision 4).
  //
  // The head is the entry itself - the completion checkbox, the title and the notes edited in
  // place, the set values as chips. In place means an input that looks like text until it has
  // focus, the same `PATCH`, the same announcement and the same conflict path. **There is one
  // way to edit and it is where the field is shown** (ADR-0063 decision 9): the head's three
  // fields in place, every other field a details row that opens its own editor, and no "edit"
  // form writing the same three a second time. The subtree is `EntryList` with a root
  // (design-system.md §11.8); comments and activity are tabs. Two columns from `expanded`, one below.
  //
  // **The history is the point of this screen**, and the rule that shapes it is
  // `domain-model.md` §3.5: the server stores `item.completed` and sends
  // `activity.item_completed`, and the client renders it. Nothing here writes a verb; the
  // catalogue does, and a code this client has never heard of still reads as words because
  // `messages.t` humanises an unknown code rather than printing a key — which is the normal state
  // of a client one release behind its server rather than an error.
  //
  // The **actor** is the one place this screen refuses to guess. The contract says of an activity
  // actor that "the label is not here: the account is one request away" — and for anybody but the
  // signed-in account, the name is resolved through `GET /accounts/{accountId}` and cached by
  // `lib/data/accounts.svelte.ts`. The reader is still "You", and an actor whose name did not
  // resolve is named by its kind.

  import LazyView from '../lib/frame/LazyView.svelte';
  import { tick, untrack, type Snippet } from 'svelte';

  import {
    ActivityFeed,
    Banner,
    Breadcrumb,
    Button,
    DetailPage,
    EmptyState,
    Icon,
    IconButton,
    LabelChip,
    LevelChip,
    LoadMore,
    FoldingSection,
    PriorityMark,
    JumpMarks,
    ObjectHead,
    ParentChip,
    PropertyRail,
    provideReasonGroup,
    ReadOnlyNotice,
    Select,
    Skeleton,
    Stack,
    Tabs,
    ViewSwitcher,
    type ActivityStep,
    type DeadlineChip,
    type IconName,
    type MenuItem,
    type RailSection,
    type ThreadEvent,
  } from '@hubtask/design-system/components';
  import FailureNote from '../lib/frame/FailureNote.svelte';
  import FailureState from '../lib/frame/FailureState.svelte';
  import { toast } from '../lib/frame/toasts.svelte.ts';
  import type { ActivityEntry, ActivityPage, CommentPage, MediaPage, ResourceState, Suggestion, SuggestionPage, WorkItem } from '@hubtask/sync-engine';

  import { actor } from '../lib/data/account.svelte.ts';
  import { accounts } from '../lib/data/accounts.svelte.ts';
  import {
    accountsNamedBy,
    actorCodes,
    changesOf,
    customFieldKeyOf,
    fieldCode,
    mediaNamedBy,
    namesInstant,
    namesMedia,
    namesPeople,
    lastChangeOf,
  } from '../lib/data/activity.ts';
  import { manifest } from '../lib/data/capabilities.svelte.ts';
  import { changeRefusalCode, declaresType, holds, mayDo, offerIn, roleOrder } from '../lib/data/capability.svelte.ts';
  import { containers } from '../lib/data/containers.svelte.ts';
  import { archivalOf } from '../lib/data/containers.ts';
  import { customFields } from '../lib/data/customfields.svelte.ts';
  import { groups } from '../lib/data/groups.svelte.ts';
  import { definitionsFor, fieldName, optionWord, valueText } from '../lib/data/customfields.ts';
  import { followsMatrix } from '../lib/servicedesk/priority.ts';
  import { hasForm, panelRows, triageKeys } from '../lib/data/entryforms.ts';
  import { droppedBy, entryTypes, entryTypesOffered, offeredTypes, typeOf, typesShown } from '../lib/data/entrytypes.svelte.ts';
  import { actsAsDesk } from '../lib/portal/portal.ts';
  import { myRequestPath } from '../lib/data/portal.svelte.ts';
  import { modules, modulesHere } from '../lib/data/modules.svelte.ts';
  import TypeDropsDialog from '../lib/entries/TypeDropsDialog.svelte';
  import type { EntryFormState, PortalRequestDetail, ValueProvenanceList } from '@hubtask/sync-engine';
  import { formatDecimal } from '../lib/i18n/number.ts';
  import { formatDuration } from '../lib/i18n/duration.ts';
  import { commentsPath } from '../lib/data/comments.svelte.ts';
  import { addressedComment } from '../lib/data/comments.ts';
  import { engine } from '../lib/data/engine.ts';
  import { entryEditOf, entryShown, inlineWriteOf, type EntryDraft, type EntryEdit, type TextField } from '../lib/data/edits.ts';
  import { items } from '../lib/data/items.svelte.ts';
  import { shapesFor, statusNamed, stepNamed, workflows } from '../lib/data/workflows.svelte.ts';
  import { labels } from '../lib/data/labels.svelte.ts';
  import { attachmentsPath, media } from '../lib/data/media.svelte.ts';
  import { coverImageIdOf } from '../lib/data/media.ts';
  import { pages } from '../lib/data/pages.svelte.ts';
  import { people } from '../lib/data/people.svelte.ts';
  import { reminders, series } from '../lib/data/reminders.svelte.ts';
  import { celebration } from '../lib/celebration.svelte.ts';
  import CelebrationSlot from '../lib/entries/CelebrationSlot.svelte';
  import EntryKudos from '../lib/entries/EntryKudos.svelte';
  import { kudosOffer } from '../lib/data/kudos.ts';
  import CustomFieldPanel from '../lib/entries/CustomFieldPanel.svelte';
  import DetailRow from '../lib/entries/DetailRow.svelte';
  import AmountPanel from '../lib/entries/AmountPanel.svelte';
  import EntryList from '../lib/entries/EntryList.svelte';
  import CaptureDialog from '../lib/capture/CaptureDialog.svelte';
  import LabelsPanel from '../lib/entries/LabelsPanel.svelte';
  import LinksSection from '../lib/entries/LinksSection.svelte';
  import AffectedCis from '../lib/entries/AffectedCis.svelte';
  import EntryApprovals from '../lib/servicedesk/EntryApprovals.svelte';
  import EntryDeadlines from '../lib/servicedesk/EntryDeadlines.svelte';
  import RequesterPanel from '../lib/servicedesk/RequesterPanel.svelte';
  import EntryProvenance from '../lib/entries/EntryProvenance.svelte';
  import EntryCode from '../lib/code/EntryCode.svelte';
  import EntryFiles from '../lib/files/EntryFiles.svelte';
  import EntryTimer from '../lib/time/EntryTimer.svelte';
  import EntryGoals from '../lib/goals/EntryGoals.svelte';
  import EntryStatus from '../lib/entries/EntryStatus.svelte';
  import MentionDialog from '../lib/entries/MentionDialog.svelte';
  import RichText, { type Format } from '../lib/entries/RichText.svelte';
  import ReplicaMark from '../lib/frame/ReplicaMark.svelte';
  import { page } from '../lib/frame/page.svelte.ts';
  import { recents } from '../lib/recents.svelte.ts';
  import { viewport } from '../lib/frame/viewport.svelte.ts';
  import { device } from '../lib/device.svelte.ts';
  import DuePanel from '../lib/entries/DuePanel.svelte';
  import LanguagePicker from '../lib/entries/LanguagePicker.svelte';
  import ConflictStrip from '../lib/entries/ConflictStrip.svelte';
  import MeanwhileDialog from '../lib/entries/MeanwhileDialog.svelte';
  import { leaveGuard } from '../lib/frame/leave.svelte.ts';
  import AiAsk from '../lib/entries/AiAsk.svelte';
  import AiPlace from '../lib/entries/AiPlace.svelte';
  import TranslatePanel from '../lib/entries/TranslatePanel.svelte';
  import { askOf, placeOf, type Ask, type Place } from '../lib/data/aiplaces.ts';
  import { buckets } from '../lib/data/buckets.svelte.ts';
  import { entryAsks } from '../lib/data/entryasks.svelte.ts';
  import { hasChoices, suggestionsPath } from '../lib/data/suggestions.ts';
  import AttachmentPanel from '../lib/media/AttachmentPanel.svelte';
  import { deviceStore } from '../lib/entries/layoutmemory.ts';
  import AssigneePanel from '../lib/people/AssigneePanel.svelte';
  import CommentPanel from '../lib/people/CommentPanel.svelte';
  import EntryActions from '../lib/entries/EntryActions.svelte';
  import { entryMenu as menuOfEntry } from '../lib/entries/entryMenu.ts';
  import { archivalOfItem } from '../lib/data/lifecycle.ts';
  import { activityPath, itemPath } from '../lib/data/item.svelte.ts';
  import { resource, resourceWhen } from '../lib/data/resource.svelte.ts';
  import { codeLinksPath } from '../lib/data/code.ts';
  import { aiFields, provenancePath } from '../lib/data/agents.ts';
  import { entrySlaPath } from '../lib/data/desk.svelte.ts';
  import { railSectionsOf } from '../lib/entries/railsections.ts';
  import { entryGoalsPath } from '../lib/data/goals.svelte.ts';
  import { entryApprovalsPath } from '../lib/data/approvals.svelte.ts';
  import { actor as signedIn } from '../lib/data/account.svelte.ts';
  import { formatDateTime, formatDue, formatDueShort, formatShortDay } from '../lib/i18n/datetime.ts';
  import { textLanguages } from '../lib/data/query.ts';
  import { ticketKeyOf } from '../lib/data/ticket.ts';
  import { announcer } from '../lib/announce.svelte.ts';
  import { entryParts } from '../lib/frame/parts.ts';
  import { labelTokens } from '@hubtask/design-system';
  import { levelRows } from '../lib/data/levelrows.svelte.ts';
  import { entryMark, levelColourIn, levelLooks, shapeIcon } from '../lib/entries/viewshow.ts';
  import { childLevelOf, childrenProgressOf, parentFieldOf } from '../lib/entries/parentfield.ts';
  import PartsList from '../lib/entries/PartsList.svelte';
  import ParentEditor from '../lib/entries/ParentEditor.svelte';
  import ParentPanel from '../lib/entries/ParentPanel.svelte';
  import { live } from '../lib/data/live.svelte.ts';
  import { withLevelNames } from '../lib/data/levels.ts';
  import { messages, t } from '../lib/i18n/i18n.svelte.ts';
  import { humanise } from '../lib/i18n/messages.ts';
  import { languageName } from '../lib/i18n/locale.ts';
  import { renderProblem, type RenderedProblem } from '../lib/problem.ts';
  import { actionsOfHead } from '../lib/palette/actions.ts';
  import { commands } from '../lib/palette/commands.svelte.ts';

  interface Props {
    id: string;
    /** Where the entry's parents lead. The view does not own the router. */
    onnavigate?: (path: string) => void;
    /**
     * Inside the detail pane beside a collection (ADR-0061 decision 4): the pane's head names
     * the entry, so no page head, no trail and no title for the bar; one column; the entry's
     * menu stands on its own. Everything else is the page's, unchanged.
     */
    isInPane?: boolean;
    /** Takes this address's place in the history: the right view for one link (PO-5). */
    onreplace?: (path: string) => void;
    /** The comment the address names (`?comment=`): the conversation opens on it. */
    comment?: string;
  }

  const { id, onnavigate, isInPane = false, onreplace, comment }: Props = $props();

  /** The head's primary act, from the status (E-23): the next step, or *Done* without a workflow. */
  let statusNext = $state<{ label: string; icon?: 'check' | 'arrow-right'; disabledReason?: string; onclick: () => void } | undefined>(undefined);
  /** A ticket's second act beside it: the step that waits for the requester (deskentry.d). */
  let statusSecond = $state<{ label: string; icon?: 'undo-2'; disabledReason?: string; onclick: () => void } | undefined>(undefined);
  /** The ticket's one deadline chip in the action bar (ET-6). */
  let deadlineChip = $state<DeadlineChip | undefined>(undefined);
  /** The sections a phone draws under the description instead of as a mark of their own. */
  const PHONE_FOLDED = { task: ['entry-parts', 'entry-links', 'entry-affected'], ticket: ['entry-links', 'entry-files'] } as const;
  /** The section the jump marks stand at; on a phone the one shown (§7). */
  let mark = $state('entry-description');



  // Read once, and `untrack` says the once is deliberate: `App.svelte` keys this view on the id,
  // so a different entry is a different component rather than the same one asking again. A
  // resource that followed the prop would be a second answer to which entry this screen is.
  const entry = resource<WorkItem>(untrack(() => itemPath(id, { withEstimate: true })));
  const history = resource<ActivityPage>(untrack(() => activityPath(id)));

  /** What the reader's last edit in place answered, held until a read of it lands (`entryShown`). */
  let written = $state<WorkItem | undefined>(undefined);
  const item = $derived(entryShown(entry.state.status === 'ready' ? entry.state.data : undefined, written));


  // The bar carries the title on a phone (ADR-0061 decision 2); on every width the head's `h1`
  // is read rather than drawn, because the title the reader sees is the field they edit it in.
  // An entry with a key gives the bar its key (task.m): the head already shows the whole title,
  // and a long one in the bar pushed the way back and the marks out of it.
  $effect(() => (isInPane ? undefined : page.entitle(ticketKey ?? item?.title)));
  $effect(() => (isInPane ? undefined : page.locate(item?.collection_id)));

  // What the overview's "what you had open" is built from. Noted when the entry has a title rather
  // than when the route resolved: a row naming an entry nothing could name yet would be a blank.
  // Not in the pane, where the reader is on the list beside it rather than on this.
  $effect(() => {
    if (isInPane || !item?.title) return;
    recents.note({ kind: 'item', id: item.id, title: item.title, placeId: item.collection_id, ...(ticketKey ? { key: ticketKey } : {}) });
  });

  /**
   * The entries above this one, nearest first, for the breadcrumb through the levels: a work
   * package's trail is hub › collection › task › work package, and from the bottom level the
   * trail is the way up. Each parent is one read, and the chain follows `parent_id` until it
   * meets the collection - three levels at most in this schema, and one more per level arc42
   * Q-03 adds, with no change here.
   */
  let ancestors = $state<WorkItem[]>([]);
  $effect(() => {
    const start = item?.parent_id ?? undefined;
    if (!start) {
      ancestors = [];
      return;
    }
    const stops: (() => void)[] = [];
    const chain: WorkItem[] = [];
    const followed = new Set<string>();
    const follow = (parentId: string) => {
      if (followed.has(parentId)) return;
      followed.add(parentId);
      stops.push(
        engine.subscribe<WorkItem>({ path: itemPath(parentId) }, (next) => {
          if (next.status !== 'ready') return;
          const at = chain.findIndex((each) => each.id === parentId);
          if (at >= 0) chain[at] = next.data;
          else chain.push(next.data);
          ancestors = [...chain];
          if (next.data.parent_id) follow(next.data.parent_id);
        }),
      );
    };
    untrack(() => follow(start));
    return () => {
      for (const stop of stops) stop();
    };
  });

  // The collection and its hub, read for the trail the way `ContainerView` reads its own: a deep
  // link to an entry may be the first thing this client asks for, and the levels are then not
  // loaded. `untrack` for the reason `WorkspaceNav` records.
  $effect(() => {
    const wanted = item?.collection_id;
    if (!wanted) return;
    return untrack(() => containers.openSingle(wanted));
  });
  // The hub's id as a derived string, so the effect below depends on the value and not on the
  // store: the read it starts writes the store, and an effect tracking that store would start
  // the read again on its own answer.
  const hubIdOfTrail = $derived(item ? containers.find(item.collection_id)?.parent_id ?? undefined : undefined);
  $effect(() => {
    const wanted = hubIdOfTrail;
    if (!wanted) return;
    return untrack(() => containers.openSingle(wanted));
  });
  const collection = $derived(item ? containers.find(item.collection_id) : undefined);
  /**
   * What the collection offers this entry (UC-WRK-23 check 4): its structure in force narrows the
   * installation's answers - a field it does not offer has no row, a level it does not offer no
   * subtree. What it hides stays stored (domain-model.md §2).
   */
  const offer = $derived(offerIn(collection?.structure?.settings));
  /**
   * Whether the collection, or the hub above it, is archived: then nothing in it can be changed
   * (I-C3). The entry's own archive freezes the entry alone, never its children.
   */
  const isCollectionArchived = $derived(collection !== undefined && archivalOf(collection) !== 'active');
  const hub = $derived(collection?.parent_id ? containers.find(collection.parent_id) : undefined);

  /*
   * The field *Parent* (scene #s7, UC-WRK-48 checks 1, 2 and 4): the tree parent is the trail's
   * first read; a parent in another place is named with its hub and collection, read like the
   * trail's own. Out of reach it is *Not available*, which carries no id to read.
   */
  const partOfCollection = $derived(item?.part_of?.available ? (item.part_of.collection_id ?? undefined) : undefined);
  const partOfHub = $derived(item?.part_of?.available ? (item.part_of.hub_id ?? undefined) : undefined);
  $effect(() => {
    const wanted = partOfCollection;
    if (!wanted) return;
    return untrack(() => containers.openSingle(wanted));
  });
  $effect(() => {
    const wanted = partOfHub;
    if (!wanted) return;
    return untrack(() => containers.openSingle(wanted));
  });
  const placeName = (collectionId: string, hubId?: string): string | undefined => {
    const named = containers.find(collectionId)?.name;
    const above = hubId ? containers.find(hubId)?.name : undefined;
    return named && above ? `${above} › ${named}` : named;
  };
  const parentField = $derived(item ? parentFieldOf(item, ancestors.find((each) => each.id === item?.parent_id), placeName) : undefined);
  // The levels by the reader's words: the place's ladder names its own, every other level the
  // workspace's - a parent in another place stands on a level this ladder may not hold.
  $effect(() => {
    const at = hubIdOfTrail;
    return untrack(() => levelRows.open(at));
  });
  const levelLooksHere = $derived.by(() => {
    // A level this ladder does not hold wears what the ladders of the places read offer on it: the
    // parent's own place among them, where the portfolio's Initiative wears its type's colour.
    const colour = levelColourIn(entryTypes.all, labelTokens, containers.loadedCollections);
    const everyLevel = levelLooks(levelRows.inUse.map((level) => ({ key: level.key, shape: level.shape })), levelRows.inUse, messages.locale, t, colour);
    const ladder = levelLooks(collection?.structure?.settings.ladder ?? [], levelRows.inUse, messages.locale, t, colour);
    return new Map([...everyLevel, ...ladder]);
  });
  /*
   * *Change level* (UC-WRK-47 check 11): an item of the entry's ··· menu for each other level of its
   * shape on this place's ladder, so none where the place has one level of it; online only, so
   * offline each says why. A refusal names the levels by the reader's names.
   */
  // Only in a place with a ladder: a plain list draws no levels, as its rows draw none (scene #s6).
  const levelLook = $derived(item?.level && (collection?.structure?.settings.ladder ?? []).length > 0 ? levelLooksHere.get(item.level) : undefined);
  /** The entry's mark, the same function its row and its card draw by: before its title and on its key. */
  const ownMark = $derived(item ? entryMark(entryTypes.all, item, levelLook) : undefined);
  const levelChoices = $derived(
    item ? (collection?.structure?.settings.ladder ?? []).filter((rung) => rung.shape === item?.type && rung.key !== item?.level).map((rung) => ({ id: rung.key, label: levelLooksHere.get(rung.key)?.name ?? rung.key })) : [],
  );
  const levelOffline = $derived(live.state === 'offline' ? t('app.level.change_offline') : undefined);
  let levelFailure = $state<string | undefined>(undefined);
  async function changeLevel(key: string) {
    if (!item || levelOffline) return;
    levelFailure = undefined;
    try {
      await items.setLevel(item.id, key, item.version);
      announcer.say(t('app.level.changed', { level: levelLooksHere.get(key)?.name ?? key }));
    } catch (error) {
      levelFailure = renderProblem(withLevelNames(error as never, (level: string) => levelLooksHere.get(level)?.name), messages).message;
    }
  }
  /*
   * Giving and removing a parent in another place (UC-WRK-48 checks 1 and 5): for whoever may write
   * an entry without a parent in its own list, among the entries on a level ranked above its own.
   * Online only, as *Change level*; a refusal names the level.
   */
  const levelsAbove = $derived.by(() => {
    const at = levelRows.inUse.findIndex((level) => level.key === item?.level);
    return at > 0 ? levelRows.inUse.slice(0, at).map((level) => level.key) : [];
  });
  const partOfOffline = $derived(live.state === 'offline' ? t('app.level.parent_offline') : undefined);
  let partOfFailure = $state<string | undefined>(undefined);
  async function writePartOf(write: () => Promise<unknown>, said: string): Promise<boolean> {
    if (partOfOffline) return false;
    partOfFailure = undefined;
    try {
      await write();
      announcer.say(said);
      return true;
    } catch (error) {
      partOfFailure = renderProblem(withLevelNames(error as never, (level: string) => levelLooksHere.get(level)?.name), messages).message;
      return false;
    }
  }
  /**
   * Removed, the parent's row and its pencil are gone and the field stands under *More fields*:
   * focus goes to its *Add* there, or to that section's head while it is folded (WCAG 2.4.3).
   */
  async function clearPartOf(id: string, version: number) {
    if (!(await writePartOf(() => items.clearPartOf(id, version), t('app.level.parent_cleared')))) return;
    await tick();
    const shown = (each: Element | null): each is HTMLElement => each instanceof HTMLElement && each.checkVisibility();
    const add = [...document.querySelectorAll('[data-more-fields] [data-detail="parent"]')].find(shown);
    const head = [...document.querySelectorAll('button[aria-controls$="-more-fields"]')].find(shown);
    (add ?? head)?.focus();
  }
  /** The entry's ticket key, `EINKAUF-42` (ADR-0094): what a mail subject quotes to reach it. */
  const ticketKey = $derived(ticketKeyOf(collection, item?.number));

  /** Whether the collection's structure in force gives this entry an amount (UC-WRK-25 check 2). */
  const offersAmount = $derived(
    item ? (collection?.structure?.settings?.fields?.[item.type]?.capabilities ?? []).includes('AMOUNT') : false,
  );
  const trail = $derived([
    ...(hub ? [{ id: hub.id, label: hub.name, href: `/hubs/${hub.id}` }] : []),
    ...(collection ? [{ id: collection.id, label: collection.name, href: `/collections/${collection.id}` }] : []),
    ...[...ancestors].reverse().map((each) => ({ id: each.id, label: each.title, href: `/items/${each.id}` })),
    ...(item ? [{ id: item.id, label: item.title }] : []),
  ]);
  function goTo(crumbId: string) {
    const crumb = trail.find((each) => each.id === crumbId);
    if (crumb?.href) onnavigate?.(crumb.href);
  }

  // What the chips and the rows say: the labels of the collection, the reminders, the series,
  // the attachments and the comments, each read once here for the count and again by its panel
  // - the engine shares one entry per path, so the second is a listener and not a request.
  $effect(() => {
    const wanted = item?.collection_id;
    if (!wanted) return;
    return untrack(() => labels.open(wanted));
  });
  $effect(() => untrack(() => reminders.open(id)));
  // The series is asked for only when the row says there is one; the effect follows
  // `recurrence_rule_id` so that setting a series starts the read and removing it ends it.
  $effect(() => {
    const row = item ? { id: item.id, recurrence_rule_id: item.recurrence_rule_id } : undefined;
    if (!row) return;
    return untrack(() => series.open(row));
  });
  const attachments = resource<MediaPage>({ path: untrack(() => attachmentsPath(id)) });
  const thread = resource<CommentPage>({ path: untrack(() => commentsPath(id)) });
  /** Files as a grid of cards or a list, the reader's choice on this device (ET-4). */
  const FILES_VIEW_KEY = 'hubtask.entry.files_view';
  let filesView = $state<'grid' | 'list'>(deviceStore()?.getItem(FILES_VIEW_KEY) === 'list' ? 'list' : 'grid');
  function chooseFilesView(next: 'grid' | 'list') {
    filesView = next;
    try {
      deviceStore()?.setItem(FILES_VIEW_KEY, next);
    } catch {
      // Storage refused: the choice holds for this page only.
    }
  }

  let attachmentPanel = $state<{ attach(files: readonly File[]): Promise<void> } | undefined>(undefined);
  let isDropping = $state(false);
  const takesDrop = () => carries('ATTACHMENTS') && isWritable;
  const carriesFiles = (event: DragEvent) => event.dataTransfer?.types.includes('Files') === true;
  function dragOver(event: DragEvent) {
    if (!takesDrop() || !carriesFiles(event)) return;
    event.preventDefault();
    isDropping = true;
  }
  function dragLeave(event: DragEvent) {
    // Leaving for a child is no leaving; only out of the entry (or out of the window) is.
    if (!(event.relatedTarget instanceof Node) || !(event.currentTarget as Node).contains(event.relatedTarget)) isDropping = false;
  }
  function dropFiles(event: DragEvent) {
    isDropping = false;
    const dropped = [...(event.dataTransfer?.files ?? [])];
    if (!takesDrop() || dropped.length === 0) return;
    event.preventDefault();
    document.getElementById('entry-files')?.scrollIntoView({ block: 'nearest' });
    void attachmentPanel?.attach(dropped);
  }

  const attachmentCount = $derived(attachments.state.status === 'ready' ? (attachments.state.data.data ?? []).length : undefined);
  /** From this many files on, the section is a list cut to its first rows (ET-3). */
  const FILES_FOLD_AT = 20;
  const isFilesFolding = $derived((attachmentCount ?? 0) > FILES_FOLD_AT);
  const filesShown = $derived<'grid' | 'list'>(isFilesFolding ? 'list' : filesView);
  const commentCount = $derived(thread.state.status === 'ready' ? (thread.state.data.data ?? []).length : undefined);
  const reminderCount = $derived(reminders.of(id).length);
  const rule = $derived(series.of(id));
  /** Whether a workflow runs for the entry, as its status control found. */
  let hasWorkflow = $state(false);
  /** The board column the entry stands in, by its name: what it *is* beside its level. */
  const columnName = $derived(item?.bucket_id ? buckets.of(item.collection_id).find((each) => each.id === item?.bucket_id)?.name : undefined);
  const carriedLabels = $derived(
    item ? (item.label_ids ?? []).map((labelId) => labels.of(item.collection_id).find((each) => each.id === labelId)).filter((each) => each !== undefined) : [],
  );
  const definitions = $derived(item ? definitionsFor(customFields.of(item.collection_id), item.type as string) : []);

  // The modules on where this place is (UC-INS-21 check 3): a hub narrows the workspace's, so its
  // screens are drawn for its own set, read beside the place; the workspace's until it answers.
  // The collection alone, so that a new version of the entry does not read the set again.
  const placeId = $derived(item?.collection_id);
  let placeModules = $state<readonly string[] | undefined>(undefined);
  $effect(() => {
    const at = placeId;
    placeModules = undefined;
    if (!at) return;
    return untrack(() => modules.here(at, (next) => {
      if (next.status === 'ready') placeModules = next.data.modules_on;
    }));
  });
  const modulesOn = $derived(modulesHere(manifest.value?.modules_on, placeModules));
  /** What a product's read may be asked of: only once the place answered, which may rule it out. */
  const readsOn = $derived(placeModules === undefined ? [] : modulesOn);
  // An entry of a desk collection, not every entry where the module is on: a Scrum story beside
  // an ITIL desk has no requester, no promised times and no internal notes (UC-SVC-05).
  const isDeskEntry = $derived(
    modulesOn.includes('SERVICE_DESK') && collection !== undefined
      && actsAsDesk(entryTypes.all, entryTypesOffered(collection.structure?.settings ?? undefined, 'TASK'), collection.parent_id),
  );
  const isPhoneTicket = $derived(isDeskEntry && viewport.isCompact && !isInPane);
  let hasOpenedOnConversation = false;
  $effect(() => {
    if (!isPhoneTicket || hasOpenedOnConversation) return;
    hasOpenedOnConversation = true;
    mark = 'entry-conversation';
  });
  const placeManifest = $derived(manifest.value ? { ...manifest.value, modules_on: modulesOn } : undefined);

  // The entry's type's form, in edit mode (UC-FLW-01 check 2): its custom fields in the form's
  // sections and order, a hidden one left out, a read-only one opening nothing. The server answers
  // the conditions for the entry as it is stored, again whenever its version moves.
  $effect(() => {
    if (!typesShown(placeManifest) && !modulesOn.includes('SERVICE_DESK')) return;
    return untrack(() => entryTypes.open());
  });
  const itemType = $derived(
    item && typesShown(placeManifest) ? typeOf(entryTypes.all, item.type as string, item.entry_type ?? undefined) : undefined,
  );
  const itemForm = $derived(itemType && hasForm(itemType.form) ? itemType.form : undefined);
  // The entry's type, changed in place (UC-FLW-01 check 4): the types of its level still offered,
  // the one it has kept even when archived. A row only where there is a choice.
  const typeChoices = $derived.by(() => {
    if (!item || !itemType) return [];
    const offered = offeredTypes(entryTypes.all, item.type as string, undefined, containers.find(item.collection_id)?.parent_id);
    return offered.some((each) => each.key === itemType.key) ? offered : [itemType, ...offered];
  });
  const entryTypeName = (type: { name?: string | null; level: string }) => type.name ?? t('app.entry_types.level', { level: type.level });
  let typeDraft = $state('');
  $effect(() => {
    typeDraft = itemType?.key ?? '';
  });
  // What a change of type would drop, as the server named it; asked before anything is cleared.
  let typeDrops = $state<{ readonly fields: readonly string[]; readonly isConfirmable: boolean } | undefined>(undefined);
  let isTypeDropsOpen = $state(false);
  const typeDraftName = $derived.by(() => {
    const chosen = typeChoices.find((each) => each.key === typeDraft);
    return chosen ? entryTypeName(chosen) : typeDraft;
  });
  async function saveType(dropValues = false) {
    if (!item || !itemType || typeDraft === '' || typeDraft === itemType.key) return;
    writeFailure = undefined;
    isTypeDropsOpen = false;
    try {
      await items.setEntryType(item.id, typeDraft, item.version, dropValues);
      typeDrops = undefined;
      announcer.say(t('app.entries.saved_announced'));
    } catch (error) {
      const drops = dropValues ? undefined : droppedBy(error);
      if (drops) {
        typeDrops = drops;
        isTypeDropsOpen = true;
        return;
      }
      writeFailure = renderProblem(error as never, messages);
    }
  }

  let formAnswer = $state<EntryFormState | undefined>(undefined);
  $effect(() => {
    const key = itemForm && itemType ? itemType.key : undefined;
    const itemId = item?.id;
    void item?.version;
    if (!key || !itemId) {
      formAnswer = undefined;
      return;
    }
    let isCurrent = true;
    entryTypes.evaluate(key, { item_id: itemId }).then(
      (answer) => { if (isCurrent) formAnswer = answer; },
      () => { if (isCurrent) formAnswer = undefined; },
    );
    return () => { isCurrent = false; };
  });
  const fieldRows = $derived(
    panelRows(itemForm, formAnswer, definitions.map((definition) => definition.key)).flatMap((row) => {
      const definition = definitions.find((each) => each.key === row.key);
      return definition ? [{ ...row, definition }] : [];
    }),
  );

  // A desk entry's triage under its head (user-experience.md §5.6), not folded among the details.
  const triage = $derived(isDeskEntry ? triageKeys(itemForm, fieldRows.map((row) => row.key)) : []);
  const triageRows = $derived(fieldRows.filter((row) => triage.includes(row.key)));
  const detailFieldRows = $derived(fieldRows.filter((row) => !triage.includes(row.key)));

  /** The due date as the row says it - the same words `DueMark` draws. */
  const dueValue = $derived(
    item?.due_at
      ? formatDue(item.due_at, messages.locale, item.due_time_zone ?? signedIn.zone, { allDay: item.due_date_only ?? false, showZone: (item.due_time_zone ?? signedIn.zone) !== signedIn.zone })
      : undefined,
  );
  const startValue = $derived(item?.start_at ? formatDateTime(item.start_at, messages.locale) : undefined);
  /**
   * The two dates as one value, because they are one editor.
   *
   * `DuePanel` writes the start and the due together, so two rows opening it showed the same
   * panel twice and the reader met the other date wherever they pressed. One row,
   * whose value reads the start, the due, or the span between them.
   */
  const datesValue = $derived(
    startValue && dueValue
      ? t('app.due.span', { start: startValue, due: dueValue })
      : (dueValue ?? startValue),
  );
  /** The same in the rail's few characters (task.d's *3 – 27 Nov, 17:00*): a long date wrapped there. */
  const datesShort = $derived.by(() => {
    if (!item || datesValue === undefined) return undefined;
    const zone = item.due_time_zone ?? signedIn.zone;
    const due = item.due_at ? formatDueShort(item.due_at, messages.locale, zone, { allDay: item.due_date_only ?? false }) : undefined;
    const start = item.start_at ? formatDueShort(item.start_at, messages.locale, zone, { allDay: true }) : undefined;
    return start && due ? t('app.due.head_span', { start, due }) : (due ?? start);
  });
  /** The head's dates in a chip's few characters, days only (the scene's *3 – 27 Nov*); on a phone the due alone, *until 27 Nov*. The details row keeps the full value. */
  const headDates = $derived.by(() => {
    if (!item) return undefined;
    const zone = item.due_time_zone ?? signedIn.zone;
    const short = (iso: string) => formatDueShort(iso, messages.locale, zone, { allDay: true });
    const due = item.due_at ? short(item.due_at) : undefined;
    if (due && (viewport.isCompact || !item.start_at)) return viewport.isCompact ? t('app.due.head_until', { due }) : due;
    if (due && item.start_at) return t('app.due.head_span', { start: short(item.start_at), due });
    return item.start_at ? short(item.start_at) : undefined;
  });
  /**
   * What this entry's **type** carries, from `/meta/capabilities` and from nowhere else
   * (`domain-model.md` §2). A row is drawn only where the answer is `permitted`: a field the
   * profile refuses is answered with 422 by the server, and offering it is offering a refusal.
   */
  const carries = $derived((capability: string) => (item ? offer.supports(item.type, capability).status === 'permitted' : false));
  /**
   * Whether `carries` is answering at all — and the reason this screen asks separately.
   *
   * `supports` has three answers and `carries` collapses them into two. `refused` and
   * `undetermined` both come back as `false`, and for `refused` that is right: the profile says
   * no and a control nobody can use is a control nobody is offered. For `undetermined` it is a
   * lie the screen told silently. Until the manifest is read **nothing about any type is known**,
   * so every row went missing at once and the entry read as a title with a language under it —
   * with no error, no hint and no pending state to say why. The manifest is read at
   * boot, so this is a moment on an ordinary load and the whole screen while the read failed.
   */
  const isTypeKnown = $derived(manifest.isRead);
  /**
   * Why it is not known, where the read failed rather than merely not landed yet.
   *
   * The difference decides what is drawn: a skeleton that never resolves is the same silence with
   * a pulse on it. The retry is not here — it is the one mark in the bar, which is on every
   * screen (ADR-0063 decision 5), and a second one on this page would be the second answer to
   * "where do I ask again".
   */
  const typeFailure = $derived(manifest.failure ? renderProblem(manifest.failure, messages) : undefined);
  /**
   * Whether the installation declares this entry's type at all.
   *
   * The other way the column empties, and the one that survives a reload: a manifest that answers
   * and declares no profile for `TASK` refuses all fourteen capabilities, one by one, and the
   * screen drew fourteen nothings. The refusal has one cause and the server has one sentence for
   * it — `items.type_unsupported`, which this client uses rather than inventing a second.
   */
  const isTypeOffered = $derived(item ? declaresType(item.type) !== false : true);
  const repeatValue = $derived.by(() => {
    if (!rule) return undefined;
    const frequency = /FREQ=([A-Z]+)/.exec(rule.rrule ?? '')?.[1];
    return frequency ? t(`app.recurrence.freq_${frequency}`) : t('app.recurrence.title');
  });

  /** Completing the entry from its own page - the one addition of two (ADR-0061). */
  let completionFailure = $state<ReturnType<typeof renderProblem> | undefined>(undefined);
  async function toggleCompleted() {
    if (!item) return;
    completionFailure = undefined;
    const wasDone = item.completion?.is_completed ?? false;
    try {
      const answered = await items.setCompleted(item.id, !wasDone, crypto.randomUUID());
      announcer.say(t(wasDone ? 'app.entries.reopened_announced' : 'app.entries.completed_announced', { title: item.title }));
      if (answered.completion?.is_completed) void celebration.celebrate(answered);
    } catch (error) {
      completionFailure = renderProblem(error as never, messages);
    }
  }
  const moment = $derived(celebration.current);
  $effect(() => () => celebration.dismiss());

  /**
   * The subtree's head: the child type as the manifest names it where the entry holds one kind, and
   * "Under this entry" where it holds several - a task with work packages and activities side by
   * side is headed by neither name alone. Beside it, how much of it is done, counting every kind.
   */
  const heldTypes = $derived(item ? offer.childTypes(item.type) : []);
  /** A level as a name standing on its own - a heading, a badge - by the name the collection gave it. */
  const typeName = (type: string) => offer.level(type).label;
  // Scene #s7: the level the children stand on names them, *Sub-tasks*, where the entry's level
  // holds one; the figures are the server's count for this reader, children and parts.
  // The place's ladder says what its level holds here; the workspace's levels where it has none.
  const placeLadder = $derived(collection?.structure?.settings.ladder ?? []);
  const childLevel = $derived(childLevelOf(item?.level, placeLadder.some((rung) => rung.children) ? placeLadder : levelRows.inUse));
  const subtreeHeading = $derived(
    (childLevel ? levelLooksHere.get(childLevel)?.plural : undefined) ?? (heldTypes.length === 1 ? typeName(heldTypes[0] ?? '') : t('app.item.children')),
  );
  let subtree = $state<EntryList | undefined>(undefined);
  let isSubtreeOpen = $state(true);

  /**
   * The entry's own menu in its head: the one every place that shows an entry draws (UC-WRK-28
   * check 2), without *Open*. *Share* where the reader may grant a role here; otherwise *People*,
   * the same dialog, to read who has access - the offer to grant is absent rather than refused
   * inside it (UC-WRK-21 check 7). What it does is `EntryActions`', as on every surface.
   */
  const entryMenu = $derived.by((): MenuItem[] =>
    item
      ? menuOfEntry(
          {
            surface: 'page',
            item: { title: item.title, isCompleted: item.completion?.is_completed ?? false, hasDue: Boolean(item.due_at) },
            archival: archivalOfItem(item, isCollectionArchived),
            isCollectionReadOnly: isCollectionArchived,
            mayChange: mayChangeHere,
            mayCreate: mayCreateHere,
            mayShare: mayShare(),
            readsPeople: true,
            isStatusDriven: hasWorkflow,
            carries,
            level: actions?.levelOf(item),
          },
          t,
        ).flatMap((each) => (each.id === 'elsewhere'
          ? [each, ...(isWritable ? levelChoices : []).map((choice, position) => ({
              id: `level:${choice.id}`,
              label: t('app.level.change_to', { level: choice.label }),
              disabledReason: each.disabledReason ?? levelOffline,
              hasSeparatorBefore: position === 0,
            }))]
          : each.id === 'copy-link'
          ? [
              each,
              // A note about the entry (UC-DOC-19 check 6), after its links and before what puts it away:
              // where the reader writes in its hub; it does not write the entry.
              ...(mayWriteNote ? [{ id: 'write-note', label: t('app.notes.write_note_about') }] : []),
            ]
          : [each]))
      : [],
  );
  let actions = $state<EntryActions | undefined>(undefined);
  // The moves need the entry's level, which a page does not otherwise hold. It is read when the
  // reader reaches for the menu - its trigger in the head, the pane or the bar - as search reads a
  // hit's (D6), not with the page: held open, every write here would read the level again.
  $effect(() => {
    const current = item;
    const held = actions;
    if (!current || !held) return;
    const reach = (event: Event) => {
      if (event.target instanceof Element && event.target.closest('[data-opener="entry-menu"]')) held.readLevel(current);
    };
    document.addEventListener('pointerdown', reach, true);
    document.addEventListener('focusin', reach, true);
    return () => {
      document.removeEventListener('pointerdown', reach, true);
      document.removeEventListener('focusin', reach, true);
    };
  });
  /**
   * Whether the reader may grant a role on this entry: the server's own answer of what they may
   * give there (`grantable_roles`), the one the members dialog offers from. Unknown reads as no.
   */
  function mayShare(): boolean {
    if (!item) return false;
    if (mayShareHere) return true;
    return (people.grantableAt({ scopeType: 'ITEM', scopeId: item.id })?.length ?? 0) > 0;
  }

  let activeTab = $state('all');
  /** The tab that is actually shown: the history, where this type has no conversation to open. */
  const shownTab = $derived(!carries('COMMENTS') ? 'history' : activeTab);
  /** What happened between the posts, as quiet rows of *All*: the history without the posts themselves. */
  const quietRows = $derived<ThreadEvent[]>(
    history.state.status === 'ready'
      ? (history.state.data.data ?? [])
          .filter((step) => !step.code.includes('comment'))
          .map((step) => {
            const shown = stepOf(step);
            return { id: shown.id, text: shown.sentence, when: shown.when, at: shown.at, icon: 'clock' as const };
          })
      : [],
  );
  /** The conversation's tabs (§6.9): story *All · Comments · History*; ticket *All · Replies · Internal notes · History*. */
  // Each tab says how many it holds once its list is read (the scene's *All · 21*), as far as read;
  // an empty one says nothing rather than *0*.
  const counted = (count: number | undefined) => (count ? count : undefined);
  const posts = $derived(thread.state.status === 'ready' ? (thread.state.data.data ?? []) : undefined);
  const historyCount = $derived(history.state.status === 'ready' ? (history.state.data.data ?? []).length : undefined);
  const conversationTabs = $derived([
    ...(carries('COMMENTS')
      ? [
          { id: 'all', label: t('app.entry.conv_all'), count: counted(posts && historyCount !== undefined ? posts.length + quietRows.length : undefined) },
          ...(isDeskEntry
            ? [
                { id: 'replies', label: t('app.entry.conv_replies'), count: counted(posts?.filter((post) => !post.internal).length) },
                { id: 'notes', label: t('app.entry.conv_notes'), count: counted(posts?.filter((post) => post.internal).length) },
              ]
            : [{ id: 'comments', label: t('app.entry.conv_comments'), count: counted(posts?.length) }]),
        ]
      : []),
    { id: 'history', label: t('app.entry.conv_history'), count: counted(historyCount) },
  ]);
  /** Who raised the ticket: the reply tab's words (ET-7). */
  const requesterName = $derived(isDeskEntry && item?.created_by ? accounts.nameOf(item.created_by) : undefined);

  const mayWriteNote = $derived(
    hub ? holds(people.roleOf({ hubId: hub.id }, actor.account?.id, roleOrder()) ?? undefined, 'WRITE_ITEMS').status === 'permitted' : false,
  );
  async function writeNote(itemId: string) {
    try {
      const note = await pages.writeNoteAbout(itemId);
      onnavigate?.(`/pages/${note.id}`);
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    }
  }

  function chooseFromMenu(chosen: string) {
    if (chosen === 'write-note' && item) void writeNote(item.id);
    else if (chosen.startsWith('level:')) void changeLevel(chosen.slice('level:'.length));
    else if (item) void actions?.run(item, chosen);
  }

  // What the palette may list for this entry: the head's menu, as the page's own or, in the detail
  // pane, beside the collection's (UC-WRK-27 check 2).
  $effect(() => commands.offer(isInPane ? 'pane' : 'page', actionsOfHead(isInPane ? 'pane' : 'page', { menu: { items: entryMenu, onselect: chooseFromMenu } })));

  /** The language row's draft, written when the reader says so - a picker that wrote on every keystroke of a tag would send "d", "de". */
  let languageDraft = $state('');
  $effect(() => {
    languageDraft = item?.content_language ?? '';
  });
  async function saveLanguage() {
    if (!item) return;
    const body = entryEditOf(
      { title: item.title, notes: item.notes ?? '', language: item.content_language ?? '' },
      { title: item.title, notes: item.notes ?? '', language: languageDraft },
    );
    if (Object.keys(body).length === 0) return;
    writeFailure = undefined;
    try {
      await items.update(item.id, body, item.version);
      announcer.say(t('app.entries.saved_announced'));
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }

  /**
   * The path this entry sits on, which is what the memberships are composed along.
   *
   * The collection is on the entry; the hub is the collection's parent and comes from the
   * container tree the frame already holds. A hub that has not arrived yet simply contributes no
   * scope — the picker grows when it does, rather than blocking on a second request.
   */
  const peoplePath = $derived({
    hubId: item ? containers.find(item.collection_id)?.parent_id ?? undefined : undefined,
    collectionId: item?.collection_id,
    itemId: item?.id,
  });

  /**
   * What the reader's role lets them do to this entry (UC-WRK-22 checks 1-3): their effective role
   * along its path, the role the server decides the entry by, and the matrix's per-entry cell -
   * `ASSIGNED` against whether it is theirs. Each `undefined` while the role is still being read;
   * then nothing that writes is drawn, and no reason either.
   */
  const role = $derived(item ? people.roleOf(peoplePath, actor.account?.id, roleOrder()) : undefined);
  const isMine = $derived(item?.assignee_id != null && item.assignee_id === actor.account?.id);
  const mayChangeHere = $derived(mayDo(role, 'change', isMine));
  const mayCreateHere = $derived(mayDo(role, 'create', isMine) === true);
  const mayCommentHere = $derived(mayDo(role, 'comment', isMine));
  /** Whether the reader may share an entry of the subtree: granting a role asks `MANAGE_MEMBERS` (D5). */
  const mayShareHere = $derived(holds(role ?? undefined, 'MANAGE_MEMBERS').status === 'permitted');
  /**
   * The one line that says why nothing here can be changed (UC-WRK-22 check 2): the role reads and
   * does not change, or changes only what is assigned to the reader. Not while the role is unknown.
   */
  const roleReason = $derived.by(() => {
    if (mayChangeHere !== false) return undefined;
    const code = changeRefusalCode(role, isMine);
    return code ? t(code) : undefined;
  });
  /** Whether the controls that write this entry are drawn: only where the role is known to allow it. */
  const isChangeable = $derived(mayChangeHere === true);
  /** What a row of the subtree may not have changed, by the same rule, for each row's own assignee. */
  function changeRefusalOf(row: WorkItem): string | undefined {
    const code = changeRefusalCode(role, row.assignee_id != null && row.assignee_id === actor.account?.id);
    return code ? t(code) : undefined;
  }

  // The scopes are opened once the entry has told us where it sits. `people.open` is idempotent
  // per scope, so a re-render adds nothing.
  $effect(() => {
    if (item) people.open(peoplePath);
  });

  // The custom fields in force where this entry sits. Read here rather than passed down, because
  // the entry is what says which collection that is, and the collection is only known once it has
  // arrived.
  $effect(() => {
    const wanted = item?.collection_id;
    if (!wanted) return;
    return untrack(() => customFields.open(wanted));
  });
  // One link, the right view (PO-5): an entry the reader may not read, but raised through a portal,
  // opens as their request rather than as *no access*.
  const isRefused = $derived(entry.state.status === 'failed' && [403, 404].includes((entry.state.error as { status?: number }).status ?? 0));
  const asRequest = resourceWhen<PortalRequestDetail>(() => (isRefused ? myRequestPath(id) : undefined));
  $effect(() => {
    if (asRequest.state.status === 'ready') untrack(() => (onreplace ?? onnavigate)?.(`/portal/requests/${id}`));
  });
  const isFindingRequest = $derived(isRefused && (asRequest.state.status === 'loading' || asRequest.state.status === 'ready'));
  const failure = $derived(
    entry.state.status === 'failed' && !isFindingRequest ? renderProblem(entry.state.error, messages) : undefined,
  );

  /** What the history kept about one field, as one phrase. */
  /**
   * An identifier that names a person, as their name.
   *
   * A UUID in front of somebody asking who took the entry over is no answer, and the name is one
   * request away — the same one every actor's name comes through. Until it lands, the sentence
   * that is true of anybody stands in.
   */
  function personOf(value: string | undefined, field: string): string | undefined {
    if (value === undefined) return undefined;
    if (!namesPeople(field)) return value;
    return accounts.nameOf(value) ?? t('app.people.unnamed');
  }

  /**
   * An identifier that names a file, as its name.
   *
   * The same courtesy `personOf` extends: `item.attachment_added` carries a media identifier, and
   * a UUID answers nobody asking which file was attached. A record that was refused or is already
   * gone — a detached object the reconciliation took — falls back to the sentence true of any
   * unnamed file.
   */
  function fileOf(value: string | undefined, field: string): string | undefined {
    if (value === undefined) return undefined;
    if (!namesMedia(field)) return value;
    return media.fileNameOf(value) ?? t('app.media.unnamed');
  }

  /**
   * An instant, drawn as the date it is.
   *
   * A due date carries its own zone, and the same change set carries it — so a move that crossed
   * zones reads in the zone it was set in rather than in the reader's, which is the whole point of
   * storing the three fields together. Everything else is a moment and is read on the reader's own
   * clock.
   */
  function instantOf(value: string | undefined, field: string, zone: string | undefined): string | undefined {
    if (value === undefined) return undefined;
    if (!namesInstant(field)) return value;
    return field === 'due_at'
      ? formatDue(value, messages.locale, zone ?? signedIn.zone, { showZone: true })
      : formatDateTime(value, messages.locale);
  }

  // A status or a step the history keeps by its key is named as the entry's workflow names it.
  $effect(() => untrack(() => workflows.open()));
  const historyShapes = $derived(item ? shapesFor(workflows.list, item.collection_id, hubIdOfTrail, item.entry_type ?? 'task') : []);

  /** A status or a step by its name, a comment as one: the reader never meets a key or an id. */
  function workflowNamed(value: string | undefined, field: string): string | undefined {
    if (value === undefined) return undefined;
    if (field === 'status') return statusNamed(value, historyShapes, t);
    if (field === 'step') return stepNamed(value, historyShapes, t);
    return value;
  }

  /** A level the history keeps by its key, by the reader's name for it (UC-WRK-47 check 7). */
  function levelNamed(value: string | undefined, field: string): string | undefined {
    if (value === undefined || field !== 'level') return value;
    return levelLooksHere.get(value)?.name ?? value;
  }

  function detailOf(
    change: ReturnType<typeof changesOf>[number],
    zone: string | undefined = undefined,
  ): string {
    // A field whose values the history does not keep says so and nothing else. A note is the
    // worked example, and looking for its text would be looking for what ADR-0017 kept out.
    if (change.isOpaque) return t('app.activity.changed');
    // The sentence already says somebody commented; the comment's id answers nothing.
    if (change.field === 'comment_id') return t(change.to !== undefined ? 'app.activity.comment_added' : 'app.activity.comment_removed');
    const from = workflowNamed(levelNamed(instantOf(fileOf(personOf(change.from, change.field), change.field), change.field, zone), change.field), change.field);
    const to = workflowNamed(levelNamed(instantOf(fileOf(personOf(change.to, change.field), change.field), change.field, zone), change.field), change.field);
    // Handing an entry from one person to another is one step with both sides, which is what the
    // model says a hand-over is (domain-model.md §3.5) rather than an unassignment and an
    // assignment that happen to be adjacent.
    if (from !== undefined && to !== undefined) {
      return t('app.activity.from_to', { from, to });
    }
    if (to !== undefined) return t('app.activity.set_to', { to });
    if (from !== undefined) return t('app.activity.cleared_from', { from });
    return t('app.activity.no_detail');
  }

  // A custom field is named by its definition, as its panel names it; any other field by its word.
  function fieldWord(field: string): string {
    const key = customFieldKeyOf(field);
    if (key !== undefined) {
      const all = item ? customFields.of(item.collection_id) : [];
      return fieldName(all.find((definition) => definition.key === key), key);
    }
    return messages.has(fieldCode(field)) ? t(fieldCode(field)) : humanise(field);
  }

  /** A step's sentence; a workflow step says where it moved the entry. */
  function sentenceOf(step: ActivityEntry, who: string | undefined, name: string | undefined): string {
    const isReader = who === 'app.activity.actor_you';
    const actorWord = name ?? t(who ?? 'app.activity.actor_someone');
    const status = (step.change_set as Record<string, { to?: unknown } | undefined> | undefined)?.status?.to;
    if (step.code === 'activity.item_step_taken' && typeof status === 'string') {
      const named = statusNamed(status, historyShapes, t);
      return isReader ? t('app.activity.step_taken_to_you', { status: named }) : t('app.activity.step_taken_to', { actor: actorWord, status: named });
    }
    return isReader && messages.has(`${step.code}_you`) ? t(`${step.code}_you`) : t(step.code, { actor: actorWord });
  }

  function stepOf(step: ActivityEntry): ActivityStep {
    // The first code the catalogue knows, which for an actor kind this client has never heard of
    // is the sentence true of every actor. The same shape `problem.ts` uses for a problem's codes.
    const who = actorCodes(step, actor.account?.id).find((code) => messages.has(code));
    // A real name where one was resolved, and the sentence true of every actor where none was.
    // "You" wins over the reader's own name: somebody reading their own history is not a third
    // party to it. Reading the cache here rather than copying from it is what makes the sentences
    // rewrite themselves when the names arrive a moment after the page.
    const name = who === 'app.activity.actor_you' ? undefined : accounts.nameOf(step.actor?.id);
    return {
      id: step.id,
      // The verb is the server's code and the actor is a parameter of it. An unrecognised verb
      // renders as `humanise` makes of it — readable, never a key and never a blank.
      // The reader's own step in the second person ("Du hast …"): German conjugates the verb by
      // its subject, so "you" cannot be one more value of `{actor}`.
      sentence: sentenceOf(step, who, name),
      when: formatDateTime(step.occurred_at, messages.locale),
      at: step.occurred_at,
      changes: changesOf(step.change_set as Record<string, unknown>).map((change, _, all) => ({
        field: fieldWord(change.field),
        // The zone the step itself recorded, where it recorded one. A due date that moved from
        // Berlin to São Paulo says so on both sides, because both sides are in this one step.
        detail: detailOf(change, all.find((each) => each.field === 'due_time_zone')?.to),
      })),
    };
  }

  const steps = $derived(
    history.state.status === 'ready'
      ? (history.state.data.data ?? []).map(stepOf)
      : ([] as ActivityStep[]),
  );

  // The names this feed needs, asked for after the page has arrived rather than with it: the
  // history is one read and the names are a handful more, and a screen that waited for all of them
  // would show nothing while it could already show the verbs and the times. Only the two kinds that
  // have an account row — an automation and the system have none, and their sentences name what
  // they are, which is the whole of what there is to say about them.
  $effect(() => {
    if (item?.created_by) accounts.resolve([item.created_by]);
  });
  $effect(() => {
    if (history.state.status !== 'ready') return;
    accounts.resolve(
      (history.state.data.data ?? [])
        .filter(
          (step) =>
            (step.actor?.type === 'USER' || step.actor?.type === 'SERVICE_ACCOUNT') &&
            step.actor.id !== actor.account?.id,
        )
        .map((step) => step.actor?.id),
    );

    // …and the people the change sets name, which is a different list: the person who took an
    // entry over is not the person who recorded that they did.
    accounts.resolve(
      (history.state.data.data ?? []).flatMap((step) =>
        accountsNamedBy(changesOf(step.change_set as Record<string, unknown>)),
      ),
    );

    // …and the files they name, which is the same courtesy for a different kind of identifier.
    media.resolve(
      (history.state.data.data ?? []).flatMap((step) =>
        mediaNamedBy(changesOf(step.change_set as Record<string, unknown>)),
      ),
    );
  });
  const hasMore = $derived(
    history.state.status === 'ready' && (history.state.data.page?.has_more ?? false),
  );
  /**
   * What the last press of *Show more history* brought, for `LoadMore`'s live region. Empty until
   * the reader asks: the first page arrives with the tab, and a region filled at mount announces a
   * count nobody asked for.
   */
  let historyArrived = $state<string | undefined>(undefined);

  /** Why the last press of *Show more history* brought nothing; cleared by the next press. */
  let historyMoreFailed = $state<string | undefined>(undefined);

  async function moreHistory(): Promise<void> {
    historyMoreFailed = undefined;
    try {
      await history.loadMore();
      historyArrived = t('app.activity.arrived', { count: steps.length });
    } catch (error) {
      // The pages already shown stay (the engine keeps them); what is missing is said beside the
      // button that asked for it.
      historyMoreFailed = renderProblem(error as never, messages).message;
    }
  }
  const historyFailure = $derived(
    history.state.status === 'failed' ? renderProblem(history.state.error, messages) : undefined,
  );

  // Editing the title and the notes. `items.update` carries both, with the `If-Match` and the
  // version conflict handled - without this caller the text that `POST /search` searches and that
  // the history says somebody changed could not be written here
  // at all. The dogfooding pass set a note with curl in order to search for a word in it.
  //
  // It was built twice: in place here, and as a form behind "edit" in the menu, both writing the
  // same three fields. The form is gone (ADR-0063 decision 9). What it was for - a refusal needing
  // somewhere to land - is answered without it: the sentence is drawn at the field it is about,
  // the title's under the title and everything else under the notes.
  const languages = $derived(textLanguages(manifest.value));

  // The language the entry is written in, where it differs from the page's, so that a screen
  // reader switches voice on the title and the notes (design-system.md §10, 3.1.2). The same
  // language as the document says nothing - `lang` there would be noise.
  const entryLang = $derived(
    item?.content_language && item.content_language !== messages.locale ? item.content_language : undefined,
  );
  let writeFailure = $state<ReturnType<typeof renderProblem> | undefined>(undefined);
  let isTitleFailure = $state(false);

  // Why nothing on this entry can be changed because of an archive, or nothing: the collection's
  // first - unarchiving the entry would be refused while the collection is archived (I-C3) - then
  // the entry's own, worded for whether the reader may unarchive it or must ask - so not before the
  // role is known, as the role's own sentence (P-11); nothing is writable meanwhile, since writing
  // needs the role. The entry's archive is its own: its children are not read-only with it.
  const frozenReason = $derived(
    isCollectionArchived
      ? t('app.entries.read_only')
      : item?.archived_at && mayChangeHere !== undefined
        ? t(isChangeable ? 'app.entries.archived' : 'app.entries.archived_ask')
        : undefined,
  );
  /**
   * The page's one notice (design-system.md §4, case 5): the role's sentence where the role reads
   * only - it outlasts any unarchive - else the archive's. The controls that stay, the completion
   * box, name it as their description rather than repeating it.
   */
  const readOnlyReason = $derived(roleReason ?? frozenReason);
  /** Whether anything on this entry may be written: the role allows it and nothing is archived. */
  const isWritable = $derived(isChangeable && frozenReason === undefined);
  /** Whether the reader may give or remove a parent in another place: an entry without a tree parent. */
  const mayTakePartOf = $derived(item !== undefined && isWritable && !item.parent_id);
  const instanceId = $props.id();
  const readOnlyNoticeId = `item-${instanceId}-read-only`;
  const pausedNoticeId = `item-${instanceId}-paused`;
  let isWorkflowPaused = $state(false);
  let entryStatus = $state<EntryStatus | undefined>(undefined);
  provideReasonGroup(() => ({ id: readOnlyNoticeId, reason: readOnlyReason }));

  async function unarchive() {
    if (!item) return;
    try {
      await items.setArchived(item.id, false, crypto.randomUUID());
      announcer.say(t('app.entries.unarchived_announced', { title: item.title }));
    } catch (error) {
      writeFailure = renderProblem(error as never, messages);
    }
  }

  // AI where its subject is (UC-AI-04 check 6): a ✦ beside each subject and what stands about it
  // under it - and nothing at all when the manifest announces no AI for this workspace, not
  // disabled with a reason, not rendered empty (ai-first.md §2, absence is absence).
  const hasAi = $derived(manifest.value?.features?.ai_suggestions === true);

  // What stands about this entry, read once - the view is keyed on the id. A reader reads it too:
  // a summary of the discussion is a reading aid (check 8).
  // Read only where the manifest announces AI: an installation without it reads nothing of it.
  let listingState = $state<ResourceState<SuggestionPage>>({ status: 'idle' });
  $effect(() => {
    if (!hasAi) return;
    return untrack(() => engine.subscribe<SuggestionPage>({ path: suggestionsPath(id) }, (next) => (listingState = next)));
  });
  const listing = { get state() { return listingState; } };
  /** Proposals a reader closed on this page: hidden here, unchanged for everybody else. */
  let closed = $state<ReadonlySet<string>>(new Set());
  const standing = $derived(
    hasAi && listing.state.status === 'ready'
      ? (listing.state.data.items ?? []).filter((suggestion) => suggestion.status === 'PROPOSED' && !closed.has(suggestion.id))
      : [],
  );
  const proposalsAt = (place: Place): readonly Suggestion[] => standing.filter((suggestion) => placeOf(suggestion) === place);
  /** The questions whose answer already stands at a place, so its ✦ shows it rather than asking again. */
  const standingAt = (place: Place): Readonly<Partial<Record<Ask, string>>> => {
    const found: Partial<Record<Ask, string>> = {};
    for (const suggestion of proposalsAt(place)) {
      const ask = askOf(suggestion);
      if (ask && !found[ask]) found[ask] = suggestion.id;
    }
    return found;
  };
  const closeProposal = (suggestionId: string) => (closed = new Set([...closed, suggestionId]));
  /**
   * Whether the details card holds at least one row (P-05, P-11): a value that is set, or a row the
   * reader may fill in. A read-only reader on an entry with nothing set would otherwise meet an
   * empty frame that reads as something that failed to load. Each line mirrors when `detailRows`
   * draws its row - `DetailRow` draws a read-only row only with a value. While the type is unknown
   * or not offered the card stays: it says why there are no rows.
   */
  /** A field's value as its row shows it, the reader's way (`valueText`). */
  const fieldReading = $derived({
    number: (value: number) => formatDecimal(value, messages.locale),
    amount: (value: number, currency: string) =>
      t('app.fields.money_value', { amount: formatDecimal(value, messages.locale), currency }),
    duration: formatDuration,
    nameOf: (id: string) => accounts.nameOf(id),
    titleOf: (id: string) => items.find(id)?.title,
    // A group field names its group: without this every GROUP value read as one out of sight.
    // Any member may read the groups; until they arrive the row says nothing rather than that.
    groupOf: (id: string) => groups.nameOf(id) ?? (groups.state.status === 'ready' ? undefined : ''),
    moment: (iso: string) => formatDateTime(iso, messages.locale),
    option: (value: string) => optionWord(value, messages),
    unknown: t('app.fields.value_unnamed'),
  });
  const wantsGroups = $derived(fieldRows.some((row) => row.definition.kind === 'GROUP'));
  $effect(() => {
    if (wantsGroups) return untrack(() => groups.open());
    return undefined;
  });

  /**
   * The rail's rows by what they hold (ET-1, task.d): what is set stands in *Details* and in the
   * sections of the type's form; what is empty and may be filled in waits under *More fields*. A
   * proposal at a row keeps it with the set ones - it is never folded over (§11.8).
   */
  const heldFields = $derived((item?.custom_fields ?? {}) as Record<string, unknown>);
  const isFieldSet = (row: (typeof fieldRows)[number]) => valueText(row.definition, heldFields[row.definition.key], fieldReading) !== undefined;
  const baseRows = $derived.by(() => {
    if (!item) return [];
    return [
      { id: 'assignee', carried: carries('ASSIGNMENT') || carries('MEMBERS'), isSet: Boolean(item.assignee_id), isReadOnly: !isWritable },
      { id: 'due', carried: carries('DUE_DATE'), isSet: datesValue !== undefined || proposalsAt('due').length > 0, isReadOnly: !isWritable },
      { id: 'amount', carried: offersAmount, isSet: item.amount != null, isReadOnly: !isChangeable },
      { id: 'labels', carried: carries('LABELS'), isSet: carriedLabels.length > 0 || proposalsAt('labels').length > 0, isReadOnly: !isWritable },
      { id: 'reminders', carried: carries('REMINDER'), isSet: reminderCount > 0, isReadOnly: !isWritable },
      { id: 'recurrence', carried: carries('RECURRENCE'), isSet: repeatValue !== undefined, isReadOnly: !isWritable },
      { id: 'entry-type', carried: itemType !== undefined && typeChoices.length > 1, isSet: true, isReadOnly: !isWritable },
      { id: 'language', carried: true, isSet: Boolean(item.content_language), isReadOnly: !isWritable },
      { id: 'cover', carried: carries('COVER'), isSet: Boolean(item.cover), isReadOnly: !isWritable },
      { id: 'attachments', carried: carries('ATTACHMENTS') && (isWritable || Boolean(attachmentCount)), isSet: Boolean(attachmentCount), isReadOnly: false },
    ].filter((row) => row.carried);
  });
  /**
   * The rows *More fields* showed when it opened stay there while it is open: a row filled in from
   * there would otherwise move to *Details* under the reader's hand and close its editor.
   */
  let keptEmpty = $state<ReadonlySet<string>>(new Set());
  function keepEmpty(_node: HTMLElement) {
    keptEmpty = new Set([...baseRows.filter((row) => !row.isSet).map((row) => row.id), ...customShown.filter((row) => !isFieldSet(row)).map((row) => `field-${row.key}`)]);
    return { destroy: () => (keptEmpty = new Set()) };
  }
  /** An estimate as the list's column writes it (#s6): points a number, a size its letter, hours with *h*. */
  const estimateWord = (estimate: NonNullable<WorkItem['estimate']>) =>
    estimate.unit === 'SIZE' ? (estimate.size ?? '')
      : estimate.unit === 'HOURS' ? t('app.sprints.column_value', { value: new Intl.NumberFormat(messages.locale).format(estimate.value), unit: t('app.sprints.unit_short_HOURS') })
        : new Intl.NumberFormat(messages.locale).format(estimate.value);
  const isEmptyRow = (rowId: string, isSet: boolean) => keptEmpty.has(rowId) || !isSet;
  /** Whether a base row stands among `which`: the set ones in *Details*, the empty ones under *More fields*. */
  const standsIn = (which: 'set' | 'empty', rowId: string) =>
    isEmptyRow(rowId, baseRows.find((row) => row.id === rowId)?.isSet ?? false) === (which === 'empty');
  const isCustomSet = (row: (typeof fieldRows)[number]) => !isEmptyRow(`field-${row.key}`, isFieldSet(row));
  /** The custom fields the type's form places in a section, by that section; the rest stand in *Details*. */
  const formSectionOf = $derived.by(() => {
    const names = new Map((itemForm?.sections ?? []).map((section) => [section.key, section.name]));
    return new Map((itemForm?.fields ?? []).flatMap((field) =>
      field.key.startsWith('custom_fields.') && field.section && names.has(field.section) ? [[field.key.slice('custom_fields.'.length), field.section] as const] : []));
  });
  const customShown = $derived(carries('CUSTOM_FIELDS') ? detailFieldRows : []);
  const formGroups = $derived(
    (itemForm?.sections ?? [])
      .map((section) => ({ key: section.key, name: section.name, rows: customShown.filter((row) => formSectionOf.get(row.key) === section.key && isCustomSet(row)) }))
      .filter((group) => group.rows.length > 0),
  );
  const emptyCustomRows = $derived(customShown.filter((row) => !isCustomSet(row) && isWritable && !row.readOnly));
  const setCount = $derived(baseRows.filter((row) => row.isSet).length + customShown.filter(isFieldSet).length + (parentField ? 1 : 0) + (levelLook ? 1 : 0));
  const emptyCount = $derived(baseRows.filter((row) => !row.isSet && !row.isReadOnly).length + emptyCustomRows.length + (mayTakePartOf && !item?.part_of ? 1 : 0));
  /** Whether *Details* holds a row: a value set there - or, while the type is unknown, why there are none. */
  const holdsDetails = $derived(
    item !== undefined && (!(isTypeKnown && isTypeOffered) || parentField !== undefined || levelLook !== undefined || baseRows.some((row) => standsIn('set', row.id)) || customShown.some((row) => !formSectionOf.has(row.key) && isCustomSet(row))),
  );
  /** The translation, open under the head once *Read in another language* was chosen. */
  let isTranslating = $state(false);
  $effect(() => () => untrack(() => entryAsks.forget(id)));
  $effect(() => {
    if (item?.collection_id) untrack(() => buckets.open(item.collection_id));
  });
  // What a classification could choose from: the same three lists the server reads before it
  // queues one, so the ✦ offers it exactly where it can succeed (P-05).
  const aiChoices = $derived(
    item
      ? hasChoices(item, labels.stateOf(item.collection_id), buckets.stateOf(item.collection_id), customFields.stateOf(item.collection_id))
      : 'reading',
  );
  const hasComments = $derived((commentCount ?? 0) > 0);


  // What sits under this entry, for the kinds that hold anything: an accepted breakdown
  // creates children, and a screen that showed the proposal but not what it made would leave
  // the reader to find them in the collection. The subtree is the one read the section below
  // makes, and this counts its first level; the acceptance's invalidation of the
  // lists brings them here without being asked.
  const takesChildren = $derived(heldTypes.length > 0);
  $effect(() => {
    if (!takesChildren) return;
    return untrack(() => items.openSubtree(id));
  });
  const children = $derived(takesChildren ? items.childrenOf(id) : []);
  // The server's figures stand over the children where there are any, else over the parts alone.
  const subtreeProgress = $derived(item && children.length > 0 ? childrenProgressOf(item, children) : undefined);
  const partsProgress = $derived(item?.progress && children.length === 0 && item.progress.total > 0 ? item.progress : undefined);
  /**
   * The title and the notes edited in place: drawn as text until they have focus, saved when the
   * reader leaves them or presses Enter in the title, restored by Escape. Only what moved is
   * written (offline-sync.md §4.2) - a field repeated unchanged would be queued with a
   * fresh clock and win a merge it never entered.
   *
   * Both the entry and its history come back on their own: the write invalidates `/items`, and the
   * engine matches by prefix - so `/items/{id}` and `/items/{id}/activity` are re-read without
   * either being asked for here. A refresh would be a second read of what is arriving.
   */
  let inlineTitle = $state('');
  let inlineNotes = $state('');
  let isInlineDirty = $state(false);
  $effect(() => {
    if (!item || isInlineDirty) return;
    inlineTitle = item.title;
    inlineNotes = item.notes ?? '';
  });

  /**
   * The notes as drawn: the entry's own until the reader types. Read straight from the entry, so
   * the first frame already holds them - a copy filled by an effect drew the empty placeholder for
   * a frame first.
   */
  const notesShown = $derived(isInlineDirty ? inlineNotes : (item?.notes ?? ''));

  /**
   * Changed meanwhile (UC-SYN-02 check 10): what each text was when the reader began - the notes
   * as the editor showed them when it took the focus, the title as its field opened - so that a
   * leave decides each field three ways (`inlineWriteOf`). A text the reader did not change is not
   * sent back over somebody else's; one both changed is not written until the reader answers the
   * warning: keep the saved version, or overwrite it with theirs.
   */
  let inlineBase: EntryDraft | undefined;
  let notesAtFocus: string | undefined;
  /** The field the warning asks about; it stays asked until answered, also while the dialog is closed. */
  let meanwhileField = $state<TextField | undefined>(undefined);
  let isAsking = $state(false);
  let isOverwriting = $state(false);
  let overwriteFailure = $state<RenderedProblem | undefined>(undefined);
  /** Who last changed the field and when, from the entry's history; the entry's own stamp without it. */
  const meanwhileBy = $derived.by(() => {
    if (!item || !meanwhileField) return undefined;
    const last = history.state.status === 'ready' ? lastChangeOf(history.state.data.data ?? [], meanwhileField) : undefined;
    const stamp = last?.at ?? item.updated_at;
    const at = stamp ? formatDateTime(stamp, messages.locale) : undefined;
    if (last?.actorId && last.actorId === actor.account?.id) return { isReader: true, at };
    return { name: (last?.actorId ? accounts.nameOf(last.actorId) : undefined) ?? t('app.sync.meanwhile.somebody'), at };
  });
  /** The reader's own title while their change of it is not saved: the title field opens with it. */
  const unsavedTitle = $derived(item && isInlineDirty && inlineBase && inlineTitle !== inlineBase.title ? inlineTitle : undefined);
  // A newer saved version while the question is open: the dialog shows it, and it is said.
  let asked: { field: TextField; theirs: string } | undefined;
  $effect(() => {
    const field = meanwhileField;
    const theirs = field && item ? (field === 'title' ? item.title : (item.notes ?? '')) : undefined;
    untrack(() => {
      if (field && theirs !== undefined && asked?.field === field && asked.theirs !== theirs && isAsking) announcer.say(t('app.sync.meanwhile.changed_again'));
      asked = field && theirs !== undefined ? { field, theirs } : undefined;
    });
  });
  // An unanswered warning, or a refused save, holds a text that is not saved: leaving would drop it unseen.
  $effect(() => leaveGuard.hold(() => (meanwhileField || (isInlineDirty && writeFailure) ? 1 : 0)));

  function heldNow(): EntryDraft | undefined {
    return item ? { title: item.title, notes: item.notes ?? '', language: item.content_language ?? '' } : undefined;
  }

  function holdNotesBase() {
    if (!isInlineDirty) notesAtFocus = item?.notes ?? '';
  }

  /** Counts the reader's edits in place, so a save can tell whether one came while it was on its way. */
  let edits = 0;

  function typeNotes(markdown: string) {
    edits += 1;
    const now = heldNow();
    if (!isInlineDirty && now) inlineBase = { ...now, notes: notesAtFocus ?? now.notes };
    inlineNotes = markdown;
    isInlineDirty = true;
  }

  function mineOf(base: EntryDraft): EntryDraft {
    // The language is not edited in place: whatever arrived for it is not the reader's to send.
    return { title: inlineTitle, notes: inlineNotes, language: base.language };
  }

  function settleInline() {
    isInlineDirty = false;
    inlineBase = undefined;
    notesAtFocus = undefined;
    meanwhileField = undefined;
    isAsking = false;
    overwriteFailure = undefined;
  }

  /**
   * Writes what the decision sends. `stale`: the entry moved before the stream said so
   * (`version_conflict`), and it has been read again for the decision to be taken anew - unless it
   * was the last try, when it is drawn as any other refusal is, answered `refused`.
   */
  async function sendInline(id: string, edit: EntryEdit, version: number, isLastTry = false): Promise<'written' | 'stale' | 'refused'> {
    writeFailure = undefined;
    isTitleFailure = false;
    try {
      written = await items.update(id, edit, version);
      announcer.say(t('app.entries.saved_announced'));
      return 'written';
    } catch (error) {
      if ((error as { isVersionConflict?: boolean }).isVersionConflict) {
        await engine.refresh<WorkItem>({ path: itemPath(id, { withEstimate: true }) });
        if (!isLastTry) return 'stale';
      }
      const problem = error as { detailCode?: string };
      writeFailure = renderProblem(error as never, messages);
      isTitleFailure = writeFailure.fields.has('/title') || problem.detailCode === 'items.title_empty';
      return 'refused';
    }
  }

  /** A save on its way: another leave waits for its answer rather than sending the same text twice. */
  let isSaving = false;

  async function commitInline(isRetry = false) {
    if (!item || !isInlineDirty || isAsking || (isSaving && !isRetry)) return;
    if (inlineTitle.trim() === '') {
      writeFailure = renderProblem({ status: 422, code: 'items.title_empty', detailCode: 'items.title_empty', fieldErrors: [] } as never, messages);
      isTitleFailure = true;
      return;
    }
    const now = heldNow() as EntryDraft;
    const base = inlineBase ?? now;
    const { edit, conflicts } = inlineWriteOf(base, mineOf(base), now);
    const [conflict] = conflicts;
    if (conflict) {
      // Nothing is written: the warning asks, and asks again on the next save until answered.
      meanwhileField = conflict;
      overwriteFailure = undefined;
      isAsking = true;
      return;
    }
    if (Object.keys(edit).length === 0) {
      settleInline();
      return;
    }
    // The reader's text stays until it is written: a refused save must not take it off the screen.
    const sent = mineOf(base);
    const editsAtSend = edits;
    isSaving = true;
    const answer = await sendInline(item.id, edit, item.version, isRetry);
    isSaving = false;
    if (answer === 'stale' && !isRetry) {
      void history.refresh();
      // Read again: asked about where both changed the text, written against the newer version where not.
      await commitInline(true);
      return;
    }
    if (answer !== 'written') return;
    // An edit made while the save was on its way - of either field, also back to the text sent - is
    // still the reader's change, saved next against the entry as that write left it, read first.
    if (edits === editsAtSend) {
      settleInline();
      return;
    }
    inlineBase = { ...(inlineBase ?? base), ...('title' in edit ? { title: sent.title } : {}), ...('notes' in edit ? { notes: sent.notes } : {}) };
    await engine.refresh<WorkItem>({ path: itemPath(item.id, { withEstimate: true }) });
    await commitInline();
  }

  /** The field taken as it stands now: what the reader began from, so their own text of it is gone. */
  function rebased(field: TextField, theirs: string): EntryDraft {
    return { ...(inlineBase ?? (heldNow() as EntryDraft)), [field]: theirs };
  }

  /** *Keep the saved version*: the reader's text of the field is dropped and nothing is written for it. */
  async function keepSaved() {
    const field = meanwhileField;
    if (!item || !field || isOverwriting) return;
    const theirs = field === 'title' ? item.title : (item.notes ?? '');
    if (field === 'title') inlineTitle = theirs;
    else inlineNotes = theirs;
    inlineBase = rebased(field, theirs);
    meanwhileField = undefined;
    isAsking = false;
    // The other field may still hold a change of the reader's own: written now, or asked about.
    await tick();
    await commitInline();
  }

  /** *Overwrite with mine*: one write of the reader's text against the version in place. */
  async function overwrite() {
    const field = meanwhileField;
    if (!item || !field || isOverwriting) return;
    const base = rebased(field, field === 'title' ? item.title : (item.notes ?? ''));
    const { edit, conflicts } = inlineWriteOf(base, mineOf(base), heldNow() as EntryDraft);
    // The other field changed by both as well: that one is asked about next, not written unseen.
    const [other] = conflicts;
    if (other) {
      // A question of its own: closed and opened again, so it is announced anew and its focus
      // starts on the safe answer again.
      inlineBase = base;
      overwriteFailure = undefined;
      isAsking = false;
      await tick();
      meanwhileField = other;
      isAsking = true;
      return;
    }
    isOverwriting = true;
    overwriteFailure = undefined;
    const id = item.id;
    try {
      written = await items.update(id, edit, item.version);
    } catch (error) {
      overwriteFailure = renderProblem(error as never, messages);
      announcer.say(t('app.sync.meanwhile.not_written'));
      if ((error as { isVersionConflict?: boolean }).isVersionConflict) await engine.refresh<WorkItem>({ path: itemPath(id, { withEstimate: true }) });
      return;
    } finally {
      isOverwriting = false;
    }
    settleInline();
    announcer.say(t('app.entries.saved_announced'));
  }

  /** The comment an address names: the conversation opens, on a tab that shows it, and the thread finds it. */
  let addressed = $state<string | undefined>(undefined);
  function openOnComment(commentId: string) {
    addressed = commentId;
    mark = 'entry-conversation';
    if (activeTab === 'history' || activeTab === 'notes') activeTab = 'all';
    document.getElementById('entry-conversation')?.scrollIntoView({ block: 'start' });
  }
  $effect(() => {
    const named = addressedComment(comment);
    untrack(() => {
      if (named) openOnComment(named);
      else addressed = undefined;
    });
  });

  function revertInline() {
    if (!item) return;
    inlineTitle = item.title;
    inlineNotes = item.notes ?? '';
    settleInline();
    writeFailure = undefined;
    isTitleFailure = false;
  }



  /**
   * A mention or a card put into the notes where the caret was when the reader left them, and
   * saved as any other change of the notes is (UC-PLN-01 check 7).
   */
  let isMentionOpen = $state(false);

  function insertMention(text: string) {
    notesText?.insert(text);
    void commitInline();
  }

  /** One quiet line after the type: where it stands in the collection (§6.9). */
  // The breadcrumb above names where the entry is; the line beside the key says what it is (task.d):
  // its column where no workflow names a status, then when and by whom it was made.
  const headMeta = $derived.by(() => {
    if (!item) return undefined;
    const maker = item.created_by ? accounts.nameOf(item.created_by) : undefined;
    const date = item.created_at ? formatShortDay(item.created_at.slice(0, 10), messages.locale) : undefined;
    const made = !date ? undefined : maker ? t('app.entry.created_meta', { date, name: maker }) : t('app.entry.created_meta_alone', { date });
    return [!hasWorkflow ? columnName : undefined, made].filter((part): part is string => Boolean(part)).join(' · ') || undefined;
  });
  /** The priority among the head's facts (the scenes' *↑ P2 High*), where the entry holds one of P1-P4. */
  const headPriority = $derived.by(() => {
    const definition = definitions.find((each) => each.key === 'priority');
    const held = (item?.custom_fields as Record<string, unknown> | undefined)?.priority;
    const level = /^P([1-4])\b/.exec(String(held ?? ''))?.[1];
    if (!definition || !level || !carries('CUSTOM_FIELDS')) return undefined;
    const label = valueText(definition, held, fieldReading);
    return label ? { level: Number(level) as 1 | 2 | 3 | 4, label } : undefined;
  });
  /** What the links and the affected items hold, as their sections read it: the marks' counts. */
  let linkCount = $state<number | undefined>(undefined);
  let affectedCount = $state<number | undefined>(undefined);
  /** Jump marks with counts (ET-2). */
  const jumpMarks = $derived.by(() => {
    const marks = [
    ...(!isTypeKnown || carries('NOTES') ? [{ id: 'entry-description', label: t('app.entry.mark_description') }] : []),
    ...(takesChildren ? [{ id: 'entry-parts', label: childLevel ? subtreeHeading : t('app.entry.mark_parts'), count: subtreeProgress ? t('app.view.progress', { done: String(subtreeProgress.done), total: String(subtreeProgress.total) }) : undefined }] : []),
    { id: 'entry-links', label: t('app.entry.mark_links'), count: linkCount ? String(linkCount) : undefined },
    ...(readsOn.includes('ASSETS') ? [{ id: 'entry-affected', label: t('app.entry.mark_affected'), count: affectedCount ? String(affectedCount) : undefined }] : []),
    { id: 'entry-files', label: t('app.entry.mark_files'), count: attachmentCount ? String(attachmentCount) : undefined },
    { id: 'entry-conversation', label: t('app.entry.mark_conversation'), count: commentCount !== undefined ? String(commentCount) : undefined },
    ];
    if (!viewport.isCompact || isInPane) return marks;
    // A phone draws the four marks its scene draws (`task`, `deskentry`); the other sections stand
    // under the description (PHONE_FOLDED), so every one stays reachable and no mark is cut off. A
    // ticket opens on its conversation: replying is the work.
    const shown = marks.filter((each) => !(isDeskEntry ? PHONE_FOLDED.ticket : PHONE_FOLDED.task as readonly string[]).includes(each.id));
    return isDeskEntry ? [...shown.slice(-1), ...shown.slice(0, -1)] : shown;
  });
  /** The rail's sections (ET-1, ET-6): deadlines and *Einordnung* first on a ticket; a module switched off registers none (P-17). */
  // A folded rail section says how many it holds (the scene's *Code 3*): the section's own list
  // read once more, first page only, so a long one says "20+"; one that holds nothing is not drawn.
  type Counted = { data?: readonly unknown[]; page?: { has_more?: boolean } };
  const codeRead = resource<Counted>(untrack(() => codeLinksPath(id)));
  const goalsRead = resourceWhen<Counted>(() => (readsOn.includes('GOALS') ? entryGoalsPath(id) : undefined));
  const approvalsRead = resourceWhen<Counted>(() => (readsOn.includes('SERVICE_DESK') ? entryApprovalsPath(id) : undefined));
  function countOf(read: { state: ResourceState<Counted> }): string | undefined {
    if (read.state.status !== 'ready') return undefined;
    const rows = read.state.data.data ?? [];
    return read.state.data.page?.has_more ? `${rows.length}+` : String(rows.length);
  }

  // What the rail's sections hold, read once more as their components read it (the engine shares
  // the read): a section stands only where it holds something (`railSectionsOf`).
  const slaRead = resourceWhen<Counted>(() => (isDeskEntry ? entrySlaPath(id) : undefined));
  const requesterRead = resourceWhen<unknown>(() => (isDeskEntry ? `/items/${id}/requester` : undefined));
  const provenanceRead = resource<ValueProvenanceList>(untrack(() => provenancePath(id)));
  const RAIL_LOOKS: Partial<Record<string, Pick<RailSection, 'title' | 'tile'>>> = {
    deadlines: { title: 'app.entry.rail_deadlines', tile: { icon: 'clock', product: 'desk' } },
    triage: { title: 'app.entry.rail_triage' },
    details: { title: 'app.entry.rail_details' },
    requester: { title: 'app.entry.rail_requester' },
    approvals: { title: 'app.entry.rail_approvals' },
    time: { title: 'app.entry.rail_time', tile: { icon: 'timer', product: 'time' } },
    goals: { title: 'app.entry.rail_goals', tile: { icon: 'flag', product: 'goals' } },
    'more-fields': { title: 'app.entry.rail_more' },
    code: { title: 'app.entry.rail_code' },
    origin: { title: 'app.entry.rail_origin' },
  };
  const railSections = $derived.by((): RailSection[] =>
    railSectionsOf({
      isDeskEntry,
      triageRows: carries('CUSTOM_FIELDS') ? triageRows.length : 0,
      holdsDetails,
      formGroups: isTypeKnown && isTypeOffered ? formGroups : [],
      emptyFields: isTypeKnown && isTypeOffered ? emptyCount : 0,
      modulesOn: readsOn,
      deadlines: slaRead.state.status === 'ready' ? (slaRead.state.data.data ?? []).length : undefined,
      hasRequester: requesterRead.state.status === 'ready',
      approvals: countOf(approvalsRead),
      goals: countOf(goalsRead),
      code: countOf(codeRead),
      hasOrigin: provenanceRead.state.status === 'ready' && aiFields(provenanceRead.state.data.data).length > 0,
    }).map((place) => {
      const look = RAIL_LOOKS[place.id];
      return {
        id: place.id,
        title: place.name ?? t(look?.title ?? place.id),
        ...(look?.tile ? { tile: look.tile } : {}),
        ...(place.count !== undefined ? { count: place.count } : {}),
        ...(place.isFolded !== undefined ? { isFolded: place.isFolded } : {}),
      };
    }),
  );

  // On a phone the head draws no ⋯ of its own: its menu goes to the bar (ADR-0061 §1), as the
  // page head handed it over before.
  $effect(() => {
    if (!item || isInPane || !viewport.isCompact) return;
    const title = item.title;
    const items = entryMenu;
    untrack(() => page.offer({ label: t('app.workspace.actions', { name: title }), items, onselect: chooseFromMenu, opener: 'entry-menu' }));
    return () => page.offer(undefined);
  });

  /** The description's editor and the formatting bar it takes (E-3). */
  let notesText = $state<RichText | undefined>(undefined);
  const NOTE_FORMATS: readonly { id: Format; icon: IconName }[] = [
    { id: 'bold', icon: 'bold' }, { id: 'italic', icon: 'italic' }, { id: 'strike', icon: 'strikethrough' }, { id: 'code', icon: 'code' },
    { id: 'link', icon: 'link' }, { id: 'list', icon: 'list' }, { id: 'checklist', icon: 'list-checks' }, { id: 'quote', icon: 'quote' },
  ];

  function rename(title: string, opened: string) {
    edits += 1;
    const now = heldNow();
    // The title the field opened with is what the reader began from, whatever arrived since -
    // unless the reader had already changed it unsaved: then where they began the first time.
    const began = isInlineDirty && inlineBase ? inlineBase : now;
    if (now && began) inlineBase = { ...began, title: began !== now && inlineTitle !== began.title ? began.title : opened };
    inlineTitle = title;
    isInlineDirty = true;
    void commitInline();
  }
</script>

{#if entry.state.status === 'loading' || entry.state.status === 'idle' || isFindingRequest}
  <div aria-busy="true"><Skeleton lines={3} /></div>
{:else if failure}
  <FailureState problem={failure} onRetry={() => entry.refresh()} />
{:else if !item}
  <EmptyState kind="filtered" title={t('app.item.not_found')} />
{:else}
  <!-- A file dropped anywhere on the entry is attached (ET-4); the button under *Files* is the
       way without a drag. Display-less, so the page's layout is the DetailPage's own. -->
  <div class="entry-drop" role="presentation" ondragover={dragOver} ondragleave={dragLeave} ondrop={dropFiles}>
  {#if isDropping}<div class="drop-veil" aria-hidden="true"><span>{t('app.media.drop_anywhere')}</span></div>{/if}
  <DetailPage {isInPane} details={railSections.length > 0 ? rail : undefined}>
  {#snippet top()}
    <ReplicaMark state={entry.state} />
    <ConflictStrip itemId={item.id} />
    {#if meanwhileField && meanwhileBy}
      <MeanwhileDialog
        bind:isOpen={isAsking}
        field={meanwhileField}
        theirs={meanwhileField === 'title' ? item.title : (item.notes ?? '')}
        mine={meanwhileField === 'title' ? inlineTitle : inlineNotes}
        by={meanwhileBy}
        failure={overwriteFailure}
        {isOverwriting}
        onkeep={() => void keepSaved()}
        onoverwrite={() => void overwrite()}
        {onnavigate}
      />
    {/if}

    <!-- One object, one shape (WB-1, §6.9): the head spans the full width - key with its product's
         tile, type, the title edited in place, and the action bar: status with its steps, the next
         step, person, due date, the one deadline chip, ⋯. Only under it the page splits. -->
    <!-- A workflow in force with its module off: said once above the head, as the approved design
         draws it; the head's paused state refers to this notice instead of repeating it. -->
    {#if isWorkflowPaused}
      <div class="paused-notice" id={pausedNoticeId} data-paused-notice>
        <Banner tone="info" icon="pause" title={t('app.entries.workflow_paused_title')}>{t('app.entries.workflow_paused_text')}</Banner>
      </div>
    {/if}
    <!-- `data-tour`: where the tour points for "what an entry carries". In a place with levels the
         level's symbol stands before the title (#s7), and a shape's name beside the key would say
         less than it; a type of the workspace's own still stands there. -->
    <div class="head" data-tour="entry" data-celebrating={moment && moment.item.id === item.id ? '' : undefined}>
      {#if moment && moment.item.id === item.id}
        <CelebrationSlot current={moment} />
      {/if}
      {#if !carries('COVER')}
        <!-- A cover the type does not carry here stays stored and is not drawn. -->
      {:else if item.cover?.kind === 'IMAGE' && media.coverUrl(coverImageIdOf(item.cover), Date.now())}
        <img class="cover-image" src={media.coverUrl(coverImageIdOf(item.cover), Date.now())} alt="" />
      {:else if item.cover?.kind === 'COLOR' && item.cover.color_token}
        <div class="cover-stripe" data-token={item.cover.color_token} aria-hidden="true"></div>
      {/if}
      <ObjectHead
        objectKey={isDeskEntry ? { label: ticketKey ?? typeName(item.type), icon: 'inbox', product: 'desk' } : { label: ticketKey ?? typeName(item.type), icon: ownMark?.icon ?? 'square-check', color: ownMark?.colorToken ?? 'brand' }}
        type={levelLook && !(itemType && !itemType.system) ? undefined : { label: itemType?.name ?? typeName(item.type) }}
        mark={ownMark ? { icon: ownMark.icon, color: ownMark.colorToken } : undefined}
        meta={headMeta}
        title={item.title}
        {unsavedTitle}
        titleLabel={t('app.entries.new_title')}
        editTitleLabel={isWritable ? t('app.entry.edit_title') : undefined}
        onrename={isWritable ? rename : undefined}
        next={statusNext}
        secondary={statusSecond}
        person={carries('ASSIGNMENT') || carries('MEMBERS') ? (item.assignee_id ? { name: accounts.nameOf(item.assignee_id) ?? t('app.people.unnamed'), src: accounts.pictureOf(item.assignee_id) } : { emptyLabel: t('app.entry.nobody') }) : undefined}
        due={carries('DUE_DATE') && headDates ? { label: headDates } : undefined}
        deadline={isPhoneTicket ? undefined : deadlineChip}
        facts={headFacts}
        trail={isInPane ? undefined : headTrail}
        tools={headTools}
        menu={{ label: t('app.workspace.actions', { name: item.title }), items: entryMenu, onselect: chooseFromMenu, opener: 'entry-menu' }}
        isCompact={isInPane}
        isDone={item.completion?.is_completed === true}
        hasStepOnPhone={isWorkflowPaused}
        onopenstatus={() => entryStatus?.openMenu()}
      >
        {#snippet status()}
          {#key item.id}<EntryStatus bind:this={entryStatus} {item} bind:runs={hasWorkflow} bind:next={statusNext} bind:second={statusSecond} offersSecond={isDeskEntry} oncomplete={() => void toggleCompleted()} disabledReason={isChangeable ? frozenReason : (roleReason ?? frozenReason)} reasonSaidAt={readOnlyReason ? readOnlyNoticeId : undefined} bind:isPaused={isWorkflowPaused} pausedSaidAt={pausedNoticeId} {onnavigate} />{/key}
        {/snippet}
      </ObjectHead>
      <!-- A ticket's deadlines stand under its head on a phone, each a line (the `deskentry` phone scene). -->
      {#if isPhoneTicket}
        <div class="phone-deadlines" data-phone-deadlines>{#key item.id}<EntryDeadlines itemId={item.id} bind:chip={deadlineChip} />{/key}</div>
      {/if}
      <!-- On a phone the head's top row stays hidden (WB-8): the ask stays under it, the link's and
           the key's copy are rows of the bar's ⋯. -->
      {#if viewport.isCompact && hasAi}
        <div class="phone-tools"><AiAsk {item} place="title" mayChange={isWritable} standing={standingAt('title')} ontranslate={() => (isTranslating = true)} /></div>
      {/if}
      {#if writeFailure && isTitleFailure}
        <p class="failure" role="alert">{writeFailure.message}</p>
      {/if}
      {#if hasAi}
        <AiPlace {item} place="title" proposals={proposalsAt('title')} mayChange={isWritable} onclose={closeProposal} />
        {#if isTranslating}
          <TranslatePanel {item} {languages} onclose={() => (isTranslating = false)} />
        {/if}
      {/if}
      <!-- Kudos on a finished entry (UC-WRK-29 check 5): nothing is read or drawn while the
           celebrations are off (check 7), or while the entry is open. -->
      {#if kudosOffer(item, signedIn.account?.id, celebration.isOn) !== 'none'}
        {#key `${item.id}:${item.completion?.completed_by}`}<EntryKudos {item} />{/key}
      {/if}
      {#if writeFailure && !isTitleFailure}
        <p class="failure" role="alert">{writeFailure.message}</p>
      {/if}
      {#if completionFailure}
        <p class="failure" role="alert">{completionFailure.message}</p>
      {/if}
      {#if readOnlyReason}
        <!-- Why there is nothing to press: said once, not on every control (UC-WRK-22 check 2,
             UC-WRK-32 check 4). An entry archived in its own right offers the way back to whoever
             may take it. -->
        <ReadOnlyNotice text={readOnlyReason} textId={readOnlyNoticeId} icon={roleReason ? 'eye' : 'lock'}>
          {#snippet action()}
            {#if !roleReason && !isCollectionArchived && item.archived_at && isChangeable}
              <Button size="sm" tone="secondary" onclick={() => void unarchive()}>{t('app.entries.unarchive')}</Button>
            {/if}
          {/snippet}
        </ReadOnlyNotice>
      {/if}
    </div>
  {/snippet}

    <!-- The main column (ET-1): what can grow - description, parts, links, affected items, files,
         conversation - under jump marks with counts (ET-2); on a phone the marks are the switch
         and one section shows (§7). -->
    <div class="entry-main" data-show={mark} data-kind={isDeskEntry ? 'ticket' : 'task'}>
      <JumpMarks label={t('app.entry.marks', { key: ticketKey ?? item.title })} marks={jumpMarks} bind:current={mark} />

      <!-- An activity carries no notes (`domain-model.md` §2): no description section at all. -->
      {#if !isTypeKnown || carries('NOTES')}
      <FoldingSection id="entry-description" title={t('app.entry.mark_description')} fold={{ kind: 'lines', lines: 12 }} showAllLabel={t('app.entry.show_more')} showLessLabel={t('app.entry.show_less')} actions={isTypeKnown && carries('NOTES') && isWritable ? notesActions : undefined}>
        {#snippet children()}
        <!-- An activity carries no notes (`domain-model.md` §2), and a field whose every save is
             refused is not a field. Before the manifest is read the field is pending. Read as
             formatted text, written in place in the pages' editor, stored as Markdown (E-3). -->
        {#if !isTypeKnown}
          {#if !typeFailure}<div class="pending" aria-busy="true"><Skeleton lines={3} /></div>{/if}
        {:else if carries('NOTES') && (isWritable || notesShown.trim() !== '')}
          {#key item.id}
            <!-- The notes as the editor showed them when it took the focus: what the reader began from. -->
            <div class="notes-field" onfocusin={holdNotesBase}>
            <RichText
              bind:this={notesText}
              value={notesShown}
              label={t('app.entries.notes')}
              placeholder={t('app.item.notes_placeholder')}
              editable={isWritable}
              lang={entryLang}
              {onnavigate}
              onchange={typeNotes}
              oncommit={() => void commitInline()}
              onescape={revertInline}
            />
            </div>
          {/key}
          {#if isWritable}
            <MentionDialog bind:isOpen={isMentionOpen} selfId={item.id} oninsert={insertMention} />
          {/if}
        {:else if mayChangeHere !== undefined || readOnlyReason !== undefined}
          <!-- Not while the role is read: an entry that turns out writable would say "empty" first. -->
          <p class="quiet">{t('app.item.notes_placeholder')}</p>
        {/if}
        {#if hasAi && isTypeKnown && carries('NOTES')}
          <AiPlace {item} place="notes" proposals={proposalsAt('notes')} mayChange={isWritable} onclose={closeProposal} />
        {/if}
        {/snippet}
      </FoldingSection>
      {/if}

      {#if !isTypeKnown}
        {#if !typeFailure}<div class="pending" aria-busy="true"><Skeleton lines={4} /></div>{/if}
      {:else if takesChildren}
        <!-- The whole subtree (decisions 6 and 7): the same tree the expanded list draws, one level
             down, with the line to type at its foot - the capture field in place (C-4). -->
        <div data-tour="levels">
          <FoldingSection id="entry-parts" title={subtreeHeading} count={subtreeProgress ? t('app.view.progress', { done: String(subtreeProgress.done), total: String(subtreeProgress.total) }) : undefined} progress={subtreeProgress} actions={partsActions}>
            {#if hasAi}
              <AiPlace {item} place="steps" proposals={proposalsAt('steps')} mayChange={isChangeable && !isCollectionArchived} onclose={closeProposal} />
            {/if}
            <EntryList bind:this={subtree} collectionId={item.collection_id} root={item} rowLimit={8} isReadOnly={isCollectionArchived} readOnlyReason={isCollectionArchived ? readOnlyReason : undefined} readOnlyNoticeId={readOnlyNoticeId} {onnavigate} mayShare={mayShareHere} changeRefusal={changeRefusalOf} mayCreate={mayCreateHere} isAddedInPlace lookOf={(key) => levelLooksHere.get(key)} />
            {#if mayCreateHere && !isCollectionArchived && item.collection_id}
              <div class="parts-capture" data-parts-capture>
                <CaptureDialog inPlace={{ collectionId: item.collection_id, parentId: item.id, parentTitle: item.title, types: heldTypes, keepsOpen: true }} inPlaceLabel={childLevel && levelLooksHere.get(childLevel) ? t('app.entries.add_named_in', { name: levelLooksHere.get(childLevel)?.name ?? '', group: item.title }) : heldTypes.length === 1 ? t('app.entries.add_named_in', { name: typeName(heldTypes[0] ?? ''), group: item.title }) : t('app.entries.add_in', { group: item.title })} />
              </div>
            {/if}
          </FoldingSection>
        </div>
      {/if}

      <!-- The parts in other places (UC-WRK-48 check 3): only where the server answers one. -->
      {#if isTypeKnown}
        {#key item.id}<PartsList itemId={item.id} section={{ id: 'entry-parts-elsewhere', title: t('app.level.parts') }} progress={partsProgress} lookOf={(level) => (level ? levelLooksHere.get(level) : undefined)} {onnavigate} />{/key}
      {/if}

      <!-- Links from both sides, backlinks and what the notes mention (UC-PLN-01), grouped by
           relation. Keyed, so each entry reads its own. -->
      <section id="entry-links" class="plain" tabindex="-1">{#key item.id}<LinksSection {item} mayChange={isWritable} bind:count={linkCount} />{/key}</section>
      <!-- The configuration items it is about, where the assets module is on (UC-AST-09 check 6). -->
      {#if readsOn.includes('ASSETS')}
        <section id="entry-affected" class="plain" tabindex="-1">{#key item.id}<AffectedCis itemId={item.id} mayChange={isWritable} bind:count={affectedCount} hubId={hub?.id} />{/key}</section>
      {/if}
      <!-- One place for files (ET-4): uploaded and linked together - the store's files by address
           (UC-INT-14 checks 1, 2), the attachments readable by whoever reads the entry. -->
      <FoldingSection id="entry-files" title={t('app.entry.mark_files')} count={attachmentCount ? String(attachmentCount) : undefined} actions={isFilesFolding ? undefined : filesActions}
        fold={isFilesFolding ? { kind: 'rows', total: attachmentCount ?? 0, limit: FILES_FOLD_AT } : undefined}
        showAllLabel={t('app.entry.show_all', { count: String(attachmentCount ?? 0) })} showLessLabel={t('app.entry.show_less')}>
        {#snippet children(shown)}
          {#snippet attached(linked: Snippet, linkedCount: number)}
            <div data-entry-attachments><AttachmentPanel bind:this={attachmentPanel} {item} ownerKey={ticketKey} isChangeable={isWritable} view={filesShown} shownRows={shown.hidden > 0 ? shown.end : undefined} lead={linked} leadCount={linkedCount} /></div>
          {/snippet}
          {#key item.id}<EntryFiles itemId={item.id} mayChange={isWritable} view={filesShown} attachments={carries('ATTACHMENTS') && (isWritable || attachmentCount) ? attached : undefined} />{/key}
        {/snippet}
      </FoldingSection>

      <!-- The conversation (§6.9): *All* first - the posts with what happened between them as quiet
           rows -, then the posts, then the history; on a ticket replies and internal notes apart. -->
      <FoldingSection id="entry-conversation" title={t('app.entry.mark_conversation')} count={commentCount !== undefined ? String(commentCount) : undefined}>
        <Tabs label={t('app.entry.conv_label')} tabs={conversationTabs} selected={shownTab} onselect={(chosen) => (activeTab = chosen)}>
          {#if shownTab !== 'history'}
            {#if hasAi && shownTab !== 'notes'}
              <!-- What the discussion came to: a reading aid (UC-AI-04 check 8). -->
              <div class="field-ai"><AiAsk {item} place="comments" mayChange={isWritable} {hasComments} standing={standingAt('comments')} /></div>
              <AiPlace {item} place="comments" proposals={proposalsAt('comments')} mayChange={isWritable} onclose={closeProposal} />
            {/if}
            <!-- Keyed on the desk too: the panel reads the desk's snippets and macros once, and whether an entry is a
                 desk's is known only after the manifest and its collection arrive. -->
            {#key `${shownTab}/${isDeskEntry}`}
              <CommentPanel {item} path={peoplePath} mayComment={frozenReason === undefined ? mayCommentHere : false} isClosed={frozenReason !== undefined}
                isDesk={isDeskEntry} show={shownTab === 'all' ? 'all' : shownTab === 'replies' ? 'replies' : shownTab === 'notes' ? 'notes' : 'comments'} events={quietRows} requester={requesterName} {addressed} />
            {/key}
          {:else}
            <Stack gap="150">
              {#if historyFailure}
                <FailureState problem={historyFailure} onRetry={() => history.refresh()} />
              {:else if history.state.status === 'loading' || history.state.status === 'idle'}
                <div aria-busy="true"><Skeleton lines={3} /></div>
              {:else}
                <ActivityFeed label={t('app.activity.label')} {steps} emptyLabel={t('app.activity.none')} />
                <!-- Cursor pagination, never a page number; drawn whole after the last page so its
                     live region keeps the sentence about it. -->
                {#if hasMore || historyArrived}
                  <LoadMore label={t('app.activity.more')} {hasMore} arrivedLabel={historyArrived} failedLabel={historyMoreFailed} onLoadMore={() => void moreHistory()} />
                {/if}
              {/if}
            </Stack>
          {/if}
        </Tabs>
      </FoldingSection>
    </div>
  </DetailPage>
  </div>

  {#snippet headTrail()}
    <Breadcrumb label={t('app.workspace.trail')} {trail} expandLabel={t('app.workspace.expand_trail')} onnavigate={goTo} />
  {/snippet}

  {#snippet headTools()}
    {#if hasAi}<AiAsk {item} place="title" mayChange={isWritable} standing={standingAt('title')} ontranslate={() => (isTranslating = true)} />{/if}
    <IconButton icon="link" label={t('app.entry_menu.copy_link')} size="sm" tone="subtle" data-copy-link onclick={() => chooseFromMenu('copy-link')} />
    <!-- The panel's switch, the way back: where an entry could open beside its list, *Side panel*
         opens this one there and every one after it (design-system.md §11.8). -->
    {#if !isInPane && viewport.isLarge && item?.collection_id}
      {@const collectionId = item.collection_id}
      <ViewSwitcher
        label={t('app.pane.view')}
        isIconOnly
        views={[
          { id: 'panel', label: t('app.pane.view_panel'), icon: 'panel-right' },
          { id: 'page', label: t('app.pane.view_page'), icon: 'maximize-2' },
        ]}
        selected="page"
        onselect={(chosen) => {
          if (chosen !== 'panel' || !item) return;
          device.setOpenMode('panel');
          onnavigate?.(`/collections/${collectionId}?item=${item.id}`);
        }}
      />
    {/if}
  {/snippet}

  {#snippet headFacts()}
    {#if headPriority}<span class="fact" data-head-priority><PriorityMark level={headPriority.level} label={headPriority.label} /></span>{/if}
    <!-- The column is changed through the status button (by level, UC-FLW-06); a reader who may not
         change it still reads where it stands. -->
    {#if item && !hasWorkflow && !isWritable && columnName}
      <span class="fact"><Icon name="columns-3" size="sm" />{columnName}</span>
    {/if}
    {#if item?.archived_at}<span class="fact"><Icon name="archive" size="sm" />{t('app.entries.archived_label')}</span>{/if}
  {/snippet}

  {#snippet notesActions()}
    <span class="format" role="group" aria-label={t('app.entry.format')}>
      {#each NOTE_FORMATS as each (each.id)}
        <IconButton icon={each.icon} label={t(`app.entry.format_${each.id}`)} size="sm" tone="subtle" onclick={() => notesText?.format(each.id)} />
      {/each}
      <IconButton icon="at-sign" label={t('app.mentions.insert')} size="sm" tone="subtle" data-mention-entry onclick={() => (isMentionOpen = true)} />
    </span>
    {#if hasAi && isChangeable && item}<AiAsk {item} place="notes" mayChange={isWritable} standing={standingAt('notes')} />{/if}
  {/snippet}

  {#snippet filesActions()}
    <span class="files-view" role="group" aria-label={t('app.entry.files_view')}>
      <IconButton icon="layout-grid" size="sm" tone="subtle" label={t('app.entry.files_grid')} aria-pressed={filesView === 'grid'} onclick={() => chooseFilesView('grid')} />
      <IconButton icon="list" size="sm" tone="subtle" label={t('app.entry.files_list')} aria-pressed={filesView === 'list'} onclick={() => chooseFilesView('list')} />
    </span>
  {/snippet}

  {#snippet partsActions()}
    {#if children.length > 0}
      <Button size="sm" tone="subtle" onclick={() => { isSubtreeOpen = !isSubtreeOpen; subtree?.expandAll(isSubtreeOpen); }}>
        {isSubtreeOpen ? t('app.item.collapse_all') : t('app.item.expand_all')}
      </Button>
    {/if}
    {#if hasAi && item}
      <AiAsk {item} place="steps" mayChange={isChangeable && !isCollectionArchived} standing={standingAt('steps')} />
    {/if}
  {/snippet}

  <!-- The property rail (ET-1, E-2): only properties and short tools, in the form's groups; on a
       ticket the deadlines on top, then *Einordnung*. Empty and rarely used sections fold. On a
       phone it is the sheet behind *All properties*. -->
  {#snippet rail()}
    <div class="rail" data-pane={isInPane ? '' : undefined}>
      <PropertyRail
        label={t('app.item.details')}
        sections={railSections}
        section={railSection}
        foldLabel={(title) => t('app.entry.fold', { title })}
        unfoldLabel={(title) => t('app.entry.unfold', { title })}
        allLabel={t('app.entry.all_properties', { count: String(setCount + railSections.length) })}
        summary={viewport.isCompact && !isInPane ? phoneProperties : undefined}
        sheetTitle={t('app.entry.all_properties_title')}
        closeLabel={t('app.workflows.close')}
      />
    </div>
  {/snippet}

  <!-- #s7 at 390: the entry's place and its plan in view above *All properties*, the rest behind it. -->
  {#snippet phoneProperties()}
    <div class="rows" data-phone-properties>{@render detailRows('phone')}</div>
  {/snippet}

  {#snippet railSection(section: RailSection)}
    {#if !item}
      <!-- nothing -->
    {:else if section.id === 'deadlines'}
      {#key item.id}<EntryDeadlines itemId={item.id} bind:chip={deadlineChip} />{/key}
    {:else if section.id === 'triage'}
      <div class="rows triage" role="group" aria-label={t('app.item.triage')} data-entry-triage>
        {#each triageRows as row (row.definition.id)}{@render fieldRow(row)}{/each}
      </div>
    {:else if section.id === 'details'}
      <div class="details" data-details>
        <div class="rows">
          {#if isTypeKnown && isTypeOffered}
            {@render detailRows('set')}
          {:else if isTypeKnown}
            <p class="unread" role="status">{offer.refusal({ code: 'items.type_unsupported', params: { item_type: item.type } })}</p>
          {:else if typeFailure}
            <p class="unread" role="status">{t('app.item.type_unread')}</p>
            <FailureNote problem={typeFailure} />
          {:else}
            <div class="pending" aria-busy="true"><Skeleton lines={6} /></div>
          {/if}
        </div>
      </div>
    {:else if section.id.startsWith('form:')}
      <!-- A section of the type's form, as its own group of the rail (task.d's *Acceptance*, *Planning*). -->
      <div class="rows" data-form-section={section.id.slice('form:'.length)}>
        {#each formGroups.find((group) => `form:${group.key}` === section.id)?.rows ?? [] as row (row.definition.id)}{@render fieldRow(row)}{/each}
      </div>
    {:else if section.id === 'more-fields'}
      <!-- The fields with nothing set, one press away (ET-1). -->
      <div class="details" data-details data-more-fields>
        <div class="rows" use:keepEmpty>{@render detailRows('empty')}</div>
      </div>
    {:else if section.id === 'requester'}
      {#key item.id}<RequesterPanel {item} onnavigate={(path) => onnavigate?.(path)} />{/key}
    {:else if section.id === 'approvals'}
      {#key item.id}<EntryApprovals itemId={item.id} />{/key}
    {:else if section.id === 'time'}
      {#key item.id}<EntryTimer itemId={item.id} onnavigate={(path) => onnavigate?.(path)} />{/key}
    {:else if section.id === 'goals'}
      {#key item.id}<EntryGoals itemId={item.id} />{/key}
    {:else if section.id === 'code'}
      {#key item.id}<EntryCode itemId={item.id} />{/key}
    {:else if section.id === 'origin'}
      {#key item.id}<EntryProvenance itemId={item.id} />{/key}
    {/if}
  {/snippet}
{/if}

{#snippet dueAsk()}
  {#if item}<AiAsk {item} place="due" mayChange={isWritable} standing={standingAt('due')} />{/if}
{/snippet}
{#snippet dueBelow()}
  {#if item}<AiPlace {item} place="due" proposals={proposalsAt('due')} mayChange={isWritable} onclose={closeProposal} />{/if}
{/snippet}
{#snippet labelsAsk()}
  {#if item}<AiAsk {item} place="labels" mayChange={isWritable} choices={aiChoices} standing={standingAt('labels')} />{/if}
{/snippet}
{#snippet levelField()}
  {#if item && levelLook}
    <LevelChip name={levelLook.name} shape={item.type} colorToken={levelLook.colorToken} />
    {#if levelFailure}<p class="failure" role="alert">{levelFailure}</p>{/if}
  {/if}
{/snippet}
{#snippet parentPanel()}
  {#if item}
    {@const current = item.part_of?.available ? (item.part_of.title ?? '') : undefined}
    <ParentPanel
      levelName={levelLooksHere.get(item.level ?? '')?.name ?? item.level ?? ''}
      above={levelsAbove}
      entryId={item.id}
      collectionId={item.collection_id ?? ''}
      {current}
      offline={partOfOffline}
      failure={partOfFailure}
      onset={(parent) => { const id = item?.id; const version = item?.version; if (id && version !== undefined) void writePartOf(() => items.setPartOf(id, parent.id, version), t('app.level.parent_given', { title: parent.title })); }}
      onclear={() => { const id = item?.id; const version = item?.version; if (id && version !== undefined) void clearPartOf(id, version); }}
    />
  {/if}
{/snippet}
{#snippet parentValue()}
  <!-- #s7's chip whole, and for whoever may change a parent in another place the pencil after it,
       on a line of its own where the rail is narrow. -->
  <span class="parent-value">
    {@render parentChip()}
    {#if item && mayTakePartOf && item.part_of?.available}
      <ParentEditor label={t('app.level.parent_change_of', { title: item.title })} title={t('app.level.parent')}>{@render parentPanel()}</ParentEditor>
    {/if}
  </span>
{/snippet}
{#snippet parentChip()}
  {#if parentField?.variant === 'parent'}
    {@const look = parentField.level ? levelLooksHere.get(parentField.level) : undefined}
    {@const parentId = parentField.id}
    <ParentChip
      title={parentField.title}
      icon={look?.icon ?? shapeIcon(parentField.type)}
      colorToken={look?.colorToken}
      place={parentField.place}
      href={`/items/${parentId}`}
      onOpen={onnavigate ? () => onnavigate?.(`/items/${parentId}`) : undefined}
      isTrashed={parentField.isTrashed}
      trashedLabel={t('app.level.parent_trashed')}
      isHidden={parentField.isHidden}
      hiddenLabel={t('app.level.hidden')}
    />
  {:else}
    <ParentChip variant="not-available" title={t('app.level.not_available')} />
  {/if}
{/snippet}
{#snippet labelChips()}
  <span class="chips">{#each carriedLabels as label (label.id)}<LabelChip name={label.name} colorToken={label.color_token} description={label.description} />{/each}</span>
{/snippet}
{#snippet labelsBelow()}
  {#if item}<AiPlace {item} place="labels" proposals={proposalsAt('labels')} mayChange={isWritable} onclose={closeProposal} />{/if}
{/snippet}

{#snippet detailRows(which: 'set' | 'empty' | 'phone')}
  {#if item}
            {@const among = which === 'phone' ? 'set' : which}
            {#if which !== 'empty' && parentField}
              <DetailRow id="parent" label={t('app.level.parent')} isWideValue value={parentField.variant === 'parent' ? (parentField.place ? t('app.level.parent_elsewhere', { title: parentField.title, place: parentField.place }) : parentField.title) : t('app.level.not_available')} shown={parentValue} isReadOnly>
                {#snippet children()}{/snippet}
              </DetailRow>
            {/if}
            {#if which === 'empty' && mayTakePartOf && !item.part_of}
              <DetailRow id="parent" label={t('app.level.parent')}>{@render parentPanel()}</DetailRow>
            {/if}
            {#if which !== 'empty' && item.level && levelLook}
              <DetailRow id="level" label={t('app.level.level')} value={levelLook.name} shown={levelField} isReadOnly>
                {#snippet children()}{/snippet}
              </DetailRow>
            {/if}
            {#if standsIn(among, 'assignee') && (carries('ASSIGNMENT') || carries('MEMBERS'))}
              <DetailRow id="assignee" label={t('app.people.assignee')} value={item.assignee_id ? (accounts.nameOf(item.assignee_id) ?? t('app.people.unnamed')) : undefined} isReadOnly={!isWritable}>
                <AssigneePanel {item} path={peoplePath} />
              </DetailRow>
            {/if}
            {#if standsIn(among, 'due') && carries('DUE_DATE')}
              <!-- One row, because `DuePanel` is one editor: it writes the start and the due
                   together, and two rows opening it showed the reader the other date wherever
                   they pressed. -->
              <DetailRow id="due" label={t('app.due.title')} value={datesShort} title={datesValue} isReadOnly={!isWritable} ask={hasAi ? dueAsk : undefined} below={hasAi ? dueBelow : undefined}>
                <DuePanel {item} />
              </DetailRow>
            {/if}
            {#if which !== 'empty' && item.estimate}
              <!-- #s7's *Points 5*: answered only where the hub uses Estimates; set where sprints are planned. -->
              <DetailRow id="estimate" label={t('app.list.col_estimate')} value={estimateWord(item.estimate)} isReadOnly>
                {#snippet children()}{/snippet}
              </DetailRow>
            {/if}
            {#if which !== 'phone'}
            {#if standsIn(which, 'amount') && offersAmount}
              <DetailRow id="amount" label={t('app.entries.amount_label')} value={item.amount ?? undefined} isReadOnly={!isChangeable}>
                <AmountPanel {item} disabledReason={frozenReason} />
              </DetailRow>
            {/if}
            {#if standsIn(which, 'labels') && carries('LABELS')}
              <DetailRow id="labels" label={t('app.labels.choose')} value={carriedLabels.length > 0 ? carriedLabels.map((label) => label.name).join(', ') : undefined} shown={carriedLabels.length > 0 ? labelChips : undefined} isReadOnly={!isWritable} ask={hasAi ? labelsAsk : undefined} below={hasAi ? labelsBelow : undefined}>
                <LabelsPanel {item} />
              </DetailRow>
            {/if}
            {#if standsIn(which, 'reminders') && carries('REMINDER')}
              <DetailRow id="reminders" label={t('app.reminders.title')} value={reminderCount > 0 ? t('app.item.reminders_count', { count: String(reminderCount) }) : undefined} isReadOnly={!isWritable}>
                <LazyView load={entryParts.ReminderPanel} props={{ item, path: peoplePath }} />
              </DetailRow>
            {/if}
            {#if standsIn(which, 'recurrence') && carries('RECURRENCE')}
              <DetailRow id="recurrence" label={t('app.recurrence.title')} value={repeatValue} isReadOnly={!isWritable}>
                <LazyView load={entryParts.RecurrencePanel} props={{ item }} />
              </DetailRow>
            {/if}
            {#if which === 'set' && itemType && typeChoices.length > 1}
              <DetailRow id="entry-type" label={t('app.item.entry_type')} value={entryTypeName(itemType)} isReadOnly={!isWritable}>
                <Stack gap="150">
                  <Select label={t('app.item.entry_type')} bind:value={typeDraft} options={typeChoices.map((each) => ({ value: each.key, label: entryTypeName(each) }))} />
                  <div>
                    <Button size="sm" onclick={() => void saveType()}>{t('app.workspace.save')}</Button>
                  </div>
                </Stack>
                {#if typeDrops}
                  <TypeDropsDialog bind:isOpen={isTypeDropsOpen} typeName={typeDraftName} fields={typeDrops.fields} isConfirmable={typeDrops.isConfirmable} onconfirm={() => void saveType(true)} />
                {/if}
              </DetailRow>
            {/if}
            {#if standsIn(which, 'language')}
            <DetailRow id="language" label={t('app.entries.language')} value={item.content_language ? languageName(item.content_language, messages.locale) : undefined} isReadOnly={!isWritable}>
              <Stack gap="150">
                <LanguagePicker
                  {languages}
                  bind:value={languageDraft}
                  label={t('app.entries.language')}
                  hint={t('app.entries.language_hint')}
                  otherLabel={t('app.entries.language_other')}
                  tagLabel={t('app.entries.language_tag')}
                  tagHint={t('app.entries.language_tag_hint')}
                />
                <div>
                  <Button size="sm" onclick={() => void saveLanguage()}>{t('app.workspace.save')}</Button>
                </div>
              </Stack>
            </DetailRow>
            {/if}
            {#if standsIn(which, 'cover') && carries('COVER')}
              <DetailRow id="cover" label={t('app.media.cover')} value={item.cover ? t(`app.item.cover_${item.cover.kind}`) : undefined} isReadOnly={!isWritable}>
                <LazyView load={entryParts.CoverPanel} props={{ item }} />
              </DetailRow>
            {/if}
            {#if standsIn(which, 'attachments') && carries('ATTACHMENTS') && (isWritable || attachmentCount)}
              <DetailRow id="attachments" label={t('app.media.attachments')} value={attachmentCount ? t('app.item.attachments_count', { count: String(attachmentCount) }) : undefined}>
                <!-- Readable and downloadable by whoever reads the entry, archived or not; attaching and
                     detaching only where it may be written. -->
                <AttachmentPanel {item} isChangeable={isWritable} />
              </DetailRow>
            {/if}
            {#if which === 'set'}
              {#each customShown.filter((row) => !formSectionOf.has(row.key) && isCustomSet(row)) as row (row.definition.id)}{@render fieldRow(row)}{/each}
            {:else}
              {#each emptyCustomRows as row (row.definition.id)}{@render fieldRow(row)}{/each}
            {/if}
            {/if}
  {/if}
{/snippet}

{#snippet fieldRow(row: (typeof fieldRows)[number])}
  {#if item}
    {@const definition = row.definition}
    {@const held = (item.custom_fields as Record<string, unknown> | undefined)?.[definition.key]}
    <DetailRow
      id={`field-${definition.key}`}
      label={row.required ? t('app.entry_forms.required_label', { name: fieldName(definition) }) : fieldName(definition)}
      value={valueText(definition, held, fieldReading)}
      note={definition.key === 'priority' && isDeskEntry && followsMatrix(item.custom_fields as Record<string, unknown> | undefined) ? t('app.item.priority_from_matrix') : undefined}
      isReadOnly={!isWritable || row.readOnly}
    >
      <CustomFieldPanel {item} path={peoplePath} only={definition.key} />
    </DetailRow>
  {/if}
{/snippet}

<!-- What the head's menu does, as on every surface: the dialogs once, the writes the same. A copy
     ends on the copy, which is a page; the trash leaves for the collection, with its *Undo*. -->
{#if item}
  {@const collectionId = item.collection_id}
  <EntryActions
    bind:this={actions}
    onopen={(itemId) => onnavigate?.(`/items/${itemId}`)}
    {onnavigate}
    ontrashed={() => onnavigate?.(`/collections/${collectionId}`)}
  />
{/if}

<style>
  .notes-field { display: contents; }

  .chips { display: inline-flex; flex-wrap: wrap; gap: var(--sp-050); }


  /* A ✦ that has no field row of its own sits at the end of the line under its subject. */
  .field-ai { display: flex; justify-content: flex-end; }

  /* The capture line closes the parts as the scene's foot row does, under the last row's rule. */
  .parts-capture { padding-block: var(--sp-050); border-block-start: var(--bw-hairline) solid var(--border-subtle); }

  .entry-drop { display: contents; }
  .drop-veil { position: fixed; inset: var(--sp-100); z-index: var(--z-overlay); display: grid; place-items: center; border: var(--bw-thick) dashed var(--accent-primary); border-radius: var(--r-lg); background: var(--accent-primary-subtle); color: var(--text-primary); font-weight: var(--fw-semibold); pointer-events: none; }
  .files-view { display: inline-flex; gap: var(--sp-025); }

  .phone-tools { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); }
  .phone-deadlines { padding: var(--sp-100) var(--sp-150); border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-lg); background: var(--bg-surface); }
  .format { display: inline-flex; flex-wrap: wrap; gap: var(--sp-025); }
  /* The bar shows while the description is being written (E-3); read, the text stands alone. */
  /* The ✦ beside it takes the focus on press: were the bar to come then, a narrow line would wrap,
     move the ✦ from under the pointer and lose the click. */
  :global(#entry-description:not(:focus-within)) .format,
  :global(#entry-description:has([data-ai] :focus)) .format { display: none; }

  .cover-image { inline-size: 100%; max-block-size: var(--sp-1600); object-fit: cover; border-radius: var(--r-lg); }

  /* The ten label colours, as a card draws them (`WorkItemCard`): the stripe reads its token. */
  .cover-stripe { block-size: var(--sp-100); border-radius: var(--r-full); background: var(--bg-surface-sunken); }
  .cover-stripe[data-token='slate'] { background: var(--label-slate-bg); }
  .cover-stripe[data-token='blue'] { background: var(--label-blue-bg); }
  .cover-stripe[data-token='teal'] { background: var(--label-teal-bg); }
  .cover-stripe[data-token='green'] { background: var(--label-green-bg); }
  .cover-stripe[data-token='lime'] { background: var(--label-lime-bg); }
  .cover-stripe[data-token='amber'] { background: var(--label-amber-bg); }
  .cover-stripe[data-token='orange'] { background: var(--label-orange-bg); }
  .cover-stripe[data-token='red'] { background: var(--label-red-bg); }
  .cover-stripe[data-token='magenta'] { background: var(--label-magenta-bg); }
  .cover-stripe[data-token='violet'] { background: var(--label-violet-bg); }

  /* The columns are DetailPage's: the details beside the main column from `expanded`, folded
     under the head below it. */

  /* A table inside the page or the panel, not a card on it: the border and no shadow of its own,
     so nothing is a layer over the layer it sits in. */

  /* The rows under their section's title, the names in one column with it (task.d). */
  .rows { display: flex; flex-direction: column; padding: 0 0 var(--sp-100); }
  .triage { padding: 0; }




  .head { display: flex; flex-direction: column; gap: var(--sp-150); position: relative; }
  .paused-notice { margin-block-end: var(--sp-150); }

  /* The main column under the full-width head; the jump marks stay on top while it scrolls. */
  .entry-main { display: flex; flex-direction: column; min-inline-size: 0; }
  .plain { padding-block: var(--sp-300); border-block-start: var(--bw-hairline) solid var(--border-subtle); scroll-margin-block-start: var(--sp-600); }
  /* A section with nothing in it is one line (ET-3), and its padding a line's. */
  .plain:has(:global(.none)) { padding-block: var(--sp-150); }
  .plain:focus { outline: none; }
  .quiet { margin: 0; color: var(--text-subtle); font-size: var(--fs-075); }
  .fact { display: inline-flex; align-items: center; gap: var(--sp-025); }
  .rail { min-inline-size: 0; }

  /* On a phone the marks are the switch: one section shows (§7). */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .entry-main[data-show] > :global(section[id^='entry-']),
    .entry-main[data-show] > [data-tour='levels'] { display: none; }
    .entry-main[data-show='entry-description'] > :global(#entry-description),
    .entry-main[data-show='entry-parts'] > [data-tour='levels'],
    .entry-main[data-show='entry-parts'] > :global(#entry-parts-elsewhere),
    .entry-main[data-show='entry-links'] > :global(#entry-links),
    .entry-main[data-show='entry-affected'] > :global(#entry-affected),
    .entry-main[data-show='entry-files'] > :global(#entry-files),
    .entry-main[data-show='entry-conversation'] > :global(#entry-conversation),
    .entry-main[data-show='entry-description'] > :global(#entry-links),
    .entry-main[data-show='entry-description'][data-kind='task'] > :global(#entry-affected),
    .entry-main[data-show='entry-description'][data-kind='ticket'] > :global(#entry-files) { display: flex; }
    /* #s7: a task's parts stand as its checklist under the properties, whichever section shows. */
    .entry-main[data-kind='task'] > [data-tour='levels'],
    .entry-main[data-kind='task'] > :global(#entry-parts-elsewhere) { display: flex; order: -1; }
  }

  .failure { margin: 0; color: var(--text-danger); font-size: var(--fs-075); max-width: 64ch; }
  .parent-value { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050); min-inline-size: 0; }

  /* What is missing and why, where the rows would be. Inside the fold's padding, because it
     stands in for the rows rather than beside them. */
  .pending { padding: var(--sp-150) 0; }

  .unread { margin: var(--sp-150) 0 0; color: var(--text-primary); font-size: var(--fs-075); }
</style>
