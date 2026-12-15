// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The application's real table, as opposed to `router.test.ts`'s invented ones.
//
// What is worth asserting about the real one is not that it matches — that is the router's job —
// but that ADR-0032's areas and the addresses agree. The mobile shell's one restriction is by
// area, so a screen that lives under `/administration` and forgot the tag would ship in the shell,
// and a screen tagged `administration` that lives somewhere else would vanish from it. Neither
// failure is visible in a browser, which is why it is a test.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { ADMINISTRATION_PREFIX, INSTANCE_PREFIX, ROUTES, movedTo, movedWith, paneFor } from './routes.ts';
import { normalisePath, resolve } from './router.ts';

test('the administration area is exactly the routes under its prefix', () => {
  const tagged = ROUTES.filter((route) => route.area === 'administration').map((r) => r.pattern);
  const underPrefix = ROUTES.filter(
    (route) => route.pattern === ADMINISTRATION_PREFIX || route.pattern.startsWith(`${ADMINISTRATION_PREFIX}/`),
  ).map((r) => r.pattern);

  assert.deepEqual(
    [...tagged].sort(),
    [...underPrefix].sort(),
    'a route under /administration is missing the tag, or a tagged route lives elsewhere',
  );
  assert.ok(tagged.length >= 1, 'the area is empty, which means the reading is broken');
});

test('the administration area is exactly these screens, by name', () => {
  // The first test says the tag and the prefix agree; this one says what the set *is*. A screen
  // added under `/administration` joins this list on purpose.
  const built = ROUTES.filter((route) => route.area === 'administration')
    .map((route) => route.name)
    .sort();
  assert.deepEqual(built, [
    'administration',
    'agents',
    'ai',
    'ai-section',
    'app',
    'apps',
    'audit',
    'backup',
    'backup-section',
    'backup-target',
    'browse-administration',
    'change',
    'changes',
    'cmdb',
    'entry-type',
    'entry-types',
    'group',
    'groups',
    'identity-provider',
    'legal',
    'levels',
    'link-types',
    'machines',
    'mail',
    'mail-oauth',
    'mail-section',
    'mailbox',
    'modules',
    'people',
    'permissions',
    'person',
    'presets',
    'privacy',
    'privacy-case',
    'private-hubs',
    'quotas',
    'restore',
    'retention',
    'retention-section',
    'role',
    'rule',
    'rule-new',
    'rules',
    'runs',
    'service-account',
    'service-accounts',
    'service-desk',
    'sign-in-provider',
    'sign-in-section',
    'sign-in-settings',
    'templates',
    'time-settings',
    'voice',
    'voice-section',
    'webhook',
    'webhooks',
    'whiteboard-settings',
    'workflow',
    'workflows',
    'workspace-address',
    'workspace-section',
    'workspace-settings',
  ]);
});

test('the instance area is exactly the routes under its prefix', () => {
  // One assertion, the same one the administration has: the level above
  // the workspaces is excluded from the shells by its area (ADR-0070 §5), so a screen that lives
  // under `/instance` and forgot the tag would ship the control plane in the mobile shell.
  const tagged = ROUTES.filter((route) => route.area === 'instance').map((r) => r.pattern);
  const underPrefix = ROUTES.filter(
    (route) => route.pattern === INSTANCE_PREFIX || route.pattern.startsWith(`${INSTANCE_PREFIX}/`),
  ).map((r) => r.pattern);

  assert.deepEqual(
    [...tagged].sort(),
    [...underPrefix].sort(),
    'a route under /instance is missing the tag, or a tagged route lives elsewhere',
  );
  assert.ok(tagged.length >= 1, 'the area is empty, which means the reading is broken');
});

test('the instance area is exactly the screens ADR-0070 §5 names', () => {
  // The number is not the rule; the rule is what §5 forbids. What an operator needs to run an
  // installation is counts, states and limits, and a screen showing anything *inside* a workspace
  // does not belong to this area however convenient it would be. The list is written out so that
  // adding one is a decision somebody made against that sentence rather than a file that appeared.
  //
  // Thirteen, among them the plans' two (multi-tenancy.md §4.2) and the five the control plane would otherwise have only at a terminal — the
  // providers and the AI models it offers every workspace (ADR-0072 §1), its own backup targets
  // (multi-tenancy.md §5), the subscriptions of a purchase platform (§4.3), and the keyring's census
  // — here by the parity rule (ADR-0070 §5). None reads into a workspace: four are the
  // installation's own rows, the other a count per key that names no workspace at all. *Usage* is
  // counts per workspace and day, the metering read `hubctl admin usage` already has. *Templates*
  // and *Configuration file* are the installation's own level too: its presets and its settings
  // as the document, neither reading into a workspace. A workspace's record page and the page that
  // creates one show the same `tenant` row the list shows (page-system §9.4).
  const built = ROUTES.filter((route) => route.area === 'instance').map((route) => route.name).sort();
  assert.deepEqual(built, [
    'browse-instance',
    'instance',
    'instance-ai',
    'instance-dead-letters',
    'instance-encryption',
    'instance-file',
    'instance-journal',
    'instance-operators',
    'instance-plan',
    'instance-plans',
    'instance-platform',
    'instance-providers',
    'instance-settings',
    'instance-settings-section',
    'instance-targets',
    'instance-templates',
    'instance-usage',
    'instance-workspace',
    'instance-workspace-new',
    'instance-workspaces',
  ]);
});

test('every route resolves to one of the four areas, and the profile ones are named', () => {
  // The areas are the whole of what the mobile shell switches on. A route that resolved to none
  // would be one the shell had to classify by reading it; a profile route that was not tagged would
  // ship as end-user and be excluded from nothing, which is not what "own security is not
  // administration" means.
  //
  // Four: ADR-0070 §5 puts the level above the workspaces in this same app, and the
  // shells exclude it as they exclude administration.
  for (const route of ROUTES) {
    const area = resolve(ROUTES, route.pattern.replaceAll(/:\w+/g, 'x')).area;
    assert.ok(
      ['end-user', 'profile', 'administration', 'instance'].includes(area),
      `${route.name} is in ${area}`,
    );
  }
  // Your settings is a section since ADR-0065 decision 3, so the area is its screens rather
  // than the two it began with. Every one of them is about the reader themselves, which is what
  // `profile` means and why the mobile shell ships them all.
  const profile = ROUTES.filter((route) => route.area === 'profile').map((route) => route.name).sort();
  assert.deepEqual(profile, [
    'appearance',
    'browse-profile',
    'calendars',
    'devices',
    'filestores',
    'grants',
    'notifications',
    'own-agent',
    'own-agents',
    'own-rule',
    'own-rule-new',
    'own-rules',
    'profile',
    'profile-section',
    'second-factor-new',
    'security',
    'security-section',
    'sessions',
    'token',
    'token-new',
    'tokens',
  ]);
});

test('every route has a unique name and a unique pattern', () => {
  // Two routes with one name is a `route.name` switch that renders the wrong screen; two with one
  // pattern is a table where the second is unreachable, because the first match wins.
  const names = ROUTES.map((route) => route.name);
  const patterns = ROUTES.map((route) => route.pattern);
  assert.equal(new Set(names).size, names.length, 'two routes share a name');
  assert.equal(new Set(patterns).size, patterns.length, 'two routes share a pattern');
});

test('every pattern is already normalised', () => {
  // `resolve` normalises the path it is given, not the patterns: a pattern with a trailing slash
  // would have one segment more than the path it is meant to match and would never fire.
  for (const route of ROUTES) {
    assert.equal(route.pattern, normalisePath(route.pattern), `${route.pattern} is not normalised`);
  }
});

test('the addresses this application publishes resolve to their screens', () => {
  // The three that are somebody else's: the invitation mail links to /redeem, the identity
  // provider redirects to /auth/callback, and the frame links to /administration. A rename here is
  // a link somewhere else that stops working, which is what makes them worth naming in a test.
  assert.equal(resolve(ROUTES, '/redeem').name, 'redeem');
  assert.equal(resolve(ROUTES, '/auth/callback').name, 'oidc-callback');
  assert.equal(resolve(ROUTES, '/app/passkey').name, 'app-passkey');
  assert.equal(resolve(ROUTES, '/auth/callback?code=a&state=b').name, 'oidc-callback');
  assert.equal(resolve(ROUTES, '/administration').name, 'administration');
  assert.equal(resolve(ROUTES, '/administration/workspace').name, 'workspace-settings');
  assert.equal(resolve(ROUTES, '/administration/workspace/new-hubs').name, 'workspace-section');
  assert.equal(resolve(ROUTES, '/administration/quotas').name, 'quotas');
  assert.equal(resolve(ROUTES, '/administration/backup').name, 'backup');
  assert.equal(resolve(ROUTES, '/administration/audit').name, 'audit');
  assert.equal(resolve(ROUTES, '/administration/privacy').name, 'privacy');
  assert.equal(resolve(ROUTES, '/administration/webhooks').name, 'webhooks');
  assert.equal(resolve(ROUTES, '/administration/retention').name, 'retention');
  assert.equal(resolve(ROUTES, '/administration/restore').name, 'restore');
  assert.equal(resolve(ROUTES, '/administration/identity-provider').name, 'identity-provider');
  assert.equal(resolve(ROUTES, '/administration/legal').name, 'legal');
});

// ADR-0111: *Create hub* has its own address, and `new` is never taken for a hub's id.
test('the create-hub page resolves before a hub, its template in the query', () => {
  assert.equal(resolve(ROUTES, '/hubs/new').name, 'hub-new');
  assert.deepEqual(resolve(ROUTES, '/hubs/new?template=kanban_team').query, { template: 'kanban_team' });
  assert.equal(resolve(ROUTES, '/hubs/new/').name, 'hub-new');
  assert.equal(resolve(ROUTES, '/hubs/h1').name, 'hub');
  assert.equal(resolve(ROUTES, '/hubs/h1').params['id'], 'h1');
  assert.equal(movedTo('hub-new'), undefined, 'the page is no tab that moved');
});

test('an address whose screen became a tab replaces itself with that tab, and no other moves', () => {
  // A bookmark or a link in a mail keeps working (ux-inventory §E9); every other address stays.
  assert.equal(movedTo(resolve(ROUTES, '/administration/identity-provider').name), '/administration/sign-in/ways');
  assert.equal(movedTo(resolve(ROUTES, '/administration/groups').name), '/administration/people?tab=groups');
  assert.equal(movedTo(resolve(ROUTES, '/administration/permissions').name), '/administration/people?tab=permissions');
  assert.equal(movedTo(resolve(ROUTES, '/administration/service-accounts').name), '/administration/machines');
  assert.equal(movedTo(resolve(ROUTES, '/administration/apps').name), '/administration/machines?tab=apps');
  // A product's settings live at its home's last tab (user-experience.md §8.2).
  assert.equal(movedTo(resolve(ROUTES, '/administration/service-desk').name), '/desk/settings');
  assert.equal(movedTo(resolve(ROUTES, '/administration/configuration-items').name), '/assets/settings');
  assert.equal(movedTo(resolve(ROUTES, '/administration/time').name), '/time/settings');
  assert.equal(movedTo(resolve(ROUTES, '/administration/agents').name), '/agents/settings');
  // The time's and the agents' settings sections are addresses of their own; the old query lands there.
  const moved = (address: string) => {
    const at = resolve(ROUTES, address);
    return movedTo(at.name, at.params, at.query);
  };
  assert.equal(moved('/time?tab=settings&section=rates'), '/time/settings/rates');
  assert.equal(moved('/time?tab=settings'), '/time/settings');
  assert.equal(moved('/time?tab=week'), undefined);
  assert.equal(moved('/agents?tab=settings&section=every'), '/agents/settings/every');
  assert.equal(moved('/agents?tab=models'), '/agents/settings/models');
  assert.equal(moved('/agents?tab=runs'), undefined);
  assert.equal(resolve(ROUTES, '/agents/settings/models').name, 'agents-settings-section');
  assert.equal(movedTo(resolve(ROUTES, '/administration/presets').name), '/administration/templates');
  for (const route of ROUTES) {
    const target = movedTo(route.name, { id: 'x1', section: 'health' }, { hub: 'h1' });
    if (target === undefined) continue;
    // Where it goes is a screen that does not move again.
    const landing = resolve(ROUTES, target);
    assert.ok(landing.name, `${route.name} moves to ${target}, which resolves to nothing`);
    assert.equal(movedTo(landing.name, landing.params, landing.query), undefined, `${route.name} moves twice`);
  }
  assert.equal(movedTo(resolve(ROUTES, '/administration/sign-in').name), undefined);
  assert.equal(movedTo(resolve(ROUTES, '/administration/people').name), undefined);
  assert.equal(movedTo(null), undefined);
});

test('a moved address keeps its query where the new address does not set the same name', () => {
  assert.equal(movedWith('/administration/templates', { template: 'itil_service_desk' }), '/administration/templates?template=itil_service_desk');
  assert.equal(movedWith('/administration/people?tab=groups', { tab: 'roles', q: 'x' }), '/administration/people?tab=groups&q=x');
  assert.equal(movedWith('/administration/machines', {}), '/administration/machines');
});

test('the former hub tabs open the place that took their role (UC-WRK-36 check 12, the navigation concept §8)', () => {
  const moved = (address: string) => {
    const at = resolve(ROUTES, address);
    return movedTo(at.name, at.params, at.query);
  };
  assert.equal(moved('/hubs/h1/releases'), '/hubs/h1/plan/releases');
  assert.equal(moved('/hubs/h1/assets'), '/hubs/h1/inventory');
  assert.equal(moved('/hubs/h1/assets/health'), '/hubs/h1/inventory/health');
  assert.equal(moved('/hubs/h1/actuals'), '/hubs/h1/time');
  assert.equal(moved('/hubs/h1/workload'), '/hubs/h1/time/workload');
  assert.equal(moved('/hubs/h1/whiteboards'), '/hubs/h1/contents?kind=whiteboards');
  assert.equal(moved('/goals?hub=h1'), '/hubs/h1/goals');
  assert.equal(moved('/goals?hub=h1&tab=dashboards'), '/hubs/h1/insight');
  // UC-WRK-50 check 15: the dashboards left Goals for Insight; an old link reaches them there.
  assert.equal(moved('/goals?tab=dashboards'), '/insight');
  assert.equal(moved('/hubs/h1/goals/dashboards'), '/hubs/h1/insight');
  assert.equal(moved('/goals'), undefined, 'the workspace\'s goals stay the product\'s home');
  assert.equal(moved('/collections/c1/plan'), '/collections/c1/timeline');
  // The plan's former views are its bar's tabs; what had no dates is the schedule's fold.
  assert.equal(moved('/hubs/h1/plan?view=dependencies'), '/hubs/h1/plan/dependencies');
  assert.equal(moved('/hubs/h1/plan?view=table'), '/hubs/h1/plan/table');
  assert.equal(moved('/hubs/h1/plan?view=undated'), '/hubs/h1/plan');
  assert.equal(moved('/hubs/h1/plan'), undefined);
  assert.equal(moved('/collections/c1/sprints'), '/collections/c1/sprint');
  assert.equal(moved('/collections/c1/actuals'), '/collections/c1/time');
  // The desk and the pages are answered by their screens, which know the first queue and page.
  assert.equal(moved('/hubs/h1/desk'), undefined);
  assert.equal(moved('/hubs/h1/pages'), undefined);
});

test('the detail pane is a place, not a feature: a pane from large, a redirect below, the entry page untouched', () => {
  // ADR-0061 decision 4. `/collections/:id?item=:itemId` is the collection with an entry open;
  // below `large` there is no room beside the list, and the entry's own address is where it goes.
  const open = resolve(ROUTES, '/collections/c1?item=i1');
  assert.deepEqual(paneFor(open, { isLarge: true }), { kind: 'pane', collectionId: 'c1', itemId: 'i1' });
  assert.deepEqual(paneFor(open, { isLarge: false }), { kind: 'redirect', path: '/items/i1' });
  // Without the parameter there is nothing to open, on any width.
  assert.deepEqual(paneFor(resolve(ROUTES, '/collections/c1'), { isLarge: true }), { kind: 'none' });
  assert.deepEqual(paneFor(resolve(ROUTES, '/collections/c1/timeline?item=i1'), { isLarge: true }), { kind: 'pane', collectionId: 'c1', itemId: 'i1' }, 'the timeline opens an entry beside it too');
  // The entry's own address is not a pane and is not redirected, whatever its query says.
  assert.deepEqual(paneFor(resolve(ROUTES, '/items/i1?item=i2'), { isLarge: false }), { kind: 'none' });
  // A hub has no list of entries to open one beside.
  assert.deepEqual(paneFor(resolve(ROUTES, '/hubs/h1?item=i1'), { isLarge: true }), { kind: 'none' });
});

// The links a member's own notices carry (DeliverNotification's link) resolve to screens outside
// the administration, which App.svelte draws without any administration permission.
test('a personal rule and an agent notice lead to profile screens', () => {
  const rule = resolve(ROUTES, '/profile/rules/01936f2a-7c1e-7000-8000-0000000000f3');
  assert.equal(rule.name, 'own-rule');
  assert.equal(rule.area, 'profile');
  const agents = resolve(ROUTES, '/profile/agents');
  assert.equal(agents.name, 'own-agents');
  assert.equal(agents.area, 'profile');
});
