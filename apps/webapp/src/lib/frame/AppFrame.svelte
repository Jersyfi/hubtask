<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // What every view sits inside: the shell wave drawn from the five widths (ADR-0061), the marks
  // the application owes the reader about itself, and the region the view is rendered into.
  //
  // One navigation, three drawings. `lib/navigation.ts` is the list; this frame draws it as a
  // `SideNav` pinned beside the content from `expanded` (collapsible to a rail), as the same
  // `SideNav` in a `NavDrawer` behind ☰ below it, and as a `BottomBar` on `compact`, where the
  // drawer then holds the `tree` and `keeping` bands only (design-system.md §11.3). The account
  // group is behind the avatar from `medium` (with the name from `large`) and behind "You" in the
  // bottom bar below it. The bar carries no page action. It does carry *Capture* from `medium` up
  // (on `compact` the bottom bar's ＋), which is no page's action but the product's, and it does
  // carry the entry to search from `medium` up (ADR-0063 decision 4), and that is why `primary()`
  // is asked for the list *without* Search there: one visible entry to it on every width - the
  // field up here, or the destination in the bottom bar on `compact`, never both.
  //
  // Two things it deliberately does not do. It knows nothing about a Tauri shell — every platform
  // difference goes through `src/lib/platform/` (ADR-0033), and there is no `isTauri` anywhere in
  // this tree. And it holds no data of its own: the manifest is read once in
  // `lib/data/capabilities.svelte.ts`, and a view reads what it needs through the engine.

  import type { Snippet } from 'svelte';
  import { untrack } from 'svelte';

  import { AppBar, Banner, BottomBar, Button, Icon, IconButton, Logo, Menu, NavDrawer, ResizeHandle, VisuallyHidden, createPeek, peekDelayOf, providePageBar, type PageBack } from '@hubtask/design-system/components';

  import AccountMenu from './AccountMenu.svelte';
  import AppWorkspaces from './AppWorkspaces.svelte';
  import SwitchWorkspace from './SwitchWorkspace.svelte';
  import AreaNav from './AreaNav.svelte';
  import CreateMenu from '../create/CreateMenu.svelte';
  import { create } from '../create/create.svelte.ts';
  import Palette from '../palette/Palette.svelte';
  import { newMarks } from '../product/newmark.svelte.ts';
  import { palette } from '../palette/palette.svelte.ts';
  import CaptureDialog from '../capture/CaptureDialog.svelte';
  import FileViewer from '../files/FileViewer.svelte';
  import { capture } from '../capture/capture.svelte.ts';
  import { jumbleWritable, liveCollections, mayCaptureHere, openLevels, openRoles } from '../capture/places.svelte.ts';
  import { listenForShortcuts } from './keys.ts';
  import { stars } from '../data/stars.svelte.ts';
  import { levelRows } from '../data/levelrows.svelte.ts';
  import HelpDialog from './HelpDialog.svelte';
  import { help } from './help.svelte.ts';
  import UnsentChangesDialog from './UnsentChangesDialog.svelte';
  import AskDialog from '../ask/AskDialog.svelte';
  import { offersAsk } from '../ask/answer.ts';
  import NoticeMark from './NoticeMark.svelte';
  import StepUpPrompt from './StepUpPrompt.svelte';
  import ToastStack from './ToastStack.svelte';
  import ViewAsBanner from './ViewAsBanner.svelte';
  import EmergencyNotices from './EmergencyNotices.svelte';
  import AppUpdateBanner from './AppUpdateBanner.svelte';
  import { appUpdate } from './appupdate.svelte.ts';
  import TourGuide from './TourGuide.svelte';
  import ProductTourGuide from './ProductTourGuide.svelte';
  import { productTour } from '../product/producttour.svelte.ts';
  import { homeModuleOf } from '../product/producttour.ts';
  import SyncLine from './SyncLine.svelte';
  import WorkspaceNav from './WorkspaceNav.svelte';
  import PortalFrameBar from './PortalFrameBar.svelte';
  import { isOutsider } from '../portal/portal.ts';
  import PhoneBar from './PhoneBar.svelte';
  import { AREA_STEP_PATHS, TabStacks, areaStepOf, ascentOf, depthOf, phoneTabs, starOf, tabOf, type PhoneTab } from '../phone.ts';
  import { levelOf, type NavLevel } from '../sidebar.ts';
  import { jumble } from '../data/jumble.svelte.ts';
  import { people } from '../data/people.svelte.ts';
  import { page } from './page.svelte.ts';
  import { viewport } from './viewport.svelte.ts';

  import { announcer } from '../announce.svelte.ts';
  import { live, type LiveState } from '../data/live.svelte.ts';
  import { liveAnnouncement } from './liveannouncement.ts';
  import { actor } from '../data/account.svelte.ts';
  import { appWorkspaces } from '../data/appworkspaces.svelte.ts';
  import { deviceList } from '../data/devicelist.svelte.ts';
  import { accounts } from '../data/accounts.svelte.ts';
  import { containers } from '../data/containers.svelte.ts';
  import { optionsAnywhere } from '../data/optionsanywhere.svelte.ts';
  import { hubsReadAlone } from '../data/hubviewer.ts';
  import { figures } from '../data/figures.svelte.ts';
  import { recents } from '../recents.svelte.ts';
  import { session } from '../session.svelte.ts';
  import { stepUp } from '../data/stepup.svelte.ts';
  import { recoveryNote } from '../data/recoverynote.svelte.ts';
  import { tour } from '../tour.svelte.ts';
  import { manifest } from '../data/capabilities.svelte.ts';
  import { platform } from '../platform/index.ts';
  import { webAppAddress, webAppHost } from '../webApp.ts';
  import { holdsHere, mayReadWorkspace, reachesAdministrationArea } from '../data/capability.svelte.ts';
  import { BUNDLED, messages, naming, t } from '../i18n/i18n.svelte.ts';
  import { localesToResolve } from '../i18n/locale.ts';
  import { namingLocale } from '../i18n/naming.ts';
  import { DESTINATIONS, PRODUCTS, SETTINGS, account, administrationFor, currentRow, instanceSection, leftToWebApp, type AccountAction } from '../navigation.ts';
  import { privateHubs } from '../data/privatehubs.svelte.ts';
  import { webhooks } from '../data/webhooks.svelte.ts';
  import { webhookColumnFigure } from '../data/webhooks.ts';
  import { backup } from '../data/backup.svelte.ts';
  import { runs } from '../data/runs.svelte.ts';
  import { privacy, standingOf } from '../data/privacy.svelte.ts';
  import { backupColumnFigure, privacyColumnFigure, runsColumnFigure } from './areafigures.ts';
  import { calendarPushesPath, pushColumnFigure } from '../data/calendarpush.ts';
  import { MAILBOXES, mailboxColumnFigure, type MailboxesRead } from '../data/mailintake.svelte.ts';
  import { engine } from '../data/engine.ts';
  import { aiProvider } from '../data/aiprovider.svelte.ts';
  import { aiAnsweringOf, aiColumnFigure } from '../data/aianswering.ts';
  import type { CalendarPushList } from '@hubtask/sync-engine';
  import { workspace } from '../data/workspace.svelte.ts';
  import { workspaceLook } from '../data/workspacelook.svelte.ts';
  import WorkspaceMark from '../workspace/WorkspaceMark.svelte';
  import { tab } from './tab.svelte.ts';
  import { aiObjection } from '../data/aiobjection.svelte.ts';
  import { addressNotices } from '../data/addressnotices.svelte.ts';
  import type { Resolution } from '../router.ts';

  interface Props {
    route: Resolution;
    /** Where the sidebar sends the reader. The frame does not own the router.  */
    onnavigate: (path: string) => void;
    children: Snippet;
  }

  const { route, onnavigate, children }: Props = $props();

  /** The landmark the skip link lands on. */
  let mainElement = $state<HTMLElement | null>(null);

  // Who is signed in, read once the frame is up - and read again whenever that changes, which is
  // what the `session.status` below is doing in an effect that otherwise depends on nothing. A
  // subscription taken before a sign-in would be a subscription the sign-out already dropped.
  $effect(() => {
    void session.status;
    return actor.start();
  });

  // The workspace's structure, read once for the whole application rather than per view: the
  // sidebar, the breadcrumb and a hub's list of collections are three readers of one page, and
  // three subscriptions to it would be three requests for the same answer. Started with the
  // session for the reason the account is — there is nothing to read without a bearer.
  $effect(() => {
    if (!session.isSignedIn) return;
    return containers.start();
  });
  // The options in use in any hub, which decide the workspace-wide places an option brings
  // (`optionGates.ts`): the approvals, a product home's tabs.
  const optionHubs = $derived(session.isSignedIn ? containers.hubs.map((hub) => hub.id).join(',') : '');
  $effect(() => {
    const ids = optionHubs === '' ? [] : optionHubs.split(',');
    return untrack(() => optionsAnywhere.watch(ids));
  });

  // What counts in each collection, kept to the reader's day: a figure counted for yesterday is read
  // again once the date turns over (UC-WRK-29).
  $effect(() => {
    if (!session.isSignedIn) return;
    return figures.start();
  });

  /**
   * The administration area, offered only where the manifest says this reader reaches it.
   *
   * **Absent, not gated** (P-05, design-system.md §4 case 1): a whole area the reader will never
   * hold is not something they could change or wait out, so it carries no reason - on every screen
   * it would be navigation noise.
   *
   * The condition is the server's own - `STRUCTURE`, or the auditor's `READ_CONFIGURATION`, on the
   * workspace - read from what the manifest says this reader holds there (`workspace_permissions`).
   * Not by reading `GET /quotas` to see whether it is refused: a member is, and every refusal is
   * recorded, so the trail would fill with the client's own probing.
   */
  const isAdministrationReachable = $derived(reachesAdministrationArea() === true);

  // A person's own choice about AI, read while signed in: when the workspace made AI part of
  // everybody's work after they kept their content out, they are told so once, here, on whichever
  // screen they come back to (data-protection.md §4.1).
  $effect(() => {
    if (!session.isSignedIn) return;
    return untrack(() => aiObjection.open());
  });
  // A change of the workspace's address, told here to a member who has no email address
  // (multi-tenancy.md §3.1) until they acknowledge it.
  $effect(() => {
    if (!session.isSignedIn) return;
    return untrack(() => addressNotices.open());
  });
  let isAcknowledgingAddress = $state(false);
  async function acknowledgeAddressNotice() {
    isAcknowledgingAddress = true;
    try {
      await addressNotices.acknowledge();
    } finally {
      isAcknowledgingAddress = false;
    }
  }
  let isAcknowledging = $state(false);
  async function acknowledgeAiNotice() {
    isAcknowledging = true;
    try {
      await aiObjection.acknowledge();
    } finally {
      isAcknowledging = false;
    }
  }

  // The private hubs, read while the administration is open: whether its row is drawn is this
  // answer (`navigation.ts`, `administration`).
  const isInAdministration = $derived(route.area === 'administration' && isAdministrationReachable);
  // Workflows' options decide administration rows an option brings (*Levels*, UC-WRK-47 check 2).
  $effect(() => {
    if (isInAdministration) return untrack(() => levelRows.watchOptions());
  });
  $effect(() => {
    if (!session.isSignedIn || !isInAdministration) return;
    return untrack(() => privateHubs.open());
  });
  // The webhooks too, so the column counts a connection switched off after failures
  // (user-experience.md §7.10) before anybody opens the screen.
  $effect(() => {
    if (!session.isSignedIn || !isInAdministration) return;
    return untrack(() => webhooks.open());
  });
  // The mailboxes, for whoever may shape the intake (the mail screen's own gate), and the
  // reader's calendar pushes while Your settings is open: each failing connection is counted on
  // its row. A read that fails only leaves the figure off.
  let mailboxes = $state<MailboxesRead['mailboxes']>([]);
  $effect(() => {
    if (!session.isSignedIn || !isInAdministration || holdsHere('AUTOMATION') !== true) return;
    return untrack(() =>
      engine.subscribe<MailboxesRead>({ path: MAILBOXES }, (next) => (mailboxes = next.status === 'ready' ? (next.data.mailboxes ?? []) : [])),
    );
  });
  // And which AI answers, for an offered model the installation withdrew: nothing answers then.
  // The figure is the source's alone, so the provider is not read here.
  $effect(() => {
    if (!session.isSignedIn || !isInAdministration) return;
    return untrack(() => aiProvider.openSource());
  });
  let pushes = $state<CalendarPushList['data']>([]);
  $effect(() => {
    if (!session.isSignedIn || route.area !== 'profile') return;
    return untrack(() =>
      engine.subscribe<CalendarPushList>({ path: calendarPushesPath }, (next) => (pushes = next.status === 'ready' ? (next.data.data ?? []) : [])),
    );
  });
  // The backup targets, the latest runs and the open privacy requests, each for whoever may read
  // its screen: the column says where nothing is kept, what failed and what is owed (§2.6).
  const mayKeep = $derived(isInAdministration && holdsHere('STRUCTURE') === true);
  const mayAutomate = $derived(isInAdministration && holdsHere('AUTOMATION') === true);
  const mayAnswer = $derived(isInAdministration && holdsHere('MANAGE_MEMBERS') === true);
  $effect(() => {
    if (!session.isSignedIn || !mayKeep) return;
    return untrack(() => backup.open());
  });
  $effect(() => {
    if (!session.isSignedIn || !mayAutomate) return;
    return untrack(() => runs.open({}));
  });
  $effect(() => {
    if (!session.isSignedIn || !mayAnswer) return;
    return untrack(() => privacy.open(false));
  });
  const sectionFigures = $derived.by((): Readonly<Record<string, string>> => {
    const figures: Record<string, string> = {};
    if (isInAdministration) {
      const switchedOff = webhookColumnFigure(webhooks.all, t);
      if (switchedOff) figures['webhooks'] = switchedOff;
      const failing = holdsHere('AUTOMATION') === true ? mailboxColumnFigure(mailboxes, t) : undefined;
      if (failing) figures['mail'] = failing;
      const silent = aiProvider.source ? aiColumnFigure(aiAnsweringOf(aiProvider.source, undefined), t) : undefined;
      if (silent) figures['ai'] = silent;
      const unkept = mayKeep && backup.targets.status === 'ready' ? backupColumnFigure(backup.all, t) : undefined;
      if (unkept) figures['backup'] = unkept;
      const failed = mayAutomate ? runsColumnFigure(runs.of({}), t) : undefined;
      if (failed) figures['runs'] = failed;
      const now = Date.now();
      const owed = mayAnswer ? privacyColumnFigure(privacy.of(false).map((request) => standingOf(request, now)), t) : undefined;
      if (owed) figures['privacy'] = owed;
    }
    if (route.area === 'profile') {
      const stopped = pushColumnFigure(pushes, t);
      if (stopped) figures['calendars'] = stopped;
    }
    return figures;
  });
  // And the workspace, for whether it holds more than one person: there the row stays drawn with
  // no private hub in it, because it is where *Private hubs allowed* is set (ADR-0073 §6).
  $effect(() => {
    if (!session.isSignedIn || !isInAdministration) return;
    return untrack(() => workspace.open());
  });

  // The language a name made here is stored in (`naming.ts`): the account's, else the workspace's
  // default, so the workspace is read for a reader whose account sets none and who may read it.
  $effect(() => {
    if (!session.isSignedIn || actor.locale || mayReadWorkspace() !== true) return;
    return untrack(() => workspace.open());
  });
  $effect(() => {
    const supported = localesToResolve(manifest.isRead, manifest.supportedLocales, BUNDLED);
    naming.adopt(namingLocale({ account: actor.locale, workspace: workspace.workspace?.default_locale }, supported, messages.locale));
  });

  // Whose list of recently opened entries this device is holding. The account's id is the key, so
  // it is adopted when the account arrives and dropped when it changes — two people sharing a
  // browser never read each other's (`lib/recents.svelte.ts`).
  $effect(() => recents.adopt(actor.account?.id));
  $effect(() => create.adopt(actor.account?.id));

  // Which of the five widths the frame is drawn at. Started with the frame and stopped with it.
  $effect(() => viewport.start());

  // Whoever holds READ nowhere gets the portal's frame alone (PO-2, E-13): no sidebar, Today,
  // search over Hubtask or *Erstellen*. Decided by what the server answers on the account.
  const isOutside = $derived(session.isSignedIn && isOutsider(actor.hasNoAccess, actor.portals));
  // The workspace's name and look in the header, the switcher and the tab (UC-INS-22 checks 5, 6
  // and 9), a read every member may make. The portal's frame draws neither, so an outsider is not
  // asked for it. Whoever may read `/tenant` takes it from there: one read, not two. A manifest
  // that could not be read leaves that unknown, so the look every member may read is asked
  // rather than the home link standing empty.
  $effect(() => {
    if (!session.isSignedIn || isOutside) return;
    const may = mayReadWorkspace();
    if (may === undefined && manifest.state.status !== 'failed') return;
    const fromWorkspace = may === true;
    return untrack(() => (fromWorkspace ? workspaceLook.openFromWorkspace() : workspaceLook.open()));
  });
  $effect(() => tab.name(isOutside ? undefined : workspaceLook.name));
  const shownLook = $derived(workspaceLook.shown);
  const shownPictures = $derived(workspaceLook.sourcesOf(shownLook.ids));
  // The global shortcuts, while somebody is signed in: `⌘K`/`Ctrl K` and `/` open the palette from
  // every framed page (UC-WRK-27 check 1). Which press is which is `lib/shortcuts.ts`'s.
  $effect(() => {
    if (!session.isSignedIn || isOutside) return;
    return listenForShortcuts(() => palette.isOpen, {
      palette: () => palette.summon(),
      help: () => (isHelpOpen = true),
      // `Q`, where the reader may capture at all; elsewhere it is no shortcut (P-05).
      // `C` or `Q` opens *Erstellen* (C-5), which holds capture's line on top.
      capture: () => create.summon(),
      // `S` stars or unstars the place on screen, as its head's ☆ does (UC-WRK-37 check 5).
      star: () => {
        const place = starOf(route);
        if (place) void stars.toggle(place.kind, place.id);
      },
    });
  });

  // Whether capture is drawn at all (UC-WRK-26 check 1, record D13). A reader who may write in the
  // jumble needs no read for it; one who may not - a child with one hub - is asked about the
  // collections they see, once, the reads shared with the tree and the people screens.
  const needsRoles = $derived(session.isSignedIn && jumbleWritable() === false);
  const hubsKey = $derived(needsRoles ? containers.hubs.map((hub) => hub.id).join(',') : '');
  $effect(() => {
    if (hubsKey === '') return;
    return openLevels();
  });
  $effect(() => {
    if (!needsRoles) return;
    openRoles(liveCollections());
  });
  const isCaptureOffered = $derived(session.isSignedIn && !isOutside && mayCaptureHere());

  /** Where the reader stands: the capture field's own collection, and what the palette offers for it. */
  const captureHere = $derived({
    collection: route.name === 'collection' ? route.params.id : undefined,
    item: route.name === 'item' ? route.params.id : undefined,
    // Every screen of a hub stands in it, its contents and plan as much as its overview (C-2).
    hub: route.name === 'hub' || route.name?.startsWith('hub-') ? route.params.id : undefined,
  });

  // The palette's state belongs to one drawing at a time: a width change closes it rather than
  // leaving it open in a drawing that is no longer there.
  $effect(() => {
    void viewport.isCompact;
    untrack(() => {
      if (palette.isOpen) palette.dismiss();
    });
  });

  // A product's home visited takes its *new* mark away (user-experience.md §2.8).
  $effect(() => {
    const row = PRODUCTS.find((each) => each.routes.includes(route.name ?? ''));
    if (row) untrack(() => newMarks.seen(row.module));
  });
  // The installed apps look for a newer release once a start; the browser has nothing to look for.
  $effect(() => untrack(() => void appUpdate.start()));

  /**
   * The section the reader is inside, or nothing while they are in the workspace.
   *
   * Three of them: the administration (ADR-0063 decision 7), Your settings (ADR-0065 decision 3)
   * and the instance (ADR-0070 §5) - the last drawn by this same column, which is the ADR's own
   * "not a second frame".
   * A section has a navigation of its own and the workspace's tree is not drawn beside it - the
   * reader is in a place, not in a corner of the workspace. The route's **area** answers which,
   * which is the same answer `currentDestination` gives the account group: one fact, read once.
   */
  const section = $derived(
    isInAdministration
      ? {
          label: t('app.admin.nav'),
          // The way back names the workspace it leads to (#s3).
          backLabel: workspace.workspace?.display_name,
          groups: administrationFor({
            isPrivateHubsReadable: privateHubs.isReadable,
            hasAnyPrivateHub: privateHubs.hasAny,
            hasSeveralPeople: workspace.workspace?.several_people === true,
            isInstanceReachable: manifest.isInstanceReachable,
            isAdministrationReachable,
            isSingleWorkspace: manifest.isSingleTenant,
            modulesOn: manifest.value?.modules_on,
            optionsOn: levelRows.optionsOn,
          }),
        }
      : route.area === 'instance'
        ? { label: t('app.instance.nav'), groups: instanceSection({ isSingleWorkspace: manifest.isSingleTenant }) }
        : route.area === 'profile'
          ? { label: t('app.nav.profile'), groups: SETTINGS }
          : undefined,
  );
  /** Which row of the section's list is current, by the id that list gives it. */
  const sectionRow = $derived(section ? currentRow(section.groups, route) : undefined);
  const accountGroup = $derived(
    phoneAccount(account({
      isAdministrationReachable,
      // The manifest's answer about this caller, and nothing compiled in. False until it
      // has been read, which is the third value every capability question here has.
      isInstanceReachable: manifest.isInstanceReachable,
      isSingleWorkspace: manifest.isSingleTenant,
      // The device's list of workspaces: where the installation names its own address, which is
      // multi mode only (UC-ID-25 check 8).
      hasWorkspaceList: deviceList.installation !== undefined,
      // An installed app's own list, of one installation or several (UC-ID-25 check 7).
      holdsWorkspaces: appWorkspaces.isHeld,
    })),
  );
  // On a phone Your settings and the installation open as their Browse step (§9).
  function phoneAccount(rows: ReturnType<typeof account>): ReturnType<typeof account> {
    if (!isPhone) return rows;
    return rows.map((row) =>
      row.id === 'profile' || row.id === 'instance' ? { ...row, target: { kind: 'route', path: AREA_STEP_PATHS[row.id] } } : row,
    );
  }
  // ---- The phone (the navigation concept §9) ---------------------------------------------------
  // On `compact` every screen of the workspace is a step of a stack: the bar shows the avatar on a
  // tab's root and *‹ the level above* deeper, the bottom bar is *Today · Browse · ＋ · Inbox ·
  // Search*, each tab keeping its own stack. The areas (the administration, Your settings, the
  // installation) are levels of the Browse stack too, their groups a step of their own.
  const isPhone = $derived(session.isSignedIn && viewport.isCompact);
  const areaStep = $derived(isPhone ? areaStepOf(route.name) : undefined);
  const phoneTab = $derived<PhoneTab | undefined>(tabOf(route));
  const tabs = new TabStacks();
  $effect(() => {
    if (!isPhone) return;
    const tab = phoneTab;
    void route.path;
    void route.query;
    untrack(() => tabs.seen(tab, location.pathname + location.search));
  });
  // On the phone, as the sidebar reads it wider: with the hub list's `viewer` nothing per hub; a
  // server without it reads every hub's level and memberships, so a collection's name and hub are
  // known on a deep link without the sidebar drawn.
  const phoneHubIds = $derived(isPhone ? containers.hubs.map((each) => each.id).join(',') : '');
  const hasViewers = $derived(containers.viewers !== undefined);
  $effect(() => {
    const ids = phoneHubIds === '' ? [] : phoneHubIds.split(',');
    const perHub = !hasViewers;
    return untrack(() => {
      const stops = perHub ? ids.map((id) => containers.openLevel(id)) : [];
      hubsReadAlone(containers.viewers, ids).forEach((id) => people.open({ hubId: id }));
      return () => stops.forEach((stop) => stop());
    });
  });
  // A deep link to a collection, or to what stands in one, reads that collection's own row where no
  // level read holds it: its hub's level is then the one shown.
  const placeShown = $derived(route.name?.startsWith('collection') ? route.params['id'] : (page.place ?? undefined));
  $effect(() => {
    const id = placeShown;
    if (!id || !hasViewers || untrack(() => containers.find(id))) return;
    return untrack(() => containers.openSingle(id));
  });
  const hubOfPlace = (id: string) => {
    const container = containers.find(id);
    return container ? (container.type === 'HUB' ? container.id : (container.parent_id ?? undefined)) : undefined;
  };
  // The sidebar's level, decided here once for every width: a detail screen keeps the level it was
  // opened from until it has named its place (`levelOf`'s `held`), so the hub's level stands from
  // one page or board to the next instead of being torn down and slid in again.
  let heldLevel: NavLevel = { kind: 'workspace' };
  const navLevel = $derived.by(() => (heldLevel = levelOf(route, hubOfPlace, page.place, heldLevel)));
  const phoneHubId = $derived(route.name?.startsWith('browse-') ? route.params['id'] : navLevel.kind === 'hub' ? navLevel.hubId : undefined);
  // A page's own way back handed to the bar (an open settings section's *‹ Settings*): on a phone
  // the way back stands only in the bar (the navigation concept §9).
  let carried = $state<PageBack | undefined>(undefined);
  const phoneBack = $derived.by(() => {
    // A page that takes the whole screen has no *‹ the level above*: its ✕ is the way out.
    if (!isPhone || page.takesScreen) return undefined;
    if (carried) return { label: carried.label, path: route.path };
    if (page.ascent) return page.ascent;
    // An entry's way up is its collection, where the screen has named it.
    const located = route.name === 'item' && page.place ? containers.find(page.place) : undefined;
    if (located?.type === 'COLLECTION') return { label: located.name, path: `/collections/${located.id}` };
    const ascent = ascentOf(route, phoneHubId);
    if (!ascent) return undefined;
    const label =
      ascent.kind === 'hubs' ? t('app.nav.hubs')
        : ascent.kind === 'browse' ? t('app.nav.browse')
          : ascent.kind === 'contents' ? t('app.nav.contents')
            : ascent.kind === 'area' ? (section?.label ?? t('app.nav.browse'))
              : (containers.find(ascent.hubId)?.name ?? t('app.nav.hubs'));
    return { label, path: ascent.path };
  });
  function back(path: string) {
    if (carried) carried.onback();
    else go(path);
  }
  providePageBar({
    get hasBack() { return phoneBack !== undefined; },
    carry: (next) => {
      if (!isPhone) return () => {};
      carried = next;
      return () => { if (carried === next) carried = undefined; };
    },
    offer: (menu) => page.offer(menu),
  });
  const phoneStar = $derived.by(() => {
    const star = isPhone ? starOf(route) : undefined;
    return star && page.title ? { ...star, name: page.title } : undefined;
  });
  // Every change of the stack is said with the place and its level ("IT operations, level 2"),
  // once the screen has named itself.
  let saidFor = '';
  $effect(() => {
    if (!isPhone || !page.title) return;
    const key = `${route.path}?${new URLSearchParams(route.query).toString()}`;
    const title = page.title;
    untrack(() => {
      if (key === saidFor) return;
      const first = saidFor === '';
      saidFor = key;
      if (!first) announcer.say(t('app.nav.level_announced', { title, depth: depthOf(route, phoneHubId) }));
    });
  });
  // An edge swipe goes one level up: a touch that starts at the start edge and travels inward.
  // Touch events, not pointer events: the browser takes a sideways travel as its own pan and
  // cancels the pointer, so `pointerup` never came; a touch still ends where the finger lifts.
  let swipe: { x: number; y: number; rtl: boolean } | null = null;
  function swipeStart(event: TouchEvent) {
    const finger = event.touches[0];
    if (!isPhone || !phoneBack || !finger || event.touches.length > 1) return void (swipe = null);
    const rtl = getComputedStyle(document.documentElement).direction === 'rtl';
    const edge = Number.parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--sp-200')) || 0;
    const fromEdge = rtl ? window.innerWidth - finger.clientX : finger.clientX;
    swipe = fromEdge <= edge ? { x: finger.clientX, y: finger.clientY, rtl } : null;
  }
  function swipeEnd(event: TouchEvent) {
    const finger = event.changedTouches[0];
    if (!swipe || !finger) return;
    const travel = (swipe.rtl ? -1 : 1) * (finger.clientX - swipe.x);
    const drift = Math.abs(finger.clientY - swipe.y);
    if (travel > window.innerWidth / 4 && drift < travel && phoneBack) back(phoneBack.path);
    swipe = null;
  }
  // The inbox's count on its tab: the arrivals still undecided.
  const hasJumbleHere = $derived(holdsHere('READ') === true);
  $effect(() => {
    if (!isPhone || !hasJumbleHere) return;
    return untrack(() => jumble.open('NEW'));
  });
  const phoneDestinations = $derived(
    phoneTabs({ hasJumble: hasJumbleHere, hasCapture: isCaptureOffered }).map((tab) =>
      tab.id === 'capture'
        ? { id: tab.id, label: t(tab.code), icon: tab.icon, isAction: true }
        : { id: tab.id, label: t(tab.code), icon: tab.icon, href: tab.path, count: tab.id === 'inbox' ? jumble.of('NEW').length || undefined : undefined },
    ),
  );
  /** Hidden where the screen is the work's own canvas - a whiteboard (§9) - or a page's whole screen. */
  const isBottomBarShown = $derived(route.name !== 'whiteboard' && !page.isWriting && !page.takesScreen);
  function choosePhoneTab(id: string) {
    if (id === 'capture') return create.summon();
    // Search opens the palette, the bar having no field to type in: its *All results* and *Open
    // search* are the way to the search screen (UC-WRK-27 check 1).
    if (id === 'search') return palette.summon();
    const tab = phoneTabs({ hasJumble: hasJumbleHere, hasCapture: isCaptureOffered }).find((each) => each.id === id);
    const target = tab ? tabs.target(tab, phoneTab) : undefined;
    if (target) go(target);
  }

  // The account sheet lists this device's workspaces, the switch among them (UC-ID-25).
  $effect(() => {
    if (!isPhone || !isAccountOpen || deviceList.installation === undefined) return;
    untrack(() => void deviceList.show());
  });
  const phoneWorkspaces = $derived(
    deviceList.installation === undefined ? [] : deviceList.rows.map((row) => ({ host: row.host, name: row.name, isHere: row.host === location.hostname || row.host === location.host })),
  );

  /** The drawer below `expanded`, closed by a navigation; focus returns to ☰. */
  let isDrawerOpen = $state(false);
  /** The account sheet on `compact`, opened by "You" in the bottom bar. */
  let isAccountOpen = $state(false);

  /**
   * The pinned navigation folded to its marks, from `expanded` up. A device convenience like the
   * theme (ADR-0043): kept in this browser, never in the account, because how much of the screen
   * a navigation may have is a question about this screen.
   */
  const RAIL_KEY = 'hubtask.nav';
  let isRail = $state(false);
  $effect(() => {
    try {
      isRail = localStorage.getItem(RAIL_KEY) === 'rail';
    } catch {
      isRail = false;
    }
  });
  /**
   * The pinned column's width, dragged by its edge from `expanded` up (design-system.md §11.3).
   * Kept in this browser like the fold, for the same reason; the bounds are the tokens', read from
   * the document so that no number lives here.
   */
  const WIDTH_KEY = 'hubtask.nav.width';
  const navBounds = $state({ min: 0, max: 0, reset: 0 });
  let navWidth = $state<number | undefined>(undefined);
  $effect(() => {
    const root = getComputedStyle(document.documentElement);
    const read = (token: string) => Number.parseFloat(root.getPropertyValue(token)) || 0;
    navBounds.min = read('--layout-sidenav-min');
    navBounds.max = read('--layout-sidenav-max');
    navBounds.reset = read('--layout-sidenav-width');
    try {
      const kept = Number.parseFloat(localStorage.getItem(WIDTH_KEY) ?? '');
      navWidth = Number.isFinite(kept) && kept >= navBounds.min && kept <= navBounds.max ? kept : undefined;
    } catch {
      navWidth = undefined;
    }
  });
  function resizeNav(width: number) {
    navWidth = width;
    try {
      localStorage.setItem(WIDTH_KEY, String(width));
    } catch {
      // A browser that refuses storage still gets the width, for as long as the page is open.
    }
  }

  /**
   * The rail's peek (§2.1): hovering the rail for `--dur-intent` opens the whole sidebar over the
   * content, leaving it closes the peek. The delay is the token's, read from the document. The
   * aside's removal leaves too: a removed element gets no pointerleave, and a press held across a
   * layout flip would otherwise keep the next peek from starting.
   */
  let isPeeking = $state(false);
  let peek: ReturnType<typeof createPeek> | undefined;
  $effect(() => {
    const made = createPeek(peekDelayOf(getComputedStyle(document.documentElement)), (open) => (isPeeking = open));
    peek = made;
    return () => made.leave();
  });
  $effect(() => {
    if (!isRail) isPeeking = false;
  });

  // `Ctrl+[` folds and unfolds the pinned sidebar (§2.1), where there is one to fold.
  $effect(() => {
    const fold = (event: KeyboardEvent) => {
      if (event.key !== '[' || !event.ctrlKey || event.altKey || event.metaKey || viewport.isBelowExpanded) return;
      event.preventDefault();
      toggleRail();
    };
    window.addEventListener('keydown', fold);
    return () => window.removeEventListener('keydown', fold);
  });

  function toggleRail() {
    isRail = !isRail;
    try {
      localStorage.setItem(RAIL_KEY, isRail ? 'rail' : 'pinned');
    } catch {
      // A browser that refuses storage still gets the fold, for as long as the page is open.
    }
  }

  function go(path: string) {
    isDrawerOpen = false;
    onnavigate(path);
  }

  /**
   * The areas this build leaves to the web app (UC-SYN-07 check 7): their rows stay where they
   * are, name the address the area lives at, and open it in the system's browser.
   */
  const webAppOrigins = $derived({ workspace: platform.webOrigin, installation: manifest.value?.installation_url });
  const leftOut = (id: string) => leftToWebApp(id, platform.webApp?.areas);
  function elsewhere(id: string): string | undefined {
    const area = leftOut(id);
    return area === undefined ? undefined : t('app.web_app.at', { host: webAppHost(area, webAppOrigins) });
  }

  /** What choosing a row of the account group does: the frame's verbs, and nothing of its own. */
  function chooseAccount(id: string) {
    const chosen = accountGroup.find((each) => each.id === id) ?? DESTINATIONS.find((each) => each.id === id);
    if (!chosen) return;
    const area = leftOut(id);
    if (area !== undefined && chosen.target.kind === 'route') {
      void platform.webApp?.open(webAppAddress(area, chosen.target.path, webAppOrigins).href).catch(() => {});
    } else if (chosen.target.kind === 'route') go(chosen.target.path);
    else if (chosen.target.kind === 'action') accountVerb(chosen.target.action);
  }

  /** *Help and shortcuts*, open: from the account group, the palette, or `?`. */
  let isHelpOpen = $state(false);
  // A part of the page asked for the dialog (a board's corner); the first run, before any ask, opens nothing.
  $effect(() => {
    if (help.asked > 0) untrack(() => (isHelpOpen = true));
  });

  /**
   * *Ask* in the palette (UC-AI-08): one row for the words typed, only where the workspace has
   * consented to AI - without it nothing about asking is drawn (check 1, UC-AI-01).
   */
  let asking = $state<string | undefined>(undefined);
  let isAskOpen = $state(false);
  $effect(() =>
    palette.provide('ask', {
      rows: (words) =>
        offersAsk(manifest.value?.features, words) && actor.account
          ? [{ id: 'ask', label: t('app.ask.row', { words: words.trim() }), run: (typed) => {
              asking = typed.trim();
              isAskOpen = true;
            } }]
          : [],
    }),
  );

  /** *Switch workspace*, open: from the account group (UC-ID-25 check 2). */
  let isSwitchOpen = $state(false);
  /** *Add a workspace*, open: an installed app's (UC-SYN-07 check 4). */
  let isAddOpen = $state(false);
  let unsentCount = $state(0);

  /** The account's verbs, wherever they are chosen - the menu, the palette or a key. */
  function accountVerb(action: AccountAction) {
    if (action === 'help') isHelpOpen = true;
    else if (action === 'switch-workspace') isSwitchOpen = true;
    else if (action === 'add-workspace') isAddOpen = true;
    // Changes not sent yet are never discarded on one press (offline-sync.md §9.6).
    else if (session.unsent > 0) unsentCount = session.unsent;
    else void session.signOut();
  }

  /**
   * The two transitions worth hearing, announced through the region that already exists.
   *
   * Only on a change, and only these two: a badge that narrated every reconnection attempt would
   * be a screen reader reading a heartbeat. Becoming live is worth saying because it changes what
   * the reader can trust; losing it is worth saying for the same reason. Which ones, in
   * `liveAnnouncement`: the first connection of a page is not a return.
   */
  let announced = $state<LiveState | undefined>(undefined);
  let hasBeenLive = false;
  $effect(() => {
    const state = live.state;
    if (!session.isSignedIn || state === announced) return;
    const code = liveAnnouncement(announced, state, hasBeenLive);
    if (code) announcer.say(t(code));
    if (state === 'live') hasBeenLive = true;
    announced = state;
  });

  /**
   * How many recovery codes are left, on the other side of a sign-in that spent one (UC-ID-02 check
   * 6): a note at the top of the content area, and said once besides.
   *
   * The note is in the content area and not in the bar, which is ADR-0065 decision 4 holding: the
   * bar keeps statements about the application, and this one is about this person's sign-in. It
   * stays across pages and reloads until it is closed or the authenticator is replaced.
   *
   * `SessionTokens.recovery_codes_remaining` carries this, with "zero is the number to act on"
   * written beside it in the contract; unread, somebody could spend their tenth code and learn
   * nothing. It belongs to the frame rather than to the
   * sign-in screen because it is true *after* the sign-in, when that screen is gone.
   *
   * Said rather than drawn, and that is ADR-0065 decision 4 holding: a banner here would be a
   * statement about *this person's* sign-in in the row the shell keeps for statements about the
   * application. What is worth acting on outlives the announcement anyway - the count stands on
   * the security screen, beside the button that makes new ones.
   *
   * Taken rather than read: an announcement that repeated on every navigation would be a screen
   * reader saying it on every click.
   */
  $effect(() => {
    if (!session.isSignedIn) return;
    const left = session.takeRecoveryLeft();
    if (left === undefined) return;
    recoveryNote.hold(left);
    // At zero the note is an alert, which speaks for itself; said here as well it would be said
    // twice. Above zero the note is a status drawn with its text already in it, which nothing was
    // watching - so the announcer says it, once.
    if (left > 0) announcer.say(t('app.sign_in.recovery_left', { count: String(left) }));
  });

</script>

<div class="frame" data-density={viewport.isSpacious ? 'spacious' : undefined} data-filled={page.fills ? page.boundFrom : undefined} data-bottombar={session.isSignedIn && (!isPhone || isBottomBarShown) ? '' : undefined}>
  <!-- The first stop on every page (2.4.1): the frame puts many stops between its top and the
       first control of the content, and this is the one that skips them.
       Hidden until it takes focus, so nobody with a pointer ever sees it. The click is handled
       here rather than left to the anchor: the router takes every same-origin link and would
       navigate to the same path with the fragment dropped. -->
  <VisuallyHidden as="div" isFocusable>
    <a
      class="skip"
      href="#main"
      onclick={(event) => {
        event.preventDefault();
        mainElement?.focus();
      }}
    >
      {t('app.skip_to_content')}
    </a>
  </VisuallyHidden>

  <!-- Signed out there is nowhere to go but the token screen, so the bar offers nothing that
       would land there under another name: no toggle, no account, the mark alone. -->
  <!-- On a phone the bar carries the page's title where the page told the frame one
       (`page.svelte.ts`); the head then reads its heading rather than drawing it. -->
  <!-- Only where there is room for it; on `compact` search is the bottom bar's. Handed over only
       where it draws: a bar given a search slot shares its free space between the lead and the
       end, and an empty slot squeezed the phone's title to nothing. -->
  {#snippet barSearch()}
    <!-- The two ways into everything stand together in the middle: finding and capturing (§11.2).
         *Capture* is its mark on `medium`, where the field is narrow. -->
    {#if viewport.isBelowExpanded}
      <!-- On `medium` the field would be squeezed between the logo and the end: it is the way into
           the search instead, shrinking with the bar, and the search opens over the page. -->
      <div class="ways" data-narrow>
        <button type="button" class="seek" aria-haspopup="dialog" aria-keyshortcuts="Control+K Meta+K" data-tour="palette" onclick={() => palette.summon()}>
          <Icon name="search" size="sm" />
          <span class="seek-word">{t('app.palette.placeholder')}</span>
        </button>
        {#if isCaptureOffered}
          <IconButton icon="plus" size="sm" tone="primary" label={t('app.create.open')} data-tour="capture" aria-keyshortcuts="C Q" aria-haspopup="dialog" onclick={() => create.summon()} />
        {/if}
      </div>
    {:else}
      <!-- The field stands in the middle of the window, *Capture* beside it, so opening it grows it
           evenly to both sides around the window's centre (concept round 3). -->
      <div class="ways">
        <Palette host="bar" onnavigate={go} onaccount={accountVerb} here={captureHere} />
        {#if isCaptureOffered}
          <span class="beside" {@attach (element) => { create.button = element; return () => { if (create.button === element) create.button = undefined; }; }}>
            <Button size="sm" tone="primary" icon="plus" data-tour="capture" aria-keyshortcuts="C Q" aria-haspopup="dialog" onclick={() => create.summon()}>{t('app.create.open')}</Button>
          </span>
        {/if}
      </div>
    {/if}
  {/snippet}
  {#snippet outsiderAccount(extra?: Snippet<[close: () => void]>)}
    <AccountMenu destinations={accountGroup} name={actor.account?.display_name ?? t('app.nav.you')} email={actor.account?.email} picture={accounts.pictureOf(actor.account?.id)} isSheet={viewport.isCompact} bind:isSheetOpen={isAccountOpen} {elsewhere} onchoose={chooseAccount}
      sheetIcon={extra ? 'list' : undefined} {extra} />
  {/snippet}
  {#if isOutside}
    <PortalFrameBar {route} {isPhone} onnavigate={go} account={outsiderAccount} />
  {:else if page.isFrameHidden || (isPhone && page.takesScreen)}
    <!-- A page that is the phone's whole screen draws its own bar: ✕ and its title (`page.svelte.ts`).
         A board in Focus has the window without the frame's bars (UC-CNV-01/34). -->
  {:else if isPhone}
    <PhoneBar label={t('app.nav.bar')} title={page.title} back={phoneBack} onback={back} star={phoneStar} menu={page.menu} note={page.note}>
      {#snippet account()}
        <AccountMenu destinations={accountGroup} name={actor.account?.display_name ?? t('app.nav.you')} email={actor.account?.email} picture={accounts.pictureOf(actor.account?.id)} isSheet bind:isSheetOpen={isAccountOpen} {elsewhere}
          workspaces={phoneWorkspaces} hereSymbol={shownPictures.SYMBOL} onworkspace={(host) => deviceList.open(host)} onchoose={chooseAccount} />
      {/snippet}
      {#snippet marks()}
        <NoticeMark onnavigate={go} />
        <SyncLine />
      {/snippet}
      {#snippet connection()}<SyncLine />{/snippet}
    </PhoneBar>
  {:else}
  <AppBar
    label={t('app.nav.bar')}
    search={session.isSignedIn && !viewport.isCompact ? barSearch : undefined}
    title={viewport.isCompact ? page.title : undefined}
    toggle={!session.isSignedIn
      ? undefined
      : viewport.isBelowExpanded
        ? { kind: 'drawer', label: isDrawerOpen ? t('app.nav.close') : t('app.nav.open'), isExpanded: isDrawerOpen, onToggle: () => (isDrawerOpen = !isDrawerOpen), tour: 'hubs' }
        : { kind: 'rail', label: isRail ? t('app.nav.expand') : t('app.nav.collapse'), isExpanded: !isRail, onToggle: toggleRail }}
  >
    {#snippet brand()}
      <!-- One link, one name: the product's or the workspace's, as the workspace chose (G8). -->
      <a class="home" href="/">
        {#if session.isSignedIn && !isOutside}
          <WorkspaceMark name={workspaceLook.name} header={shownLook.header} pictures={shownPictures} isKnown={workspaceLook.isRead} />
        {:else}
          <!-- A name rather than a message: the product is called Hubtask in every language. -->
          <Logo size="md" wordmark="Hubtask" />
        {/if}
      </a>
    {/snippet}
    {#snippet menu()}
      <!-- The page's own menu, at the end of the compact bar (ADR-0061 decision 1's table). The
           list is the head's own folded one, handed over rather than assembled here: two foldings
           would eventually disagree about which action is an action and which is an item. -->
      {#if viewport.isCompact && page.menu}
        {@const offered = page.menu}
        <!-- Not anchored: on a phone the page's menu is a sheet from the foot, as every menu of the page is (D-1). -->
        <Menu label={offered.label} items={offered.items} placement={{ side: 'block-end', align: 'end' }} onselect={offered.onselect}>
          {#snippet trigger(props)}
            <IconButton icon="ellipsis" label={offered.label} data-opener={offered.opener} {...props} />
          {/snippet}
        </Menu>
      {/if}
    {/snippet}
    {#snippet end()}
      <!-- The copy and the server, as one mark (ADR-0063 decision 5): connected, reconnecting or
           offline; what waits to be sent and what the server refused; when the copy last
           synchronised. It was a line of every page that read "Connected" at its quietest; now the
           ordinary case says nothing until it is pressed, and what it said is behind it, whole. -->
      <!-- What the application has to say about itself - the stage, and the health report where
           the reader may read one and it says something is wrong (ADR-0065 decision 4). It was two
           banners above the head of every page; now it is a mark that says nothing until it is
           pressed, and nothing at all when there is nothing to say. -->
      <NoticeMark onnavigate={go} />
      <SyncLine />
      <!-- Drawn as soon as there is a session, not once the account has arrived: signing out has
           to be reachable while the server is away, and the name is "You" until it is known. -->
      {#if session.isSignedIn}
        <AccountMenu destinations={accountGroup} name={actor.account?.display_name ?? t('app.nav.you')} email={actor.account?.email} picture={accounts.pictureOf(actor.account?.id)} isSheet={viewport.isCompact} bind:isSheetOpen={isAccountOpen} {elsewhere} onchoose={chooseAccount} />
      {/if}
    {/snippet}
  </AppBar>
  {/if}

  <div class="body">
    <!-- The navigation is the frame's, not a view's: it is the same tree on every screen, and a
         view that rendered it would rebuild it on every navigation. Pinned from `expanded`, where
         the tour's `hubs` step finds it; below that the same tree is in the drawer and the step
         finds the bar's ☰ instead. -->
    {#if session.isSignedIn && !isOutside && !page.isFrameHidden}
      {#if viewport.isBelowExpanded && !isPhone}
        <NavDrawer bind:isOpen={isDrawerOpen} title={section?.label ?? t('app.nav.title')} dismissLabel={t('app.nav.close')}>
          {#if section}
            <AreaNav label={section.label} groups={section.groups} backLabel={section.backLabel} figures={sectionFigures} current={sectionRow} onnavigate={go} />
          {:else}
            <WorkspaceNav {route} level={navLevel} located={page.place} hasForYou={!viewport.isCompact} onnavigate={go} />
          {/if}
        </NavDrawer>
      {:else if !viewport.isBelowExpanded}
        <!-- The width a person dragged travels as a custom property through the CSS object model,
             which the content security policy allows where it refuses a `style` attribute. The pixels are
             the person's own drag, not a design value. design-system-lint-ignore -->
        <aside
          class="sidenav"
          data-rail={isRail ? '' : undefined}
          data-peek={isRail && isPeeking ? '' : undefined}
          data-tour={section ? undefined : 'hubs'}
          onpointerenter={() => isRail && !section && peek?.enter()}
          onpointerdown={() => peek?.press()}
          onpointerleave={() => peek?.leave()}
          style:--nav-width={navWidth && !isRail ? `${navWidth}px` : undefined}
          {@attach () => () => peek?.leave()}
        >
          {#if section}
            <!-- The section's own list, in place of the tree (ADR-0063 decision 7). The tour's
                 `hubs` step points at the tree, so it does not point here: a step that pointed at
                 a column the tree is not in would explain the wrong thing. -->
            <AreaNav label={section.label} groups={section.groups} backLabel={section.backLabel} figures={sectionFigures} current={sectionRow} {isRail} onnavigate={go} />
          {:else}
            <WorkspaceNav {route} level={navLevel} located={page.place} isRail={isRail && !isPeeking} onnavigate={go} />
          {/if}
          {#if !isRail && navBounds.max > 0}
            <ResizeHandle
              label={t('app.nav.width')}
              value={navWidth ?? navBounds.reset}
              min={navBounds.min}
              max={navBounds.max}
              reset={navBounds.reset}
              edge="inline-end"
              onresize={resizeNav}
            />
          {/if}
        </aside>
      {/if}
    {/if}
    <!-- `tabindex="-1"` so that the skip link has somewhere to land; a landmark is not a control,
         so it draws no ring when it does. -->
    <main id="main" tabindex="-1" data-filled={page.fills ? page.boundFrom : undefined} bind:this={mainElement}
      ontouchstart={swipeStart} ontouchend={swipeEnd} ontouchcancel={() => (swipe = null)}>
      <div class="content">
        <!-- One banner zone (ux-inventory.md §E1): what the frame has to say to the person - the
             app's update, the recovery codes, the view as another person, a changed address, the
             AI notice, a step-up that held - stands in one place above the page head, in this
             order, rather than wherever each was added. An emergency access is not among them: it is told once in a
             dialog, then carried by the bar's mark and the hub's row (ADR-0073 §4).
             Empty, it takes no room: each banner carries its own space below. -->
        <div class="banners" data-banners>
          <!-- A newer release of the installed app, or its refusal (UC-SYN-07 checks 5 and 6):
               first, because it is about the app the rest of the zone is shown in. -->
          <AppUpdateBanner isToday={route.name === 'home'} />
          {#if recoveryNote.note}
            <!-- After a sign-in with a recovery code (UC-ID-02 check 6). The danger tone at zero,
                 because that is the number to act on; the link is the action that makes it true
                 again. -->
            <div class="confirmed">
              <Banner
                tone={recoveryNote.note.left === 0 ? 'danger' : 'info'}
                dismissLabel={t('app.recovery_note.close')}
                onDismiss={() => recoveryNote.close()}
              >
                {recoveryNote.note.left === 0
                  ? t('app.recovery_note.none')
                  : t('app.recovery_note.left', { count: String(recoveryNote.note.left), total: '10' })}
                {#snippet action()}
                  <!-- A link, because it goes somewhere: announced as one, and it opens in a new tab
                       for whoever asks it to. The click stays inside the application. -->
                  <a
                    href="/profile/security/second-factor"
                    onclick={(event) => {
                      event.preventDefault();
                      go('/profile/security/second-factor');
                    }}
                  >
                    {t('app.recovery_note.replace')}
                  </a>
                {/snippet}
              </Banner>
            </div>
          {/if}
          <!-- The session shows the app as another person (UC-ID-29). -->
          <ViewAsBanner />
          {#if addressNotices.notice}
            <div class="confirmed" data-address-notice>
              <Banner tone="info">
                {t('app.address_notice', { from: addressNotices.notice.from, to: addressNotices.notice.to })}
                {#snippet action()}
                  <Button
                    size="sm"
                    isBusy={isAcknowledgingAddress}
                    busyLabel={t('app.workspace.saving')}
                    onclick={() => void acknowledgeAddressNotice()}
                  >
                    {t('app.address_notice_understood')}
                  </Button>
                {/snippet}
              </Banner>
            </div>
          {/if}
          {#if aiObjection.noticePending && aiObjection.position}
            <!-- Told once: acknowledged on the server, so it does not come back on another device. -->
            <div class="confirmed" data-ai-notice>
              <Banner tone="info">
                {t('app.profile.ai_notice', {
                  basis: aiObjection.position.basis ? t(`app.profile.ai_basis_${aiObjection.position.basis}`) : '',
                  contact: aiObjection.position.contact || t('app.profile.ai_ask_admin'),
                })}
                {#snippet action()}
                  <Button size="sm" isBusy={isAcknowledging} busyLabel={t('app.workspace.saving')} onclick={() => void acknowledgeAiNotice()}>
                    {t('app.profile.ai_notice_understood')}
                  </Button>
                {/snippet}
              </Banner>
            </div>
          {/if}
          {#if stepUp.confirmed}
            <!-- The return from a step-up at the provider (ADR-0075 §2): the confirmation holds, and
                 the action the person left to confirm goes through when they take it again. Gone
                 once that action has used it, or its few minutes are over. -->
            <div class="confirmed">
              <Banner tone="success">
                {t('app.step_up.confirmed', { provider: stepUp.confirmed.provider || t('app.step_up.your_provider') })}
              </Banner>
            </div>
          {/if}
        </div>
        {#if areaStep && section}
          <!-- An area's groups as a step of the phone's Browse stack (§9). -->
          <AreaNav label={section.label} groups={section.groups} backLabel={section.backLabel} figures={sectionFigures} size="touch" onnavigate={go} />
        {:else}
          {@render children()}
        {/if}
      </div>
    </main>
  </div>

  <!-- No footer here. The signed-out screens are cards outside this frame, with the operator's own
       links (UC-ID-18), and signed in the statement about Hubtask is on `/installation`. -->

  <!-- The primary destinations where a thumb is, on `compact` only; "You" opens the account group
       as a sheet from the bottom, because there is no avatar in the bar on a phone. -->
  {#if isPhone && isBottomBarShown && !isOutside}
    <BottomBar
      label={t('app.nav.label')}
      destinations={phoneDestinations}
      current={phoneTab}
      onnavigate={choosePhoneTab}
      onhold={(id) => {
        if (id === 'capture') create.summonLast();
      }}
    />
  {/if}
  <!-- The palette's second drawing, below `medium` and while the bar stands aside for a board in
       Focus: the same field and list, in a dialog. -->
  {#if session.isSignedIn && !isOutside && (viewport.isBelowExpanded || page.isFrameHidden) && palette.isOpen}
    <Palette host="dialog" onnavigate={go} onaccount={accountVerb} here={captureHere} />
  {/if}
  <!-- One capture field for the three ways in: `Q`, the bar's button, the bottom bar's ＋. -->
  <!-- *Erstellen*: C, Q, the bar's button and the bottom bar's ＋ (C-5); capture is its line.
       Mounted while closed: a kind's own dialog (a collection) outlives the menu that opened it. -->
  {#if isCaptureOffered}
    <CreateMenu here={captureHere} onnavigate={go} />
  {/if}
  <!-- The one file viewer (F-1), opened by whatever shows files. -->
  <FileViewer />
  {#if isCaptureOffered && capture.isOpen}
    <CaptureDialog currentCollectionId={captureHere.collection} currentItemId={captureHere.item} currentHubId={captureHere.hub} onnavigate={go} />
  {/if}
  {#if isHelpOpen}
    <HelpDialog bind:isOpen={isHelpOpen} ontour={() => void tour.restart()}
      product={homeModuleOf(route.name, PRODUCTS)} onproducttour={(module) => void productTour.start(module)} />
    <UnsentChangesDialog count={unsentCount} onClose={() => (unsentCount = 0)} />
  {/if}
  {#if appWorkspaces.isHeld}
    <!-- The installed apps' own list, with adding and forgetting (UC-ID-25 check 7). -->
    <AppWorkspaces bind:isSwitchOpen bind:isAddOpen isSheet={viewport.isCompact} isSignedIn={session.isSignedIn} />
  {:else if isSwitchOpen}
    <!-- A sheet where the account group is one, a dialog above it. -->
    <SwitchWorkspace bind:isOpen={isSwitchOpen} isSheet={viewport.isCompact} />
  {/if}
  {#if isAskOpen && asking !== undefined && actor.account}
    {#key asking}
      <AskDialog bind:isOpen={isAskOpen} accountId={actor.account.id} words={asking} />
    {/key}
  {/if}

  <!-- The proof a privileged action demands, rendered once. Any request may meet the refusal, so
       the prompt belongs to the frame rather than to whichever screen made the request. -->
  <StepUpPrompt />
  <!-- The tour: walks routes, so it lives where every route is. -->
  {#if session.isSignedIn && !isOutside}
    <TourGuide {onnavigate} />
    <ProductTourGuide routeName={route.name} routeQuery={route.query} {onnavigate} />
    <!-- A private hub of the reader's was opened through the emergency access: told once, in a
         dialog, at a moment nothing else holds the reader (ADR-0073 §4). -->
    <EmergencyNotices onnavigate={go} />
  {/if}

  <!-- The application's one live region, and it is in the frame because two of them compete: a
       screen reader watches both and reads whichever changed, in an order nobody chose. It is here
       before it has anything to say, which is the other half — a region created at the moment it
       has something to announce is a region nothing was watching. -->
  <p class="announcement" role="status" aria-live="polite">{announcer.message}</p>

  <!-- Passing messages - "Saved", "Moved to the trash · Undo" - at the block end, above the
       bottom bar where there is one. They speak through the region above, never their own. -->
  <ToastStack isAboveBottomBar={session.isSignedIn && viewport.isCompact} />
</div>

<style>
  .frame {
    display: flex;
    flex-direction: column;
    min-height: 100vh;
    background: var(--bg-canvas);
    color: var(--text-primary);
  }

  /* The field takes what the bar's search slot gives; *Capture* keeps its own width beside it. */
  .ways {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    min-inline-size: 0;
  }

  .ways > :global(:first-child) {
    flex: 1;
    min-inline-size: 0;
  }

  .ways > :global(:not(:first-child)) { flex: none; }

  /* From `expanded`: the field alone takes the slot, so the slot's centre - the window's - is the
     field's; *Capture* stands just past its end, outside the slot. */
  .ways:not([data-narrow]) { position: relative; }

  .beside {
    position: absolute;
    inset-block-start: 50%;
    inset-inline-start: calc(100% + var(--sp-100));
    translate: 0 -50%;
    display: flex;
  }

  /* On `medium`: a field's look, the way into the dialog search; its words give way first. */
  .seek {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    min-inline-size: 0;
    block-size: var(--density-control-sm-min);
    padding-inline: var(--sp-100);
    border: var(--bw-hairline) solid var(--border-strong);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    color: var(--text-secondary);
    font: inherit;
    font-size: var(--fs-075);
    cursor: text;
  }

  .seek:hover { border-color: var(--text-secondary); }

  .seek:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }

  .seek-word { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-inline-size: 0; }

  /* The mark's box decides the link's: the focus ring fits it, and a long name is cut inside it. */
  .home {
    display: inline-flex;
    align-items: center;
    min-inline-size: 0;
    color: var(--text-primary);
    text-decoration: none;
  }

  /* Rule 5, on every focusable thing in the frame. */
  a:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
    border-radius: var(--r-xs);
  }

  .body { display: flex; flex: 1; min-width: 0; }

  /* The pinned navigation, from `expanded`: as wide as the token says, and it stays in view while
     the page scrolls under the bar. One screen tall, so a long tree does not lengthen the page. */
  .sidenav {
    /* The frame is its own plane (ADR-0063 decision 3): the bar and the bottom bar already take
       the surface, and a navigation on the content's canvas read as an indented part of the page
       rather than as the frame around it. */
    background: var(--bg-surface);
    /* A column, so that the navigation's own foot band reaches the bottom of it. */
    display: flex;
    flex-direction: column;
    position: sticky;
    inset-block-start: calc(var(--layout-appbar-height) + var(--bw-hairline));
    flex: none;
    /* The token is the whole column, padding included: at exactly `expanded` the content beside
       it has to be `medium` wide, or the page head folds as if on a phone. */
    box-sizing: border-box;
    inline-size: var(--nav-width, var(--layout-sidenav-width));
    /* The bar's own height is the token plus its hairline: a column one hairline too tall made
       every page one hairline too long, and the column moved by it whenever the page scrolled. */
    block-size: calc(100dvh - var(--layout-appbar-height) - var(--bw-hairline));
    min-width: 0;
    /* Its own regions pad and scroll - the levels' top and foot stay, the middle scrolls; an
       area's level does the same - so every column pads alike and the column itself pads nothing
       (the navigation concept §2.1). */
    padding: 0;
    overflow: visible;
    border-inline-end: var(--bw-hairline) solid var(--border-subtle);
  }

  /* Folded to its marks: the same tree, clipped to the rail's width. Nothing is removed and the
     keyboard reaches every row; only the words wait for the fold to open. The hairline is added
     to the rail, not taken from it: an odd column put every centred mark half a pixel off. */
  .sidenav[data-rail] { inline-size: calc(var(--layout-sidenav-rail) + var(--bw-hairline)); }

  /* The peek: the whole sidebar over the content, from the rail's edge, until the pointer leaves.
     The column is sticky, so it is a stacking context of its own and the peek's rank is the
     column's: raised to the overlay layer, above every sticky bar of the page (a view's tabs, a
     board's heads), below the dialogs and sheets of the top layer. */
  .sidenav[data-peek] { z-index: var(--z-overlay); }

  .sidenav[data-peek] :global(> .column) {
    position: absolute;
    inset-block: 0;
    inset-inline-start: 0;
    inline-size: var(--nav-width, var(--layout-sidenav-width));
    background: var(--bg-surface);
    border-inline-end: var(--bw-hairline) solid var(--border-subtle);
    box-shadow: var(--shadow-overlay);
    z-index: var(--z-overlay);
  }

  main { flex: 1; min-width: 0; padding: var(--sp-300); }

  /* A page that draws its own edges takes the region whole: no padding around it and no reading
     measure, because a canvas is not a document (`page.svelte.ts`). */
  main[data-filled] { padding: 0; }

  main[data-filled] .content { max-inline-size: none; }

  /* From `expanded`, where a filled page keeps its own panel beside its canvas, the region is a
     **height** as well as a width (design-system.md §11.1): the page is one screen and
     what scrolls is inside it, so the frame grows no second scrollbar underneath and a panel as
     tall as the region really ends where the region does - the rule editor's ended below the
     window by the height of everything above it. `min-block-size: 0` down the flex chain, or the
     automatic minimum size lets the region grow with its content anyway. Below that the page
     scrolls as every page does: the details are a sheet there, and a bar that scrolls away
     leaves the canvas the screen. A page whose head holds its primary - *Create hub* - is bounded
     from `medium` (`page.fill('medium')`), so the head stays while its content scrolls. A window
     lower than `medium` is wide is never bounded: the head and the canvas scroll with the page,
     or the head would be cut off with no way to reach it (WCAG 1.4.10). */
  /* design-system-lint-ignore: `primitive.breakpoint.expanded` (905px) and `medium` (600px); a media query cannot read a custom property. */
  @media (width >= 905px) and (height >= 600px) {
    .frame[data-filled] { box-sizing: border-box; block-size: 100dvh; min-block-size: 0; }

    .frame[data-filled] .body { min-block-size: 0; }

    main[data-filled] { min-block-size: 0; overflow: hidden; }

    main[data-filled] .content { block-size: 100%; }
  }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width >= 600px) and (height >= 600px) {
    .frame[data-filled='medium'] { box-sizing: border-box; block-size: 100dvh; min-block-size: 0; }

    .frame[data-filled='medium'] .body { min-block-size: 0; }

    main[data-filled='medium'] { min-block-size: 0; overflow: hidden; }

    main[data-filled='medium'] .content { block-size: 100%; }
  }

  main:focus { outline: none; }

  /* Above `xlarge` the content is capped and centred rather than stretched across the screen;
     the cap is the token's and applies from wherever the screen is wider than it. */
  .content { max-inline-size: var(--layout-content-max); margin-inline: auto; }

  /* Below `medium` the bottom bar is fixed over the end of the page, so the page ends above it -
     the last row of a list is reachable rather than under the bar. Only where there is a bar:
     the bar is drawn for a session, and a frame that reserved its height signed out ended the
     sign-in screen 56 px above the bottom of the screen with nothing in the gap. The token's
     value is written out because a media query cannot read a custom property; it is
     `primitive.breakpoint.medium` and nothing else, and the token remains the source. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .frame[data-bottombar] { padding-block-end: calc(var(--layout-bottombar-height) + env(safe-area-inset-bottom, 0)); }

    main { padding: var(--sp-200); }

    /* A page head pins its primary action above the bottom bar here (`PageHeader`), over the
       page; the page ends a control's height and a gap further down, so its last row can be
       scrolled out from under that button. */
    main:not([data-filled]) .content { padding-block-end: calc(var(--density-control-md-min) + var(--sp-200)); }
  }

  .skip {
    display: inline-block;
    padding: var(--sp-100) var(--sp-200);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    color: var(--text-primary);
    font-weight: var(--fw-medium);
  }

  .skip:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  /* Announced and not drawn. What it says is already on the screen — the row is where it now is —
     so printing it as well would be noise for every reader who can see the list. */
  .announcement {
    position: absolute;
    inline-size: var(--sp-025);
    block-size: var(--sp-025);
    margin: calc(var(--sp-025) * -1);
    padding: 0;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
    border: 0;
  }

  .confirmed { margin-block-end: var(--sp-200); }
</style>
