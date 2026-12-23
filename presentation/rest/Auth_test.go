// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	usecase "github.com/Jersyfi/hubtask/core/application/service/identity"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/presentation/calendar"
	"github.com/Jersyfi/hubtask/presentation/stream"
)

const (
	tenantID   = shared.ID("018f2a1b-0000-7000-8000-0000000000ab")
	credential = "hbt_pat_018f2a1b000070008000000000000ab0_" +
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

// authenticator is the use case as this middleware sees it.
type authenticator struct {
	actor appshared.ActorContext
	err   error

	command usecase.AuthenticateTokenCommand
	calls   int
}

func (a *authenticator) Execute(
	_ context.Context,
	cmd usecase.AuthenticateTokenCommand,
) (appshared.ActorContext, error) {
	a.calls++
	a.command = cmd
	return a.actor, a.err
}

func authenticatedActor() appshared.ActorContext {
	return appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: tenantID, TenantSlug: "acme",
		Scopes: []string{"items:read"}, Locale: "de", TimeZone: "Europe/Berlin",
	}
}

// serveAuthenticated runs a request through the middleware against a router that knows one public
// and one private route, and reports what the handler behind it saw.
func serveAuthenticated(
	t *testing.T,
	auth *authenticator,
	request *http.Request,
) (*httptest.ResponseRecorder, appshared.ActorContext, bool) {
	t.Helper()

	mux := NewMux()
	mux.HandleFunc(http.MethodGet+" "+APIBasePath+"/meta/capabilities", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc(http.MethodGet+" "+APIBasePath+"/containers", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc(http.MethodGet+" "+APIBasePath+"/realtime/probe", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc(http.MethodPost+" "+APIBasePath+"/mail/inbound", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc(http.MethodPost+" "+APIBasePath+"/code-intake/{tenantId}/{hookId}", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc(http.MethodPost+" "+APIBasePath+"/cmdb/alert-intake/{tenantId}/{connectorId}", func(http.ResponseWriter, *http.Request) {})
	// The CalDAV tree beside the routes, as main.go mounts it: the one place Basic is taken.
	routes := Mounted{Router: mux, Path: calendar.Prefix, Prefix: true,
		Mount: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})}
	// And the discovery address in front of it, the one public path outside the contract.
	routes = Mounted{Router: routes, Path: calendar.WellKnown,
		Mount: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})}

	var seen appshared.ActorContext
	reached := false

	response := httptest.NewRecorder()
	Authenticated{
		Routes:        routes,
		Authenticator: auth,
		Locale:        env.LocaleConfig{DefaultLocale: "en", DefaultTimeZone: "UTC"},
		Next: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			reached = true
			seen, _ = appshared.ActorFrom(r.Context())
		}),
	}.ServeHTTP(response, request)

	return response, seen, reached
}

func request(t *testing.T, path string) *http.Request {
	t.Helper()
	return httptest.NewRequestWithContext(t.Context(), http.MethodGet, APIBasePath+path, nil)
}

func TestAPublicRouteIsServedWithoutACredential(t *testing.T) {
	auth := &authenticator{}

	response, actor, reached := serveAuthenticated(t, auth, request(t, "/meta/capabilities"))

	if !reached {
		t.Fatalf("the handler was not reached, status %d", response.Code)
	}
	if auth.calls != 0 {
		t.Error("a request without a credential reached the authentication use case")
	}
	if actor.IsAuthenticated() {
		t.Error("an anonymous request produced an authenticated actor")
	}
}

// The installation's own probe opens a socket through its public address with no credential
// (infrastructure/health.RealtimeProbe): refused here, it reads as a proxy that drops WebSockets
// while live editing works for every signed-in person.
func TestTheRealtimeProbeIsServedWithoutACredential(t *testing.T) {
	auth := &authenticator{}
	response, actor, reached := serveAuthenticated(t, auth, request(t, "/realtime/probe"))
	if !reached || auth.calls != 0 || actor.IsAuthenticated() {
		t.Fatalf("the probe was refused or authenticated: status %d, reached %v", response.Code, reached)
	}
}

// Fail closed: everything the specification does not mark public needs a credential, and the
// refusal happens here rather than in a handler that has to remember.
func TestAPrivateRouteWithoutACredentialIs401(t *testing.T) {
	response, _, reached := serveAuthenticated(t, &authenticator{}, request(t, "/containers"))

	if reached {
		t.Error("the handler ran for an unauthenticated request")
	}
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", response.Code)
	}
	if got := response.Header().Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("WWW-Authenticate = %q - a 401 without it tells the client nothing", got)
	}

	var problem Problem
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatalf("the body is not a problem document: %v", err)
	}
	if problem.DetailCode != "access.credential_required" {
		t.Errorf("detail code %q", problem.DetailCode)
	}
}

func TestAValidCredentialBecomesTheActor(t *testing.T) {
	auth := &authenticator{actor: authenticatedActor()}
	r := request(t, "/containers")
	r.Header.Set("Authorization", "Bearer "+credential)

	response, actor, reached := serveAuthenticated(t, auth, r)

	if !reached {
		t.Fatalf("the handler was not reached, status %d", response.Code)
	}
	if !actor.IsAuthenticated() || actor.TenantID != tenantID {
		t.Errorf("actor = %+v", actor)
	}
	// A person waiting on the answer: what a running emergency access counts for (ADR-0073 §4).
	if !actor.Present {
		t.Error("a request through the API is not marked present")
	}
	if auth.command.Credential != credential {
		t.Errorf("the use case saw %q", auth.command.Credential)
	}
	if auth.command.FallbackLocale != "en" || auth.command.FallbackTimeZone != "UTC" {
		t.Errorf("installation defaults did not reach the use case: %+v", auth.command)
	}
}

// The scheme is compared case-insensitively (RFC 9110 §11.1), and anything else is refused rather
// than treated as anonymous.
func TestTheAuthorizationHeader(t *testing.T) {
	cases := []struct {
		name       string
		header     string
		wantStatus int
		wantDetail string
	}{
		{"lower case scheme", "bearer " + credential, http.StatusOK, ""},
		{"mixed case scheme", "BeArEr " + credential, http.StatusOK, ""},
		{"another scheme", "Basic dXNlcjpwYXNz", http.StatusUnauthorized, "access.scheme_unsupported"},
		{"no scheme", credential, http.StatusUnauthorized, "access.scheme_unsupported"},
		{"an empty credential", "Bearer ", http.StatusUnauthorized, "access.token_malformed"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := request(t, "/containers")
			r.Header.Set("Authorization", c.header)

			response, _, _ := serveAuthenticated(t, &authenticator{actor: authenticatedActor()}, r)

			if response.Code != c.wantStatus {
				t.Fatalf("status %d, want %d", response.Code, c.wantStatus)
			}
			if c.wantDetail == "" {
				return
			}
			var problem Problem
			if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
				t.Fatalf("the body is not a problem document: %v", err)
			}
			if problem.DetailCode != c.wantDetail {
				t.Errorf("detail code %q, want %q", problem.DetailCode, c.wantDetail)
			}
		})
	}
}

// A wrong token on a public route must not pass silently as anonymous: the holder of a revoked or
// mistyped credential has to be told.
func TestAPresentedCredentialIsVerifiedEvenOnAPublicRoute(t *testing.T) {
	auth := &authenticator{err: shared.ErrUnauthenticated.WithDetail("access.token_revoked")}
	r := request(t, "/meta/capabilities")
	r.Header.Set("Authorization", "Bearer "+credential)

	response, _, reached := serveAuthenticated(t, auth, r)

	if reached {
		t.Error("a revoked token was served as an anonymous request")
	}
	if response.Code != http.StatusUnauthorized {
		t.Errorf("status %d, want 401", response.Code)
	}
	if auth.calls != 1 {
		t.Errorf("the use case was called %d times", auth.calls)
	}
}

// A valid credential belonging to an account that may not act is 403, and a 403 must not carry
// WWW-Authenticate - authenticating again would send the client round a loop it cannot leave.
func TestADisabledAccountIs403WithoutAChallenge(t *testing.T) {
	auth := &authenticator{err: shared.ErrForbidden.WithDetail("access.account_not_active")}
	r := request(t, "/containers")
	r.Header.Set("Authorization", "Bearer "+credential)

	response, _, _ := serveAuthenticated(t, auth, r)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403", response.Code)
	}
	if got := response.Header().Get("WWW-Authenticate"); got != "" {
		t.Errorf("WWW-Authenticate = %q on a 403", got)
	}
}

// The header may confirm the tenant, never overrule it (multi-tenancy.md §3).
func TestATenantHeaderContradictingTheTokenIsRefused(t *testing.T) {
	auth := &authenticator{actor: authenticatedActor()}
	r := request(t, "/containers")
	r.Header.Set("Authorization", "Bearer "+credential)
	r.Header.Set(TenantHeader, "018f2a1b-0000-7000-8000-0000000000ff")

	response, _, reached := serveAuthenticated(t, auth, r)

	if reached {
		t.Error("the handler ran with a contradicted tenant")
	}
	if response.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403", response.Code)
	}
	var problem Problem
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatalf("the body is not a problem document: %v", err)
	}
	if problem.DetailCode != "access.tenant_mismatch" {
		t.Errorf("detail code %q", problem.DetailCode)
	}
}

func TestATenantHeaderAgreeingWithTheTokenPassesThrough(t *testing.T) {
	auth := &authenticator{actor: authenticatedActor()}
	r := request(t, "/containers")
	r.Header.Set("Authorization", "Bearer "+credential)
	r.Header.Set(TenantHeader, tenantID.String())

	response, _, reached := serveAuthenticated(t, auth, r)

	if !reached {
		t.Errorf("the handler was not reached, status %d", response.Code)
	}
}

// The chain in full: what the client asked for reaches the use case, where it stands after the
// account's own preference and before the workspace's default (i18n-l10n.md §2).
func TestTheRequestedLocaleReachesTheUseCase(t *testing.T) {
	auth := &authenticator{actor: authenticatedActor()}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, APIBasePath+"/containers", nil)
	r.Header.Set("Authorization", "Bearer "+credential)
	r.Header.Set("Accept-Language", "pt-BR")

	routes := NewMux()
	routes.HandleFunc(http.MethodGet+" "+APIBasePath+"/containers", func(http.ResponseWriter, *http.Request) {})

	Localised{
		Locale:     env.LocaleConfig{DefaultLocale: "en", DefaultTimeZone: "UTC"},
		Negotiator: firstTag{},
		Next: Authenticated{
			Routes:        routes,
			Authenticator: auth,
			Locale:        env.LocaleConfig{DefaultLocale: "en", DefaultTimeZone: "UTC"},
			Next:          http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		},
	}.ServeHTTP(httptest.NewRecorder(), r)

	if auth.command.RequestedLocale != "pt-BR" {
		t.Errorf("requested locale = %q", auth.command.RequestedLocale)
	}
}

// Without an Accept-Language header the use case must see no request preference at all -
// otherwise the installation default would silently outrank the account's own language.
func TestNoAcceptLanguageMeansNoRequestPreference(t *testing.T) {
	auth := &authenticator{actor: authenticatedActor()}

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, APIBasePath+"/containers", nil)
	r.Header.Set("Authorization", "Bearer "+credential)

	routes := NewMux()
	routes.HandleFunc(http.MethodGet+" "+APIBasePath+"/containers", func(http.ResponseWriter, *http.Request) {})

	Localised{
		Locale:     env.LocaleConfig{DefaultLocale: "en", DefaultTimeZone: "UTC"},
		Negotiator: firstTag{},
		Next: Authenticated{
			Routes:        routes,
			Authenticator: auth,
			Locale:        env.LocaleConfig{DefaultLocale: "en", DefaultTimeZone: "UTC"},
			Next:          http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		},
	}.ServeHTTP(httptest.NewRecorder(), r)

	if auth.command.RequestedLocale != "" {
		t.Errorf("requested locale = %q, want empty", auth.command.RequestedLocale)
	}
}

// The host is §3's other source: the middleware hands it to the use case as it arrived, and a host
// that names another workspace comes back as the use case's refusal (multi-tenancy.md §3).
func TestAHostContradictingTheCredentialIsRefused(t *testing.T) {
	auth := &authenticator{err: shared.ErrForbidden.WithDetail("access.tenant_mismatch")}
	r := request(t, "/containers")
	r.Host = "rivals.hubtask.example:8443"
	r.Header.Set("Authorization", "Bearer "+credential)

	response, _, reached := serveAuthenticated(t, auth, r)

	if auth.command.Host != "rivals.hubtask.example:8443" {
		t.Errorf("the use case was asked about host %q", auth.command.Host)
	}
	if reached {
		t.Error("the handler ran under a contradicted host")
	}
	if response.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403", response.Code)
	}
	var problem Problem
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatalf("the body is not a problem document: %v", err)
	}
	if problem.DetailCode != "access.tenant_mismatch" {
		t.Errorf("detail code %q", problem.DetailCode)
	}
}

func TestAHostAgreeingWithTheCredentialPassesThrough(t *testing.T) {
	auth := &authenticator{actor: authenticatedActor()}
	r := request(t, "/containers")
	r.Host = "acme.hubtask.example"
	r.Header.Set("Authorization", "Bearer "+credential)

	if response, _, reached := serveAuthenticated(t, auth, r); !reached {
		t.Errorf("the handler was not reached, status %d", response.Code)
	}
}

// The header speaks slug as well as identifier: internal tools name the workspace the way people
// do, and either spelling of the credential's own workspace is a confirmation.
func TestATenantHeaderMayCarryTheSlug(t *testing.T) {
	auth := &authenticator{actor: authenticatedActor()}
	r := request(t, "/containers")
	r.Header.Set("Authorization", "Bearer "+credential)
	r.Header.Set(TenantHeader, "acme")

	if response, _, reached := serveAuthenticated(t, auth, r); !reached {
		t.Errorf("the handler was not reached, status %d", response.Code)
	}
}

// The CalDAV tree takes HTTP Basic with the token as the password: a calendar client can
// send nothing else. Everywhere else Basic stays refused, and the challenge on the tree is the
// Basic one, because a client prompts on that and shows an error on a Bearer one.
func TestBasicIsTakenOnTheCalDavTreeAndNowhereElse(t *testing.T) {
	auth := &authenticator{actor: authenticatedActor()}
	tree := httptest.NewRequestWithContext(t.Context(), "PROPFIND", calendar.Prefix+"calendars/x/", nil)
	tree.SetBasicAuth("anna@example.org", credential)
	response, _, reached := serveAuthenticated(t, auth, tree)
	if !reached || response.Code != http.StatusOK {
		t.Fatalf("Basic on the tree should authenticate: %d %s", response.Code, response.Body)
	}
	if auth.command.Credential != credential {
		t.Errorf("the password is the credential; the use case saw %q", auth.command.Credential)
	}

	auth = &authenticator{actor: authenticatedActor()}
	api := request(t, "/containers")
	api.SetBasicAuth("anna@example.org", credential)
	response, _, reached = serveAuthenticated(t, auth, api)
	if reached || response.Code != http.StatusUnauthorized || auth.calls != 0 {
		t.Errorf("Basic on an API route stays refused before any lookup: %d, %d calls", response.Code, auth.calls)
	}

	bare := httptest.NewRequestWithContext(t.Context(), "PROPFIND", calendar.Prefix, nil)
	response, _, reached = serveAuthenticated(t, &authenticator{}, bare)
	if reached || response.Code != http.StatusUnauthorized {
		t.Fatalf("no credential on the tree is 401, got %d", response.Code)
	}
	if challenge := response.Header().Get("WWW-Authenticate"); !strings.HasPrefix(challenge, "Basic ") {
		t.Errorf("the tree challenges with Basic, got %q", challenge)
	}

	wrong := httptest.NewRequestWithContext(t.Context(), "PROPFIND", calendar.Prefix, nil)
	wrong.SetBasicAuth("anna@example.org", "hbt_pat_wrong")
	response, _, _ = serveAuthenticated(t, &authenticator{err: shared.ErrUnauthenticated.WithDetail("access.token_unknown")}, wrong)
	if response.Code != http.StatusUnauthorized || !strings.HasPrefix(response.Header().Get("WWW-Authenticate"), "Basic ") {
		t.Errorf("a refused token on the tree is a Basic challenge again: %d %q", response.Code, response.Header().Get("WWW-Authenticate"))
	}
}

// The discovery address is asked before a client has presented anything (RFC 6764 §5) and by
// some clients with the credential they were configured with, which is Basic: both reach the
// redirect, a wrong Basic credential is a Basic challenge, and no lookup happens for the
// anonymous ask.
func TestTheCalDavDiscoveryAddressNeedsNoCredentialAndTakesBasic(t *testing.T) {
	auth := &authenticator{}
	bare := httptest.NewRequestWithContext(t.Context(), http.MethodGet, calendar.WellKnown, nil)
	response, actor, reached := serveAuthenticated(t, auth, bare)
	if !reached || auth.calls != 0 || actor.IsAuthenticated() {
		t.Fatalf("an anonymous ask reaches the redirect without a lookup: %d, %d calls", response.Code, auth.calls)
	}

	auth = &authenticator{actor: authenticatedActor()}
	basic := httptest.NewRequestWithContext(t.Context(), "PROPFIND", calendar.WellKnown, nil)
	basic.SetBasicAuth("anna@example.org", credential)
	response, actor, reached = serveAuthenticated(t, auth, basic)
	if !reached || !actor.IsAuthenticated() || auth.command.Credential != credential {
		t.Fatalf("Basic on the discovery address authenticates like the tree: %d %s", response.Code, response.Body)
	}

	wrong := httptest.NewRequestWithContext(t.Context(), http.MethodGet, calendar.WellKnown, nil)
	wrong.SetBasicAuth("anna@example.org", "hbt_pat_wrong")
	response, _, reached = serveAuthenticated(t, &authenticator{err: shared.ErrUnauthenticated.WithDetail("access.token_unknown")}, wrong)
	if reached || response.Code != http.StatusUnauthorized || !strings.HasPrefix(response.Header().Get("WWW-Authenticate"), "Basic ") {
		t.Errorf("a refused Basic credential is a Basic challenge here too: %d %q", response.Code, response.Header().Get("WWW-Authenticate"))
	}
}

// The receiving domain's inbound key travels in the Authorization header and is no account's: the
// middleware leaves it to the route, which compares it itself (ADR-0092).
func TestTheInboundKeyIsLeftToItsRoute(t *testing.T) {
	auth := &authenticator{}
	inbound := httptest.NewRequestWithContext(t.Context(), http.MethodPost, APIBasePath+"/mail/inbound", nil)
	inbound.Header.Set("Authorization", "Bearer the-installation-inbound-key")

	response, actor, reached := serveAuthenticated(t, auth, inbound)

	if !reached || auth.calls != 0 || actor.IsAuthenticated() {
		t.Errorf("reached %t, authentication asked %d times, actor %+v, status %d",
			reached, auth.calls, actor, response.Code)
	}
}

// A forge's delivery and a CMDB intake's post come from no account: served without a bearer, and a
// CMDB intake's secret presented as one is left to the route rather than verified as a token.
func TestTheIntakesAreServedWithTheirOwnSecret(t *testing.T) {
	auth := &authenticator{}
	forge := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
		APIBasePath+"/code-intake/"+string(tenantID)+"/0d1e3c3c-4c8e-4b8e-9b1e-0e9f6c1a2b3c", nil)
	if response, _, reached := serveAuthenticated(t, auth, forge); !reached {
		t.Errorf("a forge's delivery was refused: %d", response.Code)
	}

	alert := httptest.NewRequestWithContext(t.Context(), http.MethodPost,
		APIBasePath+"/cmdb/alert-intake/"+string(tenantID)+"/0d1e3c3c-4c8e-4b8e-9b1e-0e9f6c1a2b3c", nil)
	alert.Header.Set("Authorization", "Bearer the-intake-secret")
	response, actor, reached := serveAuthenticated(t, auth, alert)
	if !reached || auth.calls != 0 || actor.IsAuthenticated() {
		t.Errorf("reached %t, authentication asked %d times, actor %+v, status %d",
			reached, auth.calls, actor, response.Code)
	}
}

func TestABearerOffersItselfAsASubprotocolOnlyOnAWebSocketUpgrade(t *testing.T) {
	upgrade := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/realtime/documents/page/x", nil)
	upgrade.Header.Set("Upgrade", "websocket")
	upgrade.Header.Set("Sec-WebSocket-Protocol", "hubtask.v1, hubtask.generation.9007199254740991, hubtask.bearer.hbt_pat_abc")
	if got, err := bearerCredential(upgrade); err != nil || got != "hbt_pat_abc" {
		t.Errorf("an upgrade's subprotocol bearer read %q, %v", got, err)
	}

	plain := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/items", nil)
	plain.Header.Set("Sec-WebSocket-Protocol", "hubtask.bearer.hbt_pat_abc")
	if got, _ := bearerCredential(plain); got != "" {
		t.Errorf("a request that is no upgrade presented %q through the subprotocol header", got)
	}
}

// A held connection asks its credential again with what the request presented: still the same
// actor while the session lives, refused once it was revoked or names somebody else.
func TestAHeldConnectionAsksItsCredentialAgain(t *testing.T) {
	auth := &authenticator{actor: authenticatedActor()}
	mux := NewMux()
	var still func(context.Context) error
	mux.HandleFunc(http.MethodGet+" "+APIBasePath+"/containers", func(_ http.ResponseWriter, r *http.Request) {
		actor, _ := appshared.ActorFrom(r.Context())
		still = stream.CredentialStill(r.Context(), actor)
	})
	r := request(t, "/containers")
	r.Header.Set("Authorization", "Bearer "+credential)
	Authenticated{Routes: mux, Authenticator: auth, Next: mux}.ServeHTTP(httptest.NewRecorder(), r)
	if still == nil {
		t.Fatal("the request carries no way to ask its credential again")
	}

	if err := still(t.Context()); err != nil {
		t.Errorf("a live credential was refused: %v", err)
	}
	if auth.command.Credential != credential || auth.calls != 2 {
		t.Errorf("asked %d times with %q", auth.calls, auth.command.Credential)
	}
	auth.err = shared.ErrUnauthenticated.WithDetail("access.token_revoked")
	if err := still(t.Context()); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Errorf("a revoked credential answered %v", err)
	}
	auth.err = nil
	auth.actor.AccountID = shared.MustParseID("0192f000-0000-7000-8000-0000000009f1")
	if err := still(t.Context()); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Errorf("a credential now naming somebody else answered %v", err)
	}
}
