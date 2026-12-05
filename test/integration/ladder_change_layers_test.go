// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// layerLadderFixture is a workspace of its own - a ladder change at the workspace reaches every
// collection, and the shared tenants hold more than the fan-out's ceiling - with an own level
// "epic", a hub and one collection following it, two epics standing alone (the first with a task
// below) and a task of its own.
type layerLadderFixture struct {
	tenant, author, hub, collection shared.ID
	epic                            string
	epicA, epicB, task, taskUnderA  shared.ID
}

func seedLayerLadderFixture(ctx context.Context, t *testing.T) layerLadderFixture {
	t.Helper()
	var f layerLadderFixture
	f.tenant, f.author = seedOwnTenant(ctx, t)
	if _, err := adminPool(ctx, t).Exec(ctx, `INSERT INTO membership (id, tenant_id, account_id, scope_type, role)
		VALUES ($1, $2, $3, 'TENANT', 'ADMIN')`, freshID(t).String(), f.tenant.String(), f.author.String()); err != nil {
		t.Fatalf("seeding the administrator: %v", err)
	}
	f.hub, f.collection = freshID(t), freshID(t)
	id := freshID(t)
	f.epic = "epic_" + strings.ReplaceAll(id.String(), "-", "")[20:]
	f.epicA, f.epicB, f.task, f.taskUnderA = freshID(t), freshID(t), freshID(t), freshID(t)
	if err := write(ctx, t, f.tenant, func(ctx context.Context) error {
		levels := postgres.NewLevelRepository()
		system := domain.SystemLevels()
		for i := range system {
			system[i].ID = freshID(t)
		}
		if err := levels.InsertSystemLevels(ctx, system, time.Now().UTC()); err != nil {
			return err
		}
		if err := levels.Insert(ctx, domain.LevelDefinition{
			ID: id, TenantID: f.tenant, Key: f.epic, Name: "Epic", PluralName: "Epics", Icon: "task",
			Shape: domain.ItemTask, Rank: "Z0", Children: []string{"task"}, Standalone: true, CreatedAt: time.Now().UTC(),
		}); err != nil {
			return err
		}
		if _, err := containerRepo().Insert(ctx, containerIn(f.tenant, f.author, f.hub, freshName(t), "a0")); err != nil {
			return err
		}
		collection := containerIn(f.tenant, f.author, f.collection, freshName(t), "a0")
		collection.Type, collection.ParentID = domain.ContainerCollection, f.hub
		if _, err := containerRepo().Insert(ctx, collection); err != nil {
			return err
		}
		epicA := taskIn(f.tenant, f.author, f.collection, f.epicA, freshName(t), "a0")
		epicA.Level = f.epic
		epicB := taskIn(f.tenant, f.author, f.collection, f.epicB, freshName(t), "a1")
		epicB.Level = f.epic
		task := taskIn(f.tenant, f.author, f.collection, f.task, freshName(t), "a2")
		under := taskIn(f.tenant, f.author, f.collection, f.taskUnderA, freshName(t), "a0")
		under.ParentID, under.Path, under.Depth = f.epicA, epicA.ChildPath(f.taskUnderA), 2
		for _, item := range []domain.WorkItem{epicA, epicB, task, under} {
			if _, err := itemRepo().Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding the workspace: %v", err)
	}
	return f
}

// relevelOf reads a preview's relevel lines.
func relevelOf(t *testing.T, body []byte) []map[string]any {
	t.Helper()
	var preview struct {
		Relevel []map[string]any `json:"relevel"`
	}
	if err := json.Unmarshal(body, &preview); err != nil {
		t.Fatalf("reading the preview: %v", err)
	}
	return preview.Relevel
}

// ladderChangeAtLayer runs UC-WRK-47 check 6 at one layer, path being its structure write: the
// epic ladder put on it, the preview's counts for Hide and Move to, Hide keeping the epics, and
// Move to taking them to the task in the write with their announcements.
func ladderChangeAtLayer(ctx context.Context, t *testing.T, f layerLadderFixture, path string) {
	t.Helper()
	registry, _ := ladderChangeCatalogue(ctx, t, 0, 0)
	actor := structureActor(f.tenant, f.author)
	actor.Scopes = append(actor.Scopes, "workspace:manage")
	if answer := overRESTAs(ctx, t, registry, actor, http.MethodPatch, path, boardOnEpic(f.epic)); answer.Code != http.StatusOK {
		t.Fatalf("putting the epic on the ladder answered %d: %s", answer.Code, answer.Body)
	}

	for removed, to := range map[string]any{`{"` + f.epic + `":"HIDE"}`: nil, `{"` + f.epic + `":"task"}`: "task"} {
		answer := overRESTAs(ctx, t, registry, actor, http.MethodPost, path+":preview", withoutTheEpic(1, removed))
		if answer.Code != http.StatusOK {
			t.Fatalf("the preview with %s answered %d: %s", removed, answer.Code, answer.Body)
		}
		lines := relevelOf(t, answer.Body.Bytes())
		if len(lines) != 1 || lines[0]["from"] != f.epic || lines[0]["to"] != to ||
			lines[0]["entries"] != float64(2) || lines[0]["children"] != float64(1) {
			t.Errorf("with %s the preview says %v, want the epic's 2 entries, 1 with children, to %v", removed, lines, to)
		}
	}

	answer := overRESTAs(ctx, t, registry, actor, http.MethodPatch, path, withoutTheEpic(1, `{"`+f.epic+`":"HIDE"}`))
	if answer.Code != http.StatusOK {
		t.Fatalf("hiding answered %d: %s", answer.Code, answer.Body)
	}
	for _, id := range []shared.ID{f.epicA, f.epicB} {
		if got := readEntry(ctx, t, f.tenant, id); got.EffectiveLevel() != f.epic || got.Version != 1 {
			t.Errorf("the hidden epic %s stands on %q at version %d", id, got.EffectiveLevel(), got.Version)
		}
	}

	if answer := overRESTAs(ctx, t, registry, actor, http.MethodPatch, path, boardOnEpic(f.epic)); answer.Code != http.StatusOK {
		t.Fatalf("putting the epic back answered %d: %s", answer.Code, answer.Body)
	}
	answer = overRESTAs(ctx, t, registry, actor, http.MethodPatch, path, withoutTheEpic(1, `{"`+f.epic+`":"task"}`))
	if answer.Code != http.StatusOK {
		t.Fatalf("moving answered %d: %s", answer.Code, answer.Body)
	}
	for _, id := range []shared.ID{f.epicA, f.epicB} {
		got := readEntry(ctx, t, f.tenant, id)
		if got.Level != "" || got.EffectiveLevel() != "task" || got.Version != 2 {
			t.Errorf("the epic %s stands on %q at version %d, want the task at 2", id, got.EffectiveLevel(), got.Version)
		}
		if n := countIn(ctx, t, `SELECT count(*) FROM activity_entry WHERE item_id = $1 AND verb = 'item.level_changed'`, id); n != 1 {
			t.Errorf("%s wrote %d steps of its history, want 1", id, n)
		}
	}
	for _, id := range []shared.ID{f.task, f.taskUnderA} {
		if got := readEntry(ctx, t, f.tenant, id); got.Version != 1 {
			t.Errorf("the task %s was written: version %d", id, got.Version)
		}
	}
}

// UC-WRK-47 check 6 at the workspace: its ladder reaches the collection through the hub.
func TestAWorkspacesLadderChangeHidesOrMovesARemovedLevelsEntries(t *testing.T) {
	ctx := context.Background()
	ladderChangeAtLayer(ctx, t, seedLayerLadderFixture(ctx, t), "/tenant/structure")
}

// UC-WRK-47 check 6 at a hub: its ladder reaches the collection that follows it.
func TestAHubsLadderChangeHidesOrMovesARemovedLevelsEntries(t *testing.T) {
	ctx := context.Background()
	f := seedLayerLadderFixture(ctx, t)
	ladderChangeAtLayer(ctx, t, f, "/containers/"+f.hub.String()+"/structure")
}
