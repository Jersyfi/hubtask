// SPDX-License-Identifier: Apache-2.0
// Scenes of the objects: text, connect, table, tree, frames, media, and of finding and arranging:
// arrange, find (concept §5.2–§5.8, §6.2, §6.5, §6.6).
(function () {
  'use strict';
  const WB = window.WB;
  const { S, E, ic, tile, av, avs, kbd, keys, btn, ib, pin, loz, desk, tab, phone, canvas, note, shape, text, frame, entryCard, pageCard, pic, tableObj, conn, clabel, layer, strokeP, cursor, cpin,
    chrome, islTitle, islRight, dock, islUndo, islZoom, bar, tip, tipIn, menu, pop, swatches, outlineIcon, selBox, marqueeBox, lockmark, pane, toast, dialog, P, spec, caret, thumb } = WB;
  const mk = (html) => `<div class="mk">${html}</div>`;
  const L = (inner) => layer(inner, 1400, 900);
  const fmtBar = (x, y, o = {}) => bar(x, y, [{ t: o.size || 'M', i: 'textsz', caret: 1 }, 'sep', { i: 'bold', on: o.bold, tip: o.tipB ? tipIn('Fett', '', ['⌘', 'B']) : '' }, { i: 'italic' }, { i: 'strike' }, 'sep', { i: 'list', on: o.list }, { i: 'aleft' }, 'sep', { i: 'link' }, { i: 'emoji' }]);
  const editRing = (x, y, w, h) => `<rect x="${x - 2}" y="${y - 2}" width="${w + 4}" height="${h + 4}" rx="5" style="fill:none;stroke:var(--accent-primary);stroke-width:2"/>`;

  // ================= text =================
  S.text = () => {
    const noteTxt = `Mittwoch ohne Termine – <b>ab Sprint 25</b>${caret} ausprobieren und nach zwei Wochen prüfen`;
    const panels = [
      P(1, 'Editing in place at 100 %', 300, note(230, 110, 200, 150, 'amber', noteTxt, { by: 'AH' }) + L(editRing(230, 110, 200, 150)) + fmtBar(130, 50, { bold: 1, tipB: 1 }), 'the field draws the words where the board draws them'),
      P(2, 'The same note at 50 %: the same wrap', 300, canvas(note(500, 260, 200, 150, 'amber', noteTxt, { by: 'AH' }) + L(editRing(500, 260, 200, 150)), fmtBar(150, 70, { bold: 1 }) + `<span class="chip" style="position:absolute;right:var(--sp-150);bottom:var(--sp-150)">50 %</span>`, { z: 0.5, x: 30, y: 10, style: 'block-size:300px' }), '', { raw: 1 }),
      P(3, 'Five sizes, side by side (W-9)', 220, [['S', 'S · 12', 40], ['M', 'M · 14', 130], ['L', 'L · 18', 230], ['XL', 'XL · 24', 350], [32, '32 … 144', 490]].map(([s, l, x]) => text(x, 70, 160, 'Aa Retro', { size: s, bold: s === 32, h: 60 }) + `<span class="cap sub mono" style="position:absolute;left:${x}px;top:150px">${l}</span>`).join(''), 'M is what every object had; an old board looks as it did'),
      P(4, 'A bulleted list in a shape', 220, shape(190, 40, 300, 150, 'rounded', `<div style="text-align:start"><b>Anmelden mit</b><ul><li>Passkey</li><li>QR-Code fürs Handy</li><li>Passwort, als letzter Weg</li></ul></div>`, { fill: 'blue' })),
      P(5, 'A mention and a Hubtask reference as chips', 220, note(170, 40, 330, 140, 'violet', `<span class="ment person">@Jana</span> bucht den Raum für Mittwoch. Hängt an <span class="ment">${tile('work')}<span class="mono">TAMA-31</span></span>`, { by: 'LB' })),
      P(6, 'A note grows downwards with its words — nothing is cut (W-8)', 300, note(110, 40, 160, 120, 'orange', 'Review-Termin kollidierte mit dem Release', { by: 'JK' }) +
        note(380, 40, 160, 214, 'orange', 'Review-Termin kollidierte mit dem Release. Nächstes Mal den Termin eine Woche vorher mit Lukas abstimmen und im Kalender des Teams festhalten.', { by: 'JK' }) +
        L(`<rect x="380" y="40" width="160" height="120" rx="4" style="fill:none;stroke:var(--accent-signature);stroke-dasharray:4 3"/><path d="M560 160 V250" style="stroke:var(--accent-signature);stroke-width:1.5"/>${WB.head('arrow', 560, 252, 90, 'var(--accent-signature)')}`) + `<span class="cap sub" style="position:absolute;left:572px;top:196px">wächst</span>`),
      P(7, 'A text scaled by its corner: the words grow', 230, text(60, 70, 200, 'Was lief gut?', { size: 'L', bold: 1 }) + `<span class="cap sub mono" style="position:absolute;left:60px;top:120px">vorher · L 18</span>` +
        text(330, 58, 290, 'Was lief gut?', { size: 26, bold: 1, h: 44 }) + L(selBox(330, 58, 230, 40, { noRot: 1 }) + `<circle cx="560" cy="98" r="9" style="fill:var(--accent-primary);opacity:.25"/>`) + `<span class="cap sub mono" style="position:absolute;left:330px;top:120px">nachher · 26 · Ecke gezogen, eine ganze Zahl</span>`),
      P(8, 'A text re-wrapped by its side: the words keep their size', 230, text(60, 60, 280, 'Nächstes Mal: das Review vor den Release legen', { size: 'M', h: 40 }) + `<span class="cap sub mono" style="position:absolute;left:60px;top:120px">vorher · 280 breit · M 14</span>` +
        text(400, 50, 150, 'Nächstes Mal: das Review vor den Release legen', { size: 'M', h: 70 }) + L(selBox(400, 50, 150, 64, { noRot: 1 }) + `<circle cx="551" cy="82" r="9" style="fill:var(--accent-primary);opacity:.25"/>`) + `<span class="cap sub mono" style="position:absolute;left:400px;top:150px">nachher · 150 breit · M 14</span>`)
    ];
    return { d: mk(spec(2, panels)) };
  };
  E.push({ chap: 'objects', id: 'text', title: 'Text', where: 'A note edited in place, the sizes, the formats, a note that grew, a text scaled and re-wrapped',
    widths: 'Drawn at 1440. Unchanged at 820. At 390 the format bar stands above the keyboard, as a page\'s writing bar does.',
    changes: [
      'Editing happens in place: the field draws the words at the size, wrap and place the board draws them (S-3). The small format bar above: text size, bold, italic, strike, list, align, link, emoji (specification-client.md §4.5). Its tooltip shows the key (⌘B).',
      'At 50 % the field is drawn at 50 % too; the words wrap at the same places.',
      'Text sizes S 12, M 14, L 18, XL 24, then 32 to 144 for titles. M is the size every object has today.',
      'A shape holds a bulleted list: one level, no nesting.',
      'A mention and a hubtask: reference inside a note are drawn as their chips.',
      'A note grows downwards with its words; nothing shrinks or is cut. The dashed outline is where it stood before.',
      'A text object dragged by its corner scales: the words grow (#1919). The size is stored as a whole number from 12 to 144.',
      'Dragged by its side it re-wraps: the words keep their size.'
    ] });

  // ================= connect =================
  S.connect = () => {
    const A = (x, y, t, c = 'blue') => shape(x, y, 130, 56, 'process', t, { fill: c });
    const sideDots = (x, y, w, h, on = -1) => [[x + w / 2, y], [x + w, y + h / 2], [x + w / 2, y + h], [x, y + h / 2]].map(([a, b], k) => `<circle cx="${a}" cy="${b}" r="${k === on ? 7 : 5}" style="fill:${k === on ? 'var(--accent-primary)' : 'var(--bg-surface)'};stroke:var(--accent-primary);stroke-width:2"/>`).join('');
    const panels = [
      P(1, 'A chosen object: four handles at its sides', 240, A(180, 90, 'Passkey anbieten') + L(selBox(180, 90, 130, 56, { noRot: 1, sides: 1, sideOn: 1 })) + tip(420, 152, 'Ziehen verbindet', 'Klick setzt eine verbundene Kopie', '', 'down'), 'chosen, never on hover: a touch screen has no hover'),
      P(2, 'Dragging: the target lights up, its side is marked', 220, A(80, 80, 'Passkey anbieten') + shape(440, 60, 150, 90, 'decision', 'Gerät bekannt?', { fill: 'amber' }) +
        L(sideDots(80, 80, 130, 56, 1) + `<path d="M210 108 C 300 108, 340 105, 438 105" style="fill:none;stroke:var(--accent-primary);stroke-width:2;stroke-dasharray:6 4"/><rect x="436" y="56" width="158" height="98" rx="6" style="fill:none;stroke:var(--accent-primary);stroke-width:2"/><circle cx="440" cy="105" r="8" style="fill:var(--accent-primary)"/>`) + `<span class="chip" style="position:absolute;left:470px;top:166px">${ic('arrowl', 'xs')}Links</span>`),
      P(3, 'Released on the empty board: what to put there', 330, A(60, 100, 'Mit Passkey anmelden', 'green') + L(conn({ pts: [[190, 128], [360, 128]], sel: 1 })) +
        menu(404, 30, [{ h: 'Hier hinsetzen' }, { i: 'note', t: 'Notiz', hov: 1 }, { raw: outlineIcon('rounded', 18, 12), t: 'Form', s: 'die zuletzt gewählte: Abgerundet' }, { i: 'text', t: 'Text' }, { raw: outlineIcon('process', 18, 12), t: 'Kopie davon' }, 'sep', { i: 'line', t: 'Nur die Linie', s: 'Das Ende bleibt frei' }], { w: 240 })),
      P(4, 'Six heads', 300, [['none', 'Keine'], ['arrow', 'Pfeil'], ['triangle', 'Dreieck'], ['circle', 'Kreis'], ['diamond', 'Raute'], ['bar', 'Strich']].map(([h, n], k) => L(conn({ pts: [[90, 40 + k * 42], [330, 40 + k * 42]], end: h })) + `<span class="small" style="position:absolute;left:360px;top:${30 + k * 42}px">${n}</span>`).join('')),
      P(5, 'Three routes; an end keeps the side it was dropped on', 300, [0, 220, 440].map((ox, k) => shape(ox + 20, 60, 100, 44, 'process', 'Start', { fill: 'paper', size: 'S' }) + shape(ox + 100, 210, 100, 44, 'process', 'Ziel', { fill: 'paper', size: 'S' }) +
          `<span class="chip" style="position:absolute;left:${ox + 20}px;top:20px">${['Gerade', 'Gewinkelt · unten → links', 'Gebogen · rechts → oben'][k]}</span>`).join('') +
        L(conn({ pts: [[90, 104], [140, 208]] }) + conn({ pts: [[290, 104], [290, 232], [318, 232]], end: 'triangle' }) + conn({ pts: [[560, 82], [640, 82], [590, 150], [590, 208]], curve: 1 }))),
      P(6, 'The label, edited like any text (double click or ↵)', 320, A(60, 120, 'Gerät bekannt?', 'amber') + A(470, 120, 'Mit Passkey anmelden', 'green') + L(conn({ pts: [[190, 148], [468, 148]], end: 'triangle', sel: 1 })) + clabel('ja, mit Passkey', 330, 148, { edit: 1 }) + bar(190, 60, [{ t: 'M', i: 'textsz', caret: 1 }, { i: 'bold' }, { i: 'italic' }, 'sep', { i: 'link' }]) +
        `<span class="cap sub" style="position:absolute;left:60px;top:240px">Ein Verbinder wird gewählt, an einem Ende neu angehängt und gelöscht.</span>`),
      P(7, 'A free line: two free ends, drawn with L on the empty board', 220, L(conn({ pts: [[120, 160], [520, 70]], end: 'arrow', dash: 1, sel: 1 })) + bar(60, 18, [{ i: 'line' }, { t: 'Gerade', caret: 1 }, { t: '—', caret: 1 }, { t: '→', caret: 1 }, { i: 'caption' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }]), '', { span: 1 })
    ];
    return { d: mk(spec(2, panels)) };
  };
  E.push({ chap: 'objects', id: 'connect', title: 'Connectors and lines', where: 'Handles, a drag to a side, the menu on the empty board, heads, routes, a label, a free line',
    widths: 'Drawn at 1440. Unchanged at 820. At 390 a connector is drawn with "Verbinden mit …" from the object\'s menu, as today.',
    changes: [
      'A chosen note, shape, text or card shows four handles 16 px outside its sides — on the chosen object, never on hover, since a touch screen has no hover. Dragging one draws a connector, a click puts a connected copy. This panel draws a step, which does not turn; on a turnable object the top handle and the rotate handle (24 px above the top side) would stand on one spot, an open point of the specification.',
      'While dragging, the target is ringed and the side the end will keep is marked — here "Links".',
      'Released on the empty board, a small menu at the point offers Notiz, Form (the last outline), Text, Kopie davon, Nur die Linie; the arrows choose, Enter puts, Escape leaves the line with a free end.',
      'Six heads at each end: none, arrow, triangle, circle, diamond, bar.',
      'Three routes: straight, angled (leaves and enters at right angles to its sides), curved.',
      'The label is edited like any text, with the format bar; the connector is chosen with handles at its ends to re-attach.',
      'The line tool draws a line with two free ends; its bar is the connector\'s.'
    ] });

  // ================= table =================
  S.table = () => {
    const rows = [['Maßnahme', 'Wer', 'Bis', 'Stand'], ['UI-Tests in Quarantäne-Lauf', 'Sven', '4. Dez.', 'läuft'], [`Review eine Stunde früher${caret}`, 'Jana', '2. Dez.', 'offen'], ['Mittwoch ohne Termine', 'Amelia', '11. Dez.', 'offen'], ['Retro-Format wechseln', 'Lukas', '18. Dez.', 'offen']];
    const edge = (x, y, vert) => `<span class="ib" style="position:absolute;left:${x}px;top:${y}px;inline-size:var(--sp-300);block-size:var(--sp-300);border-radius:var(--r-full);background:var(--accent-primary-subtle);color:var(--text-brand);border-color:var(--accent-primary)">${ic('plus', 's')}</span>`;
    const main = tableObj(80, 70, [240, 110, 100, 90], rows, { edit: [2, 0], drag: 1 }) + L(selBox(80, 70, 540, 170, { noRot: 1, noSideHandles: 1 })) +
      edge(632, 140) + edge(338, 252) + `<span class="cap sub" style="position:absolute;left:662px;top:144px">Spalte</span><span class="cap sub" style="position:absolute;left:372px;top:256px">Zeile</span>` +
      `<div class="lcur" data-p="slate" style="left:428px;top:70px"><svg viewBox="0 0 16 16"><path d="M1 8h14M4 5l-3 3 3 3M12 5l3 3-3 3" style="fill:none;stroke:var(--text-primary);stroke-width:1.5"/></svg></div>` +
      bar(80, 14, [{ i: 'table', t: 'Kopfzeile', on: 1 }, { t: 'M', i: 'textsz', caret: 1 }, 'sep', { i: 'plus', t: 'Zeile' }, { i: 'plus', t: 'Spalte' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }], { style: 'display:none' });
    // the first row's handle, so the menu shows all it can hold (Kopfzeile is the first row's only)
    const rowMenu = tableObj(80, 50, [240, 110, 100], rows.map((r) => r.slice(0, 3)).slice(0, 4)) + `<span class="ib hov" style="position:absolute;left:50px;top:55px;inline-size:var(--sp-300);block-size:var(--sp-300)">${ic('grip', 's')}</span>` +
      L(`<rect x="80" y="50" width="450" height="34" style="fill:color-mix(in srgb, var(--accent-primary) 10%, transparent);stroke:var(--accent-primary);stroke-width:1.5"/>`) +
      menu(80, 96, [{ i: 'chevu', t: 'Zeile darüber einfügen' }, { i: 'chevd', t: 'Zeile darunter einfügen' }, 'sep', { i: 'table', t: 'Kopfzeile', end: ic('check', 's'), on: 1 }, 'sep', { i: 'trash', t: 'Zeile entfernen', dan: 1 }], { w: 260 });
    // the paste's own small menu at the paste point: the three of values_as; Escape pastes nothing (§7.5)
    const pasteMenu = `<div class="cv" style="block-size:400px"><span class="lcur" data-p="slate" style="left:70px;top:44px"><svg viewBox="0 0 16 16"><path d="M1 1l5 14 2-6 6-2z"/></svg></span>${menu(84, 60, [{ h: 'Eingefügt: 4 Zeilen × 3 Spalten' }, { i: 'table', t: 'Als Tabelle', s: '4 × 3, die erste Zeile als Kopfzeile', hov: 1 }, { i: 'list', t: 'Eine Notiz je Zeile', s: '4 Notizen' }, { i: 'grid', t: 'Eine Notiz je Zelle', s: '12 Notizen, im Raster' }, 'sep', { raw: '<span></span>', t: '<span class="cap sub">Esc fügt nichts ein</span>' }], { w: 300 })}</div>`;
    const panels = [P(1, 'A table: a cell edited, rows and columns added from their edges, a column line dragged', 300, main, '', { span: 2 }), P(2, 'The menu of a row', 400, rowMenu), P(3, 'Values pasted from a spreadsheet: the paste\'s own small menu', 0, pasteMenu, '', { raw: 1 })];
    return { d: mk(spec(2, panels)) };
  };
  E.push({ chap: 'objects', id: 'table', title: 'Tables', where: 'A table of measures · its edges · a row\'s menu · values pasted',
    widths: 'Drawn at 1440. Unchanged at 820. At 390 a table is read and its cells edited; rows and columns come from the row\'s menu.',
    changes: [
      'A table with a head row; a cell being edited (the caret, an accent edge); Tab and the arrows move between cells. A ＋ at the right edge adds a column, one at the foot a row. The column line is dragged to widen it; Alt with ← or → on a chosen cell does the same by 8.',
      'Each row has a handle at its start that opens its menu: Zeile darüber einfügen, Zeile darunter einfügen, Kopfzeile (the first row only), Zeile entfernen; a column\'s handle the same for left and right. None has a key of its own; the menu and the table\'s bar reach them.',
      'Values pasted from a spreadsheet on the empty board open the paste\'s own small menu at the paste point: Als Tabelle, Eine Notiz je Zeile, Eine Notiz je Zelle, with what each makes. Escape closes it and pastes nothing.'
    ] });

  // ================= tree =================
  // Keys from specification-client.md §5.6 and §11.4: in a note's or a shape's field Tab puts a connected
  // child, Ctrl/⌘ Enter a connected sibling, Escape commits. Tidy as tree has no key (§11.4).
  S.tree = () => {
    const W = 96; const H = 40;
    const nd = (x, y, t, o = {}) => shape(x, y, o.w || W, H, 'rounded', t, { fill: o.c || 'paper', size: 'S' });
    const ring = (x, y, w = W) => editRing(x, y, w, H);
    const elbow = (a, b) => conn({ pts: [[a[0], a[1]], [(a[0] + b[0]) / 2, a[1]], [(a[0] + b[0]) / 2, b[1]], [b[0] - 2, b[1]]] });
    // the key just pressed, drawn as an annotation beside the object (not product chrome)
    const pressed = (x, y, ks, what) => `<div style="position:absolute;left:${x}px;top:${y}px;display:flex;align-items:center;gap:var(--sp-050);padding:var(--sp-050) var(--sp-100);border-radius:var(--r-md);background:var(--accent-signature);color:var(--text-inverse);font-size:var(--fs-075);font-weight:var(--fw-semibold);box-shadow:var(--shadow-raised)">${ks.map((k) => `<span class="kbd" style="background:var(--bg-raised);color:var(--text-primary)">${k}</span>`).join('<span>+</span>')}<span>${what}</span></div>`;
    const P0 = { x: 16, y: 70 }; const CX = 16 + W + 80;
    const root = (t = `Onboarding`) => nd(P0.x, P0.y, `<b>${t}</b>`, { c: 'violet' });
    const from = [P0.x + W, P0.y + H / 2];
    const kid = (k) => [CX, P0.y + k * (H + 24) + H / 2];
    const step1 = root(`Onboarding${caret}`) + L(ring(P0.x, P0.y)) + pressed(P0.x, P0.y + H + 16, ['Tab'], 'Kind');
    const step2 = root() + nd(CX, P0.y, `Tag 1${caret}`) + L(elbow(from, kid(0)) + ring(CX, P0.y)) + pressed(CX - 40, P0.y + H + 16, ['⌘', '↵'], 'Geschwister');
    const step3 = root() + nd(CX, P0.y, 'Tag 1') + nd(CX, P0.y + 64, `Konten${caret}`) + L(elbow(from, kid(0)) + elbow(from, kid(1)) + ring(CX, P0.y + 64)) + pressed(CX - 40, P0.y + 64 + H + 16, ['⌘', '↵'], 'Geschwister');
    const step4 = root() + nd(CX, P0.y, 'Tag 1') + nd(CX, P0.y + 64, 'Konten') + nd(CX, P0.y + 128, 'Buddy') + L(elbow(from, kid(0)) + elbow(from, kid(1)) + elbow(from, kid(2)) + selBox(CX, P0.y + 128, W, H, { noRot: 1, bare: 1 })) + pressed(P0.x, P0.y + 128 + 6, ['Esc'], 'fertig');
    const grow = spec(4, [
      P(1, 'In a shape\'s field: Tab', 290, step1),
      P(2, 'A connected child; then ⌘ ↵', 290, step2),
      P(3, 'A connected sibling; ⌘ ↵ again', 290, step3),
      P(4, 'Esc: committed, the last one chosen', 290, step4)
    ]);
    // Tidy as tree: the bar's ⋯ (the object's menu), three directions, no key
    const menuPanel = nd(60, 120, '<b>Onboarding</b>', { c: 'violet' }) + L(selBox(60, 120, W, H, { noRot: 1 })) +
      bar(20, 40, [{ i: 'shape', caret: 1, t: '' }, { sw: 'violet', sq: 1 }, { i: 'line' }, { t: 'S', i: 'textsz', caret: 1 }, 'sep', { i: 'bold' }, { i: 'italic' }, 'sep', { i: 'acenter' }, 'sep', { i: 'comment' }, { i: 'lock' }, { t: 'Aufgabe daraus', i: 'entry', cls: '' }, { i: 'more', on: 1 }]) +
      menu(380, 92, [{ i: 'conn', t: 'Verbinden mit …' }, { i: 'rotate', t: 'Um 90° drehen' }, 'sep', { i: 'tree', t: 'Als Baum ordnen', end: ic('chev', 's'), hov: 1 }, 'sep', { i: 'copy', t: 'Verdoppeln', k: ['⌘', 'D'] }, { i: 'trash', t: 'Löschen', dan: 1, k: 'Entf' }], { w: 240 }) +
      menu(626, 150, [{ raw: '<span></span>', t: 'Nach rechts', hov: 1 }, { raw: '<span></span>', t: 'Nach unten' }, { raw: '<span></span>', t: 'Zu beiden Seiten' }], { w: 210 });
    const names = ['Tag 1', 'Konten', 'Buddy', 'Geräte'];
    const before = nd(110, 120, '<b>Onboarding</b>', { c: 'violet' }) + nd(14, 40, names[0]) + nd(212, 26, names[1]) + nd(30, 222, names[2]) + nd(206, 204, names[3]) +
      L(conn({ pts: [[120, 120], [90, 82]] }) + conn({ pts: [[200, 120], [240, 68]] }) + conn({ pts: [[130, 160], [96, 220]] }) + conn({ pts: [[190, 160], [228, 202]] }));
    const mini = (dir) => {
      if (dir === 'r') return nd(16, 126, '<b>Onboarding</b>', { c: 'violet' }) + names.map((t, k) => nd(206, 30 + k * 64, t)).join('') + L(names.map((t, k) => elbow([112, 146], [206, 50 + k * 64])).join(''));
      if (dir === 'd') return nd(113, 40, '<b>Onboarding</b>', { c: 'violet' }) + names.map((t, k) => nd(4 + k * 80, 170, t, { w: 76 })).join('') +
        L(names.map((t, k) => conn({ pts: [[161, 80], [161, 124], [42 + k * 80, 124], [42 + k * 80, 168]] })).join(''));
      return nd(117, 126, '<b>Onboarding</b>', { c: 'violet', w: 88 }) + [0, 1].map((k) => nd(4, 70 + k * 112, names[k], { w: 88 })).join('') + [2, 3].map((k) => nd(230, 70 + (k - 2) * 112, names[k], { w: 88 })).join('') +
        L([0, 1].map((k) => conn({ pts: [[117, 146], [104, 146], [104, 90 + k * 112], [94, 90 + k * 112]] })).join('') + [0, 1].map((k) => elbow([205, 146], [230, 90 + k * 112])).join(''));
    };
    const tidy = spec(2, [P(5, '"Als Baum ordnen" in the object\'s menu (⋯ in the bar, a right click, ⇧F10)', 300, menuPanel, 'no key of its own', { span: 2 })], { style: 'padding-block:0' });
    const results = spec(4, [P(6, 'Before', 300, before), P(7, 'Nach rechts', 300, mini('r')), P(8, 'Nach unten', 300, mini('d')), P(9, 'Zu beiden Seiten', 300, mini('b'))]);
    return { d: mk(grow + tidy + results) };
  };
  E.push({ chap: 'objects', id: 'tree', title: 'Trees: mind maps and outlines', where: 'A mind map grown by keys while typing · "Als Baum ordnen" in three directions',
    widths: 'Drawn at 1440. Unchanged at 820. At 390 there is no keyboard: the side handles of a chosen object put a connected copy, and "Als Baum ordnen" is in the object\'s menu.',
    changes: [
      'In the field of a note or a shape, Tab commits and puts a connected child, 80 to the right and centred on its parent, its field open. The red marks beside the objects show the key just pressed; they are annotations, not product.',
      'In the child\'s field, Ctrl/⌘ Enter commits and puts a connected sibling: after the current object along the cross axis (24 apart), connected to the same parent. Enter alone stays a new line.',
      'Again: each new object comes with an angled connector, an arrow at its end, the sides facing.',
      'Escape commits and leaves the last object chosen. Outside the field, Tab walks the objects and Enter opens the words, as before (WCAG 2.1.1).',
      '"Als Baum ordnen" is in the object\'s menu — reached by ⋯ in the bar, a right click, a long press or Shift+F10 — with three directions. It lays out everything connected to the chosen object, runs only when asked, and has no key.',
      'A tree as people leave it.',
      'Nach rechts.',
      'Nach unten.',
      'Zu beiden Seiten. An outline brought in from a file is laid out with the same act.'
    ] });

  // ================= frames =================
  const frameRows = [['Lief gut', 'retro', 3], ['Lief nicht gut', 'mad', 3], ['Nächstes Mal', 'kanban', 4], ['Anmeldung mit Passkey', 'flow', 7]];
  S.frames = () => {
    const tb = WB.teamBoard({ cursors: false, pins: false, noStroke: true }).replace(/<svg class="ob note-o" data-p="(green|lime|orange|red)"/g, '$&');
    // the retro frame carried 60 px right and 30 down: drawn at its new place, its old place dashed
    const ghost = L(`<rect x="40" y="170" width="470" height="290" rx="8" style="fill:none;stroke:var(--border-strong);stroke-dasharray:6 5"/>`);
    const moved = WB.teamBoard({ cursors: false, pins: false, noStroke: true });
    const world = moved.replace(/<svg class="ob[^>]*style="left:(\d+)px;top:(\d+)px;/g, (m, x, y) => (+y >= 170 && +y < 460 && +x < 520 ? m.replace(`left:${x}px;top:${y}px;`, `left:${+x + 60}px;top:${+y + 30}px;`) + '' : m))
      .replace('style="left:40px;top:148px"', 'style="left:100px;top:178px"');
    const lift = '<style>.carry .note-o{box-shadow:var(--shadow-overlay)}</style>';
    const paneBody = `<span class="cap sub">In dieser Reihenfolge präsentiert. Ziehen ordnet um, ebenso ⋯ und ${kbd('Alt ↑')} ${kbd('Alt ↓')} auf einer Zeile.</span>
      ${frameRows.map(([n, k, c], i) => `<div class="row" style="padding:var(--sp-100);border-radius:var(--r-md);border:var(--bw-hairline) solid ${i === 1 ? 'var(--accent-primary)' : 'var(--border-subtle)'};background:var(--bg-surface);${i === 1 ? 'box-shadow:var(--shadow-overlay);transform:translateX(var(--sp-100))' : ''}">
        <span class="subtle">${ic('grip', 's')}</span><span class="mono sub">${i + 1}</span>${thumb(k, 48, { style: 'inline-size:76px;border-radius:var(--r-sm);flex:none' })}
        <span class="col grow" style="gap:0">${i === 2 ? `<span class="fld focus" style="min-block-size:var(--sp-400)">Nächstes Mal${caret}</span>` : `<span class="med ell">${n}</span>`}<span class="cap sub">${c} Objekte</span></span>${ib('more', { on: i === 3 })}</div>`).join('')}
      ${menu(96, 378, [{ i: 'edit', t: 'Umbenennen' }, { i: 'present', t: 'Ab hier präsentieren' }, 'sep', { i: 'chevu', t: 'Nach oben', k: 'Alt ↑', hov: 1 }, { i: 'chevd', t: 'Nach unten', k: 'Alt ↓', dis: 1 }], { w: 240 })}`;
    const d = desk(`<div class="carry" style="block-size:100%">${lift}${canvas(world + ghost + `<span class="flabel grab" style="left:100px;top:178px">${ic('move', 'xs')}Retro: Was lief gut, was nicht</span>` + cursor(160, 186, 'JK').replace('<b>Jana</b>', '<b>Du</b>'),
      chrome({ zoom: { on: 'frames' }, right: {} }) + pane('Rahmen · 4', paneBody, { icon: 'frame', foot: `${btn('Ab hier präsentieren', 'pri', 'present')}` }) +
      pin(1, 288, 170) + pin(2, 30, 160) + pin(3, 800, 64) + pin(4, 800, 236) + pin(5, 800, 300) + pin(6, 870, 566))}</div>`);
    const colour = `<div class="cv" style="block-size:300px">${frame(40, 50, 420, 210, 'Nächstes Mal', { c: 'teal' }) + note(60, 80, 120, 96, 'blue', 'Review früher legen', { size: 'S', by: 'JK' }) + note(196, 80, 120, 96, 'blue', 'UI-Tests in Quarantäne', { size: 'S', by: 'SR' }) +
      frame(480, 50, 170, 180, 'Neu gezogen', {}) + note(500, 80, 110, 86, 'amber', 'Lag schon hier', { size: 'S' }) + `<span class="cap sub" style="position:absolute;left:480px;top:244px;inline-size:180px">Neu gezogen, und doch unter der Notiz, die schon da lag</span>`}</div>`;
    const below = spec(2, [P(7, 'A frame has a colour; a new frame lies under what it encloses (L-6)', 0, colour, '', { raw: 1 }),
      P(8, 'Keyboard: what the drag does', 300, frame(40, 60, 300, 180, 'Lief gut', {}) + note(60, 84, 110, 90, 'green', 'Dark Mode', { size: 'S' }) + note(186, 84, 110, 90, 'green', 'Pairing', { size: 'S' }) + L(selBox(40, 60, 300, 180, { noRot: 1 })) +
        `<div class="pv" style="left:360px;top:60px;gap:var(--sp-100);inline-size:290px"><span class="row small">${kbd('←')}${kbd('↑')}${kbd('↓')}${kbd('→')}<span>verschiebt um 10, mit allem, was er hält</span></span><span class="row small">${kbd('Shift')}<span>+ Pfeil: um 50</span></span><span class="row small">${kbd('Alt')}<span>+ Pfeil: Größe ändern</span></span></div>`)]);
    return { d: `<div class="mk">${d}${below}</div>` };
  };
  E.push({ chap: 'objects', id: 'frames', title: 'Frames and the frames pane', where: 'The retro frame dragged by its name · the frames pane open',
    widths: 'Drawn at 1440. At 820 the pane is the same at the inline end. At 390 the frames are the pager at the top ("Retro · 1 von 3"); the list is a sheet from it.',
    changes: [
      'A frame is dragged by its name or its edge and carries what lies wholly in it: the six notes move with it, lifted; its old place shows dashed (S-7).',
      'While dragged, the name is in the brand colour with the move glyph; the person\'s own cursor says "Du".',
      'The frames pane: the frames in presentation order, each with its picture, its number and how many objects it holds.',
      'One is being dragged into another order (lifted, offset).',
      'One is being renamed in place.',
      'Each row\'s ⋯ holds Umbenennen, Ab hier präsentieren, Nach oben and Nach unten; on the focused row Alt+↑ and Alt+↓ do the same, as a list\'s rank keys do. "Ab hier präsentieren" at the foot starts from the chosen frame.',
      'A frame has a colour. A frame drawn around a note lies under it, whenever it is drawn, and keeps the size it was dragged to (L-6).',
      'Everything the drag does, the keys do too: the arrows move a chosen frame with what it holds, by 10 or with Shift by 50; Alt with the arrows resizes it (W-12).'
    ] });

  // ================= media =================
  S.media = () => {
    const files = [['Workshop-Foto.jpg', 'image'], ['Wireframe-Login.png', 'image'], ['Team.heic', 'file'], ['Sprint-Review.mov', 'file'], ['Workshop-Video.mp4', 'file'], ['Passkey-Konzept.pdf', 'file']];
    const drop = `<div class="dropzone"><div class="col" style="align-items:center;gap:var(--sp-150);text-align:center"><span class="tile l" data-p="indigo">${ic('upload')}</span><span class="semi" style="font-size:var(--fs-300)">Loslassen, um 6 Dateien hier abzulegen</span><span class="sub small">2 Bilder, 3 Dateien und 1 PDF · nebeneinander, wo du loslässt</span>
      <div class="row" style="gap:var(--sp-050)">${files.map(([n, i]) => `<span class="chip">${ic(i, 'xs')}${n}</span>`).join('')}</div></div></div>`;
    const d1 = desk(canvas(WB.teamBoard({ pins: false }), chrome() + drop));
    // a HEIC photo is none of the picture types, so it becomes a file card (specification-client.md §8.2)
    const placed = pic(16, 24, 168, 112, 'landscape', { caption: 'Workshop-Foto.jpg · 3:2' }) + pic(240, 24, 84, 112, 'screen', { caption: 'Wireframe-Login.png · 3:4' }) +
      WB.card(420, 24, 180, 76, `<div class="row">${WB.htile('file', 'slate')}<span class="small semi grow ell">Team.heic</span></div><span class="cap sub">Datei</span>`) +
      `<div style="position:absolute;left:16px;top:190px;inline-size:220px;display:flex;flex-direction:column;gap:var(--sp-050);padding:var(--sp-100) var(--sp-150);border:var(--bw-hairline) solid var(--border-subtle);border-radius:var(--r-md);background:var(--bg-surface-sunken)"><span class="cap sub ell">Sprint-Review.mov</span><span class="bar"><i style="inline-size:62%"></i></span><span class="row" style="justify-content:space-between"><span class="cap mono">62 %</span>${btn('Abbrechen', 'sub')}</span></div>` +
      `<div style="position:absolute;left:260px;top:190px;inline-size:380px;border:var(--bw-thick) dashed var(--status-danger-border);border-radius:var(--r-xs);background:var(--status-danger-surface);padding:var(--sp-100) var(--sp-150)"><div class="col" style="gap:var(--sp-050)"><span class="row cap">${ic('erroric', 's')}<span class="semi">Workshop-Video.mp4</span></span><span class="cap sub">Nicht hochgeladen: größer als 64 MB.</span><div class="row" style="gap:var(--sp-050)">${btn('Erneut versuchen', '')}${btn('Entfernen', 'sub')}</div></div></div>`;
    // a PDF opens the small menu at the drop point, not a dialog (§8.4)
    const pdfDlg = `<div class="cv" style="block-size:320px">${pic(40, 40, 60, 80, 'page')}<span class="lcur" data-p="slate" style="left:96px;top:110px"><svg viewBox="0 0 16 16"><path d="M1 1l5 14 2-6 6-2z"/></svg></span>${menu(110, 120, [{ h: 'Passkey-Konzept.pdf · 12 Seiten' }, { i: 'file', t: 'Als Karte', s: 'Eine Karte mit der ersten Seite' }, { i: 'frame', t: 'Als Seiten', s: 'Jede Seite ein Bild in einem eigenen Rahmen', hov: 1 }], { w: 300 })}</div>`;
    const pages = [0, 1, 2, 3].map((k) => frame(30 + k * 170, 60, 150, 200, `Seite ${k + 1}`, { icon: true }) + pic(40 + k * 170, 70, 130, 180, 'page')).join('') + `<span class="cap sub" style="position:absolute;left:710px;top:150px">… 12</span>`;
    const panels = [P(2, 'Placed side by side at the drop: two pictures in proportion, a file card, one uploading, one failed', 300, placed), P(3, 'A PDF: the small menu, as its card or as its pages', 0, pdfDlg, '', { raw: 1 }),
      P(4, 'The pages laid out in frames, in a row', 300, pages, 'drawn in the browser with the file viewer\'s reader', { span: 2 })];
    return { d: `<div class="mk">${d1.replace('<div class="mk mk-app"', '<div class="mk mk-app"') + `<div style="position:relative">${pin(1, 300, -880)}</div>`}${spec(2, panels)}</div>` };
  };
  const svgWrap = (x, y, w, h, inner) => `<svg class="ob" width="${w}" height="${h}" style="left:${x}px;top:${y}px">${inner}</svg>`;
  E.push({ chap: 'objects', id: 'media', title: 'Pictures, files and a PDF\'s pages', where: 'Four files dropped on the board · placed · a PDF as its pages',
    widths: 'Drawn at 1440. Unchanged at 820. At 390 pictures come from the camera and the photos through the file chooser (Einfügen → Bild oder Datei); there is no drop.',
    changes: [
      'Files dragged over the board turn the whole board into the drop target, saying what will land and where: beside each other, where the pointer lets go (L-5). The hint "drop a picture or a file" is now true (S-11).',
      'Pictures keep their own proportions (3:2, 3:4) and keep them when resized. Team.heic is none of the picture types, so it becomes a file card. One is still uploading, with its name, its share and Abbrechen; one failed and says why, with "Erneut versuchen" and "Entfernen" — nothing is dropped without a word (W-8). 64 MB is the installation\'s upload limit as it ships; the board shows the limit the installation answers.',
      'A PDF opens a small menu at the drop point: Als Karte or Als Seiten (up to 50 pages; a longer one says so).',
      'As its pages: each page a picture in a frame of its own, in a row, ready to present.'
    ] });

  // ================= arrange =================
  S.arrange = () => {
    const ns = (o = {}) => [[60, 90, 'green', 'Dark Mode'], [190, 70, 'green', 'Pairing'], [330, 100, 'lime', 'Review-Demo'], [460, 80, 'blue', 'Quarantäne-Lauf']].map(([x, y, c, t]) => note(x, y, 110, 90, c, t, { size: 'S', ...o })).join('');
    const marquee = ns() + L(marqueeBox(40, 50, 410, 170)) + `<div class="lcur" data-p="slate" style="left:446px;top:214px"><svg viewBox="0 0 16 16"><path d="M1 1l5 14 2-6 6-2z" style="fill:var(--text-primary)"/></svg></div>`;
    const multi = ns() + L(selBox(56, 66, 518, 128, {})) + bar(40, 6, [{ t: '4 gewählt', cls: 'sub' }, 'sep', { sw: 'green' }, { i: 'alstartv', t: '', caret: 1, on: 1 }, { i: 'disth', t: '', caret: 1 }, { i: 'group' }, { t: '4 Aufgaben daraus', i: 'entry' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }], { style: 'top:8px' }) +
      pop(150, 210, `<div class="pvh">Ausrichten</div><div class="row" style="gap:var(--sp-025)">${['alstartv', 'alcenterv', 'alendv', 'alstarth', 'alcenterh', 'alendh'].map((i, k) => ib(i, { on: k === 3, fr: k === 3 })).join('')}</div>
        <div class="pvh">Verteilen</div><div class="row" style="gap:var(--sp-025)">${ib('disth')}${ib('distv')}</div>`, { w: 260 });
    const gaps = note(60, 90, 110, 90, 'green', 'Dark Mode', { size: 'S' }) + note(194, 90, 110, 90, 'green', 'Pairing', { size: 'S' }) + `<svg class="ob" width="110" height="90" style="left:328px;top:90px;box-shadow:var(--shadow-overlay);border-radius:var(--r-xs)" data-p="lime"><rect width="110" height="90" rx="4" style="fill:var(--tb)"/></svg>` +
      L(`<path d="M170 135 H194 M304 135 H328" style="stroke:var(--accent-signature);stroke-width:1.5"/><path d="M60 82 H438" style="stroke:var(--accent-primary);stroke-dasharray:4 3"/>`) + `<span class="gapmark" style="left:170px;top:142px">24</span><span class="gapmark" style="left:304px;top:142px">24</span>` + `<span class="cap sub" style="position:absolute;left:60px;top:210px">Gleiche Abstände zwischen drei Objekten, dazu die Hilfslinien von heute</span>`;
    const ctx = note(60, 60, 150, 118, 'red', 'Flaky UI-Tests kosten uns einen halben Tag', { by: 'SR' }) + L(selBox(60, 60, 150, 118, { noRot: 1 })) +
      menu(230, 20, [{ i: 'copy', t: 'Kopieren', k: ['⌘', 'C'] }, { i: 'copy', t: 'Verdoppeln', k: ['⌘', 'D'] }, 'sep', { i: 'entry', t: 'Aufgabe daraus' }, { i: 'comment', t: 'Kommentieren' }, { i: 'conn', t: 'Verbinden mit …' }, 'sep', { i: 'layers', t: 'Eine Ebene nach vorn', k: ']' }, { i: 'layers', t: 'Eine Ebene nach hinten', k: '[' }, { i: 'rotate', t: 'Um 90° drehen' }, { i: 'lock', t: 'Sperren', k: ['⌘', '⇧', 'L'] }, 'sep', { i: 'trash', t: 'Löschen', dan: 1, k: 'Entf' }], { w: 290 });
    const panels = [P(1, 'Dragging on the empty board draws a selection box (W-11)', 270, marquee), P(2, 'Several: align and distribute', 400, multi), P(3, 'Equal gaps while moving', 250, gaps), P(4, 'The object\'s menu: right click, long press or ⇧F10', 400, ctx)];
    return { d: mk(spec(2, panels)) };
  };
  E.push({ chap: 'surface', id: 'arrange', title: 'Choose and arrange', where: 'The selection box · align and distribute · equal gaps · the object\'s menu',
    widths: 'Drawn at 1440. Unchanged at 820. At 390 a long press starts the selection box and opens the menu as a sheet.',
    changes: [
      'Dragging on the empty board draws a selection box (decision D-2); what lies in it is chosen. The board moves with the wheel, two fingers, the held space bar, the middle button or the hand (W-11). Without a drag (WCAG 2.5.7): Ctrl/⌘ A, Tab with Shift+click, or "Zur Auswahl hinzufügen …".',
      'Several objects have one box. The bar opens Align (six ways, the focused one ringed) and Distribute (two ways); its ⋯ holds "Im Raster ordnen" and "Als Baum ordnen". None of them has a key.',
      'Moving shows the guides of today and, between three objects, equal gaps with their value.',
      'Right click, a long press or Shift+F10 opens the object\'s menu: the acts of the bar and of ⋯ in one list, each with its key where it has one (W-12) — Aufgabe daraus, Verbinden mit … and Um 90° drehen have none. Today a right click does nothing (L-8).'
    ] });

  // ================= find =================
  S.find = () => {
    // the field opens at the top centre in a CanvasIsland; the button stands in the bottom-right island (§12.4)
    // at this width it does not clear the top islands, so it stands below their band, as the session bar does
    const field = `<div class="fb" style="left:50%;top:72px;transform:translateX(-50%);gap:var(--sp-050)"><span class="fld focus" style="inline-size:220px">${ic('search', 's')}<span class="grow">Review${caret}</span></span><span class="cap mono sub" style="padding-inline:var(--sp-100)">3 von 3</span>${ib('chevu')}${ib('chevd')}${WB.seam}${ib('x')}</div>`;
    const mark = (x, y, w, h) => `<div class="hit" style="position:absolute;left:${x}px;top:${y}px;inline-size:${w}px;block-size:${h}px"></div>`;
    const world = WB.teamBoard({ pins: false, cursors: false }).replace(/Review/g, '<mark>Review</mark>');
    const z = 1; const ox = 60; const oy = 60;
    const d = desk(canvas(world, chrome({ zoom: { on: 'find' }, noTitle: false }) + field + mark(40 * z + ox, 570 * z + oy, 210, 34) +
      pin(1, 356, 80) + pin(2, 70, 606) + pin(3, 874, 792), { x: ox, y: oy, z }).replace(/<mark>/g, '<mark style="background:var(--status-warning-surface);color:inherit;border-radius:var(--r-xs)">'));
    return { d };
  };
  E.push({ chap: 'surface', id: 'find', title: 'Find on the board', where: 'Ctrl/⌘ F on "Retro Sprint 24" · "Review" · the third of three hits, a table cell',
    widths: 'Drawn at 1440. Unchanged at 820. At 390 the field stands at the top of the board in the same way.',
    changes: [
      'Ctrl/⌘ F, or the find button in the bottom-right island, opens the field at the top centre (under the session bar when one runs, and below the islands where it does not clear them): the count "3 von 3", previous, next, close. Enter steps to the next hit, Shift+Enter to the previous, Escape closes.',
      'It searches the words on the objects as the person types — notes, shapes, texts, table cells, a connector\'s label, a frame\'s name, a caption — in reading order. Here two notes and a table cell; not comments, card titles or file names.',
      'The board moves to each hit and marks it; the count is announced. Search across Hubtask finds a board by the same words (S-22).'
    ] });
})();
