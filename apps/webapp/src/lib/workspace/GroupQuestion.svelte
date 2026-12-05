<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A template's `GROUP` question (user-experience.md §3.2): one of the workspace's groups, or -
  // for a reader who may manage members - a new one named in place. The new one is made by the
  // form with its submit (`newGroups.ts`), so a cancelled form leaves no group behind.

  import { CreatableSelect, Select, type CreatableChoice } from '@hubtask/design-system/components';

  import { holdsHere } from '../data/capability.svelte.ts';
  import { groups as workspaceGroups } from '../data/groups.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';

  interface Props {
    label: string;
    hint?: string;
    /** The chosen group's id; empty while none or a new one is chosen. */
    value: string;
    /** The name of the new group the question holds. */
    created?: string;
    onchange: (choice: CreatableChoice) => void;
    [data: `data-${string}`]: string | boolean | undefined;
  }

  const { label, hint, value, created, onchange, ...data }: Props = $props();

  /** The longest group name the server takes (`api/openapi.yaml`, a group's `name`). */
  const NAME_MAX = 200;

  const options = $derived([
    { value: '', label: t('app.templates.question_open') },
    ...workspaceGroups.all.map((group) => ({ value: group.id, label: group.name })),
  ]);
  const mayCreate = $derived(holdsHere('MANAGE_MEMBERS') === true);
</script>

{#if mayCreate}
  <CreatableSelect {label} {hint} {options} {value} {created} {...data}
    createLabel={(name) => t('app.templates.group_create', { name })}
    newLabel={t('app.templates.group_new')}
    refusalOf={(name) => (name.length > NAME_MAX ? t('app.templates.group_name_long', { max: NAME_MAX }) : undefined)}
    {onchange} />
{:else}
  <Select {label} {hint} {options} {value} {...data}
    onchange={(event) => onchange({ value: event.currentTarget.value })} />
{/if}
