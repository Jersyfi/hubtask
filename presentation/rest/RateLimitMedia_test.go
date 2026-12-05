// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/environment"
)

const (
	pictureWorkspace = shared.ID("018f2a1b-0000-7000-8000-0000000000ab")
	otherWorkspace   = shared.ID("018f2a1b-0000-7000-8000-0000000000cd")
)

// links verifies a download link written "<workspace>/<anything>" for the workspace it names, and
// no other: the HMAC is the security package's to test, the limiter only reads its answer.
type links struct{}

func (links) ValidateUpload(string, shared.ID, time.Time) (shared.ID, error) {
	return "", errors.New("no upload")
}

func (links) ValidateDownload(token string, _ shared.ID, _ time.Time) (shared.ID, error) {
	workspace, _, ok := strings.Cut(token, "/")
	if !ok || (workspace != pictureWorkspace.String() && workspace != otherWorkspace.String()) {
		return "", errors.New("invalid")
	}
	return shared.ID(workspace), nil
}

// countedLinks are links that count how often a link is verified.
type countedLinks struct {
	links
	verified *int
}

func (c countedLinks) ValidateDownload(token string, media shared.ID, now time.Time) (shared.ID, error) {
	*c.verified++
	return c.links.ValidateDownload(token, media, now)
}

// download is a picture's download by its signed link from one address, without a bearer.
func download(t *testing.T, token string) *http.Request {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
		APIBasePath+"/media/018f2a1b-0000-7000-8000-00000000f001"+mediaContentSuffix+"?token="+token, nil)
	r.RemoteAddr = "192.0.2.7:1234"
	return r
}

// anonymousCall is the sign-in page's first read, from the same address.
func anonymousCall(t *testing.T) *http.Request {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, APIBasePath+"/meta/capabilities", nil)
	r.RemoteAddr = "192.0.2.7:1234"
	return r
}

// downloadChain is the limiter's chain in front of authentication as main.go wires it: the
// credential level, then the capability and media levels; reached says the request got through.
type downloadChain struct {
	limits   environment.RateLimitConfig
	limiter  *RateLimiter
	verified *int
}

func newDownloadChain(limits environment.RateLimitConfig) downloadChain {
	return downloadChain{limits: limits, limiter: NewRateLimiter(), verified: new(int)}
}

func (c downloadChain) serve(t *testing.T, r *http.Request) (*httptest.ResponseRecorder, bool) {
	t.Helper()
	capability := MediaCapability(countedLinks{verified: c.verified}, func() time.Time { return start })
	clock := func() time.Time { return start }
	reached := false
	chain := VerifiedOnce{Capability: capability, Next: Limited{
		Limiter: c.limiter, Level: "credential", Clock: clock,
		Bucket: CredentialBucket(c.limits.AnonymousPerMinute, c.limits.TokenPerMinute, c.limits.Burst, c.limits.TokenDepth(), capability),
		Next: Limited{
			Limiter: c.limiter, Level: "capability", Clock: clock,
			Bucket: CapabilityBucket(capability, c.limits.AnonymousPerMinute, c.limits.Burst),
			Next: Limited{
				Limiter: c.limiter, Level: "media", Clock: clock,
				Bucket: MediaBucket(capability, c.limits.TenantPerMinute, c.limits.TenantDepth()),
				Next:   http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }),
			},
		},
	}}
	response := httptest.NewRecorder()
	chain.ServeHTTP(response, r)
	return response, reached
}

var multiLimits = environment.RateLimitConfig{AnonymousPerMinute: 60, TokenPerMinute: 600, AuthPerMinute: 10, TenantPerMinute: 3000, Burst: 60}

// A download by a valid link passes although its address has spent its whole budget.
func TestAValidDownloadDoesNotSpendTheAddressBudget(t *testing.T) {
	chain := newDownloadChain(multiLimits)
	for range multiLimits.Burst {
		chain.serve(t, anonymousCall(t))
	}
	if _, reached := chain.serve(t, anonymousCall(t)); reached {
		t.Fatal("the address's budget was not spent")
	}
	if response, reached := chain.serve(t, download(t, pictureWorkspace.String()+"/one")); !reached {
		t.Fatalf("a valid download from a spent address was answered %d", response.Code)
	}
}

// A download's link is verified once for the three levels that ask for it, valid or not.
func TestADownloadsLinkIsVerifiedOnce(t *testing.T) {
	chain := newDownloadChain(multiLimits)
	for _, token := range []string{pictureWorkspace.String() + "/one", "forged"} {
		*chain.verified = 0
		chain.serve(t, download(t, token))
		if *chain.verified != 1 {
			t.Errorf("the link %q was verified %d times", token, *chain.verified)
		}
	}
}

// A link that does not verify stays in the address's bucket: guessing links costs what it costs.
func TestAnInvalidDownloadTokenSpendsTheAddressBudget(t *testing.T) {
	chain := newDownloadChain(multiLimits)
	for range multiLimits.Burst {
		chain.serve(t, download(t, "guessed/one"))
	}
	response, reached := chain.serve(t, anonymousCall(t))
	if reached || response.Code != http.StatusTooManyRequests {
		t.Fatalf("after %d guessed links the address was answered %d", multiLimits.Burst, response.Code)
	}
	if !strings.Contains(response.Body.String(), `"credential"`) {
		t.Errorf("the refusal names another level: %s", response.Body.String())
	}
}

// One link is held to what a stranger's address may fetch: the anonymous burst, then 429 at the
// capability level; another link of the same workspace still passes.
func TestOneLinkIsHeldToTheAnonymousRate(t *testing.T) {
	chain := newDownloadChain(multiLimits)
	leaked := pictureWorkspace.String() + "/leaked"
	for request := range multiLimits.Burst {
		if response, reached := chain.serve(t, download(t, leaked)); !reached {
			t.Fatalf("download %d of the link was answered %d", request+1, response.Code)
		}
	}
	response, reached := chain.serve(t, download(t, leaked))
	if reached || !strings.Contains(response.Body.String(), `"capability"`) {
		t.Fatalf("past the anonymous burst the link was answered %d %s", response.Code, response.Body.String())
	}
	if after, err := strconv.Atoi(response.Header().Get("Retry-After")); err != nil || after < 1 {
		t.Errorf("Retry-After = %q", response.Header().Get("Retry-After"))
	}
	if _, reached := chain.serve(t, download(t, pictureWorkspace.String()+"/another")); !reached {
		t.Error("one link spent another link's budget")
	}
}

// A workspace's downloads count in a budget of their own, at the tenant's rate and depth: they do
// not spend the workspace's API budget, and spending them leaves another workspace's untouched.
func TestDownloadsDoNotSpendTheWorkspacesApiBudget(t *testing.T) {
	chain := newDownloadChain(multiLimits)
	for request := range multiLimits.TenantDepth() {
		if response, reached := chain.serve(t, download(t, pictureWorkspace.String()+"/"+strconv.Itoa(request))); !reached {
			t.Fatalf("download %d of %d was answered %d", request+1, multiLimits.TenantDepth(), response.Code)
		}
	}
	response, reached := chain.serve(t, download(t, pictureWorkspace.String()+"/past"))
	if reached || !strings.Contains(response.Body.String(), `"media"`) {
		t.Fatalf("past the workspace's download budget: answered %d %s", response.Code, response.Body.String())
	}
	if _, reached := chain.serve(t, download(t, otherWorkspace.String()+"/one")); !reached {
		t.Error("one workspace spent another workspace's download budget")
	}
	api := Limited{
		Limiter: chain.limiter, Level: "tenant", Clock: func() time.Time { return start },
		Bucket: TenantBucket(multiLimits.TenantPerMinute, multiLimits.TenantDepth()),
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, APIBasePath+"/containers", nil)
	r = r.WithContext(appshared.ContextWithActor(r.Context(), appshared.ActorContext{Kind: appshared.ActorUser, TenantID: pictureWorkspace}))
	if _, reached := serveLimited(t, api, r); !reached {
		t.Error("the workspace's downloads spent its API budget")
	}
}

// Single mode sets no tenant rate, and so no wall for a workspace's downloads either; each link
// stays held to the anonymous rate.
func TestSingleModeHasNoMediaWall(t *testing.T) {
	single := multiLimits
	single.TenantPerMinute = 0
	chain := newDownloadChain(single)
	for request := range 5000 {
		if response, reached := chain.serve(t, download(t, pictureWorkspace.String()+"/"+strconv.Itoa(request))); !reached {
			t.Fatalf("download %d was answered %d", request+1, response.Code)
		}
	}
}

// A board of 480 pictures loads through one address while somebody signs in behind it: the
// sign-in page's first read passes.
func TestASignInPassesWhileAPictureBoardLoads(t *testing.T) {
	chain := newDownloadChain(multiLimits)
	for picture := range 480 {
		if response, reached := chain.serve(t, download(t, pictureWorkspace.String()+"/"+strconv.Itoa(picture))); !reached {
			t.Fatalf("picture %d was answered %d", picture+1, response.Code)
		}
	}
	if response, reached := chain.serve(t, anonymousCall(t)); !reached {
		t.Fatalf("the sign-in page's read was answered %d", response.Code)
	}
}

// Only a GET of a media object's content carries a capability; an upload's link, another route
// with a token, or a link with a slash in its id does not.
func TestOnlyADownloadCarriesACapability(t *testing.T) {
	capability := MediaCapability(links{}, func() time.Time { return start })
	valid := pictureWorkspace.String() + "/one"
	for _, tc := range []struct {
		method, path string
		ok           bool
	}{
		{http.MethodGet, APIBasePath + "/media/x" + mediaContentSuffix + "?token=" + valid, true},
		{http.MethodPut, APIBasePath + "/media/x" + mediaContentSuffix + "?token=" + valid, false},
		{http.MethodGet, APIBasePath + "/media/x?token=" + valid, false},
		{http.MethodGet, APIBasePath + "/media/x/y" + mediaContentSuffix + "?token=" + valid, false},
		{http.MethodGet, APIBasePath + "/media/x" + mediaContentSuffix, false},
	} {
		r := httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, nil)
		if tenant, _, ok := capability.Of(r); ok != tc.ok || (ok && tenant != pictureWorkspace) {
			t.Errorf("%s %s: %v %q, want %v", tc.method, tc.path, ok, tenant, tc.ok)
		}
	}
	if _, _, ok := Capability(nil).Of(download(t, valid)); ok {
		t.Error("a nil capability verified a link")
	}
}
