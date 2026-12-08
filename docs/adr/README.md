# Architecture Decision Records (ADR)

An ADR records **why and when** a decision was taken. The rule itself lives in a subject document
(`docs/architecture/`, `docs/design/`), and each ADR names it in its `**Rule lives in:**` line —
read that section for what holds today ([ADR-0081](./ADR-0081-how-work-is-organised.md)).

## When a decision gets an ADR

A decision gets an ADR when one of three holds
([ADR-0106](./ADR-0106-an-independent-review-and-the-owner-on-the-loop.md)):

1. A later worker who sees only the rule would be tempted to undo it.
2. It is hard to reverse: the data model, a protocol, the contract, the licence, a dependency.
3. It is on the owner's list ([AGENTS.md](../../AGENTS.md), "What you do not decide yourself").

Anything else is process tuning — a threshold, a wording, the order of steps. It is recorded where
the rule lives, with its date, and gets no ADR.

## How an ADR is kept

- One file per decision, short: context, decision, consequences, and the `Rule lives in` line in
  its header, under the status. `make gate-docs` refuses an ADR without that line and a link in it
  that does not resolve; that the named section still holds the rule is checked by reading.
- Not edited once accepted, apart from its status line, its `Rule lives in` line and a link whose
  target moved. No amendments: a change is a new ADR plus the change in the subject document, in
  the same pull request, and the new one says what it supersedes. A few older ADRs carry amendments
  from before this rule. `make gate-pr` refuses any other change to an ADR that is no longer
  proposed.
- Take the number from all remote branches right before writing the file, not from this folder:
  unmerged branches hold numbers too.
- An ADR accepted before anything implements it gets a task in a milestone, in the pull request that
  accepts it, and an open point in its subject document; a decision no task owns stays unbuilt.
- Every new ADR is named to the owner. When the code that implements a proposed ADR merges, the
  same pull request moves it to `accepted` here and in its header.

- A section an ADR cites that does not exist is not corrected in the ADR: the errata table below
  names the section it means. `make gate-docs` refuses a section citation in an ADR that resolves
  neither in the cited document nor through a row of the table.

## Errata

| ADR | Cites | Means |
|---|---|---|
| ADR-0025 | versioning-release.md §8 | versioning-release.md §2 |

Status: `proposed` · `accepted` · `rejected` · `deprecated` · `superseded`

| ADR | Title | Status | Concerns |
|---|---|---|---|
| [0001](./ADR-0001-hexagonal-architecture.md) | Hexagonal architecture following the in-house template | accepted | Structure |
| [0002](./ADR-0002-modular-monolith.md) | A modular monolith with a separately deployable automation service | accepted | System boundaries |
| [0003](./ADR-0003-postgresql-as-single-datastore.md) | PostgreSQL as the only mandatory datastore | accepted | Persistence, operations |
| [0004](./ADR-0004-api-first-openapi.md) | API first with OpenAPI 3.1 and code generation | accepted | Interfaces |
| [0005](./ADR-0005-authn-authz.md) | OIDC, local accounts, tokens, and RBAC | accepted | Security |
| [0006](./ADR-0006-generalized-workitem.md) | A generalised WorkItem with capability profiles | accepted (superseded in part by 0117) | Domain model |
| [0007](./ADR-0007-events-outbox-cloudevents.md) | Transactional outbox and CloudEvents | accepted | Integration |
| [0008](./ADR-0008-jobs-and-scheduling.md) | Jobs, scheduling, and leader election in PostgreSQL | accepted | Operations |
| [0009](./ADR-0009-automation-rules-cel.md) | Automation rules with CEL instead of scripting | accepted | Automation |
| [0010](./ADR-0010-multi-tenancy.md) | Multi-tenancy through a shared schema and RLS | accepted | Security, scaling |
| [0011](./ADR-0011-i18n-message-codes.md) | i18n through message codes rather than server text | accepted | i18n |
| [0012](./ADR-0012-ai-first-mcp.md) | AI first through an MCP server and an AI port | accepted | AI |
| [0013](./ADR-0013-licensing.md) | The BSL 1.1 licence model with a conversion to Apache-2.0 | superseded | Legal, product |
| [0014](./ADR-0014-single-image-multi-role.md) | One container image, several roles | accepted | Deployment |
| [0015](./ADR-0015-security-baseline.md) | Security as an enforced baseline with CI gates | accepted | Security, process |
| [0016](./ADR-0016-observability-reliability.md) | Self-diagnosis, controlled degradation, SLOs | accepted | Operations, reliability |
| [0017](./ADR-0017-audit-trail.md) | The audit trail: append-only, chained, content-free | accepted | Audit, compliance |
| [0018](./ADR-0018-privacy-by-design.md) | Data protection by design and by default | accepted | Data protection, domain |
| [0019](./ADR-0019-backup-targets.md) | Backup as an application feature with freely chosen targets | accepted | Operations, data |
| [0020](./ADR-0020-retention-policies.md) | Retention rules as data, with a grace period | accepted | Domain, data protection |
| [0021](./ADR-0021-offline-sync.md) | Offline sync: server-authoritative, per-field merging | accepted | API, domain, clients |
| [0022](./ADR-0022-github-platform.md) | GitHub as the platform, Actions as the pipeline, GHCR as the registry | accepted | Operations, process, supply chain |
| [0023](./ADR-0023-deployment-strategy.md) | Push-based deployment with approval, GitOps-ready | accepted | Operations, delivery |
| [0024](./ADR-0024-tenant-scoped-foreign-keys.md) | Tenant-scoped foreign keys | accepted | Security, persistence |
| [0025](./ADR-0025-precondition-failures.md) | The status of a failed precondition | accepted | Interfaces, API |
| [0026](./ADR-0026-query-dsl-sql-construction.md) | How the query DSL turns into SQL | accepted | Security, persistence, API |
| [0027](./ADR-0027-monorepo-structure.md) | One repository for the core, the clients, and the design system | accepted | Structure, process |
| [0028](./ADR-0028-embedded-web-ui.md) | The web UI ships inside the binary, as an adapter | accepted | Deployment, security, clients |
| [0029](./ADR-0029-design-system-tokens.md) | The design system is code, and `tokens.json` is its only origin | accepted | Design system, domain |
| [0030](./ADR-0030-svelte-frontend-framework.md) | Svelte 5 for every first-party client, and the webapp as a plain Vite SPA | accepted | Clients, structure |
| [0031](./ADR-0031-tauri-app-shell.md) | Tauri 2 shells for desktop and mobile; the PWA path is closed | accepted | Clients, deployment |
| [0032](./ADR-0032-client-capability-matrix.md) | The client capability matrix: parity by default, restrictions justified one by one | accepted | Clients, product |
| [0033](./ADR-0033-shared-client-architecture.md) | One product UI, three targets: the shared client architecture | accepted | Clients, structure, offline |
| [0034](./ADR-0034-language-dependent-search.md) | The language-dependent search document | accepted | Search, i18n, persistence |
| [0035](./ADR-0035-one-product-version.md) | One product version for the server and every first-party client | accepted | Release, versioning, clients |
| [0036](./ADR-0036-oidc-token-verification.md) | The OIDC token verification library: go-oidc, confined to one adapter | accepted | Security, identity, supply chain |
| [0037](./ADR-0037-component-workbench.md) | The component workbench is ours, and it renders every story through the rules | accepted | Design system, clients, tooling |
| [0038](./ADR-0038-workbench-published.md) | The workbench is published at workbench.hubtask.eu | accepted | Design system, deployment |
| [0039](./ADR-0039-overlay-positioning.md) | Overlays are positioned by CSS, with one fallback we own | accepted | Design system, clients, supply chain |
| [0040](./ADR-0040-no-imap-intake.md) | No IMAP intake: the webhook door is the mail door | superseded | Automation, mail, supply chain |
| [0041](./ADR-0041-icon-set.md) | Lucide, cut down to a declared subset, behind one `Icon` | accepted (amended by 0114) | Design system, supply chain |
| [0042](./ADR-0042-nats-client.md) | The NATS client library: nats.go, confined to one adapter | accepted | Events, integration, supply chain |
| [0043](./ADR-0043-theme-per-device.md) | The theme is a property of the device, not of the account | accepted | Clients, design system, contract |
| [0044](./ADR-0044-browser-support-row.md) | Which browsers a Hubtask client is required to work in | accepted | Clients, design system, support scope |
| [0045](./ADR-0045-master-key-in-the-environment.md) | The master key stays in the environment | accepted | Security, operations, crypto |
| [0046](./ADR-0046-production-on-a-platform-namespace.md) | Production runs in a platform namespace, and the platform's operator does PITR | accepted | Deployment, operations, backup |
| [0047](./ADR-0047-media-origin-in-the-interface-policy.md) | The interface's policy names the installation's media origin | accepted | Security, clients, storage |
| [0048](./ADR-0048-browser-job-driver.md) | The browser job's driver: Playwright, pinned, in one workflow job | accepted | Clients, tooling, supply chain |
| [0049](./ADR-0049-ai-provider-surface.md) | The AI provider surface: two adapters, no dependency, prompts as files | accepted | AI, supply chain, ports |
| [0050](./ADR-0050-pgvector-as-a-capability.md) | pgvector is a capability, not a requirement | accepted | Search, persistence, deployment |
| [0051](./ADR-0051-mcp-resources-are-catalogue-reads.md) | An MCP resource is a catalogue read with a URI for an argument | accepted | Agent interface, MCP |
| [0052](./ADR-0052-managed-postgresql-support.md) | Managed PostgreSQL is supported, and migration 0002 is corrected to allow it | accepted | Persistence, deployment, multi-tenancy |
| [0053](./ADR-0053-totp-qr-code.md) | The TOTP QR code: a dependency, an encoder, or neither | accepted | Clients, security, supply chain |
| [0054](./ADR-0054-embedding-width.md) | An embedding narrower than the index is padded, and a wider one is refused | accepted | AI, search, persistence |
| [0055](./ADR-0055-translation-process.md) | The translation process: pull requests in a layout Weblate reads, no instance yet | accepted | i18n, process, operations |
| [0056](./ADR-0056-golang-x-text-and-idna.md) | `golang.org/x/text` and `golang.org/x/net/idna` as direct dependencies, confined to adapters | accepted | i18n, supply chain, ports |
| [0057](./ADR-0057-sdk-licence-and-extraction.md) | The SDKs: which packages, under which licence, extracted or not | accepted | licensing, ecosystem, sdk |
| [0058](./ADR-0058-connector-packages.md) | The connector packages: generated, dependency-free here, typed there | accepted | ecosystem, supply chain, automation |
| [0059](./ADR-0059-licensing-phases-and-licensing-start.md) | Licensing phases and Licensing Start | superseded | Legal, product, process |
| [0060](./ADR-0060-rule-check.md) | The check: a rule's references resolved before they fail | accepted | Automation, data model |
| [0061](./ADR-0061-page-anatomy-and-the-shell.md) | Page anatomy: one navigation, the shell wave, and status as a surface | accepted | Design system, client |
| [0062](./ADR-0062-cached-tool-binaries.md) | The pinned tools are cached as binaries, and a stamp says what a cache holds | accepted | CI, supply chain, tooling |
| [0063](./ADR-0063-navigation-and-the-working-surface.md) | The navigation, the status place, and how a screen is worked | accepted | Design system, client, product |
| [0064](./ADR-0064-the-workspace-wide-read.md) | The one read that may ask the whole workspace a narrowed question | accepted | API, domain, search |
| [0065](./ADR-0065-the-second-walk-of-the-shell.md) | Sections, and where a statement about the application lives | accepted (superseded in part by 0107, 0113) | Design system, client, product |
| [0066](./ADR-0066-search-is-one-question.md) | Search is one question, and the document holds every word form | accepted | Search, database, client |
| [0067](./ADR-0067-s3-test-fixture.md) | The S3-compatible server the tests run against is SeaweedFS, in one place | accepted | Testing, supply chain |
| [0068](./ADR-0068-sign-in-policy-and-the-password-lifetime.md) | The sign-in rule: three levels, a lock, and the password over its lifetime | accepted | Security, domain, client |
| [0069](./ADR-0069-third-party-brand-marks.md) | A third-party brand mark is content, and the button stays ours | accepted | Design system, legal, client |
| [0070](./ADR-0070-the-instance-layer.md) | The instance layer: operators, instance settings, and the elevated session | accepted | Security, multi-tenancy, operations |
| [0071](./ADR-0071-provider-admission.md) | Who a sign-in provider admits: the directory, not the text of an address | accepted | Security, identity, multi-tenancy |
| [0072](./ADR-0072-ai-at-the-installation-level.md) | AI at the installation level: an offered model, and who may bring their own | accepted | AI, multi-tenancy, data protection |
| [0073](./ADR-0073-private-hubs.md) | A private hub narrows what the workspace's roles reach | accepted (superseded in part by 0113) | Authorization, domain, data protection |
| [0074](./ADR-0074-managed-accounts.md) | Managed accounts: a sign-in name, a start password, and who may renew it | accepted | Identity, security |
| [0075](./ADR-0075-step-up-with-what-the-account-holds.md) | A step-up proves the account with whatever it holds | accepted | Identity, security |
| [0076](./ADR-0076-withdrawing-an-offered-provider.md) | Withdrawing an offered sign-in provider: a count, a notice, and a way back in | accepted | Identity, multi-tenancy |
| [0077](./ADR-0077-nobody-is-locked-out.md) | Nobody is locked out: amendments to the withdrawal of an offered provider | accepted | Identity, multi-tenancy |
| [0078](./ADR-0078-the-ways-back-in.md) | The ways back in: a second proof for a provider, a fallback for every cause, and an operator's lever | accepted | Identity, multi-tenancy |
| [0079](./ADR-0079-a-draft-is-checked-locally.md) | A draft is checked locally; CI runs when a pull request is ready | accepted (superseded in part by 0106) | CI, process, tooling |
| [0080](./ADR-0080-hubtask-is-apache-2-0.md) | Hubtask is Apache-2.0 | accepted | Legal, product, process |
| [0081](./ADR-0081-how-work-is-organised.md) | How work on Hubtask is organised | accepted | Process |
| [0082](./ADR-0082-integration-in-production-shape.md) | The integration environment runs its database in production's shape | accepted | Operations |
| [0083](./ADR-0083-a-merge-without-catching-up.md) | A pull request merges without catching up with `main` | accepted | CI, process |
| [0084](./ADR-0084-the-first-majors-shells-cost-nothing-to-ship.md) | The first major's shells cost nothing to ship | accepted (amended by 0097) | Clients, release |
| [0085](./ADR-0085-passkeys-verified-in-house.md) | Passkeys, verified in-house | accepted | Identity, security |
| [0086](./ADR-0086-plans-a-level-for-providers.md) | Plans, a level for providers | accepted | Tenancy, administration |
| [0087](./ADR-0087-levels-and-a-livelier-product.md) | Levels, and a livelier product | accepted | Work, design |
| [0088](./ADR-0088-a-long-press-opens-the-entry-menu.md) | A long press opens the entry menu | accepted | Design |
| [0089](./ADR-0089-check-once-where-it-is-cheap.md) | Check once, where it is cheap; the worker checks its own premises | accepted (superseded in part by 0106) | Process |
| [0090](./ADR-0090-concept-mode-findings-fixed-where-found-proof-by-tests.md) | Concept mode, findings fixed where found, proof by tests | accepted (superseded in part by 0106) | Process |
| [0091](./ADR-0091-hubtask-as-one-system.md) | Hubtask as one system | accepted | Design |
| [0092](./ADR-0092-mail-addresses-for-every-place.md) | Mail addresses for every place, on the operator's receiving domain | superseded | Jumble, security |
| [0093](./ADR-0093-voice-assistants-through-a-skill-of-our-own.md) | Voice assistants through a skill of our own | accepted | Work, identity |
| [0094](./ADR-0094-one-mail-intake-routed-by-handles-and-ticket-keys.md) | One mail intake, routed by handles and ticket keys | accepted | Jumble, mail, security |
| [0095](./ADR-0095-a-workspaces-address-resolves-through-its-hosts.md) | A workspace's address resolves through its hosts | proposed | Tenancy, identity, security |
| [0096](./ADR-0096-the-installed-apps-sign-in-through-the-system-browser.md) | The installed apps sign in through the system browser | accepted | Identity, clients |
| [0097](./ADR-0097-android-stays-current-by-a-notice.md) | Android stays current by a notice | accepted | Clients, release |
| [0098](./ADR-0098-the-suite-and-its-foundation.md) | The suite and its foundation | accepted | Product, domain, process |
| [0099](./ADR-0099-saml-and-ldap-behind-one-adapter-each.md) | SAML and LDAP behind one adapter each | accepted | Identity, dependencies |
| [0100](./ADR-0100-a-hub-level-in-the-navigation-and-one-content-tree.md) | A hub level in the navigation, and one content tree | accepted (superseded in part by 0117) | Design, navigation |
| [0101](./ADR-0101-one-page-system.md) | One page system: page kinds, two levels, the dialog ladder | accepted | Design system, clients, API |
| [0102](./ADR-0102-one-query-language.md) | One query language: the Hubtask query, two spellings onto the filter tree | accepted | Domain, API, clients |
| [0103](./ADR-0103-a-board-keeps-one-source-of-done.md) | A board maps its columns to statuses and keeps one source of done | accepted | Domain, application, clients |
| [0104](./ADR-0104-wopi-host-and-file-viewer.md) | A WOPI host for a document server, and one file viewer | accepted | Security, application, adapters, web client |
| [0105](./ADR-0105-one-object-shape-and-product-colours.md) | One object shape, and product colours that identify | accepted | Design system, clients |
| [0106](./ADR-0106-an-independent-review-and-the-owner-on-the-loop.md) | An independent review, a design brief, and the owner on the loop | accepted | Process, documentation, contributors |
| [0107](./ADR-0107-the-application-does-not-state-its-maturity-stage.md) | The application does not state its maturity stage | accepted | Release, clients |
| [0108](./ADR-0108-a-module-switch-and-a-board-comment-are-change-records.md) | A module switch and a board comment are change records | accepted | Synchronisation, clients |
| [0109](./ADR-0109-a-product-switched-on-at-the-workspace-is-offered-to-hubs.md) | A product switched on at the workspace is offered to hubs, not switched on in them | accepted | Domain, application, API |
| [0110](./ADR-0110-one-multi-select-two-presentations.md) | One multi-select, two presentations | accepted | Design system, clients |
| [0111](./ADR-0111-creating-a-hub-is-a-page.md) | Creating a hub is a page | accepted | Clients, design system |
| [0112](./ADR-0112-a-workspace-shows-its-own-name-and-logo.md) | A workspace shows its own name and logo | accepted | Identity, media, API |
| [0113](./ADR-0113-an-emergency-notice-is-told-once-and-confirmed.md) | An emergency notice is told once and confirmed, not drawn as a banner | accepted | Identity, design system, clients |
| [0114](./ADR-0114-icons-carry-our-own-names.md) | Icons carry our own names, with the source's name beside them | accepted | Design system, supply chain |
| [0115](./ADR-0115-help-text-in-five-tiers.md) | Help text in five tiers, the why on demand | accepted | Design system, clients |
| [0116](./ADR-0116-a-surface-with-a-tip-is-placed-by-measurement.md) | A surface with a tip is placed by measurement | accepted | Design system, clients |
| [0117](./ADR-0117-levels-over-three-shapes-and-products-with-options.md) | Levels over three shapes, and products with options | accepted | Domain model, API, products |
| [0118](./ADR-0118-a-whiteboard-is-saved-whole-within-limits-by-one-client.md) | A whiteboard is saved whole, within limits, by one client, and names its version | accepted | Whiteboard, API, synchronisation |
