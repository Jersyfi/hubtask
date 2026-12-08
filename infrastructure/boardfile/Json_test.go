// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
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

// TestAValueIsScannedAsDecodeScansIt holds scan, which reads some values as tokens, to scanning the
// same value by Decode: the same depth, members, kind and refusal, after a member's name or in a
// list, however it is spaced, and the next value read where it starts.
func TestAValueIsScannedAsDecodeScansIt(t *testing.T) {
	deep := strings.Repeat("[", domain.MaxNesting) + strings.Repeat("]", domain.MaxNesting)
	values := []string{`0`, `-1.5e3`, `1e400`, `-1e400`, `true`, `false`, `null`, `"a"`, `""`, `[]`, `{}`, `[ ]`, "{\n\t}", `[1]`, `{"a":[]}`,
		`[[],{}]`, `[[]`, `{]`, `]`, `}`, `tru`, `01`, `-`, `[}`, `{"a"}`, deep, deep[1 : len(deep)-1], `[` + deep + `]`}
	reference := func(j *jsonStream) (scanned, error) {
		var s scanned
		if j.decoder.Decode(&s) != nil {
			return scanned{}, j.malformed()
		}
		if j.depth+s.depth > domain.MaxNesting {
			return scanned{}, domain.ConvertTooDeep()
		}
		return s, nil
	}
	for _, value := range values {
		for _, document := range []string{`{"m":` + value + `,"n":7}`, `{ "m" : ` + value + ` , "n":7}`, `[` + value + `,7]`, `[1, ` + value + ` ,7]`} {
			read := func(scan func(*jsonStream) (scanned, error)) (scanned, string, any) {
				j := newJSONStream(context.Background(), []byte(document), domain.FormatNative)
				if _, err := j.open(json.Delim(document[0])); err != nil {
					t.Fatal(err)
				}
				if document[0] == '{' {
					_, _ = j.decoder.Token()
				} else if strings.HasPrefix(document, "[1") {
					_, _ = j.decoder.Token()
				}
				j.decoder.More()
				s, err := scan(j)
				if err != nil {
					return s, shared.AsError(err).DetailCode, nil
				}
				if document[0] == '{' {
					_, _ = j.decoder.Token()
				}
				next, _ := j.decoder.Token()
				return s, "", next
			}
			got, gotErr, gotNext := read((*jsonStream).scan)
			want, wantErr, wantNext := read(reference)
			if got != want || gotErr != wantErr || gotNext != wantNext {
				t.Errorf("%s: scanned %+v %q then %v; Decode %+v %q then %v", document, got, gotErr, gotNext, want, wantErr, wantNext)
			}
		}
	}
}
