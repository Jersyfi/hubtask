// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"context"
	"net/http"
	"strings"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/i18n"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// Bounded caps what one request may cost: how much body it may send, and how long it may run.
//
// Both are the server's decision, not the client's. A handler that forgets its own deadline still
// gets one here, which is what rule 7 asks for - no call without a deadline
// (ADR-0016) - and a body limit is the cheapest defence against T-17 there is.
type Bounded struct {
	Next http.Handler
	// MaxBodyBytes is the global limit for everything the contract carries as JSON (security.md §9).
	MaxBodyBytes int64
	// MaxUploadBytes is the limit for the one route the contract declares as a byte stream: the
	// content route of a local-storage installation, which stands in for the bucket a presigned
	// upload would have gone to. Bounding it by MaxBodyBytes would make an attachment on
	// such an installation impossible; bounding everything else by this one would hand every JSON
	// endpoint a sixty-four megabyte budget for a body that is never that big.
	MaxUploadBytes int64
	// MaxMailBytes is the limit for the mail intake, whose body is a whole message. A third
	// bound rather than a reuse of either: a mail is far past what a JSON document here ever is,
	// and far below what an upload may be.
	MaxMailBytes int64
	// Timeout is the deadline every handler inherits through the request context.
	Timeout time.Duration
}

// mailIntakePath is the mail door, recognised the way the byte route is: by shape rather than by a
// list somewhere else, so the bound cannot drift from the contract. The token follows it in the
// path, which is why this is a contains rather than a suffix.
const mailIntakePath = "/jumble/mail/"

// addressedMailPath is the receiving domain's door (ADR-0092), bounded as the mail door is.
const addressedMailPath = "/mail/inbound"

// boardSaveBytes bounds a request that saves a board's objects whole: twice the saved scene's
// limit, since a request carries members the stored form leaves out, and a scene the limit accepts
// must never be refused by the bound.
const boardSaveBytes = 2 * whiteboard.MaxSceneBytes

// isBoardSave recognises the two operations that carry a board's objects whole - making a board
// in a hub and saving one - by method and shape, as the byte route is recognised.
func isBoardSave(r *http.Request) bool {
	switch r.Method {
	case http.MethodPost:
		rest, ok := strings.CutPrefix(r.URL.Path, APIBasePath+"/hubs/")
		hub, found := strings.CutSuffix(rest, "/whiteboards")
		return ok && found && hub != "" && !strings.ContainsAny(hub, "/:")
	case http.MethodPatch:
		board, ok := strings.CutPrefix(r.URL.Path, APIBasePath+"/whiteboards/")
		return ok && board != "" && !strings.ContainsAny(board, "/:")
	}
	return false
}

// streamSuffix and liveDocumentPrefix are the routes with no end of their own: a stream and a live
// document's socket are held open until the client leaves or the process drains, which is the
// opposite of what a request timeout is for.
const (
	streamSuffix       = "/stream"
	liveDocumentPrefix = APIBasePath + "/realtime/documents/"
)

// deadlineFor is how long this request may run.
//
// Every request gets the configured deadline, which is what rule 7 asks for - and the two held
// connections do not, because for them the deadline would be a bug rather than a bound. A stream
// or a live document cut off after the request timeout would look to a client like a server that
// drops connections on a timer, and the client would reconnect on that timer forever.
//
// What bounds them instead is everything their handlers already select on: the client's own
// context, the shutdown, a heartbeat that fails to write and, for a document, a read silent past
// its idle bound. Recognised by method and shape for the reason limitFor recognises the byte route
// - the alternative is a list in the composition root that drifts from the contract.
func (b Bounded) deadlineFor(r *http.Request) time.Duration {
	if r.Method == http.MethodGet &&
		(strings.HasSuffix(r.URL.Path, streamSuffix) || strings.HasPrefix(r.URL.Path, liveDocumentPrefix)) {
		return 0
	}
	return b.Timeout
}

// limitFor is which of the two bounds applies. It recognises the byte route rather than being told
// about it, because the alternative is a list in the composition root that drifts from the
// contract - and it recognises it by method and shape, so a GET on the same path is bounded as
// everything else is.
func (b Bounded) limitFor(r *http.Request) int64 {
	if r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, mediaContentSuffix) {
		return b.MaxUploadBytes
	}
	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, wopiFilesPrefix) &&
		strings.HasSuffix(r.URL.Path, wopiContentsSuffix) {
		return b.MaxUploadBytes
	}
	if r.Method == http.MethodPost && (strings.Contains(r.URL.Path, mailIntakePath) ||
		strings.HasSuffix(r.URL.Path, addressedMailPath)) && b.MaxMailBytes > 0 {
		// Only where one is configured. A zero here falls through to the document bound rather
		// than to no bound at all: a route that reads a whole request into memory is the last
		// place a missing configuration value should mean "unbounded" (T-17).
		return b.MaxMailBytes
	}
	if isBoardSave(r) {
		return max(b.MaxBodyBytes, boardSaveBytes)
	}
	return b.MaxBodyBytes
}

func (b Bounded) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// A declared length over the limit is refused before a byte is read. Without this check the
	// answer would come only after the whole body had been transferred - which is the cost the
	// limit exists to avoid.
	limit := b.limitFor(r)
	if limit > 0 && r.ContentLength > limit {
		WriteTooLarge(w, limit, correlation.RequestIDFrom(r.Context()))
		return
	}
	if limit > 0 && r.Body != nil {
		// The undeclared case: a chunked body has no Content-Length, and this is what stops it
		// once it grows past the limit. The read then fails, and the handler's decoder turns that
		// into malformed_request.
		r.Body = http.MaxBytesReader(w, r.Body, limit)
	}

	timeout := b.deadlineFor(r)
	if timeout <= 0 {
		b.Next.ServeHTTP(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	b.Next.ServeHTTP(w, r.WithContext(ctx))
}

// Localised resolves the language and the time zone of the request and puts an actor into the
// context carrying them.
//
// It runs before authentication, because an unauthenticated answer needs a language too - a 401
// is rendered by the client from a code and its parameters, and the client needs to know which
// language it was asked for. Authentication then replaces the anonymous actor with the real one,
// putting the account's own preference first where there is one (i18n-l10n.md §2).
type Localised struct {
	Next   http.Handler
	Locale env.LocaleConfig
	// Negotiator reads Accept-Language against the catalogues the installation has: it is
	// the i18n adapter, because the matching is a library's and this layer may not import it
	// (ADR-0056). Nil negotiates nothing, which is the installation default for everybody.
	Negotiator i18n.Negotiator
}

func (l Localised) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Empty when the client stated no usable preference. The distinction matters one middleware
	// later: a preference the client stated stands between the account's own and the
	// workspace's default, and an absent one stands nowhere.
	requested := ""
	if l.Negotiator != nil {
		requested = l.Negotiator.Negotiate(r.Header.Get("Accept-Language"))
	}

	actor := appshared.Anonymous(
		firstNonEmpty(requested, l.Locale.DefaultLocale), l.Locale.DefaultTimeZone)

	ctx := context.WithValue(r.Context(), requestedLocaleKey, requested)
	ctx = appshared.ContextWithActor(ctx, actor)
	l.Next.ServeHTTP(w, r.WithContext(ctx))
}

type contextKey struct{ name string }

// requestedLocaleKey carries what the client asked for, as opposed to what was resolved. It stays
// inside this package: the resolved value lives on the actor, and that is what the application
// layer reads.
var requestedLocaleKey = contextKey{"rest.requested_locale"}

func requestedLocaleFrom(ctx context.Context) string {
	locale, _ := ctx.Value(requestedLocaleKey).(string)
	return locale
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
