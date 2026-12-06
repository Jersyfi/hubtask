// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"context"
	"fmt"
	"slices"
)

// The demo content per ladder (`hubctl workspace demo --content <set>`): one workspace each for a
// Scrum team, scaled agile, a portfolio with two team hubs and a classic project, with hubs whose
// products and options differ. Each takes its ladder's template, at the workspace and at the hub,
// as the gallery does: the template brings the levels, the types, their workflows and the hub's
// ladder and views; the content adds what a team set up beyond it.

// demoContents are the content sets by name; showcase is the one `make dev` seeds.
var demoContents = map[string]func(*demo, context.Context){
	"showcase":  (*demo).run,
	"scrum":     (*demo).scrumWorkspace,
	"scaled":    (*demo).scaledWorkspace,
	"portfolio": (*demo).portfolioWorkspace,
	"classic":   (*demo).classicWorkspace,
}

// demoRung is one level of a hub's ladder.
type demoRung struct {
	key, shape, name  string
	children, types   []string
	standalone, board bool
	nests             int
	// fields are what the level's entries carry where a place decides it; none leaves the place's
	// own decision for the level's shape.
	fields []string
}

func (r demoRung) body() map[string]any {
	out := map[string]any{"key": r.key, "shape": r.shape, "name": r.name, "children": append([]string{}, r.children...),
		"standalone": r.standalone, "board": r.board, "nests": r.nests}
	if len(r.types) > 0 {
		out["entry_types"] = r.types
	}
	if len(r.fields) > 0 {
		out["fields"] = map[string]any{"capabilities": r.fields}
	}
	return out
}

// demoWork is an entry of a ladder and the entries under it.
type demoWork struct {
	title, level, shape, kind, who string
	done                           bool
	points                         int
	// from and to are the start and the due day as offsets from today, where dated.
	from, to int
	dated    bool
	steps    []string
	// fields are what the type's form requires.
	fields map[string]any
	parts  []demoWork
}

// level adds a level of the workspace's own, or of the hub's own with hub; a re-run finds it held.
func (d *demo) level(ctx context.Context, key, shape, name, plural, icon, hub string, position int, standalone bool) {
	body := map[string]any{"key": key, "shape": shape, "name": name, "plural_name": plural, "icon": icon, "position": position, "standalone": standalone}
	if hub != "" {
		body["hub_id"] = hub
	}
	d.writeAgain(ctx, "level "+key, "levels", "levels.key_taken", "POST", "/levels", body)
}

// products leaves the hub exactly the products named, the others switched off, the desk before
// the Workflows it needs. A new hub starts with every product the workspace has on, and one it
// keeps that way keeps the standard set of its options; a product switched on at the hub would
// write each option there as the hub's own.
func (d *demo) products(ctx context.Context, hub string, on ...string) {
	for _, module := range slices.Backward(demoModules) {
		if !slices.Contains(on, module) {
			d.write(ctx, "module off "+module, "PUT", "/tenant/modules/"+module, map[string]any{"switch": "OFF", "hub_id": hub})
		}
	}
}

// ladder gives the hub a ladder of its own; progress counts the parts' progress upwards.
func (d *demo) ladder(ctx context.Context, hub string, progress bool, rungs ...demoRung) {
	values := make([]any, len(rungs))
	for i, r := range rungs {
		values[i] = r.body()
	}
	settings := map[string]any{"ladder": values}
	if progress {
		settings["counts"] = map[string]any{"figure": "PROGRESS"}
	}
	if d.write(ctx, "ladder", "PATCH", "/containers/"+hub+"/structure", map[string]any{"settings": settings}) != nil {
		d.counts["ladders"]++
	}
}

// progress counts the parts' progress upwards at a hub that keeps its template's ladder.
func (d *demo) progress(ctx context.Context, hub string) {
	d.write(ctx, "progress", "PATCH", "/containers/"+hub+"/structure", map[string]any{"settings": map[string]any{"counts": map[string]any{"figure": "PROGRESS"}}})
}

// view saves a view of the hub: shared, everyone who reads the hub sees it (For everyone);
// otherwise it is the person's own (For me).
func (d *demo) view(ctx context.Context, hub, name, layout string, filter, grouping map[string]any, shared bool) {
	query := map[string]any{"scope_container_id": hub}
	if filter != nil {
		query["filter"] = filter
	}
	body := map[string]any{"scope_type": "HUB", "scope_id": hub, "name": name, "layout": layout, "query": query, "sharing": "PRIVATE"}
	if grouping != nil {
		body["grouping"] = grouping
	}
	if shared {
		body["sharing"] = "SCOPE"
	}
	if d.write(ctx, "view "+name, "POST", "/views", body) != nil {
		d.counts["views"]++
	}
}

func onLevel(level string) map[string]any {
	return map[string]any{"field": "level", "op": "EQ", "value": level}
}

func mineOn(level string) map[string]any {
	return map[string]any{"op": "AND", "nodes": []any{onLevel(level), map[string]any{"field": "assignee_id", "op": "EQ", "value": "@me"}}}
}

// tree makes the entries and their parts under key; a top entry with partOf names its parent in
// another place. It answers the ids in the order the spec lists them, depth first.
func (d *demo) tree(ctx context.Context, key, collection, parent, partOf string, work []demoWork) []string {
	var made []string
	for i, w := range work {
		k := fmt.Sprintf("%s.%d", key, i)
		shape := w.shape
		if shape == "" {
			shape = "TASK"
		}
		body := map[string]any{"type": shape, "title": w.title}
		if parent != "" {
			body["parent_id"] = parent
		} else {
			body["collection_id"] = collection
		}
		o := entryOptions{entryType: w.kind, assignee: d.who(w.who), level: w.level, partOf: partOf, fields: w.fields}
		if w.dated {
			o.start, o.due = d.day(w.from, 8), d.day(w.to, 16)
		}
		id, fresh := d.item(ctx, k, body, o)
		if id == "" {
			continue
		}
		made = append(made, id)
		if fresh {
			if w.points > 0 {
				d.write(ctx, "estimate", "PUT", "/items/"+id+"/estimate", map[string]any{"unit": "POINTS", "value": w.points})
			}
			if !w.done {
				d.steps(ctx, id, w.steps...)
			}
		}
		made = append(made, d.tree(ctx, k, collection, id, "", w.parts)...)
		if fresh && w.done {
			// After the parts: a parent completes once what stands under it is done, through its
			// workflow's steps where it has them.
			if len(w.steps) > 0 {
				d.steps(ctx, id, w.steps...)
			} else {
				d.write(ctx, "complete", "POST", "/items/"+id+":complete", map[string]any{})
			}
		}
	}
	return made
}

// sprint plans a sprint of the collection with the entries named; closed runs it and closes it,
// running starts it.
func (d *demo) sprint(ctx context.Context, collection, name, goal string, from, to int, ids []string, state string) {
	made := d.write(ctx, "sprint "+name, "POST", "/collections/"+collection+"/sprints", map[string]any{"name": name, "goal": goal,
		"start_on": d.date(from), "end_on": d.date(to), "unit": "POINTS"})
	if made == nil {
		return
	}
	id := str(made["id"])
	if len(ids) > 0 {
		d.write(ctx, "sprint entries", "POST", "/sprints/"+id+"/entries", map[string]any{"item_ids": ids})
	}
	if state != "planned" {
		d.write(ctx, "sprint start", "POST", "/sprints/"+id+":start", nil)
	}
	if state == "closed" {
		d.write(ctx, "sprint close", "POST", "/sprints/"+id+":close", map[string]any{})
	}
	d.counts["sprints"]++
}

// titled picks the ids of the spec's entries whose titles are named, from tree's answer.
func titled(work []demoWork, ids []string, titles ...string) []string {
	var flat []string
	var walk func([]demoWork)
	walk = func(ws []demoWork) {
		for _, w := range ws {
			flat = append(flat, w.title)
			walk(w.parts)
		}
	}
	walk(work)
	var out []string
	for i, title := range flat {
		if i < len(ids) && slices.Contains(titles, title) {
			out = append(out, ids[i])
		}
	}
	return out
}

// notesHub is a hub of the base alone: a list and notes, no product.
func (d *demo) notesHub(ctx context.Context, key, name, description string, entries []string, notes [][2]string) {
	h, fresh := d.hub(ctx, key, name, description, "notebook", "lime")
	if h == "" {
		return
	}
	if fresh {
		d.products(ctx, h)
	}
	list := d.collection(ctx, key+".list", h, "Liste", "")
	for i, title := range entries {
		d.entry(ctx, fmt.Sprintf("%s.entry%d", key, i), list, title, entryOptions{})
	}
	for i, n := range notes {
		d.page(ctx, fmt.Sprintf("%s.note%d", key, i), h, map[string]any{"title": n[0], "body": n[1]})
	}
}

var storyDone = []string{"plan", "start", "review", "finish"}
var storyRunning = []string{"plan", "start"}

// epicDone are the steps of the epic's workflow to done; scaled agile's story takes the same.
var epicDone = []string{"start", "finish"}

// epicRunning starts an epic whose parts run, so it stands in progress as they do; scaled agile's
// epic takes the same.
var epicRunning = []string{"start"}

// featureRunning and featureDone are scaled agile's feature, implementing and done.
var featureRunning = []string{"analyse", "ready", "implement"}
var featureDone = []string{"analyse", "ready", "implement", "finish"}

// initiativeRunning is the portfolio's initiative in delivery.
var initiativeRunning = []string{"approve", "start"}

var demoAppBacklog = []demoWork{
	{title: "Bezahlen ohne Kundenkonto", level: "epics", kind: "epic", who: "Amelia Hughes", steps: epicRunning, dated: true, from: -30, to: 20, parts: []demoWork{
		{title: "Als Gast bezahle ich ohne Kundenkonto", kind: "story", who: "Amelia Hughes", points: 5, steps: storyDone, parts: []demoWork{
			{title: "Gast-Checkout im Server freischalten", shape: "WORK_PACKAGE", done: true},
			{title: "Formular für die Lieferadresse", shape: "WORK_PACKAGE", done: true}}},
		{title: "Als wiederkehrender Gast finde ich meine Adresse vorausgefüllt", kind: "story", who: "Sofia Rossi", points: 3, steps: storyRunning, parts: []demoWork{
			{title: "Adresse verschlüsselt auf dem Gerät speichern", shape: "WORK_PACKAGE", who: "Sofia Rossi"},
			{title: "Einwilligungstext mit dem Datenschutz abstimmen", shape: "WORK_PACKAGE"}}},
		{title: "Die Summe behält den alten Preis, nachdem ein Gutschein entfernt wurde", kind: "bug", who: "Mehmet Yılmaz", points: 2, steps: storyRunning},
	}},
	{title: "Anmelden mit Passkey statt Passwort", level: "epics", kind: "epic", who: "Mehmet Yılmaz", steps: epicRunning, dated: true, from: -10, to: 40, parts: []demoWork{
		{title: "Passkey im Profil hinzufügen", kind: "story", who: "Mehmet Yılmaz", points: 8, steps: storyRunning, parts: []demoWork{
			{title: "WebAuthn-Challenge vom Server holen", shape: "WORK_PACKAGE", done: true},
			{title: "Systemdialog auf iOS anbinden", shape: "WORK_PACKAGE", who: "Mehmet Yılmaz"},
			{title: "Systemdialog auf Android anbinden", shape: "WORK_PACKAGE", who: "Jonas Weber"}}},
		{title: "Anmeldung mit Passkey", kind: "story", who: "Mehmet Yılmaz", points: 5},
		{title: "Wiederherstellung über ein zweites Gerät", kind: "story", points: 3},
	}},
	{title: "Barrierefreie App", level: "epics", kind: "epic", who: "Sofia Rossi", steps: epicRunning, dated: true, from: -40, to: 10, parts: []demoWork{
		{title: "Dunkelmodus folgt der Systemeinstellung", kind: "story", who: "Jonas Weber", points: 3, steps: storyDone},
		{title: "Screenreader liest Preise mit Währung vor", kind: "story", who: "Sofia Rossi", points: 2, steps: storyDone},
		{title: "Bezahlen-Knopf auf kleinen Bildschirmen von der Tastatur verdeckt", kind: "bug", who: "Jonas Weber", points: 1, steps: storyRunning},
	}},
	{title: "Push-Nachricht, sobald die Bestellung versandt ist", kind: "story", points: 5},
}

func (d *demo) scrumWorkspace(ctx context.Context) {
	d.modulesOn(ctx)
	if _, held := d.held["hub.app"]; !held {
		d.take(ctx, "scrum_team", "", false)
	}
	h, fresh := d.hub(ctx, "app", "Kunden-App", "Team Fjord baut die App für Endkundinnen und Endkunden in Sprints von zwei Wochen.", "rocket", "blue")
	if h == "" {
		return
	}
	if fresh {
		d.take(ctx, "scrum_team", h, false)
		d.products(ctx, h, "WORKFLOWS", "PLANNING", "KNOWLEDGE", "POSTS")
		d.option(ctx, h, "PLANNING", "releases", "ON")
	}
	backlog := d.collection(ctx, "app.backlog", h, "Backlog Team Fjord", "Epics, Stories und Bugs, von oben nach unten priorisiert.")
	ids := d.tree(ctx, "app", backlog, "", "", demoAppBacklog)
	if !fresh || len(ids) < 20 {
		return
	}
	d.sprint(ctx, backlog, "Sprint 11 – Barrierefreiheit", "Dunkelmodus und Preise für Screenreader ausliefern", -21, -8,
		titled(demoAppBacklog, ids, "Dunkelmodus folgt der Systemeinstellung", "Screenreader liest Preise mit Währung vor", "Als Gast bezahle ich ohne Kundenkonto"), "closed")
	d.sprint(ctx, backlog, "Sprint 12 – Gastkauf und Passkeys", "Wiederkehrende Gäste kaufen schneller; Passkeys im Profil", -7, 6,
		titled(demoAppBacklog, ids, "Als wiederkehrender Gast finde ich meine Adresse vorausgefüllt", "Die Summe behält den alten Preis, nachdem ein Gutschein entfernt wurde",
			"Passkey im Profil hinzufügen", "Bezahlen-Knopf auf kleinen Bildschirmen von der Tastatur verdeckt"), "running")
	d.sprint(ctx, backlog, "Sprint 13 – Anmeldung", "", 7, 20,
		titled(demoAppBacklog, ids, "Anmeldung mit Passkey", "Wiederherstellung über ein zweites Gerät"), "planned")
	if rel := d.write(ctx, "release", "POST", "/hubs/"+h+"/releases", map[string]any{"name": "App 5.0", "description": "Gastkauf und Passkeys.", "release_on": d.date(21)}); rel != nil {
		d.counts["releases"]++
	}
	passkey := titled(demoAppBacklog, ids, "Passkey im Profil hinzufügen")
	if len(passkey) == 1 {
		d.comment(ctx, "Amelia Hughes", passkey[0], "Android 13 kann Passkeys nur mit aktuellen Play-Diensten – legen wir das als Mindestversion fest?", false)
		d.comment(ctx, "Mehmet Yılmaz", passkey[0], "Ja, der Anteil ohne aktuelle Play-Dienste liegt unter 2 %.", false)
	}
	// The template brings the board and the backlog by epic, the epics' roadmap and the sprint board.
	d.view(ctx, h, "Teilaufgaben nach Story", "KANBAN", onLevel("work_package"), map[string]any{"field": "parent"}, true)
	d.view(ctx, h, "Meine Stories", "LIST_EXPANDED", mineOn("task"), nil, false)
	d.view(ctx, h, "Alle Bugs", "LIST_EXPANDED", map[string]any{"field": "entry_type", "op": "EQ", "value": "bug"}, nil, false)

	d.scrumNeighbours(ctx)
}

// scrumNeighbours are the team's other hubs, each with other products.
func (d *demo) scrumNeighbours(ctx context.Context) {
	if w, fresh := d.hub(ctx, "wiki", "Produkt-Wiki", "Wie das Team arbeitet und was es entschieden hat.", "book-open", "teal"); w != "" {
		if fresh {
			d.products(ctx, w, "KNOWLEDGE", "POSTS")
			d.option(ctx, w, "KNOWLEDGE", "verification", "OFF")
		}
		root, _ := d.page(ctx, "wiki.dod", w, map[string]any{"title": "Definition of Done", "icon": "✅",
			"body": "Eine Story ist fertig, wenn\n\n- der Code geprüft und zusammengeführt ist,\n- die Tests grün sind,\n- die Product Owner sie abgenommen hat."})
		if root != "" {
			d.page(ctx, "wiki.release", w, map[string]any{"title": "So veröffentlichen wir eine Version", "parent_id": root,
				"body": "1. Release-Kandidat am Sprintende\n2. Zwei Tage Testphase\n3. Schrittweise Freigabe in den Stores"})
		}
	}
	if r, fresh := d.hub(ctx, "retro", "Retros und Workshops", "Retrospektiven und Ideen-Workshops des Teams.", "presentation", "violet"); r != "" {
		if fresh {
			d.products(ctx, r, "WHITEBOARD")
			d.option(ctx, r, "WHITEBOARD", "sessions", "ON")
		}
		d.board(ctx, "retro.s11", r, "Retro Sprint 11", []any{
			map[string]any{"id": "f1", "kind": "FRAME", "x": 0, "y": 0, "width": 400, "height": 320, "text": "Was lief gut"},
			map[string]any{"id": "f2", "kind": "FRAME", "x": 420, "y": 0, "width": 400, "height": 320, "text": "Was ändern wir"},
			sticky("s1", 13, 60, "Dunkelmodus zwei Tage früher fertig", "green"),
			sticky("s2", 433, 60, "Review-Termin kollidierte mit dem Release", "amber"),
			sticky("s3", 433, 200, "Wackelige UI-Tests kosteten einen halben Tag", "red"),
		})
	}
	if s, fresh := d.hub(ctx, "support", "App-Support", "Fragen und Fehlermeldungen aus der App.", "life-buoy", "orange"); s != "" {
		if fresh {
			d.products(ctx, s, "WORKFLOWS", "SERVICE_DESK")
			d.option(ctx, s, "SERVICE_DESK", "satisfaction", "OFF")
		}
		inbox := d.collection(ctx, "support.inbox", s, "Anfragen aus der App", "")
		for i, title := range []string{"Gutschein wird nicht angenommen", "Bestellung zweimal abgebucht", "Wie lösche ich mein Konto?"} {
			d.entry(ctx, fmt.Sprintf("support.entry%d", i), inbox, title, entryOptions{assignee: d.who("Sofia Rossi")})
		}
	}
	d.notesHub(ctx, "notes", "Team-Notizen", "Listen und Notizen, ohne weitere Produkte.",
		[]string{"Offsite-Termin finden", "Kaffeemaschine entkalken", "Bücher für die Team-Bibliothek"},
		[][2]string{{"Notizen zum Sprint-Review 11", "- Gastkauf kam gut an\n- Wunsch: Rechnung als PDF in der App"},
			{"Ideen für das Offsite", "Stadtführung, Kochkurs oder Segeln?"}})
}

var demoTrain = []demoWork{
	{title: "Geschäftskunden registrieren sich selbst", level: "epics", kind: "epic", who: "Amelia Hughes", steps: epicRunning, parts: []demoWork{
		{title: "Verifizierte Firmenkonten", level: "capabilities", kind: "capability", who: "Amelia Hughes", parts: []demoWork{
			{title: "Handelsregisterauszug hochladen", level: "features", kind: "feature", who: "Priya Natarajan", steps: featureRunning, dated: true, from: -20, to: 12, parts: []demoWork{
				{title: "Als Konto-Admin lade ich den Auszug als PDF hoch", kind: "train_story", who: "Mehmet Yılmaz", points: 5, done: true, steps: epicDone},
				{title: "Der Upload prüft Format und Größe", kind: "train_story", who: "Mehmet Yılmaz", points: 3, done: true, steps: epicDone},
				{title: "Die Sachbearbeitung sieht offene Prüfungen", kind: "train_story", who: "Sofia Rossi", points: 5}}},
			{title: "Umsatzsteuer-Identifikationsnummer prüfen", level: "features", kind: "feature", who: "Lukas Brandt", dated: true, from: 0, to: 30, parts: []demoWork{
				{title: "Die Nummer gegen das Register prüfen", kind: "train_story", who: "Lukas Brandt", points: 8},
				{title: "Das Ergebnis der Prüfung im Profil zeigen", kind: "train_story", points: 3}}}}},
		{title: "Kolleginnen und Kollegen einladen", level: "features", kind: "feature", who: "Sofia Rossi", done: true, steps: featureDone, dated: true, from: -30, to: -2, parts: []demoWork{
			{title: "Als Konto-Admin lade ich Kollegen per Mail ein", kind: "train_story", who: "Sofia Rossi", points: 3, done: true, steps: epicDone},
			{title: "Beim Einladen eine Rolle wählen", kind: "train_story", who: "Sofia Rossi", points: 5, done: true, steps: epicDone}}},
	}},
	{title: "Sendungen in Echtzeit verfolgen", level: "epics", kind: "epic", who: "Lukas Brandt", steps: epicRunning, parts: []demoWork{
		{title: "Live-Karte im Kundenportal", level: "features", kind: "feature", who: "Mehmet Yılmaz", steps: featureRunning, dated: true, from: -10, to: 25, parts: []demoWork{
			{title: "Die Position alle 60 Sekunden aktualisieren", kind: "train_story", who: "Mehmet Yılmaz", points: 5, done: true, steps: epicDone, parts: []demoWork{
				{title: "Einen Kanal je Sendung öffnen", shape: "WORK_PACKAGE", done: true},
				{title: "Kartenkacheln zwischenspeichern", shape: "WORK_PACKAGE", done: true}}},
			{title: "Die Ankunftszeit aus Verkehrsdaten berechnen", kind: "train_story", who: "Amelia Hughes", points: 8, parts: []demoWork{
				{title: "Verkehrsdaten stündlich laden", shape: "WORK_PACKAGE", who: "Amelia Hughes"}}}}},
		{title: "Benachrichtigung bei Verspätung", level: "features", kind: "feature", dated: true, from: 20, to: 50, parts: []demoWork{
			{title: "Push-Nachricht bei mehr als 30 Minuten Verspätung", kind: "train_story", points: 3}}},
	}},
}

func (d *demo) scaledWorkspace(ctx context.Context) {
	d.modulesOn(ctx)
	if _, held := d.held["hub.train"]; !held {
		d.take(ctx, "scaled_agile", "", false)
	}
	h, fresh := d.hub(ctx, "train", "Release Train Kundenportal", "Drei Teams planen gemeinsam in Planungsintervallen von zehn Wochen.", "train-front", "blue")
	if h == "" {
		return
	}
	if fresh {
		d.take(ctx, "scaled_agile", h, false)
		d.products(ctx, h, "WORKFLOWS", "PLANNING", "TIME")
		d.option(ctx, h, "PLANNING", "estimates", "ON")
		d.option(ctx, h, "PLANNING", "sprints", "ON")
		d.option(ctx, h, "TIME", "timesheets", "ON")
		d.progress(ctx, h)
	}
	backlog := d.collection(ctx, "train.backlog", h, "Train-Backlog", "Epics, Capabilities, Features und die Stories der Teams.")
	ids := d.tree(ctx, "train", backlog, "", "", demoTrain)
	if !fresh || len(ids) < 20 {
		return
	}
	d.sprint(ctx, backlog, "PI 27.1 – Iteration 1", "Firmenkonten: Upload und Einladungen", -21, -8,
		titled(demoTrain, ids, "Als Konto-Admin lade ich den Auszug als PDF hoch", "Der Upload prüft Format und Größe",
			"Als Konto-Admin lade ich Kollegen per Mail ein", "Beim Einladen eine Rolle wählen"), "closed")
	d.sprint(ctx, backlog, "PI 27.1 – Iteration 2", "Prüfungen und Live-Karte", -7, 6,
		titled(demoTrain, ids, "Die Sachbearbeitung sieht offene Prüfungen", "Die Nummer gegen das Register prüfen",
			"Die Position alle 60 Sekunden aktualisieren", "Die Ankunftszeit aus Verkehrsdaten berechnen"), "running")
	if feature := titled(demoTrain, ids, "Umsatzsteuer-Identifikationsnummer prüfen"); len(feature) == 1 {
		d.comment(ctx, "Lukas Brandt", feature[0], "Das Register ist nachts oft nicht erreichbar – wir brauchen eine Warteschlange mit Wiederholung.", false)
	}
	// The template brings the programme board by feature, the features by epic and the roadmap.
	d.view(ctx, h, "Meine Stories", "LIST_EXPANDED", mineOn("task"), nil, false)

	if pi, fresh := d.hub(ctx, "pi", "PI-Planung", "Das Programmboard und die Risiken des Planungsintervalls.", "presentation", "violet"); pi != "" {
		if fresh {
			d.products(ctx, pi, "WHITEBOARD", "POSTS")
		}
		d.board(ctx, "pi.board", pi, "Programmboard PI 27.1", []any{
			map[string]any{"id": "f1", "kind": "FRAME", "x": 0, "y": 0, "width": 380, "height": 320, "text": "Iteration 1"},
			map[string]any{"id": "f2", "kind": "FRAME", "x": 400, "y": 0, "width": 380, "height": 320, "text": "Iteration 2"},
			map[string]any{"id": "f3", "kind": "FRAME", "x": 800, "y": 0, "width": 380, "height": 320, "text": "Risiken (ROAM)"},
			sticky("s1", 13, 60, "Handelsregisterauszug hochladen", "blue"),
			sticky("s2", 413, 60, "Live-Karte im Kundenportal", "blue"),
			sticky("s3", 813, 60, "Register nachts nicht erreichbar – owned: Lukas", "amber"),
		})
	}
	if a, fresh := d.hub(ctx, "arch", "Architektur und Entscheidungen", "Die Zielarchitektur des Portals und warum sie so ist.", "book-open", "teal"); a != "" {
		if fresh {
			d.products(ctx, a, "KNOWLEDGE")
			d.option(ctx, a, "KNOWLEDGE", "translations", "ON")
		}
		root, _ := d.page(ctx, "arch.target", a, map[string]any{"title": "Zielarchitektur Kundenportal", "icon": "🏗️",
			"body": "Das Portal liest Sendungen aus dem Ereignisstrom; jede Ansicht hat ihr eigenes Lesemodell."})
		if root != "" {
			d.page(ctx, "arch.events", a, map[string]any{"title": "Entscheidung: Ereignisse über eine Warteschlange", "parent_id": root,
				"body": "**Status:** angenommen\n\n**Warum:** Die Teams veröffentlichen unabhängig voneinander."})
		}
	}
	d.notesHub(ctx, "notes", "Teamnotizen", "Listen und Notizen, ohne weitere Produkte.",
		[]string{"Raum für das PI-Planning buchen", "Feedback zur letzten Demo sammeln"},
		[][2]string{{"Notizen System-Demo", "Die Live-Karte kam gut an; Wunsch: Filter nach Depot."}})
}

// demoTeams are the team hubs of the portfolio: each epic is part of an initiative of the
// portfolio's hub, by the initiative's place in demoInitiatives.
var demoTeams = []struct {
	key, name, description, icon, color string
	epics                               []demoWork
	of                                  []int
	products                            []string
}{
	{"netz", "Team Netz", "Messstellen, Gateways und Störungen aus dem Netz.", "zap", "orange", []demoWork{
		{title: "Zähler-Gateways anbinden", level: "epics", kind: "epic", who: "Mehmet Yılmaz", steps: epicRunning, dated: true, from: -90, to: 60, parts: []demoWork{
			{title: "Gateway meldet Messwerte alle 15 Minuten", kind: "story", who: "Mehmet Yılmaz", points: 5, steps: storyDone},
			{title: "Zertifikate der Gateways erneuern", kind: "story", who: "Jonas Weber", points: 3, steps: storyDone},
			{title: "Ausfall eines Gateways melden", kind: "story", points: 5, steps: storyRunning}}},
		{title: "Einbautermine planen", level: "epics", kind: "epic", who: "Lukas Brandt", dated: true, from: 30, to: 200, parts: []demoWork{
			{title: "Termine mit den Monteuren abstimmen", kind: "story", who: "Lukas Brandt", points: 8}}},
		{title: "Störungen aus dem Netz automatisch melden", level: "epics", kind: "epic", who: "Mehmet Yılmaz", done: true, steps: epicDone, dated: true, from: -60, to: -10, parts: []demoWork{
			{title: "Störung aus der Leitwarte übernehmen", kind: "story", points: 5, steps: storyDone}}},
	}, []int{0, 0, 2}, []string{"WORKFLOWS", "PLANNING", "KNOWLEDGE"}},
	{"kunden", "Team Kundenservice", "Das Kundenportal und die Wege zu uns.", "users", "green", []demoWork{
		{title: "Anmelden und eigene Daten einsehen", level: "epics", kind: "epic", who: "Sofia Rossi", steps: epicRunning, dated: true, from: -45, to: 45, parts: []demoWork{
			{title: "Anmeldung mit Kundennummer", kind: "story", who: "Sofia Rossi", points: 3, steps: storyDone},
			{title: "Verbrauch der letzten zwölf Monate zeigen", kind: "story", who: "Amelia Hughes", points: 5, steps: storyRunning}}},
		{title: "Abschlag online ändern", level: "epics", kind: "epic", who: "Amelia Hughes", done: true, steps: epicDone, dated: true, from: -60, to: -15, parts: []demoWork{
			{title: "Neuen Abschlag vorschlagen", kind: "story", who: "Amelia Hughes", points: 3, steps: storyDone},
			{title: "Änderung schriftlich bestätigen", kind: "story", points: 2, steps: storyDone}}},
		{title: "Störung per App melden", level: "epics", kind: "epic", who: "Sofia Rossi", dated: true, from: 20, to: 120, parts: []demoWork{
			{title: "Störung mit Foto und Standort melden", kind: "story", points: 8}}},
	}, []int{1, 1, 2}, []string{"WORKFLOWS", "PLANNING", "WHITEBOARD"}},
}

var demoInitiatives = []demoWork{
	{title: "Smarte Zähler bis Ende 2027", level: "initiatives", kind: "initiative", who: "Lukas Brandt", steps: initiativeRunning, dated: true, from: -120, to: 390},
	{title: "Neues Kundenportal", level: "initiatives", kind: "initiative", who: "Amelia Hughes", steps: initiativeRunning, dated: true, from: -60, to: 150},
	{title: "Störungen in einer Stunde beheben", level: "initiatives", kind: "initiative", who: "Priya Natarajan", steps: initiativeRunning, dated: true, from: -30, to: 240},
}

func (d *demo) portfolioWorkspace(ctx context.Context) {
	d.modulesOn(ctx)
	if _, held := d.held["hub.portfolio"]; !held {
		// The portfolio after Scrum: its initiative takes the first rank, above the epic, as a
		// part ranks below its parent in another place.
		d.take(ctx, "scrum_team", "", false)
		d.take(ctx, "portfolio", "", false)
		d.take(ctx, "okr", "", false)
	}
	p, fresh := d.hub(ctx, "portfolio", "Portfolio Digitalisierung", "Die Initiativen, über die die Geschäftsführung entscheidet; ihre Teile liegen bei den Teams.", "compass", "violet")
	if p == "" {
		return
	}
	if fresh {
		d.take(ctx, "portfolio", p, false)
		d.products(ctx, p, "WORKFLOWS", "GOALS", "INSIGHT")
	}
	initiatives := d.collection(ctx, "portfolio.initiatives", p, "Initiativen", "")
	ini := d.tree(ctx, "portfolio", initiatives, "", "", demoInitiatives)
	if fresh {
		// The template brings the initiatives with progress and their roadmap.
		d.view(ctx, p, "Meine Initiativen", "LIST_EXPANDED", mineOn("initiatives"), nil, false)
	}
	for _, team := range demoTeams {
		h, fresh := d.hub(ctx, team.key, team.name, team.description, team.icon, team.color)
		if h == "" {
			continue
		}
		if fresh {
			d.take(ctx, "scrum_team", h, false)
			d.products(ctx, h, team.products...)
			d.progress(ctx, h)
		}
		backlog := d.collection(ctx, team.key+".backlog", h, "Backlog "+team.name, "")
		var ids []string
		for i, epic := range team.epics {
			partOf := ""
			if len(ini) == len(demoInitiatives) {
				partOf = ini[team.of[i]]
			}
			ids = append(ids, d.tree(ctx, fmt.Sprintf("%s.%d", team.key, i), backlog, "", partOf, []demoWork{epic})...)
		}
		if fresh {
			var open []string
			for _, epic := range team.epics {
				open = append(open, titled([]demoWork{epic}, ids, storyTitles(epic, storyRunning)...)...)
			}
			d.sprint(ctx, backlog, "Sprint 8", "", -7, 6, open, "running")
		}
	}
	d.goalsHub(ctx)
	d.notesHub(ctx, "notes", "Notizen Portfolio-Board", "Listen und Notizen, ohne weitere Produkte.",
		[]string{"Budgetrahmen 2027 mit der Kämmerei abstimmen"},
		[][2]string{{"Portfolio-Board 14. November", "- Kundenportal im Plan\n- Zähler: Lieferengpass bei Gateways"}})
}

// storyTitles are the titles of the epic's parts that took exactly the steps named.
func storyTitles(epic demoWork, steps []string) []string {
	var out []string
	for _, part := range epic.parts {
		if slices.Equal(part.steps, steps) {
			out = append(out, part.title)
		}
	}
	return out
}

// goalsHub is a hub of OKR: goals with key results, and the entries that serve them, by goal.
func (d *demo) goalsHub(ctx context.Context) {
	h, fresh := d.hub(ctx, "okr", "Ziele 2027", "Was wir 2027 erreichen wollen und was darauf einzahlt.", "target", "magenta")
	if h == "" {
		return
	}
	if fresh {
		d.take(ctx, "okr", h, false)
		d.products(ctx, h, "WORKFLOWS", "GOALS")
	}
	plan := d.collection(ctx, "okr.plan", h, "Vorhaben", "")
	var entries []string
	for i, title := range []string{"Ablesung per Fernzugriff für 40 000 Zähler", "Selbstbedienung im Portal für Abschläge", "Leitwarte meldet Störungen automatisch"} {
		if id, _ := d.entry(ctx, fmt.Sprintf("okr.entry%d", i), plan, title, entryOptions{entryType: "okr_initiative"}); id != "" {
			entries = append(entries, id)
		}
	}
	year := d.today.Year() + 1
	period := d.period(ctx, fmt.Sprint(year), fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year))
	if period == "" || len(entries) < 3 {
		return
	}
	for i, g := range []struct {
		title, who, status string
		krs                []any
	}{
		{"Jeder Haushalt sieht seinen Verbrauch tagesaktuell", "Lukas Brandt", "ON_TRACK", []any{
			map[string]any{"title": "Zähler mit Fernablesung", "kind": "NUMBER", "start": 4000, "target": 40000, "current": 11500}}},
		{"Kundinnen und Kunden erledigen Anliegen selbst", "Amelia Hughes", "AT_RISK", []any{
			map[string]any{"title": "Anteil der Abschlagsänderungen im Portal", "kind": "PERCENT", "start": 10, "target": 70, "current": 28, "unit": "%"}}},
	} {
		goal, fresh := d.goal(ctx, fmt.Sprintf("okr.%d", i), map[string]any{"period_id": period, "title": g.title, "owner_id": d.who(g.who),
			"status": g.status, "hub_id": h, "key_results": g.krs})
		if fresh {
			d.write(ctx, "goal entries", "POST", "/goals/"+goal+"/entries", map[string]any{"entry_ids": entries[i : i+2]})
		}
	}
}

// demoPlan is the fire station's project plan: phases in phases, work packages and activities,
// each dated, and the hub's own level for the inspections.
var demoPlan = []demoWork{
	{title: "Projektvorbereitung", dated: true, from: -150, to: -90, done: true, who: "Priya Natarajan", parts: []demoWork{
		{title: "Bedarfsplanung mit der Wehrführung", shape: "WORK_PACKAGE", dated: true, from: -150, to: -120, done: true},
		{title: "Grundstück und Baurecht klären", shape: "WORK_PACKAGE", dated: true, from: -125, to: -90, done: true}}},
	{title: "Planung", dated: true, from: -90, to: 40, who: "Priya Natarajan", parts: []demoWork{
		{title: "Entwurfsplanung", dated: true, from: -90, to: -20, done: true, parts: []demoWork{
			{title: "Raumprogramm mit der Wehr abstimmen", shape: "WORK_PACKAGE", dated: true, from: -90, to: -60, done: true},
			{title: "Kosten nach DIN 276 schätzen", shape: "WORK_PACKAGE", dated: true, from: -60, to: -20, done: true}}},
		{title: "Genehmigungsplanung", dated: true, from: -20, to: 40, parts: []demoWork{
			{title: "Bauantrag einreichen", shape: "WORK_PACKAGE", who: "Lukas Brandt", dated: true, from: -20, to: 5, parts: []demoWork{
				{title: "Brandschutzkonzept beilegen", shape: "ACTIVITY", dated: true, from: -20, to: -10, done: true},
				{title: "Stellplatznachweis erstellen", shape: "ACTIVITY", dated: true, from: -10, to: 0},
				{title: "Vollständigkeit vom Bauamt bestätigt", shape: "ACTIVITY", level: "pruefschritt", dated: true, from: 0, to: 5}}},
			{title: "Baugenehmigung liegt vor", kind: "deliverable", dated: true, from: 39, to: 40}}},
	}},
	{title: "Ausführung", dated: true, from: 40, to: 300, who: "Lukas Brandt", parts: []demoWork{
		{title: "Rohbau", dated: true, from: 40, to: 160, parts: []demoWork{
			{title: "Erdarbeiten und Gründung", shape: "WORK_PACKAGE", dated: true, from: 40, to: 70},
			{title: "Rohbau der Fahrzeughalle", shape: "WORK_PACKAGE", dated: true, from: 70, to: 160, parts: []demoWork{
				{title: "Stahlträger montieren", shape: "ACTIVITY", dated: true, from: 70, to: 110},
				{title: "Dach schließen", shape: "ACTIVITY", dated: true, from: 110, to: 160}}}}},
		{title: "Ausbau und Technik", dated: true, from: 160, to: 290, parts: []demoWork{
			{title: "Haustechnik einbauen", shape: "WORK_PACKAGE", dated: true, from: 160, to: 250},
			{title: "Abgasabsaugung der Fahrzeughalle", shape: "WORK_PACKAGE", dated: true, from: 220, to: 290}}}}},
	{title: "Abnahme und Übergabe", dated: true, from: 290, to: 320, who: "Priya Natarajan", parts: []demoWork{
		{title: "Abnahme mit Feuerwehr und Bauaufsicht", shape: "WORK_PACKAGE", dated: true, from: 290, to: 310, parts: []demoWork{
			{title: "Atemschutzwerkstatt abgenommen", shape: "ACTIVITY", level: "pruefschritt", dated: true, from: 300, to: 305},
			{title: "Alarmierung getestet", shape: "ACTIVITY", level: "pruefschritt", dated: true, from: 305, to: 310}}}}},
	{title: "Stahlträger kommen drei Wochen später", level: "log_entry", kind: "risk", who: "Lukas Brandt"},
	{title: "Baugrund schlechter als im Gutachten", level: "log_entry", kind: "issue", who: "Priya Natarajan"},
	{title: "Photovoltaik auf dem Hallendach ergänzen", level: "log_entry", kind: "change_request"},
	{title: "Annahme: Fördermittel bis März bewilligt", level: "log_entry", kind: "raid_item", fields: map[string]any{"raid_kind": "Assumption"}},
}

func (d *demo) classicWorkspace(ctx context.Context) {
	d.modulesOn(ctx)
	if _, held := d.held["hub.station"]; !held {
		d.take(ctx, "classic_project", "", false)
	}
	h, fresh := d.hub(ctx, "station", "Neubau Feuerwache Nord", "Neubau mit sechs Stellplätzen, Atemschutzwerkstatt und Schulungsraum.", "building", "red")
	if h == "" {
		return
	}
	if fresh {
		d.take(ctx, "classic_project", h, false)
		d.products(ctx, h, "WORKFLOWS", "PLANNING", "KNOWLEDGE", "POSTS", "TIME")
		d.option(ctx, h, "WORKFLOWS", "own_levels", "ON")
		d.option(ctx, h, "PLANNING", "baselines", "ON")
		d.option(ctx, h, "TIME", "rates_budgets", "ON")
		d.level(ctx, "pruefschritt", "ACTIVITY", "Prüfschritt", "Prüfschritte", "check", h, 30, false)
		d.ladder(ctx, h, true,
			demoRung{key: "task", shape: "TASK", name: "Phase", children: []string{"work_package"}, standalone: true, board: true, nests: 3, types: []string{"task", "deliverable"}},
			demoRung{key: "log_entry", shape: "TASK", name: "RAID-Eintrag", standalone: true, types: []string{"raid_item", "risk", "issue", "change_request"}},
			demoRung{key: "work_package", shape: "WORK_PACKAGE", name: "Arbeitspaket", children: []string{"activity", "pruefschritt"}},
			demoRung{key: "activity", shape: "ACTIVITY", name: "Aktivität"},
			demoRung{key: "pruefschritt", shape: "ACTIVITY", name: "Prüfschritt"})
	}
	plan := d.collection(ctx, "station.plan", h, "Projektplan", "Phasen, Arbeitspakete und das RAID-Log.")
	ids := d.tree(ctx, "station", plan, "", "", demoPlan)
	if fresh && len(ids) >= 25 {
		for _, pair := range [][2]string{{"Rohbau der Fahrzeughalle", "Erdarbeiten und Gründung"}, {"Erdarbeiten und Gründung", "Bauantrag einreichen"},
			{"Abgasabsaugung der Fahrzeughalle", "Haustechnik einbauen"}} {
			source, target := titled(demoPlan, ids, pair[0]), titled(demoPlan, ids, pair[1])
			if len(source) == 1 && len(target) == 1 {
				d.link(ctx, source[0], target[0], "depends_on")
			}
		}
		d.view(ctx, h, "Offene Risiken", "LIST_EXPANDED", map[string]any{"field": "entry_type", "op": "EQ", "value": "risk"}, nil, true)
		d.view(ctx, h, "Meine Arbeitspakete", "LIST_EXPANDED", mineOn("work_package"), nil, false)
	}
	if w, fresh := d.hub(ctx, "handbook", "Projekthandbuch", "Steckbrief, Beteiligte und Protokolle.", "book-open", "teal"); w != "" {
		if fresh {
			d.products(ctx, w, "KNOWLEDGE", "POSTS")
		}
		root, _ := d.page(ctx, "handbook.brief", w, map[string]any{"title": "Projektsteckbrief", "icon": "📋",
			"body": "**Auftraggeber:** Gemeinde Weserhafen\n\n**Budget:** 6,8 Mio. €\n\n**Fertigstellung:** Herbst " + fmt.Sprint(d.today.Year()+1)})
		if root != "" {
			d.page(ctx, "handbook.minutes", w, map[string]any{"title": "Protokoll Lenkungskreis", "parent_id": root,
				"body": "## Beschlüsse\n\n1. Rahmenterminplan freigegeben\n2. Photovoltaik wird geprüft"})
		}
	}
	if a, fresh := d.hub(ctx, "fleet", "Geräte und Fahrzeuge", "Was die Wehr besitzt und wann es geprüft wird.", "truck", "orange"); a != "" && fresh {
		d.products(ctx, a, "ASSETS")
		d.option(ctx, a, "ASSETS", "register", "ON")
	}
	d.notesHub(ctx, "notes", "Baustellen-Notizen", "Listen und Notizen, ohne weitere Produkte.",
		[]string{"Schlüssel für den Bauzaun nachmachen", "Fotos vom Baufeld ablegen"},
		[][2]string{{"Begehung mit dem Statiker", "Bewehrung im Bereich der Waschhalle nachbessern."}})
}
