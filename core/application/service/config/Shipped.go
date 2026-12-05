// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"sync"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
	workmodel "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// shippedAt is the day this build's version of Hubtask's own templates was written: a template of
// the HUBTASK origin changes with a release, never at run time.
var shippedAt = time.Date(2026, 10, 29, 0, 0, 0, 0, time.UTC)

// The key a preset's template carries by origin (configuration.md §6): Hubtask's by
// its own key, a saved one by its identifier. A workspace template may take none of them.
const (
	installationPrefix = "installation_"
	workspacePrefix    = "preset_"
	ownPrefix          = "own_"
)

// presetTemplates is every preset the reader may start from as a template bundling only the
// structure part, read through ListPresets so it offers what the presets screen offers - held to
// the installation's bound, a person's own to that person alone - and none is lost (configuration.md
// §6). Hubtask's carry their key as the name, which a client names in the reader's language
// (rule 8).
//
// Hubtask's document templates follow them (bundledTemplates): offered to every reader who may
// read the templates at all, a preset withheld or not.
func (d Desk) presetTemplates(ctx context.Context, actor appshared.ActorContext) ([]domain.Template, error) {
	bundled, err := bundledTemplates()
	if err != nil {
		return nil, err
	}
	answer, err := d.Catalogue.Invoke(ctx, work.ListPresetsName, actor, nil)
	if err != nil {
		if withheld(err) {
			return bundled, nil
		}
		return nil, err
	}
	normal, err := normalise(map[string]any(answer))
	if err != nil {
		return nil, err
	}
	rows, _ := normal.(map[string]any)["data"].([]any)
	out := make([]domain.Template, 0, len(rows))
	for _, raw := range rows {
		row, _ := raw.(map[string]any)
		template, ok := presetTemplate(row)
		if ok {
			out = append(out, template)
		}
	}
	return append(out, bundled...), nil
}

// shipped holds Hubtask's document templates, one file each: a template of the HUBTASK origin is
// the release's, read once (configuration.md §7). Its words are written in English and planned in
// the applying person's language (TemplateWords.go); the workspace stores them as its own text and
// renames them at will. A reworked one names the migration it needs (requires_floor) and keeps
// its version from before under shipped/previous/, offered until the release gate opens.
//
//go:embed shipped
var shipped embed.FS

var bundled = sync.OnceValues(func() ([]domain.Template, error) { return loadShipped(shipped) })

// loadShipped reads every template file of shipped/ and of shipped/previous/, which may be absent.
func loadShipped(files fs.FS) ([]domain.Template, error) {
	var out []domain.Template
	for _, dir := range []string{"shipped", "shipped/previous"} {
		entries, err := fs.ReadDir(files, dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			raw, err := fs.ReadFile(files, dir+"/"+entry.Name())
			if err != nil {
				return nil, err
			}
			template, err := shippedTemplate(raw)
			if err != nil {
				return nil, err
			}
			out = append(out, template)
		}
	}
	return out, nil
}

// shippedTemplate reads one template file.
func shippedTemplate(raw []byte) (domain.Template, error) {
	var file struct {
		Key           string         `json:"key"`
		Version       int            `json:"version"`
		RequiresFloor int            `json:"requires_floor"`
		Document      map[string]any `json:"document"`
		Hub           map[string]any `json:"hub"`
		// Collection is the part a collection takes, its blocks keyed without a handle.
		Collection map[string]any `json:"collection"`
		Questions  []struct {
			Key      string   `json:"key"`
			Kind     string   `json:"kind"`
			Required bool     `json:"required"`
			Default  string   `json:"default"`
			Options  []string `json:"options"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return domain.Template{}, err
	}
	template := domain.Template{
		Key: file.Key, Version: file.Version, Name: file.Key, Origin: domain.OriginHubtask,
		Document: shippedDocument(file.Document), CreatedAt: shippedAt, RequiresFloor: file.RequiresFloor,
	}
	if file.Hub != nil {
		template.Hub = shippedDocument(file.Hub)
	}
	if file.Collection != nil {
		template.Collection = shippedDocument(file.Collection)
	}
	for _, q := range file.Questions {
		template.Questions = append(template.Questions, domain.Question{
			Key: q.Key, Kind: domain.QuestionKind(q.Kind), Required: q.Required, Default: q.Default, Options: q.Options,
		})
	}
	if err := domain.ValidQuestions(template.Questions); err != nil {
		return domain.Template{}, err
	}
	return template, nil
}

func shippedDocument(raw map[string]any) domain.Document {
	document := domain.Document{}
	for name, rawSection := range raw {
		section := domain.Section{}
		blocks, _ := rawSection.(map[string]any)
		for key, rawBlock := range blocks {
			block, _ := rawBlock.(map[string]any)
			section[key] = domain.Block(block)
		}
		document[name] = section
	}
	return document
}

// bundledTemplates answers Hubtask's document templates.
func bundledTemplates() ([]domain.Template, error) { return bundled() }

func presetTemplate(row map[string]any) (domain.Template, bool) {
	structure := domain.Section{}
	settings, _ := row["settings"].(map[string]any)
	for setting, value := range settings {
		// The ladder answered beside the levels and the board's mark are no settings: a block of
		// either is refused when the template is taken (config.key_unknown).
		if _, err := workmodel.ParseStructureSetting(setting); err != nil {
			continue
		}
		structure[setting] = domain.Block{settingValueField: value}
	}
	template := domain.Template{Version: 1, Document: domain.Document{sectionStructure: structure}, CreatedAt: shippedAt}
	if version, ok := row["version"].(float64); ok && version >= 1 {
		template.Version = int(version)
	}
	id := strings.ReplaceAll(text(row["id"]), "-", "")
	switch workmodel.PresetOrigin(text(row["origin"])) {
	case workmodel.PresetOriginHubtask:
		template.Key, template.Origin = strings.ToLower(text(row["key"])), domain.OriginHubtask
		template.Name = template.Key
	case workmodel.PresetOriginInstallation:
		template.Key, template.Origin, template.Name = installationPrefix+id, domain.OriginInstallation, text(row["name"])
	case workmodel.PresetOriginWorkspace:
		template.Key, template.Origin, template.Name = workspacePrefix+id, domain.OriginWorkspace, text(row["name"])
	case workmodel.PresetOriginOwn:
		template.Key, template.Origin, template.Name = ownPrefix+id, domain.OriginOwn, text(row["name"])
	default:
		return domain.Template{}, false
	}
	return template, domain.ValidKey(template.Key)
}

// presetTemplateOf answers one preset's template by key, at a version the preset is at.
func (d Desk) presetTemplateOf(ctx context.Context, actor appshared.ActorContext, key string, version int) (domain.Template, bool, error) {
	templates, err := d.presetTemplates(ctx, actor)
	if err != nil {
		return domain.Template{}, false, err
	}
	for _, t := range templates {
		if t.Key == key && (version == 0 || version == t.Version) {
			return t, true, nil
		}
	}
	return domain.Template{}, false, nil
}

// reservedKey reports whether a key is one a preset's template carries: Hubtask's four, or one
// of the prefixes a saved preset's template is named by.
func reservedKey(key string) bool {
	for _, preset := range workmodel.BuiltInPresets() {
		if key == strings.ToLower(string(preset.Key)) {
			return true
		}
	}
	if templates, err := bundledTemplates(); err == nil {
		for _, template := range templates {
			if key == template.Key {
				return true
			}
		}
	}
	for _, prefix := range []string{installationPrefix, workspacePrefix, ownPrefix} {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}
