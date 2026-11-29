// SPDX-License-Identifier: Apache-2.0
// Scenes of states and reach: states, embed, keys, dark (W-10, W-14, W-12, concept §5.8, L-10).
(function () {
  'use strict';
  const WB = window.WB;
  const { S, E, ic, tile, htile, av, avs, kbd, keys, btn, ib, pin, loz, chip, desk, tab, phone, canvas, note, frame, text, shape, pic, chrome, islTitle, islRight, dock, islZoom, islUndo, menu, pop, toast, P, spec, caret, thumb, selBox, lockmark, layer, conn, nr } = WB;
  const mk = (h) => `<div class="mk">${h}</div>`;
  const L = (inner) => layer(inner, 1400, 900);
  const bannerBar = (tone, icon, html, acts = '', style = '') => `<div class="fb" style="left:50%;transform:translateX(-50%);top:72px;padding:0;${style}"><div class="bnr t-${tone}" style="border:0;border-radius:var(--r-lg)">${ic(icon)}<span>${html}</span>${acts}</div></div>`;

  // ================= states =================
  S.states = () => {
    const reader = desk(canvas(WB.teamBoard({ pins: false }), islTitle({ state: 'read' }) + islRight({ reader: 1 }) + dock({ reader: 1 }) + islZoom() +
      L(selBox(208, 322, 140, 118, { noRot: 1, bare: 1 })) +
      `<span class="tt up" style="left:588px;top:712px;transform:translateX(-50%)"><span class="l1">Du liest dieses Whiteboard</span><span class="l2">Schreiben darf, wer im Hub Produktentwicklung schreibt.</span></span>` + pin(1, 8, 6) + pin(2, 180, 300) + pin(3, 436, 724) + pin(8, 826, 6)));
    const mini = (inner, h = 300) => `<div class="cv" style="block-size:${h}px">${inner}</div>`;
    const locked = note(70, 80, 150, 118, 'violet', 'Teamregeln: Kamera an im Daily', { by: 'LB' }) + lockmark(208, 68) + L(selBox(70, 80, 150, 118, { lock: 1 })) +
      menu(240, 30, [{ i: 'unlock', t: 'Entsperren', k: ['⌘', '⇧', 'L'], hov: 1 }, { i: 'copy', t: 'Kopieren', k: ['⌘', 'C'] }, { i: 'conn', t: 'Verbinden mit …' }, { i: 'comment', t: 'Kommentieren' }], { w: 260 }) +
      `<span class="tt down" style="left:214px;top:210px;transform:translateX(-50%)"><span class="l1">Gesperrt</span><span class="l2">Wird nicht bewegt, geändert oder gelöscht, bis jemand es entsperrt.</span></span>`;
    const offline = islTitle({ state: 'offline' }).replace('class="fb tl"', 'class="fb tl" style="left:var(--sp-200);top:var(--sp-200)"') + note(60, 160, 140, 110, 'green', 'Pairing beibehalten', { by: 'JK' }) + note(216, 160, 140, 110, 'green', 'Demo vor dem Review proben', { by: 'JK' }) +
      `<span class="tt down" style="left:300px;top:70px;transform:translateX(-50%)"><span class="l1">Ohne Verbindung seit 10:31</span><span class="l2">Deine Änderungen sind auf diesem Gerät und gehen hinaus, sobald das Netz da ist.</span></span>`;
    const full = islTitle({}).replace('class="fb tl"', 'class="fb tl" style="left:var(--sp-200);top:var(--sp-200)"') + `<div class="fb" style="left:var(--sp-200);top:72px;padding:0"><div class="bnr t-warn" style="border:0;border-radius:var(--r-lg)">${ic('alert')}<span><b>Dieses Whiteboard ist zu 84 % voll.</b> 4.212 von 5.000 Objekten.</span></div></div>` +
      toast(16, 200, 'Nicht eingefügt: 912 Notizen hätten die 5.000 überschritten. Nichts wurde abgeschnitten.', { tone: 'bad', icon: 'erroric' }).replace('position:absolute;', 'position:absolute;white-space:normal;max-inline-size:620px;');
    const failed = islTitle({ state: 'failed' }).replace('class="fb tl"', 'class="fb tl" style="left:var(--sp-200);top:var(--sp-200)"') + `<div class="fb" style="left:var(--sp-200);top:72px;padding:0;max-inline-size:600px"><div class="bnr t-bad" style="border:0;border-radius:var(--r-lg);white-space:normal">${ic('erroric')}<span><b>Speichern ist fehlgeschlagen.</b> Deine Änderungen bleiben auf diesem Gerät; Hubtask versucht es weiter.</span>${btn('Erneut versuchen', 'fr')}</div></div>`;
    const panels = [P(4, 'A locked object: its mark, and what its menu still offers (W-10)', 0, mini(locked), '', { raw: 1 }), P(5, 'Offline, with unsent changes', 0, mini(offline), 'the state of saving says it in words', { raw: 1 }),
      P(6, 'Nearly full, then the refusal at the limit (W-14)', 0, mini(full), '', { raw: 1 }), P(7, 'A save that failed', 0, mini(failed, 220), '', { raw: 1 })];
    const t = tab(canvas(WB.teamBoard({ pins: false, cursors: false }), chrome({ title: { state: 'offline' }, right: { compact: 1 }, dock: { tablet: 1 }, zoom: { tablet: 1 } }), { x: 12, y: 90, z: 0.68 }) + pin(1, 6, 6));
    const m = phone(WB.phoneTop({ sub: `${ic('eye', 'xs')}Nur lesen · 84 % voll` }), canvas(WB.teamBoard({ pins: false, cursors: false, noTitle: 1 }), WB.phoneIsl() + `<div class="fb dock">${['pointer', 'hand'].map((i, k) => WB.tool(i, '', { touch: 1, on: k === 0 })).join('')}</div>` +
      `<div class="bnr t-warn" style="position:absolute;left:var(--sp-100);right:var(--sp-100);top:64px;box-shadow:var(--shadow-overlay)">${ic('alert')}<span class="small">Dieses Whiteboard ist zu 84 % voll.</span></div>`, { x: -22, y: -10, z: 0.76 }) + pin(2, 6, 6));
    return { d: mk(reader + spec(2, panels)), t, m };
  };
  E.push({ chap: 'reach', id: 'states', title: 'States', where: 'A reader · a locked object · offline · nearly full and the refusal · a failed save',
    widths: 'Drawn at 1440 (all states), 820 (offline: the state word in the title island) and 390 (a reader on a nearly full board: the phone dock keeps select and hand).',
    changes: [
      'A reader: the title island says "Nur lesen" in a glyph and a word; the dock holds select and hand only — no comment tool, since adding a comment needs the right to write entries; the comments stay readable in their pane.',
      'A reader chooses a note: its box has no handles and there is no selection bar, which is a writer\'s (specification-client.md §11.6).',
      'Why: the bubble at the dock names the reason in a sentence (tier D).',
      'A locked object shows its lock mark, named "Gesperrt" and no person: a lock is a yes or no. Its menu holds Entsperren and what still applies — copy, Verbinden mit …, comment — and nothing that would change it (W-10). Delete and cut no longer remove it (S-6).',
      'Offline: "3 Änderungen noch nicht gesendet" in the title island, in a warning surface with its glyph, and the bubble says the changes are on this device.',
      'From four fifths of a limit the board says how full it is, in words; at the limit a paste is refused with its number and nothing is cut (W-14, W-8).',
      'A failed save says so with its consequence and "Erneut versuchen" (focus ring); the changes stay on the device.',
      'A reader\'s top-right island has no "Moderieren": the session pane is a writer\'s; what runs stands in the session bar for everyone.'
    ] });

  // ================= embed =================
  S.embed = () => {
    const boardBlock = `<div class="reg" style="overflow:hidden;margin-block:var(--sp-150) var(--sp-300)"><div class="row" style="padding:var(--sp-100) var(--sp-150);background:var(--bg-surface-sunken);border-block-end:var(--bw-hairline) solid var(--border-subtle)">${tile('whiteboards')}<span class="semi small grow">Retro Sprint 24 · Rahmen „Retro“</span><span class="row cap" style="gap:var(--sp-050);color:var(--status-success-text)"><span style="inline-size:var(--sp-100);block-size:var(--sp-100);border-radius:var(--r-full);background:var(--status-success-accent)"></span>Live</span>${btn('Whiteboard öffnen', 'link')}</div>
      <div class="cv" style="block-size:340px">${canvas(frame(40, 170, 470, 290, 'Retro: Was lief gut, was nicht') + WB.retroNotes({}) + pic(530, 186, 160, 120, 'workshop', { caption: 'Foto vom Workshop' }) + WB.card(530, 340, 160, 64, `<div class="row">${htile('file', 'slate')}<span class="small semi ell">Retro-Notizen.pdf</span></div><span class="cap sub">3 Seiten · 240 KB</span>`, {}), '', { x: -10, y: -128, z: 0.95, style: 'block-size:340px' })}</div></div>`;
    const slash = `<div style="position:relative"><p style="margin:0;color:var(--text-subtle)">/whi${caret}</p>${menu(0, 30, [{ h: 'Hubtask' }, { i: 'frame', t: 'Whiteboard', s: 'Ein Board oder ein Rahmen, live', hov: 1, fr: 1 }, { i: 'grid', t: 'Ansicht einbetten', s: 'Eine gespeicherte Ansicht, live' }, 'sep', { h: 'Blöcke' }, { i: 'image', t: 'Bild oder Datei' }], { w: 320, style: 'position:absolute' })}</div>`;
    const page = `<div style="padding:var(--sp-300) var(--sp-400) var(--sp-800);display:grid;grid-template-columns:minmax(0,1fr) 240px;gap:var(--sp-500)"><article style="max-inline-size:720px;font-size:var(--fs-200);line-height:1.65">
      <div class="row cap sub" style="margin-block-end:var(--sp-300)">${htile('rocket', 'blue')} Produktentwicklung ${ic('chev', 'xs')} <span style="color:var(--text-primary)">Team-Rituale</span><span class="grow"></span>${btn('Bearbeiten', '', 'edit')}</div>
      <h1 style="font-family:var(--font-display);font-size:var(--fs-700);line-height:var(--lh-tight);margin:0 0 var(--sp-200)">Team-Rituale</h1>
      <p>Daily, Refinement, Review und Retro – wie Team Atlas sie hält. Die Retro läuft auf einem Whiteboard; hier ist ihr Stand, live.</p>
      <h2 style="font-size:var(--fs-400);margin:var(--sp-400) 0 var(--sp-100)">Retro</h2>${boardBlock}
      <h2 style="font-size:var(--fs-400);margin:var(--sp-400) 0 var(--sp-100)">Review</h2><p>Das Review liegt ab Sprint 25 eine Stunde früher.</p>${slash}</article>
      <aside class="col" style="gap:var(--sp-100);font-size:var(--fs-090)"><span class="lbl">Auf dieser Seite</span><span class="brand semi">Retro</span><span class="sub">Review</span><span class="sub">Daily</span></aside></div>`;
    const d = desk(page + pin(1, 340, 330) + pin(2, 600, 520) + pin(3, 300, 860), { cur: 'Team-Rituale' }).replace('block-size:900px', 'block-size:1080px');
    return { d };
  };
  E.push({ chap: 'reach', id: 'embed', title: 'A board in a page', where: 'Page "Team-Rituale" with the retro frame embedded · "/" offering Whiteboard',
    widths: 'Drawn at 1440. At 820 and 390 the block takes the reading width and keeps its proportions; it scrolls inside, never the page sideways.',
    changes: [
      'The embedded board is live, framed as every live block with its source and "Whiteboard öffnen".',
      'Pictures and file cards are drawn in the embed (S-14), not empty outlines.',
      'In a page "/" offers "Whiteboard" (L-10); a board\'s address pasted on a line of its own becomes the live board.'
    ] });

  // ================= keys =================
  // Drawn from the one key map, specification-client.md §11.4, and its list "Keys the mockups must show" —
  // no other key. Laid out as Help and shortcuts draws the list of apps/webapp/src/lib/shortcuts.ts: a
  // heading per place a key applies, each row what it does, then its keys, ways to press it joined by "oder".
  S.keys = () => {
    const OR = '<span class="cap sub" style="padding-inline:var(--sp-050)">oder</span>';
    const ks = (spec) => spec.split(' | ').map((way) => way.split(' ').map((k) => kbd(k.replace(/_/g, ' '), false)).join('')).join(OR);
    const g = (title, note, rows) => `<section class="col" style="gap:0"><h3 class="lbl" style="margin:0 0 var(--sp-100)">${title}</h3>${note ? `<span class="cap sub" style="margin-block-end:var(--sp-100)">${note}</span>` : ''}<dl style="margin:0">${rows.map(([t, k]) => `<div class="row" style="justify-content:space-between;gap:var(--sp-200);padding-block:var(--sp-075, var(--sp-050));border-block-end:var(--bw-hairline) solid var(--border-subtle)"><dt class="small">${t}</dt><dd class="keys" style="margin:0;flex:none">${ks(k)}</dd></div>`).join('')}</dl></section>`;
    const col1 = g('Werkzeuge', 'Auf einem Whiteboard ist C das Kommentar-Werkzeug.', [
      ['Auswählen', 'V'], ['Hand', 'H'], ['Notiz', 'N'], ['Form, mit der zuletzt gewählten Umrandung', 'R'], ['Text', 'T'], ['Linie', 'L'], ['Rahmen', 'F'], ['Stift', 'P'], ['Marker', 'M'], ['Radierer', 'E'], ['Kommentar', 'C'], ['Hand, solange gehalten', 'Leertaste']]) +
      g('Auf dem Whiteboard', '', [
      ['Eine Geste beenden, zurück zum Auswählen', 'Esc'], ['Von Objekt zu Objekt', 'Tab | Shift Tab'], ['Alles auswählen', '⌘ A | Ctrl A'], ['Kopieren', '⌘ C | Ctrl C'], ['Ausschneiden', '⌘ X | Ctrl X'], ['Einfügen', '⌘ V | Ctrl V'], ['Verdoppeln', '⌘ D | Ctrl D'],
      ['Rückgängig', '⌘ Z | Ctrl Z'], ['Wiederholen', '⌘ Shift Z | Ctrl Shift Z']]);
    const view = g('Ansicht', '', [['Vergrößern', '⌘ + | Ctrl +'], ['Verkleinern', '⌘ − | Ctrl −'], ['100 %', '⌘ 0 | Ctrl 0'], ['Das ganze Board zeigen', 'Shift 1'], ['Die Auswahl zeigen', 'Shift 2'],
      ['Board bewegen, wenn nichts gewählt ist', '←↑↓→ | Shift ←↑↓→'], ['Auf dem Board finden', '⌘ F | Ctrl F']]);
    const col2 = g('Gewählte Objekte', '', [
      ['Worte bearbeiten, Karte oder Datei öffnen', 'Enter'], ['Löschen, was nicht gesperrt ist', 'Entf'], ['Verschieben um 10', '←↑↓→'], ['Verschieben um 50', 'Shift ←↑↓→'], ['Größe ändern um 10', 'Alt ←↑↓→'], ['Größe ändern um 50', 'Alt Shift ←↑↓→'],
      ['Eine Ebene nach vorn', ']'], ['Eine Ebene nach hinten', '['], ['Ganz nach vorn', 'Shift ]'], ['Ganz nach hinten', 'Shift ['], ['Gruppieren', '⌘ G | Ctrl G'], ['Gruppe lösen', '⌘ Shift G | Ctrl Shift G'], ['Sperren oder entsperren', '⌘ Shift L | Ctrl Shift L'],
      ['Das Menü des Objekts', 'Shift F10'], ['Eine Stimme geben, während abgestimmt wird', '+'], ['Eine Stimme zurücknehmen', '−']]) +
      g('In einer Tabellenzelle', '', [['Zur nächsten Zelle', '←↑↓→ | Tab'], ['Zur vorigen Zelle', 'Shift Tab'], ['Bearbeiten', 'Enter'], ['Leeren', 'Entf'], ['Spalte schmaler, um 8', 'Alt ←'], ['Spalte breiter, um 8', 'Alt →'], ['Zurück zur Tabelle', 'Esc']]) +
      g('Im Suchfeld', '', [['Nächster Treffer', 'Enter'], ['Voriger Treffer', 'Shift Enter'], ['Schließen', 'Esc']]);
    const col3 = g('Beim Schreiben', 'In den Worten einer Notiz, einer Form, eines Textes.', [
      ['Fett', '⌘ B | Ctrl B'], ['Kursiv', '⌘ I | Ctrl I'], ['Durchgestrichen', '⌘ Shift S | Ctrl Shift S'], ['Aufzählung', '⌘ Shift 8 | Ctrl Shift 8'], ['Nummerierung', '⌘ Shift 7 | Ctrl Shift 7'], ['Link', '⌘ K | Ctrl K'], ['Neue Zeile', 'Enter'], ['Fertig, das Objekt bleibt gewählt', 'Esc'],
      ['Verbundenes Kind, in einer Notiz oder Form', 'Tab'], ['Verbundenes Geschwister', '⌘ Enter | Ctrl Enter']]) +
      view +
      g('Im Bereich Rahmen', '', [['Rahmen nach oben', 'Alt ↑'], ['Rahmen nach unten', 'Alt ↓']]) +
      g('Beim Präsentieren', '', [['Nächster Rahmen', '→ | Leertaste'], ['Voriger Rahmen', '←'], ['Erster Rahmen', 'Pos1'], ['Letzter Rahmen', 'Ende'], ['Beenden', 'Esc']]);
    const dlgHtml = `<div class="dlg" style="position:relative;inline-size:1260px;margin:var(--sp-400) auto"><div class="dh"><div class="row"><h2 class="grow">Hilfe und Tastenkürzel</h2>${ib('x')}</div></div>
      <div class="db" style="position:relative"><span class="cap sub">Weiter oben: Hilfe bekommen · Überall · In der Such- und Befehlsliste · In einer Liste oder auf einem Board · Einträge auswählen</span>
      <h3 style="margin:0;font-size:var(--fs-200)">Auf einem Whiteboard</h3>
      <div style="display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:var(--sp-500);align-items:start">${[col1, col2, col3].map((c) => `<div class="col" style="gap:var(--sp-300)">${c}</div>`).join('')}</div>
      <span class="cap sub">Ohne eigene Taste, über die Leiste, das Menü des Objekts und die Befehlsliste: Als Baum ordnen, Im Raster ordnen, Ausrichten, Verteilen, Zeilen und Spalten einer Tabelle, Textgröße, Um 90° drehen, Verbinden mit …, Aufgabe daraus, Zur Abhängigkeit machen, Präsentieren, Exportieren, Importieren … und alles unter Einfügen.</span></div></div>`;
    return { d: `<div class="mk" style="background:var(--bg-scrim);padding-block:var(--sp-050)">${dlgHtml}${pin(1, 70, 150)}${pin(2, 70, 1100)}</div>` };
  };
  E.push({ chap: 'reach', id: 'keys', title: 'Hilfe und Tastenkürzel: the board', where: '? on a board · the board\'s part of Help and shortcuts',
    widths: 'Drawn at 1440. At 820 two columns; at 390 one column in a full-screen dialog.',
    changes: [
      'The board\'s keys in the one list (shortcuts.ts, scope board), drawn as Help and shortcuts draws every list: a heading per place the keys apply, each row what it does and its keys, ways to press joined by "oder" — ⌘ and Ctrl both, as the palette\'s key is drawn today. Every key here is in specification-client.md §11.4, and no other: the tools, the board, chosen objects, a table cell, the writing field, the find field, the frames pane, presenting. "On a board, C is the comment tool" stands under Werkzeuge, as the conflict table asks.',
      'Below, the acts that have no key of their own, so a reader does not look for one.'
    ] });

  // ================= dark =================
  S.dark = () => {
    const b = S.board();
    const wrap = (h) => `<div data-theme="dark" style="background:var(--bg-canvas)">${h}</div>`;
    return { d: wrap(b.d), m: wrap(b.m) };
  };
  E.push({ chap: 'reach', id: 'dark', title: 'The board in the dark theme', where: 'Scene board, drawn with the dark half of the tokens',
    widths: 'Drawn at 1440 and 390; every other scene draws dark too with "Dark" above.',
    changes: [
      'Notes take the dark label pairs with their light text; islands stay opaque bg-raised a step lighter than the canvas; the dot grid stays faint; focus ring, selection and handles keep 3:1.'
    ] });
})();
