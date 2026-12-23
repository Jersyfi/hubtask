// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// RefusedBearers remembers the bearers TenantShedding refused, each for its refusal's Retry-After,
// so that Shedding refuses their next deferrable call in front of authentication: a refusal
// behind the sign-in check costs a database transaction, and a refusal must cost nothing
// (Shedding). It only ever refuses earlier, never admits, so a revoked token gains nothing.
//
// Keyed by the credential bucket's fingerprint, never the token (rule 10): only requests bearing
// the token are refused, though another member's flood can be the cause. Entries live seconds and are swept under the lock, at most once per
// interval, as RateLimiter.sweep does: no goroutine of its own (rule 5).
type RefusedBearers struct {
	now       func() time.Time
	mutex     sync.Mutex
	refusals  map[string]refusal
	lastSweep time.Time
}

type refusal struct {
	err       *shared.Error
	until     time.Time
	workspace string
}

// NewRefusedBearers takes the server's clock, so a test sets the time.
func NewRefusedBearers(now func() time.Time) *RefusedBearers {
	return &RefusedBearers{now: now, refusals: map[string]refusal{}}
}

// remember keeps the request's bearer refused for the Retry-After its refusal carries, with the
// workspace it was refused for.
func (b *RefusedBearers) remember(r *http.Request, err error, workspace string) {
	var problem *shared.Error
	seconds, convErr := strconv.Atoi(retryAfterOf(err))
	key, ok := bearerKey(r)
	if !ok || convErr != nil || seconds <= 0 || !errors.As(err, &problem) {
		return
	}
	now := b.now()
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.sweep(now)
	b.refusals[key] = refusal{err: problem, until: now.Add(time.Duration(seconds) * time.Second), workspace: workspace}
}

// refusal answers the remembered refusal with the time that remains and its workspace, while
// some time remains, and nil otherwise.
func (b *RefusedBearers) refusal(r *http.Request) (string, error) {
	key, ok := bearerKey(r)
	if !ok {
		return "", nil
	}
	now := b.now()
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.sweep(now)
	held, found := b.refusals[key]
	if !found || !now.Before(held.until) {
		return "", nil
	}
	params := map[string]string{}
	for name, value := range held.err.Params {
		params[name] = value
	}
	params["retry_after_seconds"] = strconv.Itoa(int(math.Ceil(held.until.Sub(now).Seconds())))
	return held.workspace, held.err.WithParams(params)
}

// sweep drops expired refusals. Called under the lock, at most once per interval.
func (b *RefusedBearers) sweep(now time.Time) {
	if now.Sub(b.lastSweep) < sweepInterval {
		return
	}
	b.lastSweep = now
	for key, held := range b.refusals {
		if !now.Before(held.until) {
			delete(b.refusals, key)
		}
	}
}

func bearerKey(r *http.Request) (string, bool) {
	credential, err := bearerCredential(r)
	if err != nil || credential == "" {
		return "", false
	}
	return fingerprint(credential), true
}
