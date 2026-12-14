// SPDX-License-Identifier: Apache-2.0
// Scenes of feedback round 2 (concept §19, D-62 to D-82): the board's colour, chosen with the pattern
// in one panel, and the plate behind a picture that would vanish in one person's light. Drawn after
// the change; the labels are the product's German strings.
(function () {
  'use strict';
  const WB = window.WB;
  const { S, E, ic, pin, desk, phone, canvas, note, frame, text, layer, islTitle, islRight, islUndo, islZoom, menu, pop, P, spec, sheet, toast } = WB;
  const mk = (h) => `<div class="mk">${h}</div>`;
  const segs = (items, on, touch = false) => `<span class="seg ${touch ? 'touch' : ''}">${items.map((s) => `<span class="${s === on ? 'on' : ''}">${s}</span>`).join('')}</span>`;
  const COLOURS = ['default', 'amber', 'blue', 'green', 'violet'];
  const NAME = { default: 'Standard', amber: 'Bernstein', blue: 'Blau', green: 'Grün', violet: 'Violett' };
  const PATTERNS = ['Punkte', 'Linien', 'Keiner'];

  // The swatch group with look board: each swatch the colour's own tone in the theme it stands in.
  const boardSwatches = (on) => `<div class="swg board">${COLOURS.map((c) => `<span class="sw24 ${c === on ? 'on' : ''}"><span><i class="swp pp-${c}">${c === on ? ic('check', 'xs') : ''}</i></span>${NAME[c]}</span>`).join('')}</div>`;
  const panel = (o = {}) => {
    const c = o.colour || 'amber'; const p = o.pattern || 'Linien';
    return `${o.sheet ? `<div class="small sub" style="margin-block-end:var(--sp-100)">${NAME[c]} · ${p}</div>` : `<div class="pvh">Hintergrund<span class="sub small">${NAME[c]} · ${p}</span></div>`}
      <div class="lab">Farbe</div>${boardSwatches(c)}
      <div class="lrow"><span>Muster</span>${segs(PATTERNS, p, o.touch)}</div>`;
  };
  const RETRO = () => [
    frame(40, 40, 380, 470, 'Gut lief'), frame(450, 40, 380, 470, 'Probieren'),
    note(64, 96, 150, 112, 'green', 'Daily um 9:30 bleibt kurz', { by: 'AH' }), note(238, 96, 150, 112, 'amber', 'Pairing beim Import', { by: 'MY' }),
    note(64, 232, 150, 112, 'violet', 'Demo jeden Freitag', { by: 'SR' }), note(474, 96, 150, 112, 'blue', 'Ein Board je Release', { by: 'MY' }),
    note(648, 96, 150, 112, 'slate', 'Weniger Meetings am Mittwoch', { by: 'AH' }), note(474, 232, 150, 112, 'paper', 'Export vor Woche 3 liefern', { by: 'LB' })
  ].join('');
  const isl = (o = {}) => islTitle(o.title || {}) + islRight({}) + islUndo() + islZoom({});
  const boardIn = (colour, overlay, o = {}) => canvas(RETRO(), overlay, { x: o.x ?? 120, y: o.y ?? 70, z: o.z ?? 1, cls: `pp-${colour} ${o.pattern || ''}` });
  // The writer's board menu: one row Hintergrund … with the board's colour and pattern as its value.
  const items = (o = {}) => [
    { i: 'template', t: 'Vorlage aufs Whiteboard legen …' }, { i: 'frame', t: 'Rahmen' }, { i: 'link', t: 'Verweist hierher' }, { i: 'download', t: 'Exportieren …' },
    'sep', { i: 'list', t: 'Als Liste zeigen' }, 'sep', { i: 'users', t: 'Wer das sieht' },
    ...(o.reader ? [] : ['sep', { i: 'grid', t: 'Hintergrund …', s: o.dis ? 'Zurück zu jetzt, um das Whiteboard zu ändern.' : o.value || 'Bernstein · Linien', hov: o.hov, dis: o.dis },
      { raw: '<span class="cbx"></span>', t: 'Am Raster ausrichten', s: 'Für dich, auf diesem Gerät', k: ['Strg', '\''] }]),
    'sep', { i: 'expand', t: 'Fokus', k: ['Strg', '.'] }, { i: 'search', t: 'Auf dem Whiteboard finden', k: ['Strg', 'F'] }
  ].filter((x) => !(o.reader && x.i === 'template'));
  const small = (colour, theme, inner = '', h = 150) => `<div class="cv pp-${colour}" data-theme="${theme}" style="block-size:${h}px">${inner}</div>`;
  const swatchNote = (c) => `<div class="world">${note(18, 20, 118, 88, c === 'default' ? 'paper' : c, 'Notiz', {})}${note(150, 20, 118, 88, 'slate', 'Schiefer', {})}</div>`;

  // ================= colour =================
  S.colour = () => {
    const at = pop(16, 70, panel({}), { w: 340 }).replace('class="pv"', 'class="pv penpop"');
    const main = desk(boardIn('amber', isl({ title: { menuOpen: 1 } }) + at + pin(1, 24, 60) + pin(2, 312, 138) + pin(3, 640, 470), { pattern: 'lines' }));
    const light = COLOURS.map((c, k) => P(k === 0 ? 4 : 0, `${NAME[c]} · hell`, 0, small(c, 'light', swatchNote(c)), '', { raw: 1 }));
    const dark = COLOURS.map((c, k) => P(k === 0 ? 5 : 0, `${NAME[c]} · dunkel`, 0, small(c, 'dark', swatchNote(c)), '', { raw: 1 }));
    const states = [
      P(6, 'The menu of whoever may write: one row, its value the board\'s colour and pattern', 0, `<div class="cv pp-amber lines" style="block-size:470px">${menu(16, 16, items({ hov: 1 }), { w: 330 })}</div>`, '', { raw: 1 }),
      P(7, 'A reader: the board in its colour, no row', 0, `<div class="cv pp-amber lines" style="block-size:470px">${menu(16, 16, items({ reader: 1 }), { w: 330 })}</div>`, '', { raw: 1 }),
      P(8, 'A version looked at: the row waits with its reason', 0, `<div class="cv pp-amber lines" style="block-size:470px">${islTitle({ state: 'old' })}${menu(16, 70, items({ dis: 1 }), { w: 330 })}</div>`, '', { raw: 1 }),
      P(9, 'Still connecting: the choice is not taken, and the board says why', 0, `<div class="cv" style="block-size:240px">${islTitle({ state: 'saving' }).replace('Wird gespeichert …', 'Verbinde …')}${pop(16, 70, panel({ colour: 'default', pattern: 'Punkte' }), { w: 340 }).replace('class="pv"', 'class="pv penpop"')}<div class="toast t-neu" style="position:absolute;z-index:35;left:400px;top:80px;inline-size:440px;white-space:normal">${ic('info')}<span>Das Whiteboard verbindet sich noch. Ansehen und kommentieren geht schon; ändern kannst du, sobald die Verbindung steht.</span></div></div>`, '', { raw: 1, span: 2 }),
      P(10, 'Offline: the choice shows at once and waits to be sent', 0, `<div class="cv pp-blue" style="block-size:240px">${islTitle({ state: 'offline' })}${pop(16, 70, panel({ colour: 'blue', pattern: 'Punkte' }), { w: 340 }).replace('class="pv"', 'class="pv penpop"')}</div>`, '', { raw: 1 })
    ];
    const m = phone(WB.phoneTop(), boardIn('amber', sheet('Hintergrund', panel({ sheet: 1, touch: 1 }), { scrim: 1 }), { x: -30, y: 10, z: 0.62, pattern: 'lines' }) + pin(1, 6, 6));
    return { d: mk(main + spec(5, light) + spec(5, dark) + spec(3, states)), m };
  };
  E.push({ chap: 'round2', id: 'colour', title: 'The board\'s colour', where: 'The panel Hintergrund at the board menu\'s button · each colour in light and in dark · the menu of a writer, of a reader, while a version is looked at · still connecting · offline · the phone\'s sheet',
    widths: 'Drawn at 1440 and 390 (the panel is a sheet). The tablet draws the desktop\'s panel. Dark through the switch above; the rows of five are drawn light and dark whatever the switch says.',
    changes: [
      'Hintergrund … opens a Popover at the title island\'s ⋯ (a sheet on a phone): Farbe, a SwatchGroup of five, each named; Muster, a SegmentedControl of Punkte, Linien and Keiner (D-69). A choice applies at once for everyone.',
      'The board in Bernstein with lines: the stage\'s colour; a frame\'s field and a connector\'s label pill take it, the islands keep their own surfaces.',
      'The five swatches show each colour\'s tone in the viewer\'s theme; the chosen one is ringed and ticked, so colour is never the only sign (D-70).',
      'In light: Standard is today\'s canvas; Bernstein, Blau, Grün and Violett the 100 steps. A plain note and a slate note keep their edge on each (D-65).',
      'In dark each colour keeps its hue in a dark tone (D-64); Standard is today\'s dark canvas.',
      'The menu of whoever may write: Hintergrund … with the board\'s colour and pattern as its value, Am Raster ausrichten after it; the three radio rows are gone.',
      'A reader sees the colour and has no row (D-51).',
      'While a version is looked at, the row is disabled with the reason the other writer rows give.',
      'While the live document connects a choice is not taken; the board says it is still connecting, as for the pattern.',
      'Offline the choice shows at once; the title island counts it among the changes not yet sent, and it is saved when the connection is back.'
    ] });

  // ================= plate =================
  S.plate = () => {
    // Line art drawn in a fixed dark and a fixed light, with see-through around it, and an opaque photo.
    const artPath = (x, y) => `M${x} ${y + 70} C ${x + 30} ${y + 10}, ${x + 70} ${y + 10}, ${x + 90} ${y + 50} S ${x + 140} ${y + 100}, ${x + 160} ${y + 30} M${x + 20} ${y + 90} L ${x + 150} ${y + 90}`;
    const pic = (x, y, kind, plate) => {
      const w = 180; const h = 110;
      const back = plate ? `<rect class="plate" x="${x}" y="${y}" width="${w}" height="${h}"/>` : '';
      if (kind === 'photo') return `<rect class="photo-sky" x="${x}" y="${y}" width="${w}" height="${h}"/><circle class="photo-sun" cx="${x + 140}" cy="${y + 30}" r="16"/><path class="photo-hill" d="M${x} ${y + h} L ${x} ${y + 70} Q ${x + 60} ${y + 40}, ${x + 110} ${y + 75} T ${x + w} ${y + 60} L ${x + w} ${y + h} Z"/>`;
      return `${back}<path class="${kind === 'dark' ? 'art-dark' : 'art-light'}" d="${artPath(x + 10, y + 5)}"/>`;
    };
    const row = (plates) => layer(pic(20, 20, 'dark', plates.dark) + pic(220, 20, 'light', plates.light) + pic(420, 20, 'photo'), 640, 160);
    const tile = (cls, theme, inner, h = 160) => `<div class="cv ${cls}" data-theme="${theme}" style="block-size:${h}px">${inner}</div>`;
    const panels = [
      P(1, 'Light, today: the light line art vanishes (1.08 : 1)', 0, tile('', 'light', row({})), '', { raw: 1 }),
      P(2, 'Light, round 2: the light line art on a dark plate (12.93 : 1); the dark art and the photo as placed', 0, tile('', 'light', row({ light: 1 })), '', { raw: 1 }),
      P(3, 'Dark, today: the dark line art vanishes (1.18 : 1)', 0, tile('', 'dark', row({})), '', { raw: 1 }),
      P(4, 'Dark, round 2: the dark line art on a light plate (13.95 : 1); the light art and the photo as placed', 0, tile('', 'dark', row({ dark: 1 })), '', { raw: 1 }),
      P(5, 'An export on Dunkel: the plate by the same rule, on the export\'s own surface', 0, tile('exp-dark plain', 'dark', row({ dark: 1 })), '', { raw: 1 }),
      P(6, 'An export on Keiner: durchsichtig, no plate (D-81)', 0, tile('see-through', 'light', row({})), '', { raw: 1 }),
      P(7, 'Bernstein in light: the plate where the light art would vanish on the colour', 0, tile('pp-amber', 'light', row({ light: 1 })), '', { raw: 1 }),
      P(8, 'Violett in dark: the plate where the dark art would vanish on the colour', 0, tile('pp-violet', 'dark', row({ dark: 1 })), '', { raw: 1 })
    ];
    const two = (theme) => `<div class="cv" data-theme="${theme}" style="block-size:420px">${islTitle({})}<div class="world" style="transform:translate(30px,80px)">${layer(pic(0, 0, 'dark', theme === 'dark') + pic(0, 150, 'light', theme === 'light'), 220, 280)}</div></div>`;
    const m = phone(WB.phoneTop(), `<div class="cv pp-default" style="block-size:100%">${`<div class="world" style="transform:translate(20px,40px)">${layer(pic(0, 0, 'dark', false) + pic(0, 150, 'light', true) + pic(0, 300, 'photo'), 220, 440)}</div>`}</div>`);
    return { d: mk(spec(2, panels) + spec(2, [P(9, 'One board, a person in light', 0, two('light'), '', { raw: 1 }), P(0, 'The same board, a person in dark', 0, two('dark'), '', { raw: 1 })])), m };
  };
  E.push({ chap: 'round2', id: 'plate', title: 'A plate where a picture would vanish', where: 'Dark and light line art on transparency and a photo · light and dark, today and round 2 · two exports · a coloured board in each light · two people on one board',
    widths: 'Drawn at 1440 and 390 (the same rule, nothing else changes). Each panel carries its own light; the switch above changes the phone only.',
    changes: [
      'Today a see-through picture keeps its own pixels with nothing behind it: light line art on the light board stands at 1.08 : 1.',
      'For a person in light, a picture whose drawn pixels average under 3 : 1 against the board stands on a plate of its own box in the other light (board.picture-plate, corners r.sm). The photo, opaque, and the dark art, which stands out, stay as placed (D-76).',
      'Dark line art on the dark board stands at 1.18 : 1.',
      'For a person in dark the dark art stands on a light plate; the light art, which shows, gets none. The plate follows the picture and the person\'s light, never the theme alone.',
      'An export on Dunkel draws the plate by the same rule against its own surface (D-77).',
      'An export on Keiner stays as it is: the light values, no fill, no plate (D-81).',
      'On a coloured board the rule measures against the colour\'s tone the person sees.',
      'The same on Violett in dark.',
      'One board, two people: each sees the plate of their own light, and nobody\'s picture is changed or stored differently.'
    ] });
})();
