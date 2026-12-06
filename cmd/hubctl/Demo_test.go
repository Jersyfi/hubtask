// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// showcaseInstallation answers the showcase's calls as an installation would in shape: every
// create an identifier and a version, the marks kept and listed back.
type showcaseInstallation struct {
	mu      sync.Mutex
	server  *httptest.Server
	next    int
	marks   map[string]map[string]any
	creates []string
	removed int
	periods []any
	bodies  []showcaseWrite
	// cis is what the hub's inventory lists; changes are the PUTs and PATCHes the showcase sent.
	cis     []any
	changes []showcaseWrite
	// plans are the template plans the showcase asked for, in order.
	plans []showcaseWrite
	// people are the workspace's members by name; present refuses a POST to a path with the
	// conflict detail an installation answers for what an earlier run wrote.
	people  map[string]string
	present map[string]string
	// deletes are the DELETEs the showcase sent, in order.
	deletes []string
}

// showcaseWrite is one create the showcase sent, with its body.
type showcaseWrite struct {
	path string
	body map[string]any
	// id is what the installation answered the write with.
	id string
}

const showcaseSelf = "0190a000-0000-7000-8000-00000000aaaa"
const showcaseSprint = "0190a000-0000-7000-8000-00000000bbbb"
const showcaseMacro = "0190a000-0000-7000-8000-00000000cccc"

// showcaseKnowledge is the knowledge base page the desk's template brought.
const showcaseKnowledge = "0190a000-0000-7000-8000-00000000dddd"

func serveShowcase(t *testing.T) *showcaseInstallation {
	t.Helper()
	s := &showcaseInstallation{marks: map[string]map[string]any{}}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		raw, _ := io.ReadAll(r.Body)
		path := strings.TrimPrefix(r.URL.Path, "/api/v1")
		w.Header().Set("Content-Type", "application/json")
		answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		switch {
		case r.Method == http.MethodGet && path == "/tenant":
			answer(map[string]any{"slug": "nordlicht", "display_name": "Nordlicht"})
		case r.Method == http.MethodGet && path == "/tenant/samples":
			rows := []any{}
			for _, m := range s.marks {
				rows = append(rows, m)
			}
			answer(map[string]any{"samples": rows})
		case r.Method == http.MethodPost && path == "/tenant/samples":
			var mark map[string]any
			_ = json.Unmarshal(raw, &mark)
			s.marks[mark["key"].(string)] = mark
			w.WriteHeader(http.StatusCreated)
			answer(mark)
		case r.Method == http.MethodPost && path == "/tenant/samples:remove":
			s.removed++
			answer(map[string]any{"removed": len(s.marks), "kept": []any{}})
		case r.Method == http.MethodPost && s.present[path] != "":
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusConflict)
			answer(map[string]any{"type": "about:blank", "title": "Conflict", "status": http.StatusConflict, "code": "conflict", "detail_code": s.present[path]})
		case r.Method == http.MethodGet && path == "/memberships":
			rows := []any{}
			for _, id := range s.people {
				rows = append(rows, map[string]any{"account_id": id})
			}
			answer(map[string]any{"data": rows})
		case r.Method == http.MethodPost && path == "/accounts:resolve":
			rows := []any{}
			for name, id := range s.people {
				rows = append(rows, map[string]any{"id": id, "display_name": name})
			}
			answer(map[string]any{"data": rows})
		case r.Method == http.MethodGet && path == "/accounts/me":
			answer(map[string]any{"id": showcaseSelf, "display_name": "Jana Krüger"})
		case r.Method == http.MethodGet && strings.HasSuffix(path, "/sprints"):
			answer(map[string]any{"data": []any{map[string]any{"id": showcaseSprint, "state": "ACTIVE"}}})
		case r.Method == http.MethodGet && strings.HasSuffix(path, "/buckets"):
			// The columns a list starts with under a hub whose board level runs a workflow (UC-WRK-31 check 5).
			answer([]any{
				map[string]any{"id": "0190a000-0000-7000-8000-0000000b0003", "name": "Angenommen", "is_done_bucket": true},
				map[string]any{"id": "0190a000-0000-7000-8000-0000000b0001", "name": "Geplant", "is_done_bucket": false},
				map[string]any{"id": "0190a000-0000-7000-8000-0000000b0002", "name": "In Arbeit", "is_done_bucket": false},
			})
		case r.Method == http.MethodGet && path == "/automation/rules":
			// What the ITIL template leaves: an event rule and the acknowledgement macro.
			answer(map[string]any{"data": []any{
				map[string]any{"id": "0190a000-0000-7000-8000-00000000cccb", "enabled": true, "trigger": map[string]any{"kind": "EVENT"},
					"actions": []any{map[string]any{"kind": "ADD_COMMENT"}}},
				map[string]any{"id": showcaseMacro, "enabled": true, "trigger": map[string]any{"kind": "MANUAL"},
					"actions": []any{map[string]any{"kind": "ADD_COMMENT"}}},
			}})
		case r.Method == http.MethodGet && strings.HasSuffix(path, "/cis"):
			answer(map[string]any{"data": s.cis})
		case r.Method == http.MethodGet && path == "/goal-periods":
			answer(map[string]any{"data": s.periods})
		case r.Method == http.MethodPost && path == "/goal-periods":
			var period map[string]any
			_ = json.Unmarshal(raw, &period)
			period["id"] = "0190a000-0000-7000-8000-0000000fffff"
			s.periods = append(s.periods, period)
			s.creates = append(s.creates, path)
			answer(period)
		case r.Method == http.MethodGet && (strings.HasPrefix(path, "/goals/") || strings.HasPrefix(path, "/dashboards/")):
			// The showcase's own check-ins moved it on since it was made at version 1.
			answer(map[string]any{"id": strings.Split(path, "/")[2], "version": 3})
		case r.Method == http.MethodGet && strings.HasPrefix(path, "/hubs/") && strings.HasSuffix(path, "/pages"):
			// What the desk's template brings: its own knowledge base.
			answer(map[string]any{"data": []any{map[string]any{"id": showcaseKnowledge, "title": "Wissensdatenbank"}}})
		case r.Method == http.MethodGet:
			answer(map[string]any{"data": []any{}, "version": 0})
		case strings.HasSuffix(path, ":plan"):
			var body map[string]any
			_ = json.Unmarshal(raw, &body)
			s.plans = append(s.plans, showcaseWrite{path: path, body: body})
			answer(map[string]any{"plan_hash": "h", "document": map[string]any{}, "template": "t", "mode": "MERGE"})
		default:
			if r.Method == http.MethodPost {
				if !strings.Contains(path, ":") {
					s.creates = append(s.creates, path)
				}
				var body map[string]any
				_ = json.Unmarshal(raw, &body)
				s.bodies = append(s.bodies, showcaseWrite{path: path, body: body, id: fmt.Sprintf("0190a000-0000-7000-8000-%012d", s.next+1)})
			}
			if r.Method == http.MethodDelete {
				s.deletes = append(s.deletes, path)
			}
			if r.Method == http.MethodPut || r.Method == http.MethodPatch {
				var body map[string]any
				_ = json.Unmarshal(raw, &body)
				s.changes = append(s.changes, showcaseWrite{path: r.Method + " " + path, body: body})
			}
			s.next++
			answer(map[string]any{"id": fmt.Sprintf("0190a000-0000-7000-8000-%012d", s.next), "version": 1,
				"upload": map[string]any{"method": "PUT", "url": "/upload"}})
		}
	}))
	t.Cleanup(s.server.Close)
	return s
}

func (s *showcaseInstallation) env() map[string]string {
	return map[string]string{envURL: s.server.URL, envToken: validToken}
}

// user-experience.md §3.6: the showcase guards against the wrong workspace, marks everything it
// makes, makes nothing again on a second run, and is removed in one act.
func TestTheShowcaseMarksWhatItMakesAndMakesItOnce(t *testing.T) {
	s := serveShowcase(t)
	code, _, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "other")
	if code == exitOK || len(s.creates) != 0 {
		t.Fatalf("another workspace was filled: exit %d, %d creates, %s", code, len(s.creates), errOut)
	}

	code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht")
	if code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	kinds := map[string]int{}
	for _, m := range s.marks {
		kinds[m["kind"].(string)]++
	}
	for kind, least := range map[string]int{"CONTAINER": 12, "ENTRY": 59, "PAGE": 9, "WHITEBOARD": 3, "GOAL": 4,
		"PORTFOLIO": 2, "DASHBOARD": 3, "TIME_RECORD": 15} {
		if kinds[kind] < least {
			t.Errorf("%d marks of %s, want at least %d (%v)", kinds[kind], kind, least, kinds)
		}
	}
	for key, m := range s.marks {
		if m["kind"] == "GOAL" || m["kind"] == "TIME_RECORD" || m["kind"] == "PORTFOLIO" || m["kind"] == "DASHBOARD" {
			if m["version"] == nil {
				t.Errorf("%s has no trash and was marked without its version", key)
			}
		}
		if (m["kind"] == "GOAL" || m["kind"] == "DASHBOARD") && m["version"] != float64(3) {
			t.Errorf("%s was marked at %v, not at the version its follow-ups left it at", key, m["version"])
		}
	}
	made := len(s.creates)

	code, _, errOut = invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht")
	if code != exitOK {
		t.Fatalf("second run exit %d: %s", code, errOut)
	}
	if again := s.creates[made:]; len(again) != 0 {
		t.Errorf("a second run made %d objects again: %v", len(again), again)
	}

	code, _, errOut = invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht", "--remove")
	if code != exitOK || s.removed != 1 {
		t.Errorf("remove: exit %d, %d removals, %s", code, s.removed, errOut)
	}
}

// A hub takes a template the workspace took (config.template_workspace_first): the showcase plans
// every template for the workspace before it plans it for a hub, or the installation refuses it.
func TestTheShowcaseTakesATemplateForTheWorkspaceBeforeAHub(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	workspace, hubs := map[string]bool{}, 0
	for _, plan := range s.plans {
		if plan.body["hub_id"] == nil {
			workspace[plan.path] = true
			continue
		}
		hubs++
		if !workspace[plan.path] {
			t.Errorf("%s was planned for a hub before the workspace took it", plan.path)
		}
	}
	if hubs < len(demoConstellations) {
		t.Fatalf("%d templates were planned for a hub, want at least the %d constellations", hubs, len(demoConstellations))
	}
}

// The procurement template's form requires an amount, so the showcase's order carries one: without
// it the installation refuses the entry.
func TestTheShowcasesOrderCarriesTheAmountItsFormRequires(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	for _, write := range s.bodies {
		if write.body["title"] != "Bürostühle nachbestellen" {
			continue
		}
		fields, _ := write.body["custom_fields"].(map[string]any)
		if fields["procurement_amount"] == nil {
			t.Fatalf("the order was written without its amount: %v", write.body)
		}
		return
	}
	t.Fatal("the showcase wrote no order")
}

// With --voices, what other people say is left to them in order - their comments and a
// requester's request - and the signed-in person's writes that wait for one follow it.
func TestTheShowcaseLeavesOtherPeoplesWordsToThem(t *testing.T) {
	s := serveShowcase(t)
	code, out, errOut := invoke(t, s.env(), "", "--json", "workspace", "demo", "--workspace", "nordlicht", "--voices")
	if code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	for _, path := range s.creates {
		if strings.HasSuffix(path, "/comments") || path == "/requests" {
			t.Errorf("%s was written by the signed-in person", path)
		}
	}
	var answer struct {
		Voices []demoVoice `json:"voices"`
	}
	if err := json.Unmarshal([]byte(out), &answer); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	speakers, requests, waiting, marks := map[string]bool{}, 0, 0, 0
	for i, v := range answer.Voices {
		speakers[v.Speaker] = true
		if v.Path == "/requests" {
			requests++
			if v.Mark == nil || v.Speaker == "" {
				t.Errorf("voice %d: a request without its requester or mark: %+v", i, v)
			}
		}
		if v.Speaker == "" && strings.Contains(v.Path, "{voice:") {
			waiting++
		}
		if v.Method == "MARK" {
			marks++
		}
		if v.Path == "/time-records" && v.Mark != nil {
			t.Errorf("voice %d: another person's time is marked, which nobody else could remove", i)
		}
	}
	for _, who := range []string{"Mehmet Yılmaz", "Amelia Hughes", "Hannah Albers", "Priya Natarajan"} {
		if !speakers[who] {
			t.Errorf("%s says nothing: %v", who, speakers)
		}
	}
	if requests != 4 || waiting == 0 || marks < 4 {
		t.Errorf("%d requests, %d waiting writes, %d marks after the voices", requests, waiting, marks)
	}
}

// user-experience.md §3.6: the showcase is how the owner sees what exists, so the person it is run
// as gets work of their own that Today shows (§3.3) - due today in the running sprint, overdue,
// coming up and a desk incident - and, with --voices too, their own time this week.
func TestTheShowcaseGivesThePersonItRunsAsWorkOfTheirOwn(t *testing.T) {
	for _, voices := range []bool{false, true} {
		s := serveShowcase(t)
		args := []string{"workspace", "demo", "--workspace", "nordlicht"}
		if voices {
			args = append(args, "--voices")
		}
		if code, out, errOut := invoke(t, s.env(), "", args...); code != exitOK {
			t.Fatalf("voices %v: exit %d: %s %s", voices, code, out, errOut)
		}
		mine, due, incident, sprint, time := 0, map[string]bool{}, false, false, 0
		for _, w := range s.bodies {
			switch {
			case w.path == "/items" && w.body["assignee_id"] == showcaseSelf:
				mine++
				if at, ok := w.body["due_at"].(string); ok {
					due[at[:10]] = true
				}
				if w.body["entry_type"] == "incident" {
					incident = true
				}
			case w.path == "/sprints/"+showcaseSprint+"/entries":
				sprint = true
			case w.path == "/time-records" && w.body["entry_id"] != nil:
				time++
			}
		}
		if mine < 4 || len(due) < 3 || !incident || !sprint || time == 0 {
			t.Errorf("voices %v: %d entries on the person, due on %v, incident %v, in the running sprint %v, %d own time records",
				voices, mine, due, incident, sprint, time)
		}
	}
}

// The classic project's plan is a Gantt worth showing (user-experience.md §3.6): every entry the
// showcase makes in its hub - phases, their work packages and activities, risks and change
// requests - has dates, so none stands in the plan's tray asking to be given them.
func TestTheShowcasesProjectPlanHasNoUndatedEntry(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	inHub := map[string]bool{}
	for _, w := range s.bodies {
		if w.path == "/containers" && w.body["type"] == "HUB" && strings.HasPrefix(str(w.body["name"]), "Neubau Logistikzentrum") {
			inHub[w.id] = true
		}
	}
	if len(inHub) != 1 {
		t.Fatalf("the classic project's hub was not made: %v", inHub)
	}
	for _, w := range s.bodies {
		if w.path == "/containers" && inHub[str(w.body["parent_id"])] {
			inHub[w.id] = true
		}
	}
	undated, entries := []string{}, 0
	for _, w := range s.bodies {
		if w.path != "/items" || (!inHub[str(w.body["collection_id"])] && !inHub[str(w.body["parent_id"])]) {
			continue
		}
		inHub[w.id] = true
		entries++
		if str(w.body["start_at"]) == "" && str(w.body["due_at"]) == "" {
			undated = append(undated, str(w.body["title"]))
		}
	}
	if entries < 20 || len(undated) > 0 {
		t.Errorf("%d entries in the project's hub, these without dates: %q", entries, undated)
	}
}

// The desk is walked from its portal and its automation as well (user-experience.md §3.6): the
// knowledge base's released articles are published to the intake's portal, the desk acknowledges
// a request with the template's macro so the run log holds a run, and one change still waits for
// the CAB, so its approvals open with something to decide.
func TestTheShowcasesDeskOpensWithArticlesARunAndAWaitingChange(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	intake, request := "", ""
	for _, w := range s.bodies {
		if w.path == "/containers" && w.body["name"] == "Störungen & Anfragen" {
			intake = w.id
		}
		if w.path == "/items" && w.body["collection_id"] == intake && w.body["entry_type"] == "service_request" && request == "" {
			request = w.id
		}
	}
	articles, pressed, asked := 0, false, 0
	for _, w := range s.bodies {
		switch {
		case strings.HasSuffix(w.path, "/articles") && strings.HasPrefix(w.path, "/pages/"):
			if w.body["collection_id"] != intake {
				t.Errorf("an article went to %v, not the intake %s", w.body["collection_id"], intake)
			}
			articles++
		case w.path == "/automation/rules/"+showcaseMacro+":trigger":
			pressed = w.body["item_id"] == request && request != ""
		case strings.HasSuffix(w.path, ":step") && w.body["step"] == "approve":
			asked++
		}
	}
	// The CAB decides one; the other approval stays waiting.
	if articles < 2 || !pressed || asked < 2 {
		t.Errorf("%d articles on the portal, macro pressed on the request %v, %d changes asking the CAB", articles, pressed, asked)
	}
}

// The desk's dashboard the work surface's scenes open (Servicedesk – Wochenüberblick) is made in the
// desk's hub with every widget kind, inheriting the hub's filter; the showcase speaks German in a
// German workspace, so neither a widget nor the desk's collection carries an English name.
func TestTheShowcasesDeskDashboardShowsEveryKindInGerman(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	desk, collections, dashboard := "", map[string]bool{}, map[string]any(nil)
	titles := []string{}
	for _, w := range s.bodies {
		if w.path == "/containers" && w.body["type"] == "HUB" && w.body["name"] == "IT-Service-Desk" {
			desk = w.id
		}
	}
	for _, w := range s.bodies {
		if w.path == "/containers" && w.body["parent_id"] == desk {
			collections[str(w.body["name"])] = true
		}
		if w.path != "/dashboards" {
			continue
		}
		widgets, _ := w.body["widgets"].([]any)
		for _, raw := range widgets {
			titles = append(titles, str(raw.(map[string]any)["title"]))
		}
		if w.body["name"] == "Servicedesk – Wochenüberblick" {
			dashboard = w.body
		}
	}
	if !collections["Änderungen"] || collections["Changes"] {
		t.Errorf("the desk's collections: %v", collections)
	}
	if dashboard == nil {
		t.Fatal("the desk's dashboard was not made")
	}
	kinds := map[string]bool{}
	widgets, _ := dashboard["widgets"].([]any)
	for _, raw := range widgets {
		kinds[str(raw.(map[string]any)["chart"])] = true
	}
	if dashboard["hub_id"] != desk || !strings.Contains(str(dashboard["filter"]), "hub: "+desk) || len(kinds) != 9 {
		t.Errorf("the desk's dashboard: hub %v, filter %q, kinds %v", dashboard["hub_id"], dashboard["filter"], kinds)
	}
	for _, title := range titles {
		for _, word := range []string{"Entries", "Incidents", "Open ", "per week", "by "} {
			if strings.Contains(title, word) {
				t.Errorf("an English widget title: %q", title)
			}
		}
	}
}

// The desk's articles go under the knowledge base its template brought, so the desk's pages show
// one knowledge base, not two roots of the same name side by side.
func TestTheShowcasesArticlesGoUnderTheTemplatesKnowledgeBase(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	articles := 0
	for _, w := range s.bodies {
		if !strings.HasSuffix(w.path, "/pages") || !strings.HasPrefix(w.path, "/hubs/") {
			continue
		}
		if strings.HasPrefix(str(w.body["title"]), "Wissensdatenbank") {
			t.Errorf("a second knowledge base was made: %q", w.body["title"])
		}
		if w.body["parent_id"] == showcaseKnowledge {
			articles++
		}
	}
	if articles != 3 {
		t.Errorf("%d articles under the template's knowledge base, want 3", articles)
	}
}

// The desk's inventory is kept (user-experience.md §3.6): every CI has who answers for it and a
// next review, the hardware its class's attributes, and health finds only two believable things
// wanting - so the Assets head does not flag every CI.
func TestTheShowcasesInventoryIsKept(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	made := map[string]showcaseWrite{}
	for _, w := range s.bodies {
		if strings.HasPrefix(w.path, "/hubs/") && strings.HasSuffix(w.path, "/cis") {
			made[w.id] = w
		}
	}
	if len(made) != len(demoCIs) {
		t.Fatalf("%d CIs made, want %d", len(made), len(demoCIs))
	}
	kept, overdue := map[string]bool{}, 0
	for _, w := range s.changes {
		id, ok := strings.CutSuffix(strings.TrimPrefix(w.path, "PUT /cis/"), "/compliance")
		if !ok || made[id].path == "" {
			continue
		}
		if w.body["owner_account_id"] == nil && w.body["owner_group_id"] == nil {
			t.Errorf("%v has nobody answering for it", made[id].body["name"])
		}
		due, _ := w.body["review_due"].(string)
		if due == "" {
			t.Errorf("%v has no next review", made[id].body["name"])
		} else if due < time.Now().UTC().Format(time.DateOnly) {
			overdue++
		}
		kept[id] = true
	}
	if len(kept) != len(made) || overdue != 1 {
		t.Errorf("%d of %d CIs kept, %d reviews overdue, want all and one", len(kept), len(made), overdue)
	}
	for _, w := range made {
		if attributes, _ := w.body["attributes"].(map[string]any); (w.body["class"] == "server" || w.body["class"] == "laptop") &&
			(attributes["hostname"] == nil || attributes["serial_number"] == nil || attributes["operating_system"] == nil) {
			t.Errorf("%v lacks its class's attributes: %v", w.body["name"], attributes)
		}
	}
}

// A workspace an earlier showcase filled with bare CIs has them kept on the next run; a CI
// someone has kept since is left as it is.
func TestTheShowcaseKeepsTheBareCIsOfAnEarlierRun(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("first run exit %d: %s %s", code, out, errOut)
	}
	const bare, owned = "0190a000-0000-7000-8000-0000000c0001", "0190a000-0000-7000-8000-0000000c0002"
	s.cis = []any{
		map[string]any{"id": bare, "name": "db-01.hh.intern", "attributes": map[string]any{}},
		map[string]any{"id": owned, "name": "app-01.hh.intern", "attributes": map[string]any{}, "owner_group_id": "0190a000-0000-7000-8000-0000000c0003"},
	}
	s.changes = nil
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("second run exit %d: %s %s", code, out, errOut)
	}
	patched, compliance := false, false
	for _, w := range s.changes {
		switch w.path {
		case "PATCH /cis/" + bare:
			attributes, _ := w.body["attributes"].(map[string]any)
			patched = attributes["hostname"] == "db-01"
		case "PUT /cis/" + bare + "/compliance":
			compliance = w.body["review_due"] != nil
		case "PATCH /cis/" + owned, "PUT /cis/" + owned + "/compliance":
			t.Errorf("the kept CI was changed: %s", w.path)
		}
	}
	if !patched || !compliance {
		t.Errorf("the bare CI: attributes %v, compliance %v", patched, compliance)
	}
}

// A re-run whose week is still fresh writes the absences and cost rates again; the installation
// refuses them as overlapping what the earlier run wrote, and the showcase keeps them, as it keeps
// a marked sample, rather than ending incomplete (user-experience.md §3.6).
func TestTheShowcaseKeepsTheAbsencesAndRatesAnEarlierRunWrote(t *testing.T) {
	s := serveShowcase(t)
	s.people = map[string]string{
		"Sofia Rossi": "0190a000-0000-7000-8000-0000000d0001", "Jonas Weber": "0190a000-0000-7000-8000-0000000d0002",
		"Amelia Hughes": "0190a000-0000-7000-8000-0000000d0003", "Mehmet Yılmaz": "0190a000-0000-7000-8000-0000000d0004",
		"Priya Natarajan": "0190a000-0000-7000-8000-0000000d0005",
	}
	s.present = map[string]string{"/time-absences": "time.absence_overlaps", "/cost-rates": "time.rate_overlaps"}
	code, out, errOut := invoke(t, s.env(), "", "--json", "workspace", "demo", "--workspace", "nordlicht")
	if code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	var answer struct {
		Made    map[string]int `json:"made"`
		Refused []string       `json:"refused"`
	}
	if err := json.Unmarshal([]byte(out), &answer); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if len(answer.Refused) != 0 {
		t.Errorf("refused: %v", answer.Refused)
	}
	if answer.Made["absences kept"] != 2 || answer.Made["cost rates kept"] != 4 {
		t.Errorf("kept %d absences and %d cost rates, want 2 and 4 (%v)", answer.Made["absences kept"], answer.Made["cost rates kept"], answer.Made)
	}

	// Any other refusal of the same write is still one.
	s.present = map[string]string{"/time-absences": "time.absence_kind_unknown"}
	s.marks = map[string]map[string]any{}
	if code, _, _ := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code == exitOK {
		t.Errorf("a refused absence was taken as kept")
	}
}

// The showcase makes dashboards, which are Insight's, not Goals': it switches Insight on with the
// other products, or a fresh workspace refuses every dashboard with module.off.
func TestTheShowcaseSwitchesOnInsightForItsDashboards(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	switched := map[string]bool{}
	for _, c := range s.changes {
		if strings.HasPrefix(c.path, "PUT /tenant/modules/") && c.body["switch"] == "ON" {
			switched[strings.TrimPrefix(c.path, "PUT /tenant/modules/")] = true
		}
	}
	for _, product := range []string{"GOALS", "INSIGHT"} {
		if !switched[product] {
			t.Errorf("the showcase did not switch %s on: %v", product, switched)
		}
	}
}

// On a fresh installation the showcase's content needs options outside the standard set in the
// workspace's set; it takes every template at its newest version, as the gallery does.
func TestTheShowcaseAddsTheOptionsItUsesAndTakesTheNewestTemplates(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	added := map[string]bool{}
	for _, c := range s.changes {
		if option, ok := strings.CutPrefix(c.path, "PUT /tenant/modules/"); ok && c.body["value"] == "ON" && c.body["hub_id"] == nil {
			added[option] = true
		}
	}
	for _, option := range []string{"PLANNING/options/sprints", "PLANNING/options/baselines", "TIME/options/rates_budgets", "ASSETS/options/register", "KNOWLEDGE/options/help_articles", "WORKFLOWS/options/approvals"} {
		if !added[option] {
			t.Errorf("the showcase did not add %s at the workspace: %v", option, added)
		}
	}
	for _, plan := range s.plans {
		if plan.body["version"] != nil {
			t.Errorf("%s was planned at version %v, want the newest", plan.path, plan.body["version"])
		}
	}
}

// The portfolio's content (`--content portfolio`): the workspace takes Scrum before the portfolio,
// so that the initiative ranks above the epic; each hub takes its template, which brings its
// ladder; each team's epic names an initiative of the portfolio's hub as its parent in another
// place.
func TestThePortfoliosEpicsArePartsOfItsInitiatives(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht", "--content", "portfolio"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	var workspace []string
	atHubs := map[string]int{}
	for _, plan := range s.plans {
		key := strings.TrimSuffix(strings.TrimPrefix(plan.path, "/config/templates/"), ":plan")
		if plan.body["hub_id"] == nil {
			workspace = append(workspace, key)
		} else {
			atHubs[key]++
		}
	}
	if strings.Join(workspace, " ") != "scrum_team portfolio okr" {
		t.Errorf("the workspace took %v, want Scrum before the portfolio", workspace)
	}
	if atHubs["portfolio"] != 1 || atHubs["scrum_team"] != len(demoTeams) || atHubs["okr"] != 1 {
		t.Errorf("the hubs took %v, want the portfolio's, each team's Scrum and the goals' OKR", atHubs)
	}
	initiatives := map[string]bool{}
	epics := 0
	for _, w := range s.bodies {
		switch {
		case w.path == "/levels":
			t.Errorf("a level was written by hand: %v", w.body)
		case w.path == "/items" && w.body["level"] == "initiatives":
			initiatives[w.id] = true
			if w.body["entry_type"] != "initiative" {
				t.Errorf("the initiative %q is of the type %v", w.body["title"], w.body["entry_type"])
			}
		case w.path == "/items" && w.body["level"] == "epics":
			epics++
			if !initiatives[str(w.body["part_of_id"])] || w.body["entry_type"] != "epic" {
				t.Errorf("the epic %q is of the type %v and names %v as its parent", w.body["title"], w.body["entry_type"], w.body["part_of_id"])
			}
		}
	}
	if len(initiatives) != len(demoInitiatives) || epics != 6 {
		t.Errorf("%d initiatives and %d epics were made", len(initiatives), epics)
	}
	// The done epic is done through its workflow's steps, after its stories.
	done := ""
	var steps []string
	for _, w := range s.bodies {
		switch {
		case w.path == "/items" && w.body["title"] == "Abschlag online ändern":
			done = w.id
		case done != "" && w.path == "/items/"+done+":step":
			steps = append(steps, str(w.body["step"]))
		case done != "" && w.path == "/items/"+done+":complete":
			t.Errorf("the done epic was completed past its workflow")
		}
	}
	if strings.Join(steps, " ") != strings.Join(epicDone, " ") {
		t.Errorf("the done epic took the steps %v, want %v", steps, epicDone)
	}
	for _, c := range s.changes {
		if settings, ok := c.body["settings"].(map[string]any); ok && settings["ladder"] != nil {
			t.Errorf("%s writes a ladder the template brings", c.path)
		}
	}
}

// A hub of the base alone has every product switched off; the Scrum hub's views are shared or the
// person's own; each hub beside it changes an option of its products, so Settings → Products
// shows changes there.
func TestTheScrumWorkspacesHubsDifferInProductsViewsAndOptions(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht", "--content", "scrum"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	hubs := map[string]string{}
	for _, w := range s.bodies {
		if w.path == "/containers" && w.body["type"] == "HUB" {
			hubs[w.id] = str(w.body["name"])
		}
	}
	off, options := map[string]int{}, map[string]int{}
	for _, c := range s.changes {
		hub := hubs[str(c.body["hub_id"])]
		if c.body["switch"] == "OFF" {
			off[hub]++
		}
		if strings.Contains(c.path, "/options/") && hub != "" {
			options[hub]++
		}
	}
	if off["Team-Notizen"] != len(demoModules) {
		t.Errorf("the notes hub switched %d products off, want all %d", off["Team-Notizen"], len(demoModules))
	}
	for _, hub := range []string{"Kunden-App", "Produkt-Wiki", "Retros und Workshops", "App-Support"} {
		if options[hub] == 0 {
			t.Errorf("%s changes no option", hub)
		}
	}
	sharing := map[any]int{}
	for _, w := range s.bodies {
		if w.path == "/views" {
			sharing[w.body["sharing"]]++
		}
	}
	if sharing["SCOPE"] == 0 || sharing["PRIVATE"] == 0 {
		t.Errorf("the views are shared %v, want some for everyone and some for the person", sharing)
	}
}

func TestTheDemoRefusesAContentItDoesNotKnow(t *testing.T) {
	s := serveShowcase(t)
	if code, _, _ := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht", "--content", "waterfall"); code != exitUsage {
		t.Fatalf("an unknown content set exits %d, want %d", code, exitUsage)
	}
	if len(s.creates) > 0 {
		t.Errorf("an unknown content set made %v", s.creates)
	}
}

// An epic, a feature or an initiative stands in its workflow's status as
// its parts do - running ones started, done ones finished -, and the roadmaps' epics carry dates.
func TestTheLaddersParentsStandAsTheirPartsDo(t *testing.T) {
	for _, c := range []struct {
		content string
		want    map[string]string
		dated   []string
	}{
		{"scrum", map[string]string{
			"Bezahlen ohne Kundenkonto": "start", "Anmelden mit Passkey statt Passwort": "start", "Barrierefreie App": "start",
		}, []string{"Bezahlen ohne Kundenkonto", "Anmelden mit Passkey statt Passwort", "Barrierefreie App"}},
		{"scaled", map[string]string{
			"Geschäftskunden registrieren sich selbst": "start", "Sendungen in Echtzeit verfolgen": "start",
			"Handelsregisterauszug hochladen": "analyse ready implement", "Live-Karte im Kundenportal": "analyse ready implement",
			"Kolleginnen und Kollegen einladen": "analyse ready implement finish", "Benachrichtigung bei Verspätung": "",
		}, nil},
		{"portfolio", map[string]string{
			"Smarte Zähler bis Ende 2027": "approve start", "Neues Kundenportal": "approve start", "Störungen in einer Stunde beheben": "approve start",
			"Zähler-Gateways anbinden": "start", "Einbautermine planen": "", "Störungen aus dem Netz automatisch melden": "start finish",
			"Anmelden und eigene Daten einsehen": "start", "Abschlag online ändern": "start finish", "Störung per App melden": "",
		}, []string{"Zähler-Gateways anbinden", "Einbautermine planen", "Störungen aus dem Netz automatisch melden",
			"Anmelden und eigene Daten einsehen", "Abschlag online ändern", "Störung per App melden"}},
	} {
		s := serveShowcase(t)
		if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht", "--content", c.content); code != exitOK {
			t.Fatalf("%s: exit %d: %s %s", c.content, code, out, errOut)
		}
		titles, steps := map[string]string{}, map[string][]string{}
		for _, w := range s.bodies {
			if w.path == "/items" {
				titles[w.id] = str(w.body["title"])
				if slices.Contains(c.dated, str(w.body["title"])) && (w.body["start_at"] == nil || w.body["due_at"] == nil) {
					t.Errorf("%s: %q has no dates for the roadmap", c.content, w.body["title"])
				}
			}
			if id, held := strings.CutSuffix(strings.TrimPrefix(w.path, "/items/"), ":step"); held {
				steps[titles[id]] = append(steps[titles[id]], str(w.body["step"]))
			}
		}
		for title, want := range c.want {
			if got := strings.Join(steps[title], " "); got != want {
				t.Errorf("%s: %q took %q, want %q", c.content, title, got, want)
			}
		}
	}
}

// The mockups' plans and lists say a due as a date (#s6, #s9): every due the showcase gives is a day,
// save the person's own three, which Today names by the hour.
func TestTheShowcasesDuesAreDays(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	days, timed := 0, []string{}
	for _, w := range s.bodies {
		at, ok := w.body["due_at"].(string)
		if w.path != "/items" || !ok {
			continue
		}
		if w.body["due_date_only"] == true && strings.HasSuffix(at, "T00:00:00Z") {
			days++
		} else if w.body["assignee_id"] != showcaseSelf {
			timed = append(timed, str(w.body["title"]))
		}
	}
	if days < 20 || len(timed) > 0 {
		t.Errorf("%d dues are days, these keep a time: %q", days, timed)
	}
}

// §3.5a: the classic project's RAID log is a collection of log entries alone. It starts as a list,
// with a ladder of the log level only and a list as its default view, so it has no Phase columns
// and no add form for a phase, and its risks stand on the log level.
func TestTheShowcasesRaidLogIsAListOfLogEntries(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	var log showcaseWrite
	for _, w := range s.bodies {
		if w.path == "/containers" && w.body["name"] == "Risiken & Offene Punkte" {
			log = w
		}
	}
	if log.id == "" || log.body["preset"] != "LIST" {
		t.Fatalf("the RAID log was not made as a list: %+v", log)
	}
	var settings map[string]any
	for _, w := range s.changes {
		if w.path == "PATCH /containers/"+log.id+"/structure" {
			settings, _ = w.body["settings"].(map[string]any)
		}
	}
	ladder, _ := settings["ladder"].([]any)
	if len(ladder) != 1 {
		t.Fatalf("the RAID log's ladder: %v", settings["ladder"])
	}
	if rung, _ := ladder[0].(map[string]any); rung["key"] != "log_entry" || rung["board"] != true || len(rung["entry_types"].([]any)) != 4 {
		t.Errorf("the RAID log's level: %v", rung)
	}
	// What the log entries below write: a person, a due day, notes, the form's fields, a comment.
	rung, _ := ladder[0].(map[string]any)
	fields, _ := rung["fields"].(map[string]any)
	carried, _ := fields["capabilities"].([]any)
	for _, needed := range []string{"ASSIGNMENT", "DUE_DATE", "NOTES", "CUSTOM_FIELDS", "COMMENTS"} {
		if !slices.Contains(carried, any(needed)) {
			t.Errorf("the RAID log's level does not carry %s: %v", needed, rung["fields"])
		}
	}
	views, _ := settings["views"].(map[string]any)
	if offered, _ := views["offered"].([]any); views["default"] != "LIST_EXPANDED" || slices.Contains(offered, any("KANBAN")) {
		t.Errorf("the RAID log's views: %v", views)
	}
	// The phases' columns the list started with under the hub's ladder leave once its own ladder
	// stands, the done column last; no other collection loses a column.
	var taken []string
	for _, path := range s.deletes {
		if strings.Contains(path, "/buckets/") {
			taken = append(taken, path)
		}
	}
	prefix := "/containers/" + log.id + "/buckets/0190a000-0000-7000-8000-0000000b000"
	if want := []string{prefix + "1", prefix + "2", prefix + "3"}; !slices.Equal(taken, want) {
		t.Errorf("the RAID log's columns taken off: %v, want %v", taken, want)
	}
	entries := 0
	for _, w := range s.bodies {
		if w.path == "/items" && w.body["collection_id"] == log.id {
			entries++
			if w.body["level"] != "log_entry" {
				t.Errorf("%q stands on %v", w.body["title"], w.body["level"])
			}
		}
	}
	if entries != 6 {
		t.Errorf("the RAID log holds %d entries, want 6", entries)
	}
}

// A run that stopped after the RAID log's ladder stood and before its columns left takes them off
// on the next run, which finds the log made: the done column last again.
func TestTheShowcaseTakesTheRaidLogsColumnsOffOnARunAfterItWasMade(t *testing.T) {
	s := serveShowcase(t)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("exit %d: %s %s", code, out, errOut)
	}
	var log string
	for _, w := range s.bodies {
		if w.path == "/containers" && w.body["name"] == "Risiken & Offene Punkte" {
			log = w.id
		}
	}
	first := len(s.deletes)
	if code, out, errOut := invoke(t, s.env(), "", "workspace", "demo", "--workspace", "nordlicht"); code != exitOK {
		t.Fatalf("second run exit %d: %s %s", code, out, errOut)
	}
	prefix := "/containers/" + log + "/buckets/0190a000-0000-7000-8000-0000000b000"
	if again, want := s.deletes[first:], []string{prefix + "1", prefix + "2", prefix + "3"}; log == "" || !slices.Equal(again, want) {
		t.Errorf("the second run took off %v, want %v", again, want)
	}
}
