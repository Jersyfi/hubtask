// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package privacy

import (
	"strconv"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Refusal is why a case waits: the message code the job met and its parameters, and the moment.
//
// The parameters are counts and nothing else (rules 8 and 10). The refusals arrive as a problem's
// parameters, strings like every other; RefusalOf reads each back as a whole number and refuses
// one that is not, which is what keeps a name out of a case's reason.
type Refusal struct {
	Code   string
	Params map[string]int
	At     time.Time
}

// IsZero reports the absence of a reason.
func (r Refusal) IsZero() bool { return r.Code == "" }

// RefusalOf reads a refusal from a problem's code and parameters.
func RefusalOf(code string, params map[string]string, at time.Time) (Refusal, error) {
	if code == "" || at.IsZero() {
		return Refusal{}, shared.Internalf("privacy: a refusal without its code or moment")
	}
	counts := make(map[string]int, len(params))
	for key, raw := range params {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || strconv.Itoa(n) != raw {
			return Refusal{}, shared.Internalf("privacy: the refusal's parameter %q is not a count", key)
		}
		counts[key] = n
	}
	return Refusal{Code: code, Params: counts, At: at}, nil
}

// ParamStrings writes the counts as a problem carries them.
func (r Refusal) ParamStrings() map[string]string {
	out := make(map[string]string, len(r.Params))
	for key, n := range r.Params {
		out[key] = strconv.Itoa(n)
	}
	return out
}
