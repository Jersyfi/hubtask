// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package db

import "testing"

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
