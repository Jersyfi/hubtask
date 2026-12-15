// SPDX-License-Identifier: Apache-2.0
// Scenes of feedback round 1's concept round (concept §18, D-44 to D-61): pen and marker, the
// board's background, Focus. Drawn after the change; the labels are the product's German strings.
(function () {
  'use strict';
  const WB = window.WB;
  const { S, E, ic, ib, pin, desk, tab, phone, canvas, note, frame, text, layer, islTitle, islRight, islUndo, islZoom, tool, tip, tipIn, menu, pop, P, spec, sheet, toast, selBox } = WB;
  const mk = (h) => `<div class="mk">${h}</div>`;
  const ink = (c) => (c === 'ink' ? 'var(--text-primary)' : `var(--label-${c}-fg)`);
  const LIST = ['ink', 'amber', 'orange', 'red', 'magenta', 'violet', 'blue', 'teal', 'green', 'lime', 'slate'];
  const NAME = { ...WB.CNAME, ink: 'Tinte' };
  const segs = (items, on, touch = false) => `<span class="seg ${touch ? 'touch' : ''}">${items.map((s) => `<span class="${s === on ? 'on' : ''}">${s}</span>`).join('')}</span>`;
  const WIDTHS = ['Dünn', 'Mittel', 'Dick'];
  const STYLES = ['Durchgezogen', 'Gestrichelt', 'Gepunktet'];

  // A pen's swatches show the colour its line is drawn in (SwatchGroup look line or marker).
  const lineSwatches = (on, look) => `<div class="swg">${LIST.map((c) => `<span class="sw24 ${c === on ? 'on' : ''}"><span><i class="swl ${look}" style="--c:${ink(c)}">${c === on ? ic('check', 'xs') : ''}</i></span>${NAME[c]}</span>`).join('')}</div>`;
  const penPanel = (o = {}) => {
    const isPen = o.pen !== 'marker'; const c = o.colour || (isPen ? 'blue' : 'amber'); const w = o.width || 'Mittel'; const st = o.style || 'Durchgezogen';
    return `<div class="pvh">${isPen ? 'Stift' : 'Marker'}<span class="sub small">${NAME[c]} · ${w}${isPen ? ` · ${st}` : ''}</span></div>
      <div class="lab">Farbe</div>${lineSwatches(c, isPen ? 'line' : 'marker')}
      <div class="lrow"><span>Stärke</span>${segs(WIDTHS, w, o.touch)}</div>${isPen ? `<div class="lrow"><span>Art</span>${segs(STYLES, st, o.touch)}</div>` : ''}`;
  };
  const tone = (c, marker = false) => `<i class="tone ${marker ? 'mk' : ''}" style="--c:${ink(c)}"></i>`;
  // The dock with the pens' colours (DockTool tone) and their options mark (hasFan).
  const GROUPS = [[['pointer', 'V'], ['hand', 'H']], [['note', 'N'], ['shape', 'R'], ['text', 'T'], ['conn', 'L'], ['frame', 'F']], [['pen', 'P'], ['marker', 'M'], ['eraser', 'E']], [['comment', 'C']]];
  const dockR = (o = {}) => {
    const extra = (i) => (i === 'pen' ? tone(o.pen || 'blue') : i === 'marker' ? tone(o.marker || 'amber', true) : '') + (o.at && o.at[0] === i ? o.at[1] : '');
    const t = (i, k) => tool(i, k, { on: (o.on || 'pointer') === i, fan: i === 'pen', tip: extra(i) + (i === 'marker' ? '<i class="fan"></i>' : '') });
    if (o.phone) {
      const list = o.phoneTools || ['pointer', 'note', 'text', 'comment'];
      return `<div class="fb dock">${list.map((i) => tool(i, '', { touch: 1, on: (o.on || 'pointer') === i, tip: i === 'pen' ? tone(o.pen || 'blue') : '' })).join('')}<span class="seam"></span><span class="ib touch">${ic('plus')}</span></div>`;
    }
    return `<div class="fb dock">${GROUPS.map((g) => g.map(([i, k]) => t(i, k)).join('')).join('<i class="seam"></i>')}<i class="seam"></i><span class="btn sub ins">${ic('plus')}${o.tablet ? '' : 'Einfügen'}</span></div>`;
  };
  // The top-right island with the Focus button at its end (concept §18.3).
  const islRightF = (o = {}) => islRight(o.right || {}).replace(/<\/div>$/, `<i class="seam"></i>${ib(o.focus ? 'minimize' : 'expand', { on: o.focus })}</div>`);
  const RETRO = () => [
    frame(40, 40, 380, 470, 'Gut lief'), frame(450, 40, 380, 470, 'Probieren'),
    note(64, 96, 150, 112, 'green', 'Daily um 9:30 bleibt kurz', { by: 'AH' }), note(238, 96, 150, 112, 'green', 'Pairing beim Import', { by: 'MY' }),
    note(64, 232, 150, 112, 'green', 'Demo jeden Freitag', { by: 'SR' }), note(474, 96, 150, 112, 'blue', 'Ein Board je Release', { by: 'MY' }),
    note(648, 96, 150, 112, 'blue', 'Weniger Meetings am Mittwoch', { by: 'AH' }), note(474, 232, 150, 112, 'blue', 'Export vor Woche 3 liefern', { by: 'LB' })
  ].join('');
  const STROKES = layer(`<path d="M640 260 C 690 236, 790 232, 812 268 C 830 300, 806 352, 760 360 C 700 370, 650 356, 640 320 C 632 292, 650 262, 680 254" style="fill:none;stroke:${ink('blue')};stroke-width:3;stroke-linecap:round"/>
    <path d="M474 400 C 580 398, 700 402, 812 399" style="fill:none;stroke:${ink('amber')};stroke-width:16;stroke-linecap:round;opacity:.4"/>
    <path d="M250 380 C 300 420, 360 430, 430 410" style="fill:none;stroke:${ink('red')};stroke-width:3;stroke-linecap:round"/>`, 900, 560);
  const board = (overlay, o = {}) => canvas(RETRO() + STROKES, overlay, { x: o.x ?? 120, y: o.y ?? 70, z: o.z ?? 1, cls: o.cls || '' });
  const isl = (o = {}) => islTitle(o.title || {}) + islRightF(o) + islUndo() + islZoom(o.zoom || {});

  // ================= pens =================
  S.pens = () => {
    const panelAt = `<div class="pv penpop" style="left:50%;bottom:calc(100% + var(--sp-150));transform:translateX(-50%)">${penPanel({})}${pin(2, -10, -10)}</div>${pin(1, 26, -14)}`;
    const main = board(isl() + dockR({ on: 'pen', at: ['pen', panelAt] }) + pin(3, 990, 470) + pin(4, 940, 320));
    const mini = (inner, h = 200, cls = '') => `<div class="cv ${cls}" style="block-size:${h}px">${inner}</div>`;
    const svg = (inner, w = 300, h = 170) => `<svg class="ob" width="${w}" height="${h}" style="left:0;top:0">${inner}</svg>`;
    const angular = 'M30 120 L 62 96 L 104 92 L 140 112 L 176 126 L 214 110 L 250 88';
    const smooth = 'M30 120 C 48 104, 78 92, 104 94 C 128 96, 150 118, 176 122 C 200 124, 228 100, 250 88';
    const mark = (d, c) => `<path d="${d}" style="fill:none;stroke:${c};stroke-width:16;stroke-linecap:round;stroke-linejoin:round;opacity:.4"/>`;
    const cursorAt = '<span class="pcur" style="left:246px;top:80px"></span>';
    const panels = [
      P(5, 'The two panels at their own size: the pen with Art, the marker without (D-61)', 0, `<div class="row" style="gap:var(--sp-300);align-items:flex-start;padding:var(--sp-200)"><div class="pv penpop static">${penPanel({})}</div><div class="pv penpop static">${penPanel({ pen: 'marker' })}</div></div>`, '', { raw: 1, span: 2 }),
      P(6, 'Today, while drawing: ink at the base width, angular', 0, mini(svg(mark(angular, ink('ink'))) + cursorAt), '', { raw: 1 }),
      P(7, 'Round 1, while drawing: the line as it is stored', 0, mini(svg(mark(smooth, ink('amber'))) + cursorAt), 'the same after letting go', { raw: 1 }),
      P(8, 'Shift held: a straight line in steps of 15° (here 30°)', 0, mini(svg(`<line x1="40" y1="150" x2="300" y2="150" style="stroke:var(--accent-primary);stroke-width:1;stroke-dasharray:4 4"/><path d="M40 150 L 256 25" style="stroke:${ink('blue')};stroke-width:3;stroke-linecap:round"/>`, 420, 200) +
        `<div class="fb" style="left:300px;bottom:var(--sp-150)">${tool('pen', 'P', { on: 1, fan: 1, tip: tone('blue') + tipIn('Stift', 'Zeichnet frei. Mit Umschalt eine gerade Linie. Noch einmal drücken für Farbe und Breite. Blau, mittel.', 'P', 'left') })}${tool('marker', 'M', { tip: tone('amber', true) })}${tool('eraser', 'E')}</div>`, 220), '', { raw: 1 }),
      P(9, 'The eraser: its ring; what it crossed is faint until the press ends, then goes as one undo step', 0, mini(svg(`<path d="M40 50 C 120 20, 210 90, 300 50" style="fill:none;stroke:${ink('ink')};stroke-width:3;stroke-linecap:round"/>
        <path d="M50 120 C 130 90, 200 160, 310 110" style="fill:none;stroke:${ink('blue')};stroke-width:6;stroke-linecap:round;opacity:.3"/>
        <path d="M70 176 C 160 166, 240 188, 340 172" style="fill:none;stroke:${ink('amber')};stroke-width:16;stroke-linecap:round;opacity:.12"/>
        <circle cx="214" cy="176" r="8" style="fill:none;stroke:var(--border-strong);stroke-width:1.5"/>`, 420, 210) +
        `<div class="fb" style="left:300px;bottom:var(--sp-150)">${tool('pen', 'P', { tip: tone('blue') })}${tool('marker', 'M', { tip: tone('amber', true) })}${tool('eraser', 'E', { on: 1 })}</div>` +
        toast(20, 10, '2 Zeichnungen wegradiert', {}).replace('class="toast', 'class="toast said'), 240), 'said politely, not shown', { raw: 1 })
    ];
    const t = tab(board(isl({ zoom: { tablet: 1 }, right: { compact: 1 } }) + dockR({ on: 'pen', tablet: 1, at: ['pen', `<div class="pv penpop coarse" style="left:50%;bottom:calc(100% + var(--sp-150));transform:translateX(-50%)">${penPanel({ touch: 1 })}</div>`] }), { x: 20, y: 80, z: 0.8 }) + pin(1, 6, 6));
    const chosen = phone(WB.phoneTop(), board(dockR({ phone: 1, on: 'pen', phoneTools: ['pointer', 'pen', 'note', 'text', 'comment'] }), { x: -30, y: 10, z: 0.62 }) + pin(1, 6, 6));
    const m = chosen + '<div style="block-size:var(--sp-300)"></div>' + phone(WB.phoneTop(), board(dockR({ phone: 1, on: 'pen', phoneTools: ['pointer', 'pen', 'note', 'text', 'comment'] }) +
      sheet('Stift', penPanel({ touch: 1 }).replace(/<div class="pvh">.*?<\/div>/s, '<div class="small sub" style="margin-block-end:var(--sp-100)">Blau · Mittel · Durchgezogen</div>'), { scrim: 1 }), { x: -30, y: 10, z: 0.62 }));
    return { d: mk(desk(main) + spec(2, panels)), t, m };
  };
  E.push({ chap: 'round1', id: 'pens', title: 'Pen and marker', where: 'The pen chosen and pressed again · the two panels · while drawing · Shift · the eraser · tablet and phone',
    widths: 'Drawn at 1440, 820 (the same panel with thumb-sized swatches) and 390 (the chosen pen stands in the dock after select; pressed again, its options are a sheet). Dark through the switch above.',
    changes: [
      'Each pen shows its colour as a dot at its dock button\'s top corner, the marker in its see-through tone; both carry the corner mark that says a tool has options (DockTool tone, hasFan).',
      'A second press of the chosen pen — a click, P again or Enter — opens its options at the pen: Farbe (ink and the ten label colours), Stärke and, for the pen, Art. It closes when a stroke starts, on Esc or a press elsewhere (D-44).',
      'A marker line in amber, at the marker\'s see-through token (D-45).',
      'A pen line in blue: a new stroke takes the pen\'s options, kept per pen on this device (D-47).',
      'The pen\'s swatches show the colour a line is drawn in (SwatchGroup look line); the marker\'s show its see-through tone (look marker) and it has no Art.',
      'Today the line in progress is ink at the base width and angular where the pointer moved fast.',
      'Round 1: the line in progress has its colour, width, smoothing and see-through from the first point; letting go changes nothing.',
      'With Shift held the line runs straight from its start in steps of 15°; the pen\'s tooltip says so and says that a second press opens colour and width.',
      'The eraser\'s ring is its reach, counting a stroke\'s own width; crossed strokes go faint and are taken off together when the press ends; the board says "2 Zeichnungen wegradiert" to a screen reader.'
    ] });

  // ================= penbar =================
  S.penbar = () => {
    const linePop = (isPen) => pop(0, null, `<div class="pvh">Linie<span class="sub small">${isPen ? 'Zeichnung' : 'Zeichnung · Marker'}</span></div><div class="lrow"><span>Stärke</span>${segs(WIDTHS, isPen ? 'Dick' : 'Mittel')}</div>${isPen ? `<div class="lrow"><span>Art</span>${segs(STYLES, 'Gestrichelt')}</div>` : ''}`, { style: 'bottom:calc(100% + var(--sp-100));inline-size:max-content' });
    const tile = (isPen) => {
      const path = isPen ? `<path d="M90 250 C 170 200, 270 290, 380 236 C 430 212, 470 222, 500 240" style="fill:none;stroke:${ink('blue')};stroke-width:6;stroke-dasharray:24 18;stroke-linecap:round"/>`
        : `<path d="M90 250 C 200 244, 330 254, 500 246" style="fill:none;stroke:${ink('amber')};stroke-width:16;stroke-linecap:round;opacity:.4"/>`;
      return `<div class="cv" style="block-size:340px">${isPen ? '' : text(96, 232, 420, 'Der Export kommt in Woche 3', { size: 'L' })}<svg class="ob" width="580" height="340" style="left:0;top:0">${path}</svg>${layer(selBox(82, isPen ? 196 : 232, 428, isPen ? 98 : 30, { noRot: 1 }), 580, 340)}
        <div class="fb" style="left:150px;top:${isPen ? 128 : 166}px"><span class="swb" style="position:relative"><i class="swl ${isPen ? 'line' : 'marker'}" style="--c:${ink(isPen ? 'blue' : 'amber')}"></i></span>${ib('line', { on: 1, tip: linePop(isPen) })}<i class="seam"></i>${ib('comment')}${ib('lock')}${ib('more')}</div></div>`;
    };
    return { d: mk(spec(2, [P(1, 'A pen\'s stroke chosen: Linie offers Stärke and Art', 0, tile(true), '', { raw: 1 }), P(2, 'A marker\'s stroke chosen: Linie offers Stärke alone', 0, tile(false), 'drawn solid whatever it stores (D-61)', { raw: 1 })])) };
  };
  E.push({ chap: 'round1', id: 'penbar', title: 'The bar at a stroke', where: 'A pen\'s stroke and a marker\'s stroke chosen, the Linie popover open',
    widths: 'Drawn at 1440; the bar is the selection bar of scene select at every width.',
    changes: [
      'A pen\'s stroke keeps today\'s acts: its colour, Linie with Stärke and Art, comment, lock and ⋯. Dashes grow with the width (feedback round 1, F5).',
      'A marker\'s stroke offers Stärke alone; its colour swatch shows the see-through tone. Nothing else of the bar changes in this round.'
    ] });

  // ================= background =================
  S.background = () => {
    const content = note(40, 30, 150, 112, 'blue', 'Weniger Meetings am Mittwoch', { by: 'AH' }) + note(214, 30, 150, 112, 'amber', 'Im Mai entscheiden', { by: 'MY' }) + text(40, 168, 300, 'Offene Fragen', { size: 'L', bold: 1, h: 28 });
    const cv = (cls, h = 220, inner = content) => `<div class="cv ${cls}" style="block-size:${h}px">${inner}</div>`;
    const zoomed = (cls, z) => `<div class="cv ${cls}" style="block-size:220px"><div class="world" style="transform:scale(${z});transform-origin:0 0">${content}</div></div>`;
    const radio = (on) => (on ? ic('check') : '<span></span>');
    const box = (on) => `<span class="cbx ${on ? 'on' : ''}">${on ? ic('check', 'xs') : ''}</span>`;
    const items = (o = {}) => [
      ...(o.reader ? [] : [{ i: 'template', t: 'Vorlage aufs Whiteboard legen …' }]), { i: 'frame', t: 'Rahmen' }, { i: 'link', t: 'Verweist hierher' }, { i: 'download', t: 'Exportieren …' },
      'sep', { i: 'list', t: 'Als Liste zeigen' }, 'sep', { i: 'users', t: 'Wer das sieht' },
      ...(o.reader ? [] : ['sep', { h: 'Hintergrund' }, { raw: radio(o.bg === 'dots'), t: 'Punkte', on: o.bg === 'dots' }, { raw: radio(o.bg === 'lines'), t: 'Linien', on: o.bg === 'lines' }, { raw: radio(o.bg === 'none'), t: 'Keiner', on: o.bg === 'none' },
        'sep', { raw: box(o.snap), t: 'Am Raster ausrichten', s: 'Für dich, auf diesem Gerät', k: ['Strg', '\''] }]),
      'sep', { i: 'expand', t: 'Fokus', k: ['Strg', '.'] }, { i: 'search', t: 'Auf dem Whiteboard finden', k: ['Strg', 'F'] }
    ];
    const writer = desk(canvas(RETRO() + STROKES, isl({ title: { menuOpen: 1 } }) + dockR() + menu(16, 70, items({ bg: 'lines', snap: 1 }), { w: 320 }) + pin(1, 344, 200) + pin(2, 344, 300) + pin(3, 344, 345), { x: 120, y: 70, cls: 'lines' }));
    const panels = [
      P(4, 'Punkte, the default: today\'s look', 0, cv(''), '', { raw: 1 }), P(5, 'Linien: the subtle border colour, behind the content', 0, cv('lines'), '', { raw: 1 }), P(6, 'Keiner', 0, cv('plain'), '', { raw: 1 }),
      P(7, '25 %: a step under 10 px, so every fifth is drawn (25 px)', 0, zoomed('far', 0.25), '', { raw: 1 }), P(8, '100 %: a step of 20 px', 0, zoomed('', 1), '', { raw: 1 }), P(9, '200 %: a step of 40 px', 0, zoomed('near', 2), '', { raw: 1 }),
      P(10, 'A reader\'s menu: neither item; the board shows its pattern', 0, `<div class="cv lines" style="block-size:420px">${menu(16, 16, items({ reader: 1 }), { w: 320 })}</div>`, '', { raw: 1 })
    ];
    const m = phone(WB.phoneTop(), canvas(RETRO(), dockR({ phone: 1 }) + sheet('Retro Sprint 24', `<div class="mn static">${items({ bg: 'dots' }).filter((x) => x === 'sep' || ((!x.k || x.t === 'Am Raster ausrichten' || x.t === 'Fokus') && !/^(Vorlage|Exportieren)/.test(x.t || ''))).map((x) => (x.k ? { ...x, k: undefined } : x)).map(WB.mi).join('')}</div>`, { scrim: 1 }), { x: -30, y: 10, z: 0.62 }) + pin(1, 6, 6));
    return { d: mk(writer + spec(3, panels)), m };
  };
  E.push({ chap: 'round1', id: 'background', title: 'The board\'s background', where: 'The board menu of a writer with Hintergrund, Am Raster ausrichten and Fokus · the three patterns · three zoom levels · a reader\'s menu · the phone\'s sheet',
    widths: 'Drawn at 1440 and 390 (the board menu is the phone\'s sheet, without keys). The tablet draws the desktop\'s menu. Dark through the switch above.',
    changes: [
      'Hintergrund is a group of three items in the board menu, the board\'s pattern ticked; it replaces Raster zeigen. The menu has no submenu (MenuItem kind radio).',
      'Am Raster ausrichten is a checkbox item with its key Strg \' and the words "Für dich, auf diesem Gerät": snap is one person\'s, kept over a reload (D-54).',
      'Fokus with its key Strg . (concept §18.3, scene focus).',
      'Punkte, the default of every board: a dot every 20 units in the border colour (D-52).',
      'Linien: a square grid of the same step in the subtle border colour.',
      'Keiner: the canvas alone.',
      'Far out a step under 10 screen pixels draws only every fifth dot or line, so a board never turns grey.',
      'At 100 % every step is drawn; snapping keeps the 20-unit step at every zoom.',
      'At 200 % the step is 40 pixels.',
      'A reader sees the board\'s pattern and neither item: a reader changes no board and places nothing.'
    ] });

  // ================= focus =================
  S.focus = () => {
    const before = desk(board(isl() + dockR() + tip(1030, 64, 'Fokus', 'Blendet die App um das Whiteboard aus.', ['Strg', '.'], 'down') + pin(1, 1150, 70)));
    const notice = '<div class="fsnote">Zum Beenden des Vollbildmodus Esc drücken</div>';
    const inF = `<div class="mk mk-app focus" style="block-size:900px"><main class="mk-main">${board(isl({ focus: 1 }) + dockR() + notice + tip(1290, 64, 'Fokus verlassen', 'Esc beendet auch den Vollbildmodus des Browsers.', ['Strg', '.'], 'down') + pin(2, 1414, 70), { x: 260, y: 90 })}</main></div>`;
    const focusIsl = `<div class="fb tl">${ib('minimize', { cls: 'touch' })}<span class="ttl small">Retro Sprint 24</span>${ib('more', { cls: 'touch' })}</div>`;
    const m = `<div class="mk mk-phone" style="block-size:844px"><main class="mk-pmain">${canvas(RETRO(), focusIsl + dockR({ phone: 1 }), { x: -30, y: 60, z: 0.62 })}</main></div>`;
    const t = `<div class="mk mk-app focus" style="block-size:1180px"><main class="mk-main">${board(isl({ focus: 1, right: { compact: 1 }, zoom: { tablet: 1 } }) + dockR({ tablet: 1 }), { x: 20, y: 90, z: 0.8 })}</main></div>`;
    return { d: mk(before + `<div style="block-size:var(--sp-400)"></div>` + inF), t, m: phone(WB.phoneTop(), canvas(RETRO(), dockR({ phone: 1 }), { x: -30, y: 10, z: 0.62 })) + `<div style="block-size:var(--sp-300)"></div>` + m };
  };
  E.push({ chap: 'round1', id: 'focus', title: 'Focus', where: 'The board before Focus, with the button\'s tooltip · in Focus · a tablet in Focus · a phone before and in Focus',
    widths: 'Drawn at 1440 (before and in Focus), 820 (in Focus) and 390 (before and in Focus). Dark through the switch above.',
    changes: [
      'The Fokus button stands at the end of the top-right island, its glyph maximize-2; its tooltip names it, says what it does and its key Strg . (D-56). The board menu holds Fokus too.',
      'In Focus the app bar and the sidebar are gone and the browser shows the page in full screen (D-57). Every island and the dock stay (D-58). The button is pressed, named Fokus verlassen, with the glyph minimize-2; its tooltip says that Esc also leaves the browser\'s full screen. The grey notice at the top is the browser\'s own; the board draws nothing there. Nothing slides: the frame goes at once.'
    ] });
})();
