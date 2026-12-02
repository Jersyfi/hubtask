<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The capture field (UC-WRK-26): one line, typed anywhere, becomes an entry in the right place.
  // The frame mounts it once; `Q`, the bar's *Capture* and the bottom bar's ＋ open it.
  //
  // **It reads, it does not decide.** What a line says is `parse.ts`'s, where it goes and what is
  // read there `target.ts`'s, what Enter writes `submit.ts`'s - all pure and tested - and *Undo* is
  // the one way back every act offers (`entries/undo`). This binds them to the stores the screens
  // already read, and draws.
  //
  // **The target line is the field's hint**, so it is the field's description too: a reader hears
  // where the entry goes with the field, and again whenever typing pauses, through the frame's one
  // live region (design-system.md §10, 4.1.3).

  import { untrack } from 'svelte';

  import { Button, Checkbox, Dialog, Kbd, LabelChip, Menu, Textarea, anchorTo } from '@hubtask/design-system/components';
  import { DEFAULT_TIMEOUT_MS, type Container, type TransportError, type WorkItem } from '@hubtask/sync-engine';

  import { capture, type Door, type Mode } from './capture.svelte.ts';
  import { SIGILS, offersFor, pick, tokenAt, type Offer, type Sigil, type Token } from './suggest.ts';
  import { offersMakeEntries } from './entries.ts';
  import MakeEntries from './MakeEntries.svelte';
  import CaptureForm from './CaptureForm.svelte';
  import Lookalikes from '../entries/Lookalikes.svelte';
  import ImportDialog from '../entries/ImportDialog.svelte';
  import TemplatesDialog from '../entries/TemplatesDialog.svelte';
  import ContainerMark from '../workspace/ContainerMark.svelte';
  import { NOTHING, literalKey, readLine, readTargets, type Chip, type Context, type Named, type Reading } from './parse.ts';
  import { admits, jumbleWritable, liveCollections, liveHubs, openLevels, openRoles, pathOf, roleIn, roleInHub } from './places.svelte.ts';
  import { bodyOf, createAll, readLinesOf, type Writer } from './submit.ts';
  import { recognitionOf, resolveTarget, rulesOf, topLevelOf, type Target } from './target.ts';
  import { vocabularyOf } from './words.ts';
  import { announcer } from '../announce.svelte.ts';
  import { actor } from '../data/account.svelte.ts';
  import { accounts } from '../data/accounts.svelte.ts';
  import { manifest } from '../data/capabilities.svelte.ts';
  import { itemAccess } from '../data/capability.ts';
  import { holds, offerIn, rootTypes } from '../data/capability.svelte.ts';
  import { containers } from '../data/containers.svelte.ts';
  import { archivalOf } from '../data/containers.ts';
  import { engine } from '../data/engine.ts';
  import { entryTypes, entryTypesOffered, offeredTypes, typesShown } from '../data/entrytypes.svelte.ts';
  import { hasForm, refusalsByField, unfilled } from '../data/entryforms.ts';
  import { itemPath } from '../data/item.svelte.ts';
  import { items } from '../data/items.svelte.ts';
  import { jumble } from '../data/jumble.svelte.ts';
  import { labels } from '../data/labels.svelte.ts';
  import { people } from '../data/people.svelte.ts';
  import { suggestions } from '../data/suggestions.svelte.ts';
  import { captureRulesOf, unitsOf } from '../entries/capture.ts';
  import { narrow, partition } from '../entries/simplelist.ts';
  import { offerUndo } from '../entries/undo.svelte.ts';
  import { formatDue } from '../i18n/datetime.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { instantOf } from '../i18n/zone.ts';
  import { renderProblem } from '../problem.ts';

  interface Props {
    /** The collection the reader stands in, from the route. */
    currentCollectionId?: string;
    /** The entry the reader stands on, whose collection is then the current one. */
    currentItemId?: string;
    /** The hub the reader stands in, which settles an `@` name two hubs share. */
    currentHubId?: string;
    /** Where a mode that is a screen of its own - a template, an import - takes the person. */
    onnavigate?: (path: string) => void;
    /**
     * Drawn in place instead of as a dialog (C-4): the line at the foot of an entry's parts, open
     * for good, pointed at its door. The same parser and chips; Enter adds and the line stays for
     * the next one, Escape empties it.
     */
    inPlace?: Door;
    /** The line's placeholder in place, which names what it adds. */
    inPlaceLabel?: string;
    /** In place: what was added, for a screen whose own read no entry list's write refreshes. */
    oncreated?: (itemIds: readonly string[]) => void;
  }

  const { currentCollectionId, currentItemId, currentHubId, onnavigate, inPlace, inPlaceLabel, oncreated }: Props = $props();

  const isOpen = $derived(inPlace !== undefined || capture.isOpen);
  /** Puts the field away; in place there is nothing to put away, so it only empties. */
  function close() {
    if (inPlace) finish('');
    else capture.close();
  }

  /** The place chosen in the dialog's own chip, over the door's and the route's: a collection, or the jumble. */
  let chosen = $state<string | undefined>(undefined);
  /** The level chosen where the door offers several. */
  let chosenType = $state<string | undefined>(undefined);
  /** The entry type picked in the type pill, a key; none is the level's own (UC-FLW-01 check 3). */
  let chosenKind = $state<string | undefined>(undefined);
  /** Whether the entry still goes under the door's entry; its chip takes it out. */
  let isUnderParent = $state(true);
  let mode = $state<Mode>('one');
  /** Whether the field stays open after Enter, for a list typed line after line. */
  let keepsOpen = $state(false);
  /** Where the caret stands, for the token it is in. */
  let caret = $state(0);
  /** The suggestion the arrows stand on. */
  let active = $state(0);
  /** A token the person dismissed with Escape: its list stays shut until the token changes. */
  let dismissed = $state<string | undefined>(undefined);

  let text = $state('');
  // A line typed before the dialog opened is where the person goes on (C-1).
  $effect(() => {
    const given = capture.door?.text;
    if (capture.isOpen && given) untrack(() => (text = given));
  });
  /** The chips taken back in this text: their words stay in the title. */
  let literal = $state<ReadonlySet<string>>(new Set());
  /** The clock the line is read against, taken at each keystroke. */
  let now = $state(Date.now());
  let error = $state<string | undefined>(undefined);
  let isBusy = $state(false);
  /** Enter was pressed while the target was still being worked out (record D14). */
  let isWaiting = $state(false);
  /** One key per Enter, kept while the same text is sent again (`submit.ts`). */
  let attempt: { readonly text: string; readonly keys: readonly string[] } | undefined;
  let field = $state<HTMLElement | null>(null);

  // ------------------------------------------------------------------------------------------
  // Where the reader stands
  // ------------------------------------------------------------------------------------------

  /** The entry the reader is on, read through the entry page's own read. */
  let pageItem = $state<WorkItem | undefined>(undefined);
  const itemCollectionId = $derived(pageItem?.collection_id);
  $effect(() => {
    const id = currentItemId;
    if (!isOpen || !id) {
      pageItem = undefined;
      return;
    }
    return untrack(() =>
      engine.subscribe<WorkItem>({ path: itemPath(id) }, (next) => {
        if (next.status === 'ready') pageItem = next.data;
      }),
    );
  });

  /**
   * Opened on an entry's page from the bar or `Q`: what is added there goes under that entry, at
   * the levels its collection lets it hold - the same door a row's ＋ opens, and a chip the
   * person can take back. An entry that holds nothing below it opens as before.
   */
  const pageDoor = $derived.by((): Door | undefined => {
    if (!pageItem?.collection_id) return undefined;
    const types = offerIn(containers.find(pageItem.collection_id)?.structure?.settings).childTypes(pageItem.type);
    if (types.length === 0) return undefined;
    return { collectionId: pageItem.collection_id, parentId: pageItem.id, parentTitle: pageItem.title, types };
  });

  const door = $derived(inPlace ?? capture.door ?? pageDoor);
  const current = $derived(chosen === 'jumble' ? undefined : (chosen ?? door?.collectionId ?? currentCollectionId ?? itemCollectionId));
  const hubHere = $derived(current ? (containers.find(current)?.parent_id ?? undefined) : currentHubId);

  // Every hub's collections while open, so `@` finds a collection wherever it is.
  const hubIds = $derived(isOpen ? containers.hubs.map((hub) => hub.id).join(',') : '');
  $effect(() => {
    if (hubIds === '') return;
    return openLevels();
  });

  // ------------------------------------------------------------------------------------------
  // Reading the line
  // ------------------------------------------------------------------------------------------

  const words = $derived.by(() => {
    void messages.locale;
    return vocabularyOf((code) => t(code));
  });

  const named = (container: Container): Named => ({ id: container.id, name: container.name });

  const context = $derived<Context>({
    now,
    zone: actor.zone,
    words,
    hubs: liveHubs().map(named),
    collections: liveCollections()
      .filter((collection) => admits(collection) !== false)
      .map((collection) => ({ ...named(collection), hubId: collection.parent_id ?? '' })),
    currentHubId: hubHere,
    literal,
  });

  const targets = $derived(readTargets(text, context));

  const levelOf = (hubId: string): readonly Container[] | undefined =>
    containers.isLevelLoading(hubId) ? undefined : containers.collectionsOf(hubId).filter((each) => archivalOf(each) === 'active');

  const target = $derived<Target>(
    resolveTarget({
      namedCollectionId: targets.collection?.id,
      namedHubId: targets.collection ? undefined : targets.hub?.id,
      currentCollectionId: current,
      // Chosen *Jumble* is chosen: the hub the page stands in does not take it back.
      currentHubId: chosen === 'jumble' ? undefined : (door?.hubId ?? currentHubId),
      find: (id) => containers.find(id),
      collectionsOf: levelOf,
      admits,
      jumbleWritable: jumbleWritable(),
    }),
  );

  // The roles that decide the target: the collection named, the named hub's collections, the
  // collection the reader stands in. Read once each, kept for the session.
  $effect(() => {
    if (!isOpen) return;
    const candidates = [
      targets.collection?.id ? containers.find(targets.collection.id) : undefined,
      ...(targets.hub?.id && !targets.collection ? (levelOf(targets.hub.id) ?? []) : []),
      current ? containers.find(current) : undefined,
    ].filter((each): each is Container => each !== undefined);
    openRoles(candidates);
  });

  const collection = $derived(target.kind === 'collection' ? target.collection : undefined);

  // What a capture there may name: its labels, and the people on its path.
  $effect(() => {
    const id = collection?.id;
    if (!id) return;
    return untrack(() => labels.open(id));
  });

  const offered = (type: string): readonly string[] =>
    ((manifest.value?.item_types ?? []).find((entry) => entry.type === type)?.capabilities as readonly string[] | undefined) ?? [];

  const settings = $derived(collection?.structure?.settings);
  const rules = $derived(collection ? rulesOf(settings, rootTypes(), offered) : undefined);
  /** The levels the door offers, where it named them: under an entry, its child levels. */
  const doorTypes = $derived(door?.types && door.types.length > 0 && (!door.collectionId || door.collectionId === current) ? door.types : undefined);
  const entryType = $derived(chosenType ?? doorTypes?.[0] ?? topLevelOf(settings, rootTypes()));
  /** The entry types the level offers, where the workflows module is on (UC-FLW-01 checks 3, 8). */
  const kinds = $derived(typesShown(manifest.value) && entryType ? offeredTypes(entryTypes.all, entryType, entryTypesOffered(settings, entryType), hubHere) : []);
  const kind = $derived(kinds.find((each) => each.key === (chosenKind ?? (doorTypes ? door?.kind : undefined))) ?? kinds[0]);
  const kindName = (each: (typeof kinds)[number]) => each.name ?? offerLevelName(each.level);
  /** The target type's form, where it has one: unfolded under the line (UC-FLW-01 check 2). */
  const formed = $derived(kind && hasForm(kind.form) && collection ? kind : undefined);
  let formValues = $state<{ notes: string; custom: Record<string, unknown> }>({ notes: '', custom: {} });
  let formState = $state<import('@hubtask/sync-engine').EntryFormState | undefined>(undefined);
  let formRefusals = $state<ReadonlyMap<string, string>>(new Map());
  // Another type or another place asks its own form: what was typed for the last one is not carried over.
  $effect(() => {
    void formed?.key;
    void collection?.id;
    untrack(() => {
      formValues = { notes: '', custom: {} };
      formState = undefined;
      formRefusals = new Map();
    });
  });
  /** What the form adds to each entry's body: only what was filled in. */
  const formBody = $derived.by(() => {
    if (!formed) return undefined;
    const custom = Object.fromEntries(Object.entries(formValues.custom).filter(([, value]) => value !== null && value !== undefined));
    return {
      ...(formValues.notes.trim() !== '' ? { notes: formValues.notes } : {}),
      ...(Object.keys(custom).length > 0 ? { custom_fields: custom } : {}),
    };
  });
  $effect(() => {
    if (!typesShown(manifest.value)) return;
    return untrack(() => entryTypes.open());
  });
  /** The entry it goes under, while the door's collection is still the target. */
  const parentId = $derived(isUnderParent && door?.parentId && door.collectionId === collection?.id ? door.parentId : undefined);
  const bucketId = $derived(door?.bucketId && door.collectionId === collection?.id ? door.bucketId : undefined);
  /** Lines and amounts, by the rule the list's own capture line reads too (`captureRulesOf`). */
  const lineRules = $derived(
    collection && entryType ? captureRulesOf(collection.structure, entryType, unitsOf(t('app.entries.capture_units'))) : undefined,
  );
  /** The person took the amount back into the title from its chip, for this text. */
  let keepsWhole = $state(false);
  // *Several lines* splits them wherever the collection would join them.
  const amountRules = $derived(
    lineRules ? { ...lineRules, readsAmount: lineRules.readsAmount && !keepsWhole, splitsLines: lineRules.splitsLines || mode === 'lines' } : undefined,
  );

  const peopleThere = $derived.by((): readonly Named[] => {
    if (!collection) return [];
    const self = actor.account?.id;
    // "Assigned only": a role that creates only what is its own names nobody else (domain-model.md §3.2).
    const onlySelf = itemAccess(manifest.value, roleIn(collection) ?? undefined, 'create') === 'ASSIGNED';
    const ids = onlySelf ? (self ? [self] : []) : people.candidates(pathOf(collection));
    return ids.flatMap((id) => {
      const name = accounts.nameOf(id);
      return name ? [{ id, name }] : [];
    });
  });

  const labelsThere = $derived(collection ? labels.of(collection.id).map((label) => ({ id: label.id, name: label.name })) : []);

  const recognition = $derived(recognitionOf(target, rules, { people: peopleThere, labels: labelsThere }));
  const reading = $derived<Reading>(readLine(text, context, targets, recognition));

  /** One line as Enter reads it, each with the targets it names itself. */
  const readOne = (line: string) => readLine(line, context, readTargets(line, context), recognition);

  /** The amount the first line will carry, shown before Enter so that a wrong split can be taken back. */
  const amount = $derived.by(() => {
    if (!amountRules?.readsAmount) return undefined;
    // Where lines are joined, the joined line is the one that is read.
    const first = amountRules.splitsLines ? (text.split(/\r?\n/u).find((line) => line.trim() !== '') ?? '') : text;
    return readLinesOf(first, amountRules, readOne).lines[0]?.amount;
  });

  /**
   * In a list typed line after line, what was ticked before and holds what is typed (UC-WRK-25
   * check 4): one press puts the same entry back on the list instead of adding it twice.
   */
  const tickedBefore = $derived.by((): readonly WorkItem[] => {
    if (!collection || !lineRules?.splitsLines || mode !== 'one' || text.includes('\n')) return [];
    const typed = readLinesOf(text, amountRules ?? lineRules, readOne).lines[0]?.reading.title ?? '';
    if (typed.trim() === '') return [];
    return narrow(partition(items.inCollection(collection.id), now).recently, typed).slice(0, 4);
  });

  async function putBack(entry: WorkItem) {
    try {
      await items.setCompleted(entry.id, false, crypto.randomUUID());
      announcer.say(t('app.entries.reopened_announced', { title: entry.title }));
      finish('');
    } catch (failure) {
      error = say(failure);
    }
  }

  // ------------------------------------------------------------------------------------------
  // What the field says
  // ------------------------------------------------------------------------------------------

  const hubName = (id: string | null | undefined) => (id ? containers.find(id)?.name : undefined);

  const where = $derived.by(() => {
    if (target.kind === 'collection') {
      const hub = target.hub?.name;
      return hub ? t('app.capture.into_in_hub', { place: target.collection.name, hub }) : t('app.capture.into', { place: target.collection.name });
    }
    if (target.kind === 'jumble') return t('app.capture.into_jumble');
    if (target.kind === 'pending') return t('app.capture.resolving');
    return target.hub ? t('app.capture.nowhere_in_hub', { hub: target.hub.name }) : t('app.capture.nowhere');
  });

  function chipLabel(chip: Chip): string {
    if (chip.kind === 'date' && chip.date) {
      const at = instantOf(chip.date, undefined, context.zone);
      return at ? formatDue(at, messages.locale, context.zone, { allDay: true }) : chip.text;
    }
    if (chip.kind === 'time' && chip.time) {
      return new Intl.DateTimeFormat(messages.locale, { timeStyle: 'short', timeZone: 'UTC' }).format(Date.parse(`1970-01-01T${chip.time}:00Z`));
    }
    if (chip.kind === 'person') return accounts.nameOf(chip.id) ?? chip.text;
    if (chip.kind === 'label') return labelsThere.find((label) => label.id === chip.id)?.name ?? chip.text;
    if (chip.kind === 'hub') return hubName(chip.id) ?? chip.text;
    return containers.find(chip.id ?? '')?.name ?? chip.text;
  }

  const colorOf = (chip: Chip) => (chip.kind === 'label' && collection ? labels.of(collection.id).find((label) => label.id === chip.id)?.color_token : undefined);

  function keepInTitle(chip: Chip) {
    literal = new Set([...literal, literalKey(chip.kind, chip.text)]);
    field?.querySelector('textarea')?.focus();
  }

  // What was recognised, said once typing pauses - never on every keystroke.
  $effect(() => {
    const list = [...(amount ? [amount] : []), ...reading.chips.map((chip) => chipLabel(chip))].join(', ');
    const said = list === '' ? where : t('app.capture.summary', { list, where });
    if (!isOpen || text.trim() === '') return;
    const timer = setTimeout(() => untrack(() => announcer.say(said)), 700);
    return () => clearTimeout(timer);
  });

  // ------------------------------------------------------------------------------------------
  // Enter
  // ------------------------------------------------------------------------------------------

  const writer: Writer = {
    createItem: (body, key) => items.create(body, key),
    submitJumble: (subject, body, key) => jumble.capture(subject, body, key),
  };

  const keysFor = (sent: string, count: number): readonly string[] => {
    if (attempt?.text === sent && attempt.keys.length === count) return attempt.keys;
    attempt = { text: sent, keys: Array.from({ length: count }, () => crypto.randomUUID()) };
    return attempt.keys;
  };

  const say = (failure: unknown) => renderProblem(failure as TransportError, messages).message;

  function finish(rest: string) {
    text = rest;
    literal = new Set();
    keepsWhole = false;
    attempt = undefined;
    if (rest !== '') return;
    // *Keep capturing*: the field empties and keeps the focus for the next line.
    if (keepsOpen || inPlace) void Promise.resolve().then(() => field?.querySelector('textarea')?.focus());
    else capture.close();
  }

  async function submit() {
    error = undefined;
    now = Date.now();
    // Kept before the field closes: closing forgets the door, and with it what it asked to be told.
    const told = capture.door?.oncreated;
    if (isBusy || text.trim() === '') return;
    if (target.kind === 'pending') {
      isWaiting = true;
      return;
    }
    if (target.kind === 'nowhere') {
      error = where;
      return;
    }

    isBusy = true;
    try {
      if (target.kind === 'jumble') {
        // The jumble decides nothing (UC-JUM-01): the first line without its `#` and `@` is the
        // subject, and the lines after it the longer text, kept as typed (check 6). This field is
        // the app's one way into the jumble, so it carries what the jumble's own form carried.
        const [first = '', ...after] = text.split(/\r?\n/u);
        const subject = readLine(first, context, targets, NOTHING).title;
        const body = after.join('\n').trim() === '' ? '' : after.join('\n');
        if (subject === '' && body === '') {
          error = t('jumble.entry_empty');
          return;
        }
        const entry = await writer.submitJumble(subject, body, keysFor(text, 1)[0]!);
        finish('');
        offerUndo({ kind: 'jumbled', entryId: entry.id }, undefined, { label: t('app.capture.open'), href: '/jumble' });
        return;
      }

      const place = target.collection;
      if (!amountRules || !entryType) return;
      if (formed && formState?.closed) {
        error = t('app.capture.form_closed');
        return;
      }
      if (formed) {
        const missing = unfilled(formed.form, formState, formValues);
        if (missing.length > 0) {
          formRefusals = new Map(missing.map((key) => [key, t('app.forms.required')]));
          error = t('app.capture.form_unfilled');
          return;
        }
      }
      const { lines, rest } = readLinesOf(text, amountRules, readOne);
      if (lines.length === 0 || lines.some((each) => each.reading.title === '')) {
        error = t('items.title_empty');
        return;
      }
      const bodies = lines.map((each) =>
        ({
          ...bodyOf(each.reading, { collectionId: place.id, type: entryType, parentId, bucketId, entryTypeKey: kind && !kind.system ? kind.key : undefined }, { now, zone: context.zone }, each.amount),
          ...formBody,
        }),
      );
      const outcome = await createAll(writer, bodies, keysFor(text, bodies.length), lines.map((each) => each.line), rest);
      if (outcome.kind !== 'items') return;

      if (outcome.failure !== undefined) {
        error = say(outcome.failure);
        if (formed) formRefusals = refusalsByField(renderProblem(outcome.failure as TransportError, messages).fields);
        text = outcome.rest;
        attempt = undefined;
      } else {
        finish(outcome.rest);
        if (outcome.rest === '') formValues = { notes: '', custom: {} };
        formRefusals = new Map();
      }
      if (outcome.created.length === 0) return;
      oncreated?.(outcome.created.map((item) => item.id));
      told?.(outcome.created.map((item) => item.id));
      const only = outcome.created.length === 1 ? outcome.created[0] : undefined;
      offerUndo(
        { kind: 'captured', itemIds: outcome.created.map((item) => item.id), place: place.name, title: only?.title },
        undefined,
        { label: t('app.capture.open'), href: only ? `/items/${only.id}` : `/collections/${place.id}` },
      );
    } catch (failure) {
      error = say(failure);
    } finally {
      isBusy = false;
    }
  }

  // Enter waited for the target: it resolves, and the capture goes on - or the wait is bounded.
  $effect(() => {
    if (!isWaiting) return;
    if (target.kind !== 'pending') {
      isWaiting = false;
      void untrack(() => submit());
      return;
    }
    const timer = setTimeout(() => {
      isWaiting = false;
      error = t('app.capture.unresolved');
    }, DEFAULT_TIMEOUT_MS);
    return () => clearTimeout(timer);
  });

  // ------------------------------------------------------------------------------------------
  // Suggestions while a token is typed (design-system.md §11.8)
  // ------------------------------------------------------------------------------------------

  const token = $derived(isOpen ? tokenAt(text, caret) : undefined);

  const candidatesOf = (sigil: Sigil): readonly Offer[] => {
    if (sigil === '@') return context.collections.map((each) => ({ id: each.id, name: each.name, hint: hubName(each.hubId) }));
    if (sigil === '#') return context.hubs.map((each) => ({ id: each.id, name: each.name }));
    if (sigil === '+') return peopleThere.map((each) => ({ id: each.id, name: each.name }));
    return labelsThere.map((each) => ({ id: each.id, name: each.name }));
  };

  /**
   * A token the field already read as a chip needs no list - the name is whole - and one the person
   * took back into the title asked for none.
   */
  const isSettled = (at: Token) =>
    reading.chips.some((chip) => chip.start === at.start) || literal.has(literalKey(SIGILS[at.sigil], `${at.sigil}${at.query}`));
  const offers = $derived(
    token && `${token.sigil}${token.query}@${token.start}` !== dismissed && !isSettled(token)
      ? offersFor(token.query, candidatesOf(token.sigil))
      : [],
  );
  $effect(() => {
    void offers;
    active = 0;
  });

  const listId = $props.id();

  /** What the line read, marked in the field behind the words (the mockup's highlighted token). */
  const marks = $derived([
    ...reading.chips.map((chip) => ({ start: chip.start, end: chip.end })),
    // The token being typed is marked too: it already does something.
    ...(token && offers.length > 0 ? [{ start: token.start, end: token.end }] : []),
  ]);
  /**
   * Under the field: what the words became that the field itself cannot show - a day and a time
   * in full, a person and a label by name, an amount. The place and the hub are the chip above.
   */
  const shownChips = $derived(reading.chips.filter((chip) => chip.kind !== 'collection' && chip.kind !== 'hub' && chip.kind !== 'time'));
  /** The time, said on the day's chip as one due date - "Fri 24 Oct · 10:00" - or alone. */
  const timeChip = $derived(reading.chips.find((chip) => chip.kind === 'time'));
  const dayChip = $derived(reading.chips.find((chip) => chip.kind === 'date'));
  const dueLabel = (chip: Chip) =>
    chip.kind === 'date' && timeChip ? `${chipLabel(chip)} · ${chipLabel(timeChip)}` : chipLabel(chip);
  /** Taking the due date back keeps the day and its time in the title together. */
  function keepDueInTitle(chip: Chip) {
    if (chip.kind === 'date' && timeChip) literal = new Set([...literal, literalKey(timeChip.kind, timeChip.text)]);
    keepInTitle(chip);
  }

  /** The list of offers is a layer anchored under the field, so the dialog never changes size for it. */
  let offersLayer = $state<HTMLElement | null>(null);
  $effect(() => {
    const area = field?.querySelector('textarea');
    if (offers.length === 0 || !area || !offersLayer) return;
    return anchorTo(area, offersLayer, { placement: { side: 'block-end', align: 'start' } });
  });

  /** A collection's mark for an offered `@` name, and its hub. */
  const containerOf = (id: string) => containers.find(id);

  /** A level's name as the collection calls it. */
  const offerLevelName = (type: string) => offerIn(collection?.structure?.settings).level(type).label;

  function readCaret(event: Event) {
    caret = (event.currentTarget as HTMLTextAreaElement | null)?.selectionStart ?? text.length;
  }

  function choose(offer: Offer) {
    if (!token) return;
    const next = pick(text, token, offer.name);
    text = next.text;
    caret = next.caret;
    const area = field?.querySelector('textarea');
    void Promise.resolve().then(() => {
      area?.focus();
      area?.setSelectionRange(next.caret, next.caret);
    });
  }

  /** The hint line's sigils: pressed, the sigil is typed at the caret and its list opens. */
  function insertSigil(sigil: Sigil) {
    const area = field?.querySelector('textarea');
    const at = area?.selectionStart ?? text.length;
    const before = text.slice(0, at);
    const lead = before === '' || /\s$/u.test(before) ? '' : ' ';
    text = `${before}${lead}${sigil}${text.slice(at)}`;
    caret = at + lead.length + 1;
    void Promise.resolve().then(() => {
      area?.focus();
      area?.setSelectionRange(caret, caret);
    });
  }

  function keydown(event: KeyboardEvent) {
    if (offers.length > 0 && token) {
      if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        event.preventDefault();
        active = (active + (event.key === 'ArrowDown' ? 1 : offers.length - 1)) % offers.length;
        return;
      }
      if ((event.key === 'Enter' || event.key === 'Tab') && !event.shiftKey && !event.isComposing) {
        event.preventDefault();
        const offer = offers[active];
        if (offer) choose(offer);
        return;
      }
      if (event.key === 'Escape') {
        // The list closes first; the dialog stays.
        event.preventDefault();
        event.stopPropagation();
        dismissed = `${token.sigil}${token.query}@${token.start}`;
        return;
      }
    }
    if (inPlace && event.key === 'Escape' && text !== '') {
      event.preventDefault();
      finish('');
      return;
    }
    // Enter captures; Shift+Enter starts a new line, which becomes an entry of its own where the
    // collection splits lines and is joined where it does not.
    if (event.key !== 'Enter' || event.shiftKey || event.isComposing) return;
    event.preventDefault();
    void submit();
  }

  // ------------------------------------------------------------------------------------------
  // Where it goes, and in what mode
  // ------------------------------------------------------------------------------------------

  /** The places the chip offers: the jumble where the reader may write there, and every collection they may add to. */
  const places = $derived<readonly { id: string; label: string }[]>([
    ...(jumbleWritable() ? [{ id: 'jumble', label: t('app.capture.place_jumble') }] : []),
    ...liveCollections()
      .filter((each) => admits(each) !== false)
      .map((each) => ({ id: each.id, label: hubName(each.parent_id) ? t('app.capture.place_in_hub', { place: each.name, hub: hubName(each.parent_id) ?? '' }) : each.name })),
  ]);

  const placeLabel = $derived(
    target.kind === 'collection'
      ? target.hub
        ? t('app.capture.place_in_hub', { place: target.collection.name, hub: target.hub.name })
        : target.collection.name
      : target.kind === 'jumble'
        ? t('app.capture.place_jumble')
        : // A place chosen and still being read is named as it was offered, not "nowhere".
          target.kind === 'pending' && current
          ? (places.find((each) => each.id === current)?.label ?? t('app.capture.resolving'))
          : t('app.capture.place_none'),
  );

  /** Import asks STRUCTURE on the collection: offered only to who may shape it (P-05). */
  const mayShapeHere = $derived(collection ? holds(roleIn(collection) ?? undefined, 'STRUCTURE').status === 'permitted' : false);

  /**
   * Opened from a hub's own *Import…*: the file's collections are made in the hub, so on the
   * import tab the place is the hub itself - until the person chooses a collection instead.
   */
  const importHub = $derived(door?.hubId && !door.collectionId && chosen === undefined ? containers.find(door.hubId) : undefined);
  $effect(() => {
    const hub = importHub;
    if (hub) untrack(() => people.open({ hubId: hub.id }));
  });
  const mayShapeHub = $derived(importHub ? holds(roleInHub(importHub) ?? undefined, 'STRUCTURE').status === 'permitted' : false);

  /**
   * Why a way of adding is not open here, or nothing where it is: every way is drawn, so the
   * person learns it exists and what it needs (design-system.md §4, the reason beside the
   * control) rather than finding a tab missing.
   */
  function modeReason(each: Mode): string | undefined {
    if (each === 'template') return collection ? undefined : t('app.capture.mode_needs_collection');
    if (each === 'import') {
      if (importHub) return mayShapeHub ? undefined : t('app.capture.mode_import_not_yours');
      if (!collection) return t('app.capture.mode_needs_collection');
      return mayShapeHere ? undefined : t('app.capture.mode_import_not_yours');
    }
    return undefined;
  }

  /**
   * The four ways of adding are tabs of this one dialog (design-system.md §11.8): a template and an
   * import stay here, under the same chips, so the person always sees where it lands.
   */
  function chooseMode(next: Mode) {
    mode = next;
    if (next === 'import') isImportOpen = true;
    if (next === 'one' || next === 'lines') void Promise.resolve().then(() => field?.querySelector('textarea')?.focus());
  }

  /** The modes on offer here: a template and an import only into a collection, an import only to who may shape it. */
  const modes: readonly Mode[] = ['one', 'lines', 'template', 'import'];

  /** The import's own flow, inside the dialog: closing it is finishing here. */
  let isImportOpen = $state(true);
  $effect(() => {
    if (mode === 'import' && !isImportOpen) untrack(() => capture.close());
  });
  // A place where the chosen way is not open falls back to one entry.
  $effect(() => {
    if (modeReason(mode)) untrack(() => (mode = 'one'));
  });

  /** Roving focus over the mode tabs: the arrows move and choose, as a tab list does. */
  function modeKey(event: KeyboardEvent) {
    const at = modes.indexOf(mode);
    const step = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0;
    if (step === 0) return;
    event.preventDefault();
    const direction = getComputedStyle(event.currentTarget as Element).direction === 'rtl' ? -step : step;
    const next = modes[(at + direction + modes.length) % modes.length];
    if (!next) return;
    chooseMode(next);
    void Promise.resolve().then(() => (event.currentTarget as HTMLElement | null)?.querySelector<HTMLElement>(`[data-mode='${next}']`)?.focus());
  }

  // A door sets what it knows when the field opens; the person's own choices start fresh.
  $effect(() => {
    if (!isOpen) return;
    const opened = door;
    untrack(() => {
      chosen = undefined;
      chosenType = undefined;
      isUnderParent = true;
      mode = opened?.mode ?? 'one';
      isImportOpen = true;
      // Opened from anywhere on a list typed line after line, the field stays for the next line.
      keepsOpen = opened?.keepsOpen ?? lineRules?.splitsLines ?? false;
    });
  });

  // A fresh field each time it opens.
  $effect(() => {
    if (isOpen) return;
    untrack(() => {
      text = '';
      literal = new Set();
      keepsWhole = false;
      error = undefined;
      isWaiting = false;
      attempt = undefined;
    });
  });
</script>

{#if inPlace}
  <div class="in-place">{@render field_()}</div>
{:else}
<Dialog size="l" title={t('app.capture.title')} dismissLabel={t('app.capture.close')} isOpen={capture.isOpen} onClose={() => capture.close()}>
  {@render field_()}
</Dialog>
{/if}

{#snippet field_()}
  <form
    class="capture"
    bind:this={field}
    onsubmit={(event) => {
      event.preventDefault();
      void submit();
    }}
  >
    <!-- The ways of adding first, as one segmented switch under the title (concept round 2, §5):
         the way is chosen before anything is written - several lines change the field, a
         template and a file replace it. *One entry* is chosen, so a quick capture costs nothing. -->
    {#if !inPlace}
    <div class="modes" role="tablist" aria-label={t('app.capture.modes')} tabindex="-1" onkeydown={modeKey}>
      {#each modes as each (each)}
        <button
          type="button"
          class="mode"
          role="tab"
          id={`${listId}-tab-${each}`}
          data-mode={each}
          aria-selected={mode === each}
          aria-controls={`${listId}-mode`}
          tabindex={mode === each ? 0 : -1}
          aria-disabled={modeReason(each) ? 'true' : undefined}
          aria-describedby={modeReason(each) ? `${listId}-why-${each}` : undefined}
          title={modeReason(each)}
          onclick={() => {
            if (!modeReason(each)) chooseMode(each);
          }}
        >{t(`app.capture.mode_${each}`)}{#if modeReason(each)}<span class="why" id={`${listId}-why-${each}`}>{modeReason(each)}</span>{/if}</button>
      {/each}
    </div>
    {/if}

    <!-- Where it goes, as pills at the top rather than a sentence under the field: the place, the
         entry it goes under, the level - each one press to change. -->
    <div class="where" role="group" aria-label={t('app.capture.where_group')}>
      {#if !inPlace}
      <Menu
        label={t('app.capture.place_choose')}
        items={places.map((each) => ({ id: each.id, label: each.label }))}
        onselect={(id) => {
          chosen = id;
          field?.querySelector('textarea')?.focus();
        }}
      >
        {#snippet trigger(props)}
          <button type="button" class="pill" data-chip="place" {...props}>
            {#if mode === 'import' && importHub}<ContainerMark look={importHub} />{:else if collection}<ContainerMark look={collection} />{/if}
            <span class="pill-key">{t('app.capture.place_key')}</span><span class="pill-value">{mode === 'import' && importHub ? importHub.name : placeLabel}</span><span class="pill-more" aria-hidden="true">▾</span>
          </button>
        {/snippet}
      </Menu>
      {/if}
      {#if parentId && door?.parentTitle && !inPlace}
        <span class="pill" data-chip="parent">
          <span class="pill-key">{t('app.capture.parent_key')}</span><span class="pill-value">{door.parentTitle}</span>
          <button type="button" class="pill-x" aria-label={t('app.capture.parent_remove', { title: door.parentTitle })} onclick={() => (isUnderParent = false)}>×</button>
        </span>
      {/if}
      {#if doorTypes && doorTypes.length > 1 && (mode === 'one' || mode === 'lines')}
        <Menu
          label={t('app.capture.kind_choose')}
          items={doorTypes.map((type) => ({ id: type, label: offerLevelName(type) }))}
          onselect={(type) => (chosenType = type)}
        >
          {#snippet trigger(props)}
            <button type="button" class="pill" data-chip="kind" {...props}>
              <span class="pill-key">{t('app.capture.kind_key')}</span><span class="pill-value">{offerLevelName(entryType ?? '')}</span><span class="pill-more" aria-hidden="true">▾</span>
            </button>
          {/snippet}
        </Menu>
      {/if}
      {#if kinds.length > 1 && kind && (mode === 'one' || mode === 'lines')}
        <Menu
          label={t('app.capture.type_choose')}
          items={kinds.map((each) => ({ id: each.key, label: kindName(each) }))}
          onselect={(key) => (chosenKind = key)}
        >
          {#snippet trigger(props)}
            <button type="button" class="pill" data-chip="entry-type" {...props}>
              <span class="pill-key">{t('app.capture.type_key')}</span><span class="pill-value">{kindName(kind)}</span><span class="pill-more" aria-hidden="true">▾</span>
            </button>
          {/snippet}
        </Menu>
      {/if}
    </div>

    <div class="panel" id={`${listId}-mode`} role="tabpanel" aria-labelledby={`${listId}-tab-${mode}`}>
    {#if mode === 'one' || mode === 'lines'}
    <Textarea
      label={t('app.capture.field')}
      isLabelHidden
      rows={mode === 'lines' ? 4 : 1}
      bind:value={text}
      {marks}
      placeholder={inPlace && inPlaceLabel ? inPlaceLabel : mode === 'lines' ? t('app.capture.placeholder_lines') : t('app.capture.placeholder')}
      hint={isWaiting ? t('app.capture.resolving') : target.kind === 'nowhere' || target.kind === 'jumble' ? where : undefined}
      {error}
      autocomplete="off"
      aria-autocomplete="list"
      aria-controls={offers.length > 0 ? `${listId}-offers` : undefined}
      aria-activedescendant={offers.length > 0 ? `${listId}-offer-${active}` : undefined}
      onkeydown={keydown}
      onkeyup={readCaret}
      onclick={readCaret}
      oninput={(event: Event) => {
        now = Date.now();
        error = undefined;
        readCaret(event);
      }}
    />
    {#if offers.length > 0 && token}
      <!-- What the token may name, as it is typed: a layer under the field with its title, each
           name with its mark and where it lives, and the keys that work it. -->
      <div class="offers" bind:this={offersLayer}>
        <p class="offers-title" aria-hidden="true">{t(`app.capture.offers_${SIGILS[token.sigil]}`)}</p>
        <ul id={`${listId}-offers`} role="listbox" aria-label={t(`app.capture.offers_${SIGILS[token.sigil]}`)}>
          {#each offers as offer, index (offer.id)}
            {@const place = token.sigil === '@' || token.sigil === '#' ? containerOf(offer.id) : undefined}
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <li
              id={`${listId}-offer-${index}`}
              role="option"
              aria-selected={index === active}
              class="offer"
              onmousedown={(event) => event.preventDefault()}
              onclick={() => choose(offer)}
            >
              {#if place}<ContainerMark look={place} />{/if}
              <span class="offer-name">{offer.name}</span>
              {#if offer.hint}<span class="offer-hint">{t('app.capture.offer_in', { hub: offer.hint })}</span>{/if}
            </li>
          {/each}
        </ul>
        <p class="offers-keys" aria-hidden="true">
          <Kbd size="sm">↑</Kbd><Kbd size="sm">↓</Kbd> {t('app.capture.offers_choose')}
          <Kbd size="sm">⏎</Kbd> {t('app.capture.offers_take')}
          <Kbd size="sm">Esc</Kbd> {t('app.capture.offers_close')}
        </p>
      </div>
    {/if}
    {#if formed && collection && entryType}
      <CaptureForm
        type={formed}
        level={entryType}
        collectionId={collection.id}
        title={reading.title}
        bind:values={formValues}
        bind:answer={formState}
        refusals={formRefusals}
      />
    {/if}
    {#if collection && mode === 'one' && !text.includes('\n')}
      <!-- What already looks like it, while it is typed (UC-AI-04 check 7): nothing when nothing is. -->
      <Lookalikes title={reading.title} />
    {/if}
    {#if tickedBefore.length > 0}
      <!-- Already on the list and ticked: the same entry back, rather than a second of it. -->
      <section class="before" aria-label={t('app.capture.ticked_before')}>
        <h3>{t('app.capture.ticked_before')}</h3>
        <ul>
          {#each tickedBefore as entry (entry.id)}
            <li><Button size="sm" tone="subtle" icon="rotate-ccw" onclick={() => void putBack(entry)}>{t('app.capture.put_back', { title: entry.title })}</Button></li>
          {/each}
        </ul>
      </section>
    {/if}
    {#if amount || shownChips.length > 0 || (timeChip && !dayChip)}
      <ul class="chips" aria-label={t('app.capture.recognised')}>
        {#if amount}
          <!-- The split Enter will make, before it makes it: removing the chip keeps the number in
               the title (UC-WRK-26 check 2, the list's own rule). -->
          <li>
            <LabelChip
              name={amount}
              description={t('app.capture.chip_kind', { kind: 'amount' })}
              removeLabel={t('app.capture.keep_in_title', { kind: 'amount', text: amount })}
              onRemove={() => {
                keepsWhole = true;
                field?.querySelector('textarea')?.focus();
              }}
            />
          </li>
        {/if}
        {#each [...shownChips, ...(timeChip && !dayChip ? [timeChip] : [])] as chip (`${chip.kind}:${chip.start}`)}
          <li>
            <LabelChip
              name={dueLabel(chip)}
              colorToken={colorOf(chip) ?? (chip.kind === 'date' || chip.kind === 'time' ? 'amber' : undefined)}
              description={t('app.capture.chip_kind', { kind: chip.kind })}
              removeLabel={t('app.capture.keep_in_title', { kind: chip.kind, text: chip.kind === 'date' && timeChip ? `${chip.text} ${timeChip.text}` : chip.text })}
              onRemove={() => keepDueInTitle(chip)}
            />
          </li>
        {/each}
      </ul>
    {/if}
    <!-- The tokens the field reads here, said rather than remembered; each one types its sigil. -->
    <div class="hint-line" role="group" aria-label={t('app.capture.tokens')}>
      {#each Object.entries(SIGILS).filter(([sigil]) => sigil === '@' || sigil === '#' || (sigil === '+' && recognition.person) || (sigil === '!' && recognition.label)) as [sigil, kind] (sigil)}
        <button type="button" class="token" onclick={() => insertSigil(sigil as Sigil)}><b>{sigil}</b> {t(`app.capture.token_${kind}`)}</button>
      {/each}
      {#if recognition.date}<span class="token-plain">{t('app.capture.token_date')}</span>{/if}
    </div>
    {:else if mode === 'template' && collection}
      <TemplatesDialog
        isEmbedded
        isOpen
        collectionId={collection.id}
        path={pathOf(collection)}
        role={roleIn(collection) ?? undefined}
        onopened={(itemId) => {
          close();
          onnavigate?.(`/items/${itemId}`);
        }}
      />
    {:else if mode === 'import' && importHub}
      <ImportDialog
        isEmbedded
        bind:isOpen={isImportOpen}
        hubId={importHub.id}
        from={door?.importFrom}
        onnavigate={(path) => {
          close();
          onnavigate?.(path);
        }}
      />
    {:else if mode === 'import' && collection?.parent_id}
      <ImportDialog
        isEmbedded
        bind:isOpen={isImportOpen}
        hubId={collection.parent_id}
        collection={{ id: collection.id, name: collection.name }}
        from={door?.importFrom}
        onnavigate={(path) => {
          close();
          onnavigate?.(path);
        }}
      />
    {/if}
    </div>

    {#if mode === 'one' || mode === 'lines'}
      <div class="actions">
        {#if !inPlace}<span class="keep"><Checkbox density="sm" label={t('app.capture.keep_open')} bind:checked={keepsOpen} /></span>{/if}
        <Button type="submit" tone="primary" size="sm" icon="plus" {isBusy} busyLabel={t('app.capture.submitting')}>{t('app.capture.submit')}<span class="enter" aria-hidden="true"><Kbd size="sm" isOnFill>⏎</Kbd></span></Button>
      </div>
    {/if}
  </form>
  {#if !inPlace && collection && actor.account && (mode === 'one' || mode === 'lines') && (offersMakeEntries(text, { aiOn: manifest.value?.features?.ai_suggestions === true, intoCollection: true }) || suggestions.askingOf(actor.account.id)?.operation === 'entries')}
    <MakeEntries
      accountId={actor.account.id}
      {collection}
      {text}
      ondone={() => {
        // *Take all* closes the field (UC-AI-09 check 3), whether or not it was kept open.
        finish('');
        close();
      }}
    />
  {/if}
{/snippet}

<style>
  /* The mockup's rhythm: the pills, the field, what it read and the tokens, the tabs, the footer. */
  .capture { display: flex; flex-direction: column; gap: var(--sp-150); }
  /* In place it is one line among the parts' rows: the kind pill, the field and its add on one row,
     the rest under it only once there is something to say. */
  .in-place .capture { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: start; gap: var(--sp-050) var(--sp-100); }
  .in-place .capture > :global(*) { grid-column: 1 / -1; }
  .in-place .capture > .where { grid-column: 1; grid-row: 1; }
  .in-place .capture > .panel { grid-column: 2; grid-row: 1; }
  .in-place .capture > .actions { grid-column: 3; grid-row: 1; }
  .in-place .where:empty { display: none; }
  .in-place .capture:not(:focus-within) :is(.hint-line, .actions) { display: none; }
  /* At rest the line reads as the scene's foot row - a ＋ and the words - and becomes a field on focus. */
  .in-place .capture:not(:focus-within) :global(textarea) { border-color: transparent; background: transparent; }
  .in-place .capture :global(textarea) { padding-block: var(--sp-050); }
  .in-place .capture:not(:focus-within) .where :global(.pill) { border-color: transparent; background: transparent; }
  .panel { display: flex; flex-direction: column; gap: var(--sp-150); min-width: 0; }
  /* The line itself reads larger than the furniture around it, as the mockup draws it. */
  .panel :global(.textarea) { padding-block: var(--sp-150); font-size: var(--fs-200); }
  .before h3 { margin: 0 0 var(--sp-050); color: var(--text-secondary); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
  .before ul { display: flex; flex-wrap: wrap; gap: var(--sp-050); margin: 0; padding: 0; list-style: none; }
  .chips { display: flex; flex-wrap: wrap; gap: var(--sp-050); margin: 0; padding: 0; list-style: none; }

  /* The place, the parent and the level: rounded pills that open their choice. */
  .where { display: flex; flex-wrap: wrap; gap: var(--sp-100); }

  .pill {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-050);
    max-inline-size: 100%;
    min-block-size: var(--sp-400);
    padding-inline: var(--sp-100) var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-full);
    background: var(--bg-canvas);
    color: var(--text-primary);
    font: inherit;
    font-size: var(--fs-075);
  }

  button.pill { cursor: pointer; }
  button.pill:hover { background: var(--bg-surface-hover); }

  .pill-key { color: var(--text-secondary); }
  .pill-value { font-weight: var(--fw-medium); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; }
  .pill-more { color: var(--text-subtle); }

  .pill-x {
    padding: 0 var(--sp-050);
    border: 0;
    border-radius: var(--r-sm);
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    cursor: pointer;
  }

  .pill-x:hover { background: var(--bg-surface-hover); color: var(--text-primary); }

  /* The offers: a layer under the field, in the top layer, so nothing in the dialog moves. */
  .offers {
    position: fixed;
    z-index: var(--z-overlay);
    inline-size: min(var(--layout-barsearch-width), 90vw);
    margin-block-start: var(--sp-050);
    padding-block: var(--sp-050);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-raised);
    box-shadow: var(--shadow-overlay);
    font-size: var(--fs-100);
  }

  .offers ul { margin: 0; padding: 0 var(--sp-050); list-style: none; }

  .offers-title {
    margin: 0;
    padding: var(--sp-100) var(--sp-150) var(--sp-050);
    color: var(--text-subtle);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
  }

  /* Inset from the list's edge and rounded, as every chosen row in a menu is. */
  .offer {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    padding: var(--sp-100);
    border-radius: var(--r-md);
    cursor: pointer;
  }

  .offer[aria-selected='true'] { background: var(--accent-primary-subtle); }

  .offer-name { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .offer-hint { margin-inline-start: auto; color: var(--text-subtle); font-size: var(--fs-075); white-space: nowrap; }

  .offers-keys {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-050);
    margin: var(--sp-050) 0 0;
    padding: var(--sp-100) var(--sp-150) var(--sp-050);
    border-block-start: var(--bw-hairline) solid var(--border-subtle);
    color: var(--text-subtle);
    font-size: var(--fs-075);
  }

  /* The tokens the field reads, each a dashed button that types its sigil. */
  .hint-line { display: flex; flex-wrap: wrap; gap: var(--sp-050); align-items: center; }

  .token,
  .token-plain {
    padding: var(--sp-025) var(--sp-100);
    border-radius: var(--r-sm);
    color: var(--text-secondary);
    font: inherit;
    font-size: var(--fs-075);
  }

  .token {
    border: var(--bw-hairline) dashed var(--border-default);
    background: transparent;
    cursor: pointer;
  }

  .token:hover { color: var(--text-primary); border-style: solid; }
  .token b { color: var(--text-brand); font-family: var(--font-mono); }

  /* The modes as tabs with an underline, the chosen one marked by it. */
  .modes {
    display: flex;
    padding: var(--sp-025);
    border-radius: var(--r-md);
    background: var(--bg-recess);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--border-subtle);
  }

  .mode {
    position: relative;
    flex: 1;
    min-width: 0;
    padding: var(--sp-050) var(--sp-100);
    border: 0;
    border-radius: var(--r-sm);
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    font-size: var(--fs-075);
    font-weight: var(--fw-medium);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    cursor: pointer;
  }

  .mode:hover:not([aria-disabled='true']) { color: var(--text-primary); }
  /* A way not open here: drawn, quieter, its reason said to a screen reader and shown on hover. */
  .mode[aria-disabled='true'] { color: var(--text-subtle); cursor: not-allowed; }
  .why { position: absolute; inline-size: var(--sp-025); block-size: var(--sp-025); overflow: hidden; clip-path: inset(50%); white-space: nowrap; }

  .mode[aria-selected='true'] { background: var(--bg-surface); color: var(--text-primary); font-weight: var(--fw-semibold); box-shadow: var(--shadow-raised); }

  /* The footer: keep capturing said quietly, the one button at the end at the small size. */
  .actions { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-150); }
  .keep { color: var(--text-secondary); }
  .keep :global(.label) { color: var(--text-secondary); }

  .enter { display: inline-flex; margin-inline-start: var(--sp-050); }

  .pill:focus-visible,
  .pill-x:focus-visible,
  .token:focus-visible,
  .mode:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  /* A thumb's target (§7): where the pointer is coarse or the window a phone's, the control's press
     reaches layout.target, by its own height or beyond its drawn box. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    .mode { min-block-size: var(--layout-target); }
    button.pill { position: relative; }
    button.pill::after { content: ''; position: absolute; inset-block: min(0%, calc((100% - var(--layout-target)) / 2)); inset-inline: min(0%, calc((100% - var(--layout-target)) / 2)); }
    .token { position: relative; }
    .token::after { content: ''; position: absolute; inset-block: min(0%, calc((100% - var(--layout-target)) / 2)); inset-inline: min(0%, calc((100% - var(--layout-target)) / 2)); }
  }
</style>
