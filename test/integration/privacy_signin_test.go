// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	privacyrepo "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// signInRows are the ways a person signs in or acts elsewhere, one statement each, with the count
// that says what is left of them.
var signInRows = map[string]string{
	"the second factor":             `SELECT count(*) FROM account_mfa WHERE account_id = $1`,
	"the recovery codes":            `SELECT count(*) FROM account_recovery_code WHERE account_id = $1`,
	"the earlier passwords":         `SELECT count(*) FROM account_password_history WHERE account_id = $1`,
	"the provider links":            `SELECT count(*) FROM account_identity WHERE account_id = $1`,
	"the open sessions":             `SELECT count(*) FROM session WHERE account_id = $1 AND revoked_at IS NULL`,
	"the app grants":                `SELECT count(*) FROM oauth_grant WHERE account_id = $1 AND revoked_at IS NULL`,
	"the passkeys":                  `SELECT count(*) FROM webauthn_credential WHERE account_id = $1`,
	"the file store connections":    `SELECT count(*) FROM file_store_connection WHERE account_id = $1`,
	"the file store authorisations": `SELECT count(*) FROM file_store_authorization WHERE account_id = $1`,
	"the calendar authorisations":   `SELECT count(*) FROM calendar_push_authorization WHERE account_id = $1`,
}

// connections are the rows that act for the person on another server, which go in every erasure.
var connections = []string{"the file store connections", "the file store authorisations", "the calendar authorisations"}

// seedSignIn gives the subject one row of every way in, beside the passkey seedSubject gives.
func seedSignIn(ctx context.Context, t *testing.T, subject person) {
	t.Helper()
	admin := adminPool(ctx, t)
	tenant, account := subject.tenant.String(), subject.account.String()
	provider, client := freshID(t).String(), freshID(t).String()
	statements := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO account_mfa (account_id, tenant_id, secret_enc, secret_key_id, created_at, updated_at)
		  VALUES ($1, $2, '\x01', 'k1', now(), now())`, []any{account, tenant}},
		{`INSERT INTO account_recovery_code (id, tenant_id, account_id, code_hash, created_at)
		  VALUES ($1, $2, $3, $4, now())`, []any{freshID(t).String(), tenant, account, []byte("rc-" + account)}},
		{`INSERT INTO account_password_history (id, tenant_id, account_id, password_hash, set_at)
		  VALUES ($1, $2, $3, 'old', now())`, []any{freshID(t).String(), tenant, account}},
		{`INSERT INTO identity_provider (id, tenant_id, issuer, client_id, client_secret_enc,
		    client_secret_key_id, created_at)
		  VALUES ($1, $2, 'https://idp.example.org', 'hubtask', '\x03', 'k1', now())`, []any{provider, tenant}},
		{`INSERT INTO account_identity (tenant_id, account_id, provider_id, subject, linked_at)
		  VALUES ($1, $2, $3, 'anna', now())`, []any{tenant, account, provider}},
		{`INSERT INTO session (id, tenant_id, account_id, created_at, expires_at)
		  VALUES ($1, $2, $3, now(), now() + interval '1 day')`, []any{freshID(t).String(), tenant, account}},
		{`INSERT INTO oauth_client (id, tenant_id, name, confidential, redirect_uris, created_at)
		  VALUES ($1, $2, 'An app', false, '{https://app.example.org/back}', now())`, []any{client, tenant}},
		{`INSERT INTO oauth_grant (id, tenant_id, account_id, client_id, scopes, created_at)
		  VALUES ($1, $2, $3, $4, '{read}', now())`, []any{freshID(t).String(), tenant, account, client}},
		{`INSERT INTO file_store_connection (id, tenant_id, account_id, kind, server, login, secret_enc,
		    secret_key_id, created_at, used_at)
		  VALUES ($1, $2, $3, 'NEXTCLOUD', 'https://files.example.org', 'anna', '\x04', 'k1', now(), now())`,
			[]any{freshID(t).String(), tenant, account}},
		{`INSERT INTO file_store_authorization (id, tenant_id, account_id, kind, state_hash, secret_enc,
		    secret_key_id, expires_at)
		  VALUES ($1, $2, $3, 'NEXTCLOUD', $4, '\x05', 'k1', now() + interval '10 minutes')`,
			[]any{freshID(t).String(), tenant, account, []byte("fs-" + account)}},
		{`INSERT INTO calendar_push_authorization (id, tenant_id, account_id, feed_id, provider, state_hash,
		    verifier_enc, verifier_key_id, expires_at)
		  VALUES ($1, $2, $3, $4, 'GOOGLE', $5, '\x06', 'k1', now() + interval '10 minutes')`,
			[]any{freshID(t).String(), tenant, account, subject.feed.String(), []byte("cal-" + account)}},
	}
	for _, statement := range statements {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the ways in: %v\n%s", err, statement.sql)
		}
	}
}

func endSignIn(
	ctx context.Context, t *testing.T, tenant, account shared.ID, accountEnds bool,
) privacyrepo.SignInEnded {
	t.Helper()
	var ended privacyrepo.SignInEnded
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		ended, err = privacyRepo().EndSignIn(ctx, account, accountEnds, created)
		return err
	}); err != nil {
		t.Fatalf("ending the sign-in: %v", err)
	}
	return ended
}

// UC-PRV-03 check 3 (#1545): an account that ends loses every way in and every connection to
// another server, and the same person's account in another workspace keeps all of its own.
func TestEndingSignInRemovesEveryWayInOfOneWorkspacesAccount(t *testing.T) {
	ctx := context.Background()
	email := "ines-" + freshID(t).String() + "@example.org"
	here := seedSubject(ctx, t, email)
	elsewhere := seedSubject(ctx, t, email)
	seedSignIn(ctx, t, here)
	seedSignIn(ctx, t, elsewhere)

	ended := endSignIn(ctx, t, here.tenant, here.account, true)

	for what, query := range signInRows {
		if rows := countIn(ctx, t, query, here.account.String()); rows != 0 {
			t.Errorf("%d of %s survived", rows, what)
		}
		if rows := countIn(ctx, t, query, elsewhere.account.String()); rows != 1 {
			t.Errorf("another workspace's account has %d of %s, want 1", rows, what)
		}
	}
	want := privacyrepo.SignInEnded{
		SecondFactors: 1, RecoveryCodes: 1, Passwords: 1, ProviderLinks: 1, Sessions: 1, AppGrants: 1,
		Passkeys: 1, Connections: 3,
	}
	if ended != want {
		t.Errorf("counted %+v, want %+v", ended, want)
	}

	// Asked from the other workspace, the account here is nobody's: nothing of it is touched.
	other := seedSubject(ctx, t, "jana-"+freshID(t).String()+"@example.org")
	seedSignIn(ctx, t, other)
	if ended := endSignIn(ctx, t, here.tenant, other.account, true); ended != (privacyrepo.SignInEnded{}) {
		t.Errorf("ending another workspace's account counted %+v", ended)
	}
	for what, query := range signInRows {
		if rows := countIn(ctx, t, query, other.account.String()); rows != 1 {
			t.Errorf("another workspace's account has %d of %s after a call from here, want 1", rows, what)
		}
	}
}

// Point 4, option (1): an account a hold keeps loses its connections to other servers and keeps
// the rest of its ways in, its passkeys included.
func TestAKeptAccountLosesItsFileStoresAndKeepsItsPasskeys(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "kira-"+freshID(t).String()+"@example.org")
	seedSignIn(ctx, t, subject)

	ended := endSignIn(ctx, t, subject.tenant, subject.account, false)

	gone := map[string]bool{}
	for _, what := range connections {
		gone[what] = true
	}
	for what, query := range signInRows {
		want := 1
		if gone[what] {
			want = 0
		}
		if rows := countIn(ctx, t, query, subject.account.String()); rows != want {
			t.Errorf("%d of %s left on a kept account, want %d", rows, what, want)
		}
	}
	if ended != (privacyrepo.SignInEnded{Connections: 3}) {
		t.Errorf("counted %+v, want the three connections only", ended)
	}
}
