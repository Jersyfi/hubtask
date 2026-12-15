// SPDX-License-Identifier: Apache-2.0
// Mockups of docs/backlog/whiteboard/README.md — helpers: the frame, the atoms and the board kit.
//
// COPIED, not linked: tile, htile, key, loz, av, avs, chip, the app bar, the hub sidebar and the phone
// top bar are copied from docs/backlog/work-surface/mockups/mock.js, and the board kit (canvas, notes,
// frames, cards, cursors, islands, dock, thumbnails) continues mock2.js of the same folder, so these
// mockups stand alone and can be published as one page. Where the kit changed, the concept says why:
// objects are inline SVG (exact proportions), the chrome is the design system's FloatingBar, Menu,
// Popover, Tooltip, pane and Sheet (W-15), and the dock shows its keys under the glyph (L-11).
// Plain functions returning HTML strings; every value is a token class or a token variable.
(function () {
  'use strict';
  const I = window.WBI;
  const ic = (n, cls = '') => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${I[n] || ''}</svg>`;
  const PROD = { whiteboards: { i: 'frame', p: 'amber' }, pages: { i: 'book', p: 'teal' }, work: { i: 'entry', p: 'indigo' }, plans: { i: 'calendar', p: 'orange' } };
  const tile = (p, size = '') => { const x = PROD[p] || { i: p, p: 'blue' }; return `<span class="tile ${size}" data-p="${x.p}">${ic(x.i)}</span>`; };
  const htile = (icon, c, size = '') => `<span class="tile ${size}" data-p="${c}">${ic(icon)}</span>`;
  const key = (p, k) => `<span class="key">${tile(p)}${k}</span>`;
  const loz = (t, tone = 'neu', icon = '') => `<span class="loz t-${tone}">${icon ? ic(icon) : ''}${t}</span>`;
  const PEOPLE = { JK: 'blue', AH: 'violet', MY: 'teal', SR: 'orange', LB: 'lime', CN: 'magenta', TB: 'slate', JW: 'amber', ER: 'green', PN: 'red' };
  const NAMES = { JK: 'Jana', AH: 'Amelia', MY: 'Mehmet', SR: 'Sven', LB: 'Lukas', CN: 'Clara', TB: 'Tom', JW: 'Jonas', ER: 'Emil', PN: 'Priya' };
  const av = (i, s = '') => `<span class="av ${s}" data-p="${PEOPLE[i] || 'slate'}">${i}</span>`;
  const avs = (list, s = '', more = 0) => `<span class="avs">${list.map((i) => av(i, s)).join('')}${more ? `<span class="av ${s} more">+${more}</span>` : ''}</span>`;
  const chip = (t, icon = '', cls = '') => `<span class="chip ${cls}">${icon ? ic(icon, 'xs') : ''}${t}</span>`;
  const kbd = (k, sm = true) => `<span class="kbd ${sm ? 'sm' : ''}">${k}</span>`;
  const keys = (...ks) => `<span class="keys">${ks.map((k) => kbd(k)).join('')}</span>`;
  const btn = (t, cls = '', icon = '') => `<span class="btn ${cls}">${icon ? ic(icon) : ''}${t}</span>`;
  const ib = (icon, o = {}) => `<span class="ib ${o.cls || ''} ${o.hov ? 'hov' : ''} ${o.fr ? 'fr' : ''}" ${o.on ? 'aria-pressed="true"' : ''} ${o.dis ? 'aria-disabled="true"' : ''}>${ic(icon)}${o.count ? `<span class="count">${o.count}</span>` : ''}${o.tip || ''}</span>`;
  const pin = (n, x, y) => `<span class="pin" style="left:${x}px;top:${y}px">${n}</span>`;
  const COLORS = ['amber', 'orange', 'red', 'magenta', 'violet', 'blue', 'teal', 'green', 'lime', 'slate'];
  const CNAME = { amber: 'Bernstein', orange: 'Orange', red: 'Rot', magenta: 'Magenta', violet: 'Violett', blue: 'Blau', teal: 'Petrol', green: 'Grün', lime: 'Limette', slate: 'Schiefer', ink: 'Tinte', paper: 'Papier', none: 'Keine' };

  // ---------- the frame (copied from the work-surface mockups, trimmed to what a board needs) ----------
  const nr = (icon, name, o = {}) => `<div class="mk-nr ${o.cur ? 'cur' : ''} ${o.sub ? 'sub' : ''}">${o.raw || ic(icon, 's')}<span class="n">${name}</span>${o.fig ? `<em>${o.fig}</em>` : ''}</div>`;
  const sideHub = (cur = 'Retro Sprint 24', extra = []) => `<nav class="mk-side">${nr('sun', 'Heute', { fig: '2' })}${nr('inbox', 'Eingang')}${nr('usercheck', 'Wartet auf dein Ja')}<hr>
    ${nr('chevl', 'Alle Hubs')}<div class="mk-nr semi">${htile('rocket', 'blue')}<span class="n">Produktentwicklung</span>${ic('star', 's')}</div>
    ${nr('home', 'Übersicht')}${nr('calendar', 'Plan', { fig: 'Sprint 24' })}${nr('clock', 'Zeit')}${nr('flag', 'Ziele')}
    <div class="mk-sh">${ic('chevd', 'xs')}Sammlungen</div>${nr('copy', 'Team Atlas – Mobile App', { fig: '7 offen' })}${nr('copy', 'Team Boreal – Platform', { fig: '4 offen' })}
    <div class="mk-sh">${ic('chevd', 'xs')}Inhalte · ${6 + extra.length}</div>
    ${['Retro Sprint 24', 'Anmeldefluss mit Passkey', 'Roadmap 2027 – Workshop', ...extra].map((n) => nr('frame', n, { cur: cur === n })).join('')}${nr('book', 'Team-Rituale', { cur: cur === 'Team-Rituale' })}${nr('book', 'Handbuch Produktentwicklung')}${nr('book', 'Architekturüberblick')}
    <div class="foot"><hr>${nr('gear', 'Verwaltung')}${nr('archive', 'Archiv')}${nr('trash', 'Papierkorb')}</div></nav>`;
  const appbar = (tablet = false, o = {}) => `<header class="mk-bar">${ic(tablet ? 'list' : 'pane')}<span class="mk-logo"><i></i>hubtask</span><span class="mk-search">${ic('search', 's')}Suchen oder einen Befehl ausführen${kbd('⌘K')}</span><span class="mk-capture ${o.capFocus ? 'fr' : ''}">${ic('plus', 's')}Erstellen</span><span class="mk-barend">${ic('help')}<span class="mk-sync">${ic('saved', 's')}</span>${av('JK')}</span></header>`;
  const desk = (main, o = {}) => `<div class="mk mk-app" style="block-size:900px">${appbar(false, o)}<div class="mk-body">${o.side || sideHub(o.cur)}<main class="mk-main">${main}</main></div></div>`;
  const tab = (main, o = {}) => `<div class="mk mk-app" style="block-size:1180px">${appbar(true, o)}<main class="mk-main">${main}</main></div>`;
  const ptop = (back, title, sub, end = '') => `<header class="mk-ptop">${ib('chevl', { cls: 'touch' })}<span class="t"><b>${title}</b>${sub ? `<small>${sub}</small>` : ''}</span>${end}</header>`;
  const phone = (top, main, foot = '') => `<div class="mk mk-phone" style="block-size:844px">${top}<main class="mk-pmain">${main}</main>${foot}</div>`;
  const BOTTOM = [['sun', 'Heute'], ['board', 'Durchsuchen'], ['plus', 'Erstellen'], ['inbox', 'Eingang'], ['search', 'Suche']];
  const phoneNav = (cur = 'Durchsuchen') => `<nav class="mk-bottom">${BOTTOM.map(([i, n]) => `<div class="${n === cur ? 'cur' : ''}">${ic(i === 'board' ? 'grid' : i)}${n}</div>`).join('')}</nav>`;

  // ---------- the board: canvas and world ----------
  // canvas(world, overlay, {x, y, z}) — world is drawn in board units, overlay in screen pixels.
  const canvas = (world, overlay = '', o = {}) => `<div class="cv ${o.cls || ''}" style="${o.style || ''}"><div class="world" style="transform:translate(${o.x || 0}px,${o.y || 0}px) scale(${o.z || 1})">${world}</div>${overlay}</div>`;
  const FS = { S: 'var(--fs-075)', M: 'var(--fs-100)', L: 'var(--fs-300)', XL: 'var(--fs-450)', 26: 'var(--fs-500)', 32: 'var(--fs-600)', 48: '48px' };
  const rot = (o, w, h) => (o.rot ? `transform:rotate(${o.rot}deg);transform-origin:${w / 2}px ${h / 2}px;` : '');
  const svgBox = (x, y, w, h, inner, o = {}, cls = '') => `<svg class="ob ${cls}" ${o.c ? `data-p="${o.c}"` : ''} width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" style="left:${x}px;top:${y}px;${rot(o, w, h)}${o.style || ''}">${inner}</svg>`;
  const fo = (x, y, w, h, html, style = '', cls = '') => `<foreignObject x="${x}" y="${y}" width="${w}" height="${h}"><div xmlns="http://www.w3.org/1999/xhtml" class="tx ${cls}" style="${style}">${html}</div></foreignObject>`;
  const by = (i) => (i ? `<span class="by">${NAMES[i] || i}</span>` : '');

  // a note: label colour, words at a size, the author at its foot; grows with its words (W-8)
  const note = (x, y, w, h, c, html, o = {}) => svgBox(x, y, w, h,
    `<rect width="${w}" height="${h}" rx="4" style="fill:var(--tb)"/>${fo(12, 10, w - 24, h - 20, html, `font-size:${FS[o.size || 'M']};text-align:${o.align || 'start'}`, 'on-label')}${o.by ? fo(0, 0, w, h, by(o.by), 'position:relative', 'on-label') : ''}`, { ...o, c }, 'note-o');

  // twenty outlines (concept §5.4) as paths in a w×h box
  const OUT = {
    rect: (w, h) => `<rect x="1" y="1" width="${w - 2}" height="${h - 2}" rx="2"/>`,
    rounded: (w, h) => `<rect x="1" y="1" width="${w - 2}" height="${h - 2}" rx="${Math.min(w, h) / 5}"/>`,
    ellipse: (w, h) => `<ellipse cx="${w / 2}" cy="${h / 2}" rx="${w / 2 - 1}" ry="${h / 2 - 1}"/>`,
    triangle: (w, h) => `<path d="M${w / 2} 1 L${w - 1} ${h - 1} L1 ${h - 1}Z"/>`,
    diamond: (w, h) => `<path d="M${w / 2} 1 L${w - 1} ${h / 2} L${w / 2} ${h - 1} L1 ${h / 2}Z"/>`,
    pentagon: (w, h) => poly(w, h, 5), hexagon: (w, h) => `<path d="M${w * 0.25} 1 L${w * 0.75} 1 L${w - 1} ${h / 2} L${w * 0.75} ${h - 1} L${w * 0.25} ${h - 1} L1 ${h / 2}Z"/>`,
    octagon: (w, h) => `<path d="M${w * 0.3} 1 L${w * 0.7} 1 L${w - 1} ${h * 0.3} L${w - 1} ${h * 0.7} L${w * 0.7} ${h - 1} L${w * 0.3} ${h - 1} L1 ${h * 0.7} L1 ${h * 0.3}Z"/>`,
    star: (w, h) => star(w, h), cross: (w, h) => `<path d="M${w * 0.35} 1 H${w * 0.65} V${h * 0.35} H${w - 1} V${h * 0.65} H${w * 0.65} V${h - 1} H${w * 0.35} V${h * 0.65} H1 V${h * 0.35} H${w * 0.35}Z"/>`,
    arrowr: (w, h) => `<path d="M1 ${h * 0.3} H${w * 0.62} V1 L${w - 1} ${h / 2} L${w * 0.62} ${h - 1} V${h * 0.7} H1Z"/>`,
    arrowl: (w, h) => `<path d="M${w - 1} ${h * 0.3} H${w * 0.38} V1 L1 ${h / 2} L${w * 0.38} ${h - 1} V${h * 0.7} H${w - 1}Z"/>`,
    bubble: (w, h) => `<path d="M${w * 0.12} 1 H${w * 0.88} Q${w - 1} 1 ${w - 1} ${h * 0.15} V${h * 0.6} Q${w - 1} ${h * 0.75} ${w * 0.88} ${h * 0.75} H${w * 0.4} L${w * 0.18} ${h - 1} L${w * 0.24} ${h * 0.75} H${w * 0.12} Q1 ${h * 0.75} 1 ${h * 0.6} V${h * 0.15} Q1 1 ${w * 0.12} 1Z"/>`,
    cloud: (w, h) => `<path d="M${w * 0.25} ${h * 0.92} C${w * 0.05} ${h * 0.92} 1 ${h * 0.62} ${w * 0.16} ${h * 0.5} C${w * 0.08} ${h * 0.22} ${w * 0.36} ${h * 0.08} ${w * 0.48} ${h * 0.24} C${w * 0.56} ${h * 0.02} ${w * 0.86} ${h * 0.06} ${w * 0.84} ${h * 0.36} C${w - 1} ${h * 0.4} ${w - 1} ${h * 0.9} ${w * 0.78} ${h * 0.92}Z"/>`,
    process: (w, h) => OUT.rect(w, h), terminal: (w, h) => `<rect x="1" y="1" width="${w - 2}" height="${h - 2}" rx="${h / 2 - 1}"/>`, decision: (w, h) => OUT.diamond(w, h),
    data: (w, h) => `<path d="M${w * 0.18} 1 H${w - 1} L${w * 0.82} ${h - 1} H1Z"/>`,
    document: (w, h) => `<path d="M1 1 H${w - 1} V${h * 0.8} C${w * 0.75} ${h * 0.62} ${w * 0.55} ${h * 0.98} ${w * 0.3} ${h * 0.92} C${w * 0.15} ${h * 0.88} ${w * 0.07} ${h * 0.82} 1 ${h * 0.85}Z"/>`,
    store: (w, h) => `<path d="M1 ${h * 0.14} C1 -${h * 0.04} ${w - 1} -${h * 0.04} ${w - 1} ${h * 0.14} V${h * 0.86} C${w - 1} ${h * 1.04} 1 ${h * 1.04} 1 ${h * 0.86}Z"/><path d="M1 ${h * 0.14} C1 ${h * 0.32} ${w - 1} ${h * 0.32} ${w - 1} ${h * 0.14}" style="fill:none"/>`,
    manual: (w, h) => `<path d="M1 1 H${w - 1} L${w * 0.84} ${h - 1} H${w * 0.16}Z"/>`,
    sub: (w, h) => `${OUT.rect(w, h)}<path d="M${w * 0.1} 1 V${h - 1} M${w * 0.9} 1 V${h - 1}" style="fill:none"/>`
  };
  function poly(w, h, n) { const pts = []; for (let k = 0; k < n; k++) { const a = -Math.PI / 2 + (k * 2 * Math.PI) / n; pts.push(`${(w / 2 + (w / 2 - 1) * Math.cos(a)).toFixed(1)} ${(h / 2 + 2 + (h / 2 - 1) * Math.sin(a)).toFixed(1)}`); } return `<path d="M${pts.join(' L')}Z"/>`; }
  function star(w, h) { const pts = []; for (let k = 0; k < 10; k++) { const a = -Math.PI / 2 + (k * Math.PI) / 5; const r = k % 2 ? 0.42 : 1; pts.push(`${(w / 2 + (w / 2 - 1) * r * Math.cos(a)).toFixed(1)} ${(h / 2 + 3 + (h / 2 - 1) * r * Math.sin(a)).toFixed(1)}`); } return `<path d="M${pts.join(' L')}Z"/>`; }
  const OUTLINES = {
    basic: [['rect', 'Rechteck'], ['rounded', 'Abgerundet'], ['ellipse', 'Ellipse'], ['triangle', 'Dreieck'], ['diamond', 'Raute'], ['pentagon', 'Fünfeck'], ['hexagon', 'Sechseck'], ['octagon', 'Achteck'], ['star', 'Stern'], ['cross', 'Kreuz'], ['arrowr', 'Pfeil nach rechts'], ['arrowl', 'Pfeil nach links'], ['bubble', 'Sprechblase'], ['cloud', 'Wolke']],
    flow: [['process', 'Schritt'], ['terminal', 'Start oder Ende'], ['decision', 'Entscheidung'], ['data', 'Daten'], ['document', 'Dokument'], ['store', 'Speicher'], ['manual', 'Handarbeit'], ['sub', 'Teilablauf']]
  };
  const lineStyle = (o) => `stroke:${o.line ? `var(--label-${o.line}-fg)` : 'var(--text-primary)'};stroke-width:${o.lw || 1.5};${o.dash ? 'stroke-dasharray:6 4;' : ''}`;
  const fillOf = (f) => (f === 'none' ? 'transparent' : f === 'paper' || !f ? 'var(--bg-surface)' : `var(--label-${f}-bg)`);
  const shape = (x, y, w, h, kind, html, o = {}) => svgBox(x, y, w, h,
    `<g style="fill:${fillOf(o.fill)};${lineStyle(o)}">${OUT[kind](w, h)}</g>${html ? fo(kind === 'diamond' || kind === 'decision' ? w * 0.18 : 10, 0, kind === 'diamond' || kind === 'decision' ? w * 0.64 : w - 20, h, `<div style="display:flex;align-items:center;justify-content:center;block-size:100%;text-align:center">${html}</div>`, `font-size:${FS[o.size || 'M']}`) : ''}`, o);
  const outlineIcon = (kind, w = 28, h = 20) => `<svg width="${w + 2}" height="${h + 2}" viewBox="-1 -1 ${w + 2} ${h + 2}" style="overflow:visible"><g style="fill:none;stroke:currentColor;stroke-width:1.5;stroke-linejoin:round">${OUT[kind](w, h)}</g></svg>`;
  const text = (x, y, w, html, o = {}) => svgBox(x, y, w, o.h || 40, fo(0, 0, w, o.h || 40, html, `font-size:${FS[o.size || 'M']};font-weight:${o.bold ? 'var(--fw-semibold)' : 'inherit'};text-align:${o.align || 'start'};${o.display ? 'font-family:var(--font-display);line-height:var(--lh-tight)' : ''}`), o);
  const frame = (x, y, w, h, name, o = {}) => `${svgBox(x, y, w, h, `<rect x="0.75" y="0.75" width="${w - 1.5}" height="${h - 1.5}" rx="8" style="fill:${o.c ? 'color-mix(in srgb, var(--tb) 38%, var(--bg-canvas))' : 'color-mix(in srgb, var(--bg-surface) 60%, transparent)'};stroke:${o.c ? 'var(--tf)' : 'var(--border-strong)'};stroke-width:1.5"/>`, o)}
    <div class="flabel ${o.grab ? 'grab' : ''}" style="left:${x}px;top:${y - 22}px">${o.icon !== false ? ic('frame', 'xs') : ''}${name}</div>`;
  const card = (x, y, w, h, html, o = {}) => svgBox(x, y, w, h, fo(0, 0, w, h, `<div class="cardo" ${o.c ? `data-p="${o.c}"` : ''}>${html}</div>`), o);
  const entryCard = (x, y, w, k, t, s, tone, a, o = {}) => card(x, y, w, o.h || 134, `<div class="row" style="justify-content:space-between">${key('work', k)}${av(a, 's')}</div><span class="ttl">${t}</span><div class="row" style="margin-block-start:auto"><span class="check"></span>${loz(s, tone)}</div>`, o);
  // what a card shows is what references:resolve answers (specification-client.md §8.7): a page its
  // icon and title; a board its glyph, its title and how many objects it holds — no picture, no frame
  const pageCard = (x, y, w, t, o = {}) => card(x, y, w, o.h || 52, `<div class="row">${tile('pages')}<span class="semi grow ell">${t}</span>${ic('open', 's')}</div>`, { ...o, c: 'teal' });
  const boardCard = (x, y, w, t, count, o = {}) => card(x, y, w, o.h || 76, `<div class="row">${tile('whiteboards')}<span class="semi grow ell">${t}</span>${ic('open', 's')}</div><span class="cap sub">${count} Objekte</span>`, { ...o, c: 'amber' });
  // a picture: a drawn photograph in label colours, always in its own proportions
  const PICS = {
    workshop: (w, h) => `<rect width="${w}" height="${h}" style="fill:var(--label-slate-bg)"/><rect x="${w * 0.08}" y="${h * 0.12}" width="${w * 0.84}" height="${h * 0.6}" rx="3" style="fill:var(--bg-surface)"/>${[[0.12, 0.18, 'amber'], [0.3, 0.2, 'green'], [0.48, 0.17, 'blue'], [0.66, 0.21, 'red'], [0.14, 0.42, 'violet'], [0.33, 0.44, 'amber'], [0.52, 0.41, 'teal'], [0.7, 0.45, 'orange']].map(([a, b, c]) => `<rect x="${w * a}" y="${h * b}" width="${w * 0.14}" height="${h * 0.17}" style="fill:var(--label-${c}-bg);stroke:var(--label-${c}-fg);stroke-width:.5"/>`).join('')}<path d="M0 ${h} V${h * 0.8} Q${w * 0.2} ${h * 0.7} ${w * 0.32} ${h * 0.86} Q${w * 0.4} ${h * 0.7} ${w * 0.55} ${h * 0.84} Q${w * 0.7} ${h * 0.68} ${w * 0.85} ${h * 0.84} Q${w * 0.95} ${h * 0.76} ${w} ${h * 0.82} V${h}Z" style="fill:var(--label-slate-fg);opacity:.55"/>`,
    landscape: (w, h) => `<rect width="${w}" height="${h}" style="fill:var(--label-blue-bg)"/><circle cx="${w * 0.75}" cy="${h * 0.28}" r="${h * 0.12}" style="fill:var(--label-amber-bg);stroke:var(--label-amber-fg)"/><path d="M0 ${h * 0.75} L${w * 0.3} ${h * 0.38} L${w * 0.52} ${h * 0.66} L${w * 0.68} ${h * 0.5} L${w} ${h * 0.8} V${h} H0Z" style="fill:var(--label-green-fg);opacity:.7"/><path d="M0 ${h * 0.88} Q${w * 0.5} ${h * 0.74} ${w} ${h * 0.9} V${h} H0Z" style="fill:var(--label-lime-bg)"/>`,
    screen: (w, h) => `<rect width="${w}" height="${h}" style="fill:var(--bg-surface-sunken)"/><rect x="${w * 0.3}" y="${h * 0.06}" width="${w * 0.4}" height="${h * 0.88}" rx="${w * 0.04}" style="fill:var(--bg-surface);stroke:var(--border-strong)"/><rect x="${w * 0.35}" y="${h * 0.2}" width="${w * 0.3}" height="${h * 0.05}" rx="2" style="fill:var(--accent-primary)"/><rect x="${w * 0.35}" y="${h * 0.32}" width="${w * 0.3}" height="${h * 0.08}" rx="2" style="fill:var(--bg-surface-sunken)"/><rect x="${w * 0.35}" y="${h * 0.45}" width="${w * 0.3}" height="${h * 0.08}" rx="2" style="fill:var(--bg-surface-sunken)"/><circle cx="${w * 0.5}" cy="${h * 0.72}" r="${h * 0.07}" style="fill:var(--label-violet-bg);stroke:var(--label-violet-fg)"/>`,
    page: (w, h) => `<rect width="${w}" height="${h}" style="fill:var(--bg-surface)"/><rect x="${w * 0.1}" y="${h * 0.08}" width="${w * 0.6}" height="${h * 0.06}" rx="1" style="fill:var(--text-primary);opacity:.8"/>${[0.22, 0.28, 0.34, 0.4, 0.5, 0.56, 0.62, 0.72, 0.78, 0.84].map((t, k) => `<rect x="${w * 0.1}" y="${h * t}" width="${w * (k % 3 === 2 ? 0.5 : 0.8)}" height="${h * 0.025}" rx="1" style="fill:var(--text-subtle);opacity:.6"/>`).join('')}`
  };
  const pic = (x, y, w, h, kind, o = {}) => `${svgBox(x, y, w, h, `<clipPath id="cp${x}${y}"><rect width="${w}" height="${h}" rx="4"/></clipPath><g clip-path="url(#cp${x}${y})">${PICS[kind](w, h)}</g>`, o, 'note-o')}${o.caption ? `<div class="flabel" style="left:${x}px;top:${y + h + 6}px;font-weight:var(--fw-regular)">${o.caption}</div>` : ''}`;
  const tableObj = (x, y, cols, rows, o = {}) => {
    const rh = o.rh || 34; const w = cols.reduce((a, b) => a + b, 0); const h = rh * rows.length;
    let cells = ''; let cy = 0;
    rows.forEach((r, ri) => { let cx = 0; r.forEach((t, ci) => { const head = ri === 0 && o.head !== false; const ed = o.edit && o.edit[0] === ri && o.edit[1] === ci;
      cells += `${head ? `<rect x="${cx}" y="${cy}" width="${cols[ci]}" height="${rh}" style="fill:var(--bg-surface-sunken)"/>` : ''}${ed ? `<rect x="${cx + 1}" y="${cy + 1}" width="${cols[ci] - 2}" height="${rh - 2}" style="fill:var(--bg-surface);stroke:var(--accent-primary);stroke-width:2"/>` : ''}${fo(cx, cy, cols[ci], rh, t, '', `cell ${head ? 'head' : ''}`)}`; cx += cols[ci]; }); cy += rh; });
    let lines = ''; let cx = 0; cols.slice(0, -1).forEach((c, k) => { cx += c; lines += `<path d="M${cx} 0 V${h}" style="stroke:${o.drag === k ? 'var(--accent-primary)' : 'var(--border-default)'};stroke-width:${o.drag === k ? 2 : 1}"/>`; });
    for (let k = 1; k < rows.length; k++) lines += `<path d="M0 ${k * rh} H${w}" style="stroke:var(--border-default)"/>`;
    return svgBox(x, y, w, h, `<rect width="${w}" height="${h}" rx="6" style="fill:var(--bg-surface)"/>${cells}${lines}<rect x=".5" y=".5" width="${w - 1}" height="${h - 1}" rx="6" style="fill:none;stroke:var(--border-strong)"/>`, o);
  };
  // pen strokes, connectors and lines live in one SVG over the world
  const HEAD = {
    none: () => '', arrow: (c) => `<path d="M-11 -6 L0 0 L-11 6" style="fill:none;stroke:${c};stroke-width:1.75;stroke-linecap:round;stroke-linejoin:round"/>`,
    triangle: (c) => `<path d="M0 0 L-12 -6 L-12 6Z" style="fill:${c}"/>`, circle: (c) => `<circle cx="-5" r="5" style="fill:${c}"/>`,
    diamond: (c) => `<path d="M0 0 L-7 -5.5 L-14 0 L-7 5.5Z" style="fill:${c}"/>`, bar: (c) => `<path d="M-1 -7 V7" style="stroke:${c};stroke-width:2.5"/>`
  };
  const head = (t, x, y, a, c) => `<g transform="translate(${x} ${y}) rotate(${a})">${HEAD[t](c)}</g>`;
  const ang = (a, b) => (Math.atan2(b[1] - a[1], b[0] - a[0]) * 180) / Math.PI;
  // conn({pts:[[x,y],…], curve, start, end, label:[text,x,y], dash, dot, colour, w, sel})
  const conn = (c) => {
    const col = c.colour ? `var(--label-${c.colour}-fg)` : c.sel ? 'var(--accent-primary)' : 'var(--text-secondary)';
    const p = c.pts; const d = c.curve ? `M${p[0]} C${p[1]} ${p[2]} ${p[3]}` : `M${p.map((q) => q.join(' ')).join(' L')}`;
    const n = p.length; const end = c.end || 'arrow'; const start = c.start || 'none';
    return `<path d="${d}" style="fill:none;stroke:${col};stroke-width:${c.w || 1.75};${c.dash ? 'stroke-dasharray:7 5;' : ''}${c.dot ? 'stroke-dasharray:1.5 5;stroke-linecap:round;' : ''}stroke-linejoin:round"/>
      ${head(end, p[n - 1][0], p[n - 1][1], ang(p[n - 2], p[n - 1]), col)}${head(start, p[0][0], p[0][1], ang(p[1], p[0]), col)}
      ${c.sel ? p.filter((q, k) => !c.curve || k === 0 || k === 3).map((q) => `<circle cx="${q[0]}" cy="${q[1]}" r="5" style="fill:var(--bg-surface);stroke:var(--accent-primary);stroke-width:2"/>`).join('') : ''}`;
  };
  const clabel = (t, x, y, o = {}) => `<div class="clabel" style="position:absolute;left:${x}px;top:${y}px;transform:translate(-50%,-50%);${o.edit ? 'outline:var(--bw-ring) solid var(--accent-primary);background:var(--bg-surface);' : ''}">${t}${o.edit ? '<span style="display:inline-block;inline-size:var(--bw-ring);block-size:1em;background:var(--text-primary);vertical-align:text-bottom"></span>' : ''}</div>`;
  const layer = (inner, w = 2400, h = 1600) => `<svg class="ob" width="${w}" height="${h}" style="left:0;top:0;pointer-events:none">${inner}</svg>`;
  const strokeP = (d, o = {}) => `<path d="${d}" style="fill:none;stroke:${o.c ? `var(--label-${o.c}-fg)` : 'var(--text-primary)'};stroke-width:${o.w || 3};stroke-linecap:round;stroke-linejoin:round;${o.marker ? 'opacity:.45;' : ''}"/>`;
  const cursor = (x, y, i) => `<div class="lcur" data-p="${PEOPLE[i]}" style="left:${x}px;top:${y}px"><svg viewBox="0 0 16 16"><path d="M1 1l5 14 2-6 6-2z"/></svg><b>${NAMES[i]}</b></div>`;
  const cpin = (x, y, n, o = {}) => `<div class="cpin ${o.on ? 'on' : ''}" style="left:${x}px;top:${y}px">${o.av ? av(o.av, 's') : n}</div>`;
  const lockmark = (x, y) => `<span class="lockmark" style="left:${x}px;top:${y}px">${ic('lock')}</span>`;
  // the selection: one box, eight handles, the rotate handle; side handles to put a connected copy
  const selBox = (x, y, w, h, o = {}) => {
    const hs = o.lock || o.bare ? '' : [[0, 0], [w / 2, 0], [w, 0], [w, h / 2], [w, h], [w / 2, h], [0, h], [0, h / 2]].filter((q, k) => !(o.noSideHandles && k % 2)).map(([a, b]) => `<rect x="${x + a - 5}" y="${y + b - 5}" width="10" height="10" rx="2" style="fill:var(--bg-surface);stroke:var(--accent-primary);stroke-width:2"/>`).join('');
    const rotH = o.lock || o.noRot ? '' : `<path d="M${x + w / 2} ${y - 5} V${y - 22}" style="stroke:var(--accent-primary);stroke-width:1.5"/><circle cx="${x + w / 2}" cy="${y - 30}" r="8" style="fill:var(--bg-surface);stroke:var(--accent-primary);stroke-width:2"/><path d="M${x + w / 2 - 3.5} ${y - 31} a3.6 3.6 0 1 1 1.2 3.4" style="fill:none;stroke:var(--accent-primary);stroke-width:1.5;stroke-linecap:round"/>`;
    const sides = o.sides ? [[w / 2, -1], [w + 1, h / 2], [w / 2, h + 1], [-1, h / 2]].map(([a, b], k) => { const dx = [0, 1, 0, -1][k] * 26; const dy = [-1, 0, 1, 0][k] * 26; if (k === 0 && !o.noRot) return ''; return `<g transform="translate(${x + a + dx} ${y + b + dy})"><circle r="12" style="fill:${o.sideOn === k ? 'var(--accent-primary)' : 'var(--accent-primary-subtle)'};stroke:var(--accent-primary);stroke-width:1"/><path d="M-5 0 H5 M0 -5 V5" style="stroke:${o.sideOn === k ? 'var(--text-inverse)' : 'var(--text-brand)'};stroke-width:2;stroke-linecap:round"/></g>`; }).join('') : '';
    return `<rect x="${x - 2}" y="${y - 2}" width="${w + 4}" height="${h + 4}" rx="3" style="fill:none;stroke:var(--accent-primary);stroke-width:${o.lock ? 1.5 : 2};${o.lock ? 'stroke-dasharray:5 4;' : ''}"/>${hs}${rotH}${sides}`;
  };
  const marqueeBox = (x, y, w, h) => `<rect x="${x}" y="${y}" width="${w}" height="${h}" style="fill:color-mix(in srgb, var(--accent-primary) 8%, transparent);stroke:var(--accent-primary);stroke-width:1;stroke-dasharray:4 3"/>`;

  // ---------- the board's chrome (FloatingBar islands, dock, bars), screen pixels ----------
  const seam = '<i class="seam"></i>';
  const STATE = {
    ok: ['saved', 'Gespeichert', 'ok'], saving: ['saving', 'Wird gespeichert …', ''], offline: ['offline', '3 Änderungen noch nicht gesendet', 'warn'],
    failed: ['erroric', 'Nicht gespeichert', 'bad'], read: ['eye', 'Nur lesen', ''], old: ['history', 'Stand vom 21. Nov.', '']
  };
  const islTitle = (o = {}) => { const s = STATE[o.state || 'ok']; return `<div class="fb tl" style="${o.style || ''}">${ib('chevl')}${tile('whiteboards')}<span class="ttl">${o.title || 'Retro Sprint 24'}</span>${ib('star', { cls: o.star ? 'brand' : '' })}<span class="state ${s[2]}">${ic(s[0])}${o.compact ? '' : s[1]}</span>${seam}${ib('more', { hov: o.menuOpen, on: o.menuOpen })}</div>`; };
  // o.reader: a reader of the hub has no Moderieren (specification-client.md §11.6)
  const islRight = (o = {}) => `<div class="fb tr" style="${o.style || ''}">${avs(o.people || ['AH', 'MY', 'SR', 'LB'], '', o.more || 0)}${seam}${o.compact ? `${ib('present')}${o.reader ? '' : ib('timer', { on: o.on === 'session' })}` : `<span class="btn sub" ${o.on === 'present' ? 'aria-pressed="true"' : ''}>${ic('present')}Präsentieren</span>${o.reader ? '' : `<span class="btn sub" ${o.on === 'session' ? 'aria-pressed="true"' : ''}>${ic('timer')}Moderieren</span>`}`}${seam}${ib('comment', { count: o.comments || 3, on: o.on === 'comments' })}${ib('history', { on: o.on === 'history' })}</div>`;
  const TOOLS = [['move', [['pointer', 'V', 'Auswählen'], ['hand', 'H', 'Hand']]], ['create', [['note', 'N', 'Notiz'], ['shape', 'R', 'Form'], ['text', 'T', 'Text'], ['conn', 'L', 'Verbinder'], ['frame', 'F', 'Rahmen']]], ['draw', [['pen', 'P', 'Stift'], ['marker', 'M', 'Marker'], ['eraser', 'E', 'Radierer']]], ['talk', [['comment', 'C', 'Kommentar']]]];
  const tool = (i, k, o = {}) => `<span class="tool ${o.hov ? 'hov' : ''} ${o.fr ? 'fr' : ''} ${o.touch ? 'touch' : ''}" ${o.on ? 'aria-pressed="true"' : ''}>${ic(i)}${o.touch ? '' : `<kbd>${k}</kbd>`}${o.held ? '<i class="held"></i>' : ''}${(i === 'shape' || (i === 'pen' && o.fan)) && !o.touch ? '<i class="fan"></i>' : ''}${o.tip || ''}</span>`;
  const dock = (o = {}) => {
    if (o.phone) return `<div class="fb dock" style="${o.style || ''}">${['pointer', 'note', 'text', 'comment'].map((i) => tool(i, '', { touch: 1, on: (o.on || 'pointer') === i })).join('')}${seam}<span class="ib touch">${ic('plus')}</span></div>`;
    // a reader keeps select and hand only; adding a comment needs WRITE_ITEMS (specification-client.md §11.6)
    const groups = o.reader ? [['move', [['pointer', 'V'], ['hand', 'H']]]] : o.tablet ? TOOLS.map(([g, ts]) => [g, g === 'draw' ? [ts[0]] : ts]) : TOOLS;
    return `<div class="fb dock" style="${o.style || ''}">${groups.map(([, ts]) => ts.map(([i, k]) => tool(i, k, { on: (o.on || 'pointer') === i, hov: o.hov === i, fr: o.fr === i, held: o.held === i, fan: o.tablet, tip: o.tip && o.tip[0] === i ? tipIn(...o.tip.slice(1)) : '' })).join('')).join(seam)}${o.reader ? '' : `${seam}<span class="btn ${o.ins ? '' : 'sub'} ins" ${o.ins ? 'aria-pressed="true"' : ''}>${ic('plus')}${o.tablet ? '' : 'Einfügen'}</span>`}</div>`;
  };
  const islUndo = (o = {}) => `<div class="fb bl" style="${o.style || ''}">${ib('undo')}${ib('redo', { dis: o.noRedo !== false })}</div>`;
  const islZoom = (o = {}) => `<div class="fb br" style="${o.style || ''}">${ib('search', { on: o.on === 'find' })}${ib('frame', { on: o.on === 'frames' })}${seam}${o.tablet ? '' : `<span class="btn sub ${o.zoomOpen ? '' : ''}" ${o.zoomOpen ? 'aria-pressed="true"' : ''} style="font-family:var(--font-mono);font-size:var(--fs-075);gap:var(--sp-050)">${o.zoom || '100 %'}${ic('chevu', 'xs')}</span>`}${ib('fit')}${o.tablet ? '' : `${seam}${ib('map', { on: o.map })}${ib('help')}`}</div>`;
  const chrome = (o = {}) => `${o.noTitle ? '' : islTitle(o.title || {})}${o.noRight ? '' : islRight(o.right || {})}${o.noDock ? '' : dock(o.dock || {})}${o.noUndo ? '' : islUndo(o.undo || {})}${o.noZoom ? '' : islZoom(o.zoom || {})}`;
  // selection bar: items are 'sep', or {i, t, on, hov, fr, sw, ttl, k, caret, cls}
  const barItem = (x) => { if (x === 'sep') return seam; if (x.sw) return `<span class="swb ${x.fr ? 'fr' : ''} ${x.sq ? 'sq' : ''}" data-p="${x.sw}" style="position:relative;${x.on ? 'background:var(--bg-surface-hover)' : ''}"><i ${x.sw === 'ink' ? 'class="dot-ink"' : ''}></i>${x.tip || ''}</span>`;
    if (x.t !== undefined) return `<span class="btn ${x.cls || 'sub'} ${x.fr ? 'fr' : ''}" style="position:relative;${x.t === '' ? 'padding-inline:var(--sp-100);gap:var(--sp-025)' : ''}" ${x.on ? 'aria-pressed="true"' : ''}>${x.i ? ic(x.i) : ''}${x.t}${x.caret ? ic('chevd', 'xs') : ''}${x.tip || ''}</span>`;
    return ib(x.i, { on: x.on, hov: x.hov, fr: x.fr, dis: x.dis, tip: x.tip }); };
  const bar = (x, y, items, o = {}) => `<div class="fb" style="left:${x}px;top:${y}px;${o.style || ''}">${items.map(barItem).join('')}</div>`;
  const tip = (x, y, name, desc, k, dir = 'up') => `<div class="tt ${dir}" style="left:${x}px;top:${y}px;transform:translateX(-50%)"><span class="l1">${name}${k ? (Array.isArray(k) ? `<span class="keys" style="margin-inline-start:auto">${k.map((q) => kbd(q)).join('')}</span>` : kbd(k)) : ''}</span>${desc ? `<span class="l2">${desc}</span>` : ''}</div>`;
  const tipIn = (name, desc, k, dir = 'up') => `<span class="tt ${dir} in"><span class="l1">${name}${k ? (Array.isArray(k) ? `<span class="keys" style="margin-inline-start:auto">${k.map((q) => kbd(q)).join('')}</span>` : kbd(k)) : ''}</span>${desc ? `<span class="l2">${desc}</span>` : ''}</span>`;
  const mi = (m) => { if (m === 'sep') return '<div class="msep"></div>'; if (m.h) return `<div class="mh">${m.h}</div>`;
    return `<div class="mi ${m.dan ? 'dan' : ''} ${m.on ? 'on' : ''} ${m.hov ? 'hov' : ''} ${m.fr ? 'fr' : ''}" ${m.dis ? 'aria-disabled="true"' : ''}>${m.i ? ic(m.i) : m.raw || '<span></span>'}<span>${m.t}${m.s ? `<small>${m.s}</small>` : ''}</span>${m.k ? (Array.isArray(m.k) ? `<span class="keys">${m.k.map((q) => kbd(q)).join('')}</span>` : kbd(m.k)) : m.end || ''}</div>`; };
  const menu = (x, y, items, o = {}) => `<div class="mn" style="left:${x}px;${y === null ? '' : `top:${y}px;`}${o.w ? `inline-size:${o.w}px;` : ''}${o.style || ''}">${items.map(mi).join('')}</div>`;
  const pop = (x, y, html, o = {}) => `<div class="pv" style="left:${x}px;${y === null ? '' : `top:${y}px;`}${o.w ? `inline-size:${o.w}px;` : ''}${o.style || ''}">${html}</div>`;
  const swatches = (on = 'amber', o = {}) => `<div class="swg">${(o.list || COLORS).map((c) => `<span class="sw24 ${c === on ? 'on' : ''}" data-p="${c}"><span ${c === o.fr ? 'class="fr"' : ''}><i ${c === 'ink' ? 'style="background:var(--text-primary)"' : c === 'none' ? 'style="background:var(--bg-surface)"' : ''}>${c === on ? ic('check', 'xs') : c === 'none' ? ic('x', 'xs') : ''}</i></span>${CNAME[c]}</span>`).join('')}</div>`;
  const pane = (title, body, o = {}) => `<aside class="pn" style="${o.style || ''}"><div class="pnh">${o.icon ? ic(o.icon) : ''}<h2>${title}</h2>${o.head || ''}${ib('x', { fr: o.frClose })}</div><div class="pnb">${body}${o.shade ? '<span class="shade"></span>' : ''}</div>${o.foot ? `<div class="pnf">${o.foot}</div>` : ''}</aside>`;
  const sheet = (title, body, o = {}) => `${o.scrim ? '<div class="scrim"></div>' : ''}<section class="sh" style="${o.style || ''}"><span class="grip"></span><div class="shh"><h2>${title}</h2>${o.head || ''}<span class="ib touch">${ic('x')}</span></div><div class="shb">${body}</div></section>`;
  const toast = (x, y, t, o = {}) => `<div class="toast t-${o.tone || 'neu'}" style="position:absolute;z-index:35;left:${x}px;top:${y}px;${o.center ? 'transform:translateX(-50%);' : ''}">${o.icon ? ic(o.icon) : ''}<span>${t}</span>${o.act ? `<span class="btn sub" style="color:var(--text-brand)">${o.act}</span>` : ''}${ib('x')}</div>`;
  const dialog = (x, y, w, title, sub, body, acts) => `<div class="scrim"></div><div class="dlg" style="left:${x}px;top:${y}px;inline-size:${w}px"><div class="dh"><h2>${title}</h2>${sub ? `<span class="sub small">${sub}</span>` : ''}</div><div class="db">${body}</div><div class="da">${acts}</div></div>`;

  // thumbnails drawn from a board's objects (W-7); [x,y,w,h,colour] in a 240×150 box, 'f' frame, 's' shape
  const THUMBS = {
    retro: [['f', 8, 10, 72, 130], ['f', 84, 10, 72, 130], ['f', 160, 10, 72, 130], [16, 22, 26, 22, 'green'], [46, 22, 26, 22, 'green'], [16, 50, 26, 22, 'green'], [92, 22, 26, 22, 'orange'], [122, 22, 26, 22, 'orange'], [92, 50, 26, 22, 'red'], [168, 22, 26, 22, 'blue'], [168, 50, 26, 22, 'blue']],
    flow: [[14, 64, 36, 18, 's'], [66, 64, 36, 18, 's'], [118, 40, 36, 18, 's'], [118, 92, 36, 18, 's'], [176, 64, 36, 18, 's']],
    brain: [[100, 62, 40, 26, 'amber'], [40, 22, 34, 22, 'amber'], [166, 22, 34, 22, 'amber'], [40, 108, 34, 22, 'amber'], [166, 108, 34, 22, 'amber'], [103, 14, 34, 22, 'amber']],
    four: [['f', 8, 8, 110, 64], ['f', 122, 8, 110, 64], ['f', 8, 78, 110, 64], ['f', 122, 78, 110, 64], [16, 18, 26, 20, 'green'], [46, 18, 26, 20, 'green'], [130, 18, 26, 20, 'blue'], [16, 88, 26, 20, 'amber'], [130, 88, 26, 20, 'violet']],
    mad: [['f', 8, 10, 72, 130], ['f', 84, 10, 72, 130], ['f', 160, 10, 72, 130], [16, 22, 26, 22, 'red'], [46, 22, 26, 22, 'red'], [92, 22, 26, 22, 'blue'], [168, 22, 26, 22, 'green'], [168, 50, 26, 22, 'green']],
    kanban: [['f', 8, 10, 72, 130], ['f', 84, 10, 72, 130], ['f', 160, 10, 72, 130], [16, 22, 56, 16, 's'], [16, 42, 56, 16, 's'], [16, 62, 56, 16, 's'], [92, 22, 56, 16, 's'], [168, 22, 56, 16, 's']],
    map: [[8, 10, 34, 18, 'blue'], [48, 10, 34, 18, 'blue'], [88, 10, 34, 18, 'blue'], [128, 10, 34, 18, 'blue'], ['f', 8, 40, 224, 46], ['f', 8, 92, 224, 46], [14, 50, 30, 18, 'amber'], [54, 50, 30, 18, 'amber'], [94, 50, 30, 18, 'amber'], [14, 102, 30, 18, 'amber']],
    mind: [[96, 62, 48, 26, 'violet'], [30, 20, 40, 18, 's'], [170, 20, 40, 18, 's'], [24, 112, 40, 18, 's'], [176, 112, 40, 18, 's'], [30, 66, 40, 18, 's']],
    swot: [['f', 8, 8, 110, 64, 'green'], ['f', 122, 8, 110, 64, 'red'], ['f', 8, 78, 110, 64, 'blue'], ['f', 122, 78, 110, 64, 'amber'], [16, 20, 24, 18, 'green'], [130, 20, 24, 18, 'red'], [16, 90, 24, 18, 'blue'], [130, 90, 24, 18, 'amber']],
    lean: [['f', 6, 8, 44, 100], ['f', 52, 8, 44, 48], ['f', 52, 60, 44, 48], ['f', 98, 8, 44, 100], ['f', 144, 8, 44, 48], ['f', 144, 60, 44, 48], ['f', 190, 8, 44, 100], ['f', 6, 112, 112, 30], ['f', 122, 112, 112, 30], [12, 18, 30, 16, 'amber'], [104, 18, 30, 16, 'violet'], [196, 18, 30, 16, 'blue']],
    impact: [['f', 8, 8, 224, 134], [120, 12, 2, 126, 's'], [12, 74, 216, 2, 's'], [30, 24, 26, 20, 'green'], [150, 30, 26, 20, 'amber'], [40, 96, 26, 20, 'blue'], [170, 100, 26, 20, 'red']],
    journey: [[8, 12, 40, 16, 'violet'], [54, 12, 40, 16, 'violet'], [100, 12, 40, 16, 'violet'], [146, 12, 40, 16, 'violet'], [192, 12, 40, 16, 'violet'], ['f', 8, 36, 224, 40], ['f', 8, 82, 224, 60], [14, 46, 28, 18, 'teal'], [60, 46, 28, 18, 'teal'], [106, 92, 28, 18, 'red']],
    week: [['f', 8, 10, 42, 130], ['f', 53, 10, 42, 130], ['f', 98, 10, 42, 130], ['f', 143, 10, 42, 130], ['f', 188, 10, 42, 130], [12, 22, 34, 18, 'blue'], [57, 22, 34, 18, 'green'], [102, 22, 34, 18, 'blue'], [147, 44, 34, 18, 'amber'], [192, 22, 34, 18, 'blue']],
    agree: [[60, 10, 120, 14, 's'], [20, 36, 60, 44, 'green'], [90, 36, 60, 44, 'green'], [160, 36, 60, 44, 'green'], [20, 90, 60, 44, 'teal'], [90, 90, 60, 44, 'teal']],
    ice: [[96, 58, 48, 34, 'magenta'], [30, 20, 34, 26, 'amber'], [176, 20, 34, 26, 'blue'], [30, 104, 34, 26, 'green'], [176, 104, 34, 26, 'violet']],
    plan: [['f', 8, 10, 110, 130, 'blue'], ['f', 122, 10, 110, 130], [16, 24, 40, 24, 'blue'], [62, 24, 40, 24, 'blue'], [16, 56, 40, 24, 'blue'], [130, 24, 60, 30, 's'], [130, 64, 60, 30, 's']],
    onboard: [[10, 14, 220, 12, 's'], ['f', 8, 36, 72, 106, 'teal'], ['f', 84, 36, 72, 106, 'teal'], ['f', 160, 36, 72, 106, 'teal'], [16, 48, 26, 20, 'teal'], [92, 48, 26, 20, 'amber'], [168, 48, 26, 20, 'green']],
    empty: []
  };
  const thumb = (kind, h = 120, o = {}) => `<div class="thumb" style="block-size:${h}px;${o.style || ''}">${(THUMBS[kind] || []).map((q) => (q[0] === 'f' ? `<s class="${q[5] ? 'tint' : ''}" ${q[5] ? `data-p="${q[5]}"` : ''} style="left:${q[1] / 2.4}%;top:${q[2] / 1.5}%;inline-size:${q[3] / 2.4}%;block-size:${q[4] / 1.5}%"></s>` : `<i class="${q[4] === 's' ? 'sh' : ''}" ${q[4] && q[4] !== 's' ? `data-p="${q[4]}"` : ''} style="left:${q[0] / 2.4}%;top:${q[1] / 1.5}%;inline-size:${q[2] / 2.4}%;block-size:${q[3] / 1.5}%"></i>`)).join('')}</div>`;

  // spec sheets: numbered panels of canvas crops, captions in English (they annotate, they are not product text)
  const P = (n, t, h, inner, extra = '', o = {}) => `<div class="panel" style="${o.span ? `grid-column:span ${o.span};` : ''}"><div class="pcap">${n ? `<span class="pin">${n}</span>` : ''}<b>${t}</b>${extra ? `<span>${extra}</span>` : ''}</div><div class="box">${o.raw ? inner : `<div class="cv ${o.cls || ''}" style="block-size:${h}px">${inner}</div>`}</div></div>`;
  const spec = (cols, panels, o = {}) => `<div class="spec" style="grid-template-columns:repeat(${cols},minmax(0,1fr));${o.style || ''}">${panels.join('')}</div>`;
  // a note's words covered: each character a block, read from the words as text so no markup is left
  const covered = (html) => {
    const t = document.createElement('template');
    t.innerHTML = html;
    return `<span class="covered">${t.content.textContent.replace(/\S/g, '█')}</span>`;
  };
  const caret = '<span style="display:inline-block;inline-size:var(--bw-ring);block-size:1.1em;background:var(--text-primary);vertical-align:text-bottom;margin-inline:1px"></span>';
  window.WB = { P, spec, caret, covered, S: {}, E: [], I, ic, tile, htile, key, loz, av, avs, chip, kbd, keys, btn, ib, pin, COLORS, CNAME, NAMES, PEOPLE, nr, sideHub, appbar, desk, tab, ptop, phone, phoneNav,
    canvas, FS, svgBox, fo, note, shape, OUT, OUTLINES, outlineIcon, text, frame, card, entryCard, pageCard, boardCard, pic, tableObj, conn, clabel, layer, strokeP, cursor, cpin, lockmark, selBox, marqueeBox, head,
    seam, islTitle, islRight, tool, dock, islUndo, islZoom, chrome, bar, tip, tipIn, menu, mi, pop, swatches, pane, sheet, toast, dialog, thumb, THUMBS };
})();
