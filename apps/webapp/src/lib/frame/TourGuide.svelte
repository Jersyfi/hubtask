<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The tour in the frame: the design system's pattern over the real interface and the words for
  // each step resolved here. The frame mounts this on every route because the tour walks routes.
  // It never starts by itself (concept §7.8, nothing before the first entry): Today's first steps
  // and *Help* start it; a tab loaded anew in its middle goes on where it was.

  import { Tour } from '@hubtask/design-system/components';

  import { actor } from '../data/account.svelte.ts';
  import { emergencyNotices } from '../data/emergencynotices.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';
  import { onboarding } from '../onboarding/onboarding.svelte.ts';
  import { tour } from '../tour.svelte.ts';

  interface Props {
    onnavigate: (path: string) => void;
  }

  const { onnavigate }: Props = $props();

  $effect(() => {
    tour.attach(onnavigate);
  });
  // A tab loaded anew in the middle of the tour goes on where it was, once the account is known -
  // after an emergency notice waiting, which is told first.
  let startedFor = $state<string | undefined>(undefined);
  $effect(() => {
    const account = actor.account;
    if (!account || startedFor === account.id || tour.isOpen || !onboarding.tourMayStart || emergencyNotices.isShown || emergencyNotices.waiting.length > 0) return;
    const resumesAt = tour.resumesAt();
    if (resumesAt === undefined || !tour.shouldStart()) return;
    startedFor = account.id;
    void tour.start(resumesAt);
  });

  const step = $derived(tour.step);
</script>

{#if step && !onboarding.starterIsOpen}
  <Tour
    target={tour.target}
    caption={t(`app.tour.${step.words ?? step.id}.caption`)}
    body={t(`app.tour.${step.words ?? step.id}.body`)}
    countLabel={t('app.tour.count', { number: String(tour.index + 1), of: String(tour.count) })}
    nextLabel={tour.isLast ? t('app.tour.make_one') : t('app.tour.next')}
    backLabel={t('app.tour.back')}
    skipLabel={t('app.tour.skip')}
    hasBack={tour.index > 0}
    placement={{ side: step.side, align: 'start' }}
    onNext={() => void tour.next()}
    onBack={() => void tour.back()}
    onSkip={() => void tour.skip()}
  />
{/if}
