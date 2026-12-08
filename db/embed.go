// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package db carries the migrations into the binary.
//
// The alternative would be to ship the .sql files beside the image and hope the two versions match.
// They would not: a pod running one release with the migrations of another is exactly the schema
// drift that /readyz is supposed to catch, and it is cheaper to make it impossible than to detect
// it (ADR-0003, deployment.md §5).
//
// Only the migrations are embedded. db/queries is sqlc's input and exists at build time, not at
// run time, and db/schema.sql is a reference for readers.
package db

import (
	"embed"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Migrations is db/migrations, in the order goose applies them.
//
//go:embed migrations/*.sql
var Migrations embed.FS

// UpgradeFrom is the oldest newest-migration a database may have for this build to migrate it: the
// newest migration of the previous major's first release, set when a major is tagged
// (versioning-release.md §5, §7). A database further behind is two majors back and goes through
// the intermediate release first. Zero while no major has been released.
const UpgradeFrom int64 = 0

// Versions answers the version of every embedded migration, ascending - the set a database must
// hold all of before this binary may serve against it (deployment.md §5). The set rather than the
// highest, because migrations are applied out of order.
func Versions() []int64 {
	entries, err := Migrations.ReadDir("migrations")
	if err != nil {
		return nil
	}
	versions := make([]int64, 0, len(entries))
	for _, entry := range entries {
		number, _, found := strings.Cut(entry.Name(), "_")
		if !found {
			continue
		}
		if version, err := strconv.ParseInt(number, 10, 64); err == nil {
			versions = append(versions, version)
		}
	}
	sort.Slice(versions, func(i, j int) bool { return versions[i] < versions[j] })
	return versions
}

// releaseGateFile names the migration that brought the levels (UC-WRK-47): a write an older binary
// cannot read right waits until the schema's compatibility floor reaches its number.
var releaseGateFile = regexp.MustCompile(`^([0-9]{4})_level\.sql$`)

// LevelsMigration answers the number of the one embedded migration named `<n>_level.sql`, the
// release gate of the levels (specification "levels", data §7). Its number is read from the file
// name, so a migration merged before it on main moves it without a code change.
func LevelsMigration() (int64, error) {
	entries, err := Migrations.ReadDir("migrations")
	if err != nil {
		return 0, fmt.Errorf("reading the embedded migrations: %w", err)
	}
	var found []int64
	for _, entry := range entries {
		match := releaseGateFile.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		number, err := strconv.ParseInt(match[1], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("reading %s: %w", entry.Name(), err)
		}
		found = append(found, number)
	}
	if len(found) != 1 {
		return 0, fmt.Errorf("%d embedded migrations are named <n>_level.sql; exactly one is", len(found))
	}
	return found[0], nil
}
