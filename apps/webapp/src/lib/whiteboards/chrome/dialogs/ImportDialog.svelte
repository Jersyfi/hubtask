<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Insert* › *Import …* (`specification-client.md` §9.1, scene import): where the board comes
  // from, the file, read by the server once uploaded, its objects drawn small with their counts and
  // the report before anything is made, then put on this board as one step or made a new board.
  // Pictures and a PDF leave for the board's own placing. The states live in `import/flow.ts`.
  import { Banner, Button, ChoiceCards, Dialog, ProgressBar, StepBar, UploadField, ViewSwitcher, type DialogAction } from '@hubtask/design-system/components';
  import { MAX_ELEMENTS, type Element } from '@hubtask/whiteboard';
  import { untrack } from 'svelte';

  import { manifest } from '../../../data/capabilities.svelte.ts';
  import { engine } from '../../../data/engine.ts';
  import { mediaPath, media } from '../../../data/media.svelte.ts';
  import { uploadLimitOf } from '../../../data/media.ts';
  import { whiteboards } from '../../../data/whiteboards.svelte.ts';
  import { formatFileSize } from '../../../i18n/bytes.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import FailureNote from '../../../frame/FailureNote.svelte';
  import { renderProblem } from '../../../problem.ts';
  import { ImportFlow, TILES, isValues, reportOf, type FlowState, type Tile, type ValuesAs } from '../../import/flow.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import { limitsOf } from '../../store/size.ts';
  import ImportPreview from '../ImportPreview.svelte';
  import ImportReport from '../ImportReport.svelte';

  const { store }: { store: BoardStore } = $props();

  const size = (bytes: number) => formatFileSize(bytes, messages.locale, (code, params) => messages.t(code, params));
  /** A number as a message's parameter: the message writes it as the reader's locale writes numbers. */
  const count = (n: number) => n;
  const limit = $derived(uploadLimitOf(manifest.value));
  /** Failures that pass when tried again: a busy server, a read cut short, a connection gone. */
  const RETRIED = new Set(['whiteboards.convert_busy', 'whiteboards.convert_timeout']);

  const flow: ImportFlow = new ImportFlow({
      fileLimit: () => uploadLimitOf(manifest.value),
      room: (target) => {
        const limits = limitsOf(manifest.value?.limits as Record<string, unknown> | undefined);
        const objects = limits.elements ?? MAX_ELEMENTS;
        const files = limits.files ?? Number.POSITIVE_INFINITY;
        return target === 'new' ? { objects, files } : { objects: objects - store.elements.length, files: files - store.fileCount };
      },
      upload: (file, signal, progress) => media.upload(file, 'IMPORT', { idempotencyKey: crypto.randomUUID(), signal, invalidates: [], onProgress: progress }),
      statusOf: async (id) => {
        const read = await engine.refresh<{ status: string }>({ path: mediaPath(id) });
        return read.status === 'ready' ? read.data.status : 'PENDING_SCAN';
      },
      convert: (id, valuesAs, signal) => whiteboards.convert(store.board.hub_id, { media_id: id, ...(valuesAs ? { values_as: valuesAs } : {}) }, signal),
      place: (files) => store.putFiles(files),
      put: (conversion, target, name) => store.putImport(conversion, target, name),
      failure: (error) => {
        const rendered = renderProblem(error as never, messages);
        const e = error as { detailCode?: string; kind?: string; status?: number };
        return { text: rendered.message, canRetry: RETRIED.has(e.detailCode ?? '') || (e.kind !== undefined && e.kind !== 'problem') || (e.status ?? 0) >= 500 };
      },
      words: {
        empty: t('app.whiteboards.upload_empty'),
        tooLarge: (most) => t('app.media.too_large', { limit_bytes: size(most) }),
        held: t('app.whiteboards.import_held'),
      },
      changed: () => { shown = { ...flow.state }; },
    });
  let shown = $state<FlowState>({ ...flow.state });

  let tile = $state<Tile>('file');
  const steps = $derived([
    { id: 'source', label: t('app.whiteboards.import_step_source') },
    { id: 'file', label: t('app.whiteboards.import_step_file') },
    { id: 'preview', label: t('app.whiteboards.import_step_preview') },
    { id: 'done', label: t('app.whiteboards.import_step_done') },
  ]);
  const current = $derived(shown.step === 'source' ? 'source' : shown.step === 'preview' ? 'preview' : 'file');
  const tiles = $derived(TILES.map((value) => ({
    value,
    label: t(`app.whiteboards.import_tile_${value}`),
    description: t(`app.whiteboards.import_tile_${value}_about`),
    icon: ({ file: 'file', whiteboard: 'frame', notes: 'sticky-note', table: 'table' } as const)[value],
  })));
  const hint = $derived(limit === undefined ? t('app.whiteboards.import_file_hint') : t('app.whiteboards.import_file_hint_limit', { limit: size(limit) }));

  const conversion = $derived(shown.conversion);
  const report = $derived(conversion ? reportOf(conversion) : undefined);
  const overflow = $derived(shown.step === 'preview' ? flow.overflow() : undefined);
  const overflowWords = $derived(
    overflow?.kind === 'objects' ? t(shown.target === 'new' ? 'app.whiteboards.import_too_many_new' : 'app.whiteboards.import_too_many', { found: count(overflow.found), room: count(overflow.room) })
      : overflow ? t('app.whiteboards.import_too_many_files', { found: count(overflow.found), room: count(overflow.room) }) : undefined,
  );
  const targets = $derived([
    { id: 'this', label: t('app.whiteboards.import_target_this') },
    { id: 'new', label: t('app.whiteboards.import_target_new') },
  ]);
  const valuesChoices = $derived((['TABLE', 'NOTE_PER_ROW', 'NOTE_PER_CELL'] as const).map((id) => ({ id, label: t(`app.whiteboards.import_values_${id.toLowerCase()}`) })));
  const putLabel = $derived(shown.target === 'new' ? t('app.whiteboards.import_make') : t('app.whiteboards.import_put_button', { count: count(conversion?.elements.length ?? 0) }));

  $effect(() => {
    if (shown.isClosed) untrack(() => { store.isImporting = false; });
  });

  /** The way back of each step: Cancel stops a reading, Back and *Choose another file* return to the file. */
  const secondary = $derived(
    shown.step === 'converting' ? { label: t('app.whiteboards.import_cancel'), onclick: () => flow.cancel() }
      : shown.step === 'preview' ? { label: t('app.whiteboards.import_back'), onclick: () => flow.back() }
      : shown.step === 'failed' ? { label: t('app.whiteboards.import_another'), onclick: () => flow.back() }
      : { label: t('app.links.cancel'), onclick: () => { store.isImporting = false; } },
  );
  const primary = $derived<DialogAction | undefined>(
    shown.step === 'source' ? { label: t('app.whiteboards.import_next'), onclick: (): void => flow.next(tile) }
      : shown.step === 'preview' ? {
          label: putLabel, onclick: (): void => void flow.put(), isBusy: shown.isPutting, busyLabel: t('app.whiteboards.import_putting'),
          ...(overflowWords ? { disabledReason: overflowWords } : (conversion?.elements.length ?? 0) === 0 ? { disabledReason: t('app.whiteboards.import_nothing') } : {}),
        }
      : shown.step === 'failed' && shown.failure?.canRetry ? { label: t('app.whiteboards.import_retry'), onclick: (): void => flow.retry() }
        : undefined,
  );
</script>

<Dialog size="l" bind:isOpen={store.isImporting} title={t('app.whiteboards.import_title')} dismissLabel={t('app.links.cancel')} onClose={() => flow.close()} {primary}>
  <div class="body" data-board-import={shown.step}>
    <StepBar label={t('app.whiteboards.import_steps')} {steps} {current} doneLabel={t('app.whiteboards.import_step_done_said')} />
    {#if shown.step === 'source' || shown.step === 'file'}
      {#if shown.step === 'file' && shown.tile !== 'file'}
        <Banner tone="info" title={t(`app.whiteboards.import_tile_${shown.tile}`)}>{t(`app.whiteboards.import_tile_${shown.tile}_way`)}</Banner>
      {/if}
      <UploadField variant="target" label={t('app.whiteboards.import_file')} {hint} chooseLabel={t('app.whiteboards.import_choose')} dropLabel={t('app.whiteboards.import_drop_here')} onChoose={(file) => flow.choose(file)} />
      {#if shown.step === 'source'}
        <ChoiceCards label={t('app.whiteboards.import_from')} options={tiles} layout="grid" size="sm" mark="dot" bind:value={() => tile, (value) => (tile = value as Tile)} />
      {/if}
    {:else if shown.step === 'converting'}
      <div class="file">
        <span class="name" dir="auto">{shown.file?.name}</span>
        <span class="quiet">{size(shown.file?.size ?? 0)}</span>
      </div>
      {#if shown.phase === 'upload'}
        <ProgressBar label={t('app.whiteboards.import_uploading')} value={shown.total > 0 ? Math.round((shown.sent / shown.total) * 100) : 0} valueLabel={t('app.whiteboards.import_sent', { sent: size(shown.sent), total: size(shown.total) })} />
      {:else}
        <ProgressBar label={t('app.whiteboards.import_reading')} />
      {/if}
    {:else if shown.step === 'preview' && conversion && report}
      <div class="preview">
        <div class="left">
          <ImportPreview elements={conversion.elements as Element[]} label={t('app.whiteboards.import_preview_said', { count: count(conversion.elements.length), name: shown.file?.name ?? '' })} />
          <p class="quiet">{t('app.whiteboards.import_recognised', { format: t(`app.whiteboards.import_format_${conversion.format.toLowerCase()}`) })}</p>
          {#if isValues(conversion.format)}
            <div class="ask"><span class="caption" aria-hidden="true">{t('app.whiteboards.import_values')}</span>
              <ViewSwitcher label={t('app.whiteboards.import_values')} views={valuesChoices} selected={shown.valuesAs} onselect={(id) => flow.valuesAs(id as ValuesAs)} /></div>
          {/if}
          <div class="ask"><span class="caption" aria-hidden="true">{t('app.whiteboards.import_target')}</span>
            <ViewSwitcher label={t('app.whiteboards.import_target')} views={targets} selected={shown.target} onselect={(id) => flow.target(id as 'this' | 'new')} /></div>
          {#if overflowWords}<FailureNote problem={`${overflowWords} ${t('app.whiteboards.import_nothing_cut')}`} />{/if}
          {#if shown.failure}<FailureNote problem={shown.failure.text} />{/if}
        </div>
        <ImportReport {report} />
      </div>
    {:else if shown.step === 'failed' && shown.failure}
      <p class="name" dir="auto">{t('app.whiteboards.import_failed', { name: shown.file?.name ?? '' })}</p>
      <FailureNote problem={shown.failure.text} />
    {/if}
  </div>
  {#snippet actions()}
    {#if shown.step === 'preview'}<span class="quiet grow">{t('app.whiteboards.import_nothing_yet')}</span>{/if}
    <Button tone="secondary" onclick={secondary.onclick}>{secondary.label}</Button>
  {/snippet}
</Dialog>

<style>
  .body { display: grid; gap: var(--sp-200); }
  .file { display: flex; gap: var(--sp-100); align-items: baseline; }
  .name { margin: 0; font-weight: var(--fw-semibold); overflow-wrap: anywhere; }
  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .grow { flex: 1; }
  .preview { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr); gap: var(--sp-300); align-items: start; }
  .left { display: grid; gap: var(--sp-150); }
  .ask { display: grid; gap: var(--sp-050); justify-items: start; }
  .caption { color: var(--text-secondary); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .preview { grid-template-columns: minmax(0, 1fr); }
  }
</style>
