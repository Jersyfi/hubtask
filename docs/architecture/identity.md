# Identity and sign-in

Two principles stand above every section:
[P-02](../vision/principles.md#p-02-an-account-is-opened-only-by-its-own-strongest-proof) — an
account is opened only by its own strongest proof — and
[P-16](../vision/principles.md#p-16-nobody-is-locked-out) — nobody is locked out. Where they pull
apart, P-02 wins: a lost second factor with lost recovery codes is not answered by a weaker
proof.

Threats and gates: [security.md](./security.md) §4 and §13; authorisation:
[security.md](./security.md) §5 and [domain-model.md](./domain-model.md) §3.2; tenant resolution:
[multi-tenancy.md](./multi-tenancy.md) §3.

---

## 1. What this document holds

Accounts, credentials, sessions, the step-up, the ways back in, settings' levels, operators.
Decision records: [ADR-0005](../adr/ADR-0005-authn-authz.md),
[ADR-0036](../adr/ADR-0036-oidc-token-verification.md),
[ADR-0068](../adr/ADR-0068-sign-in-policy-and-the-password-lifetime.md),
[ADR-0070](../adr/ADR-0070-the-instance-layer.md), [ADR-0071](../adr/ADR-0071-provider-admission.md),
[ADR-0074](../adr/ADR-0074-managed-accounts.md),
[ADR-0075](../adr/ADR-0075-step-up-with-what-the-account-holds.md),
[ADR-0076](../adr/ADR-0076-withdrawing-an-offered-provider.md),
[ADR-0077](../adr/ADR-0077-nobody-is-locked-out.md), [ADR-0078](../adr/ADR-0078-the-ways-back-in.md),
[ADR-0085](../adr/ADR-0085-passkeys-verified-in-house.md).

---

## 2. Accounts

| Rule | Detail |
|---|---|
| Accounts belong to one workspace | The address is unique per tenant (`account_email_uq` on `(tenant_id, lower(email))`); one address in two workspaces is two accounts, with no global identity ([non-goals](../vision/non-goals.md)). |
| Two kinds | `USER` and `SERVICE_ACCOUNT`, recorded in every audit entry. A service account holds tokens only (§15). |
| States | `INVITED` (§12), `ACTIVE`, `DISABLED`, `RESTRICTED` (Art. 18, [data-protection.md](./data-protection.md) §4), `ANONYMIZED` (erased, authorship kept). Only `ACTIVE` and `RESTRICTED` act; a disabled account, or one of a suspended workspace, is refused at every door, a provider's token exchange included. |
| What an account holds | Any of: a password, one second factor with recovery codes, provider identities (`account_identity`, unique per provider and subject). `GET /accounts/me` answers `has_password`, `has_second_factor` (the app or a passkey, §23.2), `has_authenticator_app` and `recovery_codes_remaining`. |
| A provider-only account | No password: the password doors refuse it, and it never meets a password change or password step-up. |

---

## 3. The workspace is found before the credential

A sign-in resolves its workspace **before** any credential is checked: the subdomain, then the
`X-Hubtask-Tenant` header, in single mode the one row ([multi-tenancy.md](./multi-tenancy.md) §3).
The header may confirm a tenant, never overrule one; token and host contradicting is
`403 tenant_mismatch`.

* Resolution answers one identifier or none, never a listing (`resolve_tenant`, a narrow
  `SECURITY DEFINER` function).
* A host without a workspace learns nothing: `/auth/sign-in-rules` answers byte for byte what an
  undecided workspace answers; sign-in and reset give their one answer (§4.3, §7).
* A non-interactive credential carries its tenant inside itself (§15.1); the identifier is
  resolved by address, or sign-in name (§13), within the workspace.

---

## 4. Ways in, and the steps of a sign-in

### 4.1 The ways in

A workspace's rule names its **methods**: `PASSWORD`, `OIDC` (each switched-on provider is one
way in) and `PASSKEY` (§23.4, never the last way in), switched in that list and nowhere else (§10.6). Which methods resolve, and when the
password opens anyway, is §17.

| Rule | Detail |
|---|---|
| The password switch is honoured everywhere | Where the resolved methods leave the password out, every password door refuses — sign-in, the reset's request and completion, pending steps ending in a session through a password — alike for every address, stored passwords kept. The fallback of §17 is one exception; the other is a sign-in name (an identifier without `@`, UC-ID-20): its sign-in, its `PASSWORD_CHANGE` step and its step-up stay open under the workspace's password and factor rules, while an address is refused before any lookup and an account found by name that also holds an address is refused once the password has been proved. |
| Before the password is switched off | The switch shows how many people never signed in through a provider (`GET /tenant/accounts-without-provider`; connected, invited and service accounts not counted). |
| The last way in cannot be switched off | Refused with `identity_provider.last_way_in`. Whether the password is still a way in is read from the resolved methods (§18), not the workspace's own setting. |
| The client follows the rules | `GET /auth/sign-in-rules` (§5.4) names the methods and providers; the card offers exactly those. |

### 4.2 The steps

`POST /auth/sessions` answers `201` with the pair (§14), or `202` with a **pending credential** and
the step owed; the client draws exactly the step the server names.

| Step (`methods` in the `202`) | Owed when | Completed by |
|---|---|---|
| `TOTP` | The account holds a second factor that can be asked for here: the app armed, or a key of the workspace's relying party with the request at its very host (§23.2) | Whatever `methods` names beside it: a current code (`TOTP`), a key's answer to `passkey_options` (`PASSKEY`), one recovery code (`RECOVERY`) (§8, §9, §23.4) |
| `ENROLL` | The rule requires a factor of this person and they have none that can be asked for here | Enrolment and its confirmation (§8), or a key set up instead where the `202` says `passkey_setup` (§23.4) |
| `PASSWORD_CHANGE` | The password is right but no longer meets the rule (too weak, older than `max_age_days`, set before `rotation_from`) | Setting a new password; confirming it *is* the sign-in (§6) |
| `LINK` | A provider's first arrival meets an account that already holds a credential | The account's own proof (§11) |
| `TERMS` | Terms of use are in force (§18) and the account has not agreed to their link and version | Agreeing to the terms the step names, at `/auth/sessions:agree-terms` ([UC-ID-19](../usecases/identity/UC-ID-19-agree-to-the-terms.md)) |

* The pending credential (`hbt_mfa_…`, an `auth_pending` row with a purpose) only completes its
  step: five minutes (`expires_at` answered), single use, never extended; then the client returns
  to the first step, the address kept.
* Steps chain: a `LINK` continues into `TOTP` where the account has a factor, and a `TOTP` or
  `ENROLL` continues into `PASSWORD_CHANGE` where the password owes the change - the factor first,
  the change after it, never forgotten.
* `TERMS` is last, after every proof, at every door that ends a sign-in in a session - the password,
  the second factor, the change, a provider's return, the link step, the connect link, a reset - so
  it never opens what the proofs would not. Its credential carries the session the sign-in would
  have opened (method and provider); agreeing opens exactly that one, stores the link, the version
  and the moment on the account and records `auth.terms_agreed` with the version and the link. Terms
  that changed while the step was open are refused (`auth.terms_changed`) without spending it.
  Declining sends nothing: no session, and the card names whom to ask. Persons only; a refresh, an
  elevation and a token are no sign-in, and the setup signs its owner in without the step.
* **A newcomer through a provider agrees before the account exists.** Where terms are in force, an
  arrival the provider may make an account for (§10.4) is not made one at the callback: the TERMS
  credential carries the arrival instead - the provider, the subject, the address, name and directory
  it vouched for - and names the address on the card. Agreeing admits the arrival again against the
  provider as it is then, makes the account, connects the provider, gives the newcomer's access,
  stores the agreement and opens the provider's session, in one transaction; an address taken
  meanwhile is refused (`identity_provider.account_taken`). A second agreement of the same arrival
  signs in the account the first made. Declining, or letting the step run out, leaves no account.

### 4.3 Refusals and attempts

* **One refusal.** "Wrong password" and "no such account" are the same answer byte for byte
  (`auth.sign_in_failed`); the client adds no hint.
* **The attempt ledger** counts per account (the address or sign-in name as presented, folded)
  **and** per IP class, whether or not the account exists, storing only hashes. Three failures are free, then the delay
  doubles from one second to fifteen minutes; the delay is the lockout.
* **Every door counts** — the second step, the enrolment's confirmation, a step-up, `LINK`, the
  authenticator replacement — each failure recorded in its own transaction **after** the refusing
  one returns, so the rollback does not erase it.
* The auth routes' own rate-limit bucket (`HUBTASK_RATE_LIMIT_AUTH_PER_MINUTE`) sheds a guesser
  before any lookup.
* An unreachable provider degrades as
  [observability-reliability.md](./observability-reliability.md) §7 says.

---

## 5. The password rule

### 5.1 The switches

The rule is a policy object. Every switch ships at what NIST SP 800-63B-4 advises; each says what
turning it above that costs.

| Group | Switch | Shipped value |
|---|---|---|
| Password | `min_length` | 12 |
| | `min_lowercase`, `min_uppercase`, `min_digits`, `min_symbols`, `min_classes` | 0 (off) |
| | `max_repeat` | 0 (off) |
| | `common_passwords` (the embedded list and the operator's file) | on |
| | `context_words` (address, display name, workspace name and host) | on |
| | `breach_check` | off |
| | `max_age_days` (expiry) | 0 (off) |
| | `history_count` | 0 (off) |
| | `min_age_hours` | 0 (off) |
| Second factor and methods | `mfa_required_for` (`NONE`, `ADMINS`, `EVERYONE`) | `NONE` |
| | `methods` | password and every configured provider |
| Sessions | `session_max_days` | 30 |
| | `session_idle_minutes` | 0 (off) |
| The action | `rotation_from` — set by "require a new password from everyone" | unset |
| Installation only | `blocklist_file` — a path on the operator's disk | unset |

* **Zero is off, everywhere**; no number is nullable.
* The four classes count separately *and* as `min_classes` (n of four), by Unicode category (`Ω` is
  uppercase, an emoji "other"); the switch says a caseless script cannot meet the case counts.
* A password is normalised to **NFKC before it is counted and before it is hashed**.
* The common-password check compares the folded form, as a substring, against the embedded list and
  the operator's `blocklist_file`; which list refused is never said.
* Expiry exists for PCI DSS 4.0 §8.3.9 (a password as the only factor), not as a recommendation.

### 5.2 The product's bounds

Nobody goes below these, the operator included: `min_length` 8 to 128; a password at most 1024
characters; `history_count` at most 10; `session_max_days` at most 30 (the refresh token's
horizon); `min_age_hours` at most 24; `max_age_days`, where on, at least 1. How the levels combine
is §18.

### 5.3 Hashing

Argon2id with `m=64 MiB, t=3, p=2`. The parameters travel in the hash string; a hash with a lower
cost is recomputed at the next sign-in that proves its password, so a change needs no job. The new
hash replaces the old one only while the old one is still stored, and leaves the password's age and
history alone; each counts in `hubtask_auth_password_rehashed_total`. Lower, not different: during
a rolling update an older build leaves the newer build's hashes alone, so a cost lowered on purpose
reaches a hash only when the password is next set.

### 5.4 The rules are data

* `GET /auth/sign-in-rules` is public like sign-in (workspace as in §3): the methods, the providers,
  what a password must meet and the legal links — nothing a guesser could use (no expiry, history
  depth, timeouts or lists).
* At an address that names a workspace the rules also carry what the card shows of the workspace's
  own name and logo (`workspace_header`, `workspace_pictures`, §18), and
  `GET /auth/workspace-pictures/{mediaId}` serves those pictures and no other, streamed as the image
  they were stored as, kept by a cache for five minutes and then revalidated by their tag, so a
  removed picture is shown from a cache for at most five minutes. The installation's own address - with a
  header naming a workspace too - and a workspace that shows the product's name carry neither;
  every other picture is one `404` ([security.md](./security.md) T-34).
* Each rule is a message code with parameters (`auth.password_rule.*`); a refused password carries
  one per violated rule in `field_errors[]`.
* `POST /auth/password:check` answers, as rule ids, what only the server knows — lists, breach
  corpus, history, "not the one you have now". It demands **the same proof the setting demands**
  (else it is an oracle) and has its own rate-limit bucket; a client asks once the local rules hold,
  after typing stops, once per value.
* `api/fixtures/password-rules.json` feeds both the Go and the client's test.
* A refused password gets no banner and a new one is typed once
  ([design-system.md](../design/design-system.md) §10).
* Without `features.sign_in_rules` in `/meta/capabilities` a client calls none of these routes.

### 5.5 What is deliberately not offered

An administrator-supplied regular expression (a ReDoS vector); keyboard or alphabet sequence rules;
forbidding spaces; hints and security questions; a strength meter as a requirement; magic links as
an everyday method; SMS codes. An administrator resets a password only for a managed account (§13).

---

## 6. Setting and changing a password

**One writer sets every password an account already has a way in for** — three doors: a reset
token (§7), the `PASSWORD_CHANGE` pending credential (§4.2), or a bearer with a step-up
(`POST /auth/password`). One policy check, one audit action (`account.password_changed`, no hint of
the password's shape), one place the history is written. An invitation's first password (§12) is
written by the redemption itself and recorded as `auth.invitation_redeemed`.

**The person is told** ([ADR-0078](../adr/ADR-0078-the-ways-back-in.md) §6): a password changed or set
through a reset, a provider connected to an account that already existed, a provider removed
with the connections it held, and a passkey or security key added or removed (§23.2) are each mailed to the account's own address — what changed, when, and
the way back — from a job queued in the change's own transaction, which no preference silences. A
first way in made by the person on an account that had none (an invitation redeemed, an invited
account activated, a newcomer provisioned) is not told. Without a mail server, or for an account
without an address (§13), the change is only audited. An operator's opening (§17.2) tells the
administrators, not every member. The authenticator app and the recovery codes are not among the
notices; a passkey's notice never names it.

| Rule | Detail |
|---|---|
| The step-up is the old password | No separate "current password" field. |
| A change ends every other session | The caller's session and personal access tokens stay. |
| History | `account_password_history` holds at most ten hashes and refuses the last `history_count`. |
| Minimum age | `min_age_hours` holds a password before it may be replaced; a reset ignores it. |
| `password_set_at` | What `max_age_days` and `rotation_from` compare. |
| Enforcement is a step, never a job | A password no longer meeting the rule meets `PASSWORD_CHANGE` at its next sign-in. |
| Rotation | "Require a new password from everyone" writes `rotation_from` once: older passwords meet `PASSWORD_CHANGE`, older sessions are refused on their next request (§14.2). |

---

## 7. Forgetting a password

| Rule | Detail |
|---|---|
| One answer for every address | `POST /auth/password:forgot` answers the same `202` byte for byte, with or without an account, whatever mail is sent. |
| The same work for every address | Every request makes one read-only lookup and queues one request job (`identity.password_reset_request`) naming the account or nobody; the job records `auth.password_reset_requested` at the request's moment and queues the mail where the account is active. The time a request takes is no answer either (T-02) — up to the lookup itself, an index hit against a miss. |
| The token | An `auth_pending` row, purpose `RESET`: 32 bytes, hashed under its purpose label, thirty minutes, single use; a new link, or a change of password or address, spends the earlier ones. |
| The mail | Its own job from message codes, not a notification (no preference applies); an unreachable mail server never fails the request. |
| The second factor still stands | `POST /auth/password:reset` sets the password and ends every session; where a factor is on it answers the `202` asking for it, the pair only after the code. |

| The account | The workspace | The mail |
|---|---|---|
| Holds a password | Password a way in, or a fallback (§17) | A reset link |
| No password; its provider lets it in | — | "Use your organisation's provider" |
| No password; no connected provider lets it in | Password open (way in, fallback, operator's opening) | A link to **set** a first password |
| A password but no provider switched on here (or only an ended offer), or no credential at all | Password switched off | A link to **connect** the workspace's provider (§11) |
| A managed account without an address | Any | None; the screen says so, and an administrator issues a new start password (§13) |

---

## 8. The second factor

| Rule | Detail |
|---|---|
| TOTP, written in-house | RFC 6238 on `crypto/hmac`, `crypto/sha1`, `crypto/subtle`: a 20-byte secret, six digits, a 30-second step. |
| Verification | One step either side of now, never twice for one step; attempts count in the ledger (§4.3). |
| Enrolment | The secret is sealed under its own purpose ([security.md](./security.md) §8); the provisioning URI and ten recovery codes are shown **once**; the factor is armed only after a valid code. The client draws the QR code. |
| Who must hold one | `mfa_required_for`: `NONE`, `ADMINS` (`OWNER` and `ADMIN` holders) or `EVERYONE` (people, never service accounts). A covered person without one is routed into `ENROLL` — at a password sign-in and at an invitation's redemption with a password (§12) — where the setup offers the app and, at the workspace's own host, a passkey or security key (§23.4). The workspace's `require_admin_totp` is derived and read-only; a write of it becomes a `mfa_required_for` change under the same checks. |
| A provider is trusted as a whole | A sign-in or a redemption through a provider (§10) is not covered: the provider enforces its own second factor, and whoever wants one for it sets it up there (decision #1428; UC-ID-02 and UC-ID-08 *Where it ends*). The rule's choices read accordingly — "Everyone signing in with a password". A factor the account holds is asked only where a provider is connected to an existing account - at the link step and a connect link's arrival (§11) - never at a later sign-in through a connected provider. |
| Turning it off | A step-up (§16), so a provider-only account can do it; refused, the reason on the profile, where the rule requires a factor of this person and the app is the last one the account holds - no passkey or security key of the workspace's address (§23.2). The recovery codes go with it unless such a key remains, which they then back (§9). Decided under the account's row lock, which removing a passkey takes too, so two removals never each count the other as the factor that remains. The body's `password` is `deprecated` until the next major contract version. |
| Replacing the authenticator | A step-up with any method held, a new secret confirmed by a code from the new app, one atomic swap answering ten new recovery codes; until then the old factor and codes hold, the replacement waiting ten minutes as an unconfirmed enrolment. Audited as `auth.mfa_replaced`. |
| No secret travels | The secret and every code appear nowhere after their single showing; MFA state does not travel to devices ([offline-sync.md](./offline-sync.md) §4.2). |

---

## 9. Recovery codes

**Recovery codes belong to the account, not to a factor**: their own route; they outlive a replaced
factor and back whatever second factor the account holds.

* Ten codes of 80 bits, shown as four groups of four base32 characters; a presented code is
  normalised (case, spaces, dashes) before hashing.
* Stored hashed, each once: using one at sign-in or a step-up burns it, is audited, and the answer
  says how many are left.
* `POST /auth/mfa/recovery:regenerate` takes a step-up, for an account that holds a second factor -
  the app or a passkey (§23.2) - and refuses before the proof where it holds none: ten new codes,
  the old ten burned in the same transaction, audited as `auth.mfa_recovery_regenerated` (a filter
  for it also finds the older `mfa.recovery_regenerated`).
* They go with the last factor of either kind, by one statement whose condition is that no app row
  (armed or begun) and no passkey remains; beside no armed factor they open nothing.
* `recovery_codes_remaining` is answered to the holder only, at sign-in and on `GET /accounts/me`
  wherever a second factor is held.
* Somebody with neither the app, a code, a password nor a provider is not let through
  (`NG-weaker-recovery`, §17.4).
* **A lost app with lost codes is reset by an administrator** (`POST
  /accounts/{accountId}:reset-second-factor`, *Reset second factor* in People on the rows whose
  person holds an app, `POST /accounts:sign-in-details`; the owner's fifth answers 6): `MANAGE_MEMBERS`, the administrator's own step-up, the role ceiling of §13 - so an
  owner's factor is reset only by another owner - never one's own (`accounts.factor_reset_own`)
  and never by a rule's run. The app's enrolment and every code go (also codes a passkey would
  back: they are what was lost), every session and unfinished sign-in of the account ends, the
  person is mailed (`SECOND_FACTOR_RESET`, ADR-0078 §6) and the trail holds
  `account.second_factor_reset`. Passkeys stay. No sign-in skips the factor (P-02): where the
  workspace demands one, the next sign-in leads into enrolling a new app.

---

## 10. Sign-in providers and who they admit

### 10.1 The relying party

OpenID Connect, authorization code + PKCE, with `state` and `nonce`. ID tokens are verified by
`github.com/coreos/go-oidc/v3` on `golang.org/x/oauth2`, imported only by `infrastructure/oidc`
([ADR-0036](../adr/ADR-0036-oidc-token-verification.md)): signature against the JWKS, `iss` exact,
`aud`, `exp`/`iat`/`nbf` with at most 60 s skew, our nonce, RS/ES algorithms only (never `none`).
Discovery and JWKS come through `GuardedClient`, cached, refetched on an unknown `kid`, metadata
hourly (T-13, [security.md](./security.md) §4).

* **Configuration refuses** an issuer that is not `https`, unreachable, inconsistent with its own
  metadata, or without an accepted signing algorithm.
* No installation-wide provider health probe: it would enumerate every workspace's providers.
* The client secret is sealed and write-only; a provider session follows §14.
* **One redirect per installation**, `<base>/auth/callback`, registered once at every provider, for
  a sign-in, a connection and a step-up alike. In multi-tenant operation a flow begins on the
  workspace's own host ([multi-tenancy.md](./multi-tenancy.md) §3), where the tab's session and its
  note of a connection or step-up live. The web app at the installation's callback therefore asks
  `POST /auth/oidc:locate` where the return belongs. The answer is the workspace's main address from `tenant_host` - a
  subdomain, an assigned host or a verified own domain - under the configured scheme and port, for
  the workspace the state names, never from the request (ADR-0095). The app then forwards the
  return there whole, and it is finished there. The lookup is anonymous, in the auth bucket, and
  spends nothing. A state that names no live flow (unknown, expired, spent or malformed) is one
  `404 auth.oidc_flow_not_found`, and it names no workspace. The browser forwards to exactly the
  host the answer names, by the same scheme, and to nothing that carries credentials in its
  address.
* **A connector's return is located the same way.** A mailbox, a calendar push and a file store
  connected through a provider's sign-in return to their own page on the installation's address
  (`/administration/mail/oauth`, `/profile/calendars`, `/profile/files`), while the connection began
  on the workspace's host, where the session that completes it lives. Their `state` is
  `<workspace id>.<handle>` (`shared.ReturnState`); the workspace part proves nothing. Before
  anything else, the web app asks `POST /auth/connector:locate` with the state and the kind; the
  answer is the workspace's main address, given only while a connection of that kind waits under
  the state's hash in that workspace, and the app opens the same path and query there. Anything
  else is one `404 auth.connector_return_not_found`. Anonymous, in the auth bucket, spending
  nothing; the connection is completed on the workspace's host as before.

### 10.2 Providers in the plural, at two levels

`identity_provider` rows belong to a workspace or, with `tenant_id` NULL, to the installation, whose
rows every workspace reads and none writes. An installation provider is **offered**
(`/admin/identity-providers`); each workspace switches it on in its list of ways in.

### 10.3 Presets

| Preset | Directory claim | Authoritative for an address when | Mode allowed |
|---|---|---|---|
| `MICROSOFT` | `tid` | `xms_edov` is present **and** `true` (the `email` claim alone never is) | any, but never `ANY` on an issuer that serves personal accounts (`/consumers`, `/common`, the personal-account directory's own), and never that directory listed under `DOMAINS` or `ANY`: a personal account comes in only by invitation |
| `GOOGLE` | `hd` | the address is at `gmail.com`/`googlemail.com`, or `hd` equals the address's domain | `INVITED_ONLY` or `DOMAINS`, never `ANY` (a public issuer: a personal account carries no `hd` and comes in only by invitation) |
| `GENERIC` | none | never — a self-hosted issuer included | any; at installation level `INVITED_ONLY` only |

Presets are data: the issuer or its pattern, scopes, particulars, and registration instructions as
message codes carrying this installation's redirect URI.

**A templated issuer is substituted, then compared exactly.** For Microsoft's
`https://login.microsoftonline.com/{tenantid}/v2.0` the token's `tid` is substituted and `iss`
compared exactly, the signature still from the template's key set. The directory list decides, so a
templated issuer without one is refused at configuration. The preset answers which first path
segments make an issuer shared (`shared_issuer_paths`: `common`, `organizations`), and a form asks
for the list there in every mode, `ANY` included. It answers too which first path segments make an
issuer one that serves personal accounts (`personal_issuer_paths`: `common`, `consumers` and the
personal accounts' directory), where a form does not offer `ANY` (§10.4), and which directories hold
the personal accounts (`personal_directories`), which a form refuses in the directory list outside
`INVITED_ONLY` before the save, as the server does.

### 10.4 Admission: one axis, who comes in

An unverified address comes in nowhere. Then:

| Mode | Screen wording | Admits on the provider's word | Creates accounts |
|---|---|---|---|
| `INVITED_ONLY` | "Only people invited here" | A verified address the provider is **authoritative** for, meeting an account that already exists | No |
| `DOMAINS` | "Anyone from these organisations" | A preset with a directory claim: the directory is in `allowed_directories`. `GENERIC`: the address's domain is in `allowed_email_domains` | Yes |
| `ANY` | "Anyone this provider knows" | Every verified address; on a shared endpoint, from a listed directory (below) | Yes |

* **A preset with a directory claim ignores `allowed_email_domains`** — two lists that both admit are
  two doors. An empty list under `DOMAINS` admits nobody; domains without directories under such a
  preset admit nobody until a directory is named, and the screen says so.
* **A directory list narrows `INVITED_ONLY`** for a preset with a directory claim: an
  authoritative address from a directory not listed is not admitted on the provider's word. An
  empty list does not narrow.
* **A shared endpoint's list bounds `ANY`** (§10.3): on Microsoft's `/organizations` or `/common`
  only a directory in `allowed_directories` comes in, and a row stored without a list admits nobody
  new. One directory's own issuer is bounded by the issuer.
* The mode and lists decide who comes in **new**, and **which identities may be connected** to an
  existing account: the `LINK` step, the link by mail and a connection from a signed-in session
  (§11) admit only what the mode and lists admit (`identity_provider.not_admitted` otherwise), the
  member's own proof notwithstanding. An identity connected before keeps signing in, and daily
  sign-in reads no list, so tightening a list locks nobody out. An invitation's link (§12) is not
  new.
* **What newcomers get** is the provider's: nothing (the default), one role on the workspace, or one
  group of it — given in the transaction that creates the account, recorded as a grant. Where terms
  of use are in force that transaction is the agreement's, not the arrival's (§4.2). Only a
  workspace's own provider under `DOMAINS` or `ANY` names it; never `OWNER`, directly or through a
  group, which is checked when it is saved and again on arrival (a group gone or holding `OWNER` by
  then gives nothing). A person holding no membership anywhere is told an administrator still has
  to give access.
* A mode a build does not know admits nobody.
* Microsoft's personal-account directory is `9188040d-6c67-4c5b-b112-36a304b66dad`; a company's is
  its tenant GUID. Google directories are Workspace domains as `hd` answers them.
* **A personal account is admitted only by invitation** (UC-ID-09 check 1): configuration refuses
  what §10.3 rules out (`identity_provider.directory_personal`,
  `identity_provider.provisioning_personal`), and a row stored before reads an arrival from the
  personal-account directory under `DOMAINS` or `ANY` as under `INVITED_ONLY`, its list narrowing
  it — so it creates nobody, and the identities already connected through it keep working.

### 10.5 What a provider asks for

Every provider write — configuring, changing, offering, withdrawing, removing — takes a step-up
(§16), demands `identity_provider:manage` and is audited; reads accept `READ_CONFIGURATION`.

### 10.6 The switch lives in the list

A provider is created switched off and is switched in the workspace's list of ways in only.
`PUT /identity-providers/{id}` refuses a change of `enabled` with
`identity_provider.switch_in_list` and accepts the same value; the field is `deprecated` until the
next major contract version. Withdrawing and removing an offered provider are §17.3.

---

## 11. Connecting a provider to an existing account

Configuring a provider must never open somebody else's account by asserting their address; the
safeguard belongs to connecting, not to the provider kind.

| Account at a first arrival | What connects it |
|---|---|
| Holds a credential — a password, a second factor, or another provider's identity | **Its own proof** at the `LINK` step: the password, then the second factor if on. The pending credential carries provider and subject. |
| Holds a password, the workspace switched the password off | **A mailbox proof plus a fresh provider sign-in**: *Forgot your password?* mails a connect link (purpose `CONNECT`: thirty minutes, single use, newest wins). They replace the password, never the second factor; no password is stored. |
| Holds no credential (invited, never signed in, or its provider removed) | The provider's word only where it is authoritative for the address (§10.3); otherwise the mailbox (§7). |
| Holds only another provider's identity | Refused, naming the way in it has (`identity_provider.link_needs_mailbox` where no mailbox proof is possible yet). |

* **At a first, unauthenticated arrival the verified address must equal the account's**; another
  address connects only from a signed-in session.
* **From a signed-in session** (*Password and sign-in*, `POST /accounts/me/identities:connect` and
  `:complete`, [ADR-0078](../adr/ADR-0078-the-ways-back-in.md) §1): a step-up of the account (§16),
  then a fresh sign-in at a provider that is a way in here (`prompt=login`, `max_age=0`, `auth_time`
  after the flow left), on a flow bound to that session and marked a connection - neither a sign-in
  nor a step-up finishes it. The provider's address must be verified and need not be the account's;
  admission is the member's own proof (`MayAdmitWithProof`, §10.4). Refused for an account without
  an address (`identity_provider.connect_needs_address`, §4.1), for a provider the account is already
  connected to (`identity_provider.already_connected`), and for an identity connected to another
  account (`identity_provider.connection_taken`). Recorded as `identity.provider_linked` with the
  proof `SESSION`, and told to the person (§6). `GET /accounts/me/identities` lists the connections:
  provider and since when, never the subject.
* **Once connected, an identity is found by issuer and subject only**; one bound to another subject
  is refused, never re-pointed.
* `email_verified` alone activates and connects nothing.
* A refused provider sign-in is recorded in its own transaction, surviving the rollback.

---

## 12. Invitations and activation

* `POST /accounts:invite` creates an `INVITED` account and queues the mail. The token (`hbt_inv_…`)
  is hashed under a purpose label, shown once, lives fourteen days, redeemed once.
* **Without mail** (`features.mail` false, no `HUBTASK_SMTP_HOST`) nothing is queued: the token is
  minted in the invitation's transaction and the answer carries `invitation_link`, the link the
  mail would carry, shown once (no-store, no idempotency replay body). Never both: the mail's
  delivery mints a token of its own on every attempt and would kill a handed-over link. A rule's run
  is refused there (`accounts.invitation_needs_a_person`).
* `POST /accounts/{id}:renew-invitation` gives an invitation not yet accepted a new way to arrive -
  the mail again, or a new link shown once; the earlier link dies. With `delivery: LINK` it answers
  a link where mail is sent too, behind §16's step-up and the role ceiling: the invitation job and
  the delivery still waiting are cancelled and the unsent notification set aside
  (`notifications.replaced_by_link`) before the token is minted - never both. A delivery being sent
  is detached and cannot be stopped, so the renewal is refused meanwhile
  (`accounts.invitation_mail_sending`). An address already invited is
  `accounts.already_invited`, one already here `accounts.email_taken`.
* The mail links `<base>/redeem#token=…`, the token in the **fragment** (§14.4);
  `POST /auth/invitations:redeem` sets the first password through `SetPassword` (§6) and activates
  the account.
* **A redemption is a sign-in for the second-factor rule**: where `mfa_required_for` covers the
  person (§8), the redemption answers the `ENROLL` step (§4.2) instead of a session, and the session
  opens only once the factor is armed — the same as a password sign-in would. The redemption itself
  commits first (the password set, the token spent, the account `ACTIVE`, the terms recorded), as a
  reset does: a person who leaves the setup signs in with the password just chosen and meets
  `ENROLL` there.
* **A provider activates an invited account only with a second proof**: it is authoritative for the
  address (§10.3), or the person arrives through the invitation's own link — bound to the provider
  flow on the server, single use, expiring, not spent by a failed arrival; under `INVITED_ONLY` that
  link admits even a non-authoritative provider, for that account and the invited address only.
* Unknown, expired, accepted and foreign invitations are one refusal.
* `POST /auth/invitations:inspect` names the workspace and the invited address for a token that
  would redeem, before anything is typed; every other token gets that one refusal, and nothing is
  spent.
* **Terms at the invitation** ([UC-ID-19](../usecases/identity/UC-ID-19-agree-to-the-terms.md)):
  where terms are in force the redemption carries the link and version agreed to on the card and is
  refused without them (`auth.terms_not_agreed`) or against other terms (`auth.terms_changed`),
  before the token is looked up; activation and agreement are one transaction. A provider's start
  carries the agreement beside `invitation_token` on the flow, and the arrival that activates the
  account stores it; without it the arrival meets `TERMS`. A managed account, which has no
  invitation, agrees at its first sign-in, after `PASSWORD_CHANGE`.

---

## 13. Managed accounts

*Decided ([ADR-0074](../adr/ADR-0074-managed-accounts.md));
[UC-ID-20](../usecases/identity/UC-ID-20-give-someone-an-account-without-an-address.md).*
A **managed account** is one with a sign-in name and no address (`AccountSummary.managed`).

* An owner or administrator creates a `USER` account with a **sign-in name** instead of an address
  (`POST /accounts:create-managed`), and places it at a scope in the same step, through the grant's
  own checks: unique in the workspace, 3 to 32 characters after folding (compatibility form, lower
  case), no `@`, no whitespace or control character. An automation rule's act is refused
  (`accounts.managed_needs_a_person`): nobody would receive the start password.
* Hubtask draws the start password (80 bits, four groups of four in Crockford's alphabet) and
  answers it once, marked as shown once so no idempotency record keeps it; only its hash is stored,
  with `start_password_at`. The first sign-in meets `PASSWORD_CHANGE`, after any factor step (§4.2);
  every door that sets a password clears the mark, and the new password may not carry the name.
* Sign-in takes `identifier`: with `@` an address, without a sign-in name, one lookup, one refusal
  and the same kind of ledger subject (§4.3). The first field reads "Email address or sign-in name"
  where the workspace has a managed account (`sign_in_names` on the sign-in rules), elsewhere
  "Email address". Where the methods leave the password out, a sign-in name keeps its password
  (§4.1): the card draws the providers and, after them, a *Sign-in name* form.
* **The one exception to "an administrator does not recover an account":** whoever holds
  `MANAGE_MEMBERS` at the workspace may issue a managed account a new start password
  (`POST /accounts/{id}:issue-start-password`) — after a step-up, answered once as at creation,
  recorded (`account.start_password_issued`), every session and unfinished sign-in step of the
  account ended, the next sign-in into `PASSWORD_CHANGE` after an armed factor. Personal access
  tokens, the factor and the recovery codes stay; the attempt ledger is not cleared. Refused for
  every account that is not managed (`409 accounts.not_managed`) before the step-up is spent, and
  for an automation rule's act. Whoever issues it can sign in as the account and reaches whatever
  the account reaches, a private hub it holds a role in included — without the emergency access's
  notice to the hub's members (§22); see I-12.
* **A new way in is held to the ceiling** (decision #1462). Issuing a start password, requesting an
  address for somebody else's managed account, renewing an invitation in link mode and issuing a
  service account's token are refused with `access.role_above_own` (403), recorded, before any
  step-up, unless every role the account holds — or, for an invitation, the role it gives — is at
  or below the actor's own on the ladder of [domain-model.md](./domain-model.md) §3.2: an owner
  issues one for anybody, an administrator for nobody who holds `OWNER`. A managed account that is
  the workspace's only owner and is locked out is recovered on the server's side (the machine-side
  reset #1396 proposes), not by an administrator.
* What needs a mailbox says "not possible without a mailbox".
* **An address later:** the person, or whoever holds `MANAGE_MEMBERS` at the workspace, names one
  (`POST /accounts/{id}:add-address`). It waits on a pending credential of purpose `ADDRESS` for a
  day, the account unchanged; a newer request replaces it, at most one every ten minutes per account
  (`429 accounts.address_requested_recently`); the mail's token is minted at delivery. Whether the
  address is somebody else's here is not said at the request. Following the link
  (`POST /auth/address:confirm`, public, signing nobody in) makes the address the account's while it
  is still managed — an ordinary account from then on, reset by mail, the sign-in name kept as a
  second identifier; an address taken meanwhile is `409 accounts.address_taken`, every other
  unusable link `401 auth.address_link_invalid`. An erasure deletes the waiting address with the
  account's other pending steps.
* An address is added only where the password is a way in: where the workspace's methods leave the
  password out, the account would lose its one way in once it held an address (§4.1), so the action
  is not offered there and the server refuses it (the owner, 2026-10-12, #1282). The refusal is
  `409 accounts.address_needs_password`; the profile and *People* say why in the action's place,
  read from the sign-in rules (`methods`, the fallback included).
* *Managed accounts allowed* is the sign-in switch `managed_accounts`, default on, off the stricter
  value, with the installation's and the plan's default and lock (§18). Off stops new ones; the
  managed accounts already there keep signing in.

---

## 14. Sessions

### 14.1 The pair

| Credential | Shape | Life | Stored |
|---|---|---|---|
| Access token | `hbt_sat_` + base64url of a 128-bit HMAC-SHA-256 tag, the expiry, and the tenant, session and account ids, signed as [security.md](./security.md) §8 says | 15 minutes | Never; it verifies by its signature |
| Refresh token | `hbt_srt_<tenant>_<secret>` | 30 days, rotating | Hashed |

* A **session** is a row the person sees and revokes; both tokens end with it, and every request
  reads from it whether it is alive and the account may act.
* **Rotation and reuse.** Every refresh replaces the refresh token and slides the horizon; a
  retired one presented invalidates the family and raises the alert (T-01).
* A session records the user agent (at most 400 characters), an IP class (IPv4 /24, IPv6 /48; never
  the address) and `signed_in_with`: `PASSWORD`, `PASSWORD_TOTP`, `PASSWORD_RECOVERY`, `OIDC` (with
  the provider), `INVITATION` or `RESET`.
* There is no cookie session: every route takes a bearer.

### 14.2 Bounds

A session is refused on its next request when `created_at < rotation_from`, when it is older than
`session_max_days`, or when it has been idle longer than `session_idle_minutes`. The two bounds are
written onto the session when it opens: a tightened bound reaches new sessions only, and
`rotation_from` ends the old ones in one write.

### 14.3 Seeing and ending sessions

* `GET /auth/sessions` lists only sessions open by the next request's checks; expired ones age out
  through the `SESSION` retention kind, no job.
* `DELETE /auth/sessions/{id}` ends one; `POST /auth/sessions:revoke-others` ends all but the
  caller's (*Sign out everywhere else*); `DELETE /auth/sessions` ends all, for the API and `hubctl`.

### 14.4 Credentials in a client

* The web app keeps both tokens in `sessionStorage`, never longer than the tab; signing out ends the
  session at the server and discards the copy.
* An installed app keeps a pair per workspace it holds, with the workspace's address and the
  account, in the system's keystore through the shell (one entry per workspace's origin) and the
  open workspace's in the page's memory - never in the webview's storage - so a restart signs nobody
  out; signing out ends the session, withdraws the app's grant (§15.3) and removes the entry and the
  copy. *Forget this workspace* does the same for any workspace the app holds, with that
  workspace's own pair, and takes it off the app's list; forgotten while its server cannot be
  reached, the copy and its key go at once and the grant is withdrawn by the next start that
  reaches it, its entry kept until then.
* A client exchanges the refresh token in **one place, once per refusal**: a `401` gets one refresh
  and one retry, concurrent requests sharing the exchange in flight.
* A credential is never put in a URL, a log, a message or the DOM beyond its field. One arriving in
  the address — the invitation token in `/redeem`'s fragment, `code` and `state` at
  `/auth/callback` — is removed from the history entry before the first request leaves.
* A client does not shape-check a personal access token.

---

## 15. Credentials for machines and apps

### 15.1 Personal access tokens

* `hbt_pat_<32 hex digits of the tenant>_<43 characters, base64url, 32 random bytes>`; scanning
  pattern `hbt_pat_[0-9a-f]{32}_[A-Za-z0-9_-]{43}`, so GitHub and GitLab secret scanning find it.
* The tenant travels inside because the lookup runs behind row level security; naming the wrong one
  gains nothing, as the hash covers the whole string.
* Shown once; stored as an HMAC under its own purpose label ([security.md](./security.md) §8).
* A mandatory expiry of at most one year, scopes, the last use visible. An `admin:*` scope takes a
  step-up (§16); `admin:tenants` and its subset for a purchase platform, `admin:provisioning`, are
  checked against the operator register (§19).
* It is the HTTP Basic password of a CalDAV client, on the CalDAV tree only
  ([security.md](./security.md) §4, T-22).

### 15.2 Service accounts

No password, factor or sign-in; tokens only, one tenant, their own role. A service account may be
an operator (§19), so provisioning by a platform does not depend on a person who may leave.

### 15.3 This installation as an OAuth2 provider

* Authorization code + PKCE only; `S256` is the only challenge method.
* An administrator registers clients: a name, at most ten **exact-match** redirect URIs; a
  confidential client's secret (`hbt_ocs_…`) is stored hashed and shown once.
* **The authorization endpoint is headless.** `POST /oauth/authorize` is called by the signed-in
  person — never a token — from the consent screen, which consents only ever to catalogue scopes
  (`catalogue.Scopes()`) and never to an `admin:*` scope or `agent:destructive`
  (`access.token_scope_unknown`): minting those asks a step-up and the register, and a consent asks
  neither. A grant session carries none of them, whatever its grant once stored.
* The code (`hbt_oac_…`) lives two minutes and is exchanged once.
* The token endpoint takes this API's JSON and RFC 6749's own form - a form-encoded body, the
  client's credentials as Basic or in the body, `authorization_code` and `refresh_token` grants,
  answered with `access_token`, `token_type`, `expires_in`, `refresh_token` - for clients that are
  not Hubtask's own, an Alexa skill's account linking among them
  ([ADR-0093](../adr/ADR-0093-voice-assistants-through-a-skill-of-our-own.md)).
* Issued tokens are the session pair of §14 leashed to the **grant**: the session carries its
  scopes, revoking the grant ends its sessions, and every act through it is audited with the client
  as an actor attribute. Grants are listed per account with client, scopes and last use.
* **The installed apps are a built-in public client**
  ([ADR-0096](../adr/ADR-0096-the-installed-apps-sign-in-through-the-system-browser.md)): one
  identifier in every workspace of every installation (`AppClientID`, answered as `app_client_id`
  by `/meta/capabilities`), no secret, no registration. Its redirect is `http://127.0.0.1` or
  `http://[::1]` on any port with the path `/oauth` on the desktop - never `localhost`, which a hosts
  file can point elsewhere - and exactly `eu.hubtask.app:/oauth` on Android (RFC 8252 §7.3, §7.1);
  nothing else, and `S256` as for any client. The app asks for no scope: the consent names the
  device and its system (`device`, `platform`), and the grant carries a session's scopes (§15.4).
  Each consent writes a client row of its own, marked with the platform and named by the device
  (migration 0214), so two devices are two grants signed out one by one; the registry lists only
  registered clients, and such a row presented by its own identifier is no client. The exchange
  names the built-in identifier and finds the row through the code. The app's own sign-out
  (`DELETE /auth/sessions/{id}` of its session) withdraws its grant; the grant list names it
  "Hubtask app for {system} on {device}" with *Sign out*.
* **The flow** (desktop): the app reads `/meta/capabilities` at the address typed - nothing answers,
  not Hubtask, older than the app (F7 Decision 12; a development build - `0.0.0`, `main-<commit>`
  or a build of main, `<release>+main.<commit>` - counts as newer) or an installation's own address in multi mode is
  refused at the field before the browser opens -, opens a loopback listener, and hands
  `/oauth/consent` at the workspace's host to the system browser with the challenge and a state;
  the verifier stays in the page's memory. The redirect's page is the app's own ("Back to the
  app"), the code is exchanged at `/oauth/token` from the webview, and the pair goes to the
  keystore (§14.4). The installed apps' webview origins pass CORS for that ([security.md](./security.md) §9).
* **A passkey step-up in the app** (ADR-0096 decision 5) goes the same way: the app asks
  `POST /auth/step-up:passkey-options` with its own session, opens a loopback listener and hands
  `/app/passkey` at the workspace's host to the system browser, the options in the address's
  fragment, which no request carries. That page runs the ceremony at the relying party's own origin
  (§23.3) and sends the answer to `http://127.0.0.1:{port}/oauth` as the redirect's `code`, with the
  app's state; the app presents it to `POST /auth/step-up` as any key's answer. The challenge is
  bound to the app's session (§23.3), so the answer is worth nothing to anybody else, and the page
  sends nothing to the server. A step-up at a provider does not go through the browser yet.

### 15.4 What a session carries

Every declared scope except `admin:*` and the agent capability (`catalogue.SessionScopes`), save for
the elevated session of §19. A grant session carries only its grant's scopes.

---

## 16. The step-up

A fresh proof on the current session, demanded by a privileged action.

### 16.1 Methods: whatever the account holds

| Method | Who holds it | How it proves |
|---|---|---|
| `PASSWORD` | An account with a password | The password, checked as at sign-in |
| `TOTP` | An account with the authenticator app armed | A current code |
| `PASSKEY` | An account with a passkey or security key of the workspace's relying party | Its answer to `POST /auth/step-up:passkey-options`, presence enough (§23.4) |
| `RECOVERY` | An account with a second factor (the app or a key) and at least one code left | A recovery code, consumed |
| `PROVIDER` | An account with an identity at a provider switched on in its workspace | A fresh sign-in there |

`stepup.Methods` answers the methods held, in this order; the refusal's `params.methods` carries
them and the client builds its prompt from that list alone. `Methods` cannot see the host a prompt
runs at: the key's options are refused at another host (`auth.passkey_unavailable`), and the prompt
then offers the other ways.

**`PROVIDER` is verified twice.** The flow sends `prompt=login` and `max_age=0`, bound to the
session that asked; the proof holds only when the ID token's subject is the identity connected to
this account (another is refused, never connected) and `auth_time` is present, after the flow left,
at most a minute ahead, and inside the step-up window — otherwise `auth.step_up_provider_not_fresh`.

### 16.2 The proof and its use

* `POST /auth/step-up` (or `/auth/step-up:provider` and its return) answers a step-up token
  (`hbt_sup_…`), recorded on the session, valid for `HUBTASK_STEP_UP_WINDOW` (five minutes by
  default), **consumed by the one privileged action** it is presented to, which does not learn how
  it was proven.
* Without one, a privileged action answers `403` `auth.step_up_required` with the methods; only then
  does a client ask, sending the token with the one retried request (the `X-Hubtask-Step-Up` header,
  or a restore's `step_up_token` in its body).
* Every step-up is audited with its method, never its credential; `RECOVERY` also records the
  consumed code.
* **An act may accept only some methods.** A change of a workspace's address accepts `PASSWORD` and
  `PROVIDER` alone ([multi-tenancy.md](./multi-tenancy.md) §3.1): its demand names the account's
  methods among those, with `purpose` `change_address` so the prompt says why a passkey is not
  offered, and a proof given another way is spent and refused as `auth.step_up_method_refused`.

### 16.3 Which actions demand it

**Each privileged operation declares its step-up on its use case descriptor** (`StepUp`); the
architecture test fails one that does not. The descriptors are the list: a workspace's deletion
request (a person's; a service account whose own register row is a service account's sends the
typed name alone, having no proof to give — [multi-tenancy.md](./multi-tenancy.md) §5), granting or revoking `OWNER` — changing who is in a group that holds it, and deleting such
a group, included —, an `admin:*` token, the workspace's `sign_in_policy` (the one member of `PATCH
/tenant` that asks), §13's new start password, §9's reset of somebody's second factor, connecting a provider from a session (§11), adding or
removing a passkey or a security key (§23.2), a private hub's emergency access (§22), and every write of §6
(bearer door), §8–§9, §10.5, §17.2, §19 and [backup-restore.md](./backup-restore.md) §8's
destructive modes and §8.5's erasures carried out again and cases written again after a
point-in-time recovery,
configuring or removing one of the installation's own backup targets (backup-restore.md §2), an
invitation renewed as a link where mail is sent (§12), and an operator's change of a workspace's
address ([multi-tenancy.md](./multi-tenancy.md) §3.1).

---

## 17. Nobody is locked out: the ways back in

**No decision of the platform or of a level above a person takes away *whether* they can sign in**
([P-16](../vision/principles.md#p-16-nobody-is-locked-out)), only *how*. A door that would leave
somebody with no way in either refuses (§4.1's last-way-in guard) or a way stays open, and no way back skips a second factor (P-02).

### 17.1 The fallback

The password opens **whenever the resolved methods leave no way in that works** — the password is
not among them and no provider is a way in now — **whatever the cause**: an ended offer, an
installation default or lock, a lifted rescue lock, a restore or import, two administrators
switching off the last two ways at once, a plan that leaves the workspace's own providers out
([multi-tenancy.md](./multi-tenancy.md) §4.2).

* It opens for **every** account holding a password, under the workspace's password and factor
  rules; one without a password is mailed a link to set one (§7).
* Every sign-in through it is recorded in the workspace's trail with its cause (`NO_WAY_IN` or
  `OPERATOR`); the sign-in settings show it until a way in is switched on.
* It is read wherever the ways in are resolved; no job runs.
* A managed account (a sign-in name and no address) needs no fallback: no provider can reach it,
  so its password door stays open whatever the workspace's methods say (§4.1).

### 17.2 The operator opens the password for one workspace

The fallback cannot see a provider switched on but broken; for that an operator opens the password
for **one named workspace** (`POST /admin/tenants/{id}:open-password`):

* 24 hours by default, at most seven days, never extended (a second opening is new); it can be closed
  early (`:close-password`).
* Requester (free text) and reason are required; their texts go to the workspace's trail (read with
  `READ_CONFIGURATION`) and live on the row only while the opening does, the installation's journal
  recording only `requester_present` and `reason_present`.
* The workspace's administrators are mailed when it opens and closes; the sign-in settings show it
  with requester and reason.
* It is the fallback with cause `OPERATOR`, overriding the workspace's switch and any installation
  lock, touching no content. It takes the operator register, `admin:tenants` and a step-up; a
  suspended workspace is refused.

### 17.3 Withdrawing and removing an offered provider

* **A count, not names.** An offered provider shows how many workspaces have it switched on, from a
  read-only database function that answers only the number.
* **Withdrawal is announced.** The operator names a date — fourteen days ahead by default, at least
  24 hours — seeing the count. Until then the provider works, each workspace using it shows the
  date, and the operator can cancel; on the date (read, no job) it is switched off everywhere,
  identities kept for a later offer.
* **Withdraw now**, for a compromised provider, ends it at once behind a step-up and a confirmation
  repeating the count (compared in the transaction). Use never blocks a withdrawal.
* **Removal follows an ended offer**: refused while the offer stands and a workspace uses it
  (`identity_provider.withdraw_first`). It deletes the connections; offering again does not restore
  them, and the dialog says so.

### 17.4 Where the ways back end

* A lost second factor with lost recovery codes: an administrator resets it (§9), and the next sign-in enrols a new one where the workspace demands it.
* A password switched off on purpose is honoured; a broken provider there: §17.2.
* No address: §13. No mail server: §17.2 or the instance file (§19).
* An installation nobody can run: a server command
  ([UC-INS-03](../usecases/admin/UC-INS-03-get-back-into-a-locked-installation.md)).

---

## 18. The levels of the sign-in settings

```
product bounds (§5.2)  →  the installation's default and lock  →  the plan's, under the installation's lock
                      →  the workspace, where no lock lies
```

* The installation sets a **default** and a **lock** per switch, as every instance setting
  ([multi-tenancy.md](./multi-tenancy.md) §4.1); a locked control shows **the value, the reason and
  who set it**. A lock's origin, `INSTANCE` or `PLAN`, tells "ask your administrator" from "ask
  your provider". A workspace's plan sets a default and a lock the same way: it tightens what the
  installation left open and never writes under its lock; where the installation locks a switch,
  the plan's value for it is not read at all ([multi-tenancy.md](./multi-tenancy.md) §4.2). The
  level above a workspace is the installation and its plan together; the workspace's screen names
  the plan (`plan` on the sign-in policy) and says "your plan" for what the plan set or locked.
* **A workspace only ever tightens**, enforced field by field; a screen offers nothing looser than
  the level above.
* `Effective(product, instance, plan, workspace)` resolves the rule on read for the sign-in path,
  the settings screen and the check route, so a change is in force at once.
* Each level has one screen for every sign-in switch, showing source and lock.
* Writing the workspace's rule takes a step-up (§16.3) and is audited with before and after.
* Locking the installation's methods with the password among them opens the password in **every**
  workspace while locked; for one workspace the lever is §17.2.
* Locking the installation's methods with providers among them — `[OIDC]` or `[PASSWORD, OIDC]` —
  turns on, in **every** workspace, each offered provider admitted as *Only people invited here*:
  it creates no accounts, only another way in for people already there, and connecting it asks the
  account's own proof (§4.1). A provider admitted by domain or to anyone stays each workspace's
  switch — the installation would otherwise admit people into a workspace that did not decide it
  (P-07). Each row says which applies (`installation_lock`), on the installation's screen and the
  workspace's, where the mandated provider's switch is shown on and cannot be turned off
  (`identity_provider.mandated`). The mandate is read, never written into a workspace's switches:
  lifting the lock returns every workspace to its own choice at once, and where that leaves no way
  in the fallback opens (§17.1). While the mandated provider's offer stands it is a way in, so the
  fallback stays shut; the operator's opening (§17.2) still overrides it. The installation's count
  of a mandated provider is every live workspace, so its removal waits for the withdrawal.
* A plan that locks the ways in with providers among them mandates the same offers in every
  workspace on that plan, read the same way and lifted the same way — a move off the plan included.
  Where the installation locks the ways in itself, its lock decides and the plan's is not read. The
  count of a mandated provider includes every live workspace on such a plan; the installation's own
  list names only its own lock (`installation_lock`), so a removal the count refuses is explained by
  the count, not by that column.
* *The workspace may show its own name and logo* is the switch `own_branding`, on by default, off
  the stricter value, with the installation's and the plan's default and lock
  ([ADR-0112](../adr/ADR-0112-a-workspace-shows-its-own-name-and-logo.md)). Off refuses every
  change to the workspace's three pictures and its header's choice with `workspace.branding_off`
  (403), its parameter `origin` the level that switched it off, and a client shows the product's
  name; what is stored stays. The pictures and the choice themselves are the workspace's, set
  under STRUCTURE (`PUT /tenant/branding`, `PUT`/`DELETE /tenant/branding/{picture}`). Every
  member - a role on one hub is enough - reads the name and the look the header shows through
  `GET /tenant/look`: the name, the choice and the picture identifiers, the product's name and
  none where the switch is off. The workspace's set-up (`GET /tenant`) stays a READ at the
  workspace.
* **Never a switch:** exporting, deleting or asking about one's own data, language, time zone,
  accessibility. Rate limits, the lockout curve, the key ring, and a workspace's name, colour and
  start page have no installation level; language and time zone may be defaulted there, never locked.
* The legal links (imprint, privacy, terms, accessibility statement) resolve
  `workspace → plan → installation → nothing`, answered by `/auth/sign-in-rules`; none set, no line
  shown. A plan sets and locks them as the installation does, under the installation's lock; moving
  a workspace to a plan with other terms asks everybody once more, as a changed link does
  ([multi-tenancy.md](./multi-tenancy.md) §4.2). A plan's terms answer `terms_set_by: INSTALLATION`:
  the provider is whom a person who does not agree asks, as for the installation's. The provider's
  account link (`account_url`) resolves from installation and plan only (§4.2 there): it is no link
  a workspace sets, the footer shows or the sign-in rules answer.
* The **help links** - the support contact (`support_url`, `https` or `mailto:`) and the
  documentation (`docs_url`) - are set, locked and resolved exactly as the four legal links, and
  answered with them by `/auth/sign-in-rules` and `/meta/capabilities`, but the footer never draws
  them: Help shows them ([user-experience.md](./user-experience.md) §5.8).
* The terms' **version** (`terms_version`, optional, at most 64 characters on one line) belongs to the
  terms link: it resolves with it, from the same level and under the same lock, and a level sets
  one only beside a terms link of its own (`auth.terms_version_without_link`); a workspace that
  gives up its own link loses its version with it. Terms are in force where a terms link is; an
  account has agreed while its stored link and version equal the ones in force, so changing either
  asks everybody once more at their next sign-in (§4.2).

---

## 19. Operators and the elevated session

| Rule | Detail |
|---|---|
| The register | `operator` lists the accounts (people or service accounts) running this installation, checked when `admin:tenants` or `admin:provisioning` is minted **and** exercised. |
| Narrow functions | `is_operator`; `operator_roster(caller)`, the register with each account's name, address or sign-in name, kind and workspace, answering nothing to a caller the register does not name and never naming another account; `enlist_operator` and `dismiss_operator`, the writes. All `SECURITY DEFINER`; the table has no row policy and no grant to the application role. |
| The empty register | Answers *yes* only for an active `OWNER` on an installation with **exactly one** workspace. Adding the first entry therefore adds the person adding it as well, in the same statement and under a lock, both journalled. |
| The first start | An installation with no workspace and an empty register prints a one-time setup code on each API process's standard error at start - thirty minutes, single use, only its hash stored (`instance_setup_code`). `POST /auth/installation:set-up` spends it on the first workspace, its owner with a password, and the owner's register entry, in one transaction, journalled as `instance.set_up`; a second setup is refused `setup.already_done` (409), a wrong code `setup.code_wrong`, an expired one `setup.code_expired` (403). `features.setup_open` says whether it is offered. |
| The environment | `HUBTASK_OPERATORS` (`workspace:address`, a bare address in single mode) adds the named accounts at start and on the scheduler's first tick of every minute, journalled under the variable's name; it never removes anybody. The health report names the entries still waiting for their account. |
| The way back | `hubtask operator add --workspace <short name> --email <address>`, run where the server runs with its configuration, adds the account and journals it as the machine's. No route reaches it. The health report names it when an installation with more than one workspace has an empty register (`config.operator_register_empty`). Where the workspace itself is locked - suspended or set for deletion, so every credential of its operators is refused - `hubtask workspace cancel-deletion --workspace <short name>` and `hubtask workspace resume --workspace <short name>` make the control plane's two edges back, with the same guards, trail and journal entries, recorded as the machine's (`SYSTEM`, label `machine`). Where no mail goes out, `hubtask account reset-link --workspace <short name> --email <address>` prints the reset link the mail would carry - minted by `MintResetToken`, hash stored, journalled as `instance.reset_link_issued` without the address or the token - and the no-mail sign-in text names the command. Where a workspace has no owner who counts, `hubtask workspace grant-owner --workspace <short name> --email <address>` makes one of its own active members its owner - refused while an owner who counts remains, decided under the owners' lock - with `membership.granted` in its trail (`SYSTEM`, label `machine`), `instance.owner_granted` in the journal without the address, and `owner_changed` to a purchase platform. |
| The bound on a token | A token carrying `admin:tenants` or `admin:provisioning` whose holder the register does not name keeps its other scopes; an administrative route refuses it with `access.operator_register_required` (403). A register that cannot be read withholds the scope too (`access.operator_register_unreadable`, 503). |
| Who can be added | Only an active account (`admin.operator_not_active`), named by workspace and address or, for a service account, chosen from the caller's own workspace and sent by identifier. |
| The last operator | Cannot be removed: `dismiss_operator` deletes only while more than one remains (`admin.operator_last`); an account not in the register is `admin.operator_not_registered`. |
| Elevation | An operator raises **their own session** to `admin:tenants` with a step-up (`POST /auth/sessions:elevate`, or `hubctl admin elevate` on a `hubctl login` session): one hour, never sliding or renewed, the register read on every request, both ends in the installation's journal. A running hour is not replaced: a second raise is `auth.session_already_elevated` (409) before any proof, naming the end. A token refresh rotates the same session and keeps the hour. A machine holds a personal access token with `admin:tenants`, or a purchase platform's service account one with `admin:provisioning` ([api-guidelines.md](./api-guidelines.md) §7), minted with a step-up from the web app or `hubctl token create`; the hour gains `admin:tenants` alone. |
| The `/instance` area | **Absent**, not disabled, for anybody but an operator (`instance.reachable` in `/meta/capabilities`); on a single-workspace installation it is the last group of the administration for an operator who reaches the administration, and the account menu's row otherwise; it shows what [multi-tenancy.md](./multi-tenancy.md) §4.1 allows, the key ring shown, never turned there, and offers what the API serves and the configuration permits. |
| Three doors, one API | The area, `hubctl admin` and `HUBTASK_INSTANCE_FILE` share the use cases and refusals; under `enforce` the file refuses the writing routes, naming the path. |

---

## 20. What is recorded, and what never travels

* No password, hash, token, secret, recovery code or reset link appears in a log, metric, trace,
  audit entry or error (rule 10, [security.md](./security.md) §4 T-18).
* Every sign-in, refusal, step-up, credential or provider change, withdrawal, fallback use,
  operator opening and agreement to the terms of use is audited ([audit.md](./audit.md)); every
  refused sign-in or refresh counts in `hubtask_auth_failures_total{reason}`, every step a sign-in
  is handed before its session in `hubtask_auth_sign_in_step_total{step}`, and every
  forgotten-password request alike, with no label, in `hubtask_auth_password_reset_requested_total`,
and every stored hash brought up to the current cost (§5.3), with no label, in
`hubtask_auth_password_rehashed_total`.
* The session's user agent, IP class and method, the reset and invitation tokens, the opening's
  requester, the provider identities and the latest agreement to the terms are personal data in the
  [data catalogue](../privacy/data-catalog.md).

---

## 21. Open points

| # | Point |
|---|---|
| I-10 | Whether a lever beyond §17.2 is needed for a workspace whose password is off on purpose — the owner's to decide. |
| I-11 | Passkeys and security keys: decided (§23, [ADR-0085](../adr/ADR-0085-passkeys-verified-in-house.md)), not built — milestone PK. Plans: decided ([multi-tenancy.md](./multi-tenancy.md) §4.2, [ADR-0086](../adr/ADR-0086-plans-a-level-for-providers.md)), being built — milestone PL; the sign-in rule and the legal links resolve through them. Custom domains follow. |
| I-12 | Decided for `OWNER` (§13, "A new way in is held to the ceiling", decision #1462). Still open: a role in a private hub at or below the issuer's own lets the issuer reach the hub through the account without §22's notice. |
| I-13 | Whether a second factor armed, removed or replaced, or recovery codes regenerated, is told to the person by mail as a changed way in is (§6, [ADR-0078](../adr/ADR-0078-the-ways-back-in.md) §6 names neither) — the owner's to decide. |
| I-14 | Decided ([decision #1511](https://github.com/Jersyfi/hubtask/issues/1511), option b) and built: a provider's admission settings bound which identities members may connect as well as who comes in new (§10.4). |

---

## 22. Private hubs

A private hub is reached only through a membership on the hub itself, on a collection in it or on
an entry in one; a role held on the workspace - its owners' and administrators' included - grants
nothing there ([ADR-0073](../adr/ADR-0073-private-hubs.md) §1,
[UC-ID-16](../usecases/identity/UC-ID-16-keep-a-hub-private.md)). The rule is
`service.EffectiveRole` and `service.Allows` on a path the authoriser marks private; the
authoriser reads the mark from the hub itself (`Memberships.HubsOf`), never from how a caller
built the path, and resolves every role in the product (`test/architecture`,
`TestTheRoleIsResolvedOnlyByTheAuthoriser`).

| Act | Who | Answer otherwise |
|---|---|---|
| Create a private hub (`private: true`) | a person (`USER`) holding any role anywhere in the workspace, with `containers:write`; no `STRUCTURE`. The creator is granted `OWNER` on it in the same transaction, audited as `membership.granted` | `access.not_permitted` 403 for a service account or somebody holding nothing; `containers.private_only_hubs` 422 on a collection |
| Create a private hub from a template (`POST /containers:from-template`, `private: true`) | a person holding `STRUCTURE` on the workspace, as for a shared hub from a template - holding only the right above does not suffice; then as above. All asked before the transaction ([configuration.md](./configuration.md) §6) | `access.not_permitted` 403; `containers.private_hubs_off` 403 |
| Make an existing hub private | `STRUCTURE` on the workspace **and** `OWNER` held on the hub itself | `access.not_permitted` 403; not found for a hub the actor cannot see |
| Share it again | `OWNER` held on the hub itself | the same |
| Anything in a private hub the actor holds nothing in | nobody | `containers.not_found` / `items.not_found` 404, as for a hub that is not there (T-04) |

A role on the workspace never makes anybody a hub's owner: whoever created a shared hub owns it
only once granted `OWNER` there.

**No group inside a private hub.** A group's members are changed by whoever holds
`MANAGE_MEMBERS` on the workspace, so a group holding a role in a private hub would be the
administrators' way in - the one way ADR-0073 §1 rules out. Granting a group a role on a private
hub or below it is refused (`memberships.group_in_private_hub`, 422), and so is making a hub
private while a group holds a role in it (`containers.private_hub_has_groups`, 409). Both take the
hub's row first (`HubLocks`), so the two cannot pass each other. It refuses only what concerns a
private hub; nothing that existed before private hubs behaves differently.

**Who else follows the rule.** A rule matches an event of a private hub only when its `run_as`
reaches the hub; a webhook subscription delivers it only when its creator does, a trigger poll
answers it only when the caller does; a notification about an entry in one goes only to a recipient
who reaches it ([automation.md](./automation.md) §2.0, §3.1). The installation's message bus is the
operator's, like the database, and carries every event.

**What administrators see** (ADR-0073 §3): `ListPrivateHubs` (`GET /private-hubs`), with
`MANAGE_MEMBERS` on the workspace, answers each private hub's identifier, its owners (accounts
holding `OWNER` on the hub itself), the counts of its collections and entries, the bytes of its
attachments, when it was made, and while it is in the trash when it went and when it is purged —
never a name, a description or anything inside. `Workspace.private_hubs_offered` is true where the
workspace has more than one person who can act (`USER`, neither anonymised nor deleted); a client
offers *Private* only then, the server accepts it always.

**The emergency access** (ADR-0073 §4, `OpenPrivateHub`, `POST /private-hubs/{hubId}/accesses`).
The workspace's owner - a person, never a service account or a rule - opens a private hub they
hold nothing in, with a fresh step-up and a reason of 1 to 500 characters, for one hour. It is not
renewed: while one runs a second is refused (`containers.emergency_running`, 409, naming its end),
and one after it ended is a new act. A shared hub is refused (`containers.emergency_not_private`),
and so is one the owner holds a role in (`containers.emergency_not_needed`); anybody else is
refused before the hub is looked up (`access.not_permitted`).

* **Every member is told before anything is read.** One transaction takes the hub's row, writes the
  access (`private_hub_access`), writes every member's notification record (category
  `EMERGENCY_ACCESS`, never switched off, the access as its subject) with the mail's job, and the
  trail's entry `container.emergency_access_opened` - the reason masked there, because it is
  written to the members and the trail is read by administrators and auditors. The access counts
  only once all of it is committed.
* **Mail and the app.** The mail says who, from when until when in the reader's zone, and why; the
  hub's name only where the reader lets titles travel. It travels under its own job kind,
  `notification.emergency_access`, which a process of the previous release has no handler for, so
  it is never sent with another category's words during a rollout. Every member is also told in
  the app from their own record, whatever the mail did - `GET /accounts/me/emergency-notices`, the
  last 30 days - which is how a managed account without a mailbox is told: once, when the app
  opens, in a dialog the member confirms; afterwards behind the bar's mark and on the hub's row in
  the navigation, and no view draws a banner for it (`design-system.md` §11.6). The hub lists its
  accesses to whoever reads it (`GET /private-hubs/{hubId}/accesses`).
* **The member confirms it once** (UC-ID-16 check 10, `AcknowledgeEmergencyNotice`,
  `POST /accounts/me/emergency-notices/{accessId}:acknowledge`). A person confirms an access they
  were told of by that record, within the same 30 days; anybody else - the owner who opened it, a
  member of another hub, a service account - is answered not found
  (`containers.emergency_access_not_found`), never forbidden. The confirmation is one row per member
  and access (`private_hub_access_acknowledgement`), gone with the access and with the account, and
  the trail's entry `container.emergency_notice_acknowledged` names the hub and the access, never
  the reason. A second confirmation writes neither. The member's notices answer it as
  `acknowledged_at`; only the member reads it. The hub's list of accesses (`PrivateHubAccess`) does
  not say who confirmed: the owner who opened the hub learns it from the trail alone.
* **What it opens, and for whom.** While it runs, the authoriser judges a path through the hub as
  shared for the opener alone, and only while they still hold `OWNER` on the workspace. It counts
  only for a person present: a request through the REST API marks its actor so
  (`ActorContext.Present`); the sync service takes the mark off for what lands in a device's
  replica, and a CalDAV client, the calendar feed, a job, an AI agent and `Hidden` (rules,
  subscriptions, notifications) never carry it. Nothing of the hub outlives the hour.

**The setting** (ADR-0073 §6). *Private hubs allowed* is the identity rule's switch `private_hubs`
(§18), on by default, off the stricter value, with the installation's and the plan's default and
lock. Off refuses a new private hub - created or marked - with `containers.private_hubs_off` (403)
and changes nothing else: every private hub already there stays private, is shared again by its
owner, and opens through the emergency access. The web app draws it on the administration's
*Private hubs* page, which is drawn wherever the workspace has more than one person
(`Workspace.several_people`); `private_hubs_offered` is that and the switch.

**The last member** (ADR-0073 §5). A member is an account, neither anonymised nor deleted, holding a
role on the hub, on a collection in it or on an entry in one. When a revocation, or an erasure that
anonymises or deletes the account, leaves a private hub without one, the same transaction moves the
hub into the trash as the system with the ordinary grace (`container.deleted`, reason
`private_hub_orphaned`) and mails every owner of the workspace a membership message that names
neither the hub nor the person. The retention pass does the same for a hub a path missed. The
workspace's owners cannot restore it - they reach nothing in it; taking it over is the emergency
access, letting it go is the purge. A person's grant on a hub or below takes the hub's row too, so a
role given while the last member leaves is seen.

---

## 23. Passkeys and security keys

**Decided for milestone PK** ([ADR-0085](../adr/ADR-0085-passkeys-verified-in-house.md); the owner,
2026-10-15). **Built:** adding one (§23.2's limit, recovery codes and step-up, §23.3, §23.5) - the
`webauthn_credential` table, the verifier in `infrastructure/webauthn`, `ListOwnPasskeys`,
`StartPasskeyRegistration` and `CompletePasskeyRegistration`; renaming and removing one
(`RenameOwnPasskey`, `RemoveOwnPasskey`), and a key counted as the second factor where the profile,
turning the app off and the recovery codes ask (§8, §9, `SecondFactor`); signing in with a passkey
alone (§23.4: `StartPasskeySignIn`, `CompletePasskeySignIn`, the `PASSKEY` method); a key as the
second-factor step, the step-up and the setup during sign-in (§23.4: `StartPasskeyStepUp`,
`StartPasskeyEnrollment`, `CompletePasskeyEnrollment`, the assertion at `CompleteSignIn` and `StepUp`).
Replacing the authenticator app reads the app alone, as it replaces only the app.

### 23.1 One credential, two strengths

A **passkey** and a **security key** are the same thing to the server: a WebAuthn credential, a
public key the account holds. What it proves is read from each ceremony, not from what the person
calls it:

| The ceremony carries | It proves | It serves as |
|---|---|---|
| User verification (the UV flag: fingerprint, face, device PIN) | something held and something known or been | a way in on its own (`signed_in_with = PASSKEY`) that satisfies `mfa_required_for`; the second factor; a step-up |
| User presence only (the UP flag: a key without a PIN) | something held | the second factor after the password, beside the code; a step-up |

A credential that once answered with UV and later without is held to the ceremony in front of it.

### 23.2 What an account holds

| Rule | Detail |
|---|---|
| How many | At most one authenticator app (§8) and up to ten WebAuthn credentials; an eleventh is refused before the ceremony, and the profile does not offer it (P-05). |
| What is stored | The credential id, the public key as COSE bytes, the sign counter, the backup flags, the transports, the person's name for it, when it was added and last used — in a table of its own under the tenant's row security (rule 3). The name is user content (rule 10). |
| Recovery codes | The first factor of any kind answers ten recovery codes when the account holds none (§9); they back every factor. |
| Holding a second factor | An account holds one when it has the authenticator app armed **or** at least one WebAuthn credential. `FactorRule` reads it that way, the `ENROLL` step offers both, and the last factor is not removable where the rule requires one. |
| Who may hold one | People only; a service account holds tokens (§15.2). A managed account (§13) may hold passkeys; an issued start password leaves them as they are. |
| Adding, renaming, removing | Adding and removing take a step-up (§16.3), are audited as `auth.passkey_added` and `auth.passkey_removed` without the name, and tell the person as every change to a way in does. Renaming takes the session alone. |

### 23.3 The relying party

| Rule | Detail |
|---|---|
| RP ID | The workspace's canonical host (`tenant_host`, a subdomain in multi mode, the installation's host in single mode) — never the registrable parent, so one workspace's passkeys are never offered in another (P-01). A changed host ends its passkeys (UC-INS-19, UC-INS-15). Each credential records the RP ID it was made for (migration 0163); one of another host counts as no factor, the profile says so, and it can always be removed. A row made before the column counts as the workspace's. |
| Origin | The scheme of `HUBTASK_BASE_URL` and that host, with the base URL's port where it is not the scheme's default; any other origin is refused. There is no development switch: a server configured at `http://localhost:…` admits that origin and no other. Neither the shells' webview origin nor any other localhost origin passes; the installed apps sign in through the system browser at the workspace's host (§15.3). |
| Attestation | `none`: the server checks no maker, keeps no metadata service and no allow-list. |
| Algorithms | ES256, EdDSA (Ed25519) and RS256, from the standard library. |
| Challenges | Thirty-two random bytes from the `RandomSource` port, held as an `auth_pending` row of their own purpose - `PASSKEY_REGISTER`, `PASSKEY_SIGN_IN`, `PASSKEY_FACTOR`, `PASSKEY_ENROLL`, `PASSKEY_STEP_UP` (migrations 0161, 0174, 0176), each under its own token prefix: five minutes, single use, bound to the workspace, to the account where one is known and, for a step-up or an addition, to the session. A challenge is spent only by its own door. |
| Discoverable | Registration asks for a resident key (`preferred`) and user verification (`preferred`); the user handle is an opaque random value per account, never the address. |
| The sign counter | A counter that went backwards is refused only where both values are non-zero; synchronised passkeys report zero, which passes and never lowers the stored value - a deliberate departure from WebAuthn Level 3 §7.2 step 22, written in one statement so two sign-ins with one credential cannot both pass. |

### 23.4 Ways in and the steps

* `PASSKEY` joins the workspace rule's `methods` (§4.1) as signing in **with a passkey alone**.
  Switched off, a UV ceremony opens nothing; security keys still serve as the second factor and the
  step-up, because the switch is about ways in, not about factors.
* `PASSKEY` never counts as the last way in: the methods keep `PASSWORD` or `OIDC`, since nobody
  registers a first passkey before signing in.
* The migration that adds it puts `PASSKEY` into every stored method list that holds `PASSWORD`, and
  into the product's default; a workspace that switched the password off chose its ways in and
  switches passkeys on itself. Under an installation lock the workspace follows the lock (§18).
* **Signing in with a passkey** is `POST /auth/sessions:passkey-options` - offered only where
  `PASSKEY` is on, a relying party exists and the request arrived at its very host, answering a
  five-minute challenge that names nobody (an `auth_pending` row of purpose `PASSKEY_SIGN_IN`, no
  account) and `userVerification: required` - then `POST /auth/sessions:passkey` with the ceremony's
  answer. The device's verification of the person is required at this door; the verified assertion is
  the whole proof: no `TOTP` or `ENROLL` step, also under `mfa_required_for`. A start password still
  owes its `PASSWORD_CHANGE` (§13), `TERMS` stays last, the session says `PASSKEY` and is bounded as
  every session is. The card asks the device when the address field gains focus (the field offers
  this workspace's passkeys) or *Sign in with a passkey* is pressed; `GET /auth/sign-in-rules` names
  `PASSKEY` only where a ceremony can finish (P-05).
* A passkey sign-in fails with the one refusal of §4.3 - an unknown, removed or another address's
  passkey, an account that cannot act, a device that did not verify the person, a signature or
  counter that does not hold - and counts on the network's subject only: nobody typed an identifier,
  and a subject per account would let anyone holding a credential's identifier lock its owner out. A
  suspended workspace keeps its sentence, as at the password door. A challenge that ran out is refused
  apart (`auth.passkey_challenge_stale`), uncounted, and the card asks again; a cancelled prompt is
  the client's and sends nothing.
* **A key counts as a second factor where it can be asked for**: the account holds one of the
  workspace's relying party *and* the request arrived at that party's very host. One helper decides it
  for every door that hands on to the factor's step - the password, the reset's kept factor
  (ADR-0078), an invitation's redemption and the three provider-link doors (§11). Where no key can sign
  - a reset or a redemption at the installation's host in multi mode - the account meets what it met
  before keys: the app's step, or `ENROLL` under the rule.
* **The factor's step** offers `PASSKEY` in `methods` beside `TOTP` (the app) and `RECOVERY`, with
  `passkey_options`: the account's credentials and a challenge of purpose `PASSKEY_FACTOR` for the
  account. `POST /auth/sessions:verify` takes the key's answer as exactly one proof - presence
  suffices, since the password came first. A refused key - another account's, another address's,
  unknown, a refused signature, a challenge not this step's, a counter that went back - is the code's
  refusal (`auth.mfa_code_invalid`), counted on the account's `mfa:` subject, and the step and its
  challenge stand for another try. The session says `PASSWORD_PASSKEY`; a link a mailbox proved stays
  the provider's; the change step and `TERMS` follow as after a code.
* **The step-up** takes `PASSKEY` after `TOTP` (§16.1): `POST /auth/step-up:passkey-options` issues a
  challenge of purpose `PASSKEY_STEP_UP` bound to the session and the account, refused for a token
  (`auth.step_up_session_required`) and where no key can sign at the request's host
  (`auth.passkey_unavailable`); `POST /auth/step-up` takes the answer, presence enough, and is audited
  with the method `PASSKEY`. A refused key is the step-up's refusal on its own subject.
* **The setup during sign-in** offers a key beside the app where the `ENROLL` step says
  `passkey_setup` - only at the relying party's host. `POST /auth/mfa/passkey:enroll-options` with the
  `ENROLL` credential answers creation options and a challenge of purpose `PASSKEY_ENROLL` carrying the
  user handle; `POST /auth/mfa/passkey:enroll` keeps the key with the verifier, limit, codes (only where
  none), audit and notice of adding one, spends the `ENROLL` credential and ends as confirming the app
  does: the session (`PASSWORD_PASSKEY`) or the step still owed. No step-up: an `ENROLL` credential
  exists only where no factor is held, and one that appeared meanwhile refuses the setup under the
  account's lock (`auth.mfa_already_armed`).

### 23.5 What travels

* A data backup keeps the credentials, so a restore leaves people their way in; a tenant export and
  a person's export strip them as they strip every credential
  ([tenant-export.md](./tenant-export.md) §9) — a passkey leaves by its name and dates, without
  identifier, key or handle, and an import skips it; an erased account loses them — with the account
  (`CASCADE`) where it is deleted, with its tokens where it is anonymised —, while an account a
  legal hold keeps keeps its passkeys and its password, so the person still signs in (UC-PRV-03
  check 13).
* The data catalogue names the table, its personal data (the name, the last use) and its legal basis
  in the task that creates it.

---

## 24. Provisioning from a directory (SCIM 2.0)

A company's directory - Entra ID, Okta, Keycloak, Google - provisions the workspace's people and
groups over SCIM 2.0 (RFC 7643, RFC 7644) at `/api/v1/scim/v2` ([UC-ID-28](../usecases/identity/UC-ID-28-provision-people-from-our-directory.md)).

* **The credential** is a service account's token (§13, UC-ID-17) with `members:read` and
  `members:write`. The directory acts as that account: every act is authorised as
  `MANAGE_MEMBERS` at the workspace, the same question an administrator's invitation asks, and
  nothing a directory does widens what that account may.
* **A person** is an account under the address `userName` names (or the primary address). A new
  one is INVITED, without a password and without a mail: the first sign-in through the
  workspace's provider activates it as an invitation is accepted (§10.4, the second proof
  included). The people limit counts it.
* **`active`** moves a person between ACTIVE or INVITED and DISABLED (`DirectoryStatus`). Switching
  off ends their sessions; their content, authorship and trail stay - a directory never erases. A
  restricted account (Art. 18) is not switched off (`directory.restricted_kept`), because switching
  it on again would lift the restriction; an account holding `OWNER` on the workspace is not
  switched off at all (`directory.owner_kept`), which also keeps the last owner. Provisioning a
  switched-off address again switches the same account on.
* **The address** is the person's way in and is not the directory's to change
  (`directory.address_immutable`, SCIM `mutability`).
* **`externalId`** is kept on `account.external_id` and `account_group.external_id` (migration
  0277), unique in the workspace; it travels in the archive with its row and is cleared by an
  anonymising erasure.
* **Groups** are created, changed and deleted through `CreateGroup`, `UpdateGroup` and
  `DeleteGroup` themselves: the ceiling of every role a group holds applies, and a group holding
  `OWNER` - whose member change needs a person's step-up - is refused to a directory.
* **Not served:** bulk, sorting, ETags, password changes; a filter is one `eq`. The service is not
  a catalogue use case: SCIM's resource semantics are its door's own, and the acts behind it are on
  every door already as invitations and groups. SAML is §26; LDAP synchronisation is §27.

---

## 25. Viewing the app as a person

*View as* (UC-ID-29) is a column pair of the administrator's own session, as the elevation is (§19):
`viewing_as` and `viewing_as_until`, half an hour that does not slide, ended with the session.

| Rule | Detail |
|---|---|
| Who views | `MANAGE_MEMBERS` at the workspace and the ceiling of a way into the account (§13): nobody holding a role above the viewer's. Only a person's own session - a token, an app's grant, an agent and a rule view as nobody (`access.view_as_needs_a_session`). |
| Who is viewed | An active person other than oneself, in no private hub, directly or through a group (`access.view_as_private_hub`): a private hub is opened only by the owner's emergency access (§22). |
| What the request is | Authentication turns the session's actor into the person: their identifier, day and week, the viewer's language, only the `:read` scopes, `Present` false (no emergency access counts), `ViewedBy` the viewer. A write is refused for the scope it lacks. |
| Online only | The sync service refuses the snapshot, the pull and the stream with `access.view_as_online_only`; the web app opens no replica while a view runs. |
| Lapse | A view run out, a person deleted, switched off, or now in a private hub lapses: the session is its holder's own again - failing towards the holder, never towards the person viewed. |
| Rights | On every request of a running view, after its transaction, authentication asks the start's question again (`ViewAsRights`): `MANAGE_MEMBERS` at the workspace, then the ceiling over what the person holds. A refusal - recorded by the authoriser - ends the view for good and the request is the viewer's own; a question that cannot be answered answers the viewer for that request and asks again on the next. |
| Trail | `account.viewed_as` (warning) at each start, `account.view_as_ended` when the viewer ends it. |

---

## 26. Signing in through a SAML provider

A SAML 2.0 provider (UC-ID-30, [ADR-0099](../adr/ADR-0099-saml-and-ldap-behind-one-adapter-each.md))
is a workspace's provider of kind `SAML`. Only how the identity is proven differs from §10: the
start, the admission (§10.4, as `GENERIC`: `allowed_email_domains`, never authoritative), the
arrival, the newcomers and the session are the same code.

| Rule | Detail |
|---|---|
| Configuration | `issuer` is the provider's entity ID, an absolute URI compared exactly (`http:` and `urn:` allowed, trailing slash kept); `client_id` this workspace's entity ID, suggested as the installation's metadata address; `saml_sso_url` https; `saml_certificate` one or two PEM certificates valid now. No secret (an empty one is sealed for the column), no discovery. A workspace's own only (`identity_provider.saml_workspace_only`, and a CHECK in migration 0305). |
| The request | `AuthnRequest` by HTTP-Redirect, unsigned, ID `_` + the flow's nonce, the assertion consumer service `<base>/api/v1/auth/saml:acs`, `ForceAuthn` where §10's `Fresh` asks; `RelayState` is the flow's state. |
| The return | The provider posts to the assertion consumer service. It keeps the answer (at most 256 KiB) **once** on the live sign-in flow of a SAML provider the state names, unverified, with the hash of a single-use handoff code, and answers `303` to `<base>/auth/callback?code=…&state=…`; from there the web app finishes as for OpenID Connect (`oidc:locate`, `oidc:callback`). An answer it cannot keep (no live flow, a second answer, too large) goes to `<base>/auth/callback?error=<detail code>&state=…` instead, where the sign-in card says that reason. The callback refuses a code that is not the handoff, and verifies the kept answer. |
| Verification | Only the element goxmldsig returns as verified is read. A signed response or a signed assertion, by a configured certificate, never SHA-1; exactly one assertion, none encrypted, no document type declaration; `InResponseTo` the request, `Destination` and the bearer confirmation's `Recipient` the service, issuer the entity ID, audience `client_id`, `NotBefore`/`NotOnOrAfter` with 60 s skew. Every failure is `auth.identity_token_invalid` but one: when no configured certificate is valid at the moment, the answer is refused before it is read as `auth.saml_certificate_expired`, which tells the person to ask an administrator (§26.1). |
| The identity | Subject is the `NameID`; the address the `email`/`mail` attribute (or a `NameID` in the email format), treated as verified because the configured provider signed it; the name `displayName`, else given name and surname; `AuthnInstant` as the authentication time. |
| Not served | Step-up and connection through a SAML provider (`identity_provider.saml_sign_in_only`), IdP-initiated sign-in, single logout, encrypted assertions, signed requests; the installation does not offer a SAML provider. |

### 26.1 The certificates' end

An ended certificate refuses every answer, so nobody signs in through the provider from that
moment. The workspace's administrators are told by e-mail (category `INTEGRATION`, subject
`notification.identity_provider_id`) 30, 7 and 1 days before the **last** configured certificate
ends - during a rollover the newer one keeps the provider working - once per warning and end
(`identity_provider.saml_expiry_told_for`/`_days`, migration 0361), so a new certificate is
warned of afresh. A switched-off provider is told nothing. The watch is the per-workspace job
`identity.saml_certificate_watch`: seeded by the save of a SAML provider (and once by migration
0361 for the workspaces that had one), it looks again at the next warning or after a day at the
latest, and ends when the workspace has no SAML provider. The message links `/administration/sign-in`.
The provider's answer carries that end as `saml_certificate_expires_at`; the sign-in settings and
the installation's provider list draw it as a warning from 30 days before and as ended after.
Each pass of the watch also keeps the end on the row (`identity_provider.saml_certificates_end`,
migration 0369) when it changed, and the scheduler's leader counts the enabled SAML providers across
workspaces through `saml_certificates_ending()` into `hubtask_saml_providers` and
`hubtask_saml_providers_ending{within="30d"|"7d"|"ended"}` - numbers, no provider and no
workspace. A provider is counted from its watch's next pass, within a day. No alert reads them:
a workspace's certificate is its administrators' to renew, and they are told; the numbers show the
operator how many workspaces' SAML sign-in has stopped or is about to.

---

## 27. Synchronising from an LDAP directory

A workspace's LDAP directory or Active Directory (UC-ID-31, [ADR-0099](../adr/ADR-0099-saml-and-ldap-behind-one-adapter-each.md))
is read on a schedule and kept as SCIM keeps it (§24): every change goes through the same
`Directory` service, as the configured service account, so the owner, the restriction, the people
limit and the groups' rules hold unchanged.

| Rule | Detail |
|---|---|
| Configuration | One per workspace (`ldap_directory`, migration 0306), set whole by `PUT /directory/ldap` with a step-up. `ldaps://`, or `ldap://` always upgraded by StartTLS before the bind - no plain bind exists; an empty password is refused. Bound to and the people's base searched once before it is stored. The password sealed to the workspace (`ldap.bind_password:<tenant>`), never answered; omitting it keeps it. Defaults: `(objectClass=person)`, `(objectClass=groupOfNames)`, `entryUUID`, `mail`, `displayName`, `cn`, `member`, every 60 minutes (15 to 1440). |
| Acting as | An active service account of the workspace with `MANAGE_MEMBERS`, asked at the save and before every run (`directory.ldap_run_as_invalid`, `directory.ldap_run_as_refused`); its scopes are `members:read` and `members:write`. |
| Whom it holds | A person or group whose `external_id` is `ldap:` and the identifier attribute's value (binary values, as `objectGUID`, in hex). A SCIM identifier has no prefix, so neither takes the other's. |
| The plan | Pure (`PlanLdapSync`): invite who is new under the folded address; take over an account already here under it that holds no other identifier; rename; switch on whom it switched off; switch off whom it holds and the directory no longer answers. An entry without an address, with an address another entry has, or with an identifier over 250 characters is skipped, never guessed. Groups: created by their identifier, members those the run keeps; a group gone from the directory keeps its roles and loses its members. |
| The guard | A run that answers nobody (`directory.ldap_answer_empty`), more than 50 000 entries (`directory.ldap_answer_too_large`), or would switch off more than `max(10, held / 5)` (`directory.ldap_switch_off_too_many`, `count`, `limit`) changes nothing. `confirm_switch_off` equal to the count, with a step-up, lets that run through; `dry_run` plans without a change. |
| Applying | One act at a time through `Directory`; an act refused (the people limit, a group holding `OWNER`) is counted as `failed` and the run goes on (`PARTIAL`); an owner or a restricted person is `kept`. |
| Schedule | One job per workspace (`directory.ldap_sync`, deduplicated by it), seeded by the save and rescheduling itself. A refused or failed run is recorded and the next waits twice the interval per failure in a row, at most a day; a run that works resets it. Removing the directory or switching it off ends the job; showing a directory more than a day overdue queues it again. Only a failure of the installation's own store is a job error. |
| Trail | `directory.ldap_configured`, `directory.ldap_removed`, `directory.ldap_synced` (its outcome and counts, never a name), and the acts' own entries (`account.provisioned`, `account.directory_switched`, …). |
| Not served | Writing to the directory, passwords from it, nested groups, `memberUid`, Active Directory's ranged `member` retrieval beyond what one read answers. |

