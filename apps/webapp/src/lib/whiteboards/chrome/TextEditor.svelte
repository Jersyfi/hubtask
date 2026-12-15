<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The field an object's words are written in, in place (specification-client.md §4.5): laid out
  // at one board unit per pixel - the words' size, line height, width, padding, font and
  // alignment as the board draws them - and then turned and scaled with the object, so its lines
  // are the drawing's at every zoom and turn. The small format bar above it offers the size, the
  // marks, the list, the alignment, a link and an emoji. Escape, Tab, a press on the board and the
  // field losing the focus write the words once, as one step.
  import { untrack } from 'svelte';
  import { FloatingToolbar, IconButton, Input, Menu, Popover, Tooltip, type MenuItem } from '@hubtask/design-system/components';
  import { createTextEditor, focusAtEnd, type Editor } from '@hubtask/editor';
  import {
    CELL_PADDING, cellLayout, hasHead, tableLayout,
    CHIP_INSET, CHIP_ROUND, LINE_HEIGHT, NOTE_PADDING, labelBox, labelPoint, LIST_INDENT, MAX_TEXT_RUNES, TEXT_ALIGNS, docOfText, runeCount, storedText, textAlignOf, textOfDoc, textSizeOf, toWorld, turnOf, wordsBox, type TextAlign,
  } from '@hubtask/whiteboard';

  import { messages, t } from '../../i18n/i18n.svelte.ts';
  import { formatCount } from '../../i18n/number.ts';
  import EmojiPicker from '../../pages/EmojiPicker.svelte';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import { keys } from '../objectacts.ts';
  import { measurer } from '../stage/measure.ts';
  import { revealed } from '../store/reveal.ts';
  import { linkAddress } from '../../data/whiteboards.ts';
  import { ALIGN_GLYPHS } from './textbar.ts';
  import TextSize from './TextSize.svelte';

  const { store }: { store: BoardStore } = $props();
  /** The object whose words are edited; a connector's label as the box it is laid out in, at its place (§6.4). */
  const editing = $derived.by(() => {
    // The object just put (the note tool, Tab's child) is in the model before the next frame draws
    // it: the field opens with it, so no key typed at once reaches the board.
    const e = store.editing ? store.byId.get(store.editing) ?? store.wordedNow(store.editing) : undefined;
    if (e?.kind !== 'CONNECTOR') return e;
    const at = labelPoint(e, store.byId);
    const field = labelBox(e);
    const lineHeight = LINE_HEIGHT * textSizeOf(e) + 2 * NOTE_PADDING;
    return { ...field, x: at.x - field.width / 2, y: at.y - lineHeight / 2, height: lineHeight };
  });
  const size = $derived(editing ? textSizeOf(editing) : 14);
  /** A connector's label is edited on its pill. */
  const isLabel = $derived(!!store.editing && store.byId.get(store.editing)?.kind === 'CONNECTOR');
  /** A table's cell in the field (§7.3): its box in the table as laid out, and whether it is in the head row. */
  const cell = $derived.by(() => {
    const at = store.editingCell;
    if (!at || editing?.kind !== 'TABLE') return undefined;
    const laid = tableLayout(editing, (text, width, isHead) => cellLayout(editing, text, width, isHead, measurer));
    return {
      at, x: editing.x + (laid.lefts[at.col] ?? 0), y: editing.y + (laid.tops[at.row] ?? 0),
      width: laid.widths[at.col] ?? 0, height: laid.heights[at.row] ?? 0, isHead: hasHead(editing) && at.row === 0,
    };
  });
  /** What the field stands open for: the object, and a table's cell by its row's and column's ids, which another person's row put in does not change. */
  const openKey = () => (store.editing ? `${store.editing}${store.editingRef ? `:${store.editingRef.row}:${store.editingRef.col}` : ''}` : undefined);
  const align = $derived<TextAlign>(editing ? textAlignOf(editing) : 'LEFT');

  let host = $state<HTMLElement | null>(null);
  let field = $state<HTMLElement | null>(null);
  let bar = $state<HTMLElement | null>(null);
  let room = $state<HTMLElement | null>(null);
  let editor: Editor | undefined;
  /** Rises with every change of the field, so the marks' toggles read the selection. */
  let version = $state(0);
  let isFull = $state(false);
  let isLinking = $state(false);
  let address = $state('');
  let isPickingEmoji = $state(false);
  let isSizing = $state(false);

  // One editor per opening: a new object opened (Tab's neighbour) builds a new one.
  $effect(() => {
    const id = store.editing;
    const element = host;
    if (!id || !element) return;
    untrack(() => open(element));
    return () => { editor?.destroy(); editor = undefined; isFull = false; isLinking = false; };
  });

  // The field taken away with its words unwritten - the board left, the page changed - writes them,
  // as a press beside it does (§4.5). Not in the opening's teardown: `{#key}` gives the next object
  // a new host, which tears down that object's own first opening while it is still being edited.
  $effect(() => () => untrack(() => { if (store.editing) store.commitEdit(); }));

  // A size chosen while the field is open moves the list markers' indent with it.
  $effect(() => {
    void size;
    untrack(() => { if (editor && !editor.isDestroyed) editor.view.dispatch(editor.state.tr); });
  });

  /** The object this field was opened for: a focus that leaves late never writes another's. */
  let openedFor: string | undefined;

  function open(element: HTMLElement) {
    const from = editing;
    const inCell = !!store.editingRef;
    openedFor = openKey();
    // The words as they were: a line left as it was is written as it was (§4.5).
    const original = store.draft;
    /** How many characters the words hold as they will be stored: a change that does not add any always stands. */
    let held = runeCount(storedText(original));
    // A label takes no list (§6.4): its `- ` stays the characters typed.
    const hasLists = from?.kind !== 'CONNECTOR';
    editor = createTextEditor({
      element,
      doc: docOfText(original, (ref) => store.chipName(ref), hasLists),
      hasLists,
      label: t('app.whiteboards.words'),
      onChange: (doc) => { store.draft = textOfDoc(doc, original); held = runeCount(storedText(store.draft)); isFull = false; },
      accepts: (doc) => { const count = runeCount(storedText(textOfDoc(doc, original))); return count <= MAX_TEXT_RUNES || count <= held; },
      onRefused: () => { isFull = true; },
      // The layout's indent (specification-client.md §4.3): the field breaks an item where the board does.
      listIndent: (marker) => Math.max(LIST_INDENT * size, measurer.width(marker, { size }) + 0.5 * size),
      keys: {
        Escape: () => { done(); store.parts.surface?.focus(); return true; },
        // In a note's or a shape's field Tab writes the words and puts a connected child, Ctrl/⌘ Enter a
        // connected sibling (§5.6); in a text's Tab is the browser's, and the focus leaving writes them.
        ...(from && (from.kind === 'STICKY' || from.kind === 'SHAPE') ? {
          Tab: () => { done(); store.grow(store.byId.get(from.id) ?? from, 'child'); return true; },
          'Mod-Enter': () => { done(); store.grow(store.byId.get(from.id) ?? from, 'sibling'); return true; },
        } : {}),
        // In a cell's field Tab writes the words and opens the next cell's, Shift+Tab the one before;
        // past the last a row is added (§7.3). Escape writes them and chooses the cell. The cell is
        // read at the key, where another person's row may have moved it.
        ...(from?.kind === 'TABLE' && inCell ? {
          Tab: () => { toCell(from.id, false); return true; },
          'Shift-Tab': () => { toCell(from.id, true); return true; },
          Escape: () => { const at = store.editingCell; done(); if (at) store.chooseCell(from.id, at); store.parts.surface?.focus(); return true; },
        } : {}),
        'Mod-k': () => { linkAsked(); return true; },
      },
    });
    // A transaction can come while the field is taken down: the toggles read it after.
    editor.on('transaction', () => queueMicrotask(() => { version += 1; }));
    // The caret kept in the room the islands leave (2.4.11): the board's view moves, never the page.
    // Only once the person moves the caret or types: opening the field never moves the board.
    keyed = false;
    editor.view.dom.addEventListener('keydown', () => { keyed = true; });
    editor.on('selectionUpdate', () => { if (keyed) queueMicrotask(caretInSight); });
    editor.on('update', () => { if (keyed) queueMicrotask(caretInSight); });
    store.parts.editor = editor.view.dom as HTMLElement;
    // Focused now, at its end, in the flush that opened it: N, Enter, a double click and Tab's
    // neighbour type into it at once. Not the editor's own focus, which waits for a frame and then
    // puts back the selection it had, undoing a key pressed in between.
    focusAtEnd(editor);
    // The character that opened a chosen cell's field is its first (§7.3).
    if (store.typed) { editor.commands.insertContent(store.typed); store.typed = ''; }
  }

  /** Tab in a cell's field: its words written, the next cell's field opened in the same flush. */
  function toCell(id: string, back: boolean) {
    const from = store.editingCell;
    done();
    if (!from) return;
    const next = store.nextCellOf(id, from, back);
    if (next) store.editCell(id, next);
    else { store.chooseCell(id, from); store.parts.surface?.focus(); }
  }

  /** Whether a key was pressed in the field since it opened. */
  let keyed = false;

  /** Moves the board's view the least way that shows the caret in the room between the islands. */
  function caretInSight() {
    const surface = store.parts.surface;
    if (!editor || editor.isDestroyed || !surface || !editor.isFocused) return;
    const caret = editor.view.coordsAtPos(editor.state.selection.head);
    const stage = surface.getBoundingClientRect();
    const { view } = store;
    const at = (x: number, y: number) => ({ x: view.x + (x - stage.left) / view.zoom, y: view.y + (y - stage.top) / view.zoom });
    const from = at(caret.left, caret.top);
    const to = at(caret.right, caret.bottom);
    // design-system-lint-ignore: a box on the board, as `revealed` takes it.
    const next = revealed(view, { left: from.x, top: from.y, right: to.x, bottom: to.y }, store.room());
    if (next) store.view = next;
  }

  function done() {
    if (store.editing) store.commitEdit();
  }

  /** The words written after the event that ended the field, never while the screen is drawn. */
  function doneLater(id: string) {
    queueMicrotask(() => { if (openKey() === id) store.commitEdit(); });
  }

  /** The focus left the field: its words are written, unless it went to the format bar or one of its popovers. */
  function left(event: FocusEvent) {
    const to = event.relatedTarget as Node | null;
    if (to && (host?.contains(to) || bar?.contains(to) || (to instanceof Element && to.closest('[data-board-format]')))) return;
    if (isLinking || isPickingEmoji || isSizing) return;
    // The field taken away by a press on the board or another object opened: that wrote it already.
    const id = openedFor;
    if (!id || openKey() !== id) return;
    // A composition under way (IME) ends before its words are written.
    if (editor?.view.composing) {
      editor.view.dom.addEventListener('compositionend', () => doneLater(id), { once: true });
      return;
    }
    doneLater(id);
  }

  const active = (mark: string) => { void version; return editor?.isActive(mark) ?? false; };
  const run = (act: (e: Editor) => void) => { if (editor) act(editor); };

  function linkAsked() {
    linkError = undefined;
    address = editor ? String(editor.getAttributes('link')['href'] ?? '') : '';
    isLinking = true;
  }

  /** Words in the address field that are no web address, said under it in the product's words. */
  let linkError = $state<string | undefined>(undefined);

  function linked() {
    const typed = address.trim();
    // `example.org` is an https address (`linkAddress`); what is none is said, and the field stays open.
    const href = typed === '' ? '' : linkAddress(typed);
    if (href === undefined) { linkError = t('whiteboards.link_url_invalid'); return; }
    isLinking = false;
    linkError = undefined;
    if (!editor) return;
    if (href === '') editor.chain().focus().extendMarkRange('link').unsetLink().run();
    else editor.chain().focus().extendMarkRange('link').setLink({ href }).run();
  }

  /** Where the field stands on the screen: the words' box's corner turned with the object, then the zoom. */
  const placed = $derived.by(() => {
    const e = editing;
    if (!e) return undefined;
    const { view } = store;
    if (isLabel) {
      // A label's field is its pill (§6.4): as wide as its words, at most the label's width, centred
      // half way along the line, over it, so the line does not cross the words while they are typed.
      const at = { x: e.x + e.width / 2, y: e.y + e.height / 2 - (LINE_HEIGHT * size) / 2 - size / 4 };
      return {
        // design-system-lint-ignore: centred on a point of the board, which no writing direction turns.
        transform: `translate(${(at.x - view.x) * view.zoom}px, ${(at.y - view.y) * view.zoom}px) scale(${view.zoom}) translateX(-50%)`,
        width: 'max-content',
        padding: `${size / 4}px ${size / 2}px`,
        minHeight: '0',
      };
    }
    if (cell) {
      // A cell's field is the cell (§7.3): its column's width, its padding, at least its row's height.
      return {
        transform: `translate(${(cell.x - view.x) * view.zoom}px, ${(cell.y - view.y) * view.zoom}px) scale(${view.zoom})`,
        width: `${cell.width}px`,
        padding: `${CELL_PADDING}px`,
        minHeight: `${cell.height}px`,
      };
    }
    const box = wordsBox(e);
    // A shape's field is its inner box, the words centred in it as the drawing centres them.
    const corner = toWorld(e, { x: box.left, y: box.top });
    return {
      transform: `translate(${(corner.x - view.x) * view.zoom}px, ${(corner.y - view.y) * view.zoom}px) rotate(${turnOf(e)}deg) scale(${view.zoom})`,
      width: `${box.width}px`,
      padding: `${box.padding}px`,
      minHeight: `${box.height}px`,
    };
  });

  /** The field's box in the window, which the format bar stands above. */
  const fieldBox = $derived.by(() => {
    void version; void store.view.x; void store.view.y; void store.view.zoom; void editing;
    const r = field?.getBoundingClientRect();
    // design-system-lint-ignore: a box in the window, as getBoundingClientRect answers it.
    return r ? { left: r.left, top: r.top, width: r.width, height: r.height } : undefined;
  });

  /** What a narrow bar folds under ⋯ (a phone's width), each act as its own row. */
  function foldedItems(folded: readonly string[]): MenuItem[] {
    void version;
    const rows: Record<string, () => MenuItem[]> = {
      bold: () => [{ id: 'bold', label: t('app.whiteboards.text_bold'), icon: 'bold', kind: 'radio' as const, checked: active('bold') }],
      italic: () => [{ id: 'italic', label: t('app.whiteboards.text_italic'), icon: 'italic', kind: 'radio' as const, checked: active('italic') }],
      strike: () => [{ id: 'strike', label: t('app.whiteboards.text_strike'), icon: 'strikethrough', kind: 'radio' as const, checked: active('strike') }],
      list: () => [{ id: 'list', label: t('app.whiteboards.text_list'), icon: 'list', kind: 'radio' as const, checked: active('bulletList') }],
      numbers: () => [{ id: 'numbers', label: t('app.whiteboards.text_numbers'), icon: 'list-ordered', kind: 'radio' as const, checked: active('orderedList') }],
      align: () => TEXT_ALIGNS.map((each) => ({ id: each, label: t(`app.whiteboards.text_align_${each.toLowerCase()}`), icon: ALIGN_GLYPHS[each], kind: 'radio' as const, checked: each === align })),
      link: () => [{ id: 'link', label: t('app.whiteboards.text_link'), icon: 'link' }],
      emoji: () => [{ id: 'emoji', label: t('app.whiteboards.text_emoji'), icon: 'smile' }],
    };
    return folded.filter((id) => !isLabel || (id !== 'list' && id !== 'numbers' && id !== 'align')).flatMap((id) => rows[id]?.() ?? []);
  }

  function foldedChosen(id: string) {
    const acts: Record<string, () => void> = {
      bold: () => run((e) => e.chain().focus().toggleBold().run()),
      italic: () => run((e) => e.chain().focus().toggleItalic().run()),
      strike: () => run((e) => e.chain().focus().toggleStrike().run()),
      list: () => run((e) => e.chain().focus().toggleBulletList().run()),
      numbers: () => run((e) => e.chain().focus().toggleOrderedList().run()),
      link: () => linkAsked(),
      emoji: () => { isPickingEmoji = true; },
    };
    if ((TEXT_ALIGNS as readonly string[]).includes(id)) {
      if (editing) store.alignWords([editing.id], id as TextAlign);
      editor?.commands.focus();
    } else acts[id]?.();
  }

  function sized(next: number) {
    if (editing) store.sizeWords([editing.id], next);
    editor?.commands.focus();
  }
</script>

{#if editing && placed}
  <!-- Before the field: Shift+Tab reaches the format bar, Tab leaves the field and writes its words (§4.5). -->
  <!-- The format bar's room is the selection bar's (§11.2): between the top islands and the dock. -->
  <div class="room" bind:this={room} data-board-room>
  <FloatingToolbar label={t('app.whiteboards.format')} {room} box={fieldBox} data-board-format>
    <span data-toolbar-item="size" bind:this={bar}><TextSize {size} bind:isOpen={isSizing} onpick={sized} /></span>
    <span class="seam" aria-hidden="true" data-toolbar-item="seam0"></span>
    <span data-toolbar-item="bold"><Tooltip text={t('app.whiteboards.text_bold')} keys={keys('field.bold')?.drawn}><IconButton size="sm" icon="bold" tone="subtle" aria-pressed={active('bold')} aria-keyshortcuts={keys('field.bold')?.aria} label={t('app.whiteboards.text_bold')} onclick={() => run((e) => e.chain().focus().toggleBold().run())} /></Tooltip></span>
    <span data-toolbar-item="italic"><Tooltip text={t('app.whiteboards.text_italic')} keys={keys('field.italic')?.drawn}><IconButton size="sm" icon="italic" tone="subtle" aria-pressed={active('italic')} aria-keyshortcuts={keys('field.italic')?.aria} label={t('app.whiteboards.text_italic')} onclick={() => run((e) => e.chain().focus().toggleItalic().run())} /></Tooltip></span>
    <span data-toolbar-item="strike"><Tooltip text={t('app.whiteboards.text_strike')} keys={keys('field.strike')?.drawn}><IconButton size="sm" icon="strikethrough" tone="subtle" aria-pressed={active('strike')} aria-keyshortcuts={keys('field.strike')?.aria} label={t('app.whiteboards.text_strike')} onclick={() => run((e) => e.chain().focus().toggleStrike().run())} /></Tooltip></span>
    {#if !isLabel}
    <span class="seam" aria-hidden="true" data-toolbar-item="seam1"></span>
    <span data-toolbar-item="list"><Tooltip text={t('app.whiteboards.text_list')} keys={keys('field.bullets')?.drawn}><IconButton size="sm" icon="list" tone="subtle" aria-pressed={active('bulletList')} aria-keyshortcuts={keys('field.bullets')?.aria} label={t('app.whiteboards.text_list')} onclick={() => run((e) => e.chain().focus().toggleBulletList().run())} /></Tooltip></span>
    <span data-toolbar-item="numbers"><Tooltip text={t('app.whiteboards.text_numbers')} keys={keys('field.numbers')?.drawn}><IconButton size="sm" icon="list-ordered" tone="subtle" aria-pressed={active('orderedList')} aria-keyshortcuts={keys('field.numbers')?.aria} label={t('app.whiteboards.text_numbers')} onclick={() => run((e) => e.chain().focus().toggleOrderedList().run())} /></Tooltip></span>
    <!-- A label's words stand centred on its pill, as every label's (§6.4): it has no alignment. -->
    <span data-toolbar-item="align">
      <Menu label={t('app.whiteboards.text_align')} items={TEXT_ALIGNS.map((each) => ({ id: each, label: t(`app.whiteboards.text_align_${each.toLowerCase()}`), icon: ALIGN_GLYPHS[each], kind: 'radio' as const, checked: each === align }))} onselect={(next: string) => { if (editing) store.alignWords([editing.id], next as TextAlign); editor?.commands.focus(); }} placement={{ side: 'block-start', align: 'center' }}>
        {#snippet trigger(props)}<IconButton size="sm" icon={ALIGN_GLYPHS[align]} label={`${t('app.whiteboards.text_align')}: ${t(`app.whiteboards.text_align_${align.toLowerCase()}`)}`} {...props} />{/snippet}
      </Menu>
    </span>
    {/if}
    <span class="seam" aria-hidden="true" data-toolbar-item="seam2"></span>
    <span data-toolbar-item="link">
      <Popover label={t('app.whiteboards.text_link')} bind:isOpen={isLinking} placement={{ side: 'block-start', align: 'center' }}>
        {#snippet trigger(props)}<Tooltip text={t('app.whiteboards.text_link')} keys={keys('field.link')?.drawn}><IconButton size="sm" icon="link" tone="subtle" aria-pressed={active('link')} aria-keyshortcuts={keys('field.link')?.aria} label={t('app.whiteboards.text_link')} {...props} onclick={linkAsked} /></Tooltip>{/snippet}
        <form class="address" data-board-format novalidate onsubmit={(event) => { event.preventDefault(); linked(); }}>
          <Input label={t('app.whiteboards.link_address')} bind:value={address} type="url" error={linkError} oninput={() => { linkError = undefined; }} />
        </form>
      </Popover>
    </span>
    <span data-toolbar-item="emoji">
      <Popover label={t('app.whiteboards.text_emoji')} bind:isOpen={isPickingEmoji} placement={{ side: 'block-start', align: 'center' }}>
        {#snippet trigger(props)}<IconButton size="sm" icon="smile" tone="subtle" label={t('app.whiteboards.text_emoji')} {...props} />{/snippet}
        <div data-board-format><EmojiPicker onpick={(emoji) => { isPickingEmoji = false; editor?.chain().focus().insertContent(emoji).run(); }} /></div>
      </Popover>
    </span>
    {#snippet overflow(folded)}
      {#if folded.some((id) => !id.startsWith('seam'))}
        <Menu label={t('app.whiteboards.more')} items={foldedItems(folded)} onselect={foldedChosen} placement={{ side: 'block-start', align: 'end' }}>
          {#snippet trigger(props)}<IconButton size="sm" icon="ellipsis" label={t('app.whiteboards.more')} {...props} />{/snippet}
        </Menu>
      {/if}
    {/snippet}
  </FloatingToolbar>
  </div>
  <!-- A field per object: the next one opened at once (Tab, a held tool) builds its own. -->
  {#key openKey()}
  <div
    class="field"
    class:shape={editing.kind === 'SHAPE'}
    class:label={isLabel}
    class:cell={!!cell}
    class:head={!!cell?.isHead}
    bind:this={field}
    style:transform={placed.transform}
    style:inline-size={placed.width}
    style:min-block-size={placed.minHeight}
    style:padding={placed.padding}
    style:font-size={`${size}px`}
    style:line-height={String(LINE_HEIGHT)}
    style:--chip-inset={`${CHIP_INSET * size}px`}
    style:--chip-round={`${CHIP_ROUND * size}px`}
    style:text-align={align.toLowerCase()}
    data-align={align.toLowerCase()}
    style:color={editing.kind === 'TEXT' && editing.color_token ? `var(--label-${editing.color_token}-fg)` : undefined}
    data-board-field
  >
    <div class="editor" bind:this={host} onfocusout={left}></div>
    {#if isFull}<p class="full" role="status">{t('app.whiteboards.text_full', { maximum: formatCount(MAX_TEXT_RUNES, messages.locale) })}</p>{/if}
  </div>
  {/key}
{/if}

<style>
  /* One board unit per pixel, turned and scaled as the object (§4.5): the font, line height and
     wrapping are the drawing's (`stage/measure.ts`, §4.3). */
  .field {
    position: absolute;
    inset-block-start: 0;
    inset-inline-start: 0;
    box-sizing: border-box;
    transform-origin: 0 0;
    font-family: var(--font-ui);
    font-weight: var(--fw-text);
    color: var(--text-primary);
    outline: var(--bw-ring) solid var(--accent-primary);
    outline-offset: var(--bw-ring);
    border-radius: var(--r-sm);
  }
  .field.shape { display: flex; flex-direction: column; justify-content: center; }
  /* A cell's field fills the cell, an accent edge inside it, as scene table draws it. */
  .field.cell { background: var(--bg-surface); outline-offset: calc(-1 * var(--bw-ring)); border-radius: 0; }
  .field.head { font-weight: var(--fw-semibold); }
  .field.label { background: var(--bg-surface); min-inline-size: var(--sp-400); max-inline-size: calc(var(--sp-1000) * 3); border-radius: var(--r-xs); }
  .field :global(.board-field) { outline: none; white-space: pre-wrap; overflow-wrap: anywhere; }
  /* The board's words' colour: a page paragraph's quieter tone would make the field lighter than the drawing. */
  .field :global(.board-field p) { margin: 0; color: inherit; }
  .field :global(.board-field strong) { font-weight: var(--fw-semibold); }
  .field :global(.board-field a) { color: var(--text-brand); }
  /* A chip as the board draws it (`render/Words.svelte`): its name on a sunken pill. */
  .field :global(.board-field [data-chip]) { padding-inline: var(--chip-inset); border-radius: var(--chip-round); background: var(--bg-surface-sunken); }
  /* A list as the layout places it (§4.3): the marker hangs before the item's first line, the
     words wrap in the width less the indent, a centred item centred in the whole width. */
  .field :global(.board-field :is(ul, ol)) { margin: 0; padding: 0; list-style: none; }
  .field :global(.board-field li > p) { padding-inline-start: var(--indent); }
  .field[data-align='center'] :global(.board-field li > p) { padding-inline: calc(var(--indent) / 2); }
  .field :global(.board-marker) { display: inline-block; inline-size: var(--indent); margin-inline-start: calc(-1 * var(--indent)); text-align: start; font-weight: var(--fw-text); font-style: normal; text-decoration: none; }
  .full { margin: 0; padding-block-start: var(--sp-050); color: var(--text-danger); font-size: var(--fs-075); line-height: normal; }
  .room {
    position: absolute;
    inset-inline: var(--sp-100);
    inset-block: calc(var(--sp-200) + var(--density-control-md-min));
    pointer-events: none;
  }
  .room :global([data-floating-toolbar]) { pointer-events: auto; z-index: var(--z-raised); }
  .room :global(.floating-bar[data-floating-toolbar][data-contained]) { margin-block: var(--sp-250); }
  /* The format bar's controls side by side at the bar's own gap, as scene text draws them. */
  .room :global([data-floating-toolbar] [role='toolbar']) { gap: var(--sp-025); }
  .seam { align-self: stretch; inline-size: var(--bw-hairline); margin-inline: var(--sp-050); background: var(--border-subtle); }
  .address { display: grid; inline-size: var(--layout-arrange-width); }
</style>
