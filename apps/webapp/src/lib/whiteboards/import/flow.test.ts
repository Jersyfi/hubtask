// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { TransportError, type WhiteboardConversion } from '@hubtask/sync-engine';
import type { Element } from '@hubtask/whiteboard';

import { ImportFlow, bringIn, isTableTooLarge, overflowOf, passes, placedAt, placesItself, reportOf, titleOf, tooManyOf, type FlowHost, type Target, type ValuesAs } from './flow.ts';

const conversion = (elements: number, extra: Partial<WhiteboardConversion> = {}): WhiteboardConversion => ({
  format: 'EXCALIDRAW', title: null, width: 400, height: 200, files: [],
  elements: Array.from({ length: elements }, (_, i) => ({ id: `e${i}`, kind: 'SHAPE', x: i * 10, y: 0, width: 10, height: 10 })) as never,
  counts: [{ kind: 'SHAPE', count: elements }],
  report: { approximated: [{ code: 'outline_replaced', count: 2 }], left_out: [{ code: 'embed_left_out', count: 1 }] },
  ...extra,
});

/** A host that answers as the walk's server would, and writes down what was asked. */
function hostOf(over: Partial<FlowHost> = {}) {
  const asked: string[] = [];
  const placed: string[] = [];
  const host: FlowHost = {
    fileLimit: () => 1000,
    room: (target: Target) => (target === 'this' ? { objects: 10, files: 1 } : { objects: 5000, files: 500 }),
    upload: async (file, _key, _signal, _progress, passed) => { asked.push(`upload ${file.name}`); passed('staged', 'm1'); passed('sent', 'm1'); return { id: 'm1', status: 'READY' }; },
    confirm: async (id) => { asked.push(`confirm ${id}`); return { id, status: 'READY' }; },
    convert: async (id, valuesAs?: ValuesAs) => { asked.push(`convert ${id}${valuesAs ? ` ${valuesAs}` : ''}`); return conversion(3); },
    place: (files) => placed.push(...files.map((f) => f.name)),
    put: async (_c, target) => { asked.push(`put ${target}`); return true; },
    failure: (error) => ({ text: String((error as Error).message), canRetry: (error as Error).message === 'busy' }),
    words: { empty: 'empty', tooLarge: (limit) => `over ${limit}`, held: 'held', stillWorking: 'still working' },
    changed: () => {},
    ...over,
  };
  return { host, asked, placed };
}

const file = (name: string, type = '', size = 10) => new File([new Uint8Array(size)], name, { type });
const settled = () => new Promise((done) => setTimeout(done, 0));

test('a picture and a PDF leave for the board\'s placing; an SVG and every other file are read by the server', () => {
  for (const type of ['image/png', 'image/jpeg', 'image/gif', 'image/webp', 'application/pdf']) assert.equal(placesItself(type), true, type);
  for (const type of ['image/svg+xml', '', 'application/json', 'text/csv', 'application/zip', 'image/heic']) assert.equal(placesItself(type), false, type);
  const { host, asked, placed } = hostOf();
  const flow = new ImportFlow(host);
  flow.choose(file('photo.png', 'image/png'));
  assert.deepEqual(placed, ['photo.png']);
  assert.equal(flow.state.isClosed, true);
  assert.deepEqual(asked, [], 'nothing is uploaded or converted for it');
});

test('a file is uploaded once and read; the preview holds its objects', async () => {
  const { host, asked } = hostOf();
  const flow = new ImportFlow(host);
  assert.equal(flow.state.step, 'source');
  flow.next('notes');
  assert.equal(flow.state.step, 'file');
  assert.equal(flow.state.tile, 'notes');
  flow.choose(file('flow.excalidraw'));
  assert.equal(flow.state.step, 'converting');
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.equal(flow.state.conversion?.elements.length, 3);
  assert.deepEqual(asked, ['upload flow.excalidraw', 'convert m1']);
  await flow.put();
  assert.deepEqual(asked, ['upload flow.excalidraw', 'convert m1', 'put this']);
  assert.equal(flow.state.isClosed, true);
});

test('an empty file and one past the installation\'s limit are refused before a byte leaves, with no Try again', () => {
  const { host, asked } = hostOf();
  const flow = new ImportFlow(host);
  flow.choose(file('empty.json', 'application/json', 0));
  assert.deepEqual(flow.state.failure, { text: 'empty', canRetry: false });
  flow.choose(file('big.json', 'application/json', 1001));
  assert.equal(flow.state.step, 'failed');
  assert.deepEqual(flow.state.failure, { text: 'over 1000', canRetry: false });
  assert.deepEqual(asked, []);
});

test('a busy server is said with Try again, which reads the upload again without sending its bytes', async () => {
  let busy = true;
  const { host, asked } = hostOf({
    convert: async (id) => { asked.push(`convert ${id}`); if (busy) { busy = false; throw new Error('busy'); } return conversion(3); },
  });
  const flow = new ImportFlow(host);
  flow.choose(file('flow.drawio'));
  await settled();
  assert.equal(flow.state.step, 'failed');
  assert.deepEqual(flow.state.failure, { text: 'busy', canRetry: true });
  flow.retry();
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.deepEqual(asked, ['upload flow.drawio', 'convert m1', 'convert m1']);
});

test('a file the scanner holds is said held by its refusal; Try again converts it once cleared, without a second upload', async () => {
  let cleared = false;
  const { host, asked } = hostOf({
    upload: async () => { asked.push('upload'); return { id: 'm1', status: 'PENDING_SCAN' }; },
    convert: async (id) => {
      asked.push(`convert ${id}`);
      if (!cleared) throw Object.assign(new Error('conflict'), { status: 409, detailCode: 'whiteboards.convert_file_held' });
      return conversion(3);
    },
  });
  const flow = new ImportFlow(host);
  flow.choose(file('board.json', 'application/json'));
  await settled();
  assert.deepEqual(flow.state.failure, { text: 'held', canRetry: true });
  assert.deepEqual(asked, ['upload', 'convert m1']);
  cleared = true;
  flow.retry();
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.deepEqual(asked, ['upload', 'convert m1', 'convert m1']);
});

/** A failure as the engine hands it over, with its own answer to whether trying again can pass. */
const transport = (status: number | undefined, kind: 'problem' | 'timeout' | 'offline' | 'malformed' = 'problem', detailCode?: string) =>
  new TransportError(kind, { status, detailCode });

test('a failure passes when the engine says trying again can pass, the reading slot was busy or cut short, or the server still works on the key', () => {
  for (const error of [transport(429), transport(503), transport(500), transport(undefined, 'offline'), transport(undefined, 'timeout'), { detailCode: 'whiteboards.convert_busy' }, { detailCode: 'whiteboards.convert_timeout' }, transport(409, 'problem', 'idempotency.in_progress')]) {
    assert.equal(passes(error), true, JSON.stringify(error) + String((error as Error).message));
  }
  for (const error of [transport(422, 'problem', 'whiteboards.convert_file_unsafe'), transport(403), transport(409, 'problem', 'idempotency.key_reused'), transport(undefined, 'malformed'), new Error('thrown by the screen'), undefined]) {
    assert.equal(passes(error), false, String((error as Error | undefined)?.message));
  }
});

test('a staging the limiter refused is sent again by Try again under the same key, so the server makes no second staging', async () => {
  let refused = true;
  const keys: string[] = [];
  const { host, asked } = hostOf({
    upload: async (f, key) => {
      asked.push(`upload ${f.name}`);
      keys.push(key);
      if (refused) { refused = false; throw transport(429); }
      return { id: 'm1', status: 'READY' };
    },
    failure: (error) => ({ text: 'too many', canRetry: passes(error) }),
  });
  const flow = new ImportFlow(host);
  flow.choose(file('flow.drawio'));
  await settled();
  assert.equal(flow.state.step, 'failed');
  assert.deepEqual(flow.state.failure, { text: 'too many', canRetry: true });
  assert.deepEqual(asked, ['upload flow.drawio'], 'nothing is sent again by itself');
  flow.retry();
  assert.equal(flow.state.phase, 'upload');
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.deepEqual(asked, ['upload flow.drawio', 'upload flow.drawio', 'convert m1']);
  assert.equal(keys.length, 2);
  assert.equal(keys[0], keys[1], 'Try again sent the upload under a new key');
  // Another file is another upload, under a key of its own.
  flow.back();
  flow.choose(file('other.drawio'));
  await settled();
  assert.notEqual(keys[2], keys[0]);
});

// A first attempt that runs on past the deadline while the server goes on: it fails as a timeout,
// its repeat under the same key finds it still running and says so in its own words, and Try
// again gets the finished answer.
test('a staging past the deadline fails, its repeat says the server still works on it, and Try again gets its answer under the same key', async () => {
  const keys: string[] = [];
  const answers: (TransportError | 'READY')[] = [transport(undefined, 'timeout'), transport(409, 'problem', 'idempotency.in_progress'), 'READY'];
  const { host, asked } = hostOf({
    upload: async (f, key) => {
      asked.push(`upload ${f.name}`);
      keys.push(key);
      const answer = answers.shift();
      if (answer instanceof TransportError) throw answer;
      return { id: 'm1', status: 'READY' };
    },
    failure: (error) => ({ text: 'rendered', canRetry: passes(error) }),
  });
  const flow = new ImportFlow(host);
  flow.choose(file('flow.drawio'));
  await settled();
  assert.equal(flow.state.step, 'failed');
  assert.deepEqual(flow.state.failure, { text: 'rendered', canRetry: true }, 'the deadline is a failure of its own');
  flow.retry();
  await settled();
  assert.deepEqual(flow.state.failure, { text: 'still working', canRetry: true, isWorking: true });
  flow.retry();
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.deepEqual(asked, ['upload flow.drawio', 'upload flow.drawio', 'upload flow.drawio', 'convert m1']);
  assert.deepEqual(new Set(keys).size, 1, 'Try again asked under a new key, which the finished answer is not stored under');
});

/**
 * A host whose upload stages m1 and sends its bytes, then fails its confirmation as `confirming`
 * says; the confirmation asked again answers `again` in turn.
 */
function confirmingHost(confirming: TransportError, again: (TransportError | 'READY')[]) {
  const keys: string[] = [];
  const confirmed: string[] = [];
  const hosted = hostOf({
    upload: async (f, key, _signal, _progress, passed) => {
      hosted.asked.push(`upload ${f.name}`);
      keys.push(key);
      passed('staged', 'm1');
      passed('sent', 'm1');
      throw confirming;
    },
    confirm: async (id, key) => {
      hosted.asked.push(`confirm ${id}`);
      confirmed.push(key);
      const answer = again.shift();
      if (answer instanceof TransportError) throw answer;
      return { id, status: 'READY' };
    },
    failure: (error) => ({ text: String((error as Error).message), canRetry: passes(error) }),
  });
  return { ...hosted, keys, confirmed };
}

test('a confirmation that timed out is asked again by Try again alone, each time under a fresh key, then read; nothing sent twice', async () => {
  const { host, asked, keys, confirmed } = confirmingHost(transport(undefined, 'timeout'), [transport(undefined, 'timeout'), 'READY']);
  const flow = new ImportFlow(host);
  flow.choose(file('flow.drawio'));
  await settled();
  assert.equal(flow.state.failure?.canRetry, true);
  flow.retry();
  assert.equal(flow.state.phase, 'upload');
  await settled();
  assert.equal(flow.state.step, 'failed');
  assert.equal(flow.state.failure?.canRetry, true);
  flow.retry();
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.deepEqual(asked, ['upload flow.drawio', 'confirm m1', 'confirm m1', 'convert m1'], 'no second staging and no bytes sent again');
  assert.equal(new Set([keys[0], ...confirmed]).size, 3, 'a confirmation was asked again under a key used before');
});

test('bytes that could not be sent are sent again by Try again under a new key, so an address past its window is not handed back', async () => {
  let failing = true;
  const keys: string[] = [];
  const hosted = hostOf({
    upload: async (f, key, _signal, _progress, passed) => {
      hosted.asked.push(`upload ${f.name}`);
      keys.push(key);
      const id = failing ? 'm1' : 'm2';
      passed('staged', id);
      if (failing) { failing = false; throw transport(undefined, 'offline'); }
      passed('sent', id);
      return { id, status: 'READY' };
    },
    failure: (error) => ({ text: String((error as Error).message), canRetry: passes(error) }),
  });
  const flow = new ImportFlow(hosted.host);
  flow.choose(file('flow.drawio'));
  await settled();
  assert.equal(flow.state.failure?.canRetry, true);
  flow.retry();
  assert.equal(flow.state.phase, 'upload');
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.deepEqual(hosted.asked, ['upload flow.drawio', 'upload flow.drawio', 'convert m2']);
  assert.notEqual(keys[1], keys[0]);
});

test('bytes the store refused after the staging, its address expired, offer Try again, which stages anew under a new key', async () => {
  let failing = true;
  const keys: string[] = [];
  const hosted = hostOf({
    upload: async (f, key, _signal, _progress, passed) => {
      hosted.asked.push(`upload ${f.name}`);
      keys.push(key);
      const id = failing ? 'm1' : 'm2';
      passed('staged', id);
      if (failing) { failing = false; throw transport(403); }
      passed('sent', id);
      return { id, status: 'READY' };
    },
    failure: (error) => ({ text: String((error as Error).message), canRetry: passes(error) }),
  });
  const flow = new ImportFlow(hosted.host);
  flow.choose(file('flow.drawio'));
  await settled();
  assert.equal(flow.state.step, 'failed');
  assert.equal(flow.state.failure?.canRetry, true, 'a transfer refused after the staging offers no Try again');
  flow.retry();
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.deepEqual(hosted.asked, ['upload flow.drawio', 'upload flow.drawio', 'convert m2']);
  assert.notEqual(keys[1], keys[0]);
});

test('a refusal of the server is the failed state with its words; Choose another file goes back to the file', async () => {
  const { host } = hostOf({ convert: async () => { throw new Error('unknown kind'); } });
  const flow = new ImportFlow(host);
  flow.choose(file('notes.bin'));
  await settled();
  assert.deepEqual(flow.state.failure, { text: 'unknown kind', canRetry: false });
  flow.back();
  assert.equal(flow.state.step, 'file');
  assert.equal(flow.state.failure, undefined);
});

test('values are read again as the person chooses, from the same upload', async () => {
  const { host, asked } = hostOf({ convert: async (id, valuesAs) => { asked.push(`convert ${id} ${valuesAs ?? 'TABLE'}`); return conversion(2, { format: 'CSV' }); } });
  const flow = new ImportFlow(host);
  flow.choose(file('retro.csv', 'text/csv'));
  await settled();
  flow.valuesAs('NOTE_PER_ROW');
  assert.equal(flow.state.step, 'converting');
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.equal(flow.state.valuesAs, 'NOTE_PER_ROW');
  assert.deepEqual(asked, ['upload retro.csv', 'convert m1 TABLE', 'convert m1 NOTE_PER_ROW']);
});

/** A refusal as the engine hands it over. */
const refusal = (detailCode: string) => Object.assign(new Error(detailCode), { detailCode });

test('values past a table\'s bounds are refused with a way to read them as one note per row, from the same upload', async () => {
  const { host, asked } = hostOf({
    convert: async (id, valuesAs) => {
      asked.push(`convert ${id} ${valuesAs ?? 'TABLE'}`);
      if (!valuesAs) throw refusal('whiteboards.convert_table_too_large');
      return conversion(40, { format: 'CSV' });
    },
    failure: (error) => ({ text: 'too large', canRetry: false, ...(isTableTooLarge(error) ? { asNotes: true } : {}) }),
  });
  const flow = new ImportFlow(host);
  flow.choose(file('wide.csv', 'text/csv'));
  await settled();
  assert.equal(flow.state.step, 'failed');
  assert.equal(flow.state.failure?.asNotes, true);
  flow.asNotes();
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.equal(flow.state.valuesAs, 'NOTE_PER_ROW');
  assert.deepEqual(asked, ['upload wide.csv', 'convert m1 TABLE', 'convert m1 NOTE_PER_ROW'], 'no second upload');
  assert.equal(isTableTooLarge(refusal('whiteboards.convert_busy')), false);
});

test('a re-read the server refuses keeps the preview it would have replaced, and says the refusal there', async () => {
  const { host } = hostOf({
    convert: async (_id, valuesAs) => {
      if (valuesAs === 'NOTE_PER_CELL') throw refusal('whiteboards.convert_too_many_elements');
      return conversion(2, { format: 'CSV' });
    },
    failure: () => ({ text: 'too many', canRetry: false }),
  });
  const flow = new ImportFlow(host);
  flow.choose(file('retro.csv', 'text/csv'));
  await settled();
  const shown = flow.state.conversion;
  flow.valuesAs('NOTE_PER_CELL');
  await settled();
  assert.equal(flow.state.step, 'preview');
  assert.equal(flow.state.conversion, shown);
  assert.equal(flow.state.valuesAs, 'TABLE', 'the choice shows what the preview holds');
  assert.equal(flow.state.failure?.text, 'too many');
  flow.valuesAs('NOTE_PER_ROW');
  await settled();
  assert.equal(flow.state.failure, undefined, 'a re-read that passes clears it');
});

test('Back from the file step shows the sources again', () => {
  const flow = new ImportFlow(hostOf().host);
  flow.next('drawio');
  assert.equal(flow.state.step, 'file');
  flow.toSource();
  assert.equal(flow.state.step, 'source');
});

test('Cancel stops the upload or the reading, and an answer that arrives later is let fall', async () => {
  let release!: () => void;
  const { host } = hostOf({ convert: (_id, _v, signal) => new Promise((done, fail) => { release = () => done(conversion(3)); signal.addEventListener('abort', () => fail(new Error('aborted'))); }) });
  const flow = new ImportFlow(host);
  flow.choose(file('flow.tldr'));
  await settled();
  assert.equal(flow.state.phase, 'read');
  flow.cancel();
  release();
  await settled();
  assert.equal(flow.state.step, 'file');
  assert.equal(flow.state.conversion, undefined);
  assert.equal(flow.state.failure, undefined);
});

test('Cancel and Close stop a confirmation asked again', async () => {
  for (const stop of ['cancel', 'close'] as const) {
    const signals: AbortSignal[] = [];
    const { host } = confirmingHost(transport(undefined, 'timeout'), []);
    host.confirm = (_id, _key, signal) => new Promise((_done, fail) => { signals.push(signal); signal.addEventListener('abort', () => fail(new Error('aborted'))); });
    const flow = new ImportFlow(host);
    flow.choose(file('flow.drawio'));
    await settled();
    flow.retry();
    await settled();
    assert.equal(signals.length, 1);
    flow[stop]();
    assert.equal(signals[0]?.aborted, true, `${stop} left the confirmation running`);
  }
});

test('a result past the target\'s room offers no Put: nothing is cut, and a new board may still take it', async () => {
  const { host, asked } = hostOf({ convert: async () => conversion(11) });
  const flow = new ImportFlow(host);
  flow.choose(file('big.excalidraw'));
  await settled();
  assert.deepEqual(flow.overflow(), { kind: 'objects', found: 11, room: 10 });
  await flow.put();
  assert.equal(flow.state.isClosed, false);
  assert.ok(!asked.some((each) => each.startsWith('put')));
  flow.target('new');
  assert.equal(flow.overflow(), undefined);
  await flow.put();
  assert.ok(asked.includes('put new'));
  assert.deepEqual(overflowOf({ elements: [], files: [{}, {}] as never }, { objects: 5, files: 1 }), { kind: 'files', found: 2, room: 1 });
  assert.deepEqual(overflowOf({ elements: [{}] as never, files: [] }, { objects: -3, files: 1 }), { kind: 'objects', found: 1, room: 0 });
});

test('the counts are said in the scene\'s order of kinds, a kind this build does not know last', () => {
  const report = reportOf({ counts: [{ kind: 'IMAGE', count: 1 }, { kind: 'GADGET', count: 2 }, { kind: 'FRAME', count: 2 }, { kind: 'TEXT', count: 9 }, { kind: 'CONNECTOR', count: 14 }, { kind: 'SHAPE', count: 18 }], report: { approximated: [], left_out: [] } });
  assert.deepEqual(report.counts.map((each) => each.kind), ['SHAPE', 'CONNECTOR', 'TEXT', 'FRAME', 'IMAGE', 'GADGET']);
});

test('the report groups what came in by kind, what was approximated and what was left out', () => {
  const report = reportOf({ counts: [{ kind: 'SHAPE', count: 18 }, { kind: 'CONNECTOR', count: 14 }, { kind: 'TEXT', count: 0 }], report: { approximated: [{ code: 'outline_replaced', count: 3 }], left_out: [] } });
  assert.equal(report.brought, 32);
  assert.deepEqual(report.counts.map((each) => each.kind), ['SHAPE', 'CONNECTOR']);
  assert.equal(report.approximated.length, 1);
  assert.equal(report.leftOut.length, 0);
});

test('the objects put get new identifiers, keep their connectors and groups, and stand centred where things land', () => {
  const elements = [
    { id: 'a', kind: 'SHAPE', x: 0, y: 0, width: 100, height: 100, group: 'g' },
    { id: 'b', kind: 'SHAPE', x: 200, y: 0, width: 100, height: 100, group: 'g' },
    { id: 'c', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 },
  ] as Element[];
  let n = 0;
  const put = placedAt(elements, { x: 1000, y: 500 }, () => `n${(n += 1)}`);
  assert.deepEqual(put.map((e) => e.id), ['n1', 'n2', 'n3']);
  assert.equal(put[2]!.from, 'n1');
  assert.equal(put[2]!.to, 'n2');
  assert.equal(put[0]!.group, put[1]!.group);
  assert.notEqual(put[0]!.group, 'g');
  assert.deepEqual([put[0]!.x, put[0]!.y, put[1]!.x], [850, 450, 1050]);
});

test('a new board is named by the file\'s own title, else by the file\'s name', () => {
  assert.equal(titleOf(' Anmeldefluss ', 'x.drawio'), 'Anmeldefluss');
  assert.equal(titleOf(null, 'Roadmap-2026.excalidraw'), 'Roadmap-2026');
  assert.equal(titleOf(undefined, 'Plan.whiteboard.zip'), 'Plan');
  assert.equal(titleOf(undefined, 'v1.2 plan.drawio'), 'v1.2 plan');
  assert.equal(titleOf('', '.canvas'), '.canvas');
});

// UC-CNV-11 check 5: a file past what a board holds is said with its numbers, as scene import draws it.
test('a refusal for too many objects gives its numbers; any other refusal gives none', () => {
  assert.deepEqual(tooManyOf({ detailCode: 'whiteboards.convert_too_many_elements', params: { found: '7412', room: '5000', maximum: '5000' } }), { found: 7412, room: 5000 });
  assert.equal(tooManyOf({ detailCode: 'whiteboards.convert_too_many_files', params: { found: '600', maximum: '500' } }), undefined);
  assert.equal(tooManyOf({ detailCode: 'whiteboards.convert_too_many_elements', params: {} }), undefined);
  assert.equal(tooManyOf(new Error('offline')), undefined);
});

test('Next without a tile chosen leads to the file step with no way said', () => {
  const { host } = hostOf();
  const flow = new ImportFlow(host);
  assert.equal(flow.state.tile, undefined);
  flow.next(undefined);
  assert.equal(flow.state.step, 'file');
  assert.equal(flow.state.tile, undefined);
});

// The server counts a board's files as they are placed (`whiteboards.placeMedia`), before the objects
// are put: the board's count follows each placement, so it never stands below the server's, whether
// the put then succeeds or is refused.
for (const isPutTaken of [true, false]) {
  test(`an import's pictures are counted as each is placed, before the put, which ${isPutTaken ? 'succeeds' : 'is refused'}`, async () => {
    const elements = [
      { id: 'i1', kind: 'IMAGE', x: 0, y: 0, width: 10, height: 10, media_id: 'm1' },
      { id: 'i2', kind: 'IMAGE', x: 0, y: 0, width: 10, height: 10, media_id: 'm1' },
      { id: 'f1', kind: 'FILE', x: 0, y: 0, width: 10, height: 10, media_id: 'm2' },
      { id: 'f2', kind: 'FILE', x: 0, y: 0, width: 10, height: 10, media_id: 'm3' },
    ] as Element[];
    const said: string[] = [];
    const brought = await bringIn(elements, new Set(), {
      place: async (id) => { if (id === 'm3') throw new Error('refused'); },
      placed: () => said.push('counted'),
      put: () => { said.push('put'); return isPutTaken; },
    });
    assert.deepEqual(said, ['counted', 'counted', 'put']);
    assert.equal(brought.isPut, isPutTaken);
    assert.deepEqual(brought.unplaced, ['m3']);
  });
}

// The server holds a file placed twice on a board once (`AttachWhiteboardMedia`): a put refused and
// pressed again places the pictures again, and the board counts each once.
test('a put refused and tried again counts each picture placed once', async () => {
  const elements = [
    { id: 'i1', kind: 'IMAGE', x: 0, y: 0, width: 10, height: 10, media_id: 'm1' },
    { id: 'f1', kind: 'FILE', x: 0, y: 0, width: 10, height: 10, media_id: 'm2' },
  ] as Element[];
  const counted = new Set<string>();
  const said: string[] = [];
  const steps = (isTaken: boolean) => ({ place: async () => {}, placed: () => said.push('counted'), put: () => isTaken });
  assert.equal((await bringIn(elements, counted, steps(false))).isPut, false);
  assert.equal((await bringIn(elements, counted, steps(true))).isPut, true);
  assert.deepEqual(said, ['counted', 'counted']);
});

test('an import puts its objects as the board holds them: an office file named by the board\'s own copy (UC-CNV-08 check 2)', async () => {
  const elements = [
    { id: 'i1', kind: 'IMAGE', x: 0, y: 0, width: 10, height: 10, media_id: 'm1' },
    { id: 'f1', kind: 'FILE', x: 0, y: 0, width: 10, height: 10, media_id: 'plan' },
  ] as Element[];
  let put: readonly Element[] = [];
  await bringIn(elements, new Set(), {
    place: async (id) => ({ placed_media_id: id === 'plan' ? 'own-plan' : id }),
    placed: () => {},
    put: (placed) => { put = placed; return true; },
  });
  assert.deepEqual(put.map((e) => e.media_id), ['m1', 'own-plan']);
});

test('the flow hands the same placed pictures to every put of its preview', async () => {
  const sets: Set<string>[] = [];
  let isTaken = false;
  const { host } = hostOf({ put: async (_c, _target, _name, placed) => { sets.push(placed); return isTaken; } });
  const flow = new ImportFlow(host);
  flow.choose(file('drawing.excalidraw'));
  await settled();
  await flow.put();
  assert.equal(flow.state.isClosed, false);
  isTaken = true;
  await flow.put();
  assert.equal(flow.state.isClosed, true);
  assert.equal(sets.length, 2);
  assert.ok(sets[0] instanceof Set);
  assert.equal(sets[0], sets[1]);
});
