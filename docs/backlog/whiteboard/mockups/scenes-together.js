// SPDX-License-Identifier: Apache-2.0
// Scenes of working together: session, present, comments, history, cards (concept §8, §6.7, §6.9, §5.9).
(function () {
  'use strict';
  const WB = window.WB;
  const { S, E, ic, tile, htile, av, avs, kbd, keys, btn, ib, pin, loz, chip, key, desk, tab, phone, canvas, note, shape, text, frame, entryCard, pageCard, boardCard, pic, conn, clabel, layer, cursor, cpin,
    chrome, islTitle, islRight, dock, islUndo, islZoom, bar, menu, pop, pane, sheet, toast, dialog, P, spec, caret, thumb, selBox, RETRO, NAMES } = WB;
  const L = (inner) => layer(inner, 1400, 900);
  const mk = (h) => `<div class="mk">${h}</div>`;
  const votes = (x, y, n, mine) => `<span class="votes ${mine ? 'mine' : ''}" style="left:${x}px;top:${y}px">${mine ? `${ic('check')}${n === 1 ? 'deine' : `${n} deine`}` : n}</span>`;
  // the retro frame alone, for the session panels; cover(k) hides other people's words
  const retroWorld = (o = {}) => frame(40, 60, 470, 290, 'Retro: Was lief gut, was nicht') + RETRO.map(([x, y, c, t, a, r], k) => note(x, y - 110, 140, 118, c, o.cover && o.cover(k) ? `<span class="covered">${t.replace(/<[^>]+>/g, '').replace(/\S/g, '█')}</span>` : t, { by: o.cover && o.cover(k) ? 'Verdeckt' : a, rot: r })).join('');
  const sessBar = (o = {}) => `<div class="fb" style="left:${o.x || '50%'};top:${o.y || 72}px;transform:translateX(-50%);gap:var(--sp-100);padding-inline-start:var(--sp-150)">${ic('timer')}<span class="timer">${o.time || '04:12'}</span>${o.mod ? ib('pause') + btn('1 Min.', 'sub', 'plus') : ''}<i class="seam"></i>${ic('vote')}<span class="col" style="gap:0;line-height:var(--lh-snug)"><span class="semi small">${o.head || 'Abstimmung · Stimmen am Ende'}</span><span class="cap sub">${o.sub || 'Du: noch 1 von 3 Stimmen · 5 von 7 haben abgestimmt'}</span></span>${o.act || (o.mod ? btn('Beenden und zeigen', 'pri') : '')}${o.priv ? `<i class="seam"></i>${ic('eyeoff')}<span class="small">Privat</span>${o.mod ? btn('Aufdecken', '') : ''}` : ''}</div>`;
  const sec = (t, body, o = {}) => `<div class="sec"><div class="row">${o.icon ? ic(o.icon) : ''}<span class="semi grow">${t}</span>${o.end || ''}</div>${body}</div>`;
  const swc = (t, on, sub = '') => `<div class="col" style="gap:var(--sp-025)"><div class="swc ${on ? 'on' : ''}"><span class="track"><span class="knob"></span></span><span class="small">${t}</span></div>${sub ? `<span class="cap sub" style="padding-inline-start:calc(var(--sp-500) + var(--sp-150))">${sub}</span>` : ''}</div>`;

  // ================= session =================
  S.session = () => {
    const sessPane = pane('Moderieren', `
      ${sec('Timer', `<div class="row"><span class="timer">04:12</span><span class="cap sub grow">von 5:00 · läuft</span>${ib('pause')}${btn('1 Min.', 'sub', 'plus')}${ib('stop')}</div>${swc('Ton, wenn die Zeit um ist', true, 'Nur auf deinem Gerät. Jede Person stellt ihn für sich ab.')}`, { icon: 'timer', end: loz('Läuft', 'info') })}
      ${sec('Abstimmung', `<div class="row small"><span class="grow">3 Stimmen pro Person · auf Notizen im Rahmen „Retro“</span></div>${swc('Stimmen erst am Ende zeigen', true, 'Jede Person sieht bis dahin nur die eigenen.')}${swc('Anonym', false)}<div class="row"><span class="bar"><i style="inline-size:71%"></i></span><span class="cap sub">5 von 7 haben abgestimmt</span></div><span class="cap sub">Die Stimmen stehen im Dokument des Boards, das alle hier geöffnet haben.</span>${btn('Beenden und zeigen', 'pri')}`, { icon: 'vote', end: loz('Läuft', 'info') })}
      ${sec('Privat', `${swc('Neue Notizen zeigen ihre Worte nur der Person, die sie schreibt', false)}<span class="cap sub">Die Worte stehen im Dokument des Boards auf dem Gerät jeder Person, die dabei ist, in seiner gespeicherten Fassung und in der Suche. Verdecken ist eine Höflichkeit des Bildschirms, kein Geheimnis.</span>`, { icon: 'eyeoff' })}
      ${sec('Alle zu mir', `<span class="cap sub">Die Boards aller Anwesenden folgen deinem. Wer das eigene bewegt, folgt nicht mehr.</span>${btn('Alle zu mir holen', '', 'bring')}`, { icon: 'bring' })}`, { icon: 'timer', shade: 1 });
    const w = WB.teamBoard({ pins: false }) + votes(176, 182, 1, 1) + votes(480, 314, 1, 1);
    const d = desk(canvas(w, chrome({ right: { on: 'session' } }) + sessPane + sessBar({ x: '400px', mod: 1 }) + pin(1, 790, 120) + pin(2, 790, 300) + pin(3, 790, 540) + pin(4, 790, 720) + pin(5, 12, 80)));
    const top = (o) => `<div class="fb" style="left:50%;top:var(--sp-200);transform:translateX(-50%);gap:var(--sp-100);padding-inline-start:var(--sp-150)">${o}</div>`;
    const part = canvas(retroWorld() + votes(176, 72, 1, 1) + votes(480, 204, 1, 1), sessBar({ y: 12, x: '50%', head: 'Abstimmung · Stimmen am Ende', sub: 'Du: noch 1 von 3 Stimmen · 5 von 7 haben abgestimmt' }), { x: 60, y: 50, style: 'block-size:420px' });
    const res = canvas(retroWorld() + [[176, 72, 2], [328, 72, 1], [480, 70, 0], [176, 204, 3], [328, 204, 6], [480, 204, 4]].filter((q) => q[2]).map(([x, y, n]) => votes(x, y, n)).join('') + L(`<rect x="206" y="210" width="146" height="124" rx="6" style="fill:none;stroke:var(--accent-primary);stroke-width:2"/>`),
      sessBar({ y: 12, x: '50%', time: '00:00', head: 'Abstimmung beendet · 7 haben abgestimmt', sub: 'Meiste Stimmen: „Flaky UI-Tests …“ · 6', act: ' ' }), { x: 60, y: 50, style: 'block-size:420px' });
    const covered = canvas(retroWorld({ cover: (k) => k !== 1 && k !== 4 }) + cursor(470, 200, 'AH'), `<div class="fb" style="left:50%;top:12px;transform:translateX(-50%);gap:var(--sp-100)">${ic('eyeoff')}<span class="small"><b>Privat</b> · Deine neuen Notizen sieht nur du, bis Amelia aufdeckt.</span></div>`, { x: 60, y: 50, style: 'block-size:420px' });
    const revealed = canvas(retroWorld(), `<div class="toast t-ok" style="position:absolute;left:50%;top:12px;transform:translateX(-50%)">${ic('eye')}<span>Amelia hat aufgedeckt. Alle Notizen zeigen ihre Worte.</span></div>`, { x: 60, y: 50, style: 'block-size:420px' });
    const panels = [P(6, 'A participant during the vote: own votes only, how many have voted', 0, part, '', { raw: 1 }), P(7, 'The results, shown at the end', 0, res, '', { raw: 1 }),
      P(8, 'Private mode: others\' notes with their words covered', 0, covered, 'own notes (Mehmet\'s view) stay readable', { raw: 1 }), P(9, 'Revealed', 0, revealed, '', { raw: 1 })];
    const t = tab(canvas(WB.teamBoard({ pins: false, cursors: false }) + votes(176, 182, 1, 1), chrome({ right: { compact: 1, on: 'session' }, dock: { tablet: 1 }, zoom: { tablet: 1 } }) + sessBar({ y: 72, x: '50%' }), { x: 12, y: 90, z: 0.68 }) + pin(1, 200, 64));
    // phone: a tap chooses; the chosen note's bar starts with Vote (+) and Take back (−), at the foot above the dock (§10.2, §11.2)
    const m = phone(WB.phoneTop(), canvas(retroWorld() + votes(176, 72, 1, 1) + L(selBox(56, 80, 140, 118, { noRot: 1, bare: 1 })), `<div class="fb" style="left:var(--sp-100);right:var(--sp-100);top:var(--sp-100);gap:var(--sp-100);padding-inline:var(--sp-150) var(--sp-050)">${ic('timer')}<span class="timer">04:12</span><i class="seam"></i>${ic('vote')}<span class="col grow" style="gap:0;line-height:var(--lh-snug)"><span class="semi cap">Noch 2 von 3 Stimmen</span><span class="cap sub">5 haben abgestimmt</span></span></div>` +
      `<div class="fb" style="left:50%;transform:translateX(-50%);inset-block-end:76px;gap:0">${btn('Stimme', 'sub touch', 'plus')}${btn('Zurücknehmen', 'sub touch', 'minus')}<i class="seam"></i><span class="swb ib touch" data-p="green"><i></i></span>${ib('more', { cls: 'touch' })}</div>` + dock({ phone: 1 }), { x: -26, y: 60, z: 0.8 }) + pin(2, 4, 56));
    return { d: mk(d + spec(2, panels)), t, m };
  };
  E.push({ chap: 'together', id: 'session', title: 'Run a session', where: '"Moderieren" open: a timer and a vote running · a participant · results · private mode',
    widths: 'Drawn at 1440, 820 (the bar under the top islands, the same for all) and 390: the session bar across the top; a tap chooses a note, and its bar at the foot starts with "Stimme" (＋) and "Zurücknehmen" (−); the vote mark shows the person\'s own count. The pane is a sheet.',
    changes: [
      'Timer: the time, pause, one minute more, stop; "Ton, wenn die Zeit um ist" — a short sound each person can mute for themselves (§8.5).',
      'Vote: votes per person and where; "Stimmen erst am Ende zeigen" on by default (§8.2); anonymous, as built; how many have voted; one sentence that the votes are in the live document every participant holds; "Beenden und zeigen".',
      'Private mode, switched by whoever may write the board, with its honest sentence in full: the words are in the board\'s document on every participant\'s device, in its saved copy and in search; covering is a courtesy of the screen, not a secret (§8.3, D-5).',
      '"Alle zu mir holen": everyone\'s board follows the caller until they move their own.',
      'What runs stands in the bar at the top centre, for everyone (W-5): the moderator sees pause, +1 Min. and "Beenden und zeigen". With the pane open, the bar centres in the board\'s visible part.',
      'A participant sees only their own votes ("deine") and "5 von 7 haben abgestimmt"; no counts on other notes.',
      'At the end the counts appear on the notes and the most voted one is ringed; the results list stays as built.',
      'Private mode: other people\'s new notes show their words covered and no author; one\'s own stay readable.',
      'Revealed: all at once, with a toast that says so.'
    ] });

  // ================= present =================
  S.present = () => {
    const world = WB.teamBoard({ pins: false, cursors: false });
    const trail = `<svg class="ob" width="1440" height="900" style="left:0;top:0;pointer-events:none"><path d="M520 470 C 600 440, 640 510, 720 490 S 860 420, 900 460" style="fill:none;stroke:var(--accent-signature);stroke-width:6;stroke-linecap:round;opacity:.25"/><path d="M720 490 C 790 472, 860 420, 900 460" style="fill:none;stroke:var(--accent-signature);stroke-width:4;stroke-linecap:round;opacity:.6"/><circle cx="900" cy="460" r="6" style="fill:var(--accent-signature)"/></svg>`;
    const mask = `<svg class="ob" width="1440" height="900" style="left:0;top:0;pointer-events:none"><path fill-rule="evenodd" d="M0 0H1440V900H0Z M156 122V818H1284V122Z" style="fill:var(--bg-canvas);opacity:.94"/></svg>`;
    const counter = `<div class="fb" style="left:50%;bottom:var(--sp-300);transform:translateX(-50%);gap:var(--sp-100)">${ib('chevl')}<span class="small" style="padding-inline:var(--sp-050)"><b>Retro: Was lief gut, was nicht</b> · <span class="mono">1 / 4</span></span>${ib('chev', { fr: 1 })}<i class="seam"></i><span class="cap sub">${kbd('Esc')} beendet</span></div>`;
    const d = `<div class="mk" style="block-size:900px">${canvas(world, mask + trail + counter + pin(1, 470, 842) + pin(2, 900, 380), { x: 60, y: -286, z: 2.4, style: 'block-size:900px' }).replace('<div class="cv ', '<div class="cv plain ')}</div>`;
    const follow = desk(canvas(WB.teamBoard({ pins: false }), chrome() + `<div class="follow" data-p="violet"></div>` +
      `<div class="fb" style="left:50%;top:72px;transform:translateX(-50%);gap:var(--sp-100);padding-inline-start:var(--sp-100)"><span class="av" data-p="violet">AH</span><span class="small semi">Du folgst Amelia</span>${btn('Stopp', 'fr')}</div>` + pin(3, 440, 74), { x: 0, y: 0 }));
    return { d: mk(d + `<div style="block-size:var(--sp-400)"></div>` + follow) };
  };
  E.push({ chap: 'together', id: 'present', title: 'Present', where: '"Präsentieren" from the first frame · a participant after "Alle zu mir"',
    widths: 'Drawn at 1440. At 820 the same. At 390 presenting is followed, not given: a phone shows the follow frame and "Du folgst Amelia" with "Stopp".',
    changes: [
      'Presenting shows the board without its chrome, frame by frame; a small bar at the foot names the frame, counts "1 / 4", steps with the arrows and the space bar, and says that Esc ends it.',
      'While presenting, the pointer leaves a short trail everyone sees.',
      'After "Alle zu mir" each other participant follows the caller and sees "Du folgst Amelia" with "Stopp" (focus on it) and the follow frame in her colour; moving the board ends following too. A reader can be brought; only a writer brings.'
    ] });

  // ================= comments =================
  const thread = (o = {}) => `<div class="col" style="gap:var(--sp-150)">
      <div class="row" style="justify-content:space-between"><span class="seg"><span class="on">Offen · 3</span><span>Erledigt · 5</span></span>${btn('Nur an mich', 'sub', 'at')}</div>
      <div class="reg" style="padding:var(--sp-150);border-color:var(--accent-primary);box-shadow:0 0 0 var(--bw-hairline) var(--accent-primary)"><div class="row cap sub" style="gap:var(--sp-050)">${ic('note', 'xs')}an „Flaky UI-Tests kosten uns …“</div>
        <div class="row" style="margin-block-start:var(--sp-100)">${av('SR', 's')}<span class="small"><b>Sven</b> <span class="sub">· 10:05</span></span></div><p class="small" style="margin:var(--sp-050) 0 var(--sp-100)">Die flaky Tests laufen nachts in einer eigenen Spur, dann blockieren sie den Merge nicht mehr.</p>
        <div class="row" style="margin-block-start:var(--sp-100)">${av('JK', 's')}<span class="small"><b>Du</b> <span class="sub">· 10:12 · bearbeitet</span></span></div>
        ${o.edit ? `<div class="col" style="gap:var(--sp-100);margin-block-start:var(--sp-050)"><div class="fld focus" style="align-items:flex-start;padding-block:var(--sp-100);min-block-size:64px"><span class="small"><span class="ment person">@Sven</span> gute Idee – kannst du bis Freitag eine Liste der zwölf Tests machen?${caret}</span></div><div class="row" style="justify-content:flex-end">${btn('Abbrechen', 'sub')}${btn('Speichern', 'pri')}</div></div>` : `<p class="small" style="margin:var(--sp-050) 0"><span class="ment person">@Sven</span> gute Idee – kannst du eine Liste machen?</p>`}
        <div class="row" style="margin-block-start:var(--sp-100)">${btn('Antworten', 'sub')}${btn('Erledigt', 'sub', 'check')}</div></div>
      <div class="reg" style="padding:var(--sp-150)"><div class="row cap sub" style="gap:var(--sp-050)">${ic('shape', 'xs')}an „Gerät bekannt?“</div><div class="row" style="margin-block-start:var(--sp-100)">${av('MY', 's')}<span class="small"><b>Mehmet</b> <span class="sub">· gestern</span></span></div><p class="small" style="margin:var(--sp-050) 0 0">Fehlt hier nicht der Fall ohne zweites Gerät?</p><span class="cap brand">2 Antworten</span></div>
      <div class="reg" style="padding:var(--sp-150)"><div class="row cap sub" style="gap:var(--sp-050)">${ic('pin', 'xs')}an einer Stelle des Boards</div><div class="row" style="margin-block-start:var(--sp-100)">${av('AH', 's')}<span class="small"><b>Amelia</b> <span class="sub">· gestern</span></span></div><p class="small" style="margin:var(--sp-050) 0 0">Hier kommt nächste Woche die Roadmap hin.</p></div></div>`;
  S.comments = () => {
    const w = WB.teamBoard({ pins: false }) + cpin(336, 300, '', { on: 1, av: 'SR' }) + cpin(724, 274, '2') + cpin(560, 700, '', { av: 'AH' });
    const d = desk(canvas(w, chrome({ right: { on: 'comments' }, dock: { on: 'comment' } }) + pane('Kommentare', thread({ edit: 1 }), { icon: 'comment', foot: `<div class="fld ph grow">${ic('comment', 's')}Kommentar mit C an eine Stelle heften …</div>` }) +
      `<span class="tt down" style="left:578px;top:742px;transform:translateX(-50%)"><span class="l1">Hier geheftet, wo du geklickt hast</span></span>` + pin(1, 310, 290) + pin(2, 790, 150) + pin(3, 790, 290) + pin(4, 540, 690) + pin(5, 300, 770)));
    const t = tab(canvas(WB.teamBoard({ pins: false, cursors: false }) + cpin(336, 300, '', { on: 1, av: 'SR' }) + cpin(724, 274, '2'), chrome({ right: { compact: 1, on: 'comments' }, dock: { tablet: 1, on: 'comment' }, zoom: { tablet: 1 } }) + pane('Kommentare', thread({ edit: 1 }), { icon: 'comment', style: 'inset-block-end:76px;inline-size:340px' }), { x: 12, y: 90, z: 0.68 }));
    const m = phone(WB.phoneTop(), canvas(WB.teamBoard({ pins: false, cursors: false, noTitle: 1 }) + cpin(336, 300, '', { on: 1, av: 'SR' }), WB.phoneIsl() + sheet('Kommentare · 3', thread({ edit: 1 }).replace(/<div class="reg" style="padding:var\(--sp-150\)"><div class="row cap sub" style="gap:var\(--sp-050\)">\$\{?[^]*$/, ''), { style: 'max-block-size:72%;overflow:hidden' }), { x: -22, y: -40, z: 0.76 }) + pin(1, 6, 250));
    return { d, t, m };
  };
  E.push({ chap: 'together', id: 'comments', title: 'Comments', where: 'Kommentare open · a reply rewritten in place · a pin set with C',
    widths: 'Drawn at 1440, 820 (the same pane) and 390 (the pane as a sheet from the foot, with its grabber; the board stays visible above it).',
    changes: [
      'Pins stand at their objects; the chosen thread\'s pin is filled.',
      'The pane lists open threads with what they are attached to; "Offen | Erledigt" is the design system\'s segmented control, "Nur an mich" filters.',
      'The author rewrites a comment in place: the field takes the comment\'s place, "Speichern" and "Abbrechen" under it; afterwards it says "bearbeitet" (§6.7).',
      'A comment pin stands where the comment tool was clicked, not in the middle of the view (L-5).',
      'The composer at the pane\'s foot says how to pin a new comment: C, then a click.'
    ] });

  // ================= history =================
  S.history = () => {
    const old = frame(40, 170, 470, 290, 'Retro: Was lief gut, was nicht') + RETRO.slice(0, 4).map(([x, y, c, t, a]) => note(x, y, 140, 118, c, t, { by: a })).join('') + WB.text(40, 72, 480, 'Retro Sprint 24', { size: 'XL', bold: 1, display: 1, h: 36 }) + WB.FLOW().split('</svg>').slice(0, 4).join('</svg>') + '</svg>';
    const vers = [['Jetzt', 'Amelia, Mehmet, Sven · heute 10:42', 0, ''], ['Heute 09:30', 'Jana Krüger', 0, ''], ['21. Nov., 16:05', 'Amelia Hughes', 1, 'Vor der Retro'], ['21. Nov., 11:20', 'Jana Krüger', 0, ''], ['20. Nov., 15:02', 'Jana Krüger · angelegt', 0, '']];
    const body = `<span class="cap sub">Eine Version je Sitzung von zehn Minuten. Zurückholen legt eine neue Version an; nichts geht verloren.</span>
      <div class="col" style="gap:var(--sp-025)">${vers.map(([t, s, on, n]) => `<div class="row" style="align-items:flex-start;padding:var(--sp-100);border-radius:var(--r-md);${on ? 'background:var(--accent-primary-subtle);box-shadow:inset 0 0 0 var(--bw-hairline) var(--accent-primary)' : ''}"><span class="radio ${on ? 'on' : ''}" style="margin-block-start:var(--sp-025)"></span><span class="col grow" style="gap:var(--sp-025)"><span class="semi small">${t}</span><span class="cap sub">${s}</span>${n ? loz(n, 'brand', 'pin') : ''}</span>${on ? '' : ib('more')}</div>`).join('')}</div>`;
    const band = `<div class="read-band">${ic('history')}<span class="grow"><b>Stand vom 21. Nov., 16:05</b> · nur zum Ansehen. Nichts hier ändert das Board.</span>${btn('Zurück zu jetzt', 'fr', 'arrowl')}${btn('Diesen Stand zurückholen', 'pri', 'history')}</div>`;
    const d = desk(canvas(old, band + islTitle({ state: 'old', style: 'top:60px' }) + islRight({ on: 'history', style: 'top:60px' }) + dock({ reader: 1 }) + islZoom() + pane('Verlauf', body, { icon: 'history', foot: btn('Version benennen', '', 'pin'), style: 'inset-block-start:116px' }) + pin(1, 4, 10) + pin(2, 778, 10) + pin(3, 790, 300) + pin(4, 560, 770), { x: 0, y: 40 }));
    return { d };
  };
  E.push({ chap: 'together', id: 'history', title: 'History: a version looked at', where: 'Verlauf open · the version "Vor der Retro" of 21 November, drawn read-only',
    widths: 'Drawn at 1440. At 820 the same, the pane at the inline end. At 390 the versions are a sheet; the band\'s two acts stand under its sentence.',
    changes: [
      'A version is looked at before it is brought back (§6.9): the board draws it, and a band across the top says so in a sentence — read only, nothing here changes the board.',
      'The band\'s two acts: "Diesen Stand zurückholen" (primary) and "Zurück zu jetzt" (focus ring).',
      'The versions list with the one looked at chosen and its name ("Vor der Retro").',
      'While a version is looked at, the dock holds only what does not write.'
    ] });

  // ================= cards =================
  // A card shows what references:resolve answers and nothing more (specification-client.md §8.7).
  S.cards = () => {
    const capt = (x, y, w, lines) => `<div style="position:absolute;left:${x}px;top:${y}px;inline-size:${w}px;display:flex;flex-direction:column;gap:var(--sp-025)">${lines.map((l, k) => `<span class="cap ${k ? 'sub' : 'semi'}">${l}</span>`).join('')}</div>`;
    const three = entryCard(40, 40, 190, 'TAMA-31', 'UI-Tests in Quarantäne-Lauf schieben', 'In Arbeit', 'info', 'SR') + capt(40, 190, 190, ['Eintrag', 'Schlüssel, Titel, Status und Person, live']) +
      pageCard(420, 40, 190, 'Team-Rituale') + capt(420, 190, 190, ['Seite', 'Ihr Symbol und ihr Titel']) +
      boardCard(800, 40, 190, 'Roadmap 2027', 38) + capt(800, 190, 260, ['Whiteboard', 'Sein Zeichen, sein Titel, wie viele Objekte es hält; kein Bild, kein Rahmenname']);
    // P-19: an address pasted alone becomes its card
    const pasted = `<div style="position:absolute;left:30px;top:56px;inline-size:250px;display:flex;flex-direction:column;gap:var(--sp-100)"><span class="cap semi sub">In der Zwischenablage</span><span class="fld" style="font-family:var(--font-mono);font-size:var(--fs-075)">hubtask:whiteboard/7f3c…#q1</span><span class="row cap sub">${kbd('⌘')}${kbd('V')}<span>auf dem Board</span></span></div>` +
      L(`<path d="M300 98 H360" style="stroke:var(--accent-signature);stroke-width:2"/>${WB.head('arrow', 362, 98, 0, 'var(--accent-signature)')}`) +
      boardCard(380, 60, 200, 'Roadmap 2027', 38) + `<span class="cap sub" style="position:absolute;left:380px;top:150px;inline-size:220px">Ein Rahmen in der Adresse wird gemerkt; die Karte zeigt das Board.</span>`;
    const picker = `<div class="cv" style="block-size:520px">${dialog(40, 24, 600, 'Einträge platzieren', 'Mehrere wählen; sie kommen im Raster dorthin, wo du geklickt hast.', `<div class="fld focus">${ic('search', 's')}<span class="grow">Sprint 25${caret}</span>${chip('Team Atlas', 'copy')}</div>
      <div class="col" style="gap:var(--sp-025)">${[['TAMA-31', 'UI-Tests in Quarantäne-Lauf schieben', 'In Arbeit', 'info', 1], ['TAMA-33', 'Review eine Stunde früher legen', 'Zu erledigen', 'neu', 1], ['TAMA-34', 'Mittwoch ohne Termine ausprobieren', 'Zu erledigen', 'neu', 1], ['TAMA-10', 'Offline-Modus: Bestellungen ohne Netz', 'Zu erledigen', 'neu', 0], ['TAMA-12', 'Passkey auf dem zweiten Gerät', 'In Prüfung', 'brand', 0]].map(([k, t, st, tn, on]) => `<div class="row" style="padding:var(--sp-100);border-radius:var(--r-md);${on ? 'background:var(--accent-primary-subtle)' : ''}"><span class="check ${on ? 'on' : ''}">${on ? ic('check', 'xs') : ''}</span>${key('work', k)}<span class="grow ell small">${t}</span>${loz(st, tn)}</div>`).join('')}</div>`, `<span class="cap sub grow">3 gewählt</span>${btn('Abbrechen', 'sub md')}${btn('3 Einträge platzieren', 'pri md')}`)}</div>`;
    const grid = [0, 1, 2].map((k) => entryCard(40 + k * 200, 150, 180, ['TAMA-31', 'TAMA-33', 'TAMA-34'][k], ['UI-Tests in Quarantäne-Lauf schieben', 'Review eine Stunde früher legen', 'Mittwoch ohne Termine ausprobieren'][k], k ? 'Zu erledigen' : 'In Arbeit', k ? 'neu' : 'info', ['SR', 'JK', 'AH'][k])).join('') +
      `<div class="lcur" data-p="slate" style="left:34px;top:142px"><svg viewBox="0 0 16 16"><path d="M1 1l5 14 2-6 6-2z"/></svg></div><span class="cap sub" style="position:absolute;left:40px;top:306px">Nebeneinander, ab der Stelle des Klicks – nie übereinander</span>`;
    // Task from it: before and after
    const beforeTask = note(60, 90, 160, 118, 'red', 'Flaky UI-Tests kosten uns einen halben Tag', { by: 'SR' }) + L(selBox(60, 90, 160, 118, { noRot: 1, bare: 1 }) + `<path d="M220 150 H300" style="stroke:var(--text-secondary);stroke-width:1.5"/>`) + shape(300, 126, 110, 48, 'rounded', 'Messen', { fill: 'paper', size: 'S' }) +
      bar(30, 30, [{ sw: 'red' }, { t: 'M', i: 'textsz', caret: 1 }, 'sep', { i: 'comment' }, { i: 'lock' }, { t: 'Aufgabe daraus', i: 'entry', on: 1 }, { i: 'more' }]);
    const afterTask = entryCard(60, 80, 180, 'TAMA-35', 'Flaky UI-Tests kosten uns einen halben Tag', 'Zu erledigen', 'neu', 'SR', { c: 'red' }) + L(`<path d="M240 147 H300" style="stroke:var(--text-secondary);stroke-width:1.5"/>`) + shape(300, 123, 110, 48, 'rounded', 'Messen', { fill: 'paper', size: 'S' }) +
      toast(40, 250, 'Aufgabe TAMA-35 angelegt in Team Atlas.', { tone: 'ok', icon: 'check', act: 'Rückgängig' });
    const dep = entryCard(40, 60, 180, 'TAMA-31', 'UI-Tests in Quarantäne-Lauf schieben', 'In Arbeit', 'info', 'SR') + entryCard(420, 60, 180, 'TAMA-10', 'Offline-Modus: Bestellungen ohne Netz', 'Zu erledigen', 'neu', 'MY') +
      L(conn({ pts: [[220, 127], [418, 127]], sel: 1 })) + bar(160, 6, [{ i: 'line' }, { i: 'curve', t: 'Gerade', caret: 1 }, { t: '—', caret: 1 }, { t: '→', caret: 1 }, { i: 'caption' }, 'sep', { i: 'comment' }, { i: 'lock' }, { i: 'more', on: 1 }]) +
      menu(330, 214, [{ i: 'dep', t: 'Zur Abhängigkeit machen', s: 'TAMA-31 blockiert TAMA-10', hov: 1 }, { i: 'swap', t: 'Enden tauschen' }, { i: 'conn', t: 'Seiten automatisch' }], { w: 280 }) +
      toast(40, 400, 'TAMA-31 blockiert jetzt TAMA-10. Der Verbinder bleibt eine Linie.', { tone: 'ok', icon: 'check', act: 'Rückgängig' });
    const panels = [P(1, 'What each card shows: what the server answers, nothing more', 260, three, '', { span: 2 }),
      P(2, 'A Hubtask address pasted on the board becomes its card (P-19)', 220, pasted, '', { span: 2 }), P(3, '"Einträge platzieren" with several chosen', 0, picker, '', { raw: 1 }),
      P(4, '… laid out in a grid where the person clicked', 470, grid), P(5, '"Aufgabe daraus" on a note …', 260, beforeTask),
      P(6, '… and after: the note is the entry\'s card, its connector kept', 320, afterTask), P(7, 'Between two entry cards: "Zur Abhängigkeit machen" in the connector\'s ⋯', 470, dep, '', { span: 2 })];
    return { d: mk(spec(2, panels)) };
  };
  E.push({ chap: 'together', id: 'cards', title: 'Connected work: cards', where: 'Cards of an entry, a page and a board · an address pasted · several entries put at once · a task made · a dependency',
    widths: 'Drawn at 1440. At 820 the same. At 390 "Einträge platzieren" is a full-screen list; "Zur Abhängigkeit machen" is in the connector\'s menu.',
    changes: [
      'A card shows what references:resolve answers: an entry its key, title, status and person, live; a page its icon and title; a board its glyph, title and how many objects it holds — no picture of the board and no frame\'s name, because nothing answers them.',
      'A Hubtask address pasted alone becomes its card; a frame named in the address is kept as the card\'s anchor.',
      '"Einträge platzieren" takes several entries at once, searched and ticked; the act names the count.',
      'They land as a grid where the person clicked, side by side, never on each other (L-5).',
      'A chosen note offers "Aufgabe daraus" in its bar; it opens the dialog of scene select.',
      'After it, the note is the entry\'s card and keeps its connector; a toast names the new entry with Rückgängig (G5).',
      'Between two entry cards, the connector\'s ⋯ offers "Zur Abhängigkeit machen" to whoever may write the start\'s entry, beside "Enden tauschen" and "Seiten automatisch"; it says what it made, with Rückgängig. No module is needed. The connector stays a line; the board draws no dependency of its own (§5.9).'
    ] });
})();
