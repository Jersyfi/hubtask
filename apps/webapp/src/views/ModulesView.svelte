<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Products* under *How we work* (UC-INS-21): the workspace's product cards - a settings page of
  // one section (page-system §9.1). The plans' tolerance (UC-PLN-04 check 7) is in Planning's options.

  import { SettingsLayout, SettingsSection } from '@hubtask/design-system/components';

  import ModuleSwitches from '../lib/workspace/ModuleSwitches.svelte';
  import { t } from '../lib/i18n/i18n.svelte.ts';
  import { page } from '../lib/frame/page.svelte.ts';
  import ViewSectionsAsFile from '../lib/settings/ViewSectionsAsFile.svelte';
  import { pagePart } from '../lib/settings/asFile.ts';
  import { viewAsFileAction } from '../lib/settings/viewasfile.svelte.ts';

  interface Props {
    onnavigate?: (path: string) => void;
  }

  const { onnavigate }: Props = $props();

  const title = $derived(t('app.products.title'));
  // Its file is the document's modules section, which plans back through `/config:plan` (A10).
  let isFileOpen = $state(false);
  const fileAction = $derived(viewAsFileAction(() => (isFileOpen = true)));

  $effect(() => page.entitle(title));
</script>

<SettingsLayout
  head={{
    title,
    breadcrumb: {
      trail: [
        { id: 'administration', label: t('app.admin.title'), href: '/administration' },
        { id: 'modules', label: title },
      ],
      label: t('app.admin.trail'),
      expandLabel: t('app.admin.expand_trail'),
    },
    secondary: fileAction ? [fileAction] : [],
  }}
  nav={{ label: t('app.settings_page.sections', { name: title }), sections: [{ id: 'modules', label: title, href: '/administration/modules' }], current: 'modules' }}
  view="detail"
  back={{ label: t('app.admin.title'), onback: () => onnavigate?.('/administration') }}
>
  <!-- Switches that act at once, so no save bar (PS-10). The page's title names its one section. -->
  <SettingsSection {title} isTitleHidden content="cards" description={t('app.products.intro')}>
    <ModuleSwitches {onnavigate} />
  </SettingsSection>
  <ViewSectionsAsFile {...pagePart('/administration/modules')} bind:isOpen={isFileOpen} isTriggerHidden />
</SettingsLayout>
