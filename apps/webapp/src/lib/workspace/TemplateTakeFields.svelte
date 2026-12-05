<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // What taking a template asks before the one press that makes its hub (user-experience.md §3.2,
  // §5.2): its questions with their defaults, a `GROUP` question's group named in place, its sample
  // entries (on by default), and what it sets up in words - the workspace part's plan where the
  // workspace has not taken it, since the hub part can only be planned once the hub exists. The
  // starter and *Create hub* ask the same, so they share this.

  import { tick, untrack, type Snippet } from 'svelte';

  import { Checkbox, Input, Select, Spinner, type CreatableChoice } from '@hubtask/design-system/components';
  import type { ConfigTemplate, ConfigTemplatePlan, TransportError } from '@hubtask/sync-engine';

  import { config, needsAcknowledge } from '../data/config.svelte.ts';
  import { answersOf, asksMoreAcknowledgement, changeWords } from '../data/configtemplates.ts';
  import { groups as workspaceGroups } from '../data/groups.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import TemplateCreates from '../settings/TemplateCreates.svelte';
  import GroupQuestion from './GroupQuestion.svelte';
  import { createsOf } from './hubGallery.ts';

  interface Props {
    template: ConfigTemplate;
    /** Whether the workspace part is planned and shown: false where the workspace took it already. */
    plansWorkspace: boolean;
    samplesOffered: boolean;
    answers: Record<string, string>;
    withSamples: boolean;
    acknowledged: boolean;
    /** Out: the plan is being read, so the press waits. */
    isPlanning?: boolean;
    /**
     * Out: a plan of this template is shown. Read again for a changed answer - which a field left
     * by the press itself changes - the press is not refused; it waits for the read (`settled`).
     */
    isPlanShown?: boolean;
    /** Out: the plan hides data or changes permissions, so the press waits for `acknowledged`. */
    mustAcknowledge?: boolean;
    /** Out: a refusal of the plan, in words. */
    failure?: string;
    /**
     * Out: the groups a `GROUP` question named new, by question. The caller makes them with its
     * submit (`makeNewGroups`), so a cancelled form leaves none behind.
     */
    newGroups?: Record<string, string>;
    /**
     * What it sets up in the caller's own words, in place of the parts by name: *Create hub*'s
     * summary says each part by its kind and number, first, and then the samples and the questions.
     */
    creates?: Snippet;
  }

  let {
    template, plansWorkspace, samplesOffered,
    answers = $bindable(), withSamples = $bindable(), acknowledged = $bindable(),
    isPlanning = $bindable(false), isPlanShown = $bindable(false), mustAcknowledge = $bindable(false), failure = $bindable(), newGroups = $bindable({}), creates,
  }: Props = $props();

  let plan = $state<ConfigTemplatePlan>();
  /** The template whose plan `plan` is. */
  let plannedKey = $state<string>();

  // Planned anew for each template and each answer, by value: the catalogue read again hands a new
  // object for the same template, which is no reason to plan again. An answer that lands after a
  // newer one is dropped. A plan that asks an acknowledgement the one before did not unticks it:
  // the person acknowledged the plan they saw.
  const templateKey = $derived(template.key);
  const givenText = $derived(JSON.stringify(answersOf(template.questions, answers)));
  let asked = 0;
  let reading: Promise<unknown> = Promise.resolve();
  $effect(() => {
    const key = templateKey;
    const given = JSON.parse(givenText) as Record<string, string>;
    if (!plansWorkspace) {
      untrack(() => { plan = undefined; isPlanning = false; });
      return;
    }
    const mine = ++asked;
    untrack(() => {
      isPlanning = true;
      failure = undefined;
    });
    reading = config.planTemplate(key, undefined, undefined, given, false).then(
      (next) => {
        if (mine !== asked) return;
        if (asksMoreAcknowledgement(plan?.flags, next.flags)) acknowledged = false;
        plan = next;
        plannedKey = key;
      },
      (error: unknown) => {
        if (mine !== asked) return;
        plan = undefined;
        failure = renderProblem(error as TransportError, messages).message;
      },
    ).finally(() => { if (mine === asked) isPlanning = false; });
  });
  $effect(() => {
    mustAcknowledge = plan?.flags ? needsAcknowledge(plan.flags) : false;
  });
  $effect(() => {
    isPlanShown = plan !== undefined && plannedKey === templateKey;
  });

  /** Resolves once the plan of the answers given so far is read, its outs - failure, acknowledgement - set. */
  export async function settled(): Promise<void> {
    await tick();
    let last: Promise<unknown>;
    do {
      last = reading;
      await last;
    } while (last !== reading);
    await tick();
  }

  const sampleCount = $derived(createsOf(template).find((each) => each.part === 'samples')?.names.length ?? 0);
  const asksGroup = $derived(template.questions?.some((question) => question.kind === 'GROUP') ?? false);
  $effect(() => {
    if (!asksGroup) return;
    return untrack(() => workspaceGroups.open());
  });

  function answer(key: string, value: string) {
    answers = { ...answers, [key]: value };
  }

  /** A group question's answer: an existing group, or a new name the caller makes on submit. */
  function chooseGroup(key: string, choice: CreatableChoice) {
    const { [key]: _was, ...rest } = newGroups;
    newGroups = choice.created === undefined ? rest : { ...rest, [key]: choice.created };
    answer(key, choice.value);
  }

  function changeText(change: ConfigTemplatePlan['changes'][number]): string {
    const words = changeWords(change);
    return t(words.code, { section: t(words.section), key: words.module ? t(words.module) : words.key });
  }
</script>

{#snippet questionsPart()}
{#if template.questions && template.questions.length > 0}
  <div class="questions" data-template-questions>
    <p class="hint">{t('app.templates.questions_about')}</p>
    {#each template.questions as question (question.key)}
      {@const label = t(`app.templates.question.${question.key}`)}
      {#if question.kind === 'TEXT'}
        <Input {label} value={answers[question.key] ?? question.default ?? ''} data-question={question.key}
          onchange={(event: Event) => answer(question.key, (event.currentTarget as HTMLInputElement).value)} />
      {:else if question.kind === 'GROUP'}
        <GroupQuestion {label} value={answers[question.key] ?? question.default ?? ''} created={newGroups[question.key]} data-question={question.key}
          hint={question.required ? undefined : t('app.templates.question_optional')}
          onchange={(choice) => chooseGroup(question.key, choice)} />
      {:else}
        <Select {label} value={answers[question.key] ?? question.default ?? ''} data-question={question.key}
          hint={question.required ? undefined : t('app.templates.question_optional')}
          options={[
            { value: '', label: t('app.templates.question_open') },
            ...question.options.map((option) => ({ value: option, label: option })),
          ]}
          onchange={(event: Event) => answer(question.key, (event.currentTarget as HTMLSelectElement).value)} />
      {/if}
    {/each}
  </div>
{/if}
{/snippet}
{#snippet samplesPart()}
{#if samplesOffered}
  <!-- In a summary the tick says how many sample entries come, as the summary counts every part. -->
  <Checkbox label={creates ? t('app.templates.samples_count', { count: sampleCount }) : t('app.templates.samples')}
    hint={creates ? undefined : t('app.templates.samples_hint')} checked={withSamples} data-template-samples
    onchange={(event: Event) => (withSamples = (event.currentTarget as HTMLInputElement).checked)} />
{/if}
{/snippet}
{#snippet planPart()}
<section class="plan" aria-label={t('app.starter.plan')} data-starter-plan data-summary={creates ? '' : undefined}>
  <h3>{t('app.starter.plan')}</h3>
  {#if creates}{@render creates()}{:else}<TemplateCreates {template} />{/if}
  {#if isPlanning}
    <Spinner label={t('app.starter.plan_reading')} />
  {:else if plan && (plan.refusals ?? []).length === 0}
    <ul class="changes" data-plan-changes>
      {#each plan.changes ?? [] as change (change.path)}<li>{changeText(change)}</li>{/each}
    </ul>
    {#if mustAcknowledge}
      <Checkbox label={t('app.changes.acknowledge')} checked={acknowledged} data-acknowledge
        onchange={(event: Event) => (acknowledged = (event.currentTarget as HTMLInputElement).checked)} />
    {/if}
  {/if}
</section>
{/snippet}

{#if creates}
  {@render planPart()}
  {@render samplesPart()}
  {@render questionsPart()}
{:else}
  {@render questionsPart()}
  {@render samplesPart()}
  {@render planPart()}
{/if}

<style>
  .hint { margin: 0; color: var(--text-subtle); font-size: var(--fs-075); max-width: 64ch; }
  .questions { display: grid; gap: var(--sp-100); }
  .plan { display: grid; gap: var(--sp-100); }
  .plan h3 { margin: 0; font-size: var(--fs-100); font-weight: var(--fw-semibold); }
  /* In a summary the heading is a small title over the list, as its other parts are. */
  .plan[data-summary] h3 { font-size: var(--fs-075); color: var(--text-secondary); }
  .changes { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-050); color: var(--text-secondary); font-size: var(--fs-075); }
</style>
