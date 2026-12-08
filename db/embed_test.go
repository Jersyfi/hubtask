// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package db

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The release gate reads its number from the one file that brought the levels; a second file of
// that name, or none, would hold the gate to the wrong migration.
func TestExactlyOneMigrationBringsTheLevels(t *testing.T) {
	number, err := LevelsMigration()
	if err != nil {
		t.Fatal(err)
	}
	if number < 451 {
		t.Errorf("the levels' migration is %d; it cannot come before 0451", number)
	}
}

// A shipped template that names levels waits for the same floor the level writes wait for: were
// 0451 renumbered by a migration merged before it, a template still asking for 451 would be offered
// while every level write it carries is refused.
func TestEveryShippedTemplateWaitsForTheLevelsMigration(t *testing.T) {
	number, err := LevelsMigration()
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("../core/application/service/config/shipped/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no shipped templates found (%v)", err)
	}
	waiting := 0
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var template struct {
			RequiresFloor *int64 `json:"requires_floor"`
		}
		if err := json.Unmarshal(raw, &template); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if template.RequiresFloor == nil {
			continue
		}
		waiting++
		if *template.RequiresFloor != number {
			t.Errorf("%s requires the floor %d; the levels' migration is %d", filepath.Base(file), *template.RequiresFloor, number)
		}
	}
	if waiting == 0 {
		t.Error("no shipped template requires a floor; the reworked ones wait for the levels")
	}
}
