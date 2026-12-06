// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package locales

import "testing"

// A product's switch says the product's name the navigation, Today and the products band say, so
// a newcomer switching it on knows what appears.
func TestAModuleSwitchSaysItsProductsName(t *testing.T) {
	pairs := [][2]string{
		{"app.products.planning.name", "app.nav.plans"},
		{"app.products.knowledge.name", "app.nav.pages"},
		{"app.products.posts.name", "app.nav.posts"},
		{"app.products.whiteboard.name", "app.nav.whiteboards"},
		{"app.products.service_desk.name", "app.nav.desk"},
		{"app.products.assets.name", "app.nav.assets"},
		{"app.products.time.name", "app.nav.time"},
		{"app.products.goals.name", "app.nav.goals"},
		{"app.products.insight.name", "app.nav.insight"},
		{"app.products.agents.name", "app.nav.agents"},
		{"app.instance.setting.module.workflows", "app.products.workflows.name"},
		{"app.instance.setting.module.planning", "app.products.planning.name"},
		{"app.instance.setting.module.knowledge", "app.products.knowledge.name"},
		{"app.instance.setting.module.posts", "app.products.posts.name"},
		{"app.instance.setting.module.whiteboard", "app.products.whiteboard.name"},
		{"app.instance.setting.module.service_desk", "app.products.service_desk.name"},
		{"app.instance.setting.module.assets", "app.products.assets.name"},
		{"app.instance.setting.module.time", "app.products.time.name"},
		{"app.instance.setting.module.goals", "app.products.goals.name"},
		{"app.instance.setting.module.insight", "app.products.insight.name"},
		{"app.instance.setting.module.agents", "app.products.agents.name"},
	}
	for _, name := range []string{"en.json", "de.json"} {
		messages := catalogue(t, name)
		for _, pair := range pairs {
			if messages[pair[0]] != messages[pair[1]] {
				t.Errorf("%s: %s says %q, the product is %q", name, pair[0], messages[pair[0]], messages[pair[1]])
			}
		}
	}
}
