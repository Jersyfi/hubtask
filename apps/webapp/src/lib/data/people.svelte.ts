// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The people a screen may name, and who holds which role where.
 *
 * The composition of the path is in `people.ts`, which is pure and tested; this is the half that
 * reads. It holds two things: the memberships at each scope it has been asked about, and the
 * members of each group those memberships name.
 *
 * **One read per scope, shared.** A hub's members screen and an entry's assignee picker both want
 * the hub's memberships, and they get one request between them because both ask for the same path
 * and the engine keys on it.
 *
 * **A group is read once.** Group membership does not change while somebody chooses an assignee,
 * and re-reading it per picker would be a request per keystroke's worth of nothing.
 */

import type { GroupDetail, InvitationDelivery, Membership, MembershipPage, MembershipRole, MembershipScope, SignInDetail } from '@hubtask/sync-engine';

import { actor } from './account.svelte.ts';
import { accounts } from './accounts.svelte.ts';
import { containers } from './containers.svelte.ts';
import { engine } from './engine.ts';
import { roleFromViewer } from './hubviewer.ts';
import { reachOf } from './paging.ts';
import { stepUp } from './stepup.svelte.ts';
import { MEMBERSHIP_TOUCHES } from './touches.ts';
import { customRoleOf, handedOverLink } from '../people/invitation.ts';
import { roles } from './roles.svelte.ts';
import { administratorsOf, candidatesOf, effectiveRole, groupsNamedBy, holdersOf, membershipsPath, readWhole, scopeAnswer, scopesAlong, scopesInForce, type Holder, type Path, type Scope } from './people.ts';

/** A membership write changes who may be named, and therefore every list composed from one. */
const TOUCHES = MEMBERSHIP_TOUCHES;

class People {
  /** One entry per scope path, so two screens asking the same question share one read. */
  #scopes = $state<Record<string, readonly Membership[]>>({});
  /**
   * The scopes whose read was refused: the reader holds no role that reads there, so nothing of
   * theirs is there (`effectiveRole`). Kept apart from an empty answer, which is the same for the
   * reader and not the same for the list of others.
   */
  #refused = $state<Record<string, true>>({});
  /**
   * The scopes whose read ended without a whole answer and without a refusal: a failed read, or
   * one that stopped at a page that did not arrive. Their roles stay unknown (`roleOf`); a caller
   * that must decide now reads this and decides without them (`hasUnansweredAlong`).
   */
  #unanswered = $state<Record<string, true>>({});
  /** What the server says the reader may grant at each scope it was asked about. */
  #grantable = $state<Record<string, readonly MembershipRole[]>>({});
  #complete = $state<Record<string, boolean>>({});
  /** How many memberships each scope holds, where the answer counted them (page-system D-1). */
  #totals = $state<Record<string, number | undefined>>({});
  /** The accounts in each group a membership named. */
  #groups = $state<Record<string, readonly string[]>>({});
  #openScopes = new Map<string, () => void>();
  #askedGroups = new Set<string>();
  /** The scopes being read on to their last page. */
  #walking = new Set<string>();

  /**
   * Starts reading every scope along a path, and stops when the caller lets go.
   *
   * Idempotent per scope: a second caller asking for the same path adds a reference rather than a
   * subscription, because the engine already shares the entry and a second subscribe would only
   * add a listener that says the same thing.
   */
  open(path: Path): () => void {
    const scopes = scopesAlong(path);
    for (const scope of scopes) this.#openScope(scope);
    return () => {};
  }

  /** Starts one scope on its own — what the members screen of a hub or a collection needs. */
  openScope(scope: Scope): () => void {
    this.#openScope(scope);
    return () => {};
  }

  /**
   * The memberships in force along a path: every scope's rows, from the workspace downwards - and
   * none of the workspace's where the path runs through a private hub, which they do not reach.
   */
  along(path: Path): readonly Membership[] {
    const isPrivate = path.hubId ? containers.find(path.hubId)?.private === true : false;
    return scopesInForce(path, isPrivate).flatMap((scope) => this.#scopes[membershipsPath(scope)] ?? []);
  }

  /**
   * Every account the memberships read so far name, whichever scope they were read at - the people
   * this reader knows of in the workspace. What a members dialog offers to grant a role to: a person
   * not yet on the path, holding a role only on another hub, is still somebody to give one here
   * (UC-WRK-21 check 4).
   */
  known(): readonly string[] {
    const ids = new Set<string>();
    for (const rows of Object.values(this.#scopes)) {
      for (const membership of rows) if (membership.account_id) ids.add(membership.account_id);
    }
    accounts.resolve([...ids]);
    return [...ids];
  }

  /**
   * The reader's effective role along a path - the role the server decides an entry by - or
   * `undefined` while any part of the answer is still out (`effectiveRole`), a scope whose later
   * pages are still being read included (`scopeAnswer`). Opens nothing: the
   * caller has opened the path, as every screen reading people along one does.
   *
   * A path through a hub whose standing is not yet known is unknown too: on a private hub the
   * workspace's roles do not count, and counting them before knowing would offer what is refused.
   */
  roleOf(path: Path, accountId: string | undefined, order: readonly string[]): string | null | undefined {
    if (path.hubId && !containers.find(path.hubId)) return undefined;
    // The reader's own role at a hub comes with the hub list (`viewer`), so no hub is read for it.
    const viewed = path.hubId && !path.collectionId && !path.itemId && accountId !== undefined && accountId === actor.account?.id
      ? roleFromViewer(containers.viewers, path.hubId)
      : undefined;
    if (viewed) return viewed;
    const isPrivate = path.hubId ? containers.find(path.hubId)?.private === true : false;
    const answers = scopesInForce(path, isPrivate).map((scope) => {
      const key = membershipsPath(scope);
      return scopeAnswer(this.#scopes[key], this.#complete[key] ?? false, this.#refused[key] ?? false);
    });
    this.#resolveGroups(answers.flatMap((answer) => (Array.isArray(answer) ? answer : [])));
    return effectiveRole({ answers, accountId, groupMembers: this.#groups, order });
  }

  /**
   * Whether a scope in force along a path was read and gave no whole answer - it failed other than
   * by a refusal - so `roleOf` stays unknown there until a later read answers.
   */
  hasUnansweredAlong(path: Path): boolean {
    const isPrivate = path.hubId ? containers.find(path.hubId)?.private === true : false;
    return scopesInForce(path, isPrivate).some((scope) => this.#unanswered[membershipsPath(scope)] === true);
  }

  /** Reads again each scope along a path that gave no whole answer (`hasUnansweredAlong`). */
  async askAgain(path: Path): Promise<void> {
    const isPrivate = path.hubId ? containers.find(path.hubId)?.private === true : false;
    const keys = scopesInForce(path, isPrivate).map(membershipsPath).filter((key) => this.#unanswered[key] === true);
    await Promise.allSettled(keys.map((key) => engine.refresh<MembershipPage>({ path: key })));
  }

  /** Who may be named on an entry at this path: the accounts, with the groups expanded. */
  candidates(path: Path): readonly string[] {
    const memberships = this.along(path);
    this.#resolveGroups(memberships);
    const ids = candidatesOf(memberships, this.#groups);
    // The names come from the accounts cache, which is where every other screen gets them.
    accounts.resolve(ids);
    return ids;
  }

  /**
   * Who may change the workspace, of the workspace's memberships read so far (`open({})` first):
   * whom *Ask an administrator* names. Empty where the reader may not read them.
   */
  administrators(may: (role: MembershipRole) => boolean): readonly string[] {
    const memberships = this.#scopes[membershipsPath({ scopeType: 'TENANT' })] ?? [];
    this.#resolveGroups(memberships);
    const ids = administratorsOf(memberships, this.#groups, may);
    accounts.resolve(ids);
    return ids;
  }

  /** The rows of a members screen: everything in force here, with what was granted here marked. */
  holders(path: Path, here: Scope): readonly Holder[] {
    const memberships = this.along(path);
    this.#resolveGroups(memberships);
    accounts.resolve(memberships.map((membership) => membership.account_id));
    return holdersOf(memberships, here);
  }

  /**
   * The roles the reader may grant at a scope, as the server answered with its memberships;
   * `undefined` until the scope has been read (`openScope` first). A form offers these and no
   * other (`grantableOf`).
   */
  grantableAt(scope: Scope): readonly MembershipRole[] | undefined {
    return this.#grantable[membershipsPath(scope)];
  }

  /** Whether the rows held for a scope are all of them: a first page with more behind it is not. */
  isCompleteAt(scope: Scope): boolean {
    return this.#complete[membershipsPath(scope)] ?? false;
  }

  /** How many memberships a scope holds, where the server counted them; more than held while pages are unread. */
  totalAt(scope: Scope): number | undefined {
    return this.#totals[membershipsPath(scope)];
  }

  /** The accounts in a group, once it has been read. Empty while the request is still out. */
  membersOf(groupId: string): readonly string[] {
    return this.#groups[groupId] ?? [];
  }

  /**
   * Grants a role at a scope, to an account or to a group.
   *
   * `OWNER` is a privileged action and needs a step-up (`security.md` §5). The control is
   * switched on, and the proof is asked for by the wrapper below —
   * which is the whole of what a caller has to know about it.
   */
  async grant(subject: { accountId?: string; groupId?: string }, role: MembershipRole, scope: Scope): Promise<void> {
    // The idempotency key is minted once, outside the step-up wrapper, so that the retry carrying
    // the proof is the *same* intent rather than a second one - which is exactly what an
    // idempotency key is for (`api-guidelines.md`).
    const intent = crypto.randomUUID();
    await stepUp.around((stepUpToken) =>
      engine.mutate('POST', '/memberships', {
        account_id: subject.accountId ?? null,
        group_id: subject.groupId ?? null,
        scope_type: scope.scopeType,
        scope_id: scope.scopeId ?? null,
        role,
      }, {
        idempotencyKey: intent,
        invalidates: TOUCHES,
        stepUpToken,
      }),
    );
    await this.#reread(scope);
  }

  /**
   * Invites somebody, and gives them the role in the same breath.
   *
   * **Two calls, deliberately.** `POST /accounts:invite` creates an `INVITED` account and takes no
   * role, and there is no `GET /accounts` — so an invitation on its own produces a person who
   * holds nothing and appears in no listing this client can make. Granting at the same moment is
   * what makes them visible and useful; the task's issue puts the alternative to the owner.
   *
   * **The idempotency key belongs to the invitation, not to this function.** A retry of the same
   * intent is the same key, which is what stops a second account being created for somebody who
   * pressed twice - and it is minted here because here is where the intent begins.
   *
   * A grant that fails after a successful invitation leaves an invited account with no role. That
   * is recoverable by granting from the same screen once the person appears, and it is better than
   * the alternative: an account created twice because the client retried the pair.
   *
   * **Where no mail goes out the answer carries the link, once**, and it is answered to the caller
   * whatever the grant does: a link swallowed by the grant's failure would be an invitation nobody
   * holds. The grant's failure travels beside it - by mail too, because a mail that went out is an
   * invitation the form must not offer to send a second time. Only a refused invitation throws.
   */
  async invite(
    email: string,
    displayName: string | undefined,
    role: string,
    scope: Scope,
  ): Promise<{ readonly link?: string; readonly grantFailure?: unknown }> {
    const intent = crypto.randomUUID();
    const answer = await engine.mutate<{ id: string; invitation_link?: string | null } | undefined>(
      'POST',
      '/accounts:invite',
      { email, ...(displayName ? { display_name: displayName } : {}) },
      { idempotencyKey: intent, invalidates: TOUCHES },
    );
    const link = handedOverLink(answer);
    try {
      if (!answer?.id) throw new Error('the invitation answered no account');
      // A role of the workspace's own is a role grant, not a membership (domain-model.md §3.2).
      const custom = customRoleOf(role);
      if (custom === undefined) await this.grant({ accountId: answer.id }, role as MembershipRole, scope);
      else if (scope.scopeType === 'ITEM') throw new Error('a role of the workspace is not granted on an entry here');
      else {
        await roles.grant({ role: custom, scope_type: scope.scopeType, ...(scope.scopeId ? { scope_id: scope.scopeId } : {}), account_id: answer.id });
        await this.#reread(scope);
      }
    } catch (grantFailure) {
      return link === undefined ? { grantFailure } : { link, grantFailure };
    }
    return link === undefined ? {} : { link };
  }

  /**
   * How the last invitation mail to each of these accounts went (user-experience.md §8.3), read
   * afresh: it answers a question about the queue, which moves on its own.
   */
  async invitationDeliveries(accountIds: readonly string[]): Promise<InvitationDelivery[]> {
    if (accountIds.length === 0) return [];
    const state = await engine.refresh<{ data: InvitationDelivery[] }>({
      path: '/accounts:invitation-deliveries', body: { ids: accountIds.slice(0, 200) },
    });
    if (state.status === 'failed') throw state.error;
    return state.status === 'ready' ? state.data.data : [];
  }

  /**
   * Each person's address and whether an authenticator app stands, for whoever manages members:
   * what the summary every member reads leaves out. Read afresh, since a person sets up or removes
   * an app on their own.
   */
  async signInDetails(accountIds: readonly string[]): Promise<SignInDetail[]> {
    if (accountIds.length === 0) return [];
    const state = await engine.refresh<{ data: SignInDetail[] }>({
      path: '/accounts:sign-in-details', body: { ids: accountIds.slice(0, 200) },
    });
    if (state.status === 'failed') throw state.error;
    return state.status === 'ready' ? state.data.data : [];
  }

  /**
   * Renews an invitation not yet accepted: the mail again, or a new link answered once - the earlier
   * one stops working. Answers the link where there is one.
   */
  async renewInvitation(accountId: string): Promise<string | undefined> {
    const answer = await engine.mutate<{ invitation_link?: string | null } | undefined>(
      'POST',
      `/accounts/${accountId}:renew-invitation`,
      undefined,
      { idempotencyKey: crypto.randomUUID(), invalidates: TOUCHES },
    );
    return handedOverLink(answer);
  }

  /**
   * *Copy invitation link* where mail is sent (user-experience.md §8.3): a renewal that answers a
   * link instead of queuing the mail, and cancels the mail still waiting. The link is a way in for
   * the reader, so it asks for a fresh proof first. No idempotency key: the answer carries the
   * link, which the server stores nowhere a replay could read it back from.
   */
  async handOverInvitation(accountId: string): Promise<string | undefined> {
    const answer = await stepUp.around((stepUpToken) =>
      engine.mutate<{ invitation_link?: string | null } | undefined>(
        'POST',
        `/accounts/${accountId}:renew-invitation`,
        { delivery: 'LINK' },
        { invalidates: TOUCHES, stepUpToken },
      ),
    );
    return handedOverLink(answer);
  }

  /**
   * Gives somebody without a mail address an account, and the role, in one call (ADR-0074).
   *
   * **One call, unlike the invitation.** The server creates the account and places it together, so
   * a start password is never shown for somebody who then holds nothing. **No idempotency key**: the
   * answer carries the start password, which the server keeps nowhere but as its hash - a repeat
   * finds the name taken rather than a stored copy of the answer.
   *
   * The start password is handed back to the caller and kept nowhere here; the screen shows it once.
   */
  async createManaged(
    signInName: string,
    displayName: string,
    role: MembershipRole,
    scope: Scope,
  ): Promise<{ readonly signInName: string; readonly startPassword: string }> {
    const created = await stepUp.around((stepUpToken) =>
      engine.mutate<{ account: { sign_in_name?: string | null }; start_password: string }>(
        'POST',
        '/accounts:create-managed',
        {
          display_name: displayName,
          sign_in_name: signInName,
          role,
          scope_type: scope.scopeType,
          scope_id: scope.scopeId ?? null,
        },
        { invalidates: TOUCHES, stepUpToken },
      ),
    );
    await this.#reread(scope);
    return { signInName: created.account.sign_in_name ?? signInName, startPassword: created.start_password };
  }

  /**
   * A new start password for a managed account whose person forgot theirs (ADR-0074 §4): behind a
   * fresh proof, answered once, every session of that account ended. As at creation there is no
   * idempotency key - the answer carries the password - and it is handed back, never kept.
   */
  async issueStartPassword(
    accountId: string,
  ): Promise<{ readonly signInName: string; readonly startPassword: string }> {
    const issued = await stepUp.around((stepUpToken) =>
      engine.mutate<{ account: { sign_in_name?: string | null }; start_password: string }>(
        'POST',
        `/accounts/${accountId}:issue-start-password`,
        undefined,
        // Nothing a screen holds changes: the people and their roles are what they were.
        { invalidates: [], stepUpToken },
      ),
    );
    return { signInName: issued.account.sign_in_name ?? '', startPassword: issued.start_password };
  }

  /**
   * Resets the second factor of a person who lost the app and the recovery codes (fifth answers
   * 6): behind a fresh proof, every session of that account ended. Nothing a screen holds changes.
   */
  async resetSecondFactor(accountId: string): Promise<void> {
    await stepUp.around((stepUpToken) =>
      engine.mutate<void>('POST', `/accounts/${accountId}:reset-second-factor`, undefined, {
        invalidates: [],
        stepUpToken,
      }),
    );
  }

  /**
   * Sends the link that gives a managed account an address (ADR-0074 §6). Nothing changes until
   * somebody holding that mailbox follows it, so nothing a screen holds is stale.
   */
  async addAddress(accountId: string, email: string): Promise<{ readonly expiresAt: string }> {
    const requested = await engine.mutate<{ expires_at: string }>(
      'POST',
      `/accounts/${accountId}:add-address`,
      { email },
      { invalidates: [] },
    );
    return { expiresAt: requested.expires_at };
  }

  /** Revokes one grant. Only a grant made *here* can be revoked here; the row says which. */
  async revoke(membershipId: string, scope: Scope): Promise<void> {
    await stepUp.around((stepUpToken) =>
      engine.mutate('DELETE', `/memberships/${membershipId}`, undefined, {
        invalidates: TOUCHES,
        stepUpToken,
      }),
    );
    await this.#reread(scope);
  }

  #openScope(scope: Scope): void {
    const path = membershipsPath(scope);
    if (this.#openScopes.has(path)) return;
    const stop = engine.subscribe<MembershipPage>({ path }, (next) => {
      if (next.status === 'failed' && (next.error.status === 403 || next.error.status === 404)) {
        this.#refused = { ...this.#refused, [path]: true };
        return;
      }
      if (next.status === 'failed') {
        this.#unanswered = { ...this.#unanswered, [path]: true };
        return;
      }
      if (next.status !== 'ready') return;
      this.#keep(path, next.data);
      void this.#readOn(path, next.data);
    });
    this.#openScopes.set(path, stop);
  }

  /** Reads a scope on to its last page; each page arrives through the subscription above. */
  async #readOn(path: string, first: MembershipPage): Promise<void> {
    if (this.#walking.has(path)) return;
    this.#walking.add(path);
    let last: MembershipPage | undefined = first;
    try {
      await readWhole(first, async () => {
        const state = await engine.loadMore<MembershipPage>({ path });
        last = state.status === 'ready' ? state.data : undefined;
        return last;
      });
    } catch {
      // A page that did not arrive leaves the scope incomplete: its roles stay unknown, never wrong.
      last = undefined;
    } finally {
      this.#walking.delete(path);
    }
    if (last?.page?.has_more !== false) this.#unanswered = { ...this.#unanswered, [path]: true };
  }

  /**
   * Re-reads one scope after a write.
   *
   * The engine's invalidation already re-reads what somebody is watching, and this waits for it so
   * that a caller can await the write and then draw the list. Without it the screen would redraw
   * one turn later, which reads as a control that did nothing.
   */
  async #reread(scope: Scope): Promise<void> {
    const path = membershipsPath(scope);
    const state = await engine.refresh<MembershipPage>({ path });
    if (state.status === 'ready') this.#keep(path, state.data);
  }

  /** Holds one scope's answer: its rows, and the roles the reader may grant there. */
  #keep(path: string, page: MembershipPage): void {
    if (this.#refused[path]) {
      const { [path]: _answered, ...rest } = this.#refused;
      this.#refused = rest;
    }
    if (this.#unanswered[path]) {
      const { [path]: _answered, ...rest } = this.#unanswered;
      this.#unanswered = rest;
    }
    this.#scopes = { ...this.#scopes, [path]: page.data ?? [] };
    // An answer without the list - a server older than the field - offers nothing rather than all.
    this.#grantable = { ...this.#grantable, [path]: page.grantable_roles ?? [] };
    this.#complete = { ...this.#complete, [path]: page.page?.has_more === false };
    this.#totals = { ...this.#totals, [path]: reachOf(page).total };
  }

  /** Asks for the members of every group these memberships name, each group once per session. */
  #resolveGroups(memberships: readonly Membership[]): void {
    for (const groupId of groupsNamedBy(memberships)) {
      if (this.#askedGroups.has(groupId)) continue;
      this.#askedGroups.add(groupId);
      void this.#readGroup(groupId);
    }
  }

  async #readGroup(groupId: string): Promise<void> {
    try {
      const state = await engine.refresh<GroupDetail>({ path: `/groups/${groupId}` });
      // Answered either way: a group that could not be read contributes nobody, and a role
      // waiting on it would otherwise wait for ever.
      this.#groups = { ...this.#groups, [groupId]: state.status === 'ready' ? (state.data.members ?? []) : [] };
    } catch {
      this.#groups = { ...this.#groups, [groupId]: [] };
      // A group this actor may not read contributes nobody. It is not an error on the screen: the
      // picker is a courtesy, and the server is what refuses an account that cannot see the entry.
    }
  }
}

export const people = new People();
export type { Holder, Path, Scope };
export type { MembershipRole, MembershipScope };
