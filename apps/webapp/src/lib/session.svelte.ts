// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Who is signed in, and the four things that change it: a sign-in, a redeemed invitation, a
 * sign-out, and a refusal the seam could not exchange away.
 *
 * **A bearer pair, not a cookie.** `POST /auth/sessions` takes an email and a password and
 * answers an access token of fifteen minutes beside a refresh token of thirty days. There is no
 * session the browser holds and script cannot read — every route in this contract takes a bearer, and `/auth/oidc:callback`
 * answers the same pair. So the pair goes where the token went, and `platform/tokenStore.ts`
 * carries the reasoning for that.
 *
 * **No credential appears anywhere but the field that accepts it.** Not in a URL, not in a log,
 * not written into a message, and not stored anywhere this module does not own. The one thing that
 * reads the bearer back is the engine, per request, through the seam; the one thing that reads the
 * refresh token is the engine's exchange.
 *
 * **The one refusal is rendered as the one refusal.** A wrong password and an address nobody holds
 * produce the same answer, byte for byte, because whether an account exists is exactly what a
 * guessing client is trying to learn (`security.md` T-02). This module adds nothing to it.
 *
 * **Every one of the four ends with the manifest read again**, because every one of them changes
 * who is asking. `/meta/capabilities` is scoped by the caller — the installation's answer when
 * nobody is signed in, the actor's when somebody is — so the manifest read before a sign-in is not
 * the manifest that applies after it; and `engine.reset()`, which each of the four goes through,
 * clears the subscription that would otherwise deliver the new one. Without that line a 401 on
 * the boot read signs the reader out, the sign-in that follows leaves the manifest `failed`, and
 * every entry screen draws as though no type carried anything.
 */

import { TransportError, type InstallationSetUp, type PasskeyAssertion, type PasskeyAssertionOptions } from '@hubtask/sync-engine';

import type { KeyAnswer } from './data/passkeys.ts';

import { manifest } from './data/capabilities.svelte.ts';
import { instance } from './data/instance.svelte.ts';
import { engine, isPaused, whenCredentialRefused, whenWorkspacePaused } from './data/engine.ts';
import { live } from './data/live.svelte.ts';
import { messages } from './i18n/i18n.svelte.ts';
import { platform } from './platform/index.ts';
import { renderProblem, type RenderedProblem } from './problem.ts';
import { recents } from './recents.svelte.ts';
import { forgetHubVisits } from './data/offlinehubs.ts';
import { forgetBoardsOpened } from './whiteboards/opened.ts';
import { forgetAllHanded } from './whiteboards/import/imported.ts';
import { forgetTemplatesDrawn } from './whiteboards/templatesdrawn.ts';
import { forgetPagesRead } from './pages/reading.ts';
import { search } from './data/search.svelte.ts';
import { recoveryNote } from './data/recoverynote.svelte.ts';
import { stepUp } from './data/stepup.svelte.ts';
import { toast } from './frame/toasts.svelte.ts';

const SESSIONS = '/auth/sessions';
const VERIFY = '/auth/sessions:verify';
const REDEEM = '/auth/invitations:redeem';
const SET_UP = '/auth/installation:set-up';
/** The step a rotated or tightened policy routes a right password into (`PASSWORD_CHANGE`). */
const SET_PASSWORD = '/auth/sessions:set-password';
const LINK = '/auth/sessions:link';
/** The step a sign-in ends in while the terms of use in force are not agreed (UC-ID-19). */
const AGREE_TERMS = '/auth/sessions:agree-terms';
/** A passkey sign-in's finish (identity.md §23.4). */
const PASSKEY_SIGN_IN = '/auth/sessions:passkey';

/**
 * The terms of use a person is asked to agree to: where they are kept, their version where they
 * have one, and who set them - the workspace or the installation - which is whom to ask about them.
 */
export interface TermsInForce {
  readonly url: string;
  readonly version?: string | null;
  readonly set_by: 'INSTALLATION' | 'WORKSPACE';
}

export type SessionStatus = 'signed-out' | 'verifying' | 'signed-in';


/** The pair, as `SessionTokens` answers it. Narrowed to what this module uses. */
interface SessionTokens {
  readonly access_token: string;
  readonly refresh_token: string;
  /** Present exactly when a recovery code completed this sign-in: how many remain. */
  readonly recovery_codes_remaining?: number | null;
}

/**
 * The second step a two-step sign-in owes, as the `202` carries it.
 *
 * The pending credential is deliberately **not** a member of this: it can do nothing but complete
 * this sign-in, and it is held privately by the module that presents it rather than handed to a
 * screen. What a screen needs is which methods to offer.
 *
 * `ENROLL` is the third method and it is not a code to type: it is an administrator a tenant
 * switch routed into enrolment instead of into a session, and the screen sends them there.
 */
export interface SecondFactorOwed {
  readonly methods: readonly string[];
  /**
   * When the pending credential dies, as the `202` says.
   *
   * It is in the contract and no screen has ever shown it. A code that earns "start again" after
   * five silent minutes is a surprise; a clock is the difference between a refusal somebody
   * understands and one they report.
   */
  readonly expiresAt?: string;
  /**
   * The rules a new password has to meet, where the step is `PASSWORD_CHANGE`.
   *
   * Carried by the challenge rather than fetched: the screen would otherwise have to ask a second
   * time for something the server has already decided, in the one moment it knows the account.
   */
  readonly passwordRules?: unknown;
  /**
   * The provider that will sign this person in once the account is proven, where the step is
   * `LINK` (ADR-0071's addendum). The person arrived from the provider, so the card has to say
   * which one it is connecting.
   */
  readonly providerName?: string;
  /**
   * Whether this step follows a password reset rather than a typed password. The card's sentence
   * differs: "your password was right" is not what somebody who just chose a new one should read.
   */
  readonly afterReset?: boolean;
  /** The terms of use to agree to, where the step is `TERMS`. */
  readonly terms?: TermsInForce;
  /** The key's ceremony, where the step offers `PASSKEY` (identity.md §23.2). */
  readonly passkeyOptions?: PasskeyAssertionOptions;
  /** Whether a key can be set up here instead of the app, where the step is `ENROLL`. */
  readonly passkeySetup?: boolean;
}

class Session {
  /**
   * A pair that is already held means somebody signed in and reloaded. It is believed until a
   * request says otherwise, which is what makes a reload cheap: the alternative is a verification
   * round trip in front of every first paint, for an answer the next request gives anyway.
   */
  #status = $state<SessionStatus>(platform.bearer() === undefined ? 'signed-out' : 'signed-in');
  /** A sign-in in this page, not yet told to the device's list of workspaces. */
  #fresh = $state(false);
  #problem = $state<RenderedProblem | undefined>(undefined);
  #intended = $state<string | undefined>(undefined);
  #owed = $state<SecondFactorOwed | undefined>(undefined);
  /**
   * How many recovery codes are left, answered exactly when one completed this sign-in.
   *
   * `SessionTokens.recovery_codes_remaining` carries "zero is the number to act on" in the
   * contract. Held until it is said,
   * then taken: an announcement that repeats on every navigation is noise.
   */
  #recoveryLeft = $state<number | undefined>(undefined);
  /** The address the last attempt used, so the second step can say whose sign-in this is. */
  #email = $state<string | undefined>(undefined);
  /**
   * The pending credential, held here and nowhere a screen can reach it.
   *
   * Not `$state`: nothing renders it, and a credential in reactive state is a credential a
   * component can bind to by accident.
   */
  #pending: string | undefined;
  /** A refusal *during* a sign-in is the answer to the credential, not the loss of a session. */
  #signingIn = false;
  /** Set when a session ended under somebody rather than when a sign-in was refused. */
  #ended = $state(false);
  /**
   * Set when the workspace answered that it is paused - at sign-in, or under a session - with the
   * provider's account link where the server sent one: only to an owner or administrator who
   * completed the proof (UC-INS-13 check 11). Cleared by the next attempt.
   */
  #paused = $state<{ readonly accountUrl?: string } | undefined>(undefined);
  /** Set when the second step's time ran out, so step one can say why it is back (UC-ID-02 check 2). */
  #waitedTooLong = $state(false);
  /**
   * Who set the terms of use the person just declined, so the card can say whom to ask
   * (UC-ID-19 check 3). Cleared by the next attempt.
   */
  #declinedTermsOf = $state<TermsInForce['set_by'] | undefined>(undefined);

  get status(): SessionStatus {
    return this.#status;
  }

  get isSignedIn(): boolean {
    return this.#status === 'signed-in';
  }

  /** Why the last attempt failed, as a sentence. Cleared by the next attempt. */
  get problem(): RenderedProblem | undefined {
    return this.#problem;
  }

  /** The second factor a `202` asked for, where one was asked for. */
  get secondFactorOwed(): SecondFactorOwed | undefined {
    return this.#owed;
  }

  /** Where the reader was when the session ended, so that signing in again returns them to it. */
  get intendedPath(): string | undefined {
    return this.#intended;
  }

  /** Whose sign-in is in progress - shown at the second step so nobody types an address twice. */
  get signingInAs(): string | undefined {
    return this.#email;
  }

  /** How many recovery codes are left, once, after a sign-in that spent one. */
  takeRecoveryLeft(): number | undefined {
    const left = this.#recoveryLeft;
    this.#recoveryLeft = undefined;
    return left;
  }

  /** Whether the server routed this sign-in into choosing a new password. */
  get mustChangePassword(): boolean {
    return this.#owed?.methods.includes('PASSWORD_CHANGE') ?? false;
  }

  /**
   * Whether the sign-in screen is showing because a session ended rather than because a sign-in
   * failed.
   *
   * The difference is the reader's: nothing was wrong, the path is remembered, and a red banner
   * for "your fifteen minutes were up" reads as an accusation. It is a flag rather than a problem,
   * because a problem carries a sentence and this one is the screen's own.
   */
  get endedNotice(): boolean {
    return this.#ended;
  }

  /** Whether the workspace is paused, and the provider's account link where the server sent one. */
  get paused(): { readonly accountUrl?: string } | undefined {
    return this.#paused;
  }

  /**
   * The workspace was paused under the session: every request is refused, so the session ends here
   * and the sign-in screen says why. No link - a refusal to a session is no proof of a role; the
   * next sign-in that completes the proof answers it to whom it is for.
   */
  pausedUnder(): void {
    if (this.#signingIn || this.#status === 'signed-out') return;
    this.#paused = {};
    this.#problem = undefined;
    void this.#discard({ keepUnsent: true });
  }

  /** Whether step one is back because the second step's time ran out. Cleared by the next attempt. */
  get waitedTooLong(): boolean {
    return this.#waitedTooLong;
  }

  /**
   * The second step's time ran out (UC-ID-02 check 2): back to step one, where the address the
   * reader typed is still in its field, with a sentence saying why. The window itself is not
   * extended - it is a security bound - and the credential is dropped, because the server refuses it
   * from this instant anyway.
   */
  timedOut(): void {
    this.startOver();
    this.#waitedTooLong = true;
  }

  /**
   * Abandons a sign-in in progress and starts again at the address.
   *
   * What "Not you?" does at the second step. The pending credential is dropped rather than left to
   * expire: it can do nothing but complete a sign-in nobody is completing.
   */
  startOver(): void {
    this.#pending = undefined;
    this.#owed = undefined;
    this.#problem = undefined;
    this.#paused = undefined;
    this.#email = undefined;
    this.#declinedTermsOf = undefined;
    this.#status = 'signed-out';
  }

  /** Whether the sign-in waits for the terms of use in force to be agreed (UC-ID-19). */
  get mustAgreeTerms(): boolean {
    return this.#owed?.methods.includes('TERMS') ?? false;
  }

  /** Who set the terms of use the person declined, until the next attempt. */
  get declinedTermsOf(): TermsInForce['set_by'] | undefined {
    return this.#declinedTermsOf;
  }

  /**
   * Agrees to the terms the step names, and opens the session the sign-in proved.
   *
   * Terms that changed while the step was open are refused without spending the credential: the
   * step then shows the terms now in force, from the refusal's own parameters, and the person
   * agrees to those.
   */
  async agreeToTerms(): Promise<boolean> {
    const pending = this.#pending;
    const terms = this.#owed?.terms;
    if (pending === undefined || terms === undefined) return false;
    return this.#open(
      () => engine.mutate<SessionTokens>('POST', AGREE_TERMS, {
        pending_token: pending,
        terms_url: terms.url,
        ...(terms.version ? { terms_version: terms.version } : {}),
      }),
      {
        keepPending: true,
        onRefusal: (error) => {
          const owed = this.#owed;
          if (error.detailCode !== 'auth.terms_changed' || owed === undefined) return;
          const url = error.params?.['url'];
          if (!url) return;
          this.#owed = {
            ...owed,
            terms: { url, version: error.params?.['version'] || undefined, set_by: terms.set_by },
          };
        },
      },
    );
  }

  /**
   * Declines the terms: no session. The credential is dropped rather than left to expire - it can
   * do nothing else - and the card says whom to ask.
   */
  declineTerms(): void {
    const setBy = this.#owed?.terms?.set_by;
    this.startOver();
    this.#declinedTermsOf = setBy;
  }

  /**
   * Takes the second step a *reset* answered, so the sign-in screen can finish it.
   *
   * The reset and the password sign-in reach the same place from two doors, and a second machine
   * for the second door is a second set of bugs.
   */
  owe(
    pendingToken: string,
    methods: readonly string[],
    context: {
      expiresAt?: string;
      email?: string;
      providerName?: string;
      afterReset?: boolean;
      passwordRules?: unknown;
      terms?: TermsInForce;
      passkeyOptions?: PasskeyAssertionOptions;
      passkeySetup?: boolean;
    } = {},
  ): void {
    this.#pending = pendingToken;
    this.#declinedTermsOf = undefined;
    this.#owed = {
      methods,
      expiresAt: context.expiresAt,
      providerName: context.providerName,
      afterReset: context.afterReset,
      passwordRules: context.passwordRules,
      terms: context.terms,
      passkeyOptions: context.passkeyOptions,
      passkeySetup: context.passkeySetup,
    };
    // A provider arrival and a reset link typed no address, so the identity line takes the one the
    // server names.
    if (context.email !== undefined) this.#email = context.email;
    this.#status = 'signed-out';
  }

  /** Whether a provider arrival is waiting for the account's password (ADR-0071's addendum). */
  get mustConfirmLink(): boolean {
    return this.#owed?.methods.includes('LINK') ?? false;
  }

  /**
   * Proves the account a provider arrival matched, with its password.
   *
   * The answer is the session, or the second factor's step where the account has one - `#open`
   * reads both, the way it reads every other step. A wrong password leaves the credential in place,
   * because it is a retry rather than the end of the attempt.
   */
  async confirmLink(password: string): Promise<boolean> {
    const pending = this.#pending;
    if (pending === undefined) return false;
    return this.#open(
      () => engine.mutate<SessionTokens>('POST', LINK, { pending_token: pending, password }),
      { keepPending: true },
    );
  }

  /**
   * Signs in with an email and a password.
   *
   * `true` means there is a session. `false` means either a refusal — one sentence, the server's —
   * or a second factor owed, which `secondFactorOwed` then carries: the password was right, and
   * the difference matters to the screen even though both leave the caller signed out.
   */
  async signIn(identifier: string, password: string): Promise<boolean> {
    this.#email = identifier;
    // `identifier` rather than `email`: what was typed may be a managed account's sign-in name
    // (ADR-0074), and the server tells the two apart by their shape.
    return this.#open(() =>
      engine.mutate<SessionTokens | SecondFactorAnswer>('POST', SESSIONS, { identifier, password }),
    );
  }

  /**
   * Signs in with what a passkey ceremony answered (identity.md §23.4). Nobody typed a name, so the
   * identity line of a step still owed takes the one the server names. A challenge that ran out is
   * not a refusal anybody should read: `'stale'` lets the caller ask for new options quietly.
   */
  async signInWithPasskey(assertion: PasskeyAssertion): Promise<'signed-in' | 'owed' | 'stale' | 'refused'> {
    this.#email = '';
    let stale = false;
    const opened = await this.#open(
      () => engine.mutate<SessionTokens | SecondFactorAnswer>('POST', PASSKEY_SIGN_IN, assertion),
      { onRefusal: (error) => { stale = error.detailCode === 'auth.passkey_challenge_stale'; } },
    );
    if (opened) return 'signed-in';
    if (stale) {
      this.#problem = undefined;
      return 'stale';
    }
    return this.#owed ? 'owed' : 'refused';
  }

  /**
   * Sets the password the enforcement step asked for, and signs in with it.
   *
   * The pending credential is the proof, exactly as it is for a code: one credential, one step,
   * and confirming it *is* the sign-in. A refusal leaves the credential in place, because a
   * password the rules refuse is a retry rather than the end of the attempt.
   */
  async setPasswordAndSignIn(password: string): Promise<boolean> {
    const pending = this.#pending;
    if (pending === undefined) return false;
    return this.#open(
      () => engine.mutate<SessionTokens>('POST', SET_PASSWORD, { pending_token: pending, password }),
      { keepPending: true },
    );
  }

  /**
   * Presents the second factor: a code from the authenticator, or one of the ten recovery codes.
   *
   * The pending credential is this module's, so a screen sends the answer and nothing else. A
   * refusal leaves the credential in place, because a wrong code is a retry and not the end of
   * the sign-in — until the credential's own few minutes run out, which the server enforces.
   */
  async completeSecondFactor(answer: { code?: string; recoveryCode?: string }): Promise<boolean> {
    const pending = this.#pending;
    if (pending === undefined) return false;
    return this.#open(() =>
      engine.mutate<SessionTokens>('POST', VERIFY, {
        pending_token: pending,
        ...(answer.code ? { code: answer.code } : {}),
        ...(answer.recoveryCode ? { recovery_code: answer.recoveryCode } : {}),
      }),
      { keepPending: true },
    );
  }

  /**
   * Presents a passkey or security key's answer to the step's options (identity.md §23.2). A refused
   * key is a retry, as a wrong code is: the credential stays.
   */
  async completeWithKey(answer: KeyAnswer): Promise<boolean> {
    const pending = this.#pending;
    if (pending === undefined) return false;
    return this.#open(
      () => engine.mutate<SessionTokens>('POST', VERIFY, { pending_token: pending, ...answer }),
      { keepPending: true },
    );
  }

  /**
   * The pending credential, for the one caller entitled to it: the enrolment an enforcement
   * sign-in routes into. It is presented to `:enroll` and `:confirm` and travels nowhere else.
   */
  get pendingCredential(): string | undefined {
    return this.#pending;
  }

  /** What a completed enforcement enrolment hands back: the pair, and a session with it. */
  hold(pair: { access: string; refresh: string }): void {
    engine.reset();
    instance.forget();
    platform.holdSession(pair);
    this.#fresh = true;
    this.#pending = undefined;
    this.#owed = undefined;
    this.#problem = undefined;
    this.#paused = undefined;
    this.#status = 'signed-in';
    void manifest.refresh();
  }

  /**
   * Redeems an invitation: the token from the mail, and the first password.
   *
   * It answers what a sign-in answers, because the person has just proved control of the mailbox —
   * making them type the password again teaches nothing. That is the pair, or the setup of a second
   * factor where the workspace demands one (identity.md §12): `false`, with `secondFactorOwed` set.
   */
  async redeem(token: string, password: string, terms?: TermsInForce): Promise<boolean> {
    // The terms agreed on the card, as they were shown (UC-ID-19 check 1); absent where none are set.
    const agreed = terms
      ? { terms_url: terms.url, ...(terms.version ? { terms_version: terms.version } : {}) }
      : {};
    return this.#open(() =>
      // The card's language: the owner a workspace was made for finds its defaults named in it.
      engine.mutate<SessionTokens | SecondFactorAnswer>('POST', REDEEM, {
        token,
        password,
        locale: messages.locale,
        ...agreed,
      }),
    );
  }

  /**
   * Sets a fresh installation up with the code its first start printed (UC-INS-01), and keeps the
   * pair the answer carries: the owner is signed in, as after a redemption.
   */
  async setUp(setup: InstallationSetUp): Promise<boolean> {
    return this.#open(() => engine.mutate<SessionTokens>('POST', SET_UP, setup));
  }

  /**
   * The one path both take: try, keep the pair if there is one, and say what happened.
   *
   * `engine.reset()` before the pair is held, not after: whatever the last session read is not
   * this session's to show, and a cache that survived a sign-in would show it to the wrong person.
   */
  async #open(
    attempt: () => Promise<SessionTokens | SecondFactorAnswer>,
    options: { keepPending?: boolean; onRefusal?: (error: TransportError) => void } = {},
  ): Promise<boolean> {
    this.#problem = undefined;
    this.#paused = undefined;
    this.#ended = false;
    this.#waitedTooLong = false;
    this.#declinedTermsOf = undefined;
    if (!options.keepPending) {
      this.#owed = undefined;
      this.#pending = undefined;
    }
    this.#status = 'verifying';
    this.#signingIn = true;

    try {
      const answer = await attempt();
      if (isSecondFactorOwed(answer)) {
        this.#owed = {
          methods: answer.methods,
          expiresAt: answer.expires_at,
          passwordRules: answer.password_rules,
          // The terms to agree to, where the step is `TERMS`.
          ...(answer.terms ? { terms: answer.terms } : {}),
          ...(answer.passkey_options ? { passkeyOptions: answer.passkey_options } : {}),
          ...(answer.passkey_setup ? { passkeySetup: true } : {}),
        };
        this.#pending = answer.pending_token;
        // An invitation card typed no address, so the identity line takes the one the server names.
        if (answer.email !== undefined) this.#email = answer.email;
        this.#status = 'signed-out';
        return false;
      }

      engine.reset();
      instance.forget();
      platform.holdSession({ access: answer.access_token, refresh: answer.refresh_token });
      this.#fresh = true;
      // Answered only where a recovery code was spent, and `0` is the number that matters - so
      // the test is against `null` and `undefined` rather than against falsiness.
      this.#recoveryLeft = answer.recovery_codes_remaining ?? undefined;
      this.#pending = undefined;
      this.#owed = undefined;
      this.#status = 'signed-in';
      // As this actor now, and not awaited: what a screen does with the answer it is already
      // reactive to, and a sign-in that waited on a second round trip would be a sign-in that
      // hangs when the manifest is the thing that is down.
      void manifest.refresh();
      return true;
    } catch (error) {
      // Everything the engine throws is a `TransportError`; anything else would be a defect in
      // the seam rather than an answer, with no reference to quote.
      if (isPaused(error)) {
        // Not a refusal of what the person typed: the workspace is paused, and the screen says so
        // in its own words rather than as a red sentence beside the form.
        const accountUrl = error.params?.['account_url'];
        this.#paused = accountUrl ? { accountUrl } : {};
        this.#problem = undefined;
        // A second step a paused workspace refused is over: its form does not stay to be retried.
        this.#pending = undefined;
        this.#owed = undefined;
      } else {
        this.#problem = error instanceof TransportError
          ? renderProblem(error, messages)
          : { message: messages.t('app.something_went_wrong'), fields: new Map(), isServerFault: true };
      }
      if (error instanceof TransportError) options.onRefusal?.(error);
      void this.#discard({ keepUnsent: true });
      return false;
    } finally {
      this.#signingIn = false;
    }
  }

  /**
   * Ends the session on purpose — here and at the server.
   *
   * The server call goes first and its failure is not reported: what a person pressed "sign out"
   * for is the credential being gone from *this* machine, and telling them it could not be ended
   * elsewhere while doing it here anyway would be a sentence they can do nothing with. The
   * session listing is where ending one elsewhere is a thing somebody can act on.
   *
   * `offline-sync.md` §9.6 — "local storage is discarded completely on sign-out" — is why
   * `engine.reset()` is in `#discard` and not a to-do. Changes not sent yet are discarded only
   * once the person was asked (`unsent`, below); `keepUnsent` holds them for the same account's
   * next sign-in instead, for a sign-out that could not ask.
   */
  async signOut(options: { keepUnsent?: boolean } = {}): Promise<void> {
    this.#problem = undefined;
    this.#intended = undefined;
    this.#owed = undefined;
    this.#pending = undefined;
    try {
      // Which session is this one is the server's answer rather than something the client keeps:
      // the pair survives a reload and a `session_id` beside it would be a third thing to store
      // and to keep in step with the exchange. The listing marks the current one, and it is one
      // read on a screen nobody is waiting on.
      const listed = await engine.refresh<readonly ListedSession[]>({ path: SESSIONS });
      const current = listed.status === 'ready' ? listed.data.find((one) => one.current) : undefined;
      if (current) await engine.mutate('DELETE', `${SESSIONS}/${current.id}`, undefined);
    } catch {
      // Already expired, already revoked, or unreachable. All three end the same way here.
    }
    void this.#discard(options);
  }

  /** The changes this device has not sent yet - what a sign-out asks about before discarding them. */
  get unsent(): number {
    return engine.queueState.count;
  }

  /** Sends what is waiting now, and answers what is still waiting afterwards. */
  async sendUnsent(): Promise<number> {
    await engine.push().catch(() => {});
    return engine.queueState.count;
  }

  /**
   * The server refused the credential and the seam could not exchange it away.
   *
   * The path is remembered before anything else happens, because it is the one thing that is lost
   * otherwise: signing in again should return the reader to what they were looking at, not to the
   * start. `errors.unauthenticated` is what they are told — the server's own code for it, rather
   * than a status code shown raw.
   */
  refused(at: string | undefined): void {
    if (this.#signingIn || this.#status === 'signed-out') return;
    this.#intended = at;
    // Not a problem: nothing was refused that somebody did. The screen says so in its own words
    // and in the tone that fits - `errors.unauthenticated` is the API's sentence, and this is a
    // person who was in the middle of something.
    this.#ended = true;
    this.#problem = undefined;
    void this.#discard({ keepUnsent: true });
  }

  /** Takes the remembered path, once. A path that navigated twice is a path that fights the reader. */
  /**
   * Whether a sign-in happened in this page since it was last asked - not a session a reload found.
   * Taken once: the device's list of workspaces is told of a sign-in once (UC-ID-25 check 1).
   */
  get isFreshSignIn(): boolean {
    return this.#fresh;
  }

  takeFreshSignIn(): boolean {
    const fresh = this.#fresh;
    this.#fresh = false;
    return fresh;
  }

  takeIntendedPath(): string | undefined {
    const path = this.#intended;
    this.#intended = undefined;
    return path;
  }

  /**
   * The credentials and everything read with them, in that order.
   *
   * The stream goes first. A connection left open over a cleared cache would deliver records into
   * nothing and hold a credential the reader has just given up — and the per-credential cap counts
   * connections, not intentions.
   */
  /**
   * *Forget this workspace* in an installed app, for the workspace this window is open on: what
   * sign-out discards, without the call to the server, which forgetting has made itself. Settles
   * once the copy and its key are gone.
   */
  async endHere(): Promise<void> {
    this.#problem = undefined;
    this.#intended = undefined;
    this.#owed = undefined;
    this.#pending = undefined;
    await this.#discard();
  }

  #discard({ keepUnsent = false }: { keepUnsent?: boolean } = {}): Promise<void> {
    // The elevation belongs to the session that proved for it (ADR-0070 §4), and this store is a
    // module singleton whose clock outlived one. Signing out and back in inside one page load left
    // the countdown running for whoever signed in next.
    instance.forget();
    live.stop();
    // Read before the pair goes, which takes the account with it.
    const account = platform.lastAccount();
    platform.releaseBearer();
    // An end nobody chose keeps what the person did: the copy goes, the queue stays in the
    // account's store and is pushed when that account signs in again; another account signing in
    // deletes it (offline-sync.md §9.6). Otherwise the copy's key goes after the copy: the reset
    // deletes the store first, so nothing writes into a copy whose key is already gone.
    const gone = keepUnsent && account
      ? engine.release().then((kept) => {
        if (kept > 0) platform.holdUnsentOf(account);
      }).catch(() => {})
      : engine.reset().then(async () => {
        if (account !== undefined) await platform.forgetCopy(account);
      }).catch(() => {});
    // A passing message - an *Undo* least of all - belongs to the account that caused it.
    toast.clear();
    // What this device remembered of the person who was signed in. Each holds their content - the
    // titles of what they opened, the words they searched for, the templates' objects - so each
    // ends where the replica ends rather than outliving them in a browser somebody else also uses.
    recents.forget();
    search.forget();
    forgetTemplatesDrawn();
    forgetHubVisits(account);
    forgetBoardsOpened(account);
    // An import's report waiting for the board made of its file names the file and what it held.
    forgetAllHanded();
    forgetPagesRead(account);
    // A trip to the provider and the grant it earned belong to the session that is ending too.
    stepUp.forget();
    recoveryNote.close();
    this.#status = 'signed-out';
    // And the manifest, which the reset above unsubscribed with everything else: the sign-in
    // screen is drawn from its supported locales, and reading it again is also what re-attaches
    // the listener the next sign-in needs.
    void manifest.refresh();
    return gone;
  }
}

/** One row of `GET /auth/sessions`, narrowed to what ending one's own needs. */
interface ListedSession {
  readonly id: string;
  readonly current: boolean;
}

/** The `202` shape, as far as telling it apart from the `201` needs. */
interface SecondFactorAnswer {
  readonly pending_token: string;
  readonly methods: readonly string[];
  readonly expires_at?: string;
  readonly password_rules?: unknown;
  readonly terms?: TermsInForce;
  readonly email?: string;
  readonly passkey_options?: PasskeyAssertionOptions;
  readonly passkey_setup?: boolean;
}

/**
 * Which of the two the server answered.
 *
 * By the field rather than by the status code: `mutate` answers a body and not a response, and
 * the two bodies are unmistakable — one carries an access token, the other a pending credential
 * that can do nothing but complete this sign-in.
 */
function isSecondFactorOwed(
  answer: SessionTokens | SecondFactorAnswer,
): answer is SecondFactorAnswer {
  return typeof (answer as SecondFactorAnswer).pending_token === 'string';
}

export const session = new Session();

// The engine sees every refusal it could not exchange away; this is where one becomes a decision.
// Registered at module load so that a `401` from a request nobody is watching still ends the
// session.
whenCredentialRefused(() => session.refused(location.pathname + location.search));
whenWorkspacePaused(() => session.pausedUnder());
