// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// With AI switched off in the manifest, the product never mentions it.
//
// `design-system.md` §4 asks `AISuggestion` to disappear "without residue" when AI is off, and
// every screen that draws a proposal renders it behind the same fact -
// `features.ai_suggestions` in `/meta/capabilities`. This proves it for the whole client rather
// than per component: every view is rendered on the server with a fake manifest, once with AI off
// and once with it on, and the HTML is searched for `data-ai` - the mark every AI root carries,
// which is what the `ai.*` tokens style and what asks. Off finds nothing on any route; on finds it
// where a proposal belongs, which is what keeps the first assertion from passing by accident.
//
// Rendered rather than read: a grep for `hasAi` would trust that every consumer was guarded, and
// this asks the components what they draw.

import { register } from 'node:module';
import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

register('./svelte-loader.js', import.meta.url);

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

const TENANT = '0192f000-0000-7000-8000-0000000000a1';
const COLLECTION = '0192f000-0000-7000-8000-00000000c001';
const ITEM = '0192f000-0000-7000-8000-00000000e001';
const ENTRY = '0192f000-0000-7000-8000-00000000f001';

/** The manifest as the residue test needs it: the AI flags, and enough of the rest to render. */
const manifestWith = (ai) => ({
  version: '0.0.0-test',
  item_types: [
    { type: 'TASK', capabilities: ['assignee', 'due_date', 'labels', 'bucket'], child_types: ['WORK_PACKAGE'] },
    { type: 'WORK_PACKAGE', capabilities: ['due_date'], child_types: ['ACTIVITY'] },
    { type: 'ACTIVITY', capabilities: [], child_types: [] },
  ],
  view_layouts: ['LIST_COLLAPSED', 'LIST_EXPANDED', 'KANBAN', 'TIMELINE'],
  query_fields: [],
  supported_locales: [{ locale: 'en', direction: 'ltr' }],
  text_languages: ['en'],
  // The tester owns the workspace: the screens draw what a role lets them do, and the AI controls
  // are among what changes an entry.
  roles: [{ role: 'OWNER', permissions: ['READ', 'WRITE_ITEMS', 'STRUCTURE'], item_access: { read: 'ALL', create: 'ALL', change: 'ALL', comment: 'ALL' } }],
  limits: {},
  features: { ai_suggestions: ai, semantic_search: ai, mail: false, storage: true, web_ui: true },
  token_scopes: [],
  // A member: the jumble's controls are drawn only for somebody who may write there.
  workspace_permissions: ['READ', 'WRITE_ITEMS', 'AUTOMATION'],
});

const item = {
  id: ITEM,
  type: 'TASK',
  collection_id: COLLECTION,
  parent_id: null,
  path: `/${ITEM}/`,
  depth: 0,
  title: 'A task',
  notes: null,
  completion: { is_completed: false },
  bucket_id: null,
  order_key: 'a',
  due_at: null,
  due_date_only: false,
  due_time_zone: null,
  label_ids: [],
  member_ids: [],
  assignee_id: null,
  custom_fields: {},
  archived_at: null,
  deleted_at: null,
  created_by: '0192f000-0000-7000-8000-00000000000d',
  created_at: '2026-09-16T10:00:00Z',
  updated_at: '2026-09-16T10:00:00Z',
  version: 1,
};

const collection = {
  id: COLLECTION,
  type: 'COLLECTION',
  parent_id: '0192f000-0000-7000-8000-00000000b001',
  name: 'A collection',
  description: null,
  order_key: 'a',
  archived_at: null,
  created_at: '2026-09-16T10:00:00Z',
  version: 1,
};

const entry = {
  id: ENTRY,
  channel: 'QUICK_CAPTURE',
  sender: null,
  raw_subject: 'An arrival',
  raw_body: 'Something to decide about.',
  attachments: [],
  status: 'NEW',
  target_item_id: null,
  received_at: '2026-09-16T10:00:00Z',
  settled_at: null,
};

/** What the fake server answers, by path. Everything else is `404`, which every screen tolerates. */
function answerFor(url, ai) {
  const { pathname } = new URL(url, 'http://localhost');
  const table = {
    '/api/v1/meta/capabilities': manifestWith(ai),
    '/api/v1/accounts/me': { id: '0192f000-0000-7000-8000-00000000000d', tenant_id: TENANT, kind: 'USER', display_name: 'Tester', status: 'ACTIVE', locale: 'en', time_zone: 'UTC', version: 1 },
    [`/api/v1/items/${ITEM}`]: item,
    [`/api/v1/containers/${COLLECTION}`]: collection,
    [`/api/v1/containers/${collection.parent_id}`]: { ...collection, id: collection.parent_id, type: 'HUB', parent_id: null, name: 'A hub' },
    '/api/v1/jumble/entries': { data: [entry], next_cursor: null },
    '/api/v1/suggestions': { items: [], has_more: false },
    '/api/v1/items:query': { data: [], page: { has_more: false, next_cursor: null } },
    '/api/v1/containers': { data: [], page: { has_more: false, next_cursor: null } },
    '/api/v1/memberships': { data: [{ id: 'm0', scope_type: 'TENANT', account_id: '0192f000-0000-7000-8000-00000000000d', role: 'OWNER' }], grantable_roles: [] },
  };
  return table[pathname];
}

/**
 * A `fetch` that answers the table above. The application's one transport is `FetchTransport`
 * over the global `fetch`, bound once when the engine is constructed - so the function is
 * installed once, and which manifest it answers is a switch it reads on every call.
 */
let aiOn = false;
function installFetch(ai) {
  aiOn = ai;
}
globalThis.fetch = async (input) => {
  const url = typeof input === 'string' ? input : input.url;
  const body = answerFor(url, aiOn);
  if (body === undefined) {
    return new Response(JSON.stringify({ code: 'not_found', title: 'not_found', status: 404 }), {
      status: 404,
      headers: { 'content-type': 'application/problem+json' },
    });
  }
  return new Response(JSON.stringify(body), { status: 200, headers: { 'content-type': 'application/json', etag: 'W/"1"' } });
};

// The browser globals the modules touch at import or at render. `sessionStorage` holds the
// bearer the session reads; `window`/`document` are what the router and the theme touch and
// are stubbed to the least that lets a render proceed.
globalThis.sessionStorage = new (class {
  #held = new Map([['hubtask.bearer', 'hbt_pat_test'], ['hubtask.refresh', 'none']]);
  getItem(key) { return this.#held.get(key) ?? null; }
  setItem(key, value) { this.#held.set(key, String(value)); }
  removeItem(key) { this.#held.delete(key); }
})();
globalThis.localStorage = globalThis.sessionStorage;
globalThis.window = globalThis;
globalThis.location = new URL('http://localhost/');
globalThis.history = { pushState() {}, replaceState() {}, state: null };
Object.defineProperty(globalThis, 'navigator', { value: { languages: ['en'], language: 'en', onLine: true }, configurable: true });
globalThis.matchMedia = () => ({ matches: false, addEventListener() {}, removeEventListener() {} });
globalThis.document = {
  documentElement: { setAttribute() {}, removeAttribute() {}, getAttribute() { return null; }, style: {} },
  addEventListener() {},
  removeEventListener() {},
  createElement() { return { setAttribute() {}, style: {} }; },
  body: { append() {} },
};
globalThis.addEventListener = () => {};
globalThis.removeEventListener = () => {};
globalThis.crypto ??= { randomUUID: () => '0192f000-0000-7000-8000-000000000000' };

/** The stores that read once at boot, started and awaited, so the views render against an answer. */
async function boot() {
  const { manifest } = await import('../src/lib/data/capabilities.svelte.ts');
  const { engine } = await import('../src/lib/data/engine.ts');
  engine.reset?.();
  const { jumble } = await import('../src/lib/data/jumble.svelte.ts');
  const { containers } = await import('../src/lib/data/containers.svelte.ts');
  const { actor } = await import('../src/lib/data/account.svelte.ts');
  const stops = [manifest.start(), actor.start()];
  await engine.refresh({ path: '/meta/capabilities' });
  await engine.refresh({ path: '/accounts/me' });
  // The entry as the view reads it - with the labels and the estimate expanded - primed under that key.
  const { itemPath } = await import('../src/lib/data/item.svelte.ts');
  await engine.refresh({ path: itemPath(ITEM, { withEstimate: true }) });
  await engine.refresh({ path: `/containers/${COLLECTION}` });
  // The inbox reads through its own store rather than a `resource()`, and a store fills from its
  // subscription - which an effect starts in the browser and this starts here.
  stops.push(jumble.open('NEW'));
  await engine.refresh({ path: '/jumble/entries?status=NEW' });
  // What the reader holds along the entry's and the collection's path, which the screens open in an
  // effect: the workspace answers the tester's ownership, every narrower scope nothing.
  const { people } = await import('../src/lib/data/people.svelte.ts');
  const { membershipsPath, scopesAlong } = await import('../src/lib/data/people.ts');
  const path = { hubId: collection.parent_id, collectionId: COLLECTION, itemId: ITEM };
  people.open(path);
  for (const scope of scopesAlong(path)) await engine.refresh({ path: membershipsPath(scope) });
  // The collection screen reads its container through the containers store the same way.
  stops.push(containers.openSingle(COLLECTION));
  await engine.refresh({ path: `/containers/${COLLECTION}` });
  // And its hub, whose standing decides whether the workspace's roles count along the path.
  stops.push(containers.openSingle(collection.parent_id));
  await engine.refresh({ path: `/containers/${collection.parent_id}` });
  return () => stops.forEach((stop) => stop());
}

/** Every route of the application, with what each screen takes to render. */
async function views() {
  const load = async (name) => (await import(`../src/views/${name}.svelte`)).default;
  const noop = () => {};
  const browse = await load('BrowseView');
  return [
    ['home', await load('TodayView'), {}],
    ['installation', await load('InstallationView'), {}],
    ['profile', await load('ProfileView'), {}],
    ['profile-section', await load('ProfileView'), { section: 'language' }],
    ['tokens', await load('MyTokensView'), {}],
    ['token-new', await load('NewTokenView'), {}],
    ['hub-new', await load('CreateHubView'), { oncancel: noop, onland: noop }],
    ['token', await load('TokenView'), { id: 'x' }],
    ['appearance', await load('AppearanceView'), {}],
    ['notifications', await load('NotificationsView'), {}],
    ['security', await load('SecurityView'), {}],
    ['security-section', await load('SecurityView'), { section: 'password' }],
    ['second-factor-new', await load('SecondFactorView'), {}],
    ['sessions', await load('SessionsView'), {}],
    ['devices', await load('DevicesView'), {}],
    ['grants', await load('GrantsView'), {}],
    ['calendars', await load('CalendarPushesView'), { providerAnswer: {}, onanswered: noop }],
    ['filestores', await load('FileStoresView'), { providerAnswer: {}, onanswered: noop }],
    ['own-rules', await load('RulesView'), { isOwn: true }],
    ['own-rule-new', await load('RuleNewView'), { isOwn: true, onnavigate: noop }],
    ['own-rule', await load('RuleView'), { id: ITEM, isOwn: true, onnavigate: noop }],
    ['own-agents', await load('AgentsView'), { base: '/profile/agents', onnavigate: noop }],
    ['own-agent', await load('AgentView'), { id: ITEM, base: '/profile/agents', onnavigate: noop }],
    ['agent', await load('AgentView'), { id: ITEM, onnavigate: noop }],
    ['workspace-settings', await load('WorkspaceSettingsView'), {}],
    ['workspace-section', await load('WorkspaceSettingsView'), { section: 'new-hubs' }],
    ['workspace-address', await load('WorkspaceAddressView'), {}],
    ['templates', await load('TemplatesView'), {}],
    ['people', await load('PeopleView'), {}],
    ['person', await load('PersonView'), { id: '01a0e2e0-0000-7000-8000-0000000000a1', onnavigate: noop }],
    ['group', await load('GroupView'), { id: '01a0e2e0-0000-7000-8000-0000000000b1', onnavigate: noop }],
    ['role', await load('RoleView'), { id: 'ADMIN', onnavigate: noop }],
    ['machines', await load('MachinesView'), {}],
    ['service-account', await load('ServiceAccountView'), { id: '01a0e2e0-0000-7000-8000-0000000000c1', onnavigate: noop }],
    ['app', await load('AppView'), { id: '01a0e2e0-0000-7000-8000-0000000000c2', onnavigate: noop }],
    ['rules', await load('RulesView'), {}],
    ['rule-new', await load('RuleNewView'), { onnavigate: noop }],
    ['rule', await load('RuleView'), { id: ITEM, onnavigate: noop }],
    ['runs', await load('RunsView'), {}],
    ['webhooks', await load('WebhooksView'), { onnavigate: noop }],
    ['webhook', await load('WebhookView'), { id: '01a0e2e0-0000-7000-8000-0000000000a1', onnavigate: noop }],
    ['voice', await load('VoiceView'), {}],
    ['voice-section', await load('VoiceView'), { section: 'alexa' }],
    ['mail', await load('MailView'), {}],
    ['mail-section', await load('MailView'), { section: 'rules' }],
    ['mailbox', await load('MailboxView'), { id: ITEM, onnavigate: noop }],
    ['quotas', await load('QuotasView'), {}],
    ['private-hubs', await load('PrivateHubsView'), {}],
    ['modules', await load('ModulesView'), {}],
    ['whiteboard-settings', await load('WhiteboardSettingsView'), {}],
    ['entry-types', await load('EntryTypesView'), {}],
    ['entry-type', await load('EntryTypeView'), { typeKey: 'task', onnavigate: noop }],
    ['levels', await load('LevelsView'), {}],
    ['link-types', await load('LinkTypesView'), {}],
    ['changes', await load('ChangesView'), {}],
    ['change', await load('ChangeView'), { version: '1', onnavigate: noop }],
    ['workflows', await load('WorkflowsView'), { onnavigate: noop }],
    ['workflow', await load('WorkflowsView'), { workflow: 'default', onnavigate: noop }],
    ['backup', await load('BackupView'), {}],
    ['backup-section', await load('BackupView'), { section: 'runs' }],
    ['backup-target', await load('BackupTargetView'), { id: '01a0e2e0-0000-7000-8000-0000000007a1', onnavigate: noop }],
    ['retention', await load('RetentionView'), {}],
    ['retention-section', await load('RetentionView'), { section: 'holds' }],
    ['restore', await load('RestoreView'), {}],
    ['audit', await load('AuditView'), {}],
    ['privacy', await load('PrivacyView'), { onnavigate: noop }],
    ['privacy-case', await load('PrivacyCaseView'), { id: '01a0e2e0-0000-7000-8000-0000000000a1', onnavigate: noop }],
    ['ai', await load('AiSettingsView'), {}],
    ['ai-section', await load('AiSettingsView'), { section: 'budget' }],
    ['search', await load('SearchView'), {}],
    ['jumble', await load('JumbleView'), { onnavigate: noop }],
    // The phone's Browse stack: its four steps, one view.
    ...['browse', 'browse-hub', 'browse-queues', 'browse-contents'].map((name) => [name, browse, {
      route: { name, params: name === 'browse' ? {} : { id: TENANT }, path: '/browse', query: {}, area: 'end-user' },
      step: name === 'browse' ? { kind: 'workspace' } : { kind: name === 'browse-hub' ? 'hub' : name === 'browse-queues' ? 'queues' : 'contents', hubId: TENANT },
      onnavigate: noop,
    }]),
    ['trash', await load('TrashView'), {}],
    ['archive', await load('ArchiveView'), { onnavigate: noop }],
    ['item', await load('ItemView'), { id: ITEM }],
    ['collection', await load('ContainerView'), { id: COLLECTION, onnavigate: noop }],
    ['collection-settings-section', await load('ContainerView'), { id: COLLECTION, section: 'structure', onnavigate: noop }],
    ['hub-pages', await load('PagesView'), { hubId: COLLECTION, onnavigate: noop }],
    ['page', await load('PagesView'), { pageId: ITEM, onnavigate: noop }],
    ['hub-posts', await load('PostsView'), { hubId: COLLECTION, onnavigate: noop }],
    ['post', await load('PostView'), { pageId: ITEM, onnavigate: noop }],
    ['post-write', await load('PostView'), { pageId: ITEM, isWriteAsked: true, onnavigate: noop }],
    ['notes', await load('ProductHomeView'), { module: 'KNOWLEDGE', tab: 'notes', onnavigate: noop }],
    ['plans-home', await load('ProductHomeView'), { module: 'PLANNING', onnavigate: noop }],
    ['pages-home', await load('ProductHomeView'), { module: 'KNOWLEDGE', onnavigate: noop }],
    ['posts-home', await load('ProductHomeView'), { module: 'POSTS', onnavigate: noop }],
    ['whiteboards-home', await load('ProductHomeView'), { module: 'WHITEBOARD', onnavigate: noop }],
    ['desk-home', await load('ProductHomeView'), { module: 'SERVICE_DESK', onnavigate: noop }],
    ['desk-desks', await load('ProductHomeView'), { module: 'SERVICE_DESK', tab: 'desks', onnavigate: noop }],
    ['desk-reports', await load('DeskReportsView'), { onnavigate: noop }],
    ['desk-settings', await load('ServiceDeskView'), { onnavigate: noop }],
    ['desk-settings-section', await load('ServiceDeskView'), { section: 'policies', onnavigate: noop }],
    ['assets-home', await load('ProductHomeView'), { module: 'ASSETS', onnavigate: noop }],
    ['assets-classes', await load('AssetClassesView'), { onnavigate: noop }],
    ['assets-class', await load('AssetClassView'), { classKey: 'server', onnavigate: noop }],
    ['assets-sources', await load('AssetSourcesView'), { onnavigate: noop }],
    ['assets-settings', await load('CmdbView'), { onnavigate: noop }],
    ['assets-settings-section', await load('CmdbView'), { section: 'aliases', onnavigate: noop }],
    ['agents-home', await load('ProductHomeView'), { module: 'AGENTS', onnavigate: noop }],
    ['agents-settings', await load('AgentsSettingsView'), { onnavigate: noop }],
    ['agents-settings-section', await load('AgentsSettingsView'), { section: 'models', onnavigate: noop }],
    ['approvals', await load('ApprovalsView'), { onnavigate: noop }],
    ['portal', await load('PortalView'), { collectionId: COLLECTION, onnavigate: noop }],
    ['portal-request', await load('PortalRequestView'), { id: ITEM, onnavigate: noop }],
    ['portal-article', await load('PortalArticleView'), { collectionId: COLLECTION, pageId: ITEM, onnavigate: noop }],
    ['portal-requests', await load('PortalRequestsView'), { collectionId: COLLECTION, onnavigate: noop }],
    ['portal-approvals', await load('PortalApprovalsView'), {}],
    ['portal-knowledge', await load('PortalKnowledgeView'), { collectionId: COLLECTION, onnavigate: noop }],
    ['portal-directory', await load('PortalDirectoryView'), { onnavigate: noop }],
    ['hub-contents', await load('ContentsView'), { hubId: COLLECTION, onnavigate: noop }],
    ['hub-desk', await load('HubDeskView'), { hubId: COLLECTION, onnavigate: noop }],
    ['whiteboard', await load('WhiteboardsView'), { boardId: ITEM, onnavigate: noop }],
    ['hub-plan', await load('PlanView'), { planId: COLLECTION, onnavigate: noop }],
    ['hub-plan-table', await load('PlanView'), { planId: COLLECTION, part: 'table', onnavigate: noop }],
    ['hub-plan-dependencies', await load('PlanView'), { planId: COLLECTION, part: 'dependencies', onnavigate: noop }],
    ['collection-timeline', await load('PlanView'), { planId: COLLECTION, onnavigate: noop }],
    ['collection-sprint', await load('SprintView'), { collectionId: COLLECTION, onnavigate: noop }],
    ['collection-backlog', await load('SprintView'), { collectionId: COLLECTION, isBacklog: true, onnavigate: noop }],
    ['hub-plan-releases', await load('ReleaseView'), { hubId: COLLECTION, onnavigate: noop }],
    ['hub-plan-sprints', await load('HubSprintsView'), { hubId: COLLECTION, onnavigate: noop }],
    ['time', await load('TimeView'), { onnavigate: noop }],
    ['time-home-settings', await load('TimeSettingsView'), { onnavigate: noop }],
    ['time-home-settings-section', await load('TimeSettingsView'), { section: 'rates', onnavigate: noop }],
    ['goals', await load('GoalsView'), { onnavigate: noop }],
    ['hub-goals', await load('GoalsView'), { hub: COLLECTION, tab: 'goals', onnavigate: noop }],
    ['insight', await load('InsightView'), { onnavigate: noop }],
    ['hub-insight', await load('InsightView'), { hub: COLLECTION, onnavigate: noop }],
    ['goal', await load('GoalView'), { goalId: ITEM, onnavigate: noop }],
    ['goal-results', await load('GoalResultsView'), { goalId: ITEM, onnavigate: noop }],
    ['portfolio', await load('PortfolioView'), { portfolioId: ITEM, onnavigate: noop }],
    ['portfolio-roadmap', await load('RoadmapView'), { portfolioId: ITEM, onnavigate: noop }],
    ['dashboard', await load('DashboardView'), { dashboardId: ITEM, onnavigate: noop }],
    ['hub-time', await load('ActualsView'), { planId: COLLECTION, onnavigate: noop }],
    ['hub-time-budget', await load('ActualsView'), { planId: COLLECTION, part: 'budget', onnavigate: noop }],
    ['collection-time', await load('ActualsView'), { planId: COLLECTION, onnavigate: noop }],
    ['hub-time-workload', await load('WorkloadView'), { planId: COLLECTION, onnavigate: noop }],
    ['collection-workload', await load('WorkloadView'), { planId: COLLECTION, onnavigate: noop }],
    ['hub-inventory', await load('AssetsView'), { hubId: COLLECTION, onnavigate: noop }],
    ['hub-inventory-section', await load('AssetsView'), { hubId: COLLECTION, section: 'health', onnavigate: noop }],
    ['ci', await load('CiView'), { ciId: ITEM, onnavigate: noop }],
    ['administration', await load('AdministrationOverviewView'), {}],
    ['sign-in-settings', await load('SignInSettingsView'), {}],
    ['sign-in-section', await load('SignInSettingsView'), { section: 'sessions' }],
    ['sign-in-provider', await load('IdentityProviderView'), { id: 'own', onnavigate: noop }],
    ['legal', await load('SignInSettingsView'), { part: 'legal' }],
    // The level above the workspaces. Each draws its door until the session is raised,
    // which is the state every one of them is in here - and the one this test needs, because a
    // raised session is not a thing a server-rendered screen can have.
    ['instance', await load('InstanceOverviewView'), { onnavigate: noop }],
    ['instance-workspaces', await load('InstanceWorkspacesView'), { onnavigate: noop }],
    ['instance-workspace', await load('InstanceWorkspaceView'), { id: 'w1', onnavigate: noop }],
    ['instance-workspace-new', await load('InstanceWorkspaceNewView'), { onnavigate: noop }],
    ['instance-plans', await load('InstancePlansView'), { onnavigate: noop }],
    ['instance-plan', await load('InstancePlanView'), { name: 'family', onnavigate: noop }],
    ['instance-settings', await load('InstanceSettingsView'), { onnavigate: noop }],
    ['instance-settings-section', await load('InstanceSettingsView'), { section: 'quotas', onnavigate: noop }],
    ['instance-providers', await load('InstanceProvidersView'), { onnavigate: noop }],
    ['instance-ai', await load('InstanceAiView'), { onnavigate: noop }],
    ['instance-targets', await load('InstanceTargetsView'), { onnavigate: noop }],
    ['instance-platform', await load('InstancePlatformView'), { onnavigate: noop }],
    ['instance-encryption', await load('InstanceEncryptionView'), { onnavigate: noop }],
    ['instance-operators', await load('InstanceOperatorsView'), { onnavigate: noop }],
    ['instance-journal', await load('InstanceJournalView'), { onnavigate: noop }],
    ['instance-dead-letters', await load('InstanceDeadLettersView'), { onnavigate: noop }],
    ['instance-usage', await load('InstanceUsageView'), { onnavigate: noop }],
    ['instance-templates', await load('InstanceTemplatesView'), { onnavigate: noop }],
    ['instance-file', await load('InstanceFileView'), { onnavigate: noop }],
    ['sign-in', await load('SignInView'), {}],
    ['redeem', await load('RedeemView'), { onnavigate: noop }],
    ['reset', await load('ResetView'), { onnavigate: noop }],
    ['confirm-address', await load('ConfirmAddressView'), { onnavigate: noop }],
    ['public-form', await load('PublicFormView'), {}],
    ['public-roadmap', await load('PublicRoadmapView'), {}],
    ['rate', await load('RateView'), {}],
    ['consent', await load('ConsentView'), {}],
    ['app-passkey', (await import('../src/lib/signin/KeyRelayView.svelte')).default, {}],
  ];
}

/**
 * The screens that are *not* rendered inside the frame, and therefore bring their own landmark.
 *
 * Signed out there is no shell to bring one: the card is the page. So the rule "one `<main>` per
 * page" is kept from the other side - these must each render exactly one, and every other
 * screen must render none.
 */
const CARD_SCREENS = new Set(['sign-in', 'redeem', 'reset', 'confirm-address', 'public-form', 'public-roadmap', 'rate', 'consent', 'app-passkey']);

test('the route table and this test name the same screens', async () => {
  const { ROUTES, movedTo } = await import('../src/lib/routes.ts');
  // `sign-in` is a screen without a route: it stands in for every route while nobody is signed
  // in, and is rendered here for that reason.
  const named = (await views()).map(([name]) => name).filter((name) => name !== 'sign-in').sort();
  const routed = ROUTES.map((route) => route.name)
    // `hub` is `ContainerView` as `collection` is, and a place's settings are that view with a
    // section, drawn once; `oidc-callback` finishes an exchange and draws nothing of the product, and
    // `mail-oauth` is the mail screen handing a provider's answer on; an address that moved
    // (`movedTo`) draws nothing either - it replaces itself with the tab it became.
    .filter((name) => !['hub', 'hub-settings', 'hub-settings-section', 'collection-settings', 'oidc-callback', 'mail-oauth'].includes(name))
    .filter((name) => movedTo(name) === undefined)
    // An area's groups as a phone's Browse step are the frame's own list, no view's.
    .filter((name) => !['browse-administration', 'browse-profile', 'browse-instance'].includes(name))
    .sort();
  assert.deepEqual(named, routed);
});

test('with AI off, no route renders anything the AI tokens style or anything that asks', async () => {
  installFetch(false);
  const { render } = await import('svelte/server');
  const stop = await boot();
  try {
    for (const [name, View, props] of await views()) {
      const { body } = render(View, { props });
      assert.ok(!body.includes('data-ai'), `${name} renders an AI element with AI off`);
    }
  } finally {
    stop();
  }
});

test('every screen renders exactly one h1 and one main between it and the frame', async () => {
  // 2.4.1 and 1.3.1, as design-system.md §10 reads them: one landmark to skip to, one heading that names
  // the page. A screen that rendered its own `<main>` would give a reader two, and a screen with
  // two `<h1>` - or none while it loads - would name itself twice or not at all.
  //
  // Since the sign-in work there are two answers to *where* the landmark comes from rather than
  // one: a framed screen gets it from the frame, and the screens drawn as a card - what a
  // signed-out visitor can reach, a consent, an app's passkey - bring their own, having no frame.
  installFetch(false);
  const { render } = await import('svelte/server');
  const stop = await boot();
  try {
    for (const [name, View, props] of await views()) {
      const { body } = render(View, { props });
      const headings = body.match(/<h1[\s>]/g)?.length ?? 0;
      assert.equal(headings, 1, `${name} renders ${headings} <h1> elements`);
      const mains = body.match(/<main[\s>]/g)?.length ?? 0;
      if (CARD_SCREENS.has(name)) {
        // Rendered outside the frame, so the landmark is theirs to bring - exactly one.
        assert.equal(mains, 1, `${name} is rendered without the frame and renders ${mains} <main>`);
      } else {
        assert.equal(mains, 0, `${name} renders a <main> of its own`);
      }
    }
  } finally {
    stop();
  }
  // The frame is not rendered here - it takes a session and a router - so the one `<main>` is
  // asserted where it is written, with the skip link that lands on it.
  const frame = fs.readFileSync(path.join(ROOT, 'src', 'lib', 'frame', 'AppFrame.svelte'), 'utf8');
  assert.equal(frame.match(/<main[\s>]/g)?.length, 1, 'the frame renders exactly one <main>');
  assert.ok(/<main id="main" tabindex="-1"/.test(frame), 'the main landmark is where the skip link lands');
  assert.ok(/href="#main"/.test(frame), 'the frame has a skip link to the main landmark');
});

test('with AI on, the screens that carry a proposal render it - so the first test cannot pass by accident', async () => {
  installFetch(true);
  const { render } = await import('svelte/server');
  const { engine } = await import('../src/lib/data/engine.ts');
  engine.reset();
  const stop = await boot();
  try {
    const carrying = new Set(['item', 'jumble', 'collection']);
    for (const [name, View, props] of await views()) {
      const { body } = render(View, { props });
      if (carrying.has(name)) assert.ok(body.includes('data-ai'), `${name} renders no AI element with AI on`);
    }
  } finally {
    stop();
  }
});

test('the AI tokens are consumed by AISuggestion, the rule editor AI marks and the lookalikes, and nothing else', () => {
  // The mark above is what the render finds; this is what makes the mark complete. A component
  // that used `--ai-*` without carrying `data-ai` would be residue the render could not see. The
  // rule editor's two carry it on every AI block (automation.md §1.3), and offer none with AI off.
  const consumers = [];
  const walk = (dir) => {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) walk(full);
      // design-system-lint-ignore: a prefix the test searches for, not a property it reads
      else if (/\.(svelte|ts|css)$/.test(entry.name) && fs.readFileSync(full, 'utf8').includes('var(--ai-')) consumers.push(path.relative(ROOT, full));
    }
  };
  walk(path.join(ROOT, 'src'));
  walk(path.join(ROOT, '..', '..', 'packages', 'design-system', 'src'));
  assert.deepEqual(consumers.sort(), [
    '../../packages/design-system/src/AISuggestion.svelte',
    'src/lib/automation/BlocksPanel.svelte',
    'src/lib/automation/RuleCanvasList.svelte',
    'src/lib/entries/Lookalikes.svelte',
  ]);
  for (const consumer of consumers) {
    assert.ok(fs.readFileSync(path.join(ROOT, consumer), 'utf8').includes('data-ai'), `${consumer} styles AI without marking it`);
  }
});
