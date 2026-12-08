// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"maps"
	"slices"
	"sort"

	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
)

// newestBundled answers each shipped template's newest version: the one a workspace past the
// release gate takes. The versions under shipped/previous/ are the ones before it.
func newestBundled() ([]domain.Template, error) {
	templates, err := bundledTemplates()
	if err != nil {
		return nil, err
	}
	newest := map[string]domain.Template{}
	for _, t := range templates {
		if held, seen := newest[t.Key]; !seen || t.Version > held.Version {
			newest[t.Key] = t
		}
	}
	out := slices.Collect(maps.Values(newest))
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

// preGateBundled is the set offered while the release gate is closed: per key the newest version
// that needs no floor.
func preGateBundled() ([]domain.Template, error) {
	templates, err := bundledTemplates()
	if err != nil {
		return nil, err
	}
	offered := map[string]domain.Template{}
	for _, t := range templates {
		if held, seen := offered[t.Key]; t.RequiresFloor == 0 && (!seen || t.Version > held.Version) {
			offered[t.Key] = t
		}
	}
	out := slices.Collect(maps.Values(offered))
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

// switchedOn answers the products a template switches on in any of its parts, with the options
// each part sets.
func switchedOn(template domain.Template) map[string]map[string]any {
	on := map[string]map[string]any{}
	for _, part := range []domain.Document{template.Document, template.Hub, template.Collection} {
		for module, block := range part[sectionModules] {
			if text(block[switchAttribute]) != "ON" {
				continue
			}
			if on[module] == nil {
				on[module] = map[string]any{}
			}
			options, _ := block[optionsAttribute].(map[string]any)
			maps.Copy(on[module], options)
		}
	}
	return on
}
