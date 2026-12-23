// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package identity

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/identity"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/i18n"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

var (
	tenant  = shared.ID("018f2a1b-0000-7000-8000-0000000000ab")
	account = shared.ID("018f2a1b-0000-7000-8000-0000000000cd")
	tokenID = shared.ID("018f2a1b-0000-7000-8000-0000000000ef")
	now     = time.Date(2026, 8, 17, 12, 0, 0, 0, time.UTC)
)

// unitOfWork is a fake that records the scope it was opened with - which is the assertion that
// matters here: authentication must run in the tenant the token names and in no other.
type unitOfWork struct {
	scopes []persistence.Scope
	// ledger is rolled back when the work fails, as the real transaction rolls back everything it
	// wrote (infrastructure/postgres UnitOfWork). A fake that kept a write the refusal undid is how
	// the second factor's uncounted guesses passed every test here.
	ledger *attemptsStore
	// trail is rolled back the same way where a fixture opts in: an audit entry appended inside a
	// transaction that then fails was never stored, which is how the provider's refusals went
	// unrecorded while every test here read them.
	trail *auditSink
}

func (u *unitOfWork) Within(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	u.scopes = append(u.scopes, scope)
	var saved map[string]repository.AuthAttempt
	if u.ledger != nil {
		saved = maps.Clone(u.ledger.standing)
	}
	written := 0
	if u.trail != nil {
		written = len(u.trail.entries)
	}
	err := fn(ctx)
	if err != nil && u.ledger != nil {
		u.ledger.standing = saved
	}
	if err != nil && u.trail != nil {
		u.trail.entries = u.trail.entries[:written]
	}
	return err
}

func (u *unitOfWork) WithinReadOnly(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	return u.Within(ctx, scope, fn)
}

type tokens struct {
	credential repository.Credential
	findErr    error

	touched   shared.ID
	touchedAt time.Time
	touchErr  error

	minted    []identity.AccessToken
	presented identity.Token
	insertErr error
	listErr   error
}

func (f *tokens) FindByToken(context.Context, identity.Token) (repository.Credential, error) {
	return f.credential, f.findErr
}

func (f *tokens) TouchLastUsed(_ context.Context, id shared.ID, at time.Time) error {
	f.touched, f.touchedAt = id, at
	return f.touchErr
}

// The write side of the port, as an in-memory store: the three management use cases read back
// what they wrote, and a fake that only recorded calls could not tell "revoked" from "revoked
// twice".
func (f *tokens) Insert(_ context.Context, token identity.AccessToken, presented identity.Token) error {
	if f.insertErr != nil {
		return f.insertErr
	}
	f.minted = append(f.minted, token)
	f.presented = presented
	return nil
}

func (f *tokens) Find(_ context.Context, id shared.ID) (identity.AccessToken, error) {
	for _, token := range f.minted {
		if token.ID == id {
			return token, nil
		}
	}
	return identity.AccessToken{}, shared.ErrNotFound.WithDetail("access.token_unknown")
}

func (f *tokens) ListForAccount(_ context.Context, accountID shared.ID) ([]identity.AccessToken, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	var found []identity.AccessToken
	for _, token := range f.minted {
		if token.AccountID == accountID {
			found = append(found, token)
		}
	}
	return found, nil
}

func (f *tokens) Revoke(_ context.Context, id shared.ID, at time.Time) (bool, error) {
	for index, token := range f.minted {
		if token.ID != id || token.IsRevoked() {
			continue
		}
		f.minted[index] = token.Revoked(at)
		return true, nil
	}
	return false, nil
}

func mintCredential(t *testing.T) (string, repository.Credential) {
	t.Helper()
	secret := make([]byte, identity.TokenSecretBytes)
	for i := range secret {
		secret[i] = byte(i)
	}
	token, err := identity.NewToken(tenant, secret)
	if err != nil {
		t.Fatalf("minting failed: %v", err)
	}

	return token.Secret(), repository.Credential{
		TenantStatus: identity.TenantActive,
		Token: identity.AccessToken{
			ID:         tokenID,
			TenantID:   tenant,
			AccountID:  account,
			Scopes:     []string{"items:read", "items:write"},
			ExpiresAt:  now.Add(24 * time.Hour),
			LastUsedAt: now.Add(-time.Minute),
		},
		Account: identity.Account{
			ID: account, Kind: identity.AccountUser, Status: identity.AccountActive,
			DisplayName: "Anna Beispiel",
		},
		TenantLocale:   "de",
		TenantTimeZone: "Europe/Berlin",
	}
}

func handlerFor(store *tokens, uow *unitOfWork) AuthenticateToken {
	return AuthenticateToken{Tokens: store, UnitOfWork: uow, Clock: clock.Fixed(now)}
}

func TestAValidTokenBecomesAnActor(t *testing.T) {
	raw, credential := mintCredential(t)
	store := &tokens{credential: credential}
	uow := &unitOfWork{}

	actor, err := handlerFor(store, uow).Execute(t.Context(), AuthenticateTokenCommand{
		Credential: raw, FallbackLocale: "en", FallbackTimeZone: "UTC",
	})
	if err != nil {
		t.Fatalf("authentication failed: %v", err)
	}

	if !actor.IsAuthenticated() {
		t.Error("the actor is not authenticated")
	}
	if actor.TenantID != tenant || actor.AccountID != account || actor.TokenID != tokenID {
		t.Errorf("actor = %+v", actor)
	}
	if actor.Kind != appshared.ActorUser {
		t.Errorf("kind = %q", actor.Kind)
	}
	if !actor.HasScope("items:write") {
		t.Errorf("scopes = %v", actor.Scopes)
	}
}

// The tenant of the transaction comes from the token, never from anywhere else
// (multi-tenancy.md §2.2).
func TestTheLookupRunsInTheTokensTenant(t *testing.T) {
	raw, credential := mintCredential(t)
	uow := &unitOfWork{}

	if _, err := handlerFor(&tokens{credential: credential}, uow).
		Execute(t.Context(), AuthenticateTokenCommand{Credential: raw}); err != nil {
		t.Fatalf("authentication failed: %v", err)
	}

	if len(uow.scopes) != 1 {
		t.Fatalf("%d transactions opened", len(uow.scopes))
	}
	if uow.scopes[0].TenantID != tenant {
		t.Errorf("scope = %+v, want tenant %q", uow.scopes[0], tenant)
	}
	if !uow.scopes[0].ActorID.IsZero() {
		t.Error("the lookup claimed an actor it had not yet identified")
	}
}

// The chain of i18n-l10n.md §2 for a person: the account's own preference first, then what the
// request asked for, then the workspace's default, then the installation's. A preference set on
// the account is not overridden by whichever browser somebody is sitting at - which is the rule
// the client renders by too.
func TestTheLocaleChainPrefersTheAccount(t *testing.T) {
	raw, credential := mintCredential(t)
	credential.Account.Locale = "fr"
	credential.Account.TimeZone = "Europe/Paris"

	cases := []struct {
		name             string
		requested        string
		accountLocale    string
		wantLocale       string
		wantTimeZoneFrom string
	}{
		{"the account wins", "pt-BR", "fr", "fr", "Europe/Paris"},
		{"then the request", "pt-BR", "", "pt-BR", "Europe/Paris"},
		{"then the tenant", "", "", "de", "Europe/Paris"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			credential.Account.Locale = c.accountLocale
			store := &tokens{credential: credential}

			actor, err := handlerFor(store, &unitOfWork{}).Execute(t.Context(), AuthenticateTokenCommand{
				Credential: raw, RequestedLocale: c.requested,
				FallbackLocale: "en", FallbackTimeZone: "UTC",
			})
			if err != nil {
				t.Fatalf("authentication failed: %v", err)
			}
			if actor.Locale != c.wantLocale {
				t.Errorf("locale = %q, want %q", actor.Locale, c.wantLocale)
			}
			if actor.TimeZone != c.wantTimeZoneFrom {
				t.Errorf("time zone = %q, want %q", actor.TimeZone, c.wantTimeZoneFrom)
			}
		})
	}
}

func TestTheInstallationDefaultIsTheLastResort(t *testing.T) {
	raw, credential := mintCredential(t)
	credential.TenantLocale, credential.TenantTimeZone = "", ""
	store := &tokens{credential: credential}

	actor, err := handlerFor(store, &unitOfWork{}).Execute(t.Context(), AuthenticateTokenCommand{
		Credential: raw, FallbackLocale: "en", FallbackTimeZone: "UTC",
	})
	if err != nil {
		t.Fatalf("authentication failed: %v", err)
	}
	if actor.Locale != "en" || actor.TimeZone != "UTC" {
		t.Errorf("locale %q, time zone %q", actor.Locale, actor.TimeZone)
	}
}

// The account's own language travels beside the resolved one, alone: a name stored from a default
// text follows the account, else the workspace - never the request's language (i18n-l10n.md §2).
func TestTheAccountsOwnLanguageTravelsWithoutTheRequests(t *testing.T) {
	cases := []struct {
		name, accountLocale, wantLocale, wantAccount string
	}{
		{"the account says German", "de", "de", "de"},
		{"the account says nothing", "", "en", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw, credential := mintCredential(t)
			credential.Account.Locale = c.accountLocale
			actor, err := handlerFor(&tokens{credential: credential}, &unitOfWork{}).Execute(t.Context(),
				AuthenticateTokenCommand{Credential: raw, RequestedLocale: "en", FallbackLocale: "en"})
			if err != nil {
				t.Fatalf("authentication failed: %v", err)
			}
			if actor.Locale != c.wantLocale || actor.AccountLocale != c.wantAccount {
				t.Errorf("locale %q and account locale %q, want %q and %q",
					actor.Locale, actor.AccountLocale, c.wantLocale, c.wantAccount)
			}
		})
	}
}

// UC-ID-17 check 5, its first half: a revoked token's next request fails (`access.token_revoked`).
func TestARefusedCredential(t *testing.T) {
	raw, valid := mintCredential(t)

	cases := []struct {
		name       string
		credential string
		store      *tokens
		wantIs     error
		wantDetail string
	}{
		{
			name:       "misshapen",
			credential: "not-a-token",
			store:      &tokens{credential: valid},
			wantIs:     shared.ErrUnauthenticated,
			wantDetail: "access.token_malformed",
		},
		{
			name:       "unknown",
			credential: raw,
			store:      &tokens{findErr: shared.ErrNotFound},
			wantIs:     shared.ErrUnauthenticated,
			wantDetail: "access.token_unknown",
		},
		{
			name:       "expired",
			credential: raw,
			store:      withToken(valid, func(a *identity.AccessToken) { a.ExpiresAt = now.Add(-time.Hour) }),
			wantIs:     shared.ErrUnauthenticated,
			wantDetail: "access.token_expired",
		},
		{
			name:       "revoked",
			credential: raw,
			store:      withToken(valid, func(a *identity.AccessToken) { a.RevokedAt = now.Add(-time.Hour) }),
			wantIs:     shared.ErrUnauthenticated,
			wantDetail: "access.token_revoked",
		},
		{
			name:       "belonging to a disabled account",
			credential: raw,
			store:      withAccount(valid, func(a *identity.Account) { a.Status = identity.AccountDisabled }),
			wantIs:     shared.ErrForbidden,
			wantDetail: "access.account_not_active",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actor, err := handlerFor(c.store, &unitOfWork{}).
				Execute(t.Context(), AuthenticateTokenCommand{Credential: c.credential})

			if !errors.Is(err, c.wantIs) {
				t.Fatalf("error = %v, want %v", err, c.wantIs)
			}
			var domainErr *shared.Error
			if errors.As(err, &domainErr) && domainErr.DetailCode != c.wantDetail {
				t.Errorf("detail = %q, want %q", domainErr.DetailCode, c.wantDetail)
			}
			if actor.IsAuthenticated() {
				t.Error("a refused credential produced an authenticated actor")
			}
		})
	}
}

// UC-ID-17 check 5, its second half: the last use is written back, which the list answers as
// `last_used_at` (TestTheProjectionCarriesNoCredential).
func TestTheLastUseIsWrittenBackAtMostOncePerInterval(t *testing.T) {
	raw, credential := mintCredential(t)

	t.Run("recently used, no write", func(t *testing.T) {
		store := &tokens{credential: credential}
		if _, err := handlerFor(store, &unitOfWork{}).
			Execute(t.Context(), AuthenticateTokenCommand{Credential: raw}); err != nil {
			t.Fatalf("authentication failed: %v", err)
		}
		if !store.touched.IsZero() {
			t.Error("a read path turned into a write path")
		}
	})

	t.Run("stale, written back", func(t *testing.T) {
		stale := credential
		stale.Token.LastUsedAt = now.Add(-time.Hour)
		store := &tokens{credential: stale}

		if _, err := handlerFor(store, &unitOfWork{}).
			Execute(t.Context(), AuthenticateTokenCommand{Credential: raw}); err != nil {
			t.Fatalf("authentication failed: %v", err)
		}
		if store.touched != tokenID || !store.touchedAt.Equal(now) {
			t.Errorf("touched %q at %v", store.touched, store.touchedAt)
		}
	})
}

// Bookkeeping must not cost the request. A failed last-use write is a warning, not a 500
// (ADR-0016).
func TestAFailedLastUseWriteDoesNotFailTheRequest(t *testing.T) {
	raw, credential := mintCredential(t)
	credential.Token.LastUsedAt = now.Add(-time.Hour)
	store := &tokens{credential: credential, touchErr: errors.New("write failed")}

	actor, err := handlerFor(store, &unitOfWork{}).
		Execute(t.Context(), AuthenticateTokenCommand{Credential: raw})
	if err != nil {
		t.Fatalf("authentication failed: %v", err)
	}
	if !actor.IsAuthenticated() {
		t.Error("the actor is not authenticated")
	}
}

// A lookup that fails for a technical reason must not read as "no such token": one is a database
// that is unreachable, the other is a credential that is wrong.
func TestATechnicalFailureIsNotAnAuthenticationFailure(t *testing.T) {
	raw, _ := mintCredential(t)
	store := &tokens{findErr: shared.ErrUnavailable}

	_, err := handlerFor(store, &unitOfWork{}).
		Execute(t.Context(), AuthenticateTokenCommand{Credential: raw})

	if !errors.Is(err, shared.ErrUnavailable) {
		t.Errorf("error = %v, want the technical failure to survive", err)
	}
}

func withToken(base repository.Credential, apply func(*identity.AccessToken)) *tokens {
	apply(&base.Token)
	return &tokens{credential: base}
}

func withAccount(base repository.Credential, apply func(*identity.Account)) *tokens {
	apply(&base.Account)
	return &tokens{credential: base}
}

// The label the audit trail records travels with the actor, because the trail denormalises it: an
// entry pointing only at a foreign key becomes unreadable once the account is deleted (test AT-7).
func TestTheActorCarriesTheAccountLabel(t *testing.T) {
	raw, credential := mintCredential(t)

	actor, err := handlerFor(&tokens{credential: credential}, &unitOfWork{}).Execute(t.Context(),
		AuthenticateTokenCommand{Credential: raw, FallbackLocale: "en", FallbackTimeZone: "UTC"})
	if err != nil {
		t.Fatalf("authentication failed: %v", err)
	}
	if actor.AccountName != "Anna Beispiel" {
		t.Errorf("the actor carries %q as its label", actor.AccountName)
	}
}

// A suspended workspace refuses at authentication, once, for every route (multi-tenancy.md §5): the
// credential is real, so the answer is forbidden with the lifecycle's own code rather than
// unauthenticated.
// UC-INS-08 check 2: a suspended workspace refuses work with the sentence that it is suspended.
func TestASuspendedTenantRefusesAuthentication(t *testing.T) {
	raw, credential := mintCredential(t)
	credential.TenantStatus = identity.TenantSuspended
	store := &tokens{credential: credential}

	_, err := handlerFor(store, &unitOfWork{}).Execute(t.Context(), AuthenticateTokenCommand{
		Credential: raw, FallbackLocale: "en", FallbackTimeZone: "UTC",
	})

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) {
		t.Fatalf("not a domain error: %v", err)
	}
	if !errors.Is(err, shared.ErrForbidden) || domainErr.DetailCode != "access.tenant_suspended" {
		t.Errorf("answer %v, want forbidden access.tenant_suspended", err)
	}
}

// A workspace pending deletion refuses at authentication as well, before any use case runs. A
// restore in place names the caller's own workspace, so it can start only in an active one; the
// restore keeps the live state, and a purge never meets restored data (backup-restore.md §8.4).
func TestAWorkspacePendingDeletionRefusesAuthentication(t *testing.T) {
	raw, credential := mintCredential(t)
	credential.TenantStatus = identity.TenantPendingDeletion
	store := &tokens{credential: credential}

	_, err := handlerFor(store, &unitOfWork{}).Execute(t.Context(), AuthenticateTokenCommand{
		Credential: raw, FallbackLocale: "en", FallbackTimeZone: "UTC",
	})

	var domainErr *shared.Error
	if !errors.As(err, &domainErr) {
		t.Fatalf("not a domain error: %v", err)
	}
	if !errors.Is(err, shared.ErrForbidden) || domainErr.DetailCode != "access.tenant_pending_deletion" {
		t.Errorf("answer %v, want forbidden access.tenant_pending_deletion", err)
	}
}

// The slug rides with the actor so the middleware can compare multi-tenancy.md §3's weaker sources
// without a second lookup.
func TestTheActorCarriesTheWorkspaceSlug(t *testing.T) {
	raw, credential := mintCredential(t)
	credential.TenantSlug = "acme"
	store := &tokens{credential: credential}

	actor, err := handlerFor(store, &unitOfWork{}).Execute(t.Context(), AuthenticateTokenCommand{
		Credential: raw, FallbackLocale: "en", FallbackTimeZone: "UTC",
	})
	if err != nil {
		t.Fatalf("authentication failed: %v", err)
	}
	if actor.TenantSlug != "acme" {
		t.Errorf("slug %q, want acme", actor.TenantSlug)
	}
}

// weekByLocale stands in for the renderer's table.
type weekByLocale map[string]string

func (w weekByLocale) WeekStartOf(locale string) string { return w[locale] }

// i18n-l10n.md §4's rule for the week: the account's own preference, then the workspace's day or
// the installation's (resolved into one link by the credential's read), then the locale's day,
// then Monday - the last being what a build without the port answers.
func TestTheWeekStartsWhereTheAccountTheWorkspaceOrItsLocaleSays(t *testing.T) {
	raw, credential := mintCredential(t)

	for _, tc := range []struct {
		name       string
		preference string
		above      identity.WeekStart
		locale     string
		table      i18n.WeekStarts
		want       string
	}{
		{"the account's own preference", "SATURDAY", identity.WeekStartMonday, "en", weekByLocale{"en": "SUNDAY"}, "SATURDAY"},
		{"then the workspace's or the installation's day", "", identity.WeekStartSaturday, "en", weekByLocale{"en": "SUNDAY"}, "SATURDAY"},
		{"then the locale's day", "", "", "en", weekByLocale{"en": "SUNDAY"}, "SUNDAY"},
		{"a day above that is none of the three", "", "WEDNESDAY", "en", weekByLocale{"en": "SUNDAY"}, "SUNDAY"},
		{"a locale the table does not know", "", "", "cy", weekByLocale{"en": "SUNDAY"}, "MONDAY"},
		{"no port wired", "", "", "en", nil, "MONDAY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			credential.Account.WeekStart = tc.preference
			credential.WeekStartAbove = tc.above
			credential.Account.Locale = tc.locale
			handler := handlerFor(&tokens{credential: credential}, &unitOfWork{})
			handler.WeekStarts = tc.table

			actor, err := handler.Execute(t.Context(), AuthenticateTokenCommand{
				Credential: raw, FallbackLocale: "en", FallbackTimeZone: "UTC",
			})
			if err != nil {
				t.Fatalf("authentication failed: %v", err)
			}
			if actor.WeekStart != tc.want {
				t.Errorf("week starts %q, want %q", actor.WeekStart, tc.want)
			}
		})
	}
}

// hostsNaming answers the workspace each host's serving row names.
type hostsNaming map[string]shared.ID

func (h hostsNaming) Resolve(context.Context, string) (shared.ID, error) {
	return "", shared.ErrNotFound
}

func (h hostsNaming) ResolveHost(_ context.Context, host string) (shared.ID, error) {
	if id, ok := h[host]; ok {
		return id, nil
	}
	return "", shared.ErrNotFound.WithDetail("auth.tenant_unresolved")
}

// multi-tenancy.md §3, T-28: the credential binds the workspace; its serving row or the
// installation's own host confirms it. Another workspace's host is refused, and so is a host no
// row serves - a dangling domain or a forged Host header.
func TestAHostMayConfirmTheCredentialsWorkspaceButNeverOverruleIt(t *testing.T) {
	other := shared.ID("01936f2a-7c1e-7000-8000-0000000000ff")
	cases := []struct {
		name, host string
		refused    bool
	}{
		{"its own main address, port and case aside", "Tasks.Acme.Example:443", false},
		{"the installation's own host", "hub.example", false},
		{"an address no workspace has", "gone.hub.example", true},
		{"another workspace's address", "other.hub.example", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw, credential := mintCredential(t)
			handler := handlerFor(&tokens{credential: credential}, &unitOfWork{})
			handler.Hosts = hostsNaming{"tasks.acme.example": tenant, "other.hub.example": other}
			handler.InstallationHost = "hub.example"

			_, err := handler.Execute(t.Context(), AuthenticateTokenCommand{
				Credential: raw, FallbackLocale: "en", FallbackTimeZone: "UTC", Host: c.host,
			})
			if c.refused {
				if !errors.Is(err, shared.ErrForbidden) || !strings.Contains(err.Error(), "access.tenant_mismatch") {
					t.Errorf("answered %v, want tenant_mismatch", err)
				}
				return
			}
			if err != nil {
				t.Errorf("refused: %v", err)
			}
		})
	}
}

// Without an installation address an unserved host refuses nothing, as before any host was read;
// another workspace's served host is still refused.
func TestWithoutAnAddressOnlyAnotherWorkspacesHostIsRefused(t *testing.T) {
	other := shared.ID("01936f2a-7c1e-7000-8000-0000000000ff")
	for host, refused := range map[string]bool{"127.0.0.1:8080": false, "other.hub.example": true} {
		raw, credential := mintCredential(t)
		handler := handlerFor(&tokens{credential: credential}, &unitOfWork{})
		handler.Hosts = hostsNaming{"other.hub.example": other}
		_, err := handler.Execute(t.Context(), AuthenticateTokenCommand{
			Credential: raw, FallbackLocale: "en", FallbackTimeZone: "UTC", Host: host,
		})
		if (err != nil) != refused {
			t.Errorf("at %s: %v, want refused %t", host, err, refused)
		}
	}
}
