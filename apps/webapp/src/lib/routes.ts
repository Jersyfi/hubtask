// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The application's route table.
 *
 * Beside `router.ts` rather than inside `App.svelte` for one reason: ADR-0032's areas are a rule
 * about the *set* of routes — the mobile shell ships end-user and profile in full and reaches
 * administration through the web app — and a rule about a set can only be tested where the set can
 * be imported. A table declared inside a component could only be checked by mounting one.
 *
 * Ordered specific-first, because `resolve` takes the first match.
 */

import type { Route } from './router.ts';

export const ROUTES: readonly Route[] = [
  { name: 'home', pattern: '/' },
  // The address the invitation mail links to (`DeliverNotification.go`). It falls through
  // `presentation/webui` to `index.html`, and this is the screen it points at.
  { name: 'redeem', pattern: '/redeem' },
  // Where the reset mail links. Signed out like `/redeem`, and for the same reason: somebody who
  // arrives here has no password, and asking for one would be asking for the thing the screen
  // exists to set.
  { name: 'reset', pattern: '/reset' },
  // Where the mail confirming a managed account's new address links (`SendAddressConfirmation.go`).
  // Signed in or not, like `/reset`: whoever holds the mailbox may open it from any device.
  { name: 'confirm-address', pattern: '/confirm-address' },
  // A collection's public form (UC-SVC-13): opened by anybody holding its link, signed in or not,
  // and never in the frame - the visitor is nobody this workspace knows.
  { name: 'public-form', pattern: '/form' },
  // A portfolio's roadmap opened by its public link (UC-GOL-03 check 15), the same way: read as
  // the link's maker, never as this tab's reader.
  { name: 'public-roadmap', pattern: '/shared-roadmap' },
  // The satisfaction question of a resolution mail (UC-SVC-07 check 6), the same way: whoever
  // holds the link answers it, signed in or not.
  { name: 'rate', pattern: '/rate' },
  // The redirect URI `cmd/server/main.go` derives and registers with the provider. The address is
  // the server's rather than this table's choice: nothing about where an authorization code comes
  // back may be taken from a request.
  { name: 'oidc-callback', pattern: '/auth/callback' },
  // Where a third-party app sends somebody to be asked. `end-user`, because being asked whether
  // to allow an app is not administration — it is a decision every member makes for themselves.
  { name: 'consent', pattern: '/oauth/consent' },
  // Where an installed app sends the system browser for a passkey step-up (ADR-0096 decision 5):
  // the passkey answers only at the workspace's host, and the answer goes back to the app.
  { name: 'app-passkey', pattern: '/app/passkey' },
  { name: 'installation', pattern: '/installation' },
  // ADR-0032's profile area, declared now rather than reclassified later: the mobile shell ships
  // this area in full and excludes administration, and a route that carried no area would be one
  // somebody has to classify by reading it.
  { name: 'profile', pattern: '/profile', area: 'profile' },
  // Name and language's sections, each at an address (page-system §9.5).
  { name: 'profile-section', pattern: '/profile/you/:section', area: 'profile' },
  // A person's own credentials are profile configuration, not administration: nobody else can
  // list them, and an administrator who could would learn which of somebody's automations to
  // attack (`security.md` §5).
  { name: 'tokens', pattern: '/profile/tokens', area: 'profile' },
  // A new token is a create page and a token a record page (page-system §9.5); `new` before `:id`.
  { name: 'token-new', pattern: '/profile/tokens/new', area: 'profile' },
  { name: 'token', pattern: '/profile/tokens/:id', area: 'profile' },
  // The rest of Your settings, which is a section since ADR-0065 decision 3: one screen per
  // question, each with an address of its own, all of them the reader's own and therefore
  // `profile` - the area the mobile shell ships in full (ADR-0032).
  { name: 'appearance', pattern: '/profile/appearance', area: 'profile' },
  { name: 'notifications', pattern: '/profile/notifications', area: 'profile' },
  { name: 'security', pattern: '/profile/security', area: 'profile' },
  // Password and sign-in's sections each at an address, and setting up the authenticator app a
  // create page of its own (page-system §9.5).
  { name: 'security-section', pattern: '/profile/security/:section', area: 'profile' },
  { name: 'second-factor-new', pattern: '/profile/security/second-factor/new', area: 'profile' },
  { name: 'sessions', pattern: '/profile/sessions', area: 'profile' },
  { name: 'devices', pattern: '/profile/devices', area: 'profile' },
  { name: 'grants', pattern: '/profile/apps', area: 'profile' },
  // The calendar feeds written into the reader's own calendar, and the page a provider sends the
  // browser back to after the sign-in (UC-INT-16).
  { name: 'calendars', pattern: '/profile/calendars', area: 'profile' },
  // The reader's own file store connections, and the page Microsoft sends the browser back to
  // after the sign-in (UC-INT-17).
  { name: 'filestores', pattern: '/profile/files', area: 'profile' },
  // The reader's own rules (UC-AUT-01 check 10): theirs, not the workspace's, so kept beside their
  // other settings and reached without the administration. `new` before `:id`, as the editor's.
  { name: 'own-rules', pattern: '/profile/rules', area: 'profile' },
  { name: 'own-rule-new', pattern: '/profile/rules/new', area: 'profile' },
  { name: 'own-rule', pattern: '/profile/rules/:id', area: 'profile' },
  // The agents acting for the reader and what they wait on (UC-AGT-02), reached without the
  // administration: a member's agent is theirs, and its notice links here.
  { name: 'own-agents', pattern: '/profile/agents', area: 'profile' },
  // One of them as its record page (page-system §9.5).
  { name: 'own-agent', pattern: '/profile/agents/:id', area: 'profile' },
  // ADR-0032's administration area. Every route added under it is tagged as it is
  // added, and `router.test.ts` asserts that the tagged set is exactly the set under
  // `/administration` — so a screen added here without the tag, or tagged without living here,
  // fails rather than quietly shipping in the mobile shell.
  { name: 'administration', pattern: '/administration', area: 'administration' },
  { name: 'workspace-settings', pattern: '/administration/workspace', area: 'administration' },
  // One section per address (page-system PS-9), as the sign-in screen's.
  { name: 'workspace-section', pattern: '/administration/workspace/:section', area: 'administration' },
  { name: 'workspace-address', pattern: '/administration/address', area: 'administration' },
  { name: 'templates', pattern: '/administration/templates', area: 'administration' },
  // Kept as an address that moved (`movedTo`): *Templates and presets* is *Templates* now.
  { name: 'presets', pattern: '/administration/presets', area: 'administration' },
  { name: 'people', pattern: '/administration/people', area: 'administration' },
  // An object with lists of its own opens as its record page at its own address (page-system
  // §5.1): a person, a group, a role, a service account, an app.
  { name: 'person', pattern: '/administration/people/:id', area: 'administration' },
  { name: 'group', pattern: '/administration/groups/:id', area: 'administration' },
  { name: 'role', pattern: '/administration/roles/:id', area: 'administration' },
  { name: 'service-account', pattern: '/administration/machines/:id', area: 'administration' },
  { name: 'app', pattern: '/administration/apps/:id', area: 'administration' },
  // Kept as addresses that moved (`movedTo`): the groups and the roles are tabs of *People* now.
  { name: 'groups', pattern: '/administration/groups', area: 'administration' },
  { name: 'permissions', pattern: '/administration/permissions', area: 'administration' },
  // The service accounts and the third-party apps: one screen, two tabs. Their old addresses
  // moved there (`movedTo`).
  { name: 'machines', pattern: '/administration/machines', area: 'administration' },
  { name: 'service-accounts', pattern: '/administration/service-accounts', area: 'administration' },
  { name: 'apps', pattern: '/administration/apps', area: 'administration' },
  { name: 'voice', pattern: '/administration/voice', area: 'administration' },
  { name: 'voice-section', pattern: '/administration/voice/:section', area: 'administration' },
  { name: 'mail', pattern: '/administration/mail', area: 'administration' },
  // Where a mail provider sends the browser back after connecting a mailbox (ADR-0094): the mail
  // screen, which hands the code and the state to the API and then drops them from the address.
  { name: 'mail-oauth', pattern: '/administration/mail/oauth', area: 'administration' },
  // A connected mailbox's record page (page-system §9.3).
  { name: 'mailbox', pattern: '/administration/mail/mailboxes/:id', area: 'administration' },
  // After `mail-oauth`, which it would otherwise take as a section named `oauth`.
  { name: 'mail-section', pattern: '/administration/mail/:section', area: 'administration' },
  { name: 'rules', pattern: '/administration/rules', area: 'administration' },
  // The rule editor: a rule drawn as a path. `new` before `:id`, so that a rule whose
  // identifier happened to be `new` could not exist and the two do not compete.
  { name: 'rule-new', pattern: '/administration/rules/new', area: 'administration' },
  { name: 'rule', pattern: '/administration/rules/:id', area: 'administration' },
  { name: 'runs', pattern: '/administration/runs', area: 'administration' },
  { name: 'webhooks', pattern: '/administration/webhooks', area: 'administration' },
  // A webhook as its record page, with its deliveries (page-system §9.3).
  { name: 'webhook', pattern: '/administration/webhooks/:id', area: 'administration' },
  { name: 'quotas', pattern: '/administration/quotas', area: 'administration' },
  // The suite's modules, switched for the workspace (UC-INS-21).
  { name: 'modules', pattern: '/administration/modules', area: 'administration' },
  // The workspace's entry types, where the workflows module is on (UC-FLW-01 check 1).
  { name: 'entry-types', pattern: '/administration/types', area: 'administration' },
  // A type opens as its record page, with its form (page-system §9.1).
  { name: 'entry-type', pattern: '/administration/types/:key', area: 'administration' },
  // The workspace's levels in rank order, where Workflows' Own levels is in use (UC-WRK-47 check 2).
  { name: 'levels', pattern: '/administration/levels', area: 'administration' },
  { name: 'link-types', pattern: '/administration/link-types', area: 'administration' },
  // The time policy and the kinds of work, where the time module is on (UC-TIM-03 check 4).
  { name: 'time-settings', pattern: '/administration/time', area: 'administration' },
  // What holds for whiteboards in the workspace: the switch, the history, the templates, the limits.
  { name: 'whiteboard-settings', pattern: '/administration/whiteboards', area: 'administration' },
  // The service desk's calendars, SLA policies, canned replies and report (M5, UC-SVC-01, 02, 06).
  { name: 'service-desk', pattern: '/administration/service-desk', area: 'administration' },
  { name: 'cmdb', pattern: '/administration/configuration-items', area: 'administration' },
  { name: 'changes', pattern: '/administration/changes', area: 'administration' },
  // A configuration version as its record page, with what it changed (page-system §9.3).
  { name: 'change', pattern: '/administration/changes/:version', area: 'administration' },
  // The workflow designer, where the workflows module is on (UC-FLW-02 check 2).
  { name: 'workflows', pattern: '/administration/workflows', area: 'administration' },
  // Each workflow at its own address, the editor's list beside it (page-system §7.4).
  { name: 'workflow', pattern: '/administration/workflows/:key', area: 'administration' },
  // The private hubs, without their names (UC-ID-16 check 3).
  { name: 'private-hubs', pattern: '/administration/private-hubs', area: 'administration' },
  { name: 'backup', pattern: '/administration/backup', area: 'administration' },
  // One section per address (page-system PS-9), and a target as its record page with its archives;
  // the target before the section, so that `targets/…` is never read as a section.
  { name: 'backup-target', pattern: '/administration/backup/targets/:id', area: 'administration' },
  { name: 'backup-section', pattern: '/administration/backup/:section', area: 'administration' },
  { name: 'retention', pattern: '/administration/retention', area: 'administration' },
  { name: 'retention-section', pattern: '/administration/retention/:section', area: 'administration' },
  { name: 'restore', pattern: '/administration/restore', area: 'administration' },
  { name: 'audit', pattern: '/administration/audit', area: 'administration' },
  { name: 'privacy', pattern: '/administration/privacy', area: 'administration' },
  // A privacy case as its record page (page-system §9.3).
  { name: 'privacy-case', pattern: '/administration/privacy/:id', area: 'administration' },
  // Kept as an address that moved (`movedTo`): the providers are a tab of the sign-in screen now.
  { name: 'identity-provider', pattern: '/administration/identity-provider', area: 'administration' },
  // How people sign in: the rules, what the installation locked, and the one action that asks
  // everybody for a new password. Beside the provider rather than inside the workspace screen,
  // because ADR-0065 decision 3 is one screen per question and this is a question of its own.
  { name: 'sign-in-settings', pattern: '/administration/sign-in', area: 'administration' },
  // One section per address (page-system PS-9), and a sign-in provider as its record page.
  { name: 'sign-in-provider', pattern: '/administration/sign-in/providers/:id', area: 'administration' },
  { name: 'sign-in-section', pattern: '/administration/sign-in/:section', area: 'administration' },
  // The links the sign-in footer shows: the same rule, but nothing about how somebody signs in.
  { name: 'legal', pattern: '/administration/legal', area: 'administration' },
  // The AI provider and the consent that lets it be used: where a workspace's content may
  // be sent is administration, exactly as the sign-in provider above it is.
  { name: 'ai', pattern: '/administration/ai', area: 'administration' },
  { name: 'ai-section', pattern: '/administration/ai/:section', area: 'administration' },
  // The governed agents, their models, held acts and metering, where the agents module is on (M9).
  { name: 'agents', pattern: '/administration/agents', area: 'administration' },
  // No parameter, and that is the point: `/search` is a `POST` because a search term is content
  // and a query string travels through access logs, proxies and browser history. A route that
  // carried the term would undo that in the address bar (security.md §9, ADR-0018).
  { name: 'search', pattern: '/search' },
  // Where things arrive before they are work. End-user, because deciding what an arrival becomes
  // is the work rather than the administration of it. The workspace's own: drawn for somebody who
  // reads the workspace itself, and inside it each control only for the permission it needs.
  { name: 'jumble', pattern: '/jumble' },
  // The phone's Browse stack (the navigation concept §9): the workspace level, a hub's, its queues
  // and its contents (`?under=` a page) as steps with addresses of their own, so the system's back
  // goes one level up. From `medium` up each opens the place the sidebar draws (`phone.ts`).
  { name: 'browse', pattern: '/browse' },
  { name: 'browse-hub', pattern: '/browse/hubs/:id' },
  { name: 'browse-queues', pattern: '/browse/hubs/:id/queues' },
  { name: 'browse-contents', pattern: '/browse/hubs/:id/contents' },
  // The areas as Browse steps of their own (the navigation concept §9): the administration's, Your
  // settings' and the installation's groups, each in its area so who reaches it stays the area's.
  { name: 'browse-administration', pattern: '/administration/browse', area: 'administration' },
  { name: 'browse-profile', pattern: '/profile/browse', area: 'profile' },
  { name: 'browse-instance', pattern: '/instance/browse', area: 'instance' },
  // The reader's time (M7): their week, the weeks waiting for their decision, and the report, as
  // tabs (`?tab=`). End-user: recording one's own time is the work, not its administration.
  { name: 'time', pattern: '/time' },
  // The time's last tab, a section at its own address as the desk's (page-system PS-9).
  { name: 'time-home-settings', pattern: '/time/settings' },
  { name: 'time-home-settings-section', pattern: '/time/settings/:section' },
  // Goals, portfolios and dashboards (M8): a period's goals, the portfolios and the dashboards as
  // tabs (`?tab=`, `?period=`, `?hub=`), and one of each by itself.
  // The products' workspace-wide homes (user-experience.md §2.2): one door per product, across the
  // hubs the reader may read. End-user, so the installed clients carry them.
  { name: 'plans-home', pattern: '/plans' },
  { name: 'pages-home', pattern: '/pages' },
  { name: 'posts-home', pattern: '/posts' },
  { name: 'whiteboards-home', pattern: '/whiteboards' },
  { name: 'desk-home', pattern: '/desk' },
  // The desk's home's other views (§7.4): the desks across hubs and the desk's settings.
  { name: 'desk-desks', pattern: '/desk/desks' },
  { name: 'desk-reports', pattern: '/desk/reports' },
  { name: 'desk-settings', pattern: '/desk/settings' },
  { name: 'desk-settings-section', pattern: '/desk/settings/:section' },
  { name: 'assets-home', pattern: '/assets' },
  // The assets' classes and sources, the workspace's (§8.2), each a tab of the home.
  { name: 'assets-classes', pattern: '/assets/classes' },
  { name: 'assets-class', pattern: '/assets/classes/:key' },
  { name: 'assets-sources', pattern: '/assets/sources' },
  { name: 'assets-settings', pattern: '/assets/settings' },
  { name: 'assets-settings-section', pattern: '/assets/settings/:section' },
  { name: 'agents-home', pattern: '/agents' },
  // The agents' last tab, a section at its own address; before `agent`, which would take it for an id.
  { name: 'agents-settings', pattern: '/agents/settings' },
  { name: 'agents-settings-section', pattern: '/agents/settings/:section' },
  // An agent as its record page: its ledger, jobs and evaluation (page-system §9.5).
  { name: 'agent', pattern: '/agents/:id' },
  { name: 'goals', pattern: '/goals' },
  { name: 'goal-results', pattern: '/goals/:id/results' },
  { name: 'goal', pattern: '/goals/:id' },
  { name: 'portfolio', pattern: '/portfolios/:id' },
  // A portfolio's roadmap (M2): a lane per hub, a bar per top-level entry.
  { name: 'portfolio-roadmap', pattern: '/portfolios/:id/roadmap' },
  // Insight (UC-WRK-50 check 15): the workspace's dashboards; one opens by itself.
  { name: 'insight', pattern: '/insight' },
  { name: 'dashboard', pattern: '/dashboards/:id' },
  { name: 'trash', pattern: '/trash' },
  { name: 'archive', pattern: '/archive' },
  // The address the board's cards and the search results link to. An entry is
  // a thing with its own history, so it is a screen rather than a row somewhere.
  { name: 'item', pattern: '/items/:id' },
  // *Create hub* is a page (ADR-0111), before `hub` so that `new` is never read as a hub's id.
  { name: 'hub-new', pattern: '/hubs/new' },
  { name: 'hub', pattern: '/hubs/:id' },
  // A hub's space and one of its pages (M3). A page's own address names only the page: it is linked
  // from a mention, a search hit or a backlink, which know the page and not its hub.
  { name: 'hub-pages', pattern: '/hubs/:id/pages' },
  { name: 'page', pattern: '/pages/:id' },
  // A hub's posts, one of them to read, and one to write (UC-DOC-17, UC-DOC-18); a mail links the second.
  { name: 'hub-posts', pattern: '/hubs/:id/posts' },
  { name: 'post-write', pattern: '/posts/:id/write' },
  { name: 'post', pattern: '/posts/:id' },
  // The reader's own notes and the pages shared with them (UC-DOC-07, UC-DOC-08).
  { name: 'notes', pattern: '/notes' },
  // The approvals waiting for the reader's yes (UC-SVC-09). End-user: deciding is the work.
  { name: 'approvals', pattern: '/approvals' },
  // The requester portal (M5): a service's catalogue, the reader's own requests and the articles
  // the service publishes - the same app, its own route area by address (NG-second-app).
  { name: 'portal-request', pattern: '/portal/requests/:id' },
  { name: 'portal-article', pattern: '/portal/:id/articles/:pageId' },
  // The portal's own tabs (PO-2, PO-3, PO-4) and every department one may ask (PO-1).
  { name: 'portal-requests', pattern: '/portal/:id/requests' },
  { name: 'portal-approvals', pattern: '/portal/:id/approvals' },
  { name: 'portal-knowledge', pattern: '/portal/:id/knowledge' },
  { name: 'portal', pattern: '/portal/:id' },
  { name: 'portal-directory', pattern: '/portals' },
  // A hub's whiteboards and one of them (M4), addressed as a page is.
  { name: 'hub-whiteboards', pattern: '/hubs/:id/whiteboards' },
  // A hub's desk (user-experience.md §2.4): the handler's queues across its desk collections.
  { name: 'hub-desk', pattern: '/hubs/:id/desk' },
  { name: 'whiteboard', pattern: '/whiteboards/:id' },
  // A hub's pages and boards as one table with search and sort: *All contents* (§2.4 part 4).
  { name: 'hub-contents', pattern: '/hubs/:id/contents' },
  // A hub's or a collection's plan (M2): the schedule as a Gantt chart and as a table.
  { name: 'hub-plan', pattern: '/hubs/:id/plan' },
  // The tool *Plan*'s other tabs (the navigation concept §2.4): the hub's releases, the running
  // sprints of its collections.
  // The plan's table and its dependencies are tabs of the tool's one view bar (the navigation concept §3).
  { name: 'hub-plan-table', pattern: '/hubs/:id/plan/table' },
  { name: 'hub-plan-dependencies', pattern: '/hubs/:id/plan/dependencies' },
  { name: 'hub-plan-releases', pattern: '/hubs/:id/plan/releases' },
  { name: 'hub-plan-sprints', pattern: '/hubs/:id/plan/sprints' },
  // Moved (`movedTo`): a collection's plan is its *Timeline* view.
  { name: 'collection-plan', pattern: '/collections/:id/plan' },
  { name: 'collection-timeline', pattern: '/collections/:id/timeline' },
  // A collection's sprints (M2): the sprints, the backlog, the burndown and the velocity.
  { name: 'collection-sprints', pattern: '/collections/:id/sprints' },
  { name: 'collection-sprint', pattern: '/collections/:id/sprint' },
  // The backlog of a collection that runs sprints, a view of its bar beside the sprint (§3).
  { name: 'collection-backlog', pattern: '/collections/:id/backlog' },
  // A hub's releases (M2): the releases, their entries and their notes.
  { name: 'hub-releases', pattern: '/hubs/:id/releases' },
  // A hub's or a collection's estimates against the time recorded (M7, UC-TIM-04 check 6).
  { name: 'hub-actuals', pattern: '/hubs/:id/actuals' },
  { name: 'collection-actuals', pattern: '/collections/:id/actuals' },
  // The tool *Time* (actuals, workload, budget) and a collection's *Time* view.
  { name: 'hub-time', pattern: '/hubs/:id/time' },
  { name: 'hub-time-workload', pattern: '/hubs/:id/time/workload' },
  { name: 'hub-time-budget', pattern: '/hubs/:id/time/budget' },
  { name: 'collection-time', pattern: '/collections/:id/time' },
  // The tool *Goals*, the hub's goals, and the tool *Insight*, its dashboards; the dashboards' former
  // address under Goals is kept for its links.
  { name: 'hub-goals', pattern: '/hubs/:id/goals' },
  { name: 'hub-goals-dashboards', pattern: '/hubs/:id/goals/dashboards' },
  { name: 'hub-insight', pattern: '/hubs/:id/insight' },
  // Who has room in a hub or a collection, people by weeks (M7, UC-TIM-06 check 7).
  { name: 'hub-workload', pattern: '/hubs/:id/workload' },
  { name: 'collection-workload', pattern: '/collections/:id/workload' },
  // A hub's assets (M6) by section, and one configuration item, addressed by itself because an
  // impact, a duplicate or a health problem links it without its hub.
  { name: 'hub-assets', pattern: '/hubs/:id/assets' },
  { name: 'hub-assets-section', pattern: '/hubs/:id/assets/:section' },
  // The tool *Inventory*, which took the former tab's role and its sections.
  { name: 'hub-inventory', pattern: '/hubs/:id/inventory' },
  { name: 'hub-inventory-section', pattern: '/hubs/:id/inventory/:section' },
  { name: 'ci', pattern: '/cis/:id' },
  { name: 'collection', pattern: '/collections/:id' },
  // A place's settings, a section each (design-system.md §11.8): an address, so a section is
  // linked, reloaded and gone back to like any page. The bare path opens the first section.
  { name: 'hub-settings', pattern: '/hubs/:id/settings' },
  { name: 'hub-settings-section', pattern: '/hubs/:id/settings/:section' },
  { name: 'collection-settings', pattern: '/collections/:id/settings' },
  { name: 'collection-settings-section', pattern: '/collections/:id/settings/:section' },
  // The level above the workspaces (ADR-0070 §5). Its own area, excluded from the shells as
  // administration is: an administrator runs a workspace and an operator runs the installation, and
  // a shell that shipped one because it shipped the other would ship the control plane by accident.
  //
  // Not reachable without a raised session - which is the server's rule and not this table's: every
  // screen here reads a route behind `admin:tenants`, and a reader without the scope meets the
  // refusal rather than a list that is quietly empty.
  { name: 'instance', pattern: '/instance', area: 'instance' },
  { name: 'instance-workspaces', pattern: '/instance/workspaces', area: 'instance' },
  // `new` before `:id`: creating a workspace is a page of its own (page-system §9.4).
  { name: 'instance-workspace-new', pattern: '/instance/workspaces/new', area: 'instance' },
  { name: 'instance-workspace', pattern: '/instance/workspaces/:id', area: 'instance' },
  { name: 'instance-plans', pattern: '/instance/plans', area: 'instance' },
  { name: 'instance-plan', pattern: '/instance/plans/:name', area: 'instance' },
  { name: 'instance-settings', pattern: '/instance/settings', area: 'instance' },
  { name: 'instance-settings-section', pattern: '/instance/settings/:section', area: 'instance' },
  { name: 'instance-providers', pattern: '/instance/providers', area: 'instance' },
  { name: 'instance-ai', pattern: '/instance/ai', area: 'instance' },
  { name: 'instance-targets', pattern: '/instance/backup-targets', area: 'instance' },
  { name: 'instance-platform', pattern: '/instance/platform', area: 'instance' },
  { name: 'instance-encryption', pattern: '/instance/encryption', area: 'instance' },
  { name: 'instance-operators', pattern: '/instance/operators', area: 'instance' },
  { name: 'instance-journal', pattern: '/instance/journal', area: 'instance' },
  { name: 'instance-dead-letters', pattern: '/instance/dead-letters', area: 'instance' },
  { name: 'instance-usage', pattern: '/instance/usage', area: 'instance' },
  { name: 'instance-templates', pattern: '/instance/templates', area: 'instance' },
  { name: 'instance-file', pattern: '/instance/configuration-file', area: 'instance' },
];

/** Where the area's own screens live. One prefix, so the test and the table cannot disagree. */
export const ADMINISTRATION_PREFIX = '/administration';

/**
 * Addresses whose screen became a tab of another, by route name: each answers by replacing itself
 * with where its screen now is, so a bookmark or a link in a mail keeps working and the back button
 * does not return to the address that sent the reader on. A move of a place's screen takes the
 * place's own parameters along.
 */
type Params = Readonly<Record<string, string | undefined>>;
const MOVED: Readonly<Record<string, (params: Params, query: Params) => string | undefined>> = {
  'identity-provider': () => '/administration/sign-in/ways',
  presets: () => '/administration/templates',
  groups: () => '/administration/people?tab=groups',
  permissions: () => '/administration/people?tab=permissions',
  'service-accounts': () => '/administration/machines',
  apps: () => '/administration/machines?tab=apps',
  // A product's settings are its home's last tab (user-experience.md §8.2).
  'service-desk': () => '/desk/settings',
  cmdb: () => '/assets/settings',
  'time-settings': (_params, query) => `/time/settings${query['section'] ? `/${query['section']}` : ''}`,
  // The time's and the agents' settings were `?tab=settings&section=`; `models` and `metering` were tabs once.
  time: (_params, query) => (query['tab'] === 'settings' ? `/time/settings${query['section'] ? `/${query['section']}` : ''}` : undefined),
  'agents-home': (_params, query) => {
    const tab = query['tab'];
    if (tab === 'models' || tab === 'metering') return `/agents/settings/${tab}`;
    return tab === 'settings' ? `/agents/settings${query['section'] ? `/${query['section']}` : ''}` : undefined;
  },
  // A product's settings section is an address of its own; the report is the desk's *Reports*, the
  // classes and the sources are the assets' tabs again (the navigation concept §4).
  'desk-settings': (_params, query) => (query['section'] === 'report' ? '/desk/reports' : query['section'] ? `/desk/settings/${query['section']}` : undefined),
  'assets-settings': (_params, query) =>
    query['section'] === 'classes' || query['section'] === 'sources' ? `/assets/${query['section']}` : query['section'] ? `/assets/settings/${query['section']}` : undefined,
  agents: (_params, query) => `/agents/settings${query['section'] ? `/${query['section']}` : ''}`,
  // The hub's former tabs are its tools' pages and *All contents* (the navigation concept §8).
  'hub-releases': (params) => `/hubs/${params['id']}/plan/releases`,
  // The plan's former `?view=` is a tab of its own; what had no dates is the schedule's fold.
  'hub-plan': (params, query) =>
    query['view'] === 'table' || query['view'] === 'dependencies' ? `/hubs/${params['id']}/plan/${query['view']}` : query['view'] ? `/hubs/${params['id']}/plan` : undefined,
  'hub-assets': (params, query) => `/hubs/${params['id']}/inventory${query['new'] ? `?new=${query['new']}` : ''}`,
  'hub-assets-section': (params) => `/hubs/${params['id']}/inventory/${params['section']}`,
  'hub-actuals': (params) => `/hubs/${params['id']}/time`,
  'hub-workload': (params) => `/hubs/${params['id']}/time/workload`,
  'hub-whiteboards': (params, query) => `/hubs/${params['id']}/contents?kind=whiteboards${query['new'] ? '&new=1' : ''}`,
  // The dashboards left Goals for Insight (UC-WRK-50 check 15).
  goals: (_params, query) =>
    query['tab'] === 'dashboards' ? (query['hub'] ? `/hubs/${query['hub']}/insight` : '/insight') : query['hub'] ? `/hubs/${query['hub']}/goals` : undefined,
  'hub-goals-dashboards': (params) => `/hubs/${params['id']}/insight`,
  // A collection's *Plan* is its *Timeline* view, its sprints its *Sprint* view, its actuals its *Time* view.
  'collection-plan': (params) => `/collections/${params['id']}/timeline`,
  'collection-sprints': (params, query) => `/collections/${params['id']}/sprint${query['new'] ? '?new=1' : ''}`,
  'collection-actuals': (params) => `/collections/${params['id']}/time`,
};

/** The moves of a whole screen, whose old query still means the same at the new address. */
const KEEPS_QUERY: ReadonlySet<string> = new Set(['identity-provider', 'presets', 'groups', 'permissions', 'service-accounts', 'apps', 'service-desk', 'cmdb']);

/** Whether a moved address carries its own query along (`movedWith`). */
export const keepsQuery = (name: string | null): boolean => name !== null && KEEPS_QUERY.has(name);

/** Where an address that moved now is, or nothing for one that did not. */
export function movedTo(name: string | null, params: Params = {}, query: Params = {}): string | undefined {
  return name === null ? undefined : MOVED[name]?.(params, query);
}

/**
 * Where a moved address goes, its own query kept where the new address does not set the same
 * name: `/administration/presets?template=itil` still opens that template.
 */
export function movedWith(target: string, query: Readonly<Record<string, string>>): string {
  const [path, own = ''] = target.split('?');
  const params = new URLSearchParams(own);
  for (const [name, value] of Object.entries(query)) if (!params.has(name)) params.set(name, value);
  const kept = params.toString();
  return kept === '' ? (path ?? target) : `${path}?${kept}`;
}

/** The instance area's own prefix, for the same reason (ADR-0070 §5). */
export const INSTANCE_PREFIX = '/instance';

/** The routes that draw a hub or a collection: the place itself, and its settings (`ContainerView`). */
export const PLACE_ROUTES: readonly string[] = ['hub', 'collection', 'hub-settings', 'hub-settings-section', 'collection-settings', 'collection-settings-section'];

/** Whether a route is a place's settings, with or without its section named. */
export const isSettingsRoute = (name: string | null): boolean => name !== null && /-settings(-section)?$/u.test(name);

/**
 * What `/collections/:id?item=:itemId` means at a width (ADR-0061 decision 4): from `large` up,
 * the collection with the entry open in the detail pane beside its list; below `large`, the
 * entry's own page - the address the client redirects to, replacing the one it was given, so
 * the back button goes to where the reader came from. `/items/:id` is the entry's address on
 * every width and is not touched by this. Pure, so the redirect has a test without a browser.
 */
export type PaneResolution =
  | { readonly kind: 'pane'; readonly collectionId: string; readonly itemId: string }
  | { readonly kind: 'redirect'; readonly path: string }
  | { readonly kind: 'none' };

export function paneFor(
  route: { readonly name: string | null; readonly params: Readonly<Record<string, string>>; readonly query: Readonly<Record<string, string>> },
  options: { readonly isLarge: boolean },
): PaneResolution {
  const itemId = route.query['item'];
  const collectionId = route.params['id'];
  if ((route.name !== 'collection' && route.name !== 'collection-timeline') || !itemId || !collectionId) return { kind: 'none' };
  if (!options.isLarge) return { kind: 'redirect', path: `/items/${encodeURIComponent(itemId)}` };
  return { kind: 'pane', collectionId, itemId };
}
