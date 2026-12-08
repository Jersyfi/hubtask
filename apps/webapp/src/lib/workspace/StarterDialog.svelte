<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The workspace's first start (UC-WRK-30 check 5, user-experience.md §3.2): offered on Today's
  // first steps to whoever may shape a new workspace, what is run here - never opened by itself
  // (concept §7.8, nothing before the first entry). The
  // catalogue's families come as large cards - *Simple* first, the four purposes on presets -; a
  // family opens its templates as a gallery, and a template its questions, its sample entries
  // (on by default) and its plan in words before *Set up*.
  //
  // **One command, whole or nothing.** `POST /tenant/starter:apply` makes the hub - with a template,
  // its workspace and hub parts too, as one plan and apply on the server - and closes the question
  // in one transaction: a failure leaves nothing and the question open, and a retry under the same
  // key replays rather than making a second set. A skip - or dismissing the dialog - closes it
  // with `POST /tenant/starter:close` while the workspace still offers it (`starter_offered`).
  //
  // **Everything made is ordinary**: each hub and collection can be renamed, changed or removed,
  // and sample entries go in one press; the dialog says so.
  //
  // **A purpose is a bundle** (concept §7.9): its card lists what it adds before *Set up* - the hub
  // and its lists, its note, and the product *My clients* and *Our team* add, or that it adds none.
  // The note and the product follow the set, written once it is made; a failure there leaves the
  // set made and says so.

  import { untrack } from 'svelte';

  import { Button, Dialog, Input, Spinner, Stack, TemplateCard, TemplateGallery, VisuallyHidden } from '@hubtask/design-system/components';

  import FailureNote from '../frame/FailureNote.svelte';
  import type { ConfigTemplate, ConfigTemplateList, ResourceState, TransportError } from '@hubtask/sync-engine';

  import { announcer } from '../announce.svelte.ts';
  import { mayReadWorkspace } from '../data/capability.svelte.ts';
  import { config } from '../data/config.svelte.ts';
  import { answersOf, offersSamples } from '../data/configtemplates.ts';
  import { workspace } from '../data/workspace.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { onboarding } from '../onboarding/onboarding.svelte.ts';
  import { tour } from '../tour.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import TemplatePreview from '../settings/TemplatePreview.svelte';
  import { familyMark, markOf, switchedOn, type Family } from './hubGallery.ts';
  import TemplateTakeFields from './TemplateTakeFields.svelte';
  import { makeNewGroups } from './newGroups.ts';
  import { groups as workspaceGroups } from '../data/groups.svelte.ts';
  import { modules } from '../data/modules.svelte.ts';
  import { pages } from '../data/pages.svelte.ts';
  import { afterStarter, PURPOSES, purposeNote, purposeStarterBody, STARTER_SETS, starterFamilies, templateStarterBody, type Purpose } from './starterSet.ts';

  interface Props {
    /** Ran after the set was made, with where to open: the template's main product, else the hub. */
    onstarted?: (path: string) => void;
    /**
     * Set to open the dialog (Today's *Choose what you use Hubtask for*, user-experience.md §3.3);
     * the dialog sets it back when it closes.
     */
    isChoosing?: boolean;
  }

  let { onstarted, isChoosing = $bindable(false) }: Props = $props();

  // The offer is the workspace's; a reader who may not read it is offered none and does not ask.
  $effect(() => {
    if (mayReadWorkspace() !== true) return;
    return untrack(() => workspace.open());
  });

  let isOpen = $state(false);
  // Plain, not state: the dialog's onClose runs in an effect's teardown, where a state read answers
  // the value from before the change - a skip already sent would look unsent.
  let isClosing = false;
  let isBusy = $state(false);
  let failure = $state<string | undefined>(undefined);

  // Opened from Today. After a skip the question is closed already, so a dismiss sends nothing.
  let isReopened = false;
  $effect(() => {
    if (!isChoosing) return;
    untrack(() => {
      isReopened = workspace.workspace?.starter_offered !== true;
      isClosing = false;
      failure = undefined;
      isOpen = true;
    });
  });
  $effect(() => {
    if (!isOpen && isChoosing) untrack(() => (isChoosing = false));
  });
  $effect(() => {
    onboarding.starterOpen(isOpen);
  });

  // The catalogue, once the dialog is open; without it the starter is *Simple* alone.
  let list = $state<ResourceState<ConfigTemplateList>>();
  $effect(() => {
    if (!isOpen) return;
    return untrack(() => config.templates((next) => (list = next)));
  });
  const families = $derived(starterFamilies(list?.status === 'ready' ? list.data.data : []));

  let family = $state<Family | 'simple'>();
  let chosen = $state<ConfigTemplate>();
  let answers = $state<Record<string, string>>({});
  let withSamples = $state(true);
  let acknowledged = $state(false);
  let hubName = $state('');

  const familyTemplates = $derived(families.find((each) => each.family === family)?.templates ?? []);
  const samplesOffered = $derived(offersSamples(chosen, 'starter'));

  const nameOf = (template: ConfigTemplate) =>
    template.origin === 'HUBTASK' ? t(`app.structure.preset.${template.key.toUpperCase()}`) : template.name;
  const summaryOf = (template: ConfigTemplate) =>
    template.origin === 'HUBTASK' ? t(`app.templates.summary.${template.key.toUpperCase()}`) : undefined;
  const listOf = (names: readonly string[]) => new Intl.ListFormat(messages.locale, { type: 'conjunction' }).format(names);
  const productsOf = (template: ConfigTemplate): string[] =>
    switchedOn(template).map((module) => t(`app.products.${module.toLowerCase()}.name`));
  const familyAbout = (each: Family | 'simple') =>
    messages.has(`app.starter.family_about.${each}`) ? t(`app.starter.family_about.${each}`) : undefined;

  let isPlanning = $state(false);
  let isPlanShown = $state(false);
  let mustAcknowledge = $state(false);
  let takeFields = $state<ReturnType<typeof TemplateTakeFields>>();
  let newGroups = $state<Record<string, string>>({});

  function pickTemplate(template: ConfigTemplate) {
    chosen = template;
    answers = {};
    newGroups = {};
    withSamples = true;
    acknowledged = false;
    hubName = nameOf(template);
  }

  function back() {
    failure = undefined;
    if (chosen) {
      chosen = undefined;
    } else {
      family = undefined;
    }
  }

  async function skip() {
    if (isClosing) return;
    isClosing = true;
    isOpen = false;
    if (isReopened) return;
    try {
      await workspace.closeStarter();
    } catch {
      // The question stays offered: nothing was made.
      isClosing = false;
    }
  }

  // One key per answer, kept across retries: a repeat after a lost answer replays the set.
  const keys: Record<string, string> = {};

  async function run(answerKey: string, body: Parameters<typeof workspace.applyStarter>[0], template?: ConfigTemplate, after?: (hubId: string) => Promise<unknown>) {
    if (isBusy) return;
    isBusy = true;
    failure = undefined;
    keys[answerKey] ??= crypto.randomUUID();
    try {
      const hub = await workspace.applyStarter(body, keys[answerKey]);
      await after?.(hub.id);
      tour.starterMade(hub.id);
      isClosing = true;
      announcer.say(t('app.starter.done'));
      isOpen = false;
      onstarted?.(afterStarter(template, hub.id));
    } catch (error) {
      failure = renderProblem(error as TransportError, messages).message;
    } finally {
      isBusy = false;
    }
  }

  function startPurpose(purpose: Purpose) {
    // The person running the starter shapes the workspace: a product goes on there and in the hub.
    void run(`purpose:${purpose}`, purposeStarterBody(purpose, (code) => t(code)), undefined, async (hubId) => {
      await pages.create(hubId, purposeNote(purpose, (code) => t(code)));
      for (const product of STARTER_SETS[purpose].products) await modules.switch(product, 'ON', undefined, [hubId]);
    });
  }

  async function startTemplate() {
    if (!chosen || isBusy) return;
    // A press that left a field changed an answer: the plan read again for it is the one started.
    await takeFields?.settled();
    if (mustAcknowledge && !acknowledged) return;
    // A group a question named new is made now, with the press, so a skipped start made none.
    const makesGroups = Object.keys(newGroups).length > 0;
    try {
      await makeNewGroups(newGroups, (groupName) => workspaceGroups.create(groupName), (key, id) => {
        answers = { ...answers, [key]: id };
        const { [key]: _made, ...rest } = newGroups;
        newGroups = rest;
      });
    } catch (error) {
      failure = renderProblem(error as TransportError, messages).message;
      return;
    }
    // The plan asked again with the groups is the one started: refused, or asking an
    // acknowledgement the one shown did not, it is shown first.
    if (makesGroups) {
      await takeFields?.settled();
      if (failure || (mustAcknowledge && !acknowledged)) return;
    }
    const name = hubName.trim() || nameOf(chosen);
    // The key covers the answers: another answer is another set, a retry of the same one replays.
    const given = answersOf(chosen.questions, answers);
    void run(`template:${chosen.key}:${JSON.stringify(given)}:${withSamples}`,
      templateStarterBody(name, chosen.key, given, samplesOffered && withSamples, acknowledged), chosen);
  }

</script>

<!-- Dismissed without an answer is a skip: the question is not asked again. -->
<!-- ✕ skips; the start is the dialog's primary and *Back* leads the body, so a phone keeps both
     (page-system §5.1). -->
<Dialog size="l" bind:isOpen title={chosen ? nameOf(chosen) : t('app.starter.title')} dismissLabel={t('app.starter.skip')} onClose={() => void skip()}
  primary={chosen ? {
    label: t('app.starter.start'),
    isBusy,
    busyLabel: t('app.starter.starting'),
    disabledReason: isPlanning && !isPlanShown ? t('app.starter.plan_reading') : mustAcknowledge && !acknowledged ? t('app.changes.acknowledge_first') : undefined,
    onclick: () => void startTemplate(),
  } : undefined}>
  <div data-starter data-starter-step={chosen ? 'template' : family ? 'gallery' : 'families'}>
    <Stack gap="150">
      {#if family}<div><Button size="sm" tone="subtle" icon="chevron-left" onclick={back}>{t('app.starter.back')}</Button></div>{/if}
      {#if !family}
        <p class="hint">{t('app.starter.about')}</p>
        <TemplateGallery label={t('app.starter.families')}>
          {#each families as each (each.family)}
            {@const label = t(`app.workspace.hub_family.${each.family}`)}
            <TemplateCard name={label} mark={each.family === 'simple' ? 'sparkles' : familyMark(each.family)} summary={familyAbout(each.family)} data-starter-family={each.family}>
              {#snippet action()}
                <Button size="sm" tone="secondary" onclick={() => (family = each.family)}>
                  {t('app.starter.choose')}<VisuallyHidden>{` ${label}`}</VisuallyHidden>
                </Button>
              {/snippet}
            </TemplateCard>
          {/each}
        </TemplateGallery>
        {#if list?.status === 'loading'}<Spinner label={t('app.templates.reading')} />{/if}
      {:else if family === 'simple'}
        <p class="hint" data-starter-samples-note>{t('app.starter.simple_samples')}</p>
        <TemplateGallery label={t('app.workspace.hub_family.simple')}>
          {#each PURPOSES as purpose (purpose)}
            {@const label = t(`app.starter.purpose.${purpose}`)}
            {@const set = STARTER_SETS[purpose]}
            <TemplateCard name={label} summary={t(`app.starter.purpose_about.${purpose}`)} isCompact data-starter-purpose={purpose}>
              {#snippet details()}
                <ul class="parts" data-starter-parts>
                  <li>{t('app.starter.adds_lists', { hub: t(set.hub.name), count: set.collections.length, names: listOf(set.collections.map((each) => t(each.name))) })}</li>
                  <li>{t('app.starter.adds_note', { title: purposeNote(purpose, (code) => t(code)).title })}</li>
                  {#each set.products as product (product)}
                    <li>{t('app.starter.adds_product', { product: t(`app.nav.${product.toLowerCase()}`), why: t(`app.starter.product_why.${product}`) })}</li>
                  {:else}
                    <li>{t('app.starter.adds_no_product')}</li>
                  {/each}
                </ul>
              {/snippet}
              {#snippet action()}
                <Button size="sm" tone="primary" isBusy={isBusy} busyLabel={t('app.starter.starting')} onclick={() => startPurpose(purpose)}>
                  {t('app.starter.start')}<VisuallyHidden>{` ${label}`}</VisuallyHidden>
                </Button>
              {/snippet}
            </TemplateCard>
          {/each}
        </TemplateGallery>
      {:else if !chosen}
        <TemplateGallery label={t(`app.workspace.hub_family.${family}`)}>
          {#each familyTemplates as each (each.key)}
            {@const name = nameOf(each)}
            <TemplateCard {name} mark={markOf(each)} summary={summaryOf(each)} products={productsOf(each)} isCompact data-starter-template={each.key}>
              {#snippet details()}<TemplatePreview template={each} />{/snippet}
              {#snippet action()}
                <Button size="sm" tone="secondary" onclick={() => pickTemplate(each)}>
                  {t('app.starter.choose')}<VisuallyHidden>{` ${name}`}</VisuallyHidden>
                </Button>
              {/snippet}
            </TemplateCard>
          {/each}
        </TemplateGallery>
      {:else}
        {#if summaryOf(chosen)}<p class="hint">{summaryOf(chosen)}</p>{/if}
        <Input label={t('app.starter.hub_name')} value={hubName} data-starter-hub-name
          oninput={(event: Event) => (hubName = (event.currentTarget as HTMLInputElement).value)} />
        <TemplateTakeFields template={chosen} plansWorkspace {samplesOffered} bind:answers bind:newGroups bind:withSamples bind:acknowledged
          bind:isPlanning bind:isPlanShown bind:mustAcknowledge bind:failure bind:this={takeFields} />
      {/if}
      <p class="hint">{t('app.starter.changeable')}</p>
      {#if failure}<FailureNote problem={failure} />{/if}
    </Stack>
  </div>

</Dialog>

<style>
  .parts { margin: 0; padding: 0; list-style: none; color: var(--text-subtle); font-size: var(--fs-075); }
  .hint { margin: 0; color: var(--text-subtle); font-size: var(--fs-075); max-width: 64ch; }
</style>
