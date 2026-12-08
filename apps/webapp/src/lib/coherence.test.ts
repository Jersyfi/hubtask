// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The work surface's coherence across products (work-surface concept §4, §7): one control, one
// look and one behaviour wherever it stands. Read from the source, so every screen is held whether
// a walk opens it or not.

import assert from 'node:assert/strict';
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { parse } from 'svelte/compiler';

const srcDir = fileURLToPath(new URL('../', import.meta.url));

function svelteFiles(dir = srcDir): string[] {
  const found: string[] = [];
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) found.push(...svelteFiles(path));
    else if (name.endsWith('.svelte')) found.push(path);
  }
  return found;
}

const sources = svelteFiles().map((path) => ({ path: path.slice(srcDir.length), text: readFileSync(path, 'utf8') }));

/** Every component tag of this name in the source, from `<Name` to its closing `>`, braces counted. */
function tagsOf(text: string, name: string): string[] {
  const tags: string[] = [];
  const pattern = new RegExp(`<${name}\\b`, 'gu');
  for (const match of text.matchAll(pattern)) {
    let depth = 0;
    for (let i = match.index; i < text.length; i += 1) {
      const ch = text[i];
      if (ch === '{') depth += 1;
      else if (ch === '}') depth -= 1;
      else if (ch === '>' && depth === 0) { tags.push(text.slice(match.index, i + 1)); break; }
    }
  }
  return tags;
}

test('a pressed toggle never turns primary: the pressed look is the design system’s (WB-2)', () => {
  const offenders: string[] = [];
  for (const { path, text } of sources) {
    for (const tag of [...tagsOf(text, 'Button'), ...tagsOf(text, 'IconButton')]) {
      if (/aria-pressed=/u.test(tag) && /tone=\{[^}]*'primary'/u.test(tag)) offenders.push(`${path}: ${tag.slice(0, 80)}`);
    }
  }
  assert.deepEqual(offenders, []);
});

test('no screen paints a design-system button with a tone of its own', () => {
  const offenders = sources.filter(({ text }) => /:global\(\[data-bar='task'\]\[data-tone=/u.test(text)).map(({ path }) => path);
  assert.deepEqual(offenders, []);
});

test('the application names the sheet a menu becomes on a phone, and only the navigation keeps its menus anchored', () => {
  const app = sources.find(({ path }) => path === 'App.svelte');
  assert.match(app?.text ?? '', /setCloseLabel\(t\('app\.sheet_close'\)\)/u);
  const anchored = sources.filter(({ text }) => /<Menu isAnchored/u.test(text)).map(({ path }) => path);
  for (const path of anchored) assert.match(path, /^lib\/frame\//u, `${path} keeps a menu at its trigger outside the navigation`);
});

/** The dialogs in a file: their opening tag and their body up to the closing tag. */
function dialogsOf(text: string): { tag: string; body: string }[] {
  return tagsOf(text, 'Dialog').map((tag) => {
    const start = text.indexOf(tag) + tag.length;
    return { tag, body: text.slice(start, text.indexOf('</Dialog>', start)) };
  });
}

test('the products’ dialogs hand their one primary to the dialog and keep no submit in their body (D-2)', () => {
  const files = [
    'views/GoalsView.svelte', 'views/TimeView.svelte', 'views/DashboardView.svelte', 'views/PagesView.svelte',
    'lib/entries/DuplicateDialog.svelte',
  ];
  for (const file of files) {
    const text = sources.find(({ path }) => path === file)?.text ?? '';
    for (const { tag, body } of dialogsOf(text)) {
      const inBody = body.split('{#snippet actions()}')[0] ?? '';
      const submits = tagsOf(inBody, 'Button').filter((button) => !/size="sm"/u.test(button) && (!/tone=/u.test(button) || /tone="(primary|danger)"/u.test(button)));
      if (submits.length > 0) assert.match(tag, /primary=\{/u, `${file}: ${tag.slice(0, 60)} keeps its submit in the body`);
      assert.doesNotMatch(body, /<Button tone="subtle"[^>]*>\{t\('app\.(pages|links|workspace)\.cancel'\)\}/u, `${file}: a cancel is subtle`);
    }
  }
});

test('a read-only dialog has no primary: the workflow’s picture closes by its ✕', () => {
  const text = sources.find(({ path }) => path === 'lib/entries/EntryStatus.svelte')?.text ?? '';
  const picture = dialogsOf(text).find(({ tag }) => tag.includes('app.workflows.picture'));
  assert.ok(picture);
  assert.doesNotMatch(picture.body, /tone="primary"/u);
});

test('the date, person and labels pickers open from the ⋯ as the rail opens them: a popover, a sheet on a phone (D-3)', () => {
  const text = sources.find(({ path }) => path === 'lib/entries/EntryActions.svelte')?.text ?? '';
  assert.match(text, /<Popover label=\{title\} bind:isOpen=\{isPickerOpen\} at=\{door\}/u);
  assert.doesNotMatch(text, /<Dialog size="m" isOpen=\{true\} title=\{t\('app\.(due\.title|people\.assignee|entry_menu\.labels)'\)/u);
  assert.match(text, /title=\{t\('app\.entry_menu\.move_title'/u);
});

test('the board’s start is the ladder’s dialog, not a panel of its own (D-4)', () => {
  // The new board's sheet (`specification-client.md` §12.1) is the start, drawn over a board just made.
  const text = sources.find(({ path }) => path === 'lib/whiteboards/chrome/NewBoard.svelte')?.text ?? '';
  assert.doesNotMatch(text, /role="dialog"/u);
  assert.match(text, /<Dialog size="l" bind:isOpen title=\{t\('app\.whiteboards\.begin_title'\)\}/u);
  assert.match(sources.find(({ path }) => path === 'lib/whiteboards/chrome/FirstUse.svelte')?.text ?? '', /<NewBoard /u);
});

test('a row’s and a card’s state chip follow its entry type’s own level, as the server answers it per type (L-5)', () => {
  const view = sources.find(({ path }) => path === 'views/ContainerView.svelte')?.text ?? '';
  // From the collection's own read: the replica's record carries no level (it drew Keine Spalte).
  assert.match(view, /typeLevelIn\(workflows\.list, container\.id, container\.parent_id \?\? undefined, stateModes, stateMode, entryType, isOnBoardLevel\)/u);
  assert.match(view, /containers\.levelOf\(wanted, \(level, byType\) => \{/u);
  assert.equal((view.match(/\{levelOfType\}/gu) ?? []).length, 2, 'the list and the board both receive it');
  const list = sources.find(({ path }) => path === 'lib/entries/EntryList.svelte')?.text ?? '';
  assert.match(list, /return own \? \{ mode: own\.mode, shape: own\.workflow \} : \{ mode: stateMode, shape: workflow \};/u);
  const board = sources.find(({ path }) => path === 'lib/entries/Board.svelte')?.text ?? '';
  assert.match(board, /chipOf\(own\?\.mode \?\? level, card/u);
});

test('the reader’s own acts in the hub’s activity are sentences of their own, one for every verb (V-1)', () => {
  const de = JSON.parse(readFileSync(new URL('../../../../locales/de.json', import.meta.url), 'utf8')) as Record<string, string>;
  const verbs = Object.keys(de).filter((key) => key.startsWith('app.hub_overview.did_')).map((key) => key.slice('app.hub_overview.did_'.length));
  for (const verb of verbs) assert.match(de[`app.hub_overview.you_did_${verb}`] ?? '', /^Du hast /u, verb);
});

test('the products are named as the navigation names them, and the app says du (V-2, V-4)', () => {
  const de = JSON.parse(readFileSync(new URL('../../../../locales/de.json', import.meta.url), 'utf8')) as Record<string, string>;
  assert.equal(de['app.products.service_desk.name'], de['app.nav.desk']);
  assert.equal(de['app.products.planning.name'], de['app.nav.plans']);
  // Formal address: an imperative with "Sie" or a "Sie" before a verb of the reader. The
  // inventory's screens are their own family's (concept §6.10) and are swept there.
  const formal = /\b(Wählen|Geben|Nennen|Bitten|Prüfen|Versuchen|Kopieren|Planen|Verschieben|Halten|Legen|Fügen|Haken|Übernehmen|Erfassen|Holen) Sie\b|\b(mit|als) Ihnen\b|\bSie (haben|dürfen)\b/u;
  const offenders = Object.entries(de).filter(([key, text]) => key.startsWith('app.') && !key.startsWith('app.assets.') && !key.startsWith('app.cmdb_admin.') && formal.test(text));
  assert.deepEqual(offenders.map(([key]) => key), []);
});

test('every list keeps its column head; a field without a column goes to the meta line under the title (L-1, §7)', () => {
  const list = sources.find(({ path }) => path === 'lib/entries/EntryList.svelte')?.text ?? '';
  assert.match(list, /const columnFields = \$derived\(hasColumns \? cellFields\.slice\(0, fitCount\) : cellFields\);/u);
  assert.match(list, /<span class="meta-line">\{#each metaFields as field \(field\)\}/u);
  assert.match(list, /\.fields-head \.cell\[data-overflow\] \{ position: absolute; inset-inline-start: 0; visibility: hidden; \}/u);
  // The type is a column under its head, not a mark beside the title outside every column.
  assert.match(list, /showsTypes && !root && !fields\.includes\('type'\) \? \['type' as const\]/u);
});

test('a list row\'s labels carry no ✕ and its type one look: a mark and a word (L-1, L-2)', () => {
  const list = sources.find(({ path }) => path === 'lib/entries/EntryList.svelte')?.text ?? '';
  const values = list.slice(list.indexOf('{#snippet fieldValue'), list.indexOf('{/snippet}', list.indexOf('{#snippet fieldValue')));
  assert.doesNotMatch(values, /onRemove=/u);
  assert.match(values, /<span class="type-word" data-entry-type=\{type\.key\}><Icon name=\{iconOf\(type\)\} size="sm" \/>\{typeWord\(type, row\.item\.level\)\}<\/span>/u);
  // A desk's list names its columns as its queue does (§6.2).
  assert.match(list, /requester: 'app\.desk_queues\.col_requester', people: 'app\.desk_queues\.col_assignee'/u);
});

test('every list\'s row on a phone is the stacked row: title, meta line, no grip (L-3, §7)', () => {
  const list = sources.find(({ path }) => path === 'lib/entries/EntryList.svelte')?.text ?? '';
  assert.match(list, /const isPhoneRow = \$derived\(viewport\.isCompact && !root\);/u);
  assert.match(list, /trailing=\{isPhoneRow \? phoneEnd : isChecklistRow \? checklistEnd : rowEnd\}/u);
  // An entry's parts on a phone are its checklist, one line each (#s7).
  assert.match(list, /const isChecklistRow = \$derived\(viewport\.isCompact && root !== undefined\);/u);
  assert.match(list, /!isArranged && !isPhoneRow && \(!isSimple/u, 'no grip on a phone row');
});

test('a collection\'s foot add says where it adds, as every group\'s does (L-6, §8)', () => {
  const list = sources.find(({ path }) => path === 'lib/entries/EntryList.svelte')?.text ?? '';
  assert.match(list, /<AddRow label=\{root \? control\.label : footAddLabel\}/u);
  assert.match(list, /t\('app\.entries\.add_named_in', \{ name, group \}\) : t\('app\.entries\.add_in', \{ group \}\)/u);
  // The empty collection's add and a board column's say it the same way (L-6).
  assert.match(list, /data-opener="add-entry" onclick=\{\(\) => startFootAdding\(control\.type\)\}>\{root \? control\.label : footAddLabel\}<\/Button>/u);
  const board = sources.find(({ path }) => path === 'lib/entries/Board.svelte')?.text ?? '';
  assert.match(board, /<AddRow label=\{t\('app\.entries\.add_in', \{ group: bucket\?\.name \?\? noColumnName \}\)\}/u);
});

test('a release has the one head every object has: its state a status button, publishing the primary (H-1, WB-1)', () => {
  const view = sources.find(({ path }) => path === 'views/ReleaseView.svelte')?.text ?? '';
  assert.match(view, /<ObjectHead isCompact hasActsOnPhone\s+objectKey=\{\{ label: t\('app\.releases\.release'\), icon: 'tag', product: 'plans' \}\}/u);
  assert.match(view, /next=\{mayChange \? \{ label: t\('app\.releases\.publish'\), icon: 'send', onclick: startPublish \} : undefined\}/u);
  assert.match(view, /<StatusButton\s+current=\{\{ id: lozenge, label: stateWord, category: 'todo' \}\}/u);
  assert.doesNotMatch(view, /class="card-head"/u);
});

test('the agents\' home opens with its product band and figures line, as every product home does (H-3, WB-5)', () => {
  const view = sources.find(({ path }) => path === 'views/AgentsView.svelte')?.text ?? '';
  assert.match(view, /<ProductBand product="agents" icon="zap" name=\{title\}/u);
  assert.match(view, /figures=\{figureParts\} \/>/u);
  assert.match(view, /<ListPage \{head\} top=\{isProductHome \? band : undefined\}/u);
});

test('every tab of the goals\' home starts with its figures, the portfolios\' too, and Insight\'s dashboards (H-4, WB-5)', () => {
  const view = sources.find(({ path }) => path === 'views/GoalsView.svelte')?.text ?? '';
  assert.match(view, /current === 'portfolios' \? \(portfolioList \? \[t\('app\.goals\.figure_portfolios'/u);
  const insight = sources.find(({ path }) => path === 'views/InsightView.svelte')?.text ?? '';
  assert.match(insight, /dashboardList\s*\? \[t\('app\.goals\.figure_dashboards'/u);
});

test('the portal\'s titles take the two sizes every head has: a page head\'s and a band\'s (H-5)', () => {
  const article = sources.find(({ path }) => path === 'views/PortalArticleView.svelte')?.text ?? '';
  assert.match(article, /\.title \{ margin: 0; font-size: var\(--fs-600\);/u);
  const home = sources.find(({ path }) => path === 'views/PortalView.svelte')?.text ?? '';
  assert.match(home, /\.greeting \{ margin: 0; font-size: var\(--fs-450\);/u);
  assert.doesNotMatch(home + article, /font-size: var\(--fs-(400|500)\); font-weight: var\(--fw-bold\)/u);
});

test('an agent\'s empty parts are one line each; a goal\'s and a portfolio\'s heads are the entry\'s (H-6, H-7)', () => {
  const agent = sources.find(({ path }) => path === 'views/AgentView.svelte')?.text ?? '';
  for (const part of ['ledger', 'jobs', 'cases', 'runs']) assert.match(agent, new RegExp(`emptyOf\\(${part}\\.state as never, 'app\\.agents\\.${part}_empty'\\)`, 'u'));
  for (const view of ['views/GoalView.svelte', 'views/PortfolioView.svelte']) {
    const text = sources.find(({ path }) => path === view)?.text ?? '';
    assert.match(text, /\.heading \{ margin: 0; font-family: var\(--font-display\); font-size: var\(--fs-200\); font-weight: var\(--fw-semibold\);/u, view);
  }
});

// N15: an entry linked to a goal shows its real status - *In Arbeit*, not *Offen* - as a release does.
test('a goal\'s linked entries show their status as the workflow names it (N15)', () => {
  const goal = sources.find(({ path }) => path === 'views/GoalView.svelte')?.text ?? '';
  assert.match(goal, /\{@const state = referenceState\(\{ completed: entry\.completed, status_name: entry\.status_name, status_category: entry\.status_category \}, t\)\}<StateLozenge size="sm" vocabulary="category" state=\{state\.state\} label=\{state\.label\} \/>/u);
});

// N37: the agents band counts in the words the cards say - Live, Freigegeben, Entwurf.
test('the agents band counts by the cards\' own states (N37)', () => {
  const view = sources.find(({ path }) => path === 'views/AgentsView.svelte')?.text ?? '';
  assert.match(view, /\.\.\.\(approved > 0 \? \[t\('app\.agents\.figure_approved', \{ count: String\(approved\) \}\)\] : \[\]\)/u);
});

// W-3: a line chart stands a step below its widget's head, its top line not flush against it.
test('a line chart keeps its inner space under the widget head (W-3)', () => {
  const chart = sources.find(({ path }) => path === 'lib/goals/WidgetChart.svelte')?.text ?? '';
  assert.match(chart, /\.plot\[data-chart='LINE'\] \{ padding-block-start: var\(--sp-200\); \}/u);
});

test('a page says nothing before its first sentence: no published hint, the live line under the text (M-2, §2.1)', () => {
  const view = sources.find(({ path }) => path === 'views/PagesView.svelte')?.text ?? '';
  assert.doesNotMatch(view, /app\.pages\.published_hint/u);
  const editor = sources.find(({ path }) => path === 'lib/pages/PageEditor.svelte')?.text ?? '';
  assert.ok(editor.indexOf('<p class="status" aria-live="polite">') > editor.indexOf('<div class="editor page-text" bind:this={host}></div>'), 'the live line stands under the text');
});

test('a chosen segment or chip never takes the primary\'s fill: one segmented look, one chip tint (T-2)', () => {
  for (const { path, text } of sources) {
    const style = text.slice(text.indexOf('<style'));
    assert.doesNotMatch(style, /\[aria-(pressed|checked)='true'\][^{]*\{[^}]*background: var\(--accent-primary\);/u, path);
  }
});

test('a new page has one primary, its Veröffentlichen: a template\'s preview offers its use as a secondary (B-1)', () => {
  const preview = sources.find(({ path }) => path === 'lib/pages/PageStartPreview.svelte')?.text ?? '';
  assert.match(preview, /<Button size="sm" tone="secondary" \{isBusy\} data-page-start-use/u);
});

test('every small control listed reaches a thumb\'s target on a phone (P-2, §7)', () => {
  const grows = (path: string, selector: string) => {
    const text = sources.find((each) => each.path === path)?.text ?? '';
    const media = text.slice(text.lastIndexOf('@media (pointer: coarse), (width < '));
    assert.ok(media.includes(`${selector}::after { content: ''; position: absolute; inset-block: min(0%, calc((100% - var(--layout-target)) / 2))`), `${path} ${selector}`);
  };
  grows('lib/entries/StateChip.svelte', 'button.chip');
  grows('lib/assets/RegisterPanel.svelte', '.object');
  grows('lib/planning/PointsChip.svelte', 'button.chip');
  grows('lib/workspace/PlacePeople.svelte', '.members');
  grows('lib/entries/EntryList.svelte', '.group-head .twist');
  grows('views/DashboardView.svelte', '.corner');
  const calendar = sources.find((each) => each.path === 'lib/entries/CalendarView.svelte')?.text ?? '';
  assert.match(calendar, /\.entry \{ display: flex; align-items: center; min-block-size: var\(--layout-target\); \}/u);
});

test('a switched-off product is its start page: its glyph, its name, its sentence, the switch, cards in a row (E-1, E-2, E-3)', () => {
  const off = sources.find(({ path }) => path === 'lib/frame/ModuleOff.svelte')?.text ?? '';
  const [hero] = tagsOf(off, 'EmptyState').filter((tag) => tag.includes('isHome'));
  assert.ok(hero, 'the product form of the empty state');
  assert.match(hero, /icon=\{row\?\.icon/u, 'the product\'s own glyph');
  assert.match(hero, /title=\{name\}/u, 'the product\'s name as the title');
  assert.match(off, /<TemplateCards templates=\{cards\} shape="row"/u);
  // Time offers its three ways to record (shared with its start page while on), goals and time a
  // side way beside the switch.
  assert.match(off, /module === 'TIME' \? timeWays\(starts\.cards/u);
  const time = sources.find(({ path }) => path === 'views/TimeView.svelte')?.text ?? '';
  assert.match(time, /timeWays\(starts\.cards/u, 'time\'s start page draws other cards');
  assert.doesNotMatch(off, /GOALS: \{ code: 'app\.goals\.empty_side_dashboard'/u, 'the dashboards are Insight\'s, not a way of Goals\' start');
  const cards = sources.find(({ path }) => path === 'lib/product/TemplateCards.svelte')?.text ?? '';
  assert.match(cards, /\.cards\[data-shape='row'\] \{ grid-template-columns: repeat\(var\(--cards\), minmax\(0, 1fr\)\); \}/u);
});

test('an empty collection starts from a template first and adds an entry beside it (E-4)', () => {
  const list = sources.find(({ path }) => path === 'lib/entries/EntryList.svelte')?.text ?? '';
  assert.match(list, /\{#if isTemplateFirst\}<Button tone="primary" icon="copy" onclick=\{ontemplate\}>/u);
  assert.match(list, /<Button tone=\{isTemplateFirst \? 'secondary' : 'primary'\} icon="plus" data-opener="add-entry"/u);
});

test('a list grouped by status heads each group with the queue\'s badge and no chip per top row (L-2)', () => {
  const list = sources.find(({ path }) => path === 'lib/entries/EntryList.svelte')?.text ?? '';
  assert.match(list, /\{#if badge\}<StateLozenge label=\{name\} tone=\{badge\} \/>/u);
  assert.match(list, /const rowChipOf = \(row: Row\) => \(isByStatus && row\.depth === 0 \? undefined : chipFor\(row\.item\)\);/u);
  assert.match(list, /\.group-head \{ min-block-size: var\(--layout-target\); padding-block: 0; \}/u, 'the head is the toggle\'s press tall, so the press stays off the next row (P-2)');
});

test('an object\'s title is set as a page head\'s: one face, one size, one weight (H-5)', () => {
  const kit = fileURLToPath(new URL('../../../../packages/design-system/src/', import.meta.url));
  const titleOf = (file: string) => {
    const css = readFileSync(join(kit, file), 'utf8');
    const rule = /\n {2}\.title \{([^}]*)\}/u.exec(css)?.[1] ?? '';
    return ['font-family', 'font-size', 'font-weight'].map((property) => new RegExp(`${property}: ([^;]+);`, 'u').exec(rule)?.[1]);
  };
  const page = titleOf('PageHeader.svelte');
  assert.deepEqual(page, ['var(--font-display)', 'var(--fs-450)', 'var(--fw-bold)']);
  assert.deepEqual(titleOf('ObjectHead.svelte'), page, 'an object head sets its title its own way');
});

test('a link a component leaves unstyled takes the design system\'s link style, underlined in running text only (C-1)', () => {
  const css = readFileSync(join(srcDir, 'app.css'), 'utf8');
  assert.match(css, /:where\(a:any-link\) \{\s*color: var\(--text-brand\);\s*text-decoration: none;/u, 'an unstyled link keeps the browser\'s underline');
  assert.match(css, /:where\(a:any-link:hover\),\s*:where\(p, blockquote\) :where\(a:any-link\) \{\s*text-decoration: underline;/u, 'a link in a sentence lost its line');
});

test('the widget library names its preview\'s statuses, read while it is open and named once the names arrive (C-2)', () => {
  const view = sources.find(({ path }) => path === 'views/DashboardView.svelte')?.text ?? '';
  assert.match(view, /const previewRows = \$derived<FigureRow\[\]>\(figureRows\(previewCounts, \{ group: \(value\) => groupName\('status', value\)/u, 'the preview is named once, as read');
  assert.match(view, /statuses: [^\n]*\|\| isLibraryOpen \|\| \(draftWidget !== undefined && aggregateOf\(draftWidget\)\?\.group_by === 'status'\)/u, 'the statuses are not read for the library or the editor');
});

test('a split button\'s caret is named one way: more ways to its own act (V-6)', () => {
  for (const path of ['views/ProductHomeView.svelte', 'lib/servicedesk/DeskHome.svelte', 'views/HubDeskView.svelte', 'views/AgentsView.svelte', 'views/ContentsView.svelte']) {
    const text = sources.find((each) => each.path === path)?.text ?? '';
    assert.match(text, /label: t\('app\.split_more', \{ action: t\(/u, `${path} names its caret its own way`);
  }
});

test('no text is set at a size off the type scale: a page\'s headings, a side section\'s, a ring\'s share (Y-1)', () => {
  const css = readFileSync(join(srcDir, 'lib/pages/page-text.css'), 'utf8');
  assert.match(css, /\.page-text \.page-body h2 \{ font-size: var\(--fs-500\); \}/u);
  assert.match(css, /\.page-text \.page-body h3 \{ font-size: var\(--fs-400\); \}/u);
  const pages = sources.find(({ path }) => path === 'views/PagesView.svelte')?.text ?? '';
  assert.match(pages, /h3\.heading \{ margin: 0; font-size: var\(--fs-100\);/u);
  const chart = sources.find(({ path }) => path === 'lib/goals/WidgetChart.svelte')?.text ?? '';
  assert.doesNotMatch(chart, /font-size="\d/u, 'a chart sets text in its drawing\'s units');
  // A heading read only by a screen reader is still set on the scale, not at the browser's own size.
  const gallery = readFileSync(fileURLToPath(new URL('../../../../packages/design-system/src/TemplateGallery.svelte', import.meta.url)), 'utf8');
  assert.doesNotMatch(gallery, /<h3 \{id\}>/u, 'a template gallery\'s hidden heading keeps the browser\'s size');
});

test('the controls the press walk still found short reach a thumb\'s target on a phone (§7)', () => {
  const block = (path: string) => {
    const text = sources.find((each) => each.path === path)?.text ?? '';
    return text.slice(text.lastIndexOf('@media (pointer: coarse), (width < '));
  };
  const overhangs = (path: string, selector: string) =>
    assert.ok(block(path).includes(`${selector}::after { content: ''; position: absolute; inset-block: min(0%, calc((100% - var(--layout-target)) / 2))`), `${path} ${selector}`);
  const grows = (path: string, selector: string) =>
    assert.ok(block(path).includes(`${selector} { min-block-size: var(--layout-target); }`), `${path} ${selector}`);
  grows('lib/media/AttachmentPanel.svelte', 'button.name');
  grows('lib/pages/PageCover.svelte', '.tabs button');
  overhangs('lib/capture/CaptureDialog.svelte', 'button.pill');
  overhangs('lib/capture/CaptureDialog.svelte', '.token');
  grows('lib/pages/LiveEmbed.svelte', '.row');
  overhangs('views/PlanView.svelte', '.what a');
  overhangs('views/PortalView.svelte', '.all');
  overhangs('views/PortalView.svelte', '.card-head a');
  overhangs('views/AgentsView.svelte', '.agent-card a.name');
  overhangs('views/SprintView.svelte', '.card-title');
  overhangs('lib/files/EntryFiles.svelte', '.what a');
  overhangs('lib/assets/Care.svelte', '.act');
  overhangs('lib/assets/Care.svelte', '.more');
  assert.match(block('lib/assets/Health.svelte'), /\.row > a::after \{ content: ''; position: absolute; inset: 0; \}/u, 'a health row is pressed whole');
  assert.match(block('lib/assets/MapTab.svelte'), /\.what::after \{ content: ''; position: absolute; inset: 0; \}/u, 'a map row is pressed whole');
  assert.match(block('lib/assets/ServiceGraph.svelte'), /\.name a::after \{ content: ''; position: absolute; inset: 0; \}/u, 'a map node is pressed whole');
  assert.match(block('lib/workspace/PlacePeople.svelte'), /\.members \{ position: relative; z-index: 1; \}/u, 'the members\' overhang is painted over');
});

/** The fields whose shell is one control high, and the buttons that stand beside them. */
const ONE_LINE_FIELDS = new Set(['Input', 'Select', 'SearchField', 'MultiSelect', 'SegmentedControl', 'ViewSwitcher']);
const BUTTONS = new Set(['Button', 'IconButton']);

interface Node { type: string; name?: string; start: number; attributes?: { type: string; name: string; value: unknown }[]; [key: string]: unknown }

/** A component's `size`, `md` when it sets none, `undefined` when it is an expression. */
function sizeOf(node: Node): string | undefined {
  // The view switcher draws `sm` whatever it is given: a head's control.
  if (node.name === 'ViewSwitcher') return 'sm';
  const attribute = node.attributes?.find((each) => each.type === 'Attribute' && each.name === 'size');
  if (!attribute) return 'md';
  const value = Array.isArray(attribute.value) ? attribute.value[0] : attribute.value;
  return (value as Node | undefined)?.type === 'Text' ? ((value as unknown as { data: string }).data) : undefined;
}

/** A parent's children, the branches of its blocks flattened into it: what stands in one row. */
function childrenOf(nodes: readonly Node[] | undefined): Node[] {
  const out: Node[] = [];
  for (const node of nodes ?? []) {
    if (['IfBlock', 'EachBlock', 'KeyBlock', 'AwaitBlock'].includes(node.type)) {
      for (const part of ['consequent', 'alternate', 'body', 'fallback']) out.push(...childrenOf((node[part] as { nodes?: Node[] } | null)?.nodes));
    } else out.push(node);
  }
  return out;
}

test('a button beside a field takes the field\'s size: one control height in a row (design-system.md §5)', () => {
  const offenders: string[] = [];
  for (const { path, text } of sources) {
    const line = (node: Node) => text.slice(0, node.start).split('\n').length;
    const visit = (node: unknown): void => {
      if (!node || typeof node !== 'object') return;
      const own = node as Node;
      // A snippet's body is a row as much as an element's children: heads and toolbars are snippets.
      const nodes = ((own.fragment ?? own.body) as { nodes?: Node[] } | undefined)?.nodes;
      if (nodes && own.type !== 'Root') {
        const row = childrenOf(nodes).filter((each) => each.type === 'Component');
        for (const field of row.filter((each) => ONE_LINE_FIELDS.has(each.name ?? ''))) {
          for (const button of row.filter((each) => BUTTONS.has(each.name ?? ''))) {
            const [a, b] = [sizeOf(field), sizeOf(button)];
            if (a && b && a !== b) offenders.push(`${path}:${line(button)} ${field.name} ${a} beside ${button.name} ${b}`);
          }
        }
      }
      for (const value of Object.values(own)) {
        if (Array.isArray(value)) value.forEach(visit);
        else if (value && typeof value === 'object' && 'type' in value) visit(value);
      }
    };
    visit(parse(text, { modern: true }).fragment);
  }
  assert.deepEqual([...new Set(offenders)], []);
});

/** The rects of a source whose corners are rounded by a number of their own; `0` rounds nothing. */
const roundedByNumber = (text: string): string[] =>
  [...text.matchAll(/<rect\b[^>]*?\b(?:rx|ry)=(?:"([\d.]+)"|\{([\d.]+)\})/gu)]
    .filter((match) => Number(match[1] ?? match[2]) !== 0)
    .map((match) => match[0].slice(0, 60));

test('a drawn rect rounds its corners by a radius token, never a number of its own (rule 15)', () => {
  assert.deepEqual(roundedByNumber('<rect x="1" rx="4" />').length, 1);
  assert.deepEqual(roundedByNumber('<rect x="1" ry={2.5} />').length, 1);
  assert.deepEqual(roundedByNumber('<rect x="1" rx="0" ry={0} />'), [], 'a square corner is no radius');
  const offenders = sources.flatMap(({ path, text }) => roundedByNumber(text).map((match) => `${path}: ${match}`));
  assert.deepEqual(offenders, []);
});

/** An attribute of an element or a component, with its place in the source. */
function attributeOf(node: Node, name: string): { readonly start: number; readonly end: number } | undefined {
  return node.attributes?.find((each) => each.type === 'Attribute' && each.name === name) as { start: number; end: number } | undefined;
}

// Per row, not per file: a second list in a file is held as the first is. A radio group holds its
// radios alone; a reader hears any other button in it as one of the choices. A role decided by an
// expression is a group for its rows, not for buttons it draws in its other case.
test('a pick list\'s RadioItem rows stand in a named radio group, which holds no other button (design-system.md §4)', () => {
  const offenders: string[] = [];
  for (const { path, text } of sources) {
    const line = (node: Node) => text.slice(0, node.start).split('\n').length;
    const has = (node: Node, name: string, pattern: RegExp) => {
      const attribute = attributeOf(node, name);
      return attribute !== undefined && pattern.test(text.slice(attribute.start, attribute.end));
    };
    const visit = (node: unknown, group: Node | undefined, isAlwaysGroup = false): void => {
      if (!node || typeof node !== 'object') return;
      const own = node as Node;
      let inside = group;
      if (own.type === 'RegularElement' || own.type === 'Component') {
        if (own.name === 'RadioItem' && has(own, 'layout', /"row"/u)
          && !(group && (attributeOf(group, 'aria-label') || attributeOf(group, 'aria-labelledby')))) {
          offenders.push(`${path}:${line(own)} a row in no named radio group`);
        }
        if (isAlwaysGroup && (own.name === 'button' || BUTTONS.has(own.name ?? '')) && !has(own, 'role', /^role="radio"$/u)) {
          offenders.push(`${path}:${line(own)} a ${own.name} in a radio group`);
        }
        if (has(own, 'role', /radiogroup/u)) {
          inside = own;
          isAlwaysGroup = has(own, 'role', /^role="radiogroup"$/u);
        }
      }
      for (const value of Object.values(own)) {
        if (Array.isArray(value)) value.forEach((each) => visit(each, inside, isAlwaysGroup));
        else if (value && typeof value === 'object' && 'type' in value) visit(value, inside, isAlwaysGroup);
      }
    };
    visit(parse(text, { modern: true }).fragment, undefined);
  }
  assert.deepEqual(offenders, []);
});
