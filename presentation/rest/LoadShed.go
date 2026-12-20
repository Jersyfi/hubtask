// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"errors"
	"net/http"
	"strconv"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// DeferrableRoutes are the operations that may be refused while the process is busy: the bulk,
// export and search shapes observability-reliability.md §6 names by class, plus the item query,
// which is the heaviest read the contract has.
//
// Everything absent from this list is interactive and is never shed. That direction is the safe
// one, and it is the reason the list is written out rather than derived: a person who cannot tick
// off a task retries by hand, which adds load instead of removing it, so a route wrongly listed
// here costs more than a route wrongly missing from it. What keeps it honest is the contract
// test - every entry has to be a route the router serves, or a typo would be a line that silently
// never matches.
var DeferrableRoutes = map[string]bool{
	// Five hundred operations in one call, by the contract's own bound.
	http.MethodPost + " " + APIBasePath + "/items:bulk": true,
	// The query DSL: filters and sorts the interactive list endpoints do not offer, over the
	// whole of a tenant's items (ADR-0026).
	http.MethodPost + " " + APIBasePath + "/items:query": true,
	http.MethodPost + " " + APIBasePath + "/search":      true,
	// The three exports. Each one reads far more than it answers with, and each one has a caller
	// that is a job rather than a person waiting.
	http.MethodPost + " " + APIBasePath + "/views/{viewId}:export":           true,
	http.MethodPost + " " + APIBasePath + "/audit:export":                    true,
	http.MethodPost + " " + APIBasePath + "/admin/tenants/{tenantId}:export": true,
}

// LongLivedRoutes are the routes whose requests are parked rather than working: they are admitted
// without being counted, and they are never shed.
//
// The change stream is the whole of the list and the reason for it. An SSE connection is in flight
// for as long as somebody has a tab open, so counting it would make the gauge measure subscriptions
// instead of load - three hundred idle streams would put an installation permanently above any
// sensible threshold and refuse every export in it, while the process sat idle. The stream has its
// own admission control for its own resource, and it answers the same 503 with the same
// Retry-After when it is full (StreamRegistry, T-19).
var LongLivedRoutes = map[string]bool{
	http.MethodGet + " " + APIBasePath + "/stream": true,
}

// Shedder decides whether one call may run, and is what the composition root closes over.
//
// A function rather than the load shedder itself: the shedder is infrastructure and an inbound
// adapter does not reach across to the outbound side (project-structure.md §2). The contract is
// that release is never nil - including on a refusal, so that a caller may defer it
// unconditionally.
type Shedder func(deferrable bool) (release func(), err error)

// Shedding is admission control in front of the API: above a threshold on the requests in
// flight, deferrable work is refused with 503 and a Retry-After before latency tips over for
// everyone (observability-reliability.md §6, RT-6).
//
// It sits above authentication and above the rate limits, and below the body bound. Above,
// because a refusal must cost nothing - a shed request that had already spent a database lookup
// resolving its actor would be load rather than the absence of it. Below, because an oversized
// body is a cheaper refusal still and belongs first.
type Shedding struct {
	Next http.Handler
	// Routes resolves the route template, which is what decides the class. The template rather
	// than the path: the class is a property of the operation, and two items are the same
	// operation.
	Routes Router
	// Admit is nil when shedding is switched off, and then this middleware is a pass-through
	// rather than a threshold nobody can reach.
	Admit Shedder
	// Signals counts the refusals, under the same instrument the rate limits use and with the
	// class in the scope - `load_shed:deferrable`. One counter for every way a call is turned
	// away, because the question an operator asks under load is how much is being refused, and
	// an answer split across instruments is one nobody assembles. Optional; nil records nothing.
	Signals LimitSignals
	// Refused holds the bearers the second stage refused. Optional; nil remembers none.
	Refused *RefusedBearers
	// Summary writes the refusals as a line per scope and minute. Optional; nil writes none.
	Summary *ShedSummary
}

func (s Shedding) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.Admit == nil {
		s.Next.ServeHTTP(w, r)
		return
	}

	_, route := s.Routes.Handler(r)
	if LongLivedRoutes[route] {
		s.Next.ServeHTTP(w, r)
		return
	}

	if DeferrableRoutes[route] && s.Refused != nil {
		if workspace, err := s.Refused.refusal(r); err != nil {
			s.refuse(w, r, err, "load_shed_tenant", workspace)
			return
		}
	}

	release, err := s.Admit(DeferrableRoutes[route])
	if release != nil {
		defer release()
	}
	if err != nil {
		s.refuse(w, r, err, shedScope(DeferrableRoutes[route]), "")
		return
	}
	s.Next.ServeHTTP(w, r)
}

func (s Shedding) refuse(w http.ResponseWriter, r *http.Request, err error, scope, workspace string) {
	if s.Signals != nil {
		s.Signals.RateLimited(r.Context(), scope)
	}
	s.Summary.refused(scope, workspace)
	if seconds := retryAfterOf(err); seconds != "" {
		w.Header().Set("Retry-After", seconds)
	}
	WriteProblem(w, err, correlation.RequestIDFrom(r.Context()))
}

// shedScope labels the counter. The class rather than the route: the route is already a label on
// the request metrics, and putting it here as well would multiply the series for an answer nobody
// needs twice.
func shedScope(deferrable bool) string {
	if deferrable {
		return "load_shed:deferrable"
	}
	return "load_shed:interactive"
}

// retryAfterOf reads the wait out of the refusal. The shedder puts it in a parameter rather than
// in a header, because the domain does not know what a header is (ADR-0011); turning it into one
// is this layer's job (api-guidelines.md §6).
func retryAfterOf(err error) string {
	var refusal *shared.Error
	if !errors.As(err, &refusal) {
		return ""
	}
	seconds, known := refusal.Params["retry_after_seconds"]
	if !known {
		return ""
	}
	// Parsed rather than passed through: the value ends up in a response header, and a header
	// assembled from a map deserves the same distrust as one assembled from a request.
	if _, convErr := strconv.Atoi(seconds); convErr != nil {
		return ""
	}
	return seconds
}

// TenantShedder decides whether one workspace's deferrable call may run while that workspace
// already holds so many. Release is never nil, as with Shedder.
type TenantShedder func(tenant string) (release func(), err error)

// TenantShedding is the second stage of admission control, behind authentication: a workspace
// whose deferrable calls already hold its share of the threshold is refused, so that its flood
// cannot keep the process above the threshold and shed every other workspace's search and export
// (observability-reliability.md §6). Interactive calls and unauthenticated ones pass.
type TenantShedding struct {
	Next   http.Handler
	Routes Router
	// Admit is nil when shedding is switched off.
	Admit   TenantShedder
	Signals LimitSignals
	// Refused remembers a refused bearer for the first stage. Optional; nil remembers none.
	Refused *RefusedBearers
	// Summary writes the refusals as a line per workspace and minute. Optional; nil writes none.
	Summary *ShedSummary
}

func (s TenantShedding) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.Admit == nil {
		s.Next.ServeHTTP(w, r)
		return
	}
	_, route := s.Routes.Handler(r)
	actor, ok := appshared.ActorFrom(r.Context())
	if !DeferrableRoutes[route] || !ok || !actor.IsAuthenticated() {
		s.Next.ServeHTTP(w, r)
		return
	}
	release, err := s.Admit(actor.TenantID.String())
	if release != nil {
		defer release()
	}
	if err != nil {
		if s.Refused != nil {
			s.Refused.remember(r, err, actor.TenantID.String())
		}
		if s.Signals != nil {
			s.Signals.RateLimited(r.Context(), "load_shed_tenant")
		}
		s.Summary.refused("load_shed_tenant", actor.TenantID.String())
		if seconds := retryAfterOf(err); seconds != "" {
			w.Header().Set("Retry-After", seconds)
		}
		WriteProblem(w, err, correlation.RequestIDFrom(r.Context()))
		return
	}
	s.Next.ServeHTTP(w, r)
}
