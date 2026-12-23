<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Insert* › *Import…* (`specification-client.md` §9.1, scene import): where the board comes
  // from, the file, read by the server once uploaded, its objects drawn small with their counts and
  // the report before anything is made, then put on this board as one step or made a new board.
  // Pictures and a PDF leave for the board's own placing. The states live in `import/flow.ts`.
  import { Badge, Banner, Button, ChoiceCards, Dialog, Icon, IconButton, ProgressBar, Radio, StepBar, UploadField, ViewSwitcher, type DialogAction } from '@hubtask/design-system/components';
  import { MAX_ELEMENTS, type Element } from '@hubtask/whiteboard';
  import { untrack } from 'svelte';

  import { announcer } from '../../../announce.svelte.ts';
  import { manifest } from '../../../data/capabilities.svelte.ts';
  import { containers } from '../../../data/containers.svelte.ts';
  import { media } from '../../../data/media.svelte.ts';
  import { uploadLimitOf } from '../../../data/media.ts';
  import { whiteboards } from '../../../data/whiteboards.svelte.ts';
  import { formatFileSize } from '../../../i18n/bytes.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import FailureNote from '../../../frame/FailureNote.svelte';
  import { viewport } from '../../../frame/viewport.svelte.ts';
  import { renderProblem } from '../../../problem.ts';
  import { FORMAT_TILES, ImportFlow, TOOL_TILES, isTableTooLarge, isValues, passes, reportOf, titleOf, tooManyOf, type FlowState, type Tile, type ValuesAs } from '../../import/flow.ts';
  import { kindIcon, kindWords } from '../../import/kinds.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import { limitsOf } from '../../store/size.ts';
  import ImportPreview from '../ImportPreview.svelte';
  import ImportReport from '../ImportReport.svelte';

  const { store }: { store: BoardStore } = $props();

  const size = (bytes: number) => formatFileSize(bytes, messages.locale, (code, params) => messages.t(code, params));
  const limit = $derived(uploadLimitOf(manifest.value));

  const flow: ImportFlow = new ImportFlow({
      fileLimit: () => uploadLimitOf(manifest.value),
      room: (target) => {
        const limits = limitsOf(manifest.value?.limits as Record<string, unknown> | undefined);
        const objects = limits.elements ?? MAX_ELEMENTS;
        const files = limits.files ?? Number.POSITIVE_INFINITY;
        return target === 'new' ? { objects, files } : { objects: objects - store.elements.length, files: files - store.fileCount };
      },
      // The conversion knows a file by its content (`specification.md` §6.2); a type the system
      // gives an ending such as .xmind is refused as not the bytes'. Only an SVG claims its type:
      // passed through as a picture, it is stored as what it claims, and its bytes sniff as text.
      upload: (file, key, signal, progress, passed) => media.upload(file.type === 'image/svg+xml' ? file : new File([file], file.name), 'IMPORT', {
        idempotencyKey: key, signal, invalidates: [], onProgress: progress, onStaged: (object) => passed('staged', object.id), onSent: (object) => passed('sent', object.id),
      }),
      confirm: (id, key, signal) => media.confirm(id, { idempotencyKey: key, invalidates: [], signal }),
      convert: (id, valuesAs, signal) => whiteboards.convert(store.board.hub_id, { media_id: id, ...(valuesAs ? { values_as: valuesAs } : {}) }, signal),
      place: (files) => store.putFiles(files),
      put: (conversion, target, name, placed) => store.putImport(conversion, target, name, placed),
      failure: (error) => {
        const rendered = renderProblem(error as never, messages);
        const tooMany = tooManyOf(error);
        return {
          text: rendered.message,
          problem: rendered,
          canRetry: passes(error),
          ...(tooMany ? { tooMany } : {}),
          ...(isTableTooLarge(error) ? { asNotes: true } : {}),
        };
      },
      words: {
        empty: t('app.whiteboards.upload_empty'),
        tooLarge: (most) => t('app.media.too_large', { limit_bytes: size(most) }),
        held: t('app.whiteboards.import_held'),
        stillWorking: t('app.whiteboards.import_still_working'),
      },
      changed: () => {
        const was = shown;
        shown = { ...flow.state };
        // What a reader cannot see change: the reading starting, a re-read too, the preview
        // arriving and a refusal. Said by the page's one region, which was there before; the read
        // phase's bar carries no live value, and the refusal's note no region, so each is heard once.
        const isReading = (state: FlowState) => state.step === 'converting' && state.phase === 'read';
        if (isReading(shown) && !isReading(was)) announcer.say(t('app.whiteboards.import_reading'));
        // Compared on the flow's own state: `shown` is a proxy, whose members are new at every copy.
        const conversion = flow.state.conversion;
        if (flow.state.step === 'preview' && conversion && conversion !== saidConversion) {
          saidConversion = conversion;
          announcer.say(t('app.whiteboards.import_preview_arrived', { count: conversion.elements.length }));
        }
        const failure = flow.state.failure;
        if (failure && failure !== saidFailure) announcer.say(failure.text);
        saidFailure = failure;
      },
    });
  let shown = $state<FlowState>({ ...flow.state });
  /** The conversion whose preview was said: said once, again only for a new reading. */
  let saidConversion: unknown;
  /** The refusal said: said once, again only for a new one. */
  let saidFailure: unknown;

  let tile = $state<Tile | undefined>(undefined);
  const steps = $derived([
    { id: 'source', label: t('app.whiteboards.import_step_source') },
    { id: 'file', label: t('app.whiteboards.import_step_file') },
    { id: 'preview', label: t('app.whiteboards.import_step_preview') },
    { id: 'done', label: t('app.whiteboards.import_step_done') },
  ]);
  const current = $derived(shown.step === 'source' ? 'source' : shown.step === 'preview' ? 'preview' : 'file');
  // What arrives is the tile's line, said whole; where it comes from is its summary, cut after two
  // lines (`ChoiceCards`), which a reader hears whole.
  const tileOf = (value: Tile) => ({
    value,
    label: t(`app.whiteboards.import_tile_${value}`),
    description: t(`app.whiteboards.import_tile_${value}_arrives`),
    ...(messages.has(`app.whiteboards.import_tile_${value}_about`) ? { summary: t(`app.whiteboards.import_tile_${value}_about`) } : {}),
  });
  const tileGroups = $derived([
    { label: t('app.whiteboards.import_formats'), options: (Object.entries(FORMAT_TILES) as [Tile, readonly string[]][]).map(([value, endings]) => ({ ...tileOf(value), icon: 'file' as const, chips: endings })) },
    { label: t('app.whiteboards.import_tools'), options: TOOL_TILES.map((value) => ({ ...tileOf(value), icon: ({ whiteboard: 'frame', notes: 'sticky-note', table: 'table' } as const)[value] })) },
  ]);
  /** The way the file step says for the tile chosen: a tool's way out of it, a format's what arrives. */
  const wayOf = (value: Tile) => t((TOOL_TILES as readonly string[]).includes(value) ? `app.whiteboards.import_tile_${value}_way` : `app.whiteboards.import_tile_${value}_arrives`);
  const hint = $derived(limit === undefined ? t('app.whiteboards.import_file_hint') : t('app.whiteboards.import_file_hint_limit', { limit: size(limit) }));

  const conversion = $derived(shown.conversion);
  const report = $derived(conversion ? reportOf(conversion) : undefined);
  const overflow = $derived(shown.step === 'preview' ? flow.overflow() : undefined);
  const overflowWords = $derived(
    overflow?.kind === 'objects' ? t(shown.target === 'new' ? 'app.whiteboards.import_too_many_new' : 'app.whiteboards.import_too_many', { found: overflow.found, room: overflow.room })
      : overflow ? t('app.whiteboards.import_too_many_files', { found: overflow.found, room: overflow.room }) : undefined,
  );
  const targets = $derived([
    { id: 'this', label: t('app.whiteboards.import_target_this') },
    { id: 'new', label: t('app.whiteboards.import_target_new') },
  ]);
  const valuesChoices = $derived((['TABLE', 'NOTE_PER_ROW', 'NOTE_PER_CELL'] as const).map((id) => ({ value: id, label: t(`app.whiteboards.import_values_${id.toLowerCase()}`) })));
  // On a phone the primary stands in the bar beside the title, which a long label would break.
  const putLabel = $derived(shown.target === 'new' ? t(viewport.isCompact ? 'app.whiteboards.import_make_short' : 'app.whiteboards.import_make')
    : viewport.isCompact ? t('app.whiteboards.import_put_short') : t('app.whiteboards.import_put_button', { count: conversion?.elements.length ?? 0 }));

  const tooMany = $derived(shown.step === 'failed' ? shown.failure?.tooMany : undefined);

  $effect(() => {
    if (shown.isClosed) untrack(() => { store.isImporting = false; });
  });

  /** The way back of each step: Cancel stops a reading, Back and *Choose another file* return to the file. */
  const secondary = $derived(
    shown.step === 'converting' ? { label: t('app.whiteboards.import_cancel'), onclick: () => flow.cancel() }
      : shown.step === 'preview' ? { label: t('app.whiteboards.import_back'), onclick: () => flow.back() }
      : shown.step === 'failed' ? { label: t('app.whiteboards.import_another'), onclick: () => flow.back() }
      : shown.step === 'file' ? { label: t('app.whiteboards.import_back'), onclick: () => flow.toSource() }
      : { label: t('app.links.cancel'), onclick: () => { store.isImporting = false; } },
  );
  const primary = $derived<DialogAction | undefined>(
    shown.step === 'source' ? { label: t('app.whiteboards.import_next'), onclick: (): void => flow.next(tile) }
      : shown.step === 'preview' ? {
          label: putLabel, onclick: (): void => void flow.put(), isBusy: shown.isPutting, busyLabel: t('app.whiteboards.import_putting'),
          ...(overflowWords ? { disabledReason: overflowWords } : (conversion?.elements.length ?? 0) === 0 ? { disabledReason: t('app.whiteboards.import_nothing') } : {}),
        }
      : shown.step === 'failed' && shown.failure?.canRetry ? { label: t(viewport.isCompact ? 'app.whiteboards.import_retry_short' : 'app.whiteboards.import_retry'), onclick: (): void => flow.retry() }
        : shown.step === 'failed' && shown.failure?.asNotes ? { label: t(viewport.isCompact ? 'app.whiteboards.import_as_notes_short' : 'app.whiteboards.import_as_notes'), onclick: (): void => flow.asNotes() }
        : shown.step === 'failed' ? { label: t('app.whiteboards.import_close'), onclick: (): void => { store.isImporting = false; } }
          : undefined,
  );
  /** A failure whose primary is another way on keeps *Close* beside *Choose another file*. */
  const closesToo = $derived(shown.step === 'failed' && (shown.failure?.canRetry === true || shown.failure?.asNotes === true));
</script>

<Dialog size="l" bind:isOpen={store.isImporting} title={tooMany ? t('app.whiteboards.import_too_big_title') : t('app.whiteboards.import_title')} dismissLabel={t('app.links.cancel')} onClose={() => flow.close()} {primary}>
  <div class="body" data-board-import={shown.step}>
    {#if !tooMany}<StepBar label={t('app.whiteboards.import_steps')} {steps} {current} doneLabel={t('app.whiteboards.import_step_done_said')} />{/if}
    {#if shown.step === 'source' || shown.step === 'file'}
      {#if shown.step === 'file' && shown.tile}
        <Banner tone="info" title={t(`app.whiteboards.import_tile_${shown.tile}`)}>{wayOf(shown.tile)}</Banner>
      {/if}
      <UploadField variant="target" label={t('app.whiteboards.import_file')} {hint} chooseLabel={t('app.whiteboards.import_choose')} dropLabel={t('app.whiteboards.import_drop_here')} onChoose={(file) => flow.choose(file)} />
      {#if shown.step === 'source'}
        <ChoiceCards label={t('app.whiteboards.import_from')} isLabelHidden groups={tileGroups} layout="grid" mark="dot" bind:value={() => tile ?? '', (value) => (tile = value as Tile)} />
      {/if}
    {:else if shown.step === 'converting'}
      <div class="file">
        <span class="glyph" aria-hidden="true"><Icon name="file" /></span>
        <span class="named grow"><span class="name" dir="auto">{shown.file?.name}</span><span class="quiet">{size(shown.file?.size ?? 0)}</span></span>
        <IconButton icon="x" size="sm" tone="subtle" label={t('app.whiteboards.import_leave_file', { name: shown.file?.name ?? '' })} onclick={() => flow.cancel()} />
      </div>
      <!-- The amount sent is the bar's live value as it changes; the reading is said by the announcer
           as it starts, so its bar has no live value and its words stand beside it as plain text. -->
      {#if shown.phase === 'upload'}
        <ProgressBar label={t('app.whiteboards.import_uploading')} value={shown.total > 0 ? Math.round((shown.sent / shown.total) * 100) : 0} valueLabel={t('app.whiteboards.import_sent', { sent: size(shown.sent), total: size(shown.total) })} />
        <p class="quiet" aria-hidden="true">{t('app.whiteboards.import_uploading')}</p>
      {:else}
        <ProgressBar label={t('app.whiteboards.import_reading')} />
        <p class="quiet">{t('app.whiteboards.import_reading')}</p>
      {/if}
    {:else if shown.step === 'preview' && conversion && report}
      <div class="preview">
        <div class="left">
          <ImportPreview elements={conversion.elements as Element[]} label={t('app.whiteboards.import_preview_said', { count: conversion.elements.length, name: shown.file?.name ?? '' })} />
          <div class="chips" data-board-import-chips>
            <Badge tone="success" size="sm">{t('app.whiteboards.import_recognised', { format: t(`app.whiteboards.import_format_${conversion.format.toLowerCase()}`) })}</Badge>
            {#each report.counts as each (each.kind)}<Badge size="sm" icon={kindIcon(each.kind)}>{kindWords(messages, each.kind, each.count)}</Badge>{/each}
          </div>
          {#if isValues(conversion.format)}
            <!-- Three answers of several words do not fit a switcher's row beside the drawing. -->
            <Radio label={t('app.whiteboards.import_values')} options={valuesChoices} bind:value={() => shown.valuesAs, (id) => flow.valuesAs(id as ValuesAs)} />
          {/if}
          <div class="ask"><span class="caption" aria-hidden="true">{t('app.whiteboards.import_target')}</span>
            <ViewSwitcher label={t('app.whiteboards.import_target')} views={targets} selected={shown.target} onselect={(id) => flow.target(id as 'this' | 'new')} />
            {#if shown.target === 'new'}<span class="quiet">{t('app.whiteboards.import_target_new_where', { hub: containers.find(store.board.hub_id)?.name ?? '', title: titleOf(conversion.title, shown.file?.name ?? '') })}</span>{/if}</div>
          {#if overflowWords}<FailureNote problem={`${overflowWords} ${t('app.whiteboards.import_nothing_cut')}`} />{/if}
          {#if shown.failure}<FailureNote problem={shown.failure.problem ?? shown.failure.text} />{/if}
        </div>
        <ImportReport {report} />
      </div>
    {:else if tooMany}
      <Banner tone="danger"><strong>{t('app.whiteboards.import_too_big_found', { count: tooMany.found })}</strong> {t('app.whiteboards.import_too_big_body', { count: tooMany.found, name: shown.file?.name ?? '', room: tooMany.room })}</Banner>
      <p class="quiet">{t('app.whiteboards.import_too_big_hint')}</p>
    {:else if shown.step === 'failed' && shown.failure}
      <p class="name" dir="auto">{t('app.whiteboards.import_failed', { name: shown.file?.name ?? '' })}</p>
      {#if shown.failure.isWorking}<Banner tone="info" icon="clock" title={shown.failure.text} />
      {:else}<FailureNote problem={shown.failure.problem ?? shown.failure.text} />{/if}
    {/if}
    {#if shown.step !== 'source'}
      <!-- A full-screen dialog has no foot (below `medium`): the way back of the step stands here,
           and what the foot says beside it. -->
      <div class="back">
        {#if shown.step === 'preview'}<span class="quiet">{t('app.whiteboards.import_nothing_yet')}</span>{/if}
        <Button tone="secondary" onclick={secondary.onclick}>{secondary.label}</Button>
        {#if closesToo}<Button tone="secondary" onclick={() => { store.isImporting = false; }}>{t('app.whiteboards.import_close')}</Button>{/if}
      </div>
    {/if}
  </div>
  {#snippet actions()}
    {#if shown.step === 'preview'}<span class="quiet grow">{t('app.whiteboards.import_nothing_yet')}</span>{/if}
    <Button tone="secondary" onclick={secondary.onclick}>{secondary.label}</Button>
    {#if closesToo}<Button tone="secondary" onclick={() => { store.isImporting = false; }}>{t('app.whiteboards.import_close')}</Button>{/if}
  {/snippet}
</Dialog>

<style>
  .body { display: grid; gap: var(--sp-200); }
  .file {
    display: flex;
    gap: var(--sp-200);
    align-items: center;
    padding: var(--sp-200);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
  }
  .glyph { display: inline-grid; place-items: center; inline-size: var(--sp-500); block-size: var(--sp-500); border-radius: var(--r-md); background: var(--bg-surface-sunken); color: var(--text-secondary); }
  .named { display: grid; gap: var(--sp-050); min-inline-size: 0; }
  .chips { display: flex; flex-wrap: wrap; gap: var(--sp-050); }
  .name { margin: 0; font-weight: var(--fw-semibold); overflow-wrap: anywhere; }
  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .grow { flex: 1; }
  .preview { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr); gap: var(--sp-300); align-items: start; }
  .left { display: grid; gap: var(--sp-150); }
  .ask { display: grid; gap: var(--sp-050); justify-items: start; }
  .caption { color: var(--text-secondary); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
  .back { display: none; gap: var(--sp-150); flex-direction: column; align-items: flex-start; }
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .preview { grid-template-columns: minmax(0, 1fr); }
    .back { display: flex; }
  }
</style>
