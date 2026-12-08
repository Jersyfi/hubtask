// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// TestScalarsAreReadAsDecodeReadsThem holds a scalar read as a token to what encoding/json decodes
// into the same place, for every kind of place a reader names and every kind of value.
func TestScalarsAreReadAsDecodeReadsThem(t *testing.T) {
	yes := true
	places := []func() any{
		func() any { s := "kept"; return &s },
		func() any { f := 7.0; return &f },
		func() any { b := true; return &b },
		func() any { p := &yes; return &p },
		func() any { var p *bool; return &p },
		func() any { i := 7; return &i },
	}
	values := []string{`"a"`, `""`, `"\ud800"`, `0`, `1.5`, `-2e3`, `1e400`, `true`, `false`, `null`, `[]`, `{}`, `[1]`}
	for _, place := range places {
		for _, value := range values {
			want, got := place(), place()
			wantErr := json.Unmarshal([]byte(value), want)
			err := newJSONStream(context.Background(), []byte(value), domain.FormatNative).scalar(got)
			if (err != nil) != (wantErr != nil) || err == nil && !reflect.DeepEqual(got, want) {
				t.Errorf("%s into %T: read %v (%v), encoding/json %v (%v)", value, got,
					reflect.ValueOf(got).Elem(), err, reflect.ValueOf(want).Elem(), wantErr)
			}
		}
	}
}
