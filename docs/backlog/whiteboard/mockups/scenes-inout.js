// SPDX-License-Identifier: Apache-2.0
// Scenes of in and out: import, export (concept §7).
(function () {
  'use strict';
  const WB = window.WB;
  const { S, E, ic, tile, htile, av, kbd, btn, ib, pin, loz, chip, desk, tab, phone, ptop, canvas, note, shape, text, frame, pic, conn, clabel, layer, chrome, pane, toast, P, spec, thumb, menu } = WB;
  const L = (inner) => layer(inner, 1400, 900);
  const steps = (on) => `<div class="row" style="gap:var(--sp-100)">${['Quelle', 'Datei', 'Vorschau', 'Fertig'].map((s, k) => `<span class="row small" style="gap:var(--sp-050);${k + 1 === on ? 'font-weight:var(--fw-semibold)' : 'color:var(--text-secondary)'}"><span class="av s" style="${k + 1 < on ? 'background:var(--status-success-surface);color:var(--status-success-text)' : k + 1 === on ? 'background:var(--accent-primary);color:var(--text-inverse)' : ''}">${k + 1 < on ? ic('check', 'xs') : k + 1}</span>${s}</span>${k < 3 ? '<span class="subtle">—</span>' : ''}`).join('')}</div>`;
  const dlg = (body, acts, o = {}) => `<div class="dlg" style="position:relative;inline-size:${o.w || 800}px;margin:${o.m || 'var(--sp-400) auto'}"><div class="dh"><div class="row"><h2 class="grow">${o.title || 'Whiteboard importieren'}</h2>${ib('x')}</div>${steps(o.step)}</div><div class="db">${body}</div><div class="da">${acts}</div></div>`;
  const stage = (inner, h) => `<div style="position:relative;block-size:${h}px;background:var(--bg-scrim);display:flex;align-items:flex-start;justify-content:center">${inner}</div>`;
  const srcTile = (head, sub, way, ok = true) => `<div class="tile-src"><div class="row">${head}</div><span class="cap sub">${sub}</span><div class="way">${ic(ok ? 'arrowr' : 'info', 's')}<span>${way}</span></div></div>`;
  const fmt = (name, ext) => `${htile('file', 'slate')}<span class="semi grow">${name}</span><span class="mono-badge">${ext}</span>`;
  const sources = (cols = 3) => `<div class="col" style="gap:var(--sp-150)">
      <div class="row" style="padding:var(--sp-250);border:var(--bw-thick) dashed var(--border-strong);border-radius:var(--r-lg);background:var(--bg-surface);gap:var(--sp-200)"><span class="tile l" data-p="indigo">${ic('upload')}</span><span class="col grow" style="gap:var(--sp-025)"><span class="semi">Eine Datei hierher ziehen</span><span class="cap sub">Die Art wird am Inhalt erkannt. Bis 64 MB. Bilder und PDFs legt das Board selbst ab.</span></span>${btn('Datei wählen', 'md')}</div>
      <span class="lbl" style="margin-block-start:var(--sp-100)">Dateien, die Hubtask liest</span>
      <div style="display:grid;grid-template-columns:repeat(${cols},minmax(0,1fr));gap:var(--sp-150)">
        ${srcTile(fmt('Hubtask', '.json'), 'Auch das Paket .whiteboard.zip mit seinen Bildern; Version 1 und 2', 'Das gleiche Board')}
        ${srcTile(fmt('Excalidraw', '.excalidraw'), 'Auch aus der Zwischenablage', 'Formen, Text, Pfeile mit ihren Enden, Rahmen, Bilder')}
        ${srcTile(fmt('draw.io', '.drawio · .xml'), 'Gepackt oder nicht', 'Formen, Verbinder mit Beschriftung, eine Seite je Rahmen')}
        ${srcTile(fmt('tldraw', '.tldr'), '', 'Notizen, Formen, Pfeile, Rahmen, Bilder, Striche')}
        ${srcTile(fmt('JSON Canvas', '.canvas'), 'Karten, Gruppen, Kanten', 'Notizen, Rahmen, Verbinder')}
        ${srcTile(fmt('Gliederung', '.opml · .mm'), 'Auch eine Markdown-Liste oder .xmind', 'Ein Baum, nach rechts geordnet')}
      </div>
      <span class="lbl" style="margin-block-start:var(--sp-100)">Aus einem Werkzeug ohne offene Datei</span>
      <div style="display:grid;grid-template-columns:repeat(${Math.min(cols, 3)},minmax(0,1fr));gap:var(--sp-150)">
        ${srcTile(`${htile('frame', 'amber')}<span class="semi">Ein anderes Online-Whiteboard</span>`, 'Dort: Exportieren → PDF, ein Rahmen je Seite', 'Kommt als Bilder in Rahmen. Das Aussehen bleibt, die Objekte sind nicht bearbeitbar.', false)}
        ${srcTile(`${htile('note', 'amber')}<span class="semi">Die Notizen eines Boards</span>`, 'Dort: Notizen als CSV exportieren', 'Kommen als Notizen mit ihren Worten und Farben, im Raster.', false)}
        ${srcTile(`${htile('table', 'green')}<span class="semi">Eine Tabelle</span>`, 'CSV, TSV oder aus der Zwischenablage', 'Kommt als Tabelle, als eine Notiz je Zeile oder als eine Notiz je Zelle, wie du wählst.', false)}
      </div></div>`;
  const reportBlocks = (compact) => `
      <div class="rep t-ok">${ic('check')}<div><b>Übernommen · 44</b><div class="cap sub">18 Formen, 14 Verbinder mit Beschriftung und Spitzen, 9 Texte, 2 Rahmen (einer je Seite), 1 Bild.</div></div></div>
      <div class="rep t-warn">${ic('alert')}<div><b>Angenähert · 5</b><ul><li>3 Formen aus der BPMN-Bibliothek werden Rechtecke; ihr Text bleibt.</li><li>2 Verbinder verlieren ihre Wegpunkte und werden gewinkelt geführt.</li>${compact ? '' : '<li>Die Ebenen „Hintergrund“ und „Notizen“ werden eine Ebene; die Reihenfolge bleibt.</li>'}</ul></div></div>
      <div class="rep t-neu">${ic('erroric')}<div><b>Ausgelassen · 2</b><ul><li>1 Bild verweist auf eine Adresse im Netz; Hubtask ruft sie nicht ab.</li><li>1 Tooltip-Text einer Form hat keinen Platz auf dem Board.</li></ul></div></div>`;
  const flowThumb = `<div class="thumb" style="block-size:240px;border-radius:var(--r-md);border:var(--bw-hairline) solid var(--border-subtle)">${[[8, 8, 46, 80], [52, 8, 46, 80]].map(([x, y, w, h]) => `<s style="left:${x}%;top:${y}%;inline-size:${w - 4}%;block-size:${h}%"></s>`).join('')}${[[14, 16, 24, 9], [14, 34, 24, 9], [12, 52, 28, 13], [14, 72, 24, 9], [60, 16, 30, 9], [60, 34, 30, 9], [60, 52, 30, 9], [66, 72, 18, 9]].map(([x, y, w, h], k) => `<i class="${k === 4 ? '' : 'sh'}" ${k === 4 ? 'data-p="blue"' : ''} style="left:${x}%;top:${y}%;inline-size:${w}%;block-size:${h}%"></i>`).join('')}<span class="cap sub" style="position:absolute;left:var(--sp-100);bottom:var(--sp-050)">Seite 1 · Ablauf &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp; Seite 2 · Fehlerfälle</span></div>`;
  const counts = `<div class="row wrap" style="gap:var(--sp-050)">${[['shape', '18 Formen'], ['conn', '14 Verbinder'], ['text', '9 Texte'], ['frame', '2 Rahmen'], ['image', '1 Bild']].map(([i, t]) => chip(t, i)).join('')}</div>`;
  const where = `<div class="col" style="gap:var(--sp-050)"><span class="cap semi sub">Wohin</span><span class="seg"><span class="on">Ein neues Whiteboard</span><span>Auf dieses Whiteboard</span></span><span class="cap subtle">Im Hub Produktentwicklung, benannt „Anmeldefluss“</span></div>`;
  const preview = (compact) => `<div style="display:grid;grid-template-columns:${compact ? 'minmax(0,1fr)' : 'minmax(0,1fr) minmax(0,1.1fr)'};gap:var(--sp-300)"><div class="col" style="gap:var(--sp-150)">${flowThumb}${counts}${where}</div><div class="col" style="gap:var(--sp-100)">${reportBlocks(compact)}</div></div>`;
  const recognised = `<div class="row" style="padding:var(--sp-200);border:var(--bw-hairline) solid var(--border-subtle);border-radius:var(--r-lg);background:var(--bg-surface);gap:var(--sp-200)">${htile('file', 'slate', 'l')}
      <span class="col grow" style="gap:var(--sp-050)"><span class="semi">Anmeldefluss.drawio</span><span class="cap sub">1,2 MB · gepackt · 2 Seiten</span></span>${loz('Am Inhalt erkannt: draw.io', 'ok', 'check')}${ib('x')}</div>
      <div class="row cap sub" style="gap:var(--sp-100)"><span class="bar" style="max-inline-size:200px"><i style="inline-size:100%"></i></span>Gelesen · 44 Objekte gefunden</div>`;

  S.import = () => {
    const board = desk(canvas('', ''), {}).replace('<main class="mk-main">', '<main class="mk-main">');
    const s1 = stage(dlg(sources(3), `${btn('Abbrechen', 'sub md')}${btn('Weiter', 'pri md')}`, { step: 1 }), 900);
    const s2 = stage(dlg(recognised, `${btn('Zurück', 'sub md')}${btn('Vorschau zeigen', 'pri md')}`, { step: 2 }), 330);
    const s3 = stage(dlg(preview(false), `<span class="cap sub grow">Nichts ist angelegt, bis du übernimmst.</span>${btn('Zurück', 'sub md')}${btn('44 Objekte übernehmen', 'pri md')}`, { step: 3 }), 640);
    const imported = frame(60, 110, 420, 520, 'Seite 1 · Ablauf') + frame(520, 110, 420, 520, 'Seite 2 · Fehlerfälle') +
      [['terminal', 'Start', 210, 140], ['process', 'Passkey anbieten', 200, 220], ['decision', 'Gerät bekannt?', 190, 310], ['process', 'Anmelden', 200, 440], ['terminal', 'Fertig', 210, 550]].map(([k, t, x, y]) => shape(x, y, k === 'decision' ? 150 : 130, k === 'decision' ? 90 : k === 'terminal' ? 40 : 52, k, t, { fill: k === 'decision' ? 'amber' : 'paper' })).join('') +
      [['process', 'Passkey abgelehnt', 650, 160], ['rect', 'Prozess (BPMN)', 650, 260], ['process', 'Passwort anbieten', 650, 360], ['rect', 'Hilfe anzeigen', 650, 460]].map(([k, t, x, y], i) => shape(x, y, 150, 52, k, t, { fill: i === 1 || i === 3 ? 'paper' : 'blue' })).join('') +
      L(WB.conn({ pts: [[275, 180], [275, 218]] }) + WB.conn({ pts: [[275, 272], [275, 308]] }) + WB.conn({ pts: [[275, 400], [275, 438]] }) + WB.conn({ pts: [[275, 492], [275, 548]] }) + WB.conn({ pts: [[340, 355], [400, 355], [400, 186], [648, 186]], end: 'triangle' }) + WB.conn({ pts: [[725, 212], [725, 258]] }) + WB.conn({ pts: [[725, 312], [725, 358]] }) + WB.conn({ pts: [[725, 412], [725, 458]] })) + clabel('nein', 400, 260);
    const repPane = pane('Import · Anmeldefluss.drawio', `<span class="cap sub">Heute 10:42 von dir · 44 Objekte auf das neue Whiteboard</span>${reportBlocks(false)}`, { icon: 'upload', foot: `${btn('Rückgängig', 'sub', 'undo')}${btn('Schließen', '')}` });
    const s4 = desk(canvas(imported, WB.chrome({ title: { title: 'Anmeldefluss' }, right: { people: ['JK'] } }) + repPane + toast(390, 700, '44 Objekte übernommen.', { tone: 'ok', icon: 'check', act: 'Rückgängig' }), { x: -10, y: 40, z: 1 }), { cur: 'Anmeldefluss', side: WB.sideHub('Anmeldefluss', []).replace('Anmeldefluss mit Passkey', 'Anmeldefluss mit Passkey').replace('Inhalte · 6', 'Inhalte · 7') });
    const refuse = stage(`<div class="dlg" style="position:relative;inline-size:560px;margin:var(--sp-400) auto"><div class="dh"><h2>Diese Datei ist zu groß für ein Whiteboard</h2></div><div class="db"><div class="bnr t-bad">${ic('erroric')}<span><b>7.412 Objekte</b> sind in „Roadmap-2026.excalidraw“. Ein Whiteboard hält 5.000. Nichts wurde übernommen.</span></div><span class="small sub">Teile die Zeichnung in zwei Dateien und importiere jede auf ein eigenes Whiteboard. Es wird nichts abgeschnitten.</span></div><div class="da">${btn('Andere Datei', 'sub md')}${btn('Schließen', 'pri md')}</div></div>`, 300);
    const lab = (n, t) => `<div class="pcap" style="padding:var(--sp-300) var(--sp-400) var(--sp-100);display:flex;gap:var(--sp-100);align-items:baseline;font-family:var(--font-mono);font-size:var(--fs-075);color:var(--text-secondary)"><span class="pin" style="position:static">${n}</span><b style="font-family:var(--font-ui);font-size:var(--fs-090);color:var(--text-primary)">${t}</b></div>`;
    const d = `<div class="mk" style="background:var(--bg-canvas)">${lab(1, 'Step 1 — where does the board come from?')}${s1}${lab(2, 'Step 2 — the file, recognised from its content')}${s2}${lab(3, 'Step 3 — the preview: counts by kind and the three-part report')}${s3}${lab(4, 'Step 4 — done: the board opens fitted, the report stays in the pane')}${s4}${lab(5, 'A file holding more than a board holds: nothing is cut, the import stops')}${refuse}</div>`;
    const t = tab(`<div class="cv plain" style="block-size:1132px;background:var(--bg-raised)"><div style="padding:var(--sp-300)"><div class="row"><h2 class="h grow" style="font-family:var(--font-display);font-size:var(--fs-400)">Whiteboard importieren</h2>${ib('x')}</div><div style="margin-block:var(--sp-150) var(--sp-300)">${steps(3)}</div>${preview(true)}</div>
      <div class="row" style="position:absolute;inset-inline:0;inset-block-end:0;padding:var(--sp-200) var(--sp-300);border-block-start:var(--bw-hairline) solid var(--border-subtle);justify-content:flex-end;gap:var(--sp-150)">${btn('Zurück', 'sub md')}${btn('44 Objekte übernehmen', 'pri md')}</div>${pin(1, 8, 8)}</div>`);
    const m = phone(`<header class="mk-ptop">${ib('x', { cls: 'touch' })}<span class="t"><b>Whiteboard importieren</b><small>Schritt 1 von 4 · Quelle</small></span></header>`, `<div style="padding:var(--sp-200);block-size:100%;overflow:hidden;background:var(--bg-raised)">${sources(1).replace(/<div class="tile-src">/g, '<div class="tile-src" style="padding:var(--sp-150)">')}</div>${pin(2, 4, 4)}`);
    return { d, t, m };
  };
  E.push({ chap: 'inout', id: 'import', title: 'Bring a board in', where: 'Einfügen → Importieren … · a draw.io file · the report · the refusal',
    widths: 'Drawn at 1440 (all four steps and the refusal), 820 (the preview as a full-screen dialog, since a large dialog goes full screen below medium) and 390 (the sources, one per row, as a full screen).',
    changes: [
      'Step 1 asks where the board comes from: a file dropped or chosen, up to the installation\'s upload limit (64 MB as it ships; the dialog shows the limit the installation answers), the formats Hubtask reads — its own as .json and as the package .whiteboard.zip (named only where the format carries the name, engineering-guidelines §2 item 17), and honest tiles for tools without an open file: "Dort: Exportieren → PDF … Kommt als Bilder in Rahmen", "Notizen als CSV … Kommen als Notizen", a table, which comes as a table, one note per row or one note per cell. Pictures and a PDF chosen here leave the dialog for the board\'s own placing (scene media).',
      'Step 2: the file is recognised from its content, not its name, and read; the number of objects found is said.',
      'Step 3: the preview drawn small, the counts by kind, the choice where the kind asks one (a new board or this board), and the report in three parts with real sentences — Übernommen, Angenähert, Ausgelassen (W-13). Nothing is made before "44 Objekte übernehmen".',
      'Step 4: the new board opens fitted to what came in; the report stays in the pane until closed, with Rückgängig. A toast confirms with Rückgängig (G5).',
      'A file with more objects than a board holds is refused with its number and what to do; nothing is cut (W-8).'
    ] });

  S.export = () => {
    const opt = (label, html) => `<div class="col" style="gap:var(--sp-050)"><span class="cap semi sub">${label}</span>${html}</div>`;
    const choice = (rows, on) => `<div class="col" style="gap:var(--sp-025)">${rows.map(([i, t, s], k) => `<div class="row" style="padding:var(--sp-050) var(--sp-100);border-radius:var(--r-md);${k === on ? 'background:var(--accent-primary-subtle);box-shadow:inset 0 0 0 var(--bw-hairline) var(--accent-primary)' : ''}"><span class="radio ${k === on ? 'on' : ''}"></span>${ic(i, 's')}<span class="col grow" style="gap:0"><span class="small med">${t}</span>${s ? `<span class="cap sub">${s}</span>` : ''}</span></div>`).join('')}</div>`;
    const body = `<div class="bnr t-warn">${ic('alert')}<span class="small"><b>1 Bild konnte nicht mitgenommen werden:</b> Wireframe-Login.png. An seiner Stelle stehen sein Platz und sein Name.</span></div>
      ${opt('Was', `<span class="fld">${ic('frame', 's')}<span class="grow">Jeder Rahmen · 4</span>${ic('chevd', 's')}</span>`)}
      ${opt('Format', choice([['fileimg', 'PNG', 'Bild'], ['code', 'SVG', 'Trägt das Board und lässt sich wieder importieren'], ['file', 'PDF', ''], ['download', 'Hubtask-Paket · .whiteboard.zip', 'Mit allen Bildern, für einen anderen Arbeitsbereich'], ['csv', 'Notizen als CSV', 'Worte, Farbe, Rahmen']], 2))}
      <span class="cap sub">Jeder Rahmen wird eine Seite des PDF, in der Reihenfolge des Bereichs Rahmen.</span>
      <div class="row" style="gap:var(--sp-200)">${opt('Maßstab', '<span class="seg"><span>1×</span><span class="on">2×</span><span>4×</span></span>')}${opt('Hintergrund', '<span class="seg"><span class="on">Hell</span><span>Dunkel</span><span>Keiner</span></span>')}</div>`;
    const d = desk(canvas(WB.teamBoard({ pins: false, cursors: false }), chrome({ title: { menuOpen: 1 } }) + pane('Exportieren', body, { icon: 'download', foot: `${btn('Als Bild kopieren', '', 'copy')}${btn('PDF exportieren', 'pri', 'download')}` }) +
      menu(270, 50, [{ i: 'grid', t: 'Fläche', on: 1, end: ic('check', 's') }, { i: 'list', t: 'Liste' }, 'sep', { i: 'users', t: 'Wer kann das sehen' }, 'sep', { i: 'download', t: 'Exportieren …', hov: 1 }, { i: 'template', t: 'Als Vorlage speichern' }], { w: 260 }) +
      pin(1, 538, 54) + pin(2, 786, 140) + pin(3, 786, 228) + pin(4, 786, 296) + pin(5, 786, 590) + pin(6, 786, 770)));
    return { d };
  };
  E.push({ chap: 'inout', id: 'export', title: 'Take a board out', where: 'The board\'s menu → Exportieren … · PDF, one page per frame, after an export with one unreadable picture',
    widths: 'Drawn at 1440. At 820 the pane is the same. A phone offers no export (work-surface §7, concept §6.10).',
    changes: [
      'The board\'s menu, the last part of the top-left island: Fläche · Liste (the view, as a pair), "Wer kann das sehen", Exportieren …, and "Als Vorlage speichern" for whoever may shape the workspace (the person here may). Export has no key.',
      'The message after the export names the picture that could not be read and says what stands in its place — never a silent hole (#1921, W-8).',
      'What: the whole board, the chosen frame, the selection, or every frame.',
      'Format: PNG, SVG (it carries the board and can be read back), PDF, the package .whiteboard.zip with its pictures, the notes as CSV with three columns — words, colour, frame (no author: the saved board stores none).',
      'With "Jeder Rahmen" a PDF has one page per frame; scale 1×, 2× or 4×; a light, a dark or no background.',
      '"Als Bild kopieren" puts the picture on the clipboard; the primary act names the format.'
    ] });
})();
