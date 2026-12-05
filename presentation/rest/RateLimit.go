// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// The window every configured limit is expressed in (multi-tenancy.md §4, security.md §9).
const rateWindow = time.Minute

// bucketIdleTTL is how long an unused bucket is kept. Long enough that a client on a slow
// cadence is not handed a fresh budget every time, short enough that a scan of the address space
// does not grow the map for ever.
const bucketIdleTTL = 10 * time.Minute

// sweepInterval is how often idle buckets are dropped. The sweep runs inside a request rather
// than in a goroutine of its own: a background loop would need a lifecycle, a shutdown path and a
// SafeGo (rule 5), which is a lot of machinery for deleting entries from a map.
const sweepInterval = time.Minute

// RateLimiter is a token bucket per key.
//
// Per process, deliberately. A shared counter in PostgreSQL or Redis would be exact across
// replicas and would put a write on the hot path of every request, including the requests it is
// meant to refuse - which is how a rate limiter becomes the outage it was installed to prevent.
// The effective limit is therefore the configured one times the number of replicas, and that is
// the documented trade-off (observability-reliability.md §6).
type RateLimiter struct {
	mutex     sync.Mutex
	buckets   map[string]*rateBucket
	lastSweep time.Time
}

type rateBucket struct {
	// tokens is fractional, so a limit of 60 per minute refills smoothly rather than in one jump
	// at the top of each minute.
	tokens float64
	seen   time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{buckets: map[string]*rateBucket{}}
}

// Decision is what the caller needs to answer with, whether or not the request is allowed: the
// RateLimit headers belong on every response, not only on a 429 (api-guidelines.md §5).
type Decision struct {
	Allowed   bool
	Limit     int
	Remaining int
	// RetryAfter is how long until one token is available again. Zero when the request was
	// allowed.
	RetryAfter time.Duration
	// Reset is how long until the bucket is full again.
	Reset time.Duration
}

// Allow spends one token from the key's bucket.
//
// burst is the depth of the bucket: how much of a minute's budget may be spent at once. A limit
// without one would force every client into an even cadence, which no real client has.
func (l *RateLimiter) Allow(key string, limit, burst int, now time.Time) Decision {
	if limit <= 0 {
		// A limit of zero would refuse everything. Treated as "not configured", because a
		// configuration mistake must not lock an installation out of its own API; the
		// configuration validation already rejects it at startup.
		return Decision{Allowed: true, Limit: 0, Remaining: 0}
	}
	depth := float64(max(burst, 1))
	perSecond := float64(limit) / rateWindow.Seconds()

	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.sweep(now)

	bucket, known := l.buckets[key]
	if !known {
		bucket = &rateBucket{tokens: depth, seen: now}
		l.buckets[key] = bucket
	} else {
		elapsed := now.Sub(bucket.seen).Seconds()
		if elapsed > 0 {
			bucket.tokens = math.Min(depth, bucket.tokens+elapsed*perSecond)
		}
		bucket.seen = now
	}

	decision := Decision{
		Limit: limit,
		Reset: time.Duration((depth - bucket.tokens) / perSecond * float64(time.Second)),
	}
	if bucket.tokens >= 1 {
		bucket.tokens--
		decision.Allowed = true
		decision.Remaining = int(bucket.tokens)
		return decision
	}

	// Rounded up: telling a client to retry in zero seconds invites it straight back into
	// another refusal.
	decision.RetryAfter = time.Duration(math.Ceil((1-bucket.tokens)/perSecond)) * time.Second
	return decision
}

// sweep drops buckets nobody has touched. Called under the lock, at most once per interval.
func (l *RateLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < sweepInterval {
		return
	}
	l.lastSweep = now
	for key, bucket := range l.buckets {
		if now.Sub(bucket.seen) > bucketIdleTTL {
			delete(l.buckets, key)
		}
	}
}

// Bucket names the budget one request counts against. A zero Key means the level does not apply
// to this request - an unauthenticated one has no tenant to count against.
type Bucket struct {
	Key string
	// Limit is the budget per minute, Burst how much of it may be spent at once.
	Limit int
	Burst int
}

// Limited refuses a request that has spent its budget.
//
// One type, wired more than once: before authentication it counts per credential or per client
// address, afterwards per tenant (security.md §9, "multi-level"). Counting per credential needs
// no database - the key is a fingerprint of the presented string - which is what keeps a flood of
// invalid tokens from costing a lookup each.
// LimitSignals is the metric slice a refusal reports through - the scope is the level, so an
// operator sees which wall is being hit (observability-reliability.md §4).
type LimitSignals interface {
	RateLimited(ctx context.Context, scope string)
}

type Limited struct {
	// Signals is optional; nil records nothing.
	Signals LimitSignals
	Next    http.Handler
	Limiter *RateLimiter
	// Level names the bucket in the refusal, so an operator reading a 429 knows which limit bit.
	// It also separates the key spaces, so one address cannot spend a tenant's budget.
	Level string
	// Bucket decides which budget this request counts against, and how large it is.
	Bucket func(*http.Request) Bucket
	// Clock is injectable so the tests do not have to sleep. Nil means the system clock.
	Clock func() time.Time
}

func (l Limited) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	bucket := l.Bucket(r)
	if bucket.Key == "" {
		l.Next.ServeHTTP(w, r)
		return
	}

	decision := l.Limiter.Allow(l.Level+":"+bucket.Key, bucket.Limit, bucket.Burst, l.now())
	writeRateLimitHeaders(w, decision)

	if !decision.Allowed {
		if l.Signals != nil {
			l.Signals.RateLimited(r.Context(), l.Level)
		}
		w.Header().Set("Retry-After", strconv.Itoa(int(decision.RetryAfter.Seconds())))
		WriteProblem(w,
			shared.ErrRateLimited.
				WithDetail("access.rate_limit_exceeded").
				WithParams(map[string]string{"level": l.Level}),
			correlation.RequestIDFrom(r.Context()))
		return
	}
	l.Next.ServeHTTP(w, r)
}

func (l Limited) now() time.Time {
	if l.Clock == nil {
		return time.Now()
	}
	return l.Clock()
}

// writeRateLimitHeaders reports the budget on every answer, so a well-behaved client can slow
// down before it is refused rather than after.
func writeRateLimitHeaders(w http.ResponseWriter, decision Decision) {
	if decision.Limit <= 0 {
		return
	}
	header := w.Header()
	header.Set("RateLimit-Limit", strconv.Itoa(decision.Limit))
	header.Set("RateLimit-Remaining", strconv.Itoa(decision.Remaining))
	header.Set("RateLimit-Reset", strconv.Itoa(int(math.Ceil(decision.Reset.Seconds()))))
}

// CredentialBucket counts per presented credential, and per client address when there is none.
// The two carry different budgets: an anonymous caller is a stranger, a token is somebody the
// installation knows (multi-tenancy.md §4).
//
// A token's bucket is tokenDepth deep, so a page load passes at once; an address's stays burst
// deep (RateLimitConfig.TokenDepth).
//
// A download whose capability verifies counts against no address: the capability and media levels
// count it per link and per workspace (security.md §9). One that does not verify stays in the
// address's bucket, so guessing links costs what it did. A nil capability verifies none.
//
// The credential is fingerprinted rather than used as the key. The map ends up in a heap dump,
// and a heap dump with live tokens in it is a second incident on top of the first (rule 10).
func CredentialBucket(anonymousPerMinute, tokenPerMinute, burst, tokenDepth int, capability Capability) func(*http.Request) Bucket {
	return func(r *http.Request) Bucket {
		if credential, err := bearerCredential(r); err == nil && credential != "" {
			return Bucket{Key: "t" + fingerprint(credential), Limit: tokenPerMinute, Burst: tokenDepth}
		}
		if _, _, ok := capability.Of(r); ok {
			return Bucket{}
		}
		return Bucket{Key: "a" + ClientAddress(r), Limit: anonymousPerMinute, Burst: burst}
	}
}

// Capability answers the workspace and the token of a media download whose signed link verifies;
// ok is false for any other request.
type Capability func(*http.Request) (tenant shared.ID, token string, ok bool)

// Of is the capability of the request; a nil Capability verifies none. A request that passed
// VerifiedOnce answers its verdict without verifying again.
func (c Capability) Of(r *http.Request) (shared.ID, string, bool) {
	if c == nil {
		return "", "", false
	}
	if v, ok := r.Context().Value(capabilityKey{}).(capabilityVerdict); ok {
		return v.tenant, v.token, v.ok
	}
	return c(r)
}

type capabilityKey struct{}

type capabilityVerdict struct {
	tenant shared.ID
	token  string
	ok     bool
}

// VerifiedOnce verifies a request's capability once, in front of the levels that ask for it - the
// credential, the capability and the media level - which then read the verdict from the request.
type VerifiedOnce struct {
	Capability Capability
	Next       http.Handler
}

func (v VerifiedOnce) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, token, ok := v.Capability.Of(r)
	v.Next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), capabilityKey{}, capabilityVerdict{tenant, token, ok})))
}

// MediaCapability verifies a GET of a media object's content by its link's signature and expiry
// alone, without the database: authentication, which decides nothing (rule 2). The link names its
// workspace, so the limiter knows it before any lookup, as FeedBucket knows its feed.
func MediaCapability(tokens MediaTokenValidator, now func() time.Time) Capability {
	return func(r *http.Request) (shared.ID, string, bool) {
		if r.Method != http.MethodGet || tokens == nil {
			return "", "", false
		}
		rest, ok := strings.CutPrefix(r.URL.Path, APIBasePath+"/media/")
		if !ok {
			return "", "", false
		}
		id, ok := strings.CutSuffix(rest, mediaContentSuffix)
		if !ok || id == "" || strings.Contains(id, "/") {
			return "", "", false
		}
		token := r.URL.Query().Get("token")
		if token == "" {
			return "", "", false
		}
		tenant, err := tokens.ValidateDownload(token, shared.ID(id), now())
		if err != nil {
			return "", "", false
		}
		return tenant, token, true
	}
}

// CapabilityBucket counts per download link, at the anonymous budget: a leaked link fetches no
// more than a stranger's address may. Fingerprinted for the reason a credential is.
func CapabilityBucket(capability Capability, perMinute, burst int) func(*http.Request) Bucket {
	return func(r *http.Request) Bucket {
		_, token, ok := capability.Of(r)
		if !ok {
			return Bucket{}
		}
		return Bucket{Key: fingerprint(token), Limit: perMinute, Burst: burst}
	}
}

// MediaBucket counts a workspace's downloads in a budget of their own, apart from its API budget,
// so pictures never spend the reads its people make; a rate of zero is no wall, as TenantBucket's.
func MediaBucket(capability Capability, perMinute, depth int) func(*http.Request) Bucket {
	return func(r *http.Request) Bucket {
		tenant, _, ok := capability.Of(r)
		if !ok || perMinute <= 0 {
			return Bucket{}
		}
		return Bucket{Key: tenant.String(), Limit: perMinute, Burst: depth}
	}
}

// FeedBucket counts per calendar feed token, and applies to nothing else.
//
// The public .ics route is the one place where a credential arrives in the URL, so the bucket in
// front of it has to be keyed on that credential rather than on the caller's address: a household
// behind one address may hold several subscriptions, and one client polling hard must not shed
// another person's calendar. It sits beside the credential bucket rather than instead of it - a
// caller trying tokens is still an anonymous stranger to that one, which is what bounds the
// guessing, while this bounds the polling (security.md §4 T-21).
//
// The token is fingerprinted for the reason a bearer credential is: the map ends up in a heap
// dump, and a heap dump with live feed URLs in it is a second incident on top of the first.
func FeedBucket(perMinute, burst int) func(*http.Request) Bucket {
	return func(r *http.Request) Bucket {
		token := feedTokenInPath(r.URL.Path)
		if token == "" {
			return Bucket{}
		}
		return Bucket{Key: fingerprint(token), Limit: perMinute, Burst: burst}
	}
}

// feedTokenInPath reads the credential out of the path, and answers empty for every other route.
// A string operation on a path this layer owns: whether the token means anything is decided in
// the application layer, and this only has to know which requests to count.
func feedTokenInPath(path string) string {
	// A data feed's routes carry the same token, counted in the same bucket (UC-INT-15).
	if rest, ok := strings.CutPrefix(path, APIBasePath+"/odata/"); ok {
		token, _, _ := strings.Cut(rest, "/")
		return token
	}
	const prefix = APIBasePath + "/calendar/"
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, icsExtension) {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(path, prefix), icsExtension)
}

// AuthBucket counts per client address, and applies only to the routes where a credential is
// guessed rather than presented: sign-in, refresh, and the invitation redeemed (T-02,
// HUBTASK_RATE_LIMIT_AUTH_PER_MINUTE). It stands in front of the attempt ledger, not instead of
// it - the ledger slows a patient guesser across days, this sheds a fast one before the Argon2id
// work is even reached.
func AuthBucket(perMinute, burst int) func(*http.Request) Bucket {
	return func(r *http.Request) Bucket {
		if !isAuthRoute(r) {
			return Bucket{}
		}
		return Bucket{Key: ClientAddress(r), Limit: perMinute, Burst: burst}
	}
}

// PublicFormBucket counts the anonymous writes per client address - a public form's submissions
// (UC-SVC-13) and a satisfaction link's answers (UC-SVC-07 check 6) - and applies to nothing
// else. Each writes without anybody signed in, so it is held to the sign-in's budget: a
// submission beside the proof of work it carries, an answer beside its one-time token, so that
// guessing tokens costs as much as guessing passwords.
func PublicFormBucket(perMinute, burst int) func(*http.Request) Bucket {
	return func(r *http.Request) Bucket {
		if r.Method != http.MethodPost || (!strings.HasPrefix(r.URL.Path, APIBasePath+"/public/forms/") &&
			!strings.HasPrefix(r.URL.Path, APIBasePath+"/public/satisfaction/")) {
			return Bucket{}
		}
		return Bucket{Key: ClientAddress(r), Limit: perMinute, Burst: burst}
	}
}

// publicNetworkShare is how many addresses' budgets one network may spend on the public writes:
// a household or an office behind one prefix still gets through, a sender rotating its source
// address inside one /64 or a small IPv4 pool does not buy a fresh budget each time.
const publicNetworkShare = 4

// PublicFormNetworkBucket counts the same anonymous writes as PublicFormBucket per network origin
// (/24 for IPv4, /64 for IPv6), beside the per-address bucket, never instead of it.
func PublicFormNetworkBucket(perMinute, burst int) func(*http.Request) Bucket {
	perAddress := PublicFormBucket(perMinute, burst)
	return func(r *http.Request) Bucket {
		if perAddress(r).Key == "" {
			return Bucket{}
		}
		return Bucket{Key: NetworkOrigin(r), Limit: perMinute * publicNetworkShare, Burst: max(burst, 1) * publicNetworkShare}
	}
}

// NetworkOrigin is ClientAddress reduced to its network: the /24 of an IPv4 address and the /64 of
// an IPv6 one, the smallest block a sender is commonly handed whole.
func NetworkOrigin(r *http.Request) string {
	address, err := netip.ParseAddr(ClientAddress(r))
	if err != nil {
		return ClientAddress(r)
	}
	address = address.Unmap()
	bits := 64
	if address.Is4() {
		bits = 24
	}
	prefix, err := address.Prefix(bits)
	if err != nil {
		return address.String()
	}
	return prefix.String()
}

// isAuthRoute matches the public credential routes by their literal paths. A string operation on
// paths this layer owns, feedTokenInPath's reasoning.
//
// The relying-party pair belongs with them, and :start earns its place twice over: it is
// anonymous, and it writes a flow row and dials the provider's discovery endpoint, so an
// unbounded caller would be minting server state and outbound calls at once.
func isAuthRoute(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	switch r.URL.Path {
	case APIBasePath + "/auth/sessions",
		APIBasePath + "/auth/sessions:refresh",
		APIBasePath + "/auth/invitations:redeem",
		APIBasePath + "/auth/invitations:inspect",
		// A token in the body, as the invitation's: anonymous, and a write when it lands.
		APIBasePath + "/auth/address:confirm",
		APIBasePath + "/auth/installation:set-up",
		APIBasePath + "/auth/oidc:start",
		APIBasePath + "/auth/oidc:callback",
		// Anonymous too, and a read keyed on a presented state: unbounded, it would be a way to try
		// states at the speed of the network.
		APIBasePath + "/auth/oidc:locate",
		APIBasePath + "/auth/connector:locate",
		// Anonymous, and a check of signatures: unbounded, it would be a way to try forgeries at
		// the speed of the network.
		APIBasePath + "/auth/device-list:check",
		// A passkey sign-in: an anonymous challenge row, and a guess at a signature.
		APIBasePath + "/auth/sessions:passkey-options",
		APIBasePath + "/auth/sessions:passkey":
		return true
	}
	return false
}

// TenantBucket counts per tenant, so that one busy token cannot spend a whole tenant's budget and
// one busy tenant cannot spend the installation's. It applies only once authentication has run;
// a perMinute of zero is no workspace wall (single mode's default).
func TenantBucket(perMinute, burst int) func(*http.Request) Bucket {
	return func(r *http.Request) Bucket {
		actor, ok := appshared.ActorFrom(r.Context())
		if perMinute <= 0 || !ok || !actor.IsAuthenticated() {
			return Bucket{}
		}
		return Bucket{Key: actor.TenantID.String(), Limit: perMinute, Burst: burst}
	}
}

// fingerprintLength is how much of the digest is kept. 16 hex digits is 64 bits: far too much to
// collide across the buckets of one process, and far too little to attack the token behind it.
const fingerprintLength = 16

// fingerprint reduces a credential to a bucket key. Plain SHA-256 without a pepper is enough
// here - the value never leaves the process and is never compared against anything stored, so the
// only property that matters is that two different tokens land in two different buckets.
func fingerprint(credential string) string {
	sum := sha256.Sum256([]byte(credential))
	return hex.EncodeToString(sum[:])[:fingerprintLength]
}

// ClientAddress is the address ProxyTrust resolved at the edge, and the peer of the connection
// where nothing resolved one - a forwarded header is believed only from a trusted proxy.
func ClientAddress(r *http.Request) string {
	if address, ok := r.Context().Value(clientAddressKey{}).(string); ok && address != "" {
		return address
	}
	return peerAddress(r)
}

// OverrideBucket is the per-workspace request-rate ceiling (multi-tenancy.md §4), a
// level of its own after authentication: it engages where an operator's exception, the workspace's
// plan or the installation's default sets one, keyed per credential like the credential level - a
// workspace's ceiling is "per token", not a shared pool. Where none is set it answers the empty
// bucket and only the credential level applies. depth answers a ceiling's depth
// (RateLimitConfig.OverrideDepth), so that a lower ceiling is not as deep as the default.
func OverrideBucket(depth func(perMinute int) int) func(*http.Request) Bucket {
	return func(r *http.Request) Bucket {
		actor, ok := appshared.ActorFrom(r.Context())
		if !ok || !actor.IsAuthenticated() || actor.RateLimitPerMinute <= 0 {
			return Bucket{}
		}
		return Bucket{
			Key:   actor.TenantID.String() + ":" + actor.TokenID.String(),
			Limit: int(actor.RateLimitPerMinute),
			Burst: depth(int(actor.RateLimitPerMinute)),
		}
	}
}
