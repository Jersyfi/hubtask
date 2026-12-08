<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Insight* (UC-WRK-50 check 15, UC-GOL-04 check 8): the dashboards, the workspace's at `/insight`
  // and a hub's as its tool *Insight*. They left Goals' tabs, so a place without Goals reports; a
  // goals widget alone needs Goals, and says so on the dashboard itself.
  //
  // **The server computes every number**: the list is what it answers for this reader (P-05), and a
  // refusal is said where it happened, in its words.
  import { untrack } from 'svelte';

  import FailureNote from '../lib/frame/FailureNote.svelte';
  import { Button, Dialog, Icon, Input, PageHeader, Select, Skeleton, Stack, WorkPage } from '@hubtask/design-system/components';
  import ProductEmpty from '../lib/product/ProductEmpty.svelte';
  import type { DashboardList } from '@hubtask/sync-engine';

  import { containers } from '../lib/data/containers.svelte.ts';
  import { engine } from '../lib/data/engine.ts';
  import { dashboardsPath, goals, hubOf } from '../lib/data/goals.svelte.ts';
  import { toast } from '../lib/frame/toasts.svelte.ts';
  import { page as frame } from '../lib/frame/page.svelte.ts';
  import { viewport } from '../lib/frame/viewport.svelte.ts';
  import { messages, t } from '../lib/i18n/i18n.svelte.ts';
  import { renderProblem } from '../lib/problem.ts';
  import SharingPicker, { type Sharing } from '../lib/goals/SharingPicker.svelte';
  import ToolHead from '../lib/workspace/ToolHead.svelte';

  interface Props {
    /** Only this hub's dashboards: the hub's tool *Insight*. */
    hub?: string;
    onnavigate: (path: string) => void;
  }

  const { hub, onnavigate }: Props = $props();

  const hubName = $derived(hub ? containers.find(hub)?.name : undefined);
  const name = $derived(t('app.nav.insight'));
  $effect(() => frame.entitle(hubName ? t('app.dashboards.title_of', { place: hubName }) : name));

  let dashboardList = $state<DashboardList['data'] | undefined>(undefined);
  let refusal = $state<string | undefined>(undefined);
  $effect(() => {
    const at = dashboardsPath(hub);
    dashboardList = undefined;
    refusal = undefined;
    return untrack(() => engine.subscribe<DashboardList>({ path: at }, (next) => {
      if (next.status === 'ready') { dashboardList = next.data?.data; refusal = undefined; }
      if (next.status === 'failed') refusal = renderProblem(next.error, messages).message;
    }));
  });

  // The figures every product's head starts with (WB-5): how many, and how many are shared.
  const figureParts = $derived(dashboardList
    ? [t('app.goals.figure_dashboards', { count: dashboardList.length }), t('app.goals.figure_dashboards_shared', { count: dashboardList.filter((each) => each.sharing !== 'PRIVATE').length })]
    : []);
  const figureText = $derived(figureParts.join(' · '));

  const placeName = (place: { hub_id?: string | null }) => {
    const at = hubOf(place);
    return at ? (containers.find(at)?.name ?? t('app.goals.hub_unread')) : t('app.goals.workspace');
  };

  let failure = $state<string | undefined>(undefined);
  let isBuilding = $state(false);
  const draft = $state({ name: '', place: '', sharing: 'PRIVATE' as Sharing, groupIds: [] as string[] });
  function openBuilding() {
    draft.name = '';
    draft.place = hub ?? '';
    draft.sharing = 'PRIVATE';
    draft.groupIds = [];
    isBuilding = true;
  }
  async function createDashboard() {
    failure = undefined;
    try {
      const made = await goals.createDashboard({
        name: draft.name.trim(),
        sharing: draft.sharing,
        ...(draft.sharing === 'GROUPS' ? { group_ids: draft.groupIds } : {}),
        ...(draft.place ? { hub_id: draft.place } : {}),
      });
      toast.show({ text: t('app.dashboards.created'), tone: 'success' });
      isBuilding = false;
      onnavigate(`/dashboards/${made.id}`);
    } catch (error) {
      failure = renderProblem(error as never, messages).message;
    }
  }
  const primary = $derived({ label: t('app.dashboards.new'), icon: 'plus' as const, onclick: openBuilding });
</script>

{#snippet insightFigure()}{#if figureText}<span class="figure" data-insight-figure>{figureText}</span>{/if}{/snippet}
<WorkPage>
  {#snippet top()}
    {#if hub}
      <ToolHead hubId={hub} tool="insight" {onnavigate} {primary} figure={insightFigure} />
    {:else}
      <PageHeader
        title={name}
        subtitle={figureText || t('app.modules.hint_insight')}
        isTitleInBar={viewport.isCompact}
        {primary}
        breadcrumb={{
          trail: [
            { id: 'products', label: t('app.nav.products') },
            { id: 'product', label: name },
          ],
          label: t('app.product_home.trail'),
          expandLabel: t('app.admin.expand_trail'),
        }}
      />
    {/if}
  {/snippet}

  {#if refusal}
    <FailureNote problem={refusal} />
  {:else if !dashboardList}
    <div aria-busy="true"><Skeleton lines={4} /></div>
  {:else if dashboardList.length === 0}
    <ProductEmpty product="INSIGHT" place={hub ? { type: 'HUB', id: hub } : { type: 'TENANT' }} kind="unused" icon="gauge" title={t('app.dashboards.empty')}
      description={t('app.dashboards.empty_body')} create={primary} isInHead />
  {:else}
    <ul class="cards" aria-label={t('app.goals.tab_dashboards')}>
      {#each dashboardList as each (each.id)}
        <li>
          <a class="card" href={`/dashboards/${each.id}`}>
            <span class="card-mark" aria-hidden="true"><Icon name="gauge" size="md" /></span>
            <span class="card-name">{each.name}</span>
            <span class="meta">
              <span>{placeName(each)}</span>
              <span>{t(`app.dashboards.sharing_${each.sharing}`)}</span>
              <span>{t('app.dashboards.widget_count', { count: each.widgets.length })}</span>
            </span>
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</WorkPage>

{#if isBuilding}
  <Dialog size="m" bind:isOpen={isBuilding} title={t('app.dashboards.new')} dismissLabel={t('app.links.cancel')}
    primary={{ label: t('app.dashboards.create'), disabledReason: draft.name.trim() === '' ? t('app.dashboards.name_needed') : draft.sharing === 'GROUPS' && draft.groupIds.length === 0 ? t('app.dashboards.groups_needed') : undefined, onclick: () => void createDashboard() }}>
    <Stack gap="150">
      {#if failure}<p class="failure" role="alert">{failure}</p>{/if}
      <Input label={t('app.dashboards.col_name')} bind:value={draft.name} maxlength={200} />
      <Select label={t('app.goals.col_place')} bind:value={draft.place}
        options={[{ value: '', label: t('app.goals.workspace') }, ...containers.hubs.map((each) => ({ value: each.id, label: each.name }))]} />
      <SharingPicker bind:sharing={draft.sharing} bind:groupIds={draft.groupIds} />
    </Stack>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (isBuilding = false)}>{t('app.links.cancel')}</Button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .figure { color: var(--text-secondary); font-variant-numeric: tabular-nums; }
  .failure { margin: 0; color: var(--text-danger); font-size: var(--fs-075); }
  .cards {
    display: grid; gap: var(--sp-100); margin: 0; padding: 0; list-style: none;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--layout-board-column)), 1fr));
  }
  .card {
    display: flex; flex-direction: column; gap: var(--sp-100); block-size: 100%; padding: var(--sp-200);
    border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-lg); background: var(--bg-surface);
    color: var(--text-primary); text-decoration: none;
  }
  .card:hover { border-color: var(--border-strong); }
  .card:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--bw-ring); }
  .card-mark { color: var(--accent-primary); }
  .card-name { font-weight: var(--fw-semibold); overflow-wrap: anywhere; }
  .meta { display: flex; flex-wrap: wrap; gap: var(--sp-050) var(--sp-150); margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
</style>
