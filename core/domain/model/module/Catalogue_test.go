// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package module_test

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/setting"
)

// catalogueRow is one option of the specification's catalogue ("levels", application §3.1).
type catalogueRow struct {
	module   module.Key
	key      string
	standard bool
	// collection is the row's mark; markLater is a mark the catalogue gains with the hub's
	// document's collection section (choice 195).
	collection, markLater bool
	needs                 []module.OptionRef
	flag                  setting.Key
	// hubAlone marks a flag each hub decides alone, as before it became an option (choice 248).
	hubAlone bool
	// joins is the package the row joins the catalogue with; empty for a row in it now.
	joins string
}

// catalogueRows is application §3.1, row by row, in its order.
var catalogueRows = []catalogueRow{
	{module: module.Workflows, key: "types_forms", standard: true, collection: true, markLater: true},
	{module: module.Workflows, key: "approvals", collection: true, joins: "P5"},
	{module: module.Workflows, key: "own_levels"},
	{module: module.Planning, key: "estimates", collection: true, markLater: true},
	{module: module.Planning, key: "sprints", collection: true, markLater: true, needs: []module.OptionRef{module.Estimates}},
	{module: module.Planning, key: "releases"},
	{module: module.Planning, key: "baselines"},
	{module: module.Knowledge, key: "comments", standard: true},
	{module: module.Knowledge, key: "drafts", flag: "knowledge.drafts", hubAlone: true},
	{module: module.Knowledge, key: "public_links", flag: "knowledge.public_links", joins: "P5"},
	{module: module.Knowledge, key: "translations"},
	{module: module.Knowledge, key: "help_articles", needs: []module.OptionRef{{Module: module.ServiceDesk}}, joins: "P5"},
	{module: module.Whiteboard, key: "comments", standard: true},
	{module: module.Whiteboard, key: "sessions", joins: "P6"},
	{module: module.ServiceDesk, key: "promises", standard: true},
	{module: module.ServiceDesk, key: "reply_templates", standard: true},
	{module: module.ServiceDesk, key: "satisfaction", standard: true},
	{module: module.ServiceDesk, key: "public_forms", flag: "servicedesk.public_forms"},
	{module: module.ServiceDesk, key: "organisations"},
	{module: module.Assets, key: "discovery"},
	{module: module.Assets, key: "attestation"},
	{module: module.Assets, key: "register"},
	{module: module.Assets, key: "software"},
	{module: module.Time, key: "timesheets"},
	{module: module.Time, key: "capacity"},
	{module: module.Time, key: "rates_budgets"},
	{module: module.Goals, key: "portfolios", standard: true},
	{module: module.Goals, key: "public_roadmaps", flag: "goals.public_roadmaps", needs: []module.OptionRef{module.Portfolios}},
	{module: module.Agents, key: "approve_every_act", standard: true, joins: "P6"},
}

func (r catalogueRow) option() module.Option {
	return module.Option{
		Module: r.module, Key: r.key, Standard: r.standard, Collection: r.collection && !r.markLater,
		Needs: r.needs, FlagKey: r.flag, HubAlone: r.hubAlone,
	}
}

// The catalogue is application §3.1: every row in it now as the table states it, in the table's
// order, and a row that joins later absent until its package adds it, and then held here too
// (choice 172). A flag option is never in the standard set.
func TestTheCatalogueIsTheSpecificationsTable(t *testing.T) {
	var want []module.Option
	for _, row := range catalogueRows {
		if row.flag != "" && row.standard {
			t.Errorf("%s.%s: a flag option in the standard set", row.module, row.key)
		}
		if row.joins == "" {
			want = append(want, row.option())
		}
	}
	got := module.Options()
	if len(got) != len(want) {
		t.Fatalf("the catalogue holds %d options, the table %d now", len(got), len(want))
	}
	for i := range want {
		if !optionEqual(got[i], want[i]) {
			t.Errorf("option %d is %+v, want %+v", i, got[i], want[i])
		}
	}
}

func optionEqual(a, b module.Option) bool {
	return a.Module == b.Module && a.Key == b.Key && a.Standard == b.Standard && a.Collection == b.Collection &&
		slices.Equal(a.Needs, b.Needs) && a.FlagKey == b.FlagKey && a.HubAlone == b.HubAlone
}

// Migration 0460 writes every option that is no flag ON where its product is stored on, except
// the two it writes by rules of their own (help articles where the desk is on beside the Wiki,
// every act approved AVAILABLE at the workspace): its list is the table's (data §6.1).
func TestTheBackfillsOptionsAreTheCatalogues(t *testing.T) {
	sql, err := os.ReadFile("../../../../db/migrations/0460_module_options_backfill.sql")
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	for _, m := range regexp.MustCompile(`\('(module\.[a-z_]+)', '(module\.[a-z_]+\.[a-z_]+)'\)`).FindAllStringSubmatch(string(sql), -1) {
		listed = append(listed, m[1]+" "+m[2])
	}
	var want []string
	for _, row := range catalogueRows {
		option := module.Option{Module: row.module, Key: row.key, FlagKey: row.flag}
		if option.IsFlag() || row.key == "help_articles" || row.key == "approve_every_act" {
			continue
		}
		want = append(want, string(row.module.SettingKey())+" "+string(option.SettingKey()))
	}
	if !slices.Equal(listed, want) {
		t.Errorf("0460 lists %v, the table %v", listed, want)
	}
}
