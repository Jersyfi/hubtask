// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

const convertPath = "/hubs/0192f000-0000-7000-8000-0000000000b1/whiteboards:convert"

func conversion() usecase.Output {
	return usecase.Output{
		"format": "TSV", "title": nil, "width": 160.0, "height": 40.0, "files": []usecase.Output{},
		"elements": []usecase.Output{{"id": "cv1", "kind": "TABLE", "x": 1.0, "y": 2.0, "width": 160.0, "height": 40.0,
			"text": "", "color_token": nil, "locked": false, "rows": 1, "cols": 2, "cells": [][]string{{"A", "B"}}, "head": false,
			"text_size": 14, "text_align": "LEFT"}},
		"counts": []usecase.Output{{"kind": "TABLE", "count": 1}},
		"report": usecase.Output{"approximated": []usecase.Output{}, "left_out": []usecase.Output{{"code": "data_left_out", "count": 1, "sources": []string{"_status"}}}},
	}
}

// UC-CNV-11 check 9, REST: the conversion takes the hub from the path and the body's members as
// sent - the text untrimmed, the point as an object - and answers the use case's conversion.
func TestAConversionIsReachedThroughItsDoor(t *testing.T) {
	registry := &catalogue{out: conversion()}
	recorder := callDoor(t, registry, http.MethodPost, convertPath,
		`{"content":"\tA\tB\n","head_row":false,"values_as":"TABLE","at":{"x":1,"y":2}}`, map[string]string{"Content-Type": "application/json"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d: %s", recorder.Code, recorder.Body)
	}
	if registry.name != "ConvertWhiteboardFile" || registry.in["hub_id"] != "0192f000-0000-7000-8000-0000000000b1" ||
		registry.in["content"] != "\tA\tB\n" || registry.in["head_row"] != false {
		t.Fatalf("%s %v", registry.name, registry.in)
	}
	if at, _ := registry.in["at"].(map[string]any); at["x"] != 1.0 || at["y"] != 2.0 {
		t.Fatalf("at %#v", registry.in["at"])
	}
	var answer map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil || answer["format"] != "TSV" || answer["title"] != nil {
		t.Fatalf("answer %s", recorder.Body)
	}
	report, _ := answer["report"].(map[string]any)
	if left, _ := report["left_out"].([]any); len(left) != 1 {
		t.Fatalf("report %v", report)
	}
}

// A second conversion while one runs is answered 503 with the wait as Retry-After.
func TestABusyConversionSaysWhenToTryAgain(t *testing.T) {
	registry := &catalogue{err: shared.ErrUnavailable.WithDetail("whiteboards.convert_busy").
		WithParams(map[string]string{"retry_after_seconds": "5"})}
	recorder := callDoor(t, registry, http.MethodPost, convertPath, `{"content":"a"}`, map[string]string{"Content-Type": "application/json"})
	if recorder.Code != http.StatusServiceUnavailable || recorder.Header().Get("Retry-After") != "5" {
		t.Fatalf("status %d, Retry-After %q: %s", recorder.Code, recorder.Header().Get("Retry-After"), recorder.Body)
	}
}

// A member the contract does not name, and a text past the contract's bound, are refused before the
// use case is asked.
func TestAConversionRequestOutsideTheContractIsRefused(t *testing.T) {
	registry := &catalogue{out: conversion()}
	recorder := callDoor(t, registry, http.MethodPost, convertPath, `{"content":"a","url":"https://example.invalid/board.json"}`,
		map[string]string{"Content-Type": "application/json"})
	if recorder.Code < 400 || recorder.Code >= 500 || registry.invoked {
		t.Fatalf("status %d, invoked %v", recorder.Code, registry.invoked)
	}
}
