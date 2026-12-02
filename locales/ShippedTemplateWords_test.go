// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package locales_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/config"
	"github.com/Jersyfi/hubtask/infrastructure/i18n"
)

// Every word a shipped template writes - the names of its types, fields, options, statuses,
// steps, roles, views and rules, its samples' and pages' titles, its pages' and replies' bodies -
// has its code in each catalogue, so a German workspace taking a template gets German words
// (user-experience.md §4). The English catalogue renders each exactly as shipped, and a reply's
// {{placeholders}} survive the rendering in every language.
func TestEveryShippedTemplateWordHasItsWordsInEachCatalogue(t *testing.T) {
	files, err := filepath.Glob("../core/application/service/config/shipped/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no shipped template found: %v", err)
	}
	renderer, err := i18n.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("de.json")
	if err != nil {
		t.Fatal(err)
	}
	var german map[string]string
	if err := json.Unmarshal(raw, &german); err != nil {
		t.Fatal(err)
	}
	words := 0
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var template map[string]any
		if err := json.Unmarshal(raw, &template); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		delete(template, "key")
		for _, text := range templateWords(template) {
			words++
			code := config.TemplateWordCode(text)
			if said := renderer.Render("en", code, nil); said != text {
				t.Errorf("%s: en renders %s as %q, want the shipped %q", filepath.Base(file), code, said, text)
			}
			said := renderer.Render("de", code, nil)
			if german[code] == "" {
				t.Errorf("%s: de has no word for %q (%s)", filepath.Base(file), text, code)
			}
			if strings.Count(said, "{{") != strings.Count(text, "{{") {
				t.Errorf("%s: de renders %s with other placeholders: %q", filepath.Base(file), code, said)
			}
		}
	}
	if words < 600 {
		t.Errorf("%d words read, the walk no longer finds the templates' names", words)
	}
}

// templateWords are the strings under name, plural_name, title and body, at any depth.
func templateWords(value any) []string {
	var out []string
	switch typed := value.(type) {
	case map[string]any:
		for key, inner := range typed {
			if text, ok := inner.(string); ok && (key == "name" || key == "plural_name" || key == "title" || key == "body") && text != "" {
				out = append(out, text)
				continue
			}
			out = append(out, templateWords(inner)...)
		}
	case []any:
		for _, inner := range typed {
			out = append(out, templateWords(inner)...)
		}
	}
	return out
}

// A shipped ladder that names a level for its place gives that name's plural too, so a child
// section and a group's count read it (#s7 *Sub-tasks*), in German as in English: Scrum's sub-task
// is a *Teilaufgabe*, several are *Teilaufgaben*.
func TestEveryShippedRungThatNamesItsLevelGivesItsPlural(t *testing.T) {
	files, err := filepath.Glob("../core/application/service/config/shipped/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no shipped template found: %v", err)
	}
	renderer, err := i18n.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	named := 0
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var template struct {
			Hub struct {
				Structure struct {
					Ladder struct {
						Value []struct {
							Key        string `json:"key"`
							Name       string `json:"name"`
							PluralName string `json:"plural_name"`
						} `json:"value"`
					} `json:"ladder"`
				} `json:"structure"`
			} `json:"hub"`
		}
		if err := json.Unmarshal(raw, &template); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for _, rung := range template.Hub.Structure.Ladder.Value {
			if rung.Name == "" {
				continue
			}
			named++
			if rung.PluralName == "" || rung.PluralName == rung.Name {
				t.Errorf("%s: the rung %s names its level %q without a plural", filepath.Base(file), rung.Key, rung.Name)
			}
			if filepath.Base(file) == "scrum_team.json" && rung.Key == "work_package" {
				if said := renderer.Render("de", config.TemplateWordCode(rung.PluralName), nil); said != "Teilaufgaben" {
					t.Errorf("Scrum's sub-tasks read %q in German", said)
				}
			}
		}
	}
	if named == 0 {
		t.Error("no shipped ladder names a level; the walk no longer finds them")
	}
}
