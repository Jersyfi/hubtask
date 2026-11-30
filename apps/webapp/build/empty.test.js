// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// One empty pattern (user-experience.md §5.5): an empty answer is `EmptyState` - for a product,
// `ProductEmpty` - and never a bare paragraph or a table's empty row holding a `*.empty` or
// `*_none` sentence. Read from the source, because the shape is what drifts: a new screen copies
// the paragraph from its neighbour.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const VIEWS = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'views');

// A paragraph, or a table's `empty` snippet, whose content is a message code ending in `.empty`,
// `.none` or `_none` (a condition before the code included).
const BARE = /(?:<p\b[^>]*>|\{#snippet empty\(\)\})\s*\{[^}]*?\bt\('([a-z0-9_.]+(?:\.empty|\.none|_none))'/g;

// Lines inside a card, a band or a form that say a part of it is empty, where the screen around
// them is not: each is one sentence among others, not the answer of the screen's list.
const INLINE = new Set([
  'AdministrationOverviewView.svelte app.admin_overview.limits_none',
  'AdministrationOverviewView.svelte app.admin_overview.rules_none',
  'AdministrationOverviewView.svelte app.admin_overview.mail_none',
  'AdministrationOverviewView.svelte app.admin_overview.backup_none',
  'AdministrationOverviewView.svelte app.admin_overview.requests_none',
  'AdministrationOverviewView.svelte app.admin.check_none',
  'AdministrationOverviewView.svelte app.admin_overview.waiting_none',
  'TodayView.svelte app.today.mine_none',
  'TodayView.svelte app.today.step_none',
  'TodayView.svelte app.today.jumble_none',
  'TodayView.svelte app.today.needs_none',
  'InstanceSettingsView.svelte app.instance.settings_plan_none',
  'InstanceSettingsView.svelte app.instance.settings_history_none',
  'CmdbView.svelte app.cmdb_admin.aliases_none',
  'PortalRequestView.svelte app.portal.replies_none',
  'PlanView.svelte app.planning.tolerance_none',
  'PlanView.svelte app.planning.baselines_none',
]);

test('no view draws an empty answer outside EmptyState', () => {
  const found = [];
  for (const name of fs.readdirSync(VIEWS).filter((file) => file.endsWith('.svelte'))) {
    const source = fs.readFileSync(path.join(VIEWS, name), 'utf8');
    for (const match of source.matchAll(BARE)) {
      const key = `${name} ${match[1]}`;
      if (!INLINE.has(key)) found.push(key);
    }
  }
  assert.deepEqual(found, [], 'draw these through EmptyState (a product: ProductEmpty), or name the line in INLINE with why');
});

test('every inline exception still exists, so the list cannot hide a new one by an old name', () => {
  for (const key of INLINE) {
    const [name, code] = key.split(' ');
    const source = fs.readFileSync(path.join(VIEWS, name), 'utf8');
    assert.ok(source.includes(`t('${code}'`), `${key} is no longer drawn; take it off the list`);
  }
});

// The product screens (§2.2, §5.1): each draws its empty answer through ProductEmpty.
const PRODUCT_VIEWS = [
  'ProductHomeView.svelte',
  'GoalsView.svelte',
  'InsightView.svelte',
  'ActualsView.svelte',
  'WorkloadView.svelte',
  'SprintView.svelte',
  'ReleaseView.svelte',
  'PortalView.svelte',
  'PublicRoadmapView.svelte',
  'AgentsView.svelte',
  'HubDeskView.svelte',
];

test('every product screen draws its empty answer through ProductEmpty', () => {
  for (const name of PRODUCT_VIEWS) {
    const source = fs.readFileSync(path.join(VIEWS, name), 'utf8');
    assert.match(source, /<ProductEmpty\b/, `${name} draws no ProductEmpty`);
  }
});

// §5.5: a first use links the product's guide and, for a reader who may not create, says whom to
// ask - from the place's explanation (`place`) or in the screen's own words (`whoCan`). Every
// ProductEmpty that can be `unused` names its product and one of the two, unless it is listed here
// with why.
const SRC = path.resolve(VIEWS, '..');
const NO_ONE_TO_ASK = new Map([
  ['views/PortalView.svelte', 'a requester with no request of their own raises one on the same screen'],
  ['views/PortalRequestsView.svelte', 'a requester with no request of their own raises one at the portal\'s start'],
  ['views/PortalApprovalsView.svelte', 'nothing waiting for a yes is nobody\'s to ask about'],
  ['views/PortalKnowledgeView.svelte', 'a requester cannot share knowledge; the desk\'s team decides what is shared'],
  ['views/PortalDirectoryView.svelte', 'who may ask a department is the administration\'s, named in the empty answer itself'],
  ['views/PublicRoadmapView.svelte', 'an anonymous reader of a shared roadmap has nobody here to ask'],
]);

function svelteFiles(dir) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) return svelteFiles(full);
    return entry.name.endsWith('.svelte') ? [full] : [];
  });
}

test('every first use names its product\'s guide and whom to ask', () => {
  const missing = [];
  for (const file of svelteFiles(SRC)) {
    const name = path.relative(SRC, file).split(path.sep).join('/');
    if (name === 'lib/product/ProductEmpty.svelte') continue;
    const source = fs.readFileSync(file, 'utf8');
    for (const match of source.matchAll(/<ProductEmpty\b[\s\S]*?\/>/g)) {
      const element = match[0];
      if (!/kind=(?:"unused"|\{[^}]*'unused')/.test(element)) continue;
      if (!/\bproduct=/.test(element)) missing.push(`${name}: no product=`);
      if (!/\b(?:place|whoCan)=/.test(element) && !NO_ONE_TO_ASK.has(name)) missing.push(`${name}: no place= or whoCan=`);
    }
  }
  assert.deepEqual(missing, [], 'give each first use its product and whom to ask (place= or whoCan=)');
});
