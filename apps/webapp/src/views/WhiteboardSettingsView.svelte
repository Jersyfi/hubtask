<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The administration's whiteboard page (`specification-client.md` §12.3, scene admin): four rows
  // of what holds for whiteboards in the workspace. The switch is said here and changed in
  // *Modules* (P-06); the history's rule is written under retention; the workspace's templates are
  // listed with *Rename* and *Remove* (UC-CNV-12 check 4); the limits are the manifest's, never
  // numbers written here.
  import { untrack } from 'svelte';
  import { SettingRow, SettingsLayout, SettingsSection } from '@hubtask/design-system/components';
  import type { ModuleList, ResourceState, RetentionPolicy } from '@hubtask/sync-engine';

  import { manifest } from '../lib/data/capabilities.svelte.ts';
  import { modules } from '../lib/data/modules.svelte.ts';
  import { resource } from '../lib/data/resource.svelte.ts';
  import { page } from '../lib/frame/page.svelte.ts';
  import { formatFileSize } from '../lib/i18n/bytes.ts';
  import { messages, t } from '../lib/i18n/i18n.svelte.ts';
  import ValueSource from '../lib/workspace/ValueSource.svelte';
  import WorkspaceTemplates from '../lib/whiteboards/WorkspaceTemplates.svelte';
  import { ownTemplates } from '../lib/whiteboards/ownTemplates.svelte.ts';
  import { boardLimitsOf, historyDays } from '../lib/whiteboards/settings.ts';

  interface Props {
    onnavigate?: (path: string) => void;
  }

  const { onnavigate }: Props = $props();

  const title = $derived(t('app.whiteboards.settings_title'));
  // The templates' row counts what the workspace keeps beside its name (scene admin), once it is read.
  const own = ownTemplates();
  $effect(() => page.entitle(title));

  let reading = $state<ResourceState<ModuleList>>({ status: 'idle' });
  $effect(() => untrack(() => modules.at(undefined, (next) => (reading = next))));
  const module = $derived(reading.status === 'ready' ? reading.data.modules.find((each) => each.module === 'WHITEBOARD') : undefined);

  // The period is said once the rules are read: before, or where they cannot be read, a sentence
  // would claim a period that may not hold.
  const policies = resource<readonly RetentionPolicy[]>('/retention-policies');
  const days = $derived(policies.state.status === 'ready' ? historyDays(policies.state.data) : undefined);

  const limits = $derived(boardLimitsOf(manifest.value?.limits as Record<string, unknown> | undefined));
  const size = (bytes: number) => formatFileSize(bytes, messages.locale, (code, params) => messages.t(code, params));
  const number = (count: number) => new Intl.NumberFormat(messages.locale).format(count);
</script>

<SettingsLayout
  head={{
    title,
    subtitle: t('app.whiteboards.settings_intro'),
    breadcrumb: {
      trail: [
        { id: 'administration', label: t('app.admin.title'), href: '/administration' },
        { id: 'modules', label: t('app.modules.title'), href: '/administration/modules' },
        { id: 'whiteboards', label: title },
      ],
      label: t('app.admin.trail'),
      expandLabel: t('app.admin.expand_trail'),
    },
  }}
  nav={{ label: t('app.settings_page.sections', { name: title }), sections: [{ id: 'whiteboards', label: title, href: '/administration/whiteboards' }], current: 'whiteboards' }}
  view="detail"
  back={{ label: t('app.modules.title'), onback: () => onnavigate?.('/administration/modules') }}
>
  <SettingsSection {title}>
    <SettingRow label={t('app.whiteboards.settings_module')} help={t('app.whiteboards.settings_module_help')} fieldWidth="lg">
      {#snippet control()}
        <div class="value" data-whiteboard-setting="module">
          {#if module}
            <span class="state">
              <strong>{t('app.whiteboards.settings_module_on')}</strong>
              <ValueSource source={module.source} lock={module.locked_by} value={module.on ? t('app.signin_settings.on') : t('app.signin_settings.off')} />
            </span>
          {/if}
          <a href="/administration/modules">{t('app.whiteboards.settings_module_link')}</a>
        </div>
      {/snippet}
    </SettingRow>
    <SettingRow label={t('app.whiteboards.settings_history')} help={t('app.whiteboards.settings_history_help')} fieldWidth="lg">
      {#snippet control()}
        <div class="value" data-whiteboard-setting="history">
          {#if days}
            <strong>{t('app.whiteboards.settings_history_days', { count: days.days })}</strong>
            {#if days.isDefault}<span class="quiet">{t('app.whiteboards.settings_history_default')}</span>{/if}
          {/if}
          <a href="/administration/retention/rules">{t('app.whiteboards.settings_history_link')}</a>
        </div>
      {/snippet}
    </SettingRow>
    <SettingRow label={own.isReady ? t('app.whiteboards.settings_templates_count', { count: String(own.list.length) }) : t('app.whiteboards.templates')} help={t('app.whiteboards.settings_templates_help')} fieldWidth="lg">
      {#snippet control()}
        <div class="value" data-whiteboard-setting="templates"><WorkspaceTemplates /></div>
      {/snippet}
    </SettingRow>
    <SettingRow label={t('app.whiteboards.settings_limits')} help={t('app.whiteboards.settings_limits_help')} fieldWidth="lg">
      {#snippet control()}
        <ul class="limits" data-whiteboard-setting="limits">
          {#if limits.elements !== undefined && limits.files !== undefined}<li>{t('app.whiteboards.settings_limit_objects', { objects: number(limits.elements), files: number(limits.files) })}</li>{/if}
          {#if limits.sceneBytes !== undefined}<li>{t('app.whiteboards.settings_limit_scene', { size: size(limits.sceneBytes) })}</li>{/if}
          {#if limits.uploadBytes !== undefined}<li>{t('app.whiteboards.settings_limit_upload', { size: size(limits.uploadBytes) })}</li>{/if}
        </ul>
      {/snippet}
    </SettingRow>
  </SettingsSection>
  <p class="note">{t('app.whiteboards.settings_import_note')}</p>
</SettingsLayout>

<style>
  .state { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); }
  .value { display: grid; gap: var(--sp-050); justify-items: start; }
  .quiet, .note { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .limits { display: grid; gap: var(--sp-050); margin: 0; padding-inline-start: var(--sp-200); }
  .value > :global(ul) { justify-self: stretch; }
</style>
