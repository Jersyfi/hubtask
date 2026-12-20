// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the installation says about itself, read once and held.
 *
 * `/meta/capabilities` is the one thing the client configures itself from: item types and their
 * capability profiles, view layouts, the query fields the filter editor is built from, the
 * supported locales and their direction, the role matrix, the limits. Nothing here may be
 * hard-coded against it — a list somebody typed is a list that is wrong on the installation that
 * has one more.
 *
 * It is a module rather than a `resource()` in a component for one reason: *once*. The engine
 * already keeps one state per path and loads it only when idle, so a second component asking
 * would not fetch twice — but the manifest is also read at boot, before anything is mounted, and
 * what it answers changes the language of the first paint.
 *
 * It is unauthenticated (`security: []` in the contract), so it works before anybody signs in —
 * which is what makes it the right thing to read first. **Once is not the same as once per page**,
 * though, and that is the difference: the *route* takes no credential, the *request* carries
 * whatever bearer this tab still holds, and a stale one is answered `401` rather than anonymously
 * (`presentation/rest/Auth.go`: a credential that was presented is always verified). That `401`
 * ends the session, `engine.reset()` clears this subscription with every other, and a `failed`
 * entry is never loaded again by `subscribe` — so the whole application went on running against a
 * manifest it does not have until somebody reloaded the page. And the read is scoped by the
 * caller (`GetCapabilities`: the installation's scope when anonymous, the actor's when not), so
 * even an anonymous read that *succeeds* is not the manifest that applies after a sign-in.
 *
 * Hence one `refresh`, which re-listens before it reads: every change of actor asks again, as that
 * actor, and there is no second method that reads into an entry nobody hears.
 */

import type { Capabilities, ResourceState, TransportError } from '@hubtask/sync-engine';

import type { SupportedLocale } from '../i18n/locale.ts';
import { engine } from './engine.ts';
import { fetchStructureAfresh, useBound, useOfflineMoves } from './replica.ts';

/**
 * Every re-read names the copy it holds, and an unchanged manifest comes back as a `304` without a
 * body (api-guidelines.md §1, item 4). The copy is the engine's, in memory: the answer stays
 * `no-store`, and a reset - every change of actor - holds none.
 */
const READ = { path: '/meta/capabilities', revalidate: true } as const;

class Manifest {
  #state = $state<ResourceState<Capabilities>>({ status: 'idle' });
  #failure = $state<TransportError | undefined>(undefined);
  /**
   * Whether the last manifest that arrived offered the setup. Kept across a reload of the
   * manifest: a refused setup resets the engine, which reads the manifest again, and the card -
   * with everything typed into it - must not give way to the sign-in card for the moment that
   * takes.
   */
  #setupOpen = $state(false);
  /** The listener registered with the engine, so that a second `start` replaces the first. */
  #stop: (() => void) | undefined;

  get state(): ResourceState<Capabilities> {
    return this.#state;
  }

  /** Whether anything it says may be relied on. Everything else here answers from a guess. */
  get isRead(): boolean {
    return this.#state.status === 'ready';
  }

  /**
   * Why the last read failed, until one succeeds. What a screen renders instead of guessing.
   *
   * **Held rather than read off `state`**, and for the reason the engine itself gives for not
   * publishing `loading` over `ready`: it re-reads an unanswered resource whenever the stream
   * comes back, and that read publishes `loading` over the failure. A screen reading the live
   * state alone therefore showed a skeleton, then the sentence, then a skeleton again, for as long
   * as the server was down — and the retry button went with it, mid-press. A read in flight over a
   * known failure is not news; what is on screen stays until there is an answer.
   */
  get failure(): TransportError | undefined {
    return this.#failure;
  }

  /** The manifest itself, or `undefined` while it is being read or if it could not be. */
  get value(): Capabilities | undefined {
    return this.#state.status === 'ready' ? this.#state.data : undefined;
  }

  /**
   * Whether this account may reach the level above the workspaces (ADR-0070 §1).
   *
   * **Read, never compiled in**, and `false` until the manifest says otherwise — the third value
   * every capability question here has: not yet known is not "yes". A way into `/instance` is drawn
   * only when this is true, and is **absent** rather than disabled when it is not: an account that
   * is not in the operator register was never going to have it, and `CapabilityGate` is for a
   * refusal somebody might otherwise have expected.
   */
  /**
   * Whether this installation is still waiting for its first start's setup (UC-INS-01): no
   * workspace, nobody in the operator register. Not yet known is not "yes" - the sign-in card is
   * drawn until the manifest says otherwise.
   */
  get isSetupOpen(): boolean {
    return this.#setupOpen;
  }

  /**
   * Whether this installation runs more than one workspace: they are told apart by their short
   * name, which the setup then asks for, and only then are workspaces created, suspended and
   * deleted from the installation level - in single mode the one workspace is the installation,
   * and the server refuses all three. `false` until the manifest says `multi`.
   */
  get isMultiTenant(): boolean {
    return this.value?.tenancy_mode === 'multi';
  }

  /**
   * Whether a new workspace is given a host the operator names rather than a subdomain under the
   * installation's own address (ADR-0095 §6). `false` until the manifest says `assigned`, so the
   * short name is asked as it always was.
   */
  get hasAssignedHosts(): boolean {
    return this.value?.workspace_hosts === 'assigned';
  }

  /**
   * Whether this installation runs exactly one workspace by design (`single`). `false` until the
   * manifest says so, so nothing is moved on a guess.
   */
  get isSingleTenant(): boolean {
    return this.value?.tenancy_mode === 'single';
  }

  get isInstanceReachable(): boolean {
    return this.value?.instance?.reachable === true;
  }

  /**
   * The locales this installation has, in the shape the renderer resolves against.
   *
   * Empty until the manifest arrives, and empty is the honest answer rather than a default: a
   * client that assumed English until told otherwise would be asserting something about the
   * installation it has not read yet. `resolveLocale` falls back to the source language on its
   * own, which is the same outcome without the assertion.
   */
  get supportedLocales(): SupportedLocale[] {
    const declared = this.value?.supported_locales ?? [];
    // Tolerant of an older server that answered the entry without its metadata (the contract
    // typed `week_start` and added `decimal_separator` in 0.8.0): a locale that states no
    // direction is left to right, and the two other facts are simply absent.
    return declared
      .filter((entry): entry is (typeof declared)[number] => typeof entry?.locale === 'string')
      .map((entry) => ({
        locale: entry.locale,
        direction: entry.direction === 'rtl' ? 'rtl' : 'ltr',
        week_start: entry.week_start,
        decimal_separator: entry.decimal_separator,
      }));
  }

  /**
   * Starts the one read, and returns the function that stops listening.
   *
   * It holds the manifest and applies nothing. What the supported locales *do* - decide which
   * language the document speaks and which way it runs - happens in one place in the frame, which
   * is the only place that also knows the account's preference; a data module that set an
   * attribute of its own would be the second answer to "which locale".
   */
  start(): () => void {
    this.#stop?.();
    const stop = engine.subscribe<Capabilities>(READ, (next) => {
      this.#state = next;
      if (next.status === 'failed') this.#failure = next.error;
      else if (next.status === 'ready') {
        this.#failure = undefined;
        this.#setupOpen = next.data.features?.['setup_open'] === true;
        // What the replica marks hidden is held to the installation's types (replica.ts).
        useBound(next.data.item_types);
        // A move is queued offline only where the server applies it from the queue (replica.ts).
        useOfflineMoves(next.data.features);
        // A copy taken before the server answered `structure` is fetched afresh, once (replica.ts).
        void fetchStructureAfresh(engine, next.data.features);
      }
    });
    this.#stop = stop;
    return () => {
      stop();
      if (this.#stop === stop) this.#stop = undefined;
    };
  }

  /**
   * Reads it again, as whoever is signed in now. A retry after a failure, and every change of
   * actor.
   *
   * **The listener first**, and that is the trap: `engine.reset()`
   * clears every listener there is, so a refresh on its own would read the manifest into an entry
   * nobody hears and leave this module publishing the state it failed in — for the life of the
   * page. Subscribing to an entry the reset removed starts the read by itself, which is why the
   * read below is only for the entry that survived: the one a retry is about.
   */
  async refresh(): Promise<void> {
    this.start();
    if (this.#state.status !== 'loading') await engine.refresh<Capabilities>(READ);
  }
}

export const manifest = new Manifest();
