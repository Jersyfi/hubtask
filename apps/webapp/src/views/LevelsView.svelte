<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Administration → How we work → Levels* (scene #s3): the workspace's level editor, offered
  // where Own levels is in use, every control only with STRUCTURE at the workspace (P-05).

  import { DetailPage } from '@hubtask/design-system/components';

  import { adminTrail } from '../lib/administration/trail.ts';
  import { holdsHere } from '../lib/data/capability.svelte.ts';
  import { page } from '../lib/frame/page.svelte.ts';
  import { t } from '../lib/i18n/i18n.svelte.ts';
  import LevelEditor from '../lib/levels/LevelEditor.svelte';

  $effect(() => page.entitle(t('app.levels.title')));

  const head = $derived({
    title: t('app.levels.title'),
    breadcrumb: adminTrail({ id: 'how', label: t('app.admin.group_how_we_work') }, { id: 'levels', label: t('app.levels.title') }),
  });
</script>

<DetailPage {head}>
  <LevelEditor mayShape={holdsHere('STRUCTURE') === true} />
</DetailPage>
