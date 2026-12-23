// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// The middleware is tested against a shedder of its own rather than against the one in
// infrastructure: an inbound adapter does not import the outbound side (project-structure.md §2),
// and what is under test here is the refusal's shape, not the counting. The counting has its own
// tests beside the shedder.
type fakeShedder struct {
	mu         sync.Mutex
	inflight   int
	limit      int
	retryAfter int
	admitted   int
	released   int
}

func (f *fakeShedder) admit(deferrable bool) (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if deferrable && f.inflight >= f.limit {
		return func() {}, shared.ErrUnavailable.
			WithDetail("capacity.shed").
			WithParams(map[string]string{
				"class":               "deferrable",
				"retry_after_seconds": strconv.Itoa(f.retryAfter),
			})
	}
	f.inflight++
	f.admitted++
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.inflight--
		f.released++
	}, nil
}

type shedSignal struct {
	scopes []string
}

func (s *shedSignal) RateLimited(_ context.Context, scope string) { s.scopes = append(s.scopes, scope) }

// routes builds a router carrying one interactive and one deferrable template, so that the
// classification is exercised through the same lookup the server uses.
func shedRoutes(served *int) *Mux {
	mux := NewMux()
	handler := func(w http.ResponseWriter, _ *http.Request) {
		*served++
		w.WriteHeader(http.StatusOK)
	}
	mux.HandleFunc(http.MethodPost+" "+APIBasePath+"/items:query", handler)
	mux.HandleFunc(http.MethodPost+" "+APIBasePath+"/items", handler)
	return mux
}

func shedRequest(t *testing.T, path string) *http.Request {
	t.Helper()
	return httptest.NewRequestWithContext(context.Background(), http.MethodPost, path, nil)
}

// The whole point of the classification: the query is refused at the threshold and the create is
// not. A person ticking off a task under load must still be answered.
func TestOnlyDeferrableWorkIsShed(t *testing.T) {
	served := 0
	shedder := &fakeShedder{limit: 0, retryAfter: 7}
	middleware := Shedding{Next: shedRoutes(&served), Routes: shedRoutes(&served), Admit: shedder.admit}

	deferrable := httptest.NewRecorder()
	middleware.ServeHTTP(deferrable, shedRequest(t, APIBasePath+"/items:query"))
	if deferrable.Code != http.StatusServiceUnavailable {
		t.Errorf("the query answered %d, want 503", deferrable.Code)
	}
	if served != 0 {
		t.Error("the shed request reached the handler; the refusal has to cost nothing")
	}

	interactive := httptest.NewRecorder()
	middleware.ServeHTTP(interactive, shedRequest(t, APIBasePath+"/items"))
	if interactive.Code != http.StatusOK {
		t.Errorf("creating an item answered %d while the process was busy, want 200", interactive.Code)
	}
}

// A refusal a client cannot act on is an outage with a status code. Retry-After and the problem
// document are what make it a back-pressure signal instead (api-guidelines.md §6).
func TestAShedRequestCarriesRetryAfterAndAProblemDocument(t *testing.T) {
	served := 0
	shedder := &fakeShedder{limit: 0, retryAfter: 7}
	middleware := Shedding{Next: shedRoutes(&served), Routes: shedRoutes(&served), Admit: shedder.admit}

	response := httptest.NewRecorder()
	middleware.ServeHTTP(response, shedRequest(t, APIBasePath+"/items:query"))

	if got := response.Header().Get("Retry-After"); got != "7" {
		t.Errorf("Retry-After = %q, want 7", got)
	}
	var problem map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("the refusal is not a problem document: %v", err)
	}
	// The code and not the detail code: every 5xx is stripped of its detail and its parameters on
	// the way out, because a five hundred may have been raised by a driver (Problem.go). The
	// actionable half of a shed answer therefore travels in the header, which is why the header
	// is the assertion above and not a nicety.
	if problem["code"] != "dependency_unavailable" {
		t.Errorf("code = %v, want dependency_unavailable", problem["code"])
	}
	if problem["status"] != float64(http.StatusServiceUnavailable) {
		t.Errorf("status = %v, want 503", problem["status"])
	}
}

// The counter is what an operator sees before the latency does, so a refusal that is not counted
// is a refusal nobody knows about (observability-reliability.md §6).
func TestAShedRequestIsCountedByItsClass(t *testing.T) {
	served := 0
	signals := &shedSignal{}
	shedder := &fakeShedder{limit: 0, retryAfter: 5}
	middleware := Shedding{
		Next: shedRoutes(&served), Routes: shedRoutes(&served),
		Admit: shedder.admit, Signals: signals,
	}

	middleware.ServeHTTP(httptest.NewRecorder(), shedRequest(t, APIBasePath+"/items:query"))
	middleware.ServeHTTP(httptest.NewRecorder(), shedRequest(t, APIBasePath+"/items"))

	if len(signals.scopes) != 1 || signals.scopes[0] != "load_shed:deferrable" {
		t.Errorf("counted %v, want one load_shed:deferrable", signals.scopes)
	}
}

// The admission has to come back down when the response is written. A middleware that leaked one
// slot per request would shed everything after a few minutes of ordinary traffic, and the first
// symptom would be exports failing on an idle installation.
func TestTheAdmissionIsReleasedAfterTheResponse(t *testing.T) {
	served := 0
	shedder := &fakeShedder{limit: 1, retryAfter: 5}
	middleware := Shedding{Next: shedRoutes(&served), Routes: shedRoutes(&served), Admit: shedder.admit}

	for range 3 {
		response := httptest.NewRecorder()
		middleware.ServeHTTP(response, shedRequest(t, APIBasePath+"/items:query"))
		if response.Code != http.StatusOK {
			t.Fatalf("a query on an idle process answered %d", response.Code)
		}
	}
	if shedder.released != shedder.admitted {
		t.Errorf("%d admitted, %d released", shedder.admitted, shedder.released)
	}
}

// Zero as a threshold means "off", not "refuse everything" - the configuration says so, and this
// is the half of it that lives in the middleware.
func TestSheddingSwitchedOffServesEverything(t *testing.T) {
	served := 0
	middleware := Shedding{Next: shedRoutes(&served), Routes: shedRoutes(&served), Admit: nil}

	response := httptest.NewRecorder()
	middleware.ServeHTTP(response, shedRequest(t, APIBasePath+"/items:query"))
	if response.Code != http.StatusOK {
		t.Errorf("the query answered %d with shedding off, want 200", response.Code)
	}
}

// An unmatched path has no template, so it classifies as interactive and is served - which is
// what lets the router answer its own 404 rather than a 503 that says the wrong thing.
func TestAnUnknownRouteIsNotShed(t *testing.T) {
	served := 0
	shedder := &fakeShedder{limit: 0, retryAfter: 5}
	middleware := Shedding{Next: shedRoutes(&served), Routes: shedRoutes(&served), Admit: shedder.admit}

	response := httptest.NewRecorder()
	middleware.ServeHTTP(response, shedRequest(t, APIBasePath+"/nothing-here"))
	if response.Code == http.StatusServiceUnavailable {
		t.Error("an unknown route was shed; it has no class and cannot be deferred")
	}
}

// A stream is parked, not working. Counting it would make the gauge measure open tabs rather than
// load: three hundred idle streams would hold an installation permanently above any sensible
// threshold and refuse every export in it while the process sat idle.
func TestALongLivedRouteIsNeitherCountedNorShed(t *testing.T) {
	served := 0
	streaming := NewMux()
	streaming.HandleFunc(http.MethodGet+" "+APIBasePath+"/stream",
		func(w http.ResponseWriter, _ *http.Request) { served++; w.WriteHeader(http.StatusOK) })

	shedder := &fakeShedder{limit: 1, retryAfter: 5}
	middleware := Shedding{Next: streaming, Routes: streaming, Admit: shedder.admit}

	for range 5 {
		response := httptest.NewRecorder()
		middleware.ServeHTTP(response, httptest.NewRequestWithContext(
			context.Background(), http.MethodGet, APIBasePath+"/stream", nil))
		if response.Code != http.StatusOK {
			t.Fatalf("a stream answered %d", response.Code)
		}
	}
	if served != 5 {
		t.Errorf("%d streams reached the handler, want 5", served)
	}
	if shedder.admitted != 0 {
		t.Errorf("%d streams were counted against the threshold", shedder.admitted)
	}
}

func tenantRequest(t *testing.T, path, tenant string) *http.Request {
	t.Helper()
	ctx := appshared.ContextWithActor(t.Context(), appshared.ActorContext{
		Kind:     appshared.ActorUser,
		TenantID: shared.MustParseID(tenant),
	})
	return httptest.NewRequestWithContext(ctx, http.MethodPost, path, nil)
}

// The workspace over its share is refused under its own scope; another workspace's query and the
// noisy one's interactive call pass.
func TestAWorkspaceOverItsShareIsShedAlone(t *testing.T) {
	const noisy = "0192f000-0000-7000-8000-00000000000a"
	const quiet = "0192f000-0000-7000-8000-00000000000b"
	served := 0
	signals := &shedSignal{}
	admit := func(tenant string) (func(), error) {
		if tenant == noisy {
			return func() {}, shared.ErrUnavailable.WithDetail("capacity.shed").
				WithParams(map[string]string{"retry_after_seconds": "5"})
		}
		return func() {}, nil
	}
	middleware := TenantShedding{Next: shedRoutes(&served), Routes: shedRoutes(&served), Admit: admit, Signals: signals}

	refused := httptest.NewRecorder()
	middleware.ServeHTTP(refused, tenantRequest(t, APIBasePath+"/items:query", noisy))
	if refused.Code != http.StatusServiceUnavailable || refused.Header().Get("Retry-After") != "5" {
		t.Fatalf("the noisy workspace's query answered %d, Retry-After %q", refused.Code, refused.Header().Get("Retry-After"))
	}
	if len(signals.scopes) != 1 || signals.scopes[0] != "load_shed_tenant" {
		t.Fatalf("scopes = %v, want [load_shed_tenant]", signals.scopes)
	}
	for _, request := range []*http.Request{
		tenantRequest(t, APIBasePath+"/items:query", quiet),
		tenantRequest(t, APIBasePath+"/items", noisy),
	} {
		response := httptest.NewRecorder()
		middleware.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Errorf("%s answered %d, want 200", request.URL.Path, response.Code)
		}
	}
}

// A bearer TenantShedding refused is refused again in front of authentication until its
// Retry-After has passed, with the time that remains; its interactive calls pass, and a refusal
// costs no second sign-in check (observability-reliability.md §6; test/load/storm_test.go).
func TestARefusedBearerIsRefusedAgainBeforeAuthentication(t *testing.T) {
	const noisy = "0192f000-0000-7000-8000-00000000000a"
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	refused := NewRefusedBearers(func() time.Time { return now })
	served := 0
	routes := shedRoutes(&served)
	tenantRefuses := true
	admitTenant := func(string) (func(), error) {
		if tenantRefuses {
			return func() {}, shared.ErrUnavailable.WithDetail("capacity.shed").
				WithParams(map[string]string{"class": "deferrable", "retry_after_seconds": "5"})
		}
		return func() {}, nil
	}
	authenticated := 0
	signIn := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authenticated++
		ctx := appshared.ContextWithActor(r.Context(), appshared.ActorContext{
			Kind: appshared.ActorUser, TenantID: shared.MustParseID(noisy),
		})
		TenantShedding{Next: routes, Routes: routes, Admit: admitTenant, Refused: refused}.ServeHTTP(w, r.WithContext(ctx))
	})
	signals := &shedSignal{}
	middleware := Shedding{
		Next: signIn, Routes: routes, Signals: signals, Refused: refused,
		Admit: func(bool) (func(), error) { return func() {}, nil },
	}
	call := func(path, bearer string) *httptest.ResponseRecorder {
		request := shedRequest(t, path)
		request.Header.Set("Authorization", "Bearer "+bearer)
		response := httptest.NewRecorder()
		middleware.ServeHTTP(response, request)
		return response
	}

	if first := call(APIBasePath+"/items:query", "noisy-token"); first.Code != http.StatusServiceUnavailable {
		t.Fatalf("the first query answered %d, want 503", first.Code)
	}
	now = now.Add(2 * time.Second)
	again := call(APIBasePath+"/items:query", "noisy-token")
	if again.Code != http.StatusServiceUnavailable || again.Header().Get("Retry-After") != "3" {
		t.Fatalf("the query again answered %d, Retry-After %q, want 503 and 3", again.Code, again.Header().Get("Retry-After"))
	}
	var problem map[string]any
	if err := json.Unmarshal(again.Body.Bytes(), &problem); err != nil || problem["detail_code"] != "capacity.shed" {
		t.Fatalf("the refusal's problem is %s (%v)", again.Body.String(), err)
	}
	if authenticated != 1 {
		t.Fatalf("authentication ran %d times for two refused queries, want 1", authenticated)
	}
	if got := signals.scopes; len(got) != 1 || got[0] != "load_shed_tenant" {
		t.Fatalf("scopes = %v, want the refusal counted once, as the workspace's", got)
	}
	if interactive := call(APIBasePath+"/items", "noisy-token"); interactive.Code != http.StatusOK {
		t.Fatalf("the bearer's interactive call answered %d, want 200", interactive.Code)
	}
	if other := call(APIBasePath+"/items:query", "another-token"); other.Code != http.StatusServiceUnavailable || authenticated != 3 {
		t.Fatalf("another bearer answered %d after %d sign-in checks, want its own check", other.Code, authenticated)
	}
	now = now.Add(3 * time.Second)
	tenantRefuses = false
	if later := call(APIBasePath+"/items:query", "noisy-token"); later.Code != http.StatusOK {
		t.Fatalf("after its Retry-After the query answered %d, want 200", later.Code)
	}
}
