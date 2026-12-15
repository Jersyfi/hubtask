// SPDX-License-Identifier: Apache-2.0
// The presentation around the drawn screens: rules, the scene list with its notes, the width and theme
// switches, and the solo mode the screenshot script uses (?scene=<id>&w=d|t|m&theme=light|dark).
(function () {
  'use strict';
  const { S, E } = window.WB;
  const W = { d: 1440, t: 820, m: 390 };
  const DEV = { d: 'Desktop 1440', t: 'Tablet 820', m: 'Phone 390' };
  const RULES = [
    ['W-8', 'Nothing is cut, shrunk or dropped without a word', 'A text that grows makes its object grow. An export, an import and a paste say what they could not carry.'],
    ['W-9', 'A person sets a size; the board keeps it', 'Text has a size of its own. Dragging a corner scales an object with its text; dragging a side changes its width.'],
    ['W-10', 'Locked means locked', 'A locked object is not moved, changed, cut or deleted, and it shows its lock.'],
    ['W-11', 'One way to choose', 'Dragging on the empty board draws a selection box. The board moves with the wheel, two fingers, the held space bar, the middle button or the hand.'],
    ['W-12', 'Every act has a key or a menu entry', 'What a drag does, a menu does too. The keys are listed in Hilfe und Tastenkürzel and shown in every tooltip.'],
    ['W-13', 'What comes in is told', 'An import shows what it will make before it makes it, and ends with a report.'],
    ['W-14', 'The board says how full it is', 'From four fifths of a limit the board says so, in words, before the limit refuses.'],
    ['W-15', 'The board\'s chrome is the design system\'s', 'Dock, islands, bars, panes, menus and tooltips are components of packages/design-system; the board styles only what is drawn on it.']
  ];
  const params = new URLSearchParams(location.search);
  // The address only chooses among known scenes, widths and themes; it never names a property or markup.
  const asked = params.get('theme');
  const theme = () => (asked === 'light' || asked === 'dark' ? asked : document.getElementById('dark').checked ? 'dark' : 'light');
  const scenes = new Map(Object.entries(S));
  const drawings = new Map();
  const draw = (id, d) => {
    if (!scenes.has(id) || !Object.hasOwn(W, d)) return undefined;
    if (!drawings.has(id)) drawings.set(id, scenes.get(id)());
    return drawings.get(id)[d];
  };

  if (params.get('scene')) {
    document.body.classList.add('solo');
    document.documentElement.dataset.theme = theme();
    const id = params.get('scene'); const d = params.get('w') || 'd';
    const stage = document.createElement('div');
    stage.className = 'stage';
    stage.dataset.theme = theme();
    if (Object.hasOwn(W, d)) stage.setAttribute('style', `inline-size:${W[d]}px`);
    const html = draw(id, d);
    if (html) stage.innerHTML = html;
    else { const none = document.createElement('p'); none.textContent = `No ${d} for ${id}`; stage.append(none); }
    document.getElementById('solo').replaceChildren(stage);
    if (params.get('pins') === '0') document.querySelectorAll('#solo .mk').forEach((x) => x.classList.add('nopins'));
    return;
  }

  document.getElementById('rules-w').innerHTML = RULES.map(([n, h, p]) => `<div class="rcard"><h4><b class="id">${n}</b>${h}</h4><p>${p}</p></div>`).join('');
  const dev = {};
  const el = (html) => { const t = document.createElement('template'); t.innerHTML = html.trim(); return t.content.firstElementChild; };
  function fit(scaler) {
    const stage = scaler.firstElementChild; const nat = +scaler.dataset.w; const s = Math.min(1, scaler.clientWidth / nat);
    stage.style.width = nat + 'px'; stage.style.transform = `scale(${s})`; scaler.style.height = Math.ceil(stage.offsetHeight * s) + 'px';
  }
  const ro = new ResizeObserver((es) => es.forEach((e) => fit(e.target)));
  function render(box, id) {
    const devs = Object.keys(W).filter((d) => draw(id, d));
    const d = dev[id] || devs[0];
    box.querySelector('.devs').innerHTML = devs.map((x) => `<button type="button" aria-pressed="${x === d}" data-d="${x}">${DEV[x]}</button>`).join('');
    const pair = box.querySelector('.pair'); pair.innerHTML = '';
    const scaler = el(`<div class="shot scaler" data-w="${W[d]}"><div class="stage" data-theme="${theme()}"></div></div>`);
    scaler.firstElementChild.innerHTML = draw(id, d);
    scaler.style.maxInlineSize = W[d] + 'px'; scaler.style.inlineSize = '100%';
    if (!document.getElementById('pins').checked) scaler.querySelectorAll('.mk').forEach((x) => x.classList.add('nopins'));
    pair.append(scaler); ro.observe(scaler); requestAnimationFrame(() => fit(scaler)); setTimeout(() => fit(scaler), 400);
  }
  E.forEach(({ chap, id, title, where, widths, changes }) => {
    const list = changes.map((c, k) => `<li><b class="n">${k + 1}</b><span>${c}</span></li>`).join('');
    const box = el(`<article class="scene" id="s-${id}"><div class="scene-head"><div><h3>${title}</h3><div class="where">${where}</div><div class="sid">scene ${id}</div><div class="widths">${widths}</div></div><ol class="changes">${list}</ol></div>
      <div class="controls"><div class="seg2 devs" role="group" aria-label="Width"></div></div><div class="pair"></div></article>`);
    box.addEventListener('click', (e) => { const b = e.target.closest('button'); if (!b || !b.dataset.d) return; dev[id] = b.dataset.d; render(box, id); });
    document.getElementById('sc-' + chap).append(box); render(box, id);
  });
  const rerender = () => E.forEach(({ id }) => render(document.getElementById('s-' + id), id));
  document.getElementById('pins').addEventListener('change', rerender);
  document.getElementById('dark').addEventListener('change', rerender);
})();
