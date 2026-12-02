// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
)

// germanWords knows a few of the templates' words in German and nothing in any other language.
type germanWords map[string]string

func (g germanWords) Render(locale, code string, _ map[string]string) string {
	if locale != "de" {
		return code
	}
	for english, german := range g {
		if TemplateWordCode(english) == code {
			return german
		}
	}
	return code
}

var someGerman = germanWords{"Card": "Karte", "To do": "Zu erledigen", "Done": "Erledigt"}

// A Hubtask template is planned in the applying person's account language and stored as that plain
// text; a word no catalogue holds stays as shipped, and the shipped template itself is not touched.
func TestAHubtaskTemplateIsPlannedInTheApplyingPersonsLanguage(t *testing.T) {
	f := newFixture()
	f.desk.Words = someGerman
	german := person
	german.Locale, german.AccountLocale = "de", "de"

	plan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), german, usecase.Input{"key": "kanban_team"})
	document := plan["document"].(map[string]any)
	card := document["types"].(map[string]any)["card"].(map[string]any)
	if card["name"] != "Karte" {
		t.Errorf("the type is named %v, want Karte", card["name"])
	}
	statuses := document["workflows"].(map[string]any)["card"].(map[string]any)["shape"].(map[string]any)["statuses"].([]any)
	names := map[string]any{}
	for _, status := range statuses {
		row := status.(map[string]any)
		names[row["key"].(string)] = row["name"]
	}
	if names["todo"] != "Zu erledigen" || names["done"] != "Erledigt" || names["doing"] != "Doing" {
		t.Errorf("statuses %v, want the known words in German and the rest as shipped", names)
	}

	english := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "kanban_team"})
	if name := english["document"].(map[string]any)["types"].(map[string]any)["card"].(map[string]any)["name"]; name != "Card" {
		t.Errorf("planned without a locale the type is named %v, want Card", name)
	}
	templates, err := bundledTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, template := range templates {
		if template.Key == "kanban_team" && template.Document["types"]["card"]["name"] != "Card" {
			t.Error("planning in German changed the shipped template")
		}
	}
}

// A workspace's own template is its own words: it is never translated.
func TestAWorkspaceTemplateKeepsItsOwnWords(t *testing.T) {
	own := domain.Template{Key: "mine", Origin: domain.OriginWorkspace, Document: domain.Document{
		"types": domain.Section{"card": domain.Block{"name": "Card"}},
	}}
	if got := localizedTemplate(own, someGerman, "de").Document["types"]["card"]["name"]; got != "Card" {
		t.Errorf("a workspace template's word became %v", got)
	}
}

type workspaceIn string

func (w workspaceIn) Find(context.Context) (identity.Workspace, error) {
	return identity.Workspace{Tenant: identity.Tenant{DefaultLocale: string(w)}}, nil
}

// A template's words become the workspace's own names, so a person whose account sets no language
// plans them in the workspace's default, not in the language the browser asked for (i18n-l10n.md §2).
func TestATemplateIsPlannedInTheWorkspacesLanguageWhereTheAccountSetsNone(t *testing.T) {
	f := newFixture()
	f.desk.Words, f.desk.Workspaces = someGerman, workspaceIn("de")
	browsing := person
	browsing.Locale = "en"

	plan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), browsing, usecase.Input{"key": "kanban_team"})
	if name := plan["document"].(map[string]any)["types"].(map[string]any)["card"].(map[string]any)["name"]; name != "Karte" {
		t.Errorf("the type is named %v, want the workspace's Karte", name)
	}
}

// A template's level is planned with its plural in the applying person's language too: a German
// workspace reads its RAID log by a German word (S13's coherence review, finding 27).
func TestATemplatesLevelIsLocalizedWithItsPlural(t *testing.T) {
	shipped := domain.Template{Key: "classic_project", Origin: domain.OriginHubtask, Document: domain.Document{
		"levels": domain.Section{"log_entry": domain.Block{"shape": "TASK", "name": "Log entry", "plural_name": "RAID log"}},
	}}
	level := localizedTemplate(shipped, germanWords{"Log entry": "Logeintrag", "RAID log": "RAID-Log"}, "de").Document["levels"]["log_entry"]
	if level["name"] != "Logeintrag" || level["plural_name"] != "RAID-Log" {
		t.Errorf("the level is planned as %v / %v, want Logeintrag / RAID-Log", level["name"], level["plural_name"])
	}
}
