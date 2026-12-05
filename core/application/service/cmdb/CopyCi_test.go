// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package cmdb

import (
	"context"
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// An object's copy is a new object of its type in its hub, made by hand as createCi makes one:
// the attributes no identifier rule names come along, the identifying ones and the relations do
// not (contract §8), so the copy is no duplicate of the original.
func TestAnObjectIsCopiedWithoutItsIdentifiersOrRelations(t *testing.T) {
	f := newFixture()
	source, err := call(t, CreateCi{f.inv}.Descriptor(), as(anna), usecase.Input{
		"hub_id": hub.String(), "class": "server", "name": "web1",
		"attributes": map[string]any{"model": "R740", "manufacturer": "Dell", "serial_number": "S1", "hostname": "web1", "domain": "example.org"},
	})
	if err != nil {
		t.Fatal(err)
	}
	other, err := call(t, CreateCi{f.inv}.Descriptor(), as(anna), usecase.Input{"hub_id": hub.String(), "class": "server", "name": "db1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := call(t, RelateCis{f.inv}.Descriptor(), as(anna), usecase.Input{"source_ci_id": source["id"], "target_ci_id": other["id"], "type": "depends_on"}); err != nil {
		t.Fatal(err)
	}

	copied, err := call(t, CopyCi{f.inv}.Descriptor(), as(anna), usecase.Input{"ci_id": source["id"]})
	if err != nil {
		t.Fatalf("copying: %v", err)
	}
	if copied["id"] == source["id"] || copied["hub_id"] != hub.String() || copied["class"] != "server" || copied["name"] != "web1" {
		t.Fatalf("copy = %v", copied)
	}
	attrs := copied["attributes"].(map[string]any)
	if attrs["model"] != "R740" || len(attrs) != 1 {
		t.Errorf("the copy's attributes = %v, want only the one no identifier rule names", attrs)
	}
	relations, err := f.m.RelationsOf(context.Background(), shared.MustParseID(copied["id"].(string)))
	if err != nil || len(relations) != 0 {
		t.Errorf("the copy's relations = %v %v, want none", relations, err)
	}

	named, err := call(t, CopyCi{f.inv}.Descriptor(), as(anna), usecase.Input{"ci_id": source["id"], "name": "web2"})
	if err != nil || named["name"] != "web2" {
		t.Errorf("a named copy = %v %v", named, err)
	}
}

// A copy needs the original's read and what making an object needs at its hub.
func TestAnObjectOfAHubOutOfReachIsNotCopied(t *testing.T) {
	f := newFixture()
	secret, err := call(t, CreateCi{f.inv}.Descriptor(), as(anna), usecase.Input{"hub_id": private.String(), "class": "server", "name": "vault"})
	if err != nil {
		t.Fatal(err)
	}
	before := len(f.m.cis)
	if _, err := call(t, CopyCi{f.inv}.Descriptor(), as(bert), usecase.Input{"ci_id": secret["id"]}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("Bert copied an object of the private hub: %v", err)
	}
	if len(f.m.cis) != before {
		t.Error("a refused copy made an object")
	}
}
