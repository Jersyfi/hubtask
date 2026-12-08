// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The workspace as the people inside it see it, and the four things they may change.
 *
 * **`/tenant`, not `/admin/tenants`.** That listing crosses workspaces and belongs to the
 * installation operator; this answers one workspace to the people inside it and answers no other.
 *
 * **Merge-patch, so only what moved is sent.** An absent key changes nothing, and an explicit
 * `null` reads as absent rather than as "clear it". The one field with an absent state, the week
 * start, is cleared with the empty string; a workspace always has a name, a locale and a zone.
 *
 * **The version travels.** A concurrent write is refused rather than silently overwritten
 * (ADR-0025), which is what the `If-Match` here is for.
 */

import type {
  Container,
  MainAddressSwitch,
  OwnDomain,
  ResourceState,
  TenantAddressChange,
  WorkspaceAddress,
  WorkspaceAddressChanged,
  WorkspaceBranding,
  WorkspaceStructure,
  WorkspaceStructureChange,
} from '@hubtask/sync-engine';

import { TOUCHED } from './config.svelte.ts';
import type { SignInPolicy } from './signinpolicy.svelte.ts';
import { engine } from './engine.ts';
import { stepUp } from './stepup.svelte.ts';

const PATH = '/tenant';

/**
 * The first start's set, as `StarterSet` takes it: names in the reader's language. With
 * `template` the set is built on that template, its preset left to the workspace's default.
 */
export interface StarterSetBody {
  readonly hub_name: string;
  readonly hub_preset?: 'LIST' | 'TASKS' | 'PROJECT' | 'FLOW';
  readonly collections: readonly {
    readonly name: string;
    readonly preset?: 'LIST' | 'TASKS' | 'PROJECT' | 'FLOW';
    /** Titles of sample entries made in it, marked as the hub's samples. */
    readonly samples?: readonly string[];
  }[];
  readonly template?: string;
  readonly answers?: Readonly<Record<string, string>>;
  readonly samples?: boolean;
  readonly acknowledge?: boolean;
}

/** The workspace, as `Workspace` answers it. */
export interface Workspace {
  readonly id: string;
  readonly slug: string;
  readonly display_name: string;
  readonly status: string;
  readonly default_locale: string;
  readonly default_time_zone: string;
  readonly require_admin_totp: boolean;
  /** The backup target the audit chain's end is anchored to once a day; null or absent is off. */
  readonly audit_anchor_target_id?: string | null;
  readonly created_at: string;
  readonly updated_at?: string | null;
  readonly version: number;
  /**
   * Whether to offer a private hub at all: true where the workspace has more than one person.
   * A workspace of one has nobody to keep a hub from (UC-ID-16 check 8).
   */
  readonly private_hubs_offered?: boolean;
  /**
   * Whether more than one person can act here: where private hubs, and the switch that allows
   * them, mean anything at all (UC-ID-16 checks 7, 8).
   */
  readonly several_people?: boolean;
  /** The rules in force; `private_hubs` is whether people here may keep a hub, and notes, to themselves. */
  readonly sign_in_policy?: Pick<SignInPolicy, 'private_hubs'>;
  /** The day this workspace's weeks start on for a member who chose none; absent where it decided none. */
  readonly default_week_start?: string | null;
  /** What the installation set as the default language, zone and week start - only what it decided. */
  readonly installation_defaults?: {
    readonly locale?: string;
    readonly time_zone?: string;
    readonly week_start?: string;
  };
  /** The workspace's structure: what every hub inherits, its locks, its default preset. */
  readonly structure?: WorkspaceStructure;
  /** Whether to ask this reader, once, what the workspace is used for (UC-WRK-30 check 5). */
  readonly starter_offered?: boolean;
  /** Whether the first start was skipped while nothing was made since: Today offers it again (§3.3). */
  readonly starter_skipped?: boolean;
  /** The main address, and whether this reader may change it now (UC-INS-19 check 3). */
  readonly address?: WorkspaceAddress;
  /** Its own logo, symbol and header choice, and whether it may show them (UC-INS-22). */
  readonly branding?: WorkspaceBranding;
}

/** What may move. Every key optional, which is what merge-patch means. */
export interface WorkspaceChange {
  display_name?: string;
  default_locale?: string;
  default_time_zone?: string;
  /** The empty string clears it. */
  default_week_start?: string;
}

class WorkspaceStore {
  #state = $state<ResourceState<Workspace>>({ status: 'idle' });

  get state(): ResourceState<Workspace> {
    return this.#state;
  }

  get workspace(): Workspace | undefined {
    return this.#state.status === 'ready' ? this.#state.data : undefined;
  }

  /**
   * The week start's link above the account: the workspace's own day, otherwise the installation's
   * default - the same link the server resolves for this reader (i18n-l10n.md §4).
   */
  get weekStartAbove(): string | null {
    const held = this.workspace;
    return held?.default_week_start || held?.installation_defaults?.week_start || null;
  }

  /**
   * Whether a person keeps notes of their own here (UC-DOC-19 check 2): where private hubs are
   * allowed. A workspace of one offers nobody *Private* (UC-ID-16 check 8), yet its one person
   * keeps their notes; its rule then answers, on by default where no level above states one.
   */
  get ownNotesOffered(): boolean {
    const held = this.workspace;
    if (!held) return false;
    if (held.private_hubs_offered === true) return true;
    return held.several_people === false && (held.sign_in_policy?.private_hubs?.value ?? true);
  }

  /** Starts the read. **From `untrack`**, for the reason every other store records. */
  open(): () => void {
    return engine.subscribe<Workspace>({ path: PATH }, (next) => {
      this.#state = next;
    });
  }

  /**
   * Writes what moved.
   *
   * The `ETag` the read carried is presented as `If-Match`: two administrators on the same screen
   * is the ordinary case, and the second one's save has to be refused rather than quietly winning.
   */
  /**
   * Changes the workspace's structure: its default preset, its locks (UC-WRK-30 check 4). The
   * workspace's version is the If-Match, as for `change`.
   */
  async changeStructure(body: WorkspaceStructureChange): Promise<WorkspaceStructure> {
    const etag = this.#state.status === 'ready' ? this.#state.etag : undefined;
    return engine.mutate<WorkspaceStructure>('PATCH', `${PATH}/structure`, body, { ifMatch: etag, invalidates: [PATH] });
  }

  /**
   * Answers the first start's question for good, answered or skipped (UC-WRK-30 check 5). Called
   * before the starter set is created, so an interruption never makes the set twice.
   */
  async closeStarter(): Promise<void> {
    await engine.mutate<void>('POST', `${PATH}/starter:close`, undefined, { invalidates: [PATH] });
  }

  /**
   * The first start answered with its set (UC-WRK-30 check 5): the hub, its collections and the
   * close land in one transaction or not at all. The same key on a retry replays the hub rather
   * than making a second set; the answer is the hub.
   */
  async applyStarter(body: StarterSetBody, idempotencyKey: string): Promise<Container> {
    // A template's set changes the configuration too: what any apply of it changes is read anew.
    return engine.mutate<Container>('POST', `${PATH}/starter:apply`, body, {
      idempotencyKey,
      invalidates: body.template ? [...new Set([PATH, '/containers', ...TOUCHED])] : [PATH, '/containers'],
    });
  }

  /**
   * The owner changes the workspace's address where the installation allows it (UC-INS-19 check 3),
   * or with `dry_run` asks what the change would be. The change takes a proof by password or
   * provider, which the refusal names; it ends every session here, this one included.
   */
  async changeAddress(change: TenantAddressChange): Promise<WorkspaceAddressChanged> {
    const path = `${PATH}:change-address`;
    if (change.dry_run) {
      return engine.mutate<WorkspaceAddressChanged>('POST', path, change, { invalidates: [] });
    }
    return stepUp.around((stepUpToken) =>
      engine.mutate<WorkspaceAddressChanged>('POST', path, change, { stepUpToken, invalidates: [PATH] }),
    );
  }

  /**
   * The owner sets up an own domain where the installation allows it (UC-INS-15), and is answered
   * the two records that prove it. Verification runs by itself on the server.
   */
  async setUpOwnDomain(domain: string): Promise<OwnDomain> {
    return engine.mutate<OwnDomain>('PUT', `${PATH}/own-domain`, { domain }, { invalidates: [PATH] });
  }

  /**
   * The owner moves the main address to the active own domain (`'own'`) or back to the subdomain
   * (`'back'`), or with `dry_run` asks what the move would be (UC-INS-15 checks 6 and 8). Either
   * takes a proof by password or provider and ends every session here, this one included.
   */
  async moveMainAddress(direction: 'own' | 'back', body: MainAddressSwitch): Promise<WorkspaceAddressChanged> {
    const path = `${PATH}/own-domain:${direction === 'own' ? 'make-main' : 'switch-back'}`;
    if (body.dry_run) {
      return engine.mutate<WorkspaceAddressChanged>('POST', path, body, { invalidates: [] });
    }
    return stepUp.around((stepUpToken) =>
      engine.mutate<WorkspaceAddressChanged>('POST', path, body, { stepUpToken, invalidates: [PATH] }),
    );
  }

  /** The owner removes the own domain; a blocked one leaves this view and stays blocked. */
  async removeOwnDomain(): Promise<void> {
    await engine.mutate<void>('DELETE', `${PATH}/own-domain`, undefined, { invalidates: [PATH] });
  }

  async change(body: WorkspaceChange): Promise<Workspace> {
    const etag = this.#state.status === 'ready' ? this.#state.etag : undefined;
    return engine.mutate<Workspace>('PATCH', PATH, body, {
      ifMatch: etag,
      invalidates: [PATH],
    });
  }
}

export const workspace = new WorkspaceStore();
export { PATH as workspacePath };
