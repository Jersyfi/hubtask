// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { IndexedDbStorage, databaseNameFor } from '@hubtask/sync-engine';

import type { Platform } from './index.ts';
import { pageLanguages, saveByLink } from './page.ts';
import { API_PATH } from './server.ts';
import { browserStorage, heldUnsent, lastingStorage, tokenStore } from './tokenStore.ts';
import {
  HOP_PATH,
  addressOf,
  entryList,
  handoverFragment,
  hopFragment,
  readHandover,
  readHop,
  type DeviceWorkspaces,
  type ListStorage,
} from './workspaces.ts';

/**
 * The browser: the primary target (ADR-0033), and the one with the narrowest promises — offline
 * here is a best-effort cache, never the offline guarantee, which belongs to the shells
 * (ADR-0031).
 *
 * The session pair lives in `sessionStorage`, and `tokenStore.ts` carries the reasoning: it
 * survives a reload and dies with the tab (identity.md §14.4), which is all this target
 * promises. A shell holds its pair in the platform keystore instead, and this is the only file
 * that has to change for that (ADR-0031).
 */
const store = tokenStore(browserStorage());
const held = heldUnsent(lastingStorage());

/**
 * The browser's name, from what it says about itself. Coarse on purpose: this is a label a person
 * reads in a device list, not a fingerprint, and a browser that lies about itself is answered
 * with what it said.
 */
function browserName(): string {
  const agent = navigator.userAgent;
  const browser = /Firefox\//.test(agent) ? 'Firefox'
    : /Edg\//.test(agent) ? 'Edge'
    : /OPR\//.test(agent) ? 'Opera'
    : /Chrome\//.test(agent) ? 'Chrome'
    : /Safari\//.test(agent) ? 'Safari'
    : 'Browser';
  const system = /Windows/.test(agent) ? 'Windows'
    : /Android/.test(agent) ? 'Android'
    : /iPhone|iPad/.test(agent) ? 'iOS'
    : /Mac OS X/.test(agent) ? 'macOS'
    : /Linux/.test(agent) ? 'Linux'
    : undefined;
  return system ? `${browser} on ${system}` : browser;
}

/**
 * The device's list of workspaces in the browser (`workspaces.ts`). `localStorage`, not the tab's
 * `sessionStorage`: the list is what this browser remembers, and it holds no credential.
 */
function localList(): ListStorage | undefined {
  try {
    return globalThis.localStorage;
  } catch {
    return undefined;
  }
}
const list = entryList(localList());

/** Drops a fragment once read: replaced rather than pushed, so Back does not bring it back. */
function dropFragment(): void {
  history.replaceState(history.state, '', location.pathname + location.search);
}

// A workspace's address arrived at from the list's home takes the copy handed over with it.
// (A module a test imports outside a page has no address to read.)
const handedOver = typeof location === 'undefined' ? undefined : readHandover(location.hash);
if (handedOver !== undefined) {
  list.replace(handedOver);
  dropFragment();
}

const workspaces: DeviceWorkspaces = {
  list: () => list.all(),
  drop: (entry) => list.drop(entry),
  keep: (entry) => list.keep(entry),
  // Replaced, not pushed: the redirect there and back is invisible (UC-ID-25, the approved preview),
  // and Back from the workspace must not land on it.
  remember: (entry, installation, path) =>
    location.replace(`${installation}${HOP_PATH}${hopFragment({ kind: 'add', entry, path })}`),
  forget: (host, installation, back, path) => {
    list.forget(host);
    if (back !== undefined) location.replace(`${installation}${HOP_PATH}${hopFragment({ kind: 'forget', host, back, path })}`);
  },
  open: (host, installation) => location.assign(`${installation}${HOP_PATH}${hopFragment({ kind: 'open', host })}`),
  takeHop: () => {
    if (location.pathname !== HOP_PATH) return undefined;
    const hop = readHop(location.hash);
    dropFragment();
    return hop;
  },
  leave: (host, path) =>
    location.replace(`${addressOf(host, location)}${path}${handoverFragment(list.all().map((each) => each.entry))}`),
};

// One store, and with it one connection, for each account while the page is open: a store asked for
// anew opens a connection nothing would close, and every live document asks for its account's.
const stores = new Map<string, IndexedDbStorage>();

function storeOf(accountId: string): IndexedDbStorage {
  const name = databaseNameFor(window.location.origin, accountId);
  const store = stores.get(name) ?? new IndexedDbStorage(name);
  stores.set(name, store);
  return store;
}

export const platform: Platform = {
  target: 'browser',

  replicaEntries: 100_000,
  // Relative: the bundle and the API come from one origin (ADR-0028), so there is no host to name.
  apiBase: API_PATH,
  webOrigin: globalThis.location?.origin ?? '',

  // Answering `undefined` rather than an empty string is the difference between "no credential"
  // and "a credential that is empty", and only one of those is ever true.
  bearer: () => store.read(),

  refreshToken: () => store.readRefresh(),

  holdSession: (pair) => store.write(pair),

  renewSession: (pair) => store.rotate(pair),

  releaseBearer: () => store.clear(),

  // A navigation rather than a new window: the target answers `Content-Disposition: attachment`,
  // so the browser downloads and the page the reader was on stays where it was. A window opened
  // from an asynchronous callback is also the shape popup blockers refuse, and minting the target
  // when it is clicked makes the callback asynchronous by definition.
  openDownload: (url) => window.location.assign(url),

  preferredLanguages: pageLanguages,

  // The database is named after this origin and the account (ADR-0033 §4): the API is this
  // origin's (ADR-0028), so two installations on two hosts never share a copy, and two accounts on
  // one never do. A browser that refuses IndexedDB - a private window, a policy - answers nothing,
  // and the engine then runs online-only.
  storageFor: (accountId) => {
    try {
      return storeOf(accountId);
    } catch {
      return undefined;
    }
  },

  // Not encrypted, so it holds no file captured offline (ADR-0033 §4), and has no key to forget:
  // the engine's reset deletes the database itself.
  holdsFiles: false,
  firstSynchronisation: 'snapshot',
  forgetCopy: async () => {},

  rememberAccount: (id) => {
    const previous = held.takeHeldUnsent();
    if (previous && previous !== id) {
      // Somebody else signs in on this browser: the changes the last one left unsent are theirs,
      // and they go with their store rather than waiting in it for a sign-in that is not coming.
      void storeOf(previous).clear().catch(() => {});
    }
    store.rememberAccount(id);
  },

  holdUnsentOf: (id) => held.holdUnsentOf(id),

  rememberElevation: (until) => store.rememberElevatedUntil(until),

  elevatedUntil: () => store.readElevatedUntil(),
  lastAccount: () => store.readAccount(),

  deviceName: browserName,

  devicePlatform: 'web',

  workspaces,

  saveFile: saveByLink,

  saveStream: async (fileName) => {
    // The File System Access picker, where the browser has one; the DOM library does not type it.
    const picker = (window as { showSaveFilePicker?: (options: { suggestedName: string }) => Promise<SavePick> })
      .showSaveFilePicker;
    if (typeof picker !== 'function') return undefined;
    try {
      const handle = await picker.call(window, { suggestedName: fileName });
      return await handle.createWritable();
    } catch (cause) {
      if (cause instanceof DOMException && cause.name === 'AbortError') return null;
      // Refused for another reason (no press left, a policy): the file is still owed, by saveFile.
      return undefined;
    }
  },
};

/** The part of a picked file handle this seam uses. */
interface SavePick {
  createWritable(): Promise<WritableStream<Uint8Array>>;
}
