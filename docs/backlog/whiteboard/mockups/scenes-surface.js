// SPDX-License-Identifier: Apache-2.0
// Scenes of the surface: board, dock, select (concept §6.1–§6.3, §5.4).
(function () {
  'use strict';
  const WB = window.WB;
  const { S, E, ic, tile, av, avs, kbd, keys, btn, ib, pin, loz, desk, tab, phone, ptop, canvas, note, shape, text, frame, entryCard, pageCard, pic, tableObj, conn, clabel, layer, strokeP, cursor, cpin,
    chrome, islTitle, islRight, dock, islUndo, islZoom, seam, tool, bar, tip, menu, pop, swatches, outlineIcon, OUTLINES, selBox, lockmark, CNAME, sheet } = WB;

  // ---------- the team board: one believable board, reused by several scenes ----------
  const RETRO = [
    [56, 190, 'green', 'Dark Mode zwei Tage früher ausgeliefert 🎉', 'AH'],
    [208, 190, 'green', 'Pairing Atlas + Boreal hat <b>super</b> funktioniert', 'MY'],
    [360, 190, 'lime', 'Review-Demo lief ohne Hänger', 'SR', -4],
    [56, 322, 'orange', 'Review-Termin kollidierte mit dem Release', 'JK'],
    [208, 322, 'red', 'Flaky UI-Tests kosten uns einen halben Tag', 'SR'],
    [360, 322, 'orange', 'Zu viele Meetings am Mittwoch', 'AH']
  ];
  const retroNotes = (o = {}) => RETRO.map(([x, y, c, t, a, r], k) => note(x, y, 140, 118, c, o.cover && o.cover(k) ? `<span class="covered">${t.replace(/<[^>]+>/g, '').replace(/\S/g, '█')}</span>` : t, { by: a, rot: r })).join('');
  const FLOW = () => [
    text(560, 78, 380, 'Anmeldung mit Passkey', { size: 'L', bold: 1, h: 30 }),
    shape(585, 122, 130, 40, 'terminal', 'Start', { fill: 'paper' }),
    shape(585, 196, 130, 52, 'process', 'Passkey anbieten', { fill: 'blue' }),
    shape(570, 284, 160, 96, 'decision', 'Gerät bekannt?', { fill: 'amber' }),
    shape(800, 302, 150, 60, 'process', 'Mit Passkey anmelden', { fill: 'green' }),
    shape(585, 430, 130, 64, 'document', 'QR-Code fürs Handy zeigen', { fill: 'violet', size: 'S' }),
    shape(815, 520, 120, 40, 'terminal', 'Fertig', { fill: 'paper' })
  ].join('');
  const FLOWCONN = () => [
    conn({ pts: [[650, 162], [650, 194]] }), conn({ pts: [[650, 248], [650, 282]] }),
    conn({ pts: [[730, 332], [798, 332]], end: 'triangle' }), conn({ pts: [[650, 380], [650, 428]] }),
    conn({ pts: [[875, 362], [875, 518]], start: 'bar' }),
    conn({ pts: [[650, 488], [650, 540], [813, 540]], dash: 1, start: 'circle' })
  ].join('');
  const flowLabels = () => clabel('ja', 764, 332) + clabel('nein', 650, 405) + clabel('später', 732, 540);
  const MEASURES = [['Was', 'Wer', 'Bis'], ['UI-Tests in Quarantäne-Lauf', 'Sven', '4. Dez.'], ['Review eine Stunde früher', 'Jana', '2. Dez.'], ['Mittwoch ohne Termine', 'Amelia', '11. Dez.']];
  const teamBoard = (o = {}) => [
    o.noTitle ? '' : text(40, 72, 480, 'Retro Sprint 24 · Team Atlas', { size: 'XL', bold: 1, display: 1, h: 36 }),
    o.noTitle ? '' : text(40, 112, 480, `Mittwoch, 27. Nov. · Moderation <span class="ment person">@Amelia</span>`, { size: 'S', h: 22 }),
    frame(40, 170, 470, 290, 'Retro: Was lief gut, was nicht', { grab: o.grab }),
    retroNotes(o),
    text(40, 470, 300, 'Maßnahmen', { size: 'L', bold: 1, h: 28 }),
    tableObj(40, 502, [210, 110, 110], MEASURES),
    FLOW(),
    pic(990, 86, 168, 126, 'workshop', { caption: 'Foto vom Workshop' }),
    entryCard(990, 252, 168, 'TAMA-31', 'UI-Tests in Quarantäne-Lauf schieben', 'In Arbeit', 'info', 'SR'),
    pageCard(990, 402, 168, 'Team-Rituale'),
    layer(FLOWCONN() + (o.noStroke ? '' : strokeP('M286 312 C 360 306, 372 372, 358 420 C 340 462, 214 462, 196 410 C 184 360, 210 314, 292 318', { c: 'red', w: 2.5 }))),
    flowLabels(),
    o.cursors === false ? '' : cursor(742, 236, 'AH') + cursor(430, 610, 'MY'),
    o.pins === false ? '' : cpin(336, 300, '2') + cpin(724, 274, '1')
  ].join('');
  WB.teamBoard = teamBoard; WB.retroNotes = retroNotes; WB.RETRO = RETRO; WB.FLOW = FLOW; WB.FLOWCONN = FLOWCONN; WB.flowLabels = flowLabels; WB.MEASURES = MEASURES;

  // phone board top bar and islands (L-11: compact islands with content, 44 px targets)
  const phoneTop = (o = {}) => ptop('Produktentwicklung', o.title || 'Retro Sprint 24', o.sub || `${ic('saved', 'xs')}Gespeichert`, `${ib('star', { cls: 'touch' })}${ib('more', { cls: 'touch' })}`);
  const phoneIsl = (o = {}) => `<div class="fb tl">${ib('chevl', { cls: 'touch' })}<span class="row" style="gap:var(--sp-050);padding-inline:var(--sp-050)">${ic('frame', 's')}<span class="semi small">Retro</span><span class="cap sub">1 von 3</span></span>${ib('chev', { cls: 'touch' })}</div>
    <div class="fb tr">${avs(['AH', 'MY'], '', 2)}${ib('comment', { cls: 'touch', count: 3 })}</div>`;
  WB.phoneTop = phoneTop; WB.phoneIsl = phoneIsl;

  // ================= board =================
  S.board = () => {
    const d = desk(canvas(teamBoard(), chrome({}) +
      pin(1, 6, 6) + pin(2, 700, 6) + pin(3, 300, 770) + pin(4, 1150, 770) + pin(5, 6, 770) + pin(6, 30, 180) + pin(7, 548, 120) + pin(8, 30, 494) + pin(9, 976, 78) + pin(10, 976, 244) + pin(11, 8, 80) + pin(12, 350, 430) + pin(13, 762, 300)));
    const t = tab(canvas(teamBoard(), chrome({ title: {}, right: { compact: 1 }, dock: { tablet: 1 }, zoom: { tablet: 1 } }), { x: 12, y: 70, z: 0.68 }) + pin(1, 6, 6) + pin(2, 560, 6) + pin(3, 160, 1080));
    const m = phone(phoneTop(), canvas(teamBoard({ cursors: false, noTitle: 1 }), phoneIsl() + dock({ phone: 1 }), { x: -6, y: -14, z: 0.76 }) + pin(1, 4, 58) + pin(2, 262, 58) + pin(3, 52, 740));
    return { d, t, m };
  };
  E.push({ chap: 'surface', id: 'board', title: 'The board', where: 'Whiteboard "Retro Sprint 24" in the hub Produktentwicklung, four people present',
    widths: 'Drawn at 1440, 820 and 390. The right pane is closed.',
    changes: [
      'Top left, one island: back, the product tile, the title, the star, the state of saving in a glyph and a word ("Gespeichert"), and the board\'s menu ⋯. "Fläche | Liste" moved into that menu, as concept §6.1 lists the island\'s parts.',
      'Top right: who is here, then "Präsentieren" and "Moderieren" in words (rare acts carry words), then comments with their count and history. No pane is open, so neither is drawn pressed; a button whose pane is open takes the pressed look (scene session).',
      'The dock: move · create · draw · conversation · Einfügen, separated by seams. A FloatingBar of the design system, opaque, 40 px tools; the key stands under the glyph in mono, never touching it (L-11). The chosen tool is the IconButton\'s pressed look (tint and edge), not a filled square (W-15).',
      'Bottom right: find, frames, zoom with the value, fit, the map, Hilfe und Tastenkürzel.',
      'Bottom left: undo, redo; redo is aria-disabled with its reason on hover, not hidden.',
      'Notes have depth (shadow-raised, as a board card has) and their author at the foot; one note is turned by 4°. A word inside a note is bold.',
      'A flowchart in the new outlines: start and end as pills, a step, a decision, a document. Angled connectors with labels ("ja", "nein", "später") and different heads: arrow, triangle, bar at the start, circle at the start, a dashed line.',
      'A table with a head row.',
      'A picture in its own proportions (4:3) with its caption, not a fixed 320 × 200 box.',
      'An entry card (TAMA-31, the live entry with status) and a page card ("Team-Rituale"), which shows its icon and title — what the server answers for a page (§5.9).',
      'A text title at size XL; under it a text at S with a mention chip.',
      'A pen stroke circling a note.',
      'Comment pins at the objects, two peer cursors with names.',
      'Tablet: the same islands; "Präsentieren" and "Moderieren" fold to icons with tooltips, the zoom island loses the map and help (both in ⋯); the dock keeps every group.',
      'Phone: the top bar holds back, title, saving state, star and ⋯; on the canvas two compact islands (frame pager "Retro · 1 von 3", faces and comments) at 44 px targets instead of large empty tiles (L-11). The dock: select, note, text, comment, ＋. The bottom navigation is hidden on a board, as built. Undo is a two-finger tap and in ⋯. The numbers 1–3 here are the top-left island, the top-right island and the dock.'
    ] });

  // ================= dock =================
  S.dock = () => {
    const P = (n, t, h, inner, extra = '') => `<div class="panel"><div class="pcap">${pin(n, 0, 0)}<b>${t}</b>${extra}</div><div class="box"><div class="cv" style="block-size:${h}px">${inner}</div></div></div>`;
    const grid8 = (list, on, fr) => `<div style="display:grid;grid-template-columns:repeat(8,calc(var(--sp-400) + var(--sp-050)));gap:var(--sp-050)">${list.map(([k, n], i) => `<span class="ib ${i === fr ? 'fr' : ''}" ${i === on ? 'aria-pressed="true"' : ''} style="inline-size:calc(var(--sp-400) + var(--sp-050));block-size:calc(var(--sp-400) + var(--sp-050))">${outlineIcon(k, 22, 16)}</span>`).join('')}</div>`;
    const outlinePop = pop(120, null, `<div class="pvh">Form ${kbd('R')}</div>
      <div class="lbl">Grundformen · 14</div>${grid8(OUTLINES.basic, 1, 1)}
      <div class="lbl">Flussdiagramm · 8</div>${grid8(OUTLINES.flow, -1, -1)}
      <div class="row cap sub" style="border-block-start:var(--bw-hairline) solid var(--border-subtle);padding-block-start:var(--sp-100)"><span class="semi" style="color:var(--text-primary)">Abgerundet</span><span>· die zuletzt gewählte Form</span></div>`, { w: 340, style: 'bottom:76px' });
    const insertMenu = menu(330, null, [
      { i: 'table', t: 'Tabelle' }, { i: 'image', t: 'Bild oder Datei', s: 'Auch hineinziehen oder einfügen' }, { i: 'link', t: 'Weblink' },
      'sep', { h: 'Aus Hubtask' }, { i: 'entry', t: 'Eintrag', s: 'Einer oder mehrere, als Karten', hov: 1 }, { i: 'page', t: 'Seite oder Whiteboard' },
      'sep', { i: 'emoji', t: 'Emoji' }, { i: 'template', t: 'Vorlage' }, { i: 'upload', t: 'Importieren …', s: 'Datei aus einem anderen Werkzeug' }], { w: 280, style: 'bottom:76px' });
    const d = `<div class="mk"><div class="spec" style="grid-template-columns:minmax(0,1fr) minmax(0,1fr)">
      ${P(1, 'At rest', 170, dock({}), '<span>select is on; the key under every glyph</span>')}
      ${P(2, 'A tool held, its tooltip (tier E)', 170, dock({ on: 'note', held: 'note', tip: ['note', 'Notiz', 'Klick setzt eine Notiz. Doppelklick hält das Werkzeug.', 'N'] }), '<span>double click holds: the dot</span>')}
      ${P(3, 'The outline popover: twenty outlines in two groups', 450, dock({ on: 'shape' }) + outlinePop, '<span>drawn as outlines, not words (L-8)</span>')}
      ${P(4, 'Einfügen: its entries, none with a key of its own', 450, dock({ ins: 1 }) + insertMenu)}
      ${P(5, 'A reader\'s dock', 170, dock({ reader: 1, tip: ['hand', 'Hand', 'Ziehen bewegt das Board.', 'H'] }), '<span>select and hand — nothing that writes</span>')}
      ${P(6, 'Keyboard: focus in the dock', 170, dock({ fr: 'frame', tip: ['frame', 'Rahmen', 'Zieht einen Rahmen; er legt sich unter, was er umschließt.', 'F'] }), '<span>one tab stop, arrows move inside (roving tabindex)</span>')}
    </div></div>`;
    return { d };
  };
  E.push({ chap: 'surface', id: 'dock', title: 'The dock', where: 'Dock at the foot of a board · tooltip, outline popover, Einfügen, a reader',
    widths: 'Drawn at 1440. At 820 the dock is the same; at 390 it is the phone dock of scene board (select, note, text, comment, ＋), where ＋ opens Einfügen as a sheet.',
    changes: [
      'At rest: five groups split by seams — Auswählen V, Hand H · Notiz N, Form R, Text T, Verbinder L, Rahmen F · Stift P, Marker M, Radierer E · Kommentar C · Einfügen. One FloatingBar, 40 px tools, the key in mono under the glyph (L-11: today 11 px letters touch the icons).',
      'A held tool shows a dot; its tooltip names it, says in a few words what it does and shows the key as Kbd. Tier E says a tooltip carries a name and a shortcut, never help; concept §6.4 asks for "a few words" — drawn as one quiet second line, so the name and key still lead.',
      'Form opens a popover of twenty outlines drawn as outlines (L-8): Grundformen (14) and Flussdiagramm (8 — the concept counts the flowchart\'s rectangle and diamond again, so 22 tiles show 20 kinds), a radio group. The last chosen is pressed, and R puts that one.',
      'Einfügen is a Menu with group heads: Tabelle, Bild oder Datei, Weblink · Aus Hubtask: Eintrag, Seite oder Whiteboard · Emoji, Vorlage, Importieren …. None has a key of its own (specification-client.md §11.4, "Acts without a key"); the menu and the palette reach them.',
      'A reader\'s dock holds only what does not write: select and hand. A reader adds no comment (that needs the right to write entries) and reads the comments in their pane (specification-client.md §11.6).',
      'Keyboard: the dock is one tab stop with arrows inside; the focus ring stands on Rahmen and the tooltip shows at once on focus.'
    ] });

  // ================= select =================
  S.select = () => {
    const P = (n, t, h, inner, extra = '', span = 1) => `<div class="panel" style="grid-column:span ${span}"><div class="pcap">${pin(n, 0, 0)}<b>${t}</b>${extra}</div><div class="box"><div class="cv" style="block-size:${h}px">${inner}</div></div></div>`;
    const L = (inner) => layer(inner, 700, 400);
    const B = (x, y, items, o) => bar(x, y, items, o);
    const textItems = ['sep', { i: 'bold' }, { i: 'italic' }, { i: 'list' }, 'sep', { i: 'aleft' }];
    const tail = (task = true) => ['sep', { i: 'comment' }, { i: 'lock' }, ...(task ? [{ t: 'Aufgabe daraus', i: 'entry', cls: '' }] : []), { i: 'more' }];
    const sizeBtn = (s = 'M') => ({ t: s, i: 'textsz', caret: 1 });
    const panels = [
      P(1, 'Note', 250, note(180, 92, 150, 118, 'amber', 'Mittwoch ohne Termine ausprobieren', { by: 'AH' }) + L(selBox(180, 92, 150, 118, { sides: 1 })) +
        B(64, 24, [{ sw: 'amber' }, sizeBtn(), ...textItems, ...tail()]), '<span>colour · text size · bold, italic, list · align · comment · lock · Aufgabe daraus · ⋯</span>'),
      P(2, 'Shape', 230, shape(196, 92, 140, 90, 'decision', 'Gerät bekannt?', { fill: 'amber' }) + L(selBox(196, 92, 140, 90, { sides: 1 })) +
        B(26, 24, [{ i: 'shape', caret: 1, t: '' }, { sw: 'amber', sq: 1 }, { i: 'line' }, sizeBtn(), 'sep', { i: 'bold' }, { i: 'italic' }, 'sep', { i: 'acenter' }, ...tail()]), '<span>outline · fill · line · text size · bold, italic · align · comment · lock · Aufgabe daraus · ⋯</span>'),
      P(3, 'Text', 230, text(170, 110, 340, 'Retro Sprint 24 · Team Atlas', { size: 'XL', bold: 1, display: 1, h: 36 }) + L(selBox(170, 108, 340, 38, { noSideHandles: 0 })) +
        B(110, 40, [sizeBtn('XL'), 'sep', { i: 'bold', on: 1 }, { i: 'italic' }, { i: 'list' }, 'sep', { i: 'aleft' }, { sw: 'ink' }, ...tail(false)]), '<span>a chosen text has an outline now (L-11)</span>'),
      P(4, 'Connector or line', 230, shape(70, 140, 120, 50, 'process', 'Passkey anbieten', { fill: 'blue' }) + shape(450, 140, 140, 50, 'process', 'Mit Passkey anmelden', { fill: 'green' }) + L(conn({ pts: [[190, 165], [448, 165]], end: 'triangle', sel: 1 })) + clabel('ja', 320, 165) +
        B(110, 74, [{ i: 'line' }, { i: 'curve', t: 'Gewinkelt', caret: 1 }, 'sep', { t: '—', caret: 1 }, { t: '▶', caret: 1 }, { i: 'caption', t: 'Beschriftung' }, ...tail(false)]), '<span>line · route · head at start · head at end · label · comment · lock · ⋯</span>'),
      P(5, 'Frame', 230, frame(130, 104, 380, 110, 'Lief nicht gut', { grab: 1 }) + note(146, 118, 100, 80, 'orange', 'Zu viele Meetings', { size: 'S' }) + note(258, 118, 100, 80, 'red', 'Flaky UI-Tests', { size: 'S' }) + note(370, 118, 100, 80, 'orange', 'Review kollidiert', { size: 'S' }) + L(selBox(130, 104, 380, 110, { noRot: 1 })) +
        B(120, 24, [{ sw: 'slate', sq: 1 }, { i: 'line' }, 'sep', { t: '3 Aufgaben daraus', i: 'entry', cls: '' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }]), '<span>colour · line (width, style) · n tasks · comment · lock · ⋯</span>'),
      P(6, 'Table', 230, tableObj(160, 100, [150, 90, 80], [['Was', 'Wer', 'Bis'], ['Review früher', 'Jana', '2. Dez.'], ['Mittwoch frei', 'Amelia', '11. Dez.']]) + L(selBox(160, 100, 320, 102, { noRot: 1 })) +
        B(100, 26, [{ i: 'table', t: 'Kopfzeile', on: 1 }, sizeBtn(), 'sep', { i: 'plus', t: 'Zeile' }, { i: 'plus', t: 'Spalte' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }]), '<span>head row · text size · add row · add column · comment · lock · ⋯</span>'),
      P(7, 'Picture', 230, pic(230, 96, 160, 120, 'workshop') + L(selBox(230, 96, 160, 120, {})) +
        B(130, 28, [{ i: 'replace', t: 'Ersetzen' }, { i: 'caption', t: 'Bildunterschrift' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }]), '<span>corners keep the proportions</span>'),
      P(8, 'Card', 260, entryCard(240, 100, 180, 'TAMA-31', 'UI-Tests in Quarantäne-Lauf schieben', 'In Arbeit', 'info', 'SR') + L(selBox(240, 100, 180, 134, { noRot: 1 })) +
        B(190, 34, [{ i: 'open', t: 'Öffnen' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }])),
      P(9, 'Pen stroke', 230, L(strokeP('M180 170 C 230 110, 300 200, 360 140 S 450 120, 500 170', { c: 'violet', w: 4 }) + selBox(176, 120, 328, 58, { noRot: 1 })) +
        B(210, 40, [{ sw: 'violet' }, { i: 'line' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }]), '<span>colour · line (width, style) · comment · lock · ⋯; a stroke does not turn</span>'),
      P(10, 'Several, one box', 230, note(150, 100, 110, 90, 'green', 'Dark Mode', { size: 'S' }) + note(275, 100, 110, 90, 'green', 'Pairing', { size: 'S', rot: 3 }) + note(400, 110, 110, 90, 'lime', 'Review-Demo', { size: 'S' }) + L(selBox(146, 96, 368, 118, {})) +
        B(54, 26, [{ t: '3 gewählt', cls: 'sub' }, 'sep', { sw: 'green' }, { i: 'alstartv', caret: 1, t: '' }, { i: 'disth', caret: 1, t: '' }, { i: 'group' }, { t: '3 Aufgaben daraus', i: 'entry' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }]), '<span>n chosen · colour · align · distribute · group · n tasks · comment · lock · ⋯</span>'),
      P(11, 'Locked: its mark, no handles, the bar says so', 290, note(250, 92, 150, 118, 'violet', 'Teamregeln: Kamera an im Daily', { by: 'LB' }) + lockmark(388, 80) + L(selBox(250, 92, 150, 118, { lock: 1 })) +
        B(150, 30, [{ i: 'unlock', t: 'Entsperren', on: 1 }, 'sep', { i: 'comment' }, { i: 'more' }]) + tip(392, 226, 'Gesperrt', 'Wird nicht bewegt, geändert oder gelöscht, bis jemand es entsperrt.', '', 'down'), '<span>the mark names no person: a lock is a yes or no (W-10)</span>'),
      P(12, 'Near the top: the bar goes below', 230, `<div class="fb tl" style="opacity:.5">${ib('chevl')}<span class="ttl">Retro Sprint 24</span></div>` + note(250, 66, 150, 100, 'blue', 'Review eine Stunde früher legen', { by: 'JK' }) + L(selBox(250, 66, 150, 100, { noRot: 1 })) +
        B(110, 182, [{ sw: 'blue' }, sizeBtn(), ...textItems, ...tail()]), '<span>never over an island, a frame\'s name or the dock</span>')
    ];
    // the popovers the bar opens
    const PP = (n, t, h, inner) => `<div class="panel"><div class="pcap">${pin(n, 0, 0)}<b>${t}</b></div><div class="box"><div class="cv" style="block-size:${h}px">${inner}</div></div></div>`;
    const colourPop = pop(24, 64, `<div class="pvh">Farbe <span class="sub">Bernstein</span></div>${swatches('amber', { fr: 'teal' })}`, { w: 304 });
    const sizePop = menu(24, 64, [{ raw: `<span style="font-size:var(--fs-075)">Aa</span>`, t: 'S · klein', k: '' }, { raw: `<span>Aa</span>`, t: 'M · normal', on: 1, end: ic('check', 's') }, { raw: `<span style="font-size:var(--fs-300)">Aa</span>`, t: 'L · groß' }, { raw: `<span style="font-size:var(--fs-450)">Aa</span>`, t: 'XL · Titel' }, 'sep', { h: 'Für Überschriften' }, { t: '32 · 48 · 64 · 96 · 144', raw: '<span></span>' }, 'sep', { i: 'plus', t: 'Größer' }, { i: 'minus', t: 'Kleiner' }], { w: 250 });
    const linePop = pop(24, 64, `<div class="pvh">Linie <span class="sub">Umrandung einer Form</span></div>${swatches('ink', { list: ['ink', 'amber', 'orange', 'red', 'magenta', 'violet', 'blue', 'teal', 'green', 'lime', 'slate'] })}
      <div class="optrow"><span class="lab">Stärke</span><span class="seg"><span>Dünn</span><span class="on">Mittel</span><span>Dick</span></span></div>
      <div class="optrow"><span class="lab">Art</span><span class="seg"><span class="on">Durchgezogen</span><span>Gestrichelt</span><span>Gepunktet</span></span></div>`, { w: 410 });
    const headSvg = (t) => `<svg width="44" height="16" viewBox="0 0 44 16"><path d="M4 8 H${t === 'none' ? 40 : 38}" style="stroke:currentColor;stroke-width:1.75"/>${WB.head(t, 40, 8, 0, 'currentColor')}</svg>`;
    const headPop = pop(24, 64, `<div class="pvh">Spitze am Ende</div><div style="display:grid;grid-template-columns:repeat(3,1fr);gap:var(--sp-050)">${[['none', 'Keine'], ['arrow', 'Pfeil'], ['triangle', 'Dreieck'], ['circle', 'Kreis'], ['diamond', 'Raute'], ['bar', 'Strich']].map(([k, n]) => `<span class="btn sub" style="flex-direction:column;gap:var(--sp-025);padding-block:var(--sp-100)" ${k === 'triangle' ? 'aria-pressed="true"' : ''}>${headSvg(k)}<span class="cap">${n}</span></span>`).join('')}</div>
      <span class="btn sub" style="justify-content:flex-start">${ic('swap')}Enden tauschen</span>`, { w: 260 });
    const alignPop = pop(24, 64, `<div class="pvh">Ausrichten</div><div class="row" style="gap:var(--sp-025)">${['alstartv', 'alcenterv', 'alendv', 'alstarth', 'alcenterh', 'alendh'].map((i, k) => ib(i, { on: k === 3 })).join('')}</div><div class="cap sub">Oben bündig</div>`, { w: 236 });
    // Task from it creates, so it is a Dialog of size S (G6, specification-client.md §11.2)
    const taskDlg = WB.dialog(24, 34, 380, 'Aufgabe daraus', 'Aus 1 Notiz', `<div class="col" style="gap:var(--sp-050)"><span class="cap semi sub">Sammlung</span><span class="fld">${ic('copy', 's')}<span class="grow">Team Atlas – Mobile App</span>${ic('chevd', 's')}</span></div>
      <div class="col" style="gap:var(--sp-050)"><span class="cap semi sub">Art</span><span class="fld focus">${ic('entry', 's')}<span class="grow">Aufgabe</span>${ic('chevd', 's')}</span><span class="cap subtle">22 Arten in dieser Sammlung: eine Auswahl, keine Reihe von Knöpfen</span></div>`, `${btn('Abbrechen', 'sub md')}${btn('Aufgabe anlegen', 'pri md')}`);
    const popBar = (items) => bar(24, 14, items);
    const pops = [
      PP(13, 'Colour: ten label colours, 24 px targets, named', 230, popBar([{ sw: 'amber', on: 1 }, { t: 'M', i: 'textsz', caret: 1 }]) + colourPop),
      PP(14, 'Text size', 400, popBar([{ sw: 'amber' }, { t: 'M', i: 'textsz', caret: 1, on: 1 }]) + sizePop),
      PP(15, 'Line: colour, width, style', 390, popBar([{ i: 'line', on: 1 }, { i: 'curve', t: 'Gewinkelt', caret: 1 }]) + linePop),
      PP(16, 'Heads', 290, popBar([{ i: 'line' }, { t: '—', caret: 1 }, { t: '▶', caret: 1, on: 1 }]) + headPop),
      PP(17, 'Align (text and objects)', 230, popBar([{ t: '3 gewählt', cls: 'sub' }, { i: 'alstartv', caret: 1, t: '', on: 1 }]) + alignPop),
      PP(18, 'Aufgabe daraus: a dialog of size S', 390, popBar([{ sw: 'amber' }, { t: 'Aufgabe daraus', i: 'entry', on: 1 }]) + taskDlg)
    ];
    // the three kinds without a word of their own in the panels above: web link, file, an object from a newer Hubtask
    const linkObj = WB.card(150, 104, 240, 76, `<div class="row">${ic('link', 's')}<span class="semi grow ell">Ablauf unserer Retro</span>${ic('open', 's')}</div><span class="cap sub ell">intranet.example/team/retro</span>`);
    const fileObj = WB.card(150, 92, 200, 110, `<div class="row">${WB.htile('file', 'slate')}<span class="small semi grow ell">Retro-Notizen.pdf</span></div><div class="thumb" style="block-size:44px"></div>`) + `<div class="flabel" style="left:150px;top:210px;font-weight:var(--fw-regular)">Notizen der letzten Retro</div>`;
    const unknown = `<div style="position:absolute;left:150px;top:96px;inline-size:220px;block-size:110px;border:var(--bw-thick) solid var(--border-strong);border-radius:var(--r-md);background:var(--bg-surface-sunken);display:grid;place-items:center;padding:var(--sp-150);text-align:center"><span class="col" style="align-items:center;gap:var(--sp-050)">${ic('info')}<span class="cap sub">Ein Objekt aus einem neueren Hubtask</span></span></div>`;
    const kinds = [
      PP(19, 'Web link: Adresse · comment · lock · ⋯', 260, linkObj + L(selBox(150, 104, 240, 76, { noRot: 1 })) + B(110, 34, [{ i: 'link', t: 'Adresse' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }])),
      PP(20, 'File: Öffnen · caption · comment · lock · ⋯', 260, fileObj + L(selBox(150, 92, 200, 110, { noRot: 1 })) + B(80, 24, [{ i: 'open', t: 'Öffnen' }, { i: 'caption', t: 'Bildunterschrift' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more' }])),
      PP(21, 'An object from a newer Hubtask: lock · ⋯ with Entfernen only', 260, unknown + L(selBox(150, 96, 220, 110, { noRot: 1, bare: 1 })) + B(150, 30, [{ i: 'lock' }, { i: 'more', on: 1 }]) + menu(232, 28, [{ i: 'trash', t: 'Entfernen', dan: 1 }], { w: 170 }))
    ];
    const d = `<div class="mk"><div class="spec" style="grid-template-columns:repeat(2,minmax(0,1fr));padding-block-end:0">${panels.join('')}</div><div class="spec" style="grid-template-columns:repeat(3,minmax(0,1fr));padding-block-end:0">${pops.join('')}</div><div class="spec" style="grid-template-columns:repeat(3,minmax(0,1fr))">${kinds.join('')}</div></div>`;
    // tablet: the bar above the selection on the real board; phone: the bar docks at the foot
    const tb = WB.teamBoard({ cursors: false, pins: false });
    const selT = layer(selBox(208, 322, 140, 118, { sides: 1 }));
    const t = tab(canvas(tb + selT + bar(150, 372, [{ sw: 'red' }, { t: 'M', i: 'textsz', caret: 1 }, 'sep', { i: 'bold' }, { i: 'italic' }, { i: 'list' }, 'sep', { i: 'aleft' }, 'sep', { i: 'comment' }, { i: 'lock' }, { t: 'Aufgabe daraus', i: 'entry' }, { i: 'more' }]),
      chrome({ right: { compact: 1 }, dock: { tablet: 1 }, zoom: { tablet: 1 } }), { x: 12, y: 110, z: 1 }).replace('<div class="world"', '<div class="world"'));
    // phone: the bar stands at the foot above the dock (specification-client.md §11.2), 44 px targets
    const m = phone(WB.phoneTop(), canvas(WB.teamBoard({ cursors: false, pins: false, noTitle: 1 }) + layer(selBox(208, 322, 140, 118, {})), WB.phoneIsl() +
      `<div class="fb" style="left:50%;transform:translateX(-50%);inset-block-end:76px;gap:0">${[{ sw: 'red' }, { i: 'textsz' }, { i: 'bold' }, { i: 'comment' }, { i: 'lock' }, { i: 'entry' }, { i: 'more' }].map((x) => x.sw ? `<span class="swb ib touch" data-p="red"><i></i></span>` : `<span class="ib touch">${ic(x.i)}</span>`).join('')}</div>` + dock({ phone: 1 }) + pin(1, 6, 640), { x: -6, y: -150, z: 0.9 }));
    return { d, t, m };
  };
  E.push({ chap: 'surface', id: 'select', title: 'The bar at the selection', where: 'One panel per row of concept §6.3, then the popovers the bar opens · tablet and phone on the real board',
    widths: 'Panels at 1440. At 820 the bar stands above the selection as on the desktop. At 390 the bar stands at the foot above the dock (specification-client.md §11.2) with 44 px targets; what does not fit moves under ⋯.',
    changes: [
      'A note: the selection box with eight handles and the rotate handle, the side handles that put a connected copy (on a turnable object the top one and the rotate handle would stand on the same spot; this scene leaves the top one out — an open point of the specification). The bar: colour · text size · bold, italic, list · align · comment · lock · Aufgabe daraus · ⋯. Colour is one swatch that opens the colours, so the bar stays one row.',
      'A shape: outline · fill · line · text size · bold, italic · align · comment · lock · Aufgabe daraus · ⋯.',
      'A text: text size · bold, italic, list · align · colour · comment · lock · ⋯. A chosen text has its outline and handles (L-11).',
      'A connector: line · route · head at the start · head at the end · label · comment · lock · ⋯. Its ends show as handles to re-attach.',
      'A frame: colour · line (width, style) · "3 Aufgaben daraus" · comment · lock · ⋯ — standing above the frame\'s name, never over it (L-7). A frame does not turn.',
      'A table: head row (pressed) · text size · add row · add column · comment · lock · ⋯.',
      'A picture: Ersetzen · Bildunterschrift · comment · lock · ⋯; corners keep its proportions.',
      'A card: Öffnen · comment · lock · ⋯.',
      'A pen stroke: colour · line (width, style) · comment · lock · ⋯. A stroke carries no turn, so it has no rotate handle.',
      'Several: "3 gewählt" · colour · align · distribute · group · "3 Aufgaben daraus" (where notes or shapes with words are chosen) · comment · lock · ⋯, in one box with eight handles and the rotate handle.',
      'Locked: the lock mark at the corner, a dashed box without handles, a bar with only Entsperren (the lock, pressed), comment and ⋯. The mark reads "Gesperrt" and names no person: nobody\'s lock is stored (W-10).',
      'Near the top of the view the bar goes below the selection, so it never covers an island, a frame\'s name or the dock (L-7). It hides while the selection moves and returns when it rests.',
      'The colour popover: ten label colours on 24 px targets, each named; the chosen one has a ring and a tick (colour never alone). The focus ring sits on Petrol.',
      'Text size: S, M, L, XL drawn at their size; the larger steps for titles; Größer and Kleiner step, without a key of their own.',
      'Line, here a shape\'s outline: the ink and the ten label colours, width as a segmented control, style likewise. On a connector the colour is its one colour; on a frame and a stroke the popover holds width and style only, the colour being the bar\'s.',
      'Heads: the six heads drawn, the chosen one pressed; "Enden tauschen".',
      'Align: six ways as icon buttons; the name of the hovered one under them. Align has no key.',
      '"Aufgabe daraus" opens a dialog of size S, since it creates (G6): collection and type as two selects — never 22 radios in a row — and one primary act (L-7).',
      'A web link: Adresse · comment · lock · ⋯; Adresse opens a popover that changes that one value.',
      'A file: Öffnen · caption · comment · lock · ⋯.',
      'An object from a newer Hubtask: the board draws its place and keeps all it holds; its bar is lock · ⋯, and ⋯ holds Entfernen only.'
    ] });
})();
