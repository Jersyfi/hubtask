// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import {
  Board, Facilitation, MAX_STROKE_POINTS, TEMPLATES, TEMPLATE_WORDS, align, copy, fromMinimap, hit, minimap, notesCsv, notesOf, paste, pdfOfPages, readCopied,
  penWidth, routeOf, strokePath, strokesOf, template, toSvg, touches, withGroups, zipStore, crc32, ZipTooLargeError, type Element,
} from '../src/index.ts';

const sticky = (id: string, x = 0, y = 0, group?: string): Element => ({ id, kind: 'STICKY', x, y, width: 100, height: 100, text: id, ...(group ? { group } : {}) });
let n = 0;
const newId = () => `n${(n += 1)}`;

test('a drawn line becomes strokes in their own boxes, and the eraser touches them (UC-CNV-04 check 1)', () => {
  const line = Array.from({ length: 2500 }, (_, i) => ({ x: 10 + i, y: 20 + (i % 2) * 5 }));
  const strokes = strokesOf(line, 'PEN', newId, { color: 'blue' });
  assert.ok(strokes.length >= 2, 'a long line is cut into several strokes');
  for (const s of strokes) {
    assert.equal(s.kind, 'STROKE');
    assert.equal(s.color_token, 'blue');
    const points = s.points ?? [];
    assert.ok(points.length / 2 <= MAX_STROKE_POINTS);
    for (let i = 0; i < points.length; i += 2) {
      assert.ok((points[i] as number) >= 0 && (points[i] as number) <= s.width && (points[i + 1] as number) >= 0 && (points[i + 1] as number) <= s.height);
    }
  }
  const straight = strokesOf([{ x: 0, y: 0 }, { x: 50, y: 0.2 }, { x: 100, y: 0 }], 'HIGHLIGHTER', newId)[0] as Element;
  assert.equal((straight.points ?? []).length, 4, 'a nearly straight line keeps its ends');
  assert.match(strokePath(straight), /^M 0 0/);
  assert.ok(touches(straight, { x: 50, y: 6 }, 2), 'the highlighter is wide');
  assert.ok(!touches(straight, { x: 50, y: 40 }, 2));
  assert.equal(hit([straight], { x: 50, y: 40 }), undefined, 'a stroke is hit on its line, not its box');
});

test('a new stroke stores its pen\'s options, and nothing for a member at its default (UC-CNV-01/28)', () => {
  const line = [{ x: 0, y: 0 }, { x: 40, y: 30 }];
  const pen = strokesOf(line, 'PEN', newId, { color: 'blue', width: 'THICK', style: 'DASHED' })[0] as Element;
  assert.deepEqual([pen.color_token, pen.stroke_width, pen.stroke_style], ['blue', 'THICK', 'DASHED']);
  const plain = strokesOf(line, 'PEN', newId, { width: 'MEDIUM', style: 'SOLID' })[0] as Element;
  assert.deepEqual(['color_token', 'stroke_width', 'stroke_style'].filter((member) => member in plain), [], 'ink, medium and solid are stored, as no stroke stored them before');
  const marker = strokesOf(line, 'HIGHLIGHTER', newId, { color: 'amber', width: 'THIN', style: 'DOTTED' })[0] as Element;
  assert.deepEqual([marker.color_token, marker.stroke_width, 'stroke_style' in marker], ['amber', 'THIN', false], 'a marker stores a style');
});

test('the eraser reaches a stroke within its drawn width: a thick marker where a thin one is not (UC-CNV-01/31)', () => {
  // A radius of 4 units; the thick marker is 32 units wide, the thin one 8, a medium one 16.
  const line = (id: string, stroke_width: 'THIN' | 'THICK'): Element => ({ id, kind: 'STROKE', pen: 'HIGHLIGHTER', stroke_width, x: 0, y: 0, width: 100, height: 0, points: [0, 0, 100, 0] });
  const at = { x: 50, y: 18 };
  assert.ok(touches(line('thick', 'THICK'), at, 4), 'the eraser misses a thick marker 18 units from its line, within 4 + 16');
  assert.ok(!touches(line('thin', 'THIN'), at, 4), 'the eraser takes a thin marker 18 units from its line, beyond 4 + 4');
  assert.ok(touches(line('thin', 'THIN'), { x: 50, y: 8 }, 4));
});

test('a pen the live document names that this client does not know draws as the pen, never by a key every object has', () => {
  assert.equal(penWidth('HIGHLIGHTER'), 16);
  for (const pen of [undefined, 'PEN', 'constructor', 'toString', '__proto__', 'BRUSH']) assert.equal(penWidth(pen), 3, String(pen));
  const odd = { id: 'o', kind: 'STROKE', x: 0, y: 0, width: 100, height: 1, points: [0, 0, 100, 0], pen: 'constructor' } as unknown as Element;
  assert.ok(touches(odd, { x: 50, y: 2 }, 2), 'the eraser misses a stroke of an unknown pen');
  assert.match(toSvg([odd], { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, title: 'x', unavailable: '-', colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined } }), /stroke-width="3"/);
});

test('a moving object snaps to the edges and centres near it, and the guide is drawn (UC-CNV-04 check 2)', () => {
  const others = [sticky('a', 0, 0)];
  const aligned = align({ left: 104, top: 3, right: 204, bottom: 103 }, others, 6);
  assert.equal(aligned.dx, -4, 'its left snaps to the other right edge');
  assert.equal(aligned.dy, -3, 'its top snaps to the other top edge');
  assert.deepEqual(aligned.guides.map((g) => g.axis), ['x', 'y']);
  assert.equal(align({ left: 300, top: 300, right: 400, bottom: 400 }, others, 6).guides.length, 0, 'nothing near, nothing drawn');
});

test('the minimap shows the whole board with the viewport, and takes the viewport where it is clicked (UC-CNV-04 check 3)', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 400, height: 300 };
  const map = minimap([sticky('a', 0, 0), sticky('b', 3900, 2900)], view, { width: 200, height: 150 });
  assert.equal(map.boxes.length, 2);
  assert.ok(map.view.width <= 200 && map.view.left === 0);
  const moved = fromMinimap(map, view, { x: 200, y: 150 });
  assert.ok(moved.x > 3000 && moved.y > 2000, 'the far corner is reached');
  const shaped = minimap([{ id: 'e', kind: 'SHAPE', shape: 'ELLIPSE', x: 0, y: 0, width: 200, height: 100 }, { id: 'd', kind: 'SHAPE', shape: 'DIAMOND', x: 0, y: 200, width: 100, height: 100 }], view, { width: 200, height: 150 });
  assert.match(shaped.boxes[0]?.path ?? '', / A /, 'an ellipse is drawn as an ellipse');
  assert.match(shaped.boxes[1]?.path ?? '', /^M [\d.]+ 0?[\d.]* L /, 'a diamond as a diamond');
  assert.doesNotMatch(shaped.boxes[1]?.path ?? '', / H /);
});

test('a selection with its group and connectors is copied and pasted with new identifiers (UC-CNV-04 check 4)', () => {
  const elements: Element[] = [
    sticky('a', 0, 0, 'g'), sticky('b', 200, 0, 'g'), sticky('c', 400, 0),
    { id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 },
    { id: 'm', kind: 'CONNECTOR', from: 'b', to: 'c', x: 0, y: 0, width: 0, height: 0 },
  ];
  assert.deepEqual(withGroups(elements, ['a']), ['a', 'b'], 'choosing one of a group chooses the group');
  const copied = copy(elements, ['a']);
  assert.deepEqual(copied.elements.map((e) => e.id), ['a', 'b', 'l']);
  // An object left out stays out though its group is copied; the connector to it is copied free.
  const without = copy(elements, ['a'], new Set(['b']));
  assert.deepEqual(without.elements.map((e) => e.id), ['a']);
  const freed = copy(elements, ['a', 'l'], new Set(['b'])).elements.find((e) => e.id === 'l');
  assert.deepEqual([freed?.from, freed?.to], ['a', undefined]);
  const again = readCopied(JSON.stringify(copied));
  assert.ok(again, 'the clipboard words read back');
  assert.equal(readCopied('{"format":"other"}'), undefined);
  const pasted = paste(again, { x: 1000, y: 1000 }, newId);
  const ids = new Set(pasted.map((e) => e.id));
  assert.equal(pasted.length, 3);
  assert.ok(!ids.has('a') && !ids.has('b'));
  const link = pasted.find((e) => e.kind === 'CONNECTOR') as Element;
  assert.ok(ids.has(link.from ?? '') && ids.has(link.to ?? ''), 'the connector is attached to the copies');
  const groups = new Set(pasted.filter((e) => e.kind === 'STICKY').map((e) => e.group));
  assert.equal(groups.size, 1);
  assert.ok(!groups.has('g'), 'the copy is a group of its own');
  const board = new Board(new Y.Doc());
  assert.ok(board.addAll(pasted));
  board.group([pasted[0]?.id ?? ''], null);
  assert.equal(board.get(pasted[0]?.id ?? '')?.group, undefined);
});

test('every template puts its objects on the board in the reader\'s words (UC-CNV-04 check 5)', () => {
  for (const name of TEMPLATES) {
    const elements = template(name, { at: { x: 0, y: 0 }, words: (key) => `«${key}»`, newId, entries: ['0190a000-0000-7000-8000-000000000001'] });
    assert.ok(elements.length > 0, name);
    const board = new Board(new Y.Doc());
    assert.ok(board.addAll(elements), `${name} fits on a board`);
    const texts = elements.map((e) => [e.text ?? '', ...(e.cells ?? []).flat()].join(' ')).join(' ');
    for (const key of TEMPLATE_WORDS[name]) {
      assert.ok(texts.includes(`«${key}»`), `${name} names ${key}`);
    }
    const ids = new Set(elements.map((e) => e.id));
    // Both ends of every connector attach to an object of the template. The one exception: the
    // impact and effort matrix's two axes, which stand free.
    const free = name === 'IMPACT_EFFORT' ? 2 : 0;
    const connectors = elements.filter((each) => each.kind === 'CONNECTOR');
    const loose = connectors.filter((e) => e.from == null || e.to == null);
    assert.equal(loose.length, free, `${name}: ${loose.length} connectors stand free`);
    for (const e of loose) assert.ok(e.from == null && e.to == null, `${name}: an axis is half attached`);
    for (const e of connectors.filter((each) => !loose.includes(each))) assert.ok(ids.has(e.from ?? '') && ids.has(e.to ?? ''), `${name} attaches to an object it holds`);
  }
  const kanban = template('KANBAN', { at: { x: 0, y: 0 }, words: (k) => k, newId, entries: ['0190a000-0000-7000-8000-000000000001'] });
  assert.equal(kanban.filter((e) => e.kind === 'CARD').length, 1, 'a Kanban board holds live cards');
});

test('the eight templates added hold what their names promise (UC-CNV-04 check 13)', () => {
  const of = (name: Parameters<typeof template>[0]) => template(name, { at: { x: 0, y: 0 }, words: (k) => k, newId });
  assert.equal(TEMPLATES.length, 15);
  const mind = of('MIND_MAP');
  const centre = mind.find((e) => e.text === 'central_topic');
  assert.equal(centre?.text_size, 18);
  assert.deepEqual(mind.filter((e) => e.kind === 'CONNECTOR').map((e) => [e.from, e.route]), Array(4).fill([centre?.id, 'CURVED']));
  const swot = of('SWOT').filter((e) => e.kind === 'FRAME');
  assert.equal(new Set(swot.map((e) => e.x)).size, 2, 'SWOT is two frames across');
  assert.equal(new Set(swot.map((e) => e.y)).size, 2, 'SWOT is two frames down');
  assert.equal(of('SWOT').filter((e) => e.kind === 'STICKY').length, 4, 'each SWOT frame holds a note');
  assert.equal(of('LEAN_CANVAS').filter((e) => e.kind === 'FRAME').length, 9);
  const impact = of('IMPACT_EFFORT');
  assert.equal(impact.filter((e) => e.kind === 'FRAME').length, 1);
  assert.equal(impact.filter((e) => e.kind === 'TEXT').length, 6, 'two axes and four quadrants');
  // The two axes cross in the frame's middle, as the scene draws the matrix.
  const axes = impact.filter((e) => e.kind === 'CONNECTOR');
  const frame = impact.find((e) => e.kind === 'FRAME');
  assert.deepEqual(axes.map((e) => [e.from ?? null, e.to ?? null, e.width === 0 || e.height === 0]), [[null, null, true], [null, null, true]]);
  assert.ok(axes.some((e) => e.width === 0 && e.x === (frame?.x ?? 0) + (frame?.width ?? 0) / 2), 'no upright axis through the middle');
  assert.ok(axes.some((e) => e.height === 0 && e.y === (frame?.y ?? 0) + (frame?.height ?? 0) / 2), 'no level axis through the middle');
  const journey = of('CUSTOMER_JOURNEY');
  assert.equal(journey.length, 1);
  assert.equal(journey[0]?.kind, 'TABLE');
  assert.deepEqual(journey[0]?.cells?.[0], ['', 'stage_aware', 'stage_consider', 'stage_buy', 'stage_use', 'stage_recommend']);
  assert.deepEqual(journey[0]?.cells?.map((row) => row[0]), ['', 'row_doing', 'row_thinking', 'row_feeling', 'row_chances']);
  const week = of('WEEKLY_PLAN');
  assert.equal(week.length, 7);
  assert.equal(new Set(week.map((e) => e.y)).size, 1, 'the days stand in one row');
  assert.equal(of('TEAM_AGREEMENT').filter((e) => e.kind === 'STICKY').length, 3);
  const ice = of('ICEBREAKER');
  assert.equal(ice.filter((e) => e.kind === 'TEXT').length, 1);
  assert.equal(ice.filter((e) => e.kind === 'STICKY').length, 6);
});

test('a flowchart\'s way back runs clear of the No arrow and its label', () => {
  const chart = template('FLOWCHART', { at: { x: 0, y: 0 }, words: (k) => k, newId });
  const byId = new Map(chart.map((e) => [e.id, e] as const));
  const links = chart.filter((e) => e.kind === 'CONNECTOR');
  const no = links.find((e) => e.text === 'no')!;
  const back = links.find((e) => e.from === no.to)!;
  const noPath = routeOf(no, byId).points;
  const backPath = routeOf(back, byId).points;
  // The No arrow runs level from the decision to its step; the way back never comes down to it.
  const level = noPath[0]!.y;
  assert.ok(noPath.every((p) => p.y === level), 'the No arrow is not level');
  const box = { left: Math.min(...noPath.map((p) => p.x)), right: Math.max(...noPath.map((p) => p.x)) };
  for (let i = 1; i < backPath.length; i += 1) {
    const [a, b] = [backPath[i - 1]!, backPath[i]!];
    const crossesX = Math.max(a.x, b.x) >= box.left && Math.min(a.x, b.x) <= box.right;
    const reachesLevel = Math.max(a.y, b.y) >= level - 20;
    assert.ok(!(crossesX && reachesLevel), `the way back runs over the No arrow: ${JSON.stringify(backPath)}`);
  }
});

test('a user story map lays its activities over releases, each release a frame across them all', () => {
  const map = template('USER_STORY_MAP', { at: { x: 0, y: 0 }, words: (k) => k, newId });
  const activities = map.filter((e) => e.kind === 'STICKY' && e.text === 'activity');
  const releases = map.filter((e) => e.kind === 'FRAME');
  assert.ok(activities.length >= 3, 'activities along the top');
  assert.equal(new Set(activities.map((e) => e.y)).size, 1, 'the activities stand in one row');
  assert.deepEqual(releases.map((e) => e.text), ['release_first', 'release_next']);
  const left = Math.min(...activities.map((e) => e.x));
  const right = Math.max(...activities.map((e) => e.x + e.width));
  for (const release of releases) {
    assert.ok(release.x <= left && release.x + release.width >= right, 'a release spans every activity');
    assert.ok(release.y > (activities[0]?.y ?? 0), 'releases lie under the activities');
  }
});

test('a voting session counts each person\'s votes up to their number and hides who voted when anonymous (UC-CNV-05 check 1)', () => {
  const doc = new Y.Doc();
  const other = new Y.Doc();
  doc.on('update', (u: Uint8Array) => Y.applyUpdate(other, u));
  const session = new Facilitation(doc);
  const seen = new Facilitation(other);
  session.startVoting({ id: 'v1', perPerson: 2, anonymous: true, startedBy: 'anna', shownAtEnd: false });
  assert.ok(session.vote('k1', 'a'));
  assert.ok(session.vote('k1', 'a'));
  assert.ok(!session.vote('k1', 'b'), 'no third vote');
  assert.ok(session.vote('k2', 'b'));
  assert.ok(session.unvote('k1', 'a'));
  const { counts, voters } = seen.results();
  assert.equal(voters, 2);
  assert.deepEqual([...counts], [['a', 1], ['b', 1]]);
  assert.equal(seen.voting?.anonymous, true);
  session.endVoting();
  assert.ok(!session.vote('k2', 'a'), 'a closed session takes no vote');
  assert.equal(seen.results().voters, 2, 'the results stay after the end');
  session.startVoting({ id: 'v2', perPerson: 3, anonymous: false, startedBy: 'anna', shownAtEnd: false });
  assert.equal(seen.results().voters, 0, 'a new session starts empty');
});

test('the timer everyone sees runs, pauses and resumes by each device\'s clock (UC-CNV-05 check 2)', () => {
  const doc = new Y.Doc();
  const session = new Facilitation(doc);
  session.startTimer(5 * 60 * 1000, 1_000_000);
  assert.deepEqual(session.remaining(1_060_000), { left: 240_000, running: true });
  session.pauseTimer(1_060_000);
  assert.deepEqual(session.remaining(9_000_000), { left: 240_000, running: false });
  session.resumeTimer(2_000_000);
  assert.deepEqual(session.remaining(2_240_000), { left: 0, running: false });
  session.stopTimer();
  assert.equal(session.remaining(0), undefined);
});

test('the board exports as a PDF of one page holding its picture (UC-CNV-03 check 5)', () => {
  const jpeg = new Uint8Array([0xff, 0xd8, 0xff, 0xd9]);
  const pdf = pdfOfPages([{ jpeg, width: 800, height: 600 }], 'Retro – März');
  const text = new TextDecoder('latin1').decode(pdf);
  assert.ok(text.startsWith('%PDF-1.4'));
  assert.match(text, /\/MediaBox \[0 0 600 450\]/);
  assert.match(text, /\/Filter \/DCTDecode \/Length 4/);
  assert.match(text, /\/Count 1 /);
  const sharp = new TextDecoder('latin1').decode(pdfOfPages([{ jpeg, width: 1600, height: 1200, page: { width: 800, height: 600 } }], 'x'));
  assert.match(sharp, /\/MediaBox \[0 0 600 450\]/, 'a picture drawn at twice the scale keeps its page');
  assert.match(sharp, /\/Width 1600 \/Height 1200/);
});

test('a PDF of every frame has a page per frame in their order, its cross-reference table where it says (UC-CNV-03 check 9)', () => {
  const jpeg = (n: number) => new Uint8Array([0xff, 0xd8, n, 0xff, 0xd9]);
  const pdf = pdfOfPages([{ jpeg: jpeg(1), width: 400, height: 300 }, { jpeg: jpeg(2), width: 200, height: 100 }, { jpeg: jpeg(3), width: 100, height: 400 }], 'Retro');
  const text = new TextDecoder('latin1').decode(pdf);
  assert.match(text, /\/Type \/Pages \/Kids \[3 0 R 6 0 R 9 0 R\] \/Count 3/);
  assert.deepEqual([...text.matchAll(/\/MediaBox \[0 0 ([\d.]+) ([\d.]+)\]/g)].map((m) => [Number(m[1]), Number(m[2])]), [[300, 225], [150, 75], [75, 300]], 'each page its picture\'s size, in order');
  const xref = Number(/startxref\n(\d+)/.exec(text)?.[1]);
  assert.equal(text.slice(xref, xref + 4), 'xref', 'the cross-reference table is where the trailer says');
  assert.match(text, /xref\n0 13\n/, '3 + 3n objects and the title');
  assert.match(text, /\/Size 13 \/Root 1 0 R \/Info 12 0 R/);
  const offsets = [...text.matchAll(/(\d{10}) 00000 n/g)].map((m) => Number(m[1]));
  assert.equal(offsets.length, 12);
  offsets.forEach((offset, i) => assert.equal(text.slice(offset, offset + `${i + 1} 0 obj`.length), `${i + 1} 0 obj`));
  assert.match(text, /\/Title <FEFF0052006500740072006F>/, 'the title stays UTF-16BE');
});

/** The entries of a stored ZIP read back by its central directory, as an unzip does. */
function unzipped(zip: Uint8Array): { name: string; bytes: Uint8Array; crc: number; flags: number }[] {
  const view = new DataView(zip.buffer, zip.byteOffset, zip.byteLength);
  const end = zip.byteLength - 22;
  assert.equal(view.getUint32(end, true), 0x06054b50, 'the end record closes the file');
  const count = view.getUint16(end + 10, true);
  let at = view.getUint32(end + 16, true);
  assert.equal(at + view.getUint32(end + 12, true), end, 'the central directory ends where the end record starts');
  const out = [];
  for (let i = 0; i < count; i++) {
    assert.equal(view.getUint32(at, true), 0x02014b50);
    const flags = view.getUint16(at + 8, true);
    assert.equal(view.getUint16(at + 10, true), 0, 'stored');
    const crc = view.getUint32(at + 16, true);
    const size = view.getUint32(at + 20, true);
    const nameLength = view.getUint16(at + 28, true);
    const local = view.getUint32(at + 42, true);
    const name = new TextDecoder().decode(zip.subarray(at + 46, at + 46 + nameLength));
    assert.equal(view.getUint32(local, true), 0x04034b50, `${name}: its local header where the directory says`);
    assert.equal(view.getUint32(local + 14, true), crc);
    const start = local + 30 + view.getUint16(local + 26, true);
    out.push({ name, bytes: zip.slice(start, start + size), crc, flags });
    at += 46 + nameLength;
  }
  return out;
}

test('the native package is a stored ZIP with UTF-8 names whose entries read back whole (UC-CNV-03 check 10)', () => {
  assert.equal(crc32(new TextEncoder().encode('123456789')), 0xcbf43926, 'the check value of CRC-32');
  const document = new TextEncoder().encode('{"format":"hubtask.whiteboard","title":"Grüße"}');
  const picture = new Uint8Array(1000).map((_, i) => i % 251);
  const at = new Date(2026, 11, 2, 9, 30, 14);
  const zip = zipStore([{ name: 'hubtask-board.json', bytes: document, modified: at }, { name: 'files/ä.png', bytes: picture, modified: at }]);
  const entries = unzipped(zip);
  assert.deepEqual(entries.map((e) => e.name), ['hubtask-board.json', 'files/ä.png']);
  assert.deepEqual(entries[0]?.bytes, document);
  assert.deepEqual(entries[1]?.bytes, picture);
  assert.equal(entries[1]?.crc, crc32(picture));
  assert.ok(entries.every((e) => (e.flags & 0x0800) !== 0), 'names in UTF-8');
  const view = new DataView(zip.buffer);
  assert.equal(view.getUint16(10, true), (9 << 11) | (30 << 5) | 7, 'the time in two-second steps');
  assert.equal(view.getUint16(12, true), ((2026 - 1980) << 9) | (12 << 5) | 2);
  assert.equal(zipStore([]).length, 22, 'an empty package is its end record');
});

test('a package past what a ZIP without ZIP64 holds is refused', () => {
  const big = { name: 'x', bytes: { length: 0xffff_fff0 } as unknown as Uint8Array, modified: new Date(2026, 0, 1) };
  assert.throws(() => zipStore([big]), ZipTooLargeError);
});

test('the notes as values: RFC 4180 with a byte-order mark, CRLF, quoted where a field needs it (UC-CNV-03 check 12)', () => {
  const csv = notesCsv({ words: 'Worte', colour: 'Farbe', frame: 'Rahmen' }, [
    { words: 'Grüße, "alle"', colour: 'Gelb', frame: 'Retro' },
    { words: 'two\nlines', colour: '', frame: '' },
  ]);
  assert.ok(csv.startsWith('\uFEFF'), 'a spreadsheet reads the umlauts');
  assert.equal(csv.slice(1), 'Worte,Farbe,Rahmen\r\n"Grüße, ""alle""",Gelb,Retro\r\n"two\nlines",,\r\n');
});

test('a field a spreadsheet would read as a formula is kept as words, an apostrophe before it (UC-CNV-03 check 12)', () => {
  const csv = notesCsv({ words: 'Worte', colour: 'Farbe', frame: 'Rahmen' }, [
    { words: '=1+1', colour: '+Gelb', frame: '-Retro' },
    { words: '@SUM(A1)', colour: '\tx', frame: '\rx' },
    { words: 'a=1', colour: '', frame: '=HYPERLINK("x")' },
  ]);
  assert.equal(csv.slice(1), 'Worte,Farbe,Rahmen\r\n\'=1+1,\'+Gelb,\'-Retro\r\n\'@SUM(A1),\'\tx,"\'\rx"\r\na=1,,"\'=HYPERLINK(""x"")"\r\n');
});

test('a field that is only a signed number is no formula and keeps its sign without an apostrophe (UC-CNV-03 check 12)', () => {
  const csv = notesCsv({ words: 'Worte', colour: 'Farbe', frame: 'Rahmen' }, [
    { words: '-5', colour: '+3,5', frame: '-1.200,50' },
    { words: '-5+1', colour: '- 5', frame: '-' },
    { words: '+1e5', colour: '-5 Euro', frame: '-1,' },
  ]);
  assert.equal(csv.slice(1), 'Worte,Farbe,Rahmen\r\n-5,"+3,5","-1.200,50"\r\n\'-5+1,\'- 5,\'-\r\n\'+1e5,\'-5 Euro,"\'-1,"\r\n');
});

test('the notes of a part are named by the first frame holding them on the whole board, in reading order (UC-CNV-03 check 12)', () => {
  const frame: Element = { id: 'f', kind: 'FRAME', x: 0, y: 0, width: 400, height: 300, text: 'Retro' };
  const later: Element = { id: 'g', kind: 'FRAME', x: 0, y: -10, width: 500, height: 400, text: 'Later' };
  const low: Element = { id: 'b', kind: 'STICKY', x: 20, y: 200, width: 50, height: 50, text: 'low' };
  const high: Element = { id: 'a', kind: 'STICKY', x: 20, y: 20, width: 50, height: 50, text: 'high' };
  const out: Element = { id: 'o', kind: 'STICKY', x: 900, y: 0, width: 50, height: 50, text: 'out' };
  const board = [later, frame, low, high, out];
  assert.deepEqual(notesOf(board).map(({ note, frame: name }) => [note.id, name]), [['o', ''], ['a', 'Later'], ['b', 'Later']], 'the first frame in reading order holds it');
  assert.deepEqual(notesOf(board, new Set(['b'])).map(({ note, frame: name }) => [note.id, name]), [['b', 'Later']], 'a chosen note keeps the frame it lies in, the frame not chosen');
});

test('a stroke and a web link are drawn in the picture', () => {
  const svg = toSvg(
    [
      strokesOf([{ x: 0, y: 0 }, { x: 40, y: 40 }], 'HIGHLIGHTER', newId)[0] as Element,
      { id: 'w', kind: 'LINK', x: 0, y: 80, width: 280, height: 72, url: 'https://example.org/plan?a=1&b=2' },
    ],
    { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, markerOpacity: '0.35', title: 'x', unavailable: '-', colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined } },
  );
  assert.match(svg, /stroke-opacity="0.35"/, 'the marker is not drawn at the see-through handed in');
  assert.match(svg, />example.org</);
  assert.match(svg, /a=1&amp;b=2/);
});

test('an older version brought back stands in place of the scene, for everyone at once (UC-CNV-06 check 3)', () => {
  const a = new Y.Doc();
  const b = new Y.Doc();
  a.on('update', (u: Uint8Array) => Y.applyUpdate(b, u));
  const board = new Board(a);
  board.addAll([sticky('x'), sticky('y', 200)]);
  const older: Element[] = [sticky('a'), { id: 'l', kind: 'CONNECTOR', from: 'a', to: 'a', x: 0, y: 0, width: 0, height: 0 }];
  assert.ok(board.replace(older));
  assert.deepEqual(new Board(b).elements().map((e) => e.id), ['a', 'l']);
});

test('pasted words holding an object the board cannot keep leave that object out, so the board still saves', () => {
  const ok = sticky('a', 0, 0);
  const text = JSON.stringify({
    format: 'hubtask.whiteboard', version: 1,
    elements: [
      ok,
      { ...sticky('long', 0, 0), text: 'x'.repeat(2001) },
      { ...sticky('huge', 0, 0), width: 100_001 },
      { ...sticky('negative', 0, 0), height: -5 },
      { id: 'site', kind: 'LINK', x: 0, y: 0, width: 280, height: 72, url: 'javascript:alert(1)' },
      { id: 'dots', kind: 'STROKE', x: 0, y: 0, width: 10, height: 10, points: Array.from({ length: 2 * (MAX_STROKE_POINTS + 1) }, () => 1) },
      { id: 'ok-line', kind: 'CONNECTOR', x: 0, y: 0, width: -40, height: -40 },
    ],
  });
  assert.deepEqual(readCopied(text)?.elements.map((e) => e.id), ['a', 'ok-line']);
});

test('a copy of a locked object is not locked, so it moves with the rest of the copy (§5.4)', () => {
  const copied = copy([{ id: 'a', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, locked: true }, { id: 'b', kind: 'STICKY', x: 200, y: 0, width: 100, height: 100 }], ['a', 'b']);
  const pasted = paste(copied, { x: 150, y: 50 }, (() => { let n = 0; return () => `n${(n += 1)}`; })());
  assert.deepEqual(pasted.map((e) => [e.id, e.locked]), [['n1', undefined], ['n2', undefined]]);
  assert.equal(copied.elements[0]?.locked, true, 'the copied words lost the original\'s lock');
});

test('pasted words are counted as the server counts them: past 2,000 characters after the normal form, the object is left out and counted', () => {
  const note = (id: string, text: string) => ({ id, kind: 'STICKY', x: 0, y: 0, width: 200, height: 200, text });
  // 2,000 letters each with a combining mark: 4,000 code points, 2,000 characters once joined.
  const joined = 'é'.repeat(2000);
  const copied = readCopied(JSON.stringify({ format: 'hubtask.whiteboard', version: 2, elements: [note('a', joined), note('b', 'x'.repeat(2001)), note('c', 'kurz')] }));
  assert.deepEqual(copied?.elements.map((e) => e.id), ['a', 'c']);
  assert.equal(copied?.tooLong, 1);
  // A table's cell past the bound leaves its table out, counted and said as a note's words are.
  const table = { id: 't', kind: 'TABLE', x: 0, y: 0, width: 160, height: 40, rows: 1, cols: 1, cells: [['x'.repeat(2001)]] };
  assert.equal(readCopied(JSON.stringify({ format: 'hubtask.whiteboard', version: 2, elements: [table] }))?.tooLong, 1);
});
