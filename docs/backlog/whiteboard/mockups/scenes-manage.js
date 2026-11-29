// SPDX-License-Identifier: Apache-2.0
// Scenes of making and managing boards: templates, admin, home, empty (concept §6.4, §9).
(function () {
  'use strict';
  const WB = window.WB;
  const { S, E, ic, tile, htile, av, avs, kbd, keys, btn, ib, pin, loz, chip, desk, tab, phone, ptop, phoneNav, canvas, note, frame, text, chrome, islTitle, islRight, dock, islZoom, islUndo, menu, pop, dialog, P, spec, caret, thumb, nr, appbar } = WB;
  const mk = (h) => `<div class="mk">${h}</div>`;
  const OWN = [['retro', 'Sprint-Retro Team Atlas', 'Unser Ablauf mit Check-in und Maßnahmen', 'Amelia'], ['plan', 'Release-Planung', 'Ziele, Risiken, Termine eines Release', 'Jana'], ['onboard', 'Onboarding-Woche', 'Die erste Woche einer neuen Person', 'Lukas']];
  const SHIPPED = [['retro', 'Start, Stop, Weiter'], ['four', 'Liked, Learned, Lacked, Longed for'], ['mad', 'Mad, Sad, Glad'], ['kanban', 'Kanban-Skizze'], ['brain', 'Brainstorming'], ['flow', 'Flussdiagramm'], ['map', 'User-Story-Map'],
    ['mind', 'Mindmap', 1], ['swot', 'SWOT', 1], ['lean', 'Lean Canvas', 1], ['impact', 'Wirkung und Aufwand', 1], ['journey', 'Kundenreise', 1], ['week', 'Wochenplan', 1], ['agree', 'Teamvereinbarung', 1], ['ice', 'Eisbrecher', 1]];
  const cc = (kind, name, sub, o = {}) => `<div class="cc ${o.on ? 'on' : ''} ${o.fr ? 'fr' : ''}"><div class="pic">${thumb(kind, o.h || 84)}</div><div class="meta"><span class="cap semi row" style="gap:var(--sp-050)">${name}${o.isNew ? '<span class="loz t-brand">Neu</span>' : ''}</span>${sub ? `<span class="cap sub">${sub}</span>` : ''}</div>${o.on ? `<span class="tick">${ic('check', 'xs')}</span>` : ''}</div>`;
  const grid = (n, items) => `<div style="display:grid;grid-template-columns:repeat(${n},minmax(0,1fr));gap:var(--sp-150)">${items.join('')}</div>`;

  // the one sheet a board is made with: Create, the home, Contents and ＋ on a page all open it
  const makeSheet = (o = {}) => `<div class="dlg" style="${o.style || 'left:50%;transform:translateX(-50%);inset-block-end:var(--sp-300);inline-size:880px'}"><div class="dh"><div class="row"><h2 class="grow">Womit beginnt ihr?</h2>${btn('Importieren …', '', 'upload')}${btn('Leer lassen', 'sub')}</div><span class="sub small">Eine Vorlage legt Rahmen, Notizen und Verbinder aufs Board und gibt ihm ihren Namen. In deiner Sprache.</span></div>
    <div class="db" style="gap:var(--sp-150)"><span class="lbl">In diesem Arbeitsbereich · 3</span>${grid(5, [cc('empty', 'Leer', '„Whiteboard, 28. November“'), ...OWN.map(([k, n, s], i) => cc(k, n, s, { on: i === 0 && o.chosen }))])}
    <div class="row"><span class="lbl grow">Von Hubtask · 15</span>${btn('Alle 15 zeigen', 'link')}</div>${grid(5, SHIPPED.slice(0, 5).map(([k, n]) => cc(k, n, '', { h: 64 })))}</div>
    <div class="da"><span class="cap sub grow">${ic('rocket', 'xs')} Im Hub Produktentwicklung</span>${btn('Abbrechen', 'sub md')}${btn(o.chosen ? '„Sprint-Retro Team Atlas“ verwenden' : 'Verwenden', 'pri md')}</div></div>`;

  // ================= empty =================
  S.empty = () => {
    const createMenu = menu(1050, 46, [{ h: 'Erstellen' }, { i: 'entry', t: 'Eintrag' }, { i: 'page', t: 'Seite' }, { i: 'frame', t: 'Whiteboard', s: 'Mit einer Vorlage oder leer', hov: 1, fr: 1 }], { w: 280, style: 'z-index:40' });
    const d1 = desk(canvas('', `${islTitle({ title: 'Whiteboard, 28. November' })}${islZoom()}` + makeSheet({ chosen: 1 }) + pin(1, 6, 260)), { cur: 'Whiteboard, 28. November', side: WB.sideHub('Whiteboard, 28. November', ['Whiteboard, 28. November']) }).replace('<span class="mk-capture ', '<span class="mk-capture ');
    const withMenu = desk(canvas(WB.teamBoard({ pins: false, cursors: false }), chrome() + `<div style="position:absolute;inset:0;background:var(--bg-scrim);opacity:0"></div>`), { capFocus: 1 }).replace('</header>', `${createMenu}</header>`).replace('<header class="mk-bar">', '<header class="mk-bar" style="position:relative;z-index:40">');
    const nameField = `<div class="fb tl">${ib('chevl')}${tile('whiteboards')}<span class="fld focus" style="min-block-size:var(--density-control-sm-min);inline-size:240px"><span style="background:color-mix(in srgb, var(--accent-primary) 25%, transparent)">Whiteboard, 28. November</span>${caret}</span><span class="state ok">${ic('saved')}Gespeichert</span><i class="seam"></i>${ib('more')}</div>`;
    const hints = `<div style="position:absolute;left:50%;top:42%;transform:translate(-50%,-50%);display:flex;flex-direction:column;align-items:center;gap:var(--sp-200);text-align:center;pointer-events:none">${tile('whiteboards', 'l')}<span class="semi" style="font-size:var(--fs-200)">Ein leeres Whiteboard</span>
      <div class="row" style="gap:var(--sp-300);color:var(--text-secondary);white-space:nowrap"><span class="row small">${kbd('N', false)} Notiz ${kbd('R', false)} Form ${kbd('T', false)} Text</span><span class="row small">${ic('upload', 's')}Bild oder Datei hierher ziehen</span><span class="row small">${ic('pointer', 's')}Doppelklick setzt eine Notiz</span></div></div>`;
    const d2 = desk(canvas('', nameField + islRight({ people: ['JK'] }) + dock() + islUndo() + islZoom() + hints + pin(3, 6, 6) + pin(4, 420, 300)), { side: WB.sideHub('Whiteboard, 28. November', ['Whiteboard, 28. November']) });
    const lab = (n, t) => `<div style="padding:var(--sp-300) var(--sp-400) var(--sp-100);display:flex;gap:var(--sp-100);align-items:baseline"><span class="pin" style="position:static">${n}</span><b class="small">${t}</b></div>`;
    const d = mk(`${lab(1, 'A new board opens at once; the one sheet offers the templates as pictures, Leer lassen and Importieren …')}${d1}${lab(2, 'Erstellen offers Whiteboard, as Contents, the whiteboards\' home and ＋ on a page do — each opens the sheet above')}${withMenu}${lab(3, 'Left empty: named after the day, the name ready to be typed over, three true hints')}${d2}`);
    const m = phone(`<header class="mk-ptop">${ib('chevl', { cls: 'touch' })}<span class="t"><span class="fld focus" style="min-block-size:var(--layout-target)"><span style="background:color-mix(in srgb, var(--accent-primary) 25%, transparent)">Whiteboard, 28. Nov.</span>${caret}</span></span>${ib('more', { cls: 'touch' })}</header>`,
      canvas('', `<div style="position:absolute;left:50%;top:40%;transform:translate(-50%,-50%);display:flex;flex-direction:column;align-items:center;gap:var(--sp-150);text-align:center;inline-size:300px">${tile('whiteboards', 'l')}<span class="semi">Ein leeres Whiteboard</span><span class="small sub">Doppelt tippen setzt eine Notiz. Mit ＋ kommen Bilder aus der Kamera oder den Fotos.</span></div>` + dock({ phone: 1 }) + pin(5, 8, 8)));
    return { d, m };
  };
  E.push({ chap: 'manage', id: 'empty', title: 'A new board', where: 'A board just made, its template not yet chosen · the Create menu · a board left empty',
    widths: 'Drawn at 1440 and 390. At 820 the sheet is the same, four cards a row. A phone offers no templates on a board (§6.10): the board opens empty with its hints.',
    changes: [
      'A board is made one way (L-3): it opens at once, named after the day until a template is used, with one sheet over it — the workspace\'s own templates first, then Hubtask\'s fifteen, as choice cards with pictures (ChoiceCards gains a picture, #1910); "Leer lassen" and "Importieren …" in its head. Used, the template gives the board its name.',
      '"Erstellen" offers "Whiteboard" wherever the module is on, in a hub or, without one, after asking for the hub; Contents, the whiteboards\' home and ＋ on a page open the same sheet. The import is offered in that sheet.',
      'Left empty, the board is named after the day ("Whiteboard, 28. November"), the name chosen and ready to be typed over — no more rows of "Unbenanntes Whiteboard".',
      'Three true hints (S-12): the dock\'s keys, "Bild oder Datei hierher ziehen", "Doppelklick setzt eine Notiz" — and a double click does put a note. They leave with the first object.',
      'Phone: the name ready to type over in the top bar; the hint says "Doppelt tippen" and where pictures come from.'
    ] });

  // ================= templates =================
  S.templates = () => {
    const gallery = `<div class="dlg" style="position:relative;inline-size:1000px;margin:var(--sp-400) auto"><div class="dh"><div class="row"><h2 class="grow">Vorlage einfügen</h2><span class="fld ph" style="inline-size:240px">${ic('search', 's')}Vorlagen durchsuchen</span>${ib('x')}</div><span class="sub small">Die Vorlage kommt dorthin, wo du geklickt hast, neben das, was schon da ist.</span></div>
      <div class="db" style="gap:var(--sp-150)"><div class="row"><span class="lbl grow">In diesem Arbeitsbereich · 3</span>${btn('Vorlagen verwalten', 'link')}</div>${grid(5, OWN.map(([k, n, s, a], i) => cc(k, n, `${s} · ${a}`, { on: i === 1, h: 96 })))}
      <span class="lbl">Von Hubtask · 15</span>${grid(5, SHIPPED.map(([k, n, nw], i) => cc(k, n, '', { h: 72, isNew: nw, fr: i === 7 })))}</div>
      <div class="da"><span class="cap sub grow">„Release-Planung“ · 2 Rahmen, 14 Objekte</span>${btn('Abbrechen', 'sub md')}${btn('Einfügen', 'pri md')}</div></div>`;
    const save = `<div style="position:relative;block-size:600px;background:var(--bg-scrim)"><div class="dlg" style="left:50%;top:var(--sp-400);transform:translateX(-50%);inline-size:600px"><div class="dh"><h2>Als Vorlage speichern</h2><span class="sub small">Alle, die in diesem Arbeitsbereich ein Whiteboard anlegen, finden sie zuerst.</span></div>
      <div class="db"><div class="col" style="gap:var(--sp-050)"><span class="cap semi sub">Was</span><span class="seg"><span>Ganzes Whiteboard</span><span class="on">Rahmen „Retro“</span></span></div>
      <div class="col" style="gap:var(--sp-050)"><span class="cap semi sub">Name</span><span class="fld md focus">Sprint-Retro Team Atlas${caret}</span></div>
      <div class="col" style="gap:var(--sp-050)"><span class="cap semi sub">Beschreibung</span><span class="fld md" style="align-items:flex-start;padding-block:var(--sp-100);min-block-size:72px">Unser Ablauf mit Check-in, zwei Spalten und Maßnahmen</span></div>
      <div class="row" style="align-items:flex-start">${thumb('retro', 90, { style: 'inline-size:150px;border-radius:var(--r-md);border:var(--bw-hairline) solid var(--border-subtle);flex:none' })}<span class="cap sub">Alles im Rahmen kommt mit, so wie es steht, auch die Worte der Notizen und die Bilder.</span></div></div>
      <div class="da">${btn('Abbrechen', 'sub md')}${btn('Vorlage speichern', 'pri md')}</div></div></div>`;
    const remove = `<div style="position:relative;block-size:300px;background:var(--bg-scrim)"><div class="dlg" style="left:50%;top:var(--sp-400);transform:translateX(-50%);inline-size:480px"><div class="dh"><h2>Vorlage „Release-Planung“ entfernen?</h2></div>
      <div class="db"><span class="small">Sie wird sofort gelöscht und kommt nicht zurück. Whiteboards, die aus ihr entstanden sind, behalten alles.</span></div>
      <div class="da">${btn('Abbrechen', 'sub md fr')}${btn('Entfernen', 'md dan', 'trash')}</div></div></div>`;
    const lab = (n, t) => `<div style="padding:var(--sp-300) var(--sp-400) 0;display:flex;gap:var(--sp-100);align-items:baseline"><span class="pin" style="position:static">${n}</span><b class="small">${t}</b></div>`;
    return { d: mk(`${lab(1, 'Einfügen → Vorlage, as Jana sees it, an administrator who may shape the workspace: the gallery as choice cards with pictures — the workspace\'s own first, then the fifteen shipped')}<div style="background:var(--bg-scrim);padding-block:var(--sp-050)">${gallery}</div>${lab(2, 'The board\'s menu → Als Vorlage speichern (only for whoever may shape the workspace, P-05)')}${save}${lab(3, 'Entfernen, on the administration\'s page: a confirmation that names the template')}${remove}`) };
  };
  E.push({ chap: 'manage', id: 'templates', title: 'Templates', where: 'Einfügen → Vorlage on "Retro Sprint 24" · Als Vorlage speichern',
    widths: 'Drawn at 1440. At 820 the gallery has three cards a row. A phone offers no templates on a board.',
    changes: [
      'The gallery is a choice with pictures — ChoiceCards with a picture, so the board-template exception in design-system.md goes (#1910). The workspace\'s own templates come first with who made them; then Hubtask\'s fifteen, the eight new ones marked "Neu". One is chosen (ring and tick), one has the focus ring. The person shown, Jana, may shape the workspace, so "Vorlagen verwalten" (a link to the administration\'s page) is drawn; for anyone else it is absent (P-05).',
      '"Als Vorlage speichern" takes the whole board or one frame, a name and a description; a template keeps everything as it stood, its words included. Whoever may not shape the workspace does not see it (P-05).',
      'Removing asks first and names the template (P-04). It is then deleted at once; the boards made from it keep everything (D-11).'
    ] });

  // ================= admin =================
  const adminSide = () => `<nav class="mk-side">${nr('chevl', 'Der Arbeitsbereich')}<hr>${nr('gear', 'Überblick')}<div class="mk-sh">${ic('chevd', 'xs')}Wie wir arbeiten</div>${nr('gear', 'Arbeitsbereich')}${nr('globe', 'Adresse')}${nr('template', 'Vorlagen')}${nr('grid', 'Module', { cur: 1 })}${nr('checks', 'Typen')}${nr('dep', 'Abläufe')}${nr('zap', 'Regeln')}
    <div class="mk-sh">${ic('chevd', 'xs')}Menschen und Zugang</div>${nr('user', 'Personen')}${nr('shield', 'Anmeldung')}<div class="mk-sh">${ic('chevd', 'xs')}Daten und Nachweise</div>${nr('lock', 'Private Hubs')}${nr('upload', 'Sicherung')}${nr('clock', 'Aufbewahrung und Sperren')}${nr('history', 'Wiederherstellen')}</nav>`;
  const row = (name, mark, desc, ctrl) => `<div style="display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.1fr);gap:var(--sp-300);padding:var(--sp-250) var(--sp-300);border-block-end:var(--bw-hairline) solid var(--border-subtle);align-items:start"><div class="col" style="gap:var(--sp-050)"><div class="row"><span class="semi">${name}</span>${mark || ''}</div><span class="small sub">${desc}</span></div><div>${ctrl}</div></div>`;
  // Every value is read from its source (specification.md §7.3, specification-client.md §12.3); where the
  // installation configures one, the scene shows the value it ships with.
  const adminPage = (o = {}) => `<div style="padding:var(--sp-300) var(--sp-400);max-inline-size:1060px">
    <div class="row cap sub">Verwaltung ${ic('chev', 'xs')} Module ${ic('chev', 'xs')} <span style="color:var(--text-primary)">Whiteboards</span></div>
    <div class="row" style="margin-block:var(--sp-150) var(--sp-050)">${tile('whiteboards', 'm')}<h1 class="h grow" style="font-size:var(--fs-500)">Whiteboards</h1></div>
    <p class="sub" style="margin:0 0 var(--sp-300)">Eine Fläche, um gemeinsam zu skizzieren und Ideen zu ordnen. Hier steht alles, was für Whiteboards in diesem Arbeitsbereich gilt.</p>
    <section class="reg">
    ${row('Modul', '', 'Ob Whiteboards hier an sind. Geändert wird das an einem Ort: unter Module.',
      `<div class="col" style="gap:var(--sp-050)"><span class="row small" style="gap:var(--sp-100)">${o.locked ? ic('lock', 's') : ic('check', 's')}<b>Ein</b>${o.locked ? '· von der Installation festgelegt und gesperrt' : '· in diesem Arbeitsbereich festgelegt'}</span>${o.locked ? '<span class="small sub">Ändern kann es nur, wer Hubtask für euch betreibt.</span>' : ''}<span class="btn link fr" style="align-self:flex-start;padding-inline:0">In „Module“ ansehen</span></div>`)}
    ${row('Verlauf', '', 'Wie lange die Versionen eines Whiteboards bleiben. Die Regel steht an einem Ort.', `<div class="col" style="gap:var(--sp-050)"><span class="small"><b>Versionen bleiben 90 Tage.</b></span><span class="small sub">Der Standard: Dieser Arbeitsbereich hat für den Whiteboard-Verlauf keine eigene Regel.</span><span class="btn link" style="align-self:flex-start;padding-inline:0">In „Aufbewahrung und Sperren“ ansehen</span></div>`)}
    ${row('Vorlagen', `<span class="cap sub">3</span>`, 'Die eigenen Vorlagen dieses Arbeitsbereichs. Wer ein Whiteboard anlegt, findet sie vor denen von Hubtask.', `<div class="col" style="gap:0">${OWN.map(([k, n, s, a], i) => `<div class="row" style="padding-block:var(--sp-100);border-block-end:${i < 2 ? 'var(--bw-hairline) solid var(--border-subtle)' : '0'}"><span class="col grow" style="gap:0"><span class="small med">${n}</span><span class="cap sub">${a} · ${['12. Nov.', '3. Okt.', '19. Sept.'][i]}</span></span>${btn('Entfernen', 'sub dan')}</div>`).join('')}</div>`)}
    ${row('Grenzen', '', 'Was ein Whiteboard hält. Ab vier Fünfteln sagt es, wie voll es ist.', `<ul class="small" style="margin:0;padding-inline-start:1.1em;display:flex;flex-direction:column;gap:var(--sp-050)"><li>Ein Whiteboard hält bis zu 5.000 Objekte und 500 Dateien.</li><li>Ein gespeichertes Whiteboard ist höchstens 4 MB groß.</li><li>Eine Datei ist höchstens 64 MB groß; das legt die Installation fest.</li></ul>`)}
    </section><p class="cap sub" style="margin-top:var(--sp-200)">Ein Import ist keine Einstellung: Wer in einen Hub schreiben darf, darf importieren, und jeder Import steht im Prüfprotokoll.</p></div>`;
  S.admin = () => {
    const d = desk(adminPage() + pin(1, 4, 156) + pin(2, 4, 262) + pin(3, 4, 402) + pin(4, 4, 606), { side: adminSide() });
    const locked = desk(adminPage({ locked: 1 }) + pin(5, 4, 156), { side: adminSide() });
    return { d: `<div class="mk">${d}<div style="block-size:var(--sp-400)"></div>${locked}</div>` };
  };
  E.push({ chap: 'manage', id: 'admin', title: 'Administration: the module\'s page', where: 'Verwaltung → Module → Whiteboards · then the same page where the installation locks the switch',
    widths: 'Drawn at 1440. At 820 and 390 the rows stack (name and description above, the control below), as every SettingRow does.',
    changes: [
      'The module: on or off at this level and the level that decided, in words, with a link to Verwaltung › Module, the one place the switch is changed (P-06). Read from the modules\' list.',
      'History: the WHITEBOARD_HISTORY rule in force, linked to the retention page, its one place; where the workspace wrote none, 90 days, the default.',
      'Templates: the workspace\'s own — name, who made it, when, Entfernen, which asks first in a confirmation that names the template (scene templates).',
      'Limits as sentences, the values the manifest answers: 5,000 objects, 4 MB of saved board (4 MiB) and 500 files a board; the largest file is the installation\'s, drawn with its shipped 64 MB. No new setting is added; an import is an act, recorded in the audit trail.',
      'Where the installation decides, the module row says so and who locked it, in words (P-07); the change is still made only under Module.'
    ] });

  // ================= home =================
  const bcard = (kind, t, w, n, s, a, o = {}) => `<section class="reg" style="padding:var(--sp-100);display:flex;flex-direction:column;gap:var(--sp-100)">${thumb(kind, o.h || 130, { style: 'border-radius:var(--r-md);border:var(--bw-hairline) solid var(--border-subtle)' })}<div class="col" style="gap:var(--sp-025);padding:0 var(--sp-050) var(--sp-050)"><span class="semi small">${t}</span><span class="cap sub">${w} · ${n} Objekte · ${s}</span>${avs(a)}</div></section>`;
  const head = (tablet) => `<div class="row" style="gap:var(--sp-200);margin-block-end:var(--sp-200)">${tile('whiteboards', 'l')}<div class="col grow" style="gap:var(--sp-025)"><h1 class="h">Whiteboards</h1><span class="small sub"><b style="color:var(--text-primary)">7 Whiteboards</b> · 2 heute geändert · 2 offene Kommentare an dich</span></div>${btn('Importieren …', 'md', 'upload')}<span class="btn pri md glow">${ic('plus')}Neues Whiteboard</span></div>`;
  const tabs = (on) => `<div class="row" style="gap:var(--sp-300);border-block-end:var(--bw-hairline) solid var(--border-subtle);margin-block-end:var(--sp-300)">${['Für dich', 'Alle', 'Vorlagen'].map((t) => `<span class="small" style="padding-block:var(--sp-100);${t === on ? 'font-weight:var(--fw-semibold);box-shadow:inset 0 calc(-1 * var(--bw-ring)) 0 var(--accent-primary)' : 'color:var(--text-secondary)'}">${t}</span>`).join('')}</div>`;
  S.home = () => {
    const recent = grid(3, [bcard('retro', 'Retro Sprint 24', 'Produktentwicklung', 38, 'vor 12 Min.', ['AH', 'MY', 'SR']), bcard('flow', 'Anmeldefluss mit Passkey', 'Produktentwicklung', 44, 'gestern', ['JK']), bcard('plan', 'Roadmap 2027 – Workshop', 'Produktentwicklung', 126, '24. Nov.', ['AH', 'LB'])]);
    const tpl = grid(6, [...OWN.map(([k, n]) => cc(k, n, 'Arbeitsbereich', { h: 64 })), ...SHIPPED.slice(7, 10).map(([k, n]) => cc(k, n, 'Von Hubtask', { h: 64 }))]);
    const comments = `<section class="reg">${[['Retro Sprint 24', 'Sven: „Die flaky Tests laufen nachts in einer eigenen Spur …“', 'an der Notiz „Flaky UI-Tests …“'], ['Anmeldefluss mit Passkey', 'Mehmet: „Fehlt hier nicht der Fall ohne zweites Gerät?“', 'an der Form „Gerät bekannt?“']].map(([b, c, w], i) => `<div class="row" style="padding:var(--sp-150) var(--sp-200);${i ? '' : 'border-block-end:var(--bw-hairline) solid var(--border-subtle)'};gap:var(--sp-150)">${tile('whiteboards')}<div class="col grow" style="gap:var(--sp-025)"><span class="small">${c}</span><span class="cap sub">${b} · ${w}</span></div>${btn('Am Board öffnen', 'sub')}</div>`).join('')}</section>`;
    const body = `${head()}${tabs('Für dich')}<h3 class="lbl" style="margin-block-end:var(--sp-150)">Zuletzt geöffnet</h3>${recent}
      <div class="row" style="margin-block:var(--sp-400) var(--sp-150)"><h3 class="lbl grow">Mit einer Vorlage beginnen</h3>${btn('Alle 18 Vorlagen', 'link')}</div>${tpl}
      <h3 class="lbl" style="margin-block:var(--sp-400) var(--sp-150)">Offene Kommentare an dich · 2</h3>${comments}`;
    const d = desk(`<div style="padding:var(--sp-300) var(--sp-400)">${body}</div>` + pin(1, 790, 30) + pin(2, 36, 120) + pin(3, 36, 470), { side: WB.sideHub('').replace('Inhalte · 6', 'Inhalte · 6') });
    const tplTab = desk(`<div style="padding:var(--sp-300) var(--sp-400)">${head()}${tabs('Vorlagen')}<div class="row" style="margin-block-end:var(--sp-150)"><h3 class="lbl grow">In diesem Arbeitsbereich · 3</h3>${btn('In der Verwaltung', 'link')}</div>${grid(5, OWN.map(([k, n, s, a]) => cc(k, n, `${a} · ${s}`, { h: 96 })))}
      <h3 class="lbl" style="margin-block:var(--sp-300) var(--sp-150)">Von Hubtask · 15</h3>${grid(5, SHIPPED.map(([k, n, nw]) => cc(k, n, '', { h: 64, isNew: nw })))}</div>` + pin(4, 36, 120));
    const t = tab(`<div style="padding:var(--sp-300)">${head()}${tabs('Für dich')}<h3 class="lbl" style="margin-block-end:var(--sp-150)">Zuletzt geöffnet</h3>${grid(2, [bcard('retro', 'Retro Sprint 24', 'Produktentwicklung', 38, 'vor 12 Min.', ['AH', 'MY', 'SR']), bcard('flow', 'Anmeldefluss mit Passkey', 'Produktentwicklung', 44, 'gestern', ['JK'])])}
      <div class="row" style="margin-block:var(--sp-300) var(--sp-150)"><h3 class="lbl grow">Mit einer Vorlage beginnen</h3>${btn('Alle 18', 'link')}</div>${grid(4, OWN.concat([['mind', 'Mindmap']]).map(([k, n]) => cc(k, n, '', { h: 60 })))}<h3 class="lbl" style="margin-block:var(--sp-300) var(--sp-150)">Offene Kommentare an dich · 2</h3>${comments}</div>`);
    const m = phone(ptop('', 'Whiteboards', '7 Whiteboards · 2 Kommentare an dich', `${ib('upload', { cls: 'touch' })}`).replace(ib('chevl', { cls: 'touch' }), av('JK')), `<div style="padding:var(--sp-200)" class="col">${tabs('Für dich').replace('margin-block-end:var(--sp-300)', 'margin:0')}
      <h3 class="lbl">Zuletzt geöffnet</h3>${bcard('retro', 'Retro Sprint 24', 'Produktentwicklung', 38, 'vor 12 Min.', ['AH', 'MY', 'SR'], { h: 150 })}${grid(2, [bcard('flow', 'Anmeldefluss', 'Produktentw.', 44, 'gestern', ['JK'], { h: 80 }), bcard('plan', 'Roadmap 2027', 'Produktentw.', 126, '24. Nov.', ['AH'], { h: 80 })])}
      <h3 class="lbl">Offene Kommentare an dich · 2</h3><section class="reg"><div class="row" style="padding:var(--sp-150);gap:var(--sp-150)">${tile('whiteboards')}<div class="col grow" style="gap:0"><span class="small">Sven: „Die flaky Tests …“</span><span class="cap sub">Retro Sprint 24</span></div></div></section></div>
      <span class="btn pri md glow touch" style="position:absolute;right:var(--sp-200);bottom:var(--sp-200);box-shadow:var(--shadow-overlay)">${ic('plus')}Neues Whiteboard</span>`, phoneNav());
    return { d: `<div class="mk">${d}<div style="block-size:var(--sp-400)"></div>${tplTab}</div>`, t, m };
  };
  E.push({ chap: 'manage', id: 'home', title: 'The whiteboards\' home', where: '/whiteboards · Für dich · Vorlagen',
    widths: 'Drawn at 1440, 820 and 390 (the bottom navigation stays on the home; "Neues Whiteboard" floats; Importieren in the top bar).',
    changes: [
      'The head band as in every product, with "Importieren …" beside "Neues Whiteboard"; both open the one sheet of scene empty or the import.',
      '"Für dich · Alle · Vorlagen" stays. Thumbnails are drawn from the boards\' objects (W-7); templates start with the workspace\'s own.',
      'Open comments addressed to the person, each with where it is on the board.',
      'Vorlagen shows the workspace\'s own templates first, then Hubtask\'s fifteen, the new ones marked.'
    ] });
})();
