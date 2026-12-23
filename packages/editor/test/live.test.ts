// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import { test } from 'node:test';

import * as decoding from 'lib0/decoding';
import * as encoding from 'lib0/encoding';
import * as awarenessProtocol from 'y-protocols/awareness';
import * as Y from 'yjs';

import { LiveDocument, SEED_MAX_BYTES, UPDATE_MAX_BYTES, type KeptRecords, type LiveDocumentOptions, type LiveMoved, type LiveSocket, type UpdateKeeper } from '../src/live.ts';

/** A socket the test plays the server for: what the client sends is kept, what it gets is pushed. */
class FakeSocket implements LiveSocket {
  binaryType = '';
  readyState = 0;
  onopen: ((event: unknown) => void) | null = null;
  onmessage: ((event: { data: unknown }) => void) | null = null;
  onclose: ((event: { code: number; reason?: string }) => void) | null = null;
  onerror: ((event: unknown) => void) | null = null;
  readonly sent: Uint8Array[] = [];
  send(data: Uint8Array) { this.sent.push(data); }
  close() { this.readyState = 3; }
  open() { this.readyState = 1; this.onopen?.({}); }
  push(message: Uint8Array) { this.onmessage?.({ data: message.buffer.slice(message.byteOffset, message.byteOffset + message.byteLength) }); }
  drop(code = 1006, reason = '') { this.readyState = 3; this.onclose?.({ code, reason }); }
}

/** The server's state vector request (sync step one with an empty vector), as presentation/realtime sends it. */
function serverStep1(): Uint8Array {
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, 0);
  encoding.writeVarUint(encoder, 0);
  encoding.writeVarUint8Array(encoder, new Uint8Array([0]));
  return encoding.toUint8Array(encoder);
}

/** The updates a client sent, in the order it sent them, as the server stores them. */
function updatesIn(sent: readonly Uint8Array[]): Uint8Array[] {
  const out: Uint8Array[] = [];
  for (const message of sent) {
    const decoder = decoding.createDecoder(message);
    if (decoding.readVarUint(decoder) !== 0) continue;
    const kind = decoding.readVarUint(decoder);
    if (kind === 1 || kind === 2) out.push(decoding.readVarUint8Array(decoder));
  }
  return out;
}

const flush = () => new Promise((resolve) => setImmediate(resolve));

test('two writers at once both keep their words (UC-DOC-02 check 2)', async () => {
  const sockets = [new FakeSocket(), new FakeSocket()];
  const docs = [new Y.Doc(), new Y.Doc()];
  const live = docs.map((doc, at) => new LiveDocument(doc, { open: () => sockets[at]!, writable: true }));
  await flush();
  sockets.forEach((socket) => socket.open());
  docs[0]!.getText('t').insert(0, 'Anna ');
  docs[1]!.getText('t').insert(0, 'Bert ');
  // The server relays each writer's update to the other.
  for (const update of updatesIn(sockets[0]!.sent)) Y.applyUpdate(docs[1]!, update);
  for (const update of updatesIn(sockets[1]!.sent)) Y.applyUpdate(docs[0]!, update);
  assert.equal(docs[0]!.getText('t').toString(), docs[1]!.getText('t').toString());
  assert.match(docs[0]!.getText('t').toString(), /Anna/u);
  assert.match(docs[0]!.getText('t').toString(), /Bert/u);
  live.forEach((each) => each.destroy());
});

test('words typed offline join the page when the device is back (UC-DOC-02 check 3)', async () => {
  const first = new FakeSocket();
  const second = new FakeSocket();
  const opened = [first, second];
  const doc = new Y.Doc();
  let retry: (() => void) | undefined;
  const live = new LiveDocument(doc, { open: () => opened.shift()!, writable: true, schedule: (run) => { retry = run; return () => {}; } });
  await flush();
  first.open();
  first.drop();
  assert.equal(live.status, 'offline');
  doc.getText('t').insert(0, 'typed in the tunnel');
  retry?.();
  await flush();
  second.open();
  // The server asks with its empty state vector; the writer answers with everything it holds.
  second.push(serverStep1());
  const server = new Y.Doc();
  for (const update of updatesIn(second.sent)) Y.applyUpdate(server, update);
  assert.equal(server.getText('t').toString(), 'typed in the tunnel');
  live.destroy();
});

test('a writer\'s hand-out ends with the server\'s state vector; a reader, sent none, is synced at the first message and never handed out', async (t) => {
  const source = new Y.Doc();
  source.getText('t').insert(0, 'handed out');
  const update = Y.encodeStateAsUpdate(source);
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, 0);
  encoding.writeVarUint(encoder, 2);
  encoding.writeVarUint8Array(encoder, update);
  const handedOut = encoding.toUint8Array(encoder);
  for (const writable of [false, true]) {
    const socket = new FakeSocket();
    const live = new LiveDocument(new Y.Doc(), { open: () => socket, writable });
    t.after(() => live.destroy());
    await flush();
    socket.open();
    socket.push(handedOut);
    await flush();
    assert.equal(live.synced, !writable);
    assert.equal(live.isHandedOut, false, `a ${writable ? 'writer' : 'reader'}'s hand-out ended before the state vector`);
    // The server asks only a writer for what it holds (presentation/realtime, `start`).
    if (writable) socket.push(serverStep1());
    else socket.push(handedOut);
    await flush();
    assert.equal(live.isHandedOut, writable, writable ? 'a writer\'s hand-out did not end with the state vector' : 'a reader\'s hand-out ended without a state vector');
  }
});

test('a reader sends no update, and a writer answers the server\'s request for a snapshot', async () => {
  const socket = new FakeSocket();
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => socket, writable: false });
  await flush();
  socket.open();
  socket.push(serverStep1());
  doc.getText('t').insert(0, 'not sent');
  assert.deepEqual(updatesIn(socket.sent), []);
  live.destroy();

  const writerSocket = new FakeSocket();
  const writer = new LiveDocument(new Y.Doc(), { open: () => writerSocket, writable: true });
  await flush();
  writerSocket.open();
  const due = encoding.createEncoder();
  encoding.writeVarUint(due, 101);
  encoding.writeVarUint(due, 7);
  writerSocket.push(encoding.toUint8Array(due));
  const answer = decoding.createDecoder(writerSocket.sent.at(-1)!);
  assert.equal(decoding.readVarUint(answer), 100);
  assert.equal(decoding.readVarUint(answer), 7);
  writer.destroy();
});

test('a writer knows whether the server handed out nothing, whatever it put before the answer', async () => {
  const empty = new FakeSocket();
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => empty, writable: true });
  await flush();
  empty.open();
  doc.getText('t').insert(0, 'put before the answer');
  empty.push(serverStep1());
  assert.equal(live.handedEmpty, true);
  live.destroy();

  const held = new Y.Doc();
  held.getText('t').insert(0, 'the server\'s');
  const socket = new FakeSocket();
  const other = new LiveDocument(new Y.Doc(), { open: () => socket, writable: true });
  await flush();
  socket.open();
  for (const message of serverOpening(Y.encodeStateAsUpdate(held))) socket.push(message);
  assert.equal(other.handedEmpty, false);
  other.destroy();
});

/** The server's opening of a connection: its snapshot as sync step two, then its empty state vector. */
function serverOpening(state: Uint8Array): Uint8Array[] {
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, 0);
  encoding.writeVarUint(encoder, 1);
  encoding.writeVarUint8Array(encoder, state);
  return [encoding.toUint8Array(encoder), serverStep1()];
}

// SY-F's measurement: writers of a long page reconnecting append what the server lacks, not the
// whole page each - the log grows by the offline words, and a writer with none adds a few bytes.
test('a reconnecting writer sends only what the server lacks (offline-sync.md SY-F)', async () => {
  const page = new Y.Doc();
  const text = page.getText('t');
  for (let at = 0; at < 2_000; at++) text.insert(text.length, `Paragraph ${at} of a long page, written by many hands. `);
  const state = Y.encodeStateAsUpdate(page);
  const writers = 20;
  const server = new Y.Doc();
  Y.applyUpdate(server, state);
  let appended = 0;
  let largest = 0;
  for (let writer = 0; writer < writers; writer++) {
    const doc = new Y.Doc();
    Y.applyUpdate(doc, state);
    const first = new FakeSocket();
    const second = new FakeSocket();
    const opened = [first, second];
    let retry: (() => void) | undefined;
    const live = new LiveDocument(doc, { open: () => opened.shift()!, writable: true, schedule: (run) => { retry = run; return () => {}; } });
    await flush();
    first.open();
    first.drop();
    // Every other writer typed in the tunnel.
    if (writer % 2 === 0) doc.getText('t').insert(0, `w${writer} `);
    retry?.();
    await flush();
    second.open();
    for (const message of serverOpening(Y.encodeStateAsUpdate(server))) second.push(message);
    const sent = updatesIn(second.sent);
    const bytes = sent.reduce((sum, update) => sum + update.byteLength, 0);
    appended += bytes;
    largest = Math.max(largest, bytes);
    for (const update of sent) Y.applyUpdate(server, update);
    assert.equal(server.getText('t').toString().includes(writer % 2 === 0 ? `w${writer} ` : 'Paragraph 1999'), true);
    live.destroy();
  }
  // The whole page was about 110 KB; resending it would append writers × that.
  assert.ok(state.byteLength > 100_000, `the page is ${state.byteLength} bytes`);
  assert.ok(largest < 200, `the largest reconnect sent ${largest} bytes`);
  assert.ok(appended < writers * 200, `the log grew by ${appended} bytes for ${writers} reconnects`);
  for (let writer = 0; writer < writers; writer += 2) assert.match(server.getText('t').toString(), new RegExp(`w${writer} `, 'u'));
});

test('a writer told it writes too fast reconnects no sooner than the server says', async () => {
  const socket = new FakeSocket();
  const waits: number[] = [];
  const live = new LiveDocument(new Y.Doc(), {
    open: () => socket,
    writable: true,
    schedule: (_run, ms) => { waits.push(ms); return () => {}; },
  });
  await flush();
  socket.open();
  socket.drop(4429, 'realtime.too_fast:45');
  assert.deepEqual(waits, [45_000]);
  live.destroy();
});

const sameBytes = (a: Uint8Array, b: Uint8Array) => a.byteLength === b.byteLength && a.every((byte, at) => byte === b[at]);

/**
 * A keeper in memory, as the application's store would hold it across a reload: each tab's
 * records under its own owner (`unsentdocs.ts`, `keeperIn`). `kept` is every tab's records.
 */
function keeper() {
  const groups = new Map<number | undefined, KeptRecords>();
  return {
    groups,
    get kept() { return [...groups.values()].flatMap((group) => group.updates); },
    load: async () => [...groups.values()],
    save: async (owner: number, updates: readonly Uint8Array[], counts: readonly number[], generation?: number) => {
      if (updates.length === 0) groups.delete(owner);
      else groups.set(owner, { owner, updates: [...updates], counts: [...counts], ...(generation === undefined ? {} : { generation }) });
    },
    // As the web app's keeper: a tab's key is forgotten only while it holds what was read.
    forget: async (seen: KeptRecords) => {
      const held = groups.get(seen.owner);
      const now = held?.updates;
      if (now && held?.generation === seen.generation && now.length === seen.updates.length && now.every((update, at) => sameBytes(update, seen.updates[at]!))) return groups.delete(seen.owner);
      return false;
    },
  };
}

test('words typed offline are kept, survive a reload, and are sent on the next connection', async () => {
  const store = keeper();
  const first = new FakeSocket();
  const counts: number[] = [];
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => first, writable: true, keep: store, onUnsent: (n) => counts.push(n), schedule: () => () => {} });
  await flush();
  first.open();
  first.push(serverStep1());
  first.drop();
  doc.getText('t').insert(0, 'typed on the train');
  await flush();
  assert.equal(live.unsent > 0, true);
  assert.equal(store.kept.length > 0, true, 'the offline words are kept');
  live.destroy();
  doc.destroy();

  // The tab closed and opened again: the kept words are back in the document and go out.
  const second = new FakeSocket();
  const third = new FakeSocket();
  const sockets = [second, third];
  const reopened = new Y.Doc();
  let retry: (() => void) | undefined;
  const again = new LiveDocument(reopened, { open: () => sockets.shift()!, writable: true, keep: store, schedule: (run) => { retry = run; return () => {}; } });
  await flush();
  assert.equal(reopened.getText('t').toString(), 'typed on the train');
  second.open();
  second.push(serverStep1());
  const log = updatesIn(second.sent);
  const server = new Y.Doc();
  for (const update of log) Y.applyUpdate(server, update);
  assert.equal(server.getText('t').toString(), 'typed on the train');
  await flush();
  assert.equal(again.unsent, 0);
  // Sent is not stored: the words stay kept until a hand-out says the server holds them.
  assert.equal(store.kept.length > 0, true, 'sent, the words were no longer kept');
  second.drop();
  retry?.();
  await flush();
  third.open();
  for (const update of log) third.push(step2(update));
  third.push(serverStep1());
  await flush();
  assert.deepEqual(store.kept, [], 'held by the server, the words are still kept');
  again.destroy();
});

/** The server handing out one stored update (sync step two). */
function step2(update: Uint8Array): Uint8Array {
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, 0);
  encoding.writeVarUint(encoder, 1);
  encoding.writeVarUint8Array(encoder, update);
  return encoding.toUint8Array(encoder);
}

test('connections that never open are counted, and one that opens clears the count', async () => {
  const sockets = [new FakeSocket(), new FakeSocket(), new FakeSocket(), new FakeSocket()];
  const opened = [...sockets];
  let retry: () => void = () => {};
  const live = new LiveDocument(new Y.Doc(), { open: () => opened.shift()!, writable: true, schedule: (run) => { retry = run; return () => {}; } });
  await new Promise((resolve) => setTimeout(resolve, 0));
  for (const socket of sockets.slice(0, 3)) {
    // A proxy that does not pass the upgrade: the socket closes without ever opening.
    socket.drop(1006);
    retry();
    await new Promise((resolve) => setTimeout(resolve, 0));
  }
  assert.equal(live.failedAttempts, 3);
  sockets[3]!.open();
  assert.equal(live.failedAttempts, 0);
  live.destroy();
});

test('a socket held without an answer is given up at its deadline and counted as failed', async () => {
  const held = new FakeSocket();
  const next = new FakeSocket();
  const opened = [held, next];
  let expire: () => void = () => {};
  let retry: () => void = () => {};
  const live = new LiveDocument(new Y.Doc(), {
    open: () => opened.shift()!, writable: true,
    schedule: (run) => { retry = run; return () => {}; },
    deadline: (run) => { expire = run; return () => {}; },
  });
  await new Promise((resolve) => setTimeout(resolve, 0));
  assert.equal(live.status, 'connecting');
  // A proxy that takes the upgrade and never answers it: no open, no close.
  expire();
  assert.equal(held.readyState, 3, 'the held socket is closed');
  assert.equal(live.status, 'offline');
  assert.equal(live.failedAttempts, 1);
  retry();
  await new Promise((resolve) => setTimeout(resolve, 0));
  next.open();
  expire();
  assert.equal(live.status, 'connected', 'the deadline of an opened socket changes nothing');
  live.destroy();
});

test('a page left without leaving the document - a reload, a closed tab - tells the others at once, and one back from the browser\'s cache is there again', async () => {
  const socket = new FakeSocket();
  const doc = new Y.Doc();
  const page = new EventTarget();
  const live = new LiveDocument(doc, { open: () => socket, writable: true, page });
  await flush();
  socket.open();
  live.awareness.setLocalState({ name: 'Ada' });
  const other = new awarenessProtocol.Awareness(new Y.Doc());
  const relay = () => {
    for (const message of socket.sent) {
      const decoder = decoding.createDecoder(message);
      if (decoding.readVarUint(decoder) === 1) awarenessProtocol.applyAwarenessUpdate(other, decoding.readVarUint8Array(decoder), 'server');
    }
    socket.sent.length = 0;
  };
  relay();
  assert.deepEqual(other.getStates().get(doc.clientID), { name: 'Ada' });
  page.dispatchEvent(new Event('pagehide'));
  relay();
  assert.equal(other.getStates().has(doc.clientID), false, 'the others still count a page that was left');
  const shown = Object.assign(new Event('pageshow'), { persisted: true });
  page.dispatchEvent(shown);
  relay();
  assert.deepEqual(other.getStates().get(doc.clientID), { name: 'Ada' }, 'a page back from the cache is not there again');
  live.destroy();
  other.destroy();
});

test('leaving cleanly tells the others at once that this device is gone, then closes the socket (specification-client §3.5)', async () => {
  const socket = new FakeSocket();
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => socket, writable: true });
  await flush();
  socket.open();
  live.awareness.setLocalState({ name: 'Ada' });
  // Another device, as the server relays this one's awareness to it.
  const other = new awarenessProtocol.Awareness(new Y.Doc());
  const relay = () => {
    for (const message of socket.sent) {
      const decoder = decoding.createDecoder(message);
      if (decoding.readVarUint(decoder) === 1) awarenessProtocol.applyAwarenessUpdate(other, decoding.readVarUint8Array(decoder), 'server');
    }
    socket.sent.length = 0;
  };
  relay();
  assert.deepEqual(other.getStates().get(doc.clientID), { name: 'Ada' });
  let sentWhileOpen = false;
  const send = socket.send.bind(socket);
  socket.send = (data) => { sentWhileOpen ||= socket.readyState === 1; send(data); };
  live.destroy();
  assert.ok(sentWhileOpen, 'nothing was sent before the socket closed');
  relay();
  const isGone = !other.getStates().has(doc.clientID);
  other.destroy();
  assert.ok(isGone, 'the others still see this device');
  assert.equal(socket.readyState, 3);
});

/** The awareness updates among what a socket sent, each as the server relays it. */
function awarenessIn(sent: readonly Uint8Array[]): Uint8Array[] {
  const out: Uint8Array[] = [];
  for (const message of sent) {
    const decoder = decoding.createDecoder(message);
    if (decoding.readVarUint(decoder) === 1) out.push(decoding.readVarUint8Array(decoder));
  }
  return out;
}

/** An awareness message of another device, framed as the server relays it. */
function framed(awareness: awarenessProtocol.Awareness): Uint8Array {
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, 1);
  encoding.writeVarUint8Array(encoder, awarenessProtocol.encodeAwarenessUpdate(awareness, [awareness.clientID]));
  return encoding.toUint8Array(encoder);
}

test('a device seen for the first time is told this device\'s state once, unchanged; a known one\'s further messages are not answered', async (t) => {
  const socket = new FakeSocket();
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => socket, writable: false });
  const newcomer = new awarenessProtocol.Awareness(new Y.Doc());
  t.after(() => { live.destroy(); newcomer.destroy(); });
  await flush();
  socket.open();
  live.awareness.setLocalState({ name: 'Clara' });
  const clock = live.awareness.meta.get(doc.clientID)?.clock;
  socket.sent.length = 0;
  newcomer.setLocalState({ name: 'Ada' });
  socket.push(framed(newcomer));
  await flush();
  const answers = awarenessIn(socket.sent);
  assert.equal(answers.length, 1, 'a newcomer is not answered once');
  // The newcomer learns this device's state; nothing in it changed, its clock included.
  awarenessProtocol.applyAwarenessUpdate(newcomer, answers[0]!, 'server');
  assert.deepEqual(newcomer.getStates().get(doc.clientID), { name: 'Clara' });
  assert.equal(live.awareness.meta.get(doc.clientID)?.clock, clock, 'the answer raised this device\'s clock');
  // The newcomer moves on, and leaves: neither is answered.
  socket.sent.length = 0;
  newcomer.setLocalStateField('cursor', { x: 1, y: 2 });
  socket.push(framed(newcomer));
  newcomer.setLocalState(null);
  socket.push(framed(newcomer));
  await flush();
  assert.deepEqual(awarenessIn(socket.sent), [], 'a known device\'s message is answered');
});

test('two devices that come at once each tell the other once, and then nothing more passes', async (t) => {
  const sockets = [new FakeSocket(), new FakeSocket()];
  const docs = [new Y.Doc(), new Y.Doc()];
  const live = docs.map((doc, at) => new LiveDocument(doc, { open: () => sockets[at]!, writable: at === 0 }));
  t.after(() => live.forEach((each) => each.destroy()));
  await flush();
  live.forEach((each, at) => each.awareness.setLocalState({ name: at === 0 ? 'Ada' : 'Clara' }));
  sockets.forEach((socket) => socket.open());
  // The server relays each device's awareness to the other, until neither sends any more.
  const told = [0, 0];
  for (let round = 0; round < 10; round += 1) {
    await flush();
    const out = sockets.map((socket) => awarenessIn(socket.sent.splice(0)));
    if (out.every((each) => each.length === 0)) break;
    out.forEach((each, from) => {
      told[from] = (told[from] ?? 0) + each.length;
      for (const update of each) sockets[1 - from]!.push(Uint8Array.from([1, ...encoding.encode((encoder) => encoding.writeVarUint8Array(encoder, update))]));
    });
  }
  assert.deepEqual(sockets.map((socket) => socket.sent.length), [0, 0], 'the devices still send');
  // Each: its state at opening, and one answer to the other.
  assert.deepEqual(told, [2, 2]);
  assert.deepEqual(live[0]!.awareness.getStates().get(docs[1]!.clientID), { name: 'Clara' });
  assert.deepEqual(live[1]!.awareness.getStates().get(docs[0]!.clientID), { name: 'Ada' });
});

/**
 * Devices joined by a relay as the server's: each awareness message one device sends reaches every
 * other open one, until none sends any more; `sent` counts the awareness messages each device sent.
 */
async function relayed(sockets: FakeSocket[], sent: number[]): Promise<void> {
  for (let round = 0; round < 50; round += 1) {
    await flush();
    const out = sockets.map((socket) => awarenessIn(socket.sent.splice(0)));
    if (out.every((each) => each.length === 0)) return;
    out.forEach((each, from) => {
      sent[from] = (sent[from] ?? 0) + each.length;
      for (const update of each) for (const [to, socket] of sockets.entries()) {
        if (to !== from && socket.readyState === 1) socket.push(Uint8Array.from([1, ...encoding.encode((encoder) => encoding.writeVarUint8Array(encoder, update))]));
      }
    });
  }
  assert.fail('the devices still send');
}

test('UC-CNV-05 check 3: a device that opens among others is answered once by each, and answers none of their answers back', async (t) => {
  const sockets: FakeSocket[] = [];
  const live: LiveDocument[] = [];
  t.after(() => live.forEach((each) => each.destroy()));
  const sent: number[] = [];
  for (let at = 0; at < 8; at += 1) {
    const socket = new FakeSocket();
    sockets.push(socket);
    const each = new LiveDocument(new Y.Doc(), { open: () => socket, writable: false });
    live.push(each);
    await flush();
    each.awareness.setLocalState({ name: `Person ${at}` });
    const before = [...sent];
    socket.open();
    await relayed(sockets, sent);
    const added = sent.map((count, who) => count - (before[who] ?? 0));
    assert.deepEqual(added, [...Array(at).fill(1), 1], `the ${at + 1}. device: each one there answers once, it sends its opening alone`);
  }
  for (const each of live) assert.equal(each.awareness.getStates().size, 8, 'a device does not know everyone');
});

test('UC-CNV-05 check 3: devices that open at once all know each other, each sending its opening and one answer at most per other', async (t) => {
  const count = 8;
  const sockets = Array.from({ length: count }, () => new FakeSocket());
  const live = sockets.map((socket) => new LiveDocument(new Y.Doc(), { open: () => socket, writable: false }));
  t.after(() => live.forEach((each) => each.destroy()));
  await flush();
  live.forEach((each, at) => each.awareness.setLocalState({ name: `Person ${at}` }));
  // Each opening reaches only those already there, before anyone could answer.
  const sent: number[] = [];
  for (const [at, socket] of sockets.entries()) {
    socket.open();
    const opening = awarenessIn(socket.sent.splice(0));
    sent[at] = opening.length;
    for (const update of opening) for (const other of sockets.slice(0, at)) other.push(Uint8Array.from([1, ...encoding.encode((encoder) => encoding.writeVarUint8Array(encoder, update))]));
  }
  await relayed(sockets, sent);
  for (const each of sent) assert.ok(each <= count, `a device sent ${each} messages`);
  for (const each of live) assert.equal(each.awareness.getStates().size, count, 'a device does not know everyone');
});

test('newcomers whose states together pass the server\'s bound are answered in several messages, each within it', async (t) => {
  const socket = new FakeSocket();
  const live = new LiveDocument(new Y.Doc(), { open: () => socket, writable: false });
  const others = Array.from({ length: 12 }, () => new awarenessProtocol.Awareness(new Y.Doc()));
  t.after(() => { live.destroy(); others.forEach((each) => each.destroy()); });
  await flush();
  socket.open();
  live.awareness.setLocalState({ name: 'Clara' });
  socket.sent.length = 0;
  // One message that brings twelve devices of about 2 KiB each.
  others.forEach((each, at) => each.setLocalState({ name: `Person ${at}`, note: 'x'.repeat(2000) }));
  const update = encoding.encode((encoder) => {
    encoding.writeVarUint(encoder, others.length);
    for (const each of others) {
      encoding.writeVarUint(encoder, each.clientID);
      encoding.writeVarUint(encoder, each.meta.get(each.clientID)?.clock ?? 0);
      encoding.writeVarString(encoder, JSON.stringify(each.getLocalState()));
    }
  });
  socket.push(Uint8Array.from([1, ...encoding.encode((encoder) => encoding.writeVarUint8Array(encoder, update))]));
  await flush();
  const sent = socket.sent.filter((message) => message[0] === 1);
  assert.ok(sent.length > 1, 'one answer past the bound');
  for (const message of sent) assert.ok(message.length <= 16 * 1024, `an answer of ${message.length} bytes`);
  const carried = new Set(awarenessIn(sent).flatMap((each) => {
    const decoder = decoding.createDecoder(each);
    return Array.from({ length: decoding.readVarUint(decoder) }, () => {
      const id = decoding.readVarUint(decoder);
      decoding.readVarUint(decoder);
      decoding.readVarString(decoder);
      return id;
    });
  }));
  for (const each of others) assert.ok(carried.has(each.clientID), 'a newcomer was not carried');
});

/** A state vector as the protocol writes it: each writer's identifier and its clock. */
function vectorOf(vector: ReadonlyMap<number, number>): Uint8Array {
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, vector.size);
  for (const [client, clock] of vector) {
    encoding.writeVarUint(encoder, client);
    encoding.writeVarUint(encoder, clock);
  }
  return encoding.toUint8Array(encoder);
}

// Tried first (contract.md §5.2, P-S5-5): whether the merge library can cut a writer's difference
// into parts under the server's bound. Its numbers stand in stages/s5.md, *Measurements*. Cut by
// writer, one person's offline words stay one part past the bound, and every part repeats the
// whole delete set; the updates as they were recorded are each under it. So the client sends the
// recorded updates one by one (the second outcome).
test('trial: a difference cut by writer keeps one writer whole and repeats the delete set; the recorded updates stay under the bound', () => {
  const BOUND = 1 << 20;
  const other = new Y.Doc();
  other.clientID = 1;
  other.getText('t').insert(0, 'x'.repeat(200 * 1024));
  const device = new Y.Doc();
  device.clientID = 2;
  Y.applyUpdate(device, Y.encodeStateAsUpdate(other));
  const server = Y.decodeStateVector(Y.encodeStateVector(device));
  const recorded: Uint8Array[] = [];
  device.on('update', (update: Uint8Array) => recorded.push(update));
  // Ten thousand scattered deletions of the other writer's words, then 3 MiB typed offline in
  // updates of 300 KiB, as a person makes them.
  const text = device.getText('t');
  device.transact(() => { for (let at = 0; at < 10_000; at += 1) text.delete(at * 10, 1); });
  for (let at = 0; at < 10; at += 1) text.insert(text.length, String(at).repeat(300 * 1024));

  const current = Y.decodeStateVector(Y.encodeStateVector(device));
  const part = (writer: number) => Y.encodeStateAsUpdate(device, vectorOf(new Map([...current].map(([client, clock]) => [client, client === writer ? server.get(client) ?? 0 : clock])))).byteLength;
  const deleteSet = Y.encodeStateAsUpdate(device, Y.encodeStateVector(device)).byteLength;
  assert.ok(part(2) > 3 * BOUND - 100_000, `the person's own part is ${part(2)} bytes`);
  assert.equal(part(1), deleteSet, 'a writer with nothing new still carries the whole delete set');
  assert.ok(deleteSet > 30_000, `the delete set is ${deleteSet} bytes`);
  assert.equal(recorded.length, 11);
  assert.ok(recorded.every((update) => update.byteLength < BOUND), `the largest recorded update is ${Math.max(...recorded.map((u) => u.byteLength))} bytes`);
});

/** A writer that went offline at once, with the reconnect in the test's hand; its sockets in order. */
async function offlineWriter(options: { keep?: ReturnType<typeof keeper> } = {}) {
  const sockets = [new FakeSocket(), new FakeSocket(), new FakeSocket()];
  const opened = [...sockets];
  const doc = new Y.Doc();
  const waits: number[] = [];
  let retry: (() => void) | undefined;
  const live = new LiveDocument(doc, {
    open: () => opened.shift()!, writable: true, ...(options.keep ? { keep: options.keep } : {}),
    schedule: (run, ms) => { waits.push(ms); retry = run; return () => {}; },
  });
  await flush();
  sockets[0]!.open();
  sockets[0]!.drop();
  return { doc, live, sockets, waits, reconnect: async () => { retry?.(); await flush(); } };
}

/** What the server holds once it applied every update a socket sent. */
function serverAfter(sent: readonly Uint8Array[]): Y.Doc {
  const server = new Y.Doc();
  for (const update of updatesIn(sent)) Y.applyUpdate(server, update);
  return server;
}

/** The server's close of a change past its bound. */
const tooLarge = (socket: FakeSocket) => socket.drop(1008, 'realtime.update_too_large');

// Brief 7.6, contract.md §5.2: 3 MiB written offline in 300 KiB updates reaches the server in
// parts under the bound, and nothing of it is lost.
test('3 MiB kept offline in updates of 300 KiB is answered in parts under 1 MiB', async (t) => {
  const { doc, live, sockets, reconnect } = await offlineWriter();
  t.after(() => live.destroy());
  for (let at = 0; at < 10; at += 1) doc.getText('t').insert(doc.getText('t').length, String(at).repeat(300 * 1024));
  await reconnect();
  sockets[1]!.open();
  sockets[1]!.push(serverStep1());
  const sent = updatesIn(sockets[1]!.sent);
  assert.ok(sent.length > 1, `answered in ${sent.length} part`);
  assert.ok(sent.every((update) => update.byteLength <= 1 << 20), `the largest part is ${Math.max(...sent.map((u) => u.byteLength))} bytes`);
  assert.equal(serverAfter(sockets[1]!.sent).getText('t').toString(), doc.getText('t').toString());
});

for (const [close, refuse] of [['1008 realtime.update_too_large', tooLarge], ['1009', (socket: FakeSocket) => socket.drop(1009, '')]] as const) {
  // Brief 7.7: a change past the bound is refused for good; reconnecting would send it again.
  test(`a close ${close} is a final refusal: no reconnect, the status says too large`, async (t) => {
    const { doc, live, sockets, waits, reconnect } = await offlineWriter();
    t.after(() => live.destroy());
    doc.getText('t').insert(0, 'x'.repeat(2 << 20));
    await reconnect();
    sockets[1]!.open();
    sockets[1]!.push(serverStep1());
    const before = waits.length;
    refuse(sockets[1]!);
    assert.equal(live.status, 'refused');
    assert.equal(live.refusedFor, 'too_large');
    assert.equal(waits.length, before, 'a reconnect was scheduled');
  });
}

// Brief 7.6: a record merged by an earlier release and past the bound is sent as it is, and
// refused; it is not cut.
test('a merged record over the bound already kept is sent as one part, and its refusal is final', async (t) => {
  const kept = keeper();
  const before = new Y.Doc();
  before.getText('t').insert(0, 'y'.repeat(3 << 20));
  // As the release before kept it: one merged record, no tab and no count.
  kept.groups.set(undefined, { updates: [Y.encodeStateAsUpdate(before)] });
  const { live, sockets, reconnect } = await offlineWriter({ keep: kept });
  t.after(() => live.destroy());
  await reconnect();
  sockets[1]!.open();
  sockets[1]!.push(serverStep1());
  const sent = updatesIn(sockets[1]!.sent);
  assert.equal(sent.length, 1);
  assert.ok(sent[0]!.byteLength > 1 << 20);
  tooLarge(sockets[1]!);
  assert.equal(live.refusedFor, 'too_large');
  assert.equal(kept.kept.length > 0, true, 'the refused words are no longer kept on the device');
});

// Brief 7.7: the merge library collects a removed item's content, so *Make it smaller, then try
// again* sends the rest.
test('a change removed after the refusal is sent on Try again', async (t) => {
  const { doc, live, sockets, reconnect } = await offlineWriter();
  t.after(() => live.destroy());
  doc.getText('t').insert(0, 'kept words ');
  doc.getText('t').insert(11, 'z'.repeat(2 << 20));
  await reconnect();
  sockets[1]!.open();
  sockets[1]!.push(serverStep1());
  tooLarge(sockets[1]!);
  doc.getText('t').delete(11, 2 << 20);
  live.retry();
  await flush();
  sockets[2]!.open();
  sockets[2]!.push(serverStep1());
  const sent = updatesIn(sockets[2]!.sent);
  assert.ok(sent.every((update) => update.byteLength <= 1 << 20), 'the removed change was sent again');
  assert.equal(serverAfter(sockets[2]!.sent).getText('t').toString(), 'kept words ');
  assert.equal(live.status, 'connected');
});

// UC-CNV-05 check 7: a reader's hand-out ends with the server's 102; after it, a change is news.
test('a reader is synced and handed out on 102, even with nothing handed out before it', async (t) => {
  const socket = new FakeSocket();
  let synced = 0;
  const live = new LiveDocument(new Y.Doc(), { open: () => socket, writable: false, onSynced: () => { synced += 1; } });
  t.after(() => live.destroy());
  await flush();
  socket.open();
  socket.push(new Uint8Array([102, 0]));
  assert.equal(live.isHandedOut, true);
  assert.equal(synced, 1);
});

// contract.md §5: the server sends 102 to every connection, a writer's before its state vector. A
// writer is synced by its answer to that vector, once it knows whether anything was handed out.
test('a writer handed 102 before an empty state vector is synced after it, handed empty', async (t) => {
  const socket = new FakeSocket();
  const seen: boolean[] = [];
  const live: LiveDocument = new LiveDocument(new Y.Doc(), { open: () => socket, writable: true, onSynced: () => { seen.push(live.handedEmpty); } });
  t.after(() => live.destroy());
  await flush();
  socket.open();
  socket.push(new Uint8Array([102, 0]));
  socket.push(serverStep1());
  assert.deepEqual(seen, [true]);
});

/** A writer answered at once, with the reconnects in the test's hand; its sockets in order. */
async function answeredWriter(count: number) {
  const sockets = Array.from({ length: count }, () => new FakeSocket());
  const opened = [...sockets];
  const doc = new Y.Doc();
  const kept = keeper();
  let retry: (() => void) | undefined;
  const live = new LiveDocument(doc, { open: () => opened.shift()!, writable: true, keep: kept, schedule: (run) => { retry = run; return () => {}; } });
  await flush();
  sockets[0]!.open();
  sockets[0]!.push(serverStep1());
  return { doc, live, kept, sockets, reconnect: async () => { retry?.(); await flush(); } };
}

/** The server's hand-out of its log, then its state vector, as presentation/realtime sends it. */
function handOut(socket: FakeSocket, log: readonly Uint8Array[]): void {
  for (const update of log) socket.push(step2(update));
  socket.push(new Uint8Array([102, 0]));
  socket.push(serverStep1());
}

const appended = (doc: Y.Doc, text: string) => doc.getText('t').insert(doc.getText('t').length, text);

// A live change lost on a dropped connection lies before the words typed offline: the answer in
// parts carries it first, and nothing the server cannot apply is stored.
test('a live change lost on a dropped connection, then words typed offline past the bound: the server ends with the device\'s text, and the words stay kept meanwhile', async (t) => {
  const { doc, live, kept, sockets, reconnect } = await answeredWriter(3);
  t.after(() => live.destroy());
  const log = updatesIn(sockets[0]!.sent);
  appended(doc, 'LOST LIVE WORDS ');
  sockets[0]!.drop();
  for (let at = 0; at < 4; at += 1) appended(doc, String(at).repeat(300 * 1024));
  await reconnect();
  sockets[1]!.open();
  handOut(sockets[1]!, log);
  const sent = updatesIn(sockets[1]!.sent);
  assert.ok(sent.every((update) => update.byteLength <= 1 << 20), `the largest part is ${Math.max(...sent.map((u) => u.byteLength))} bytes`);
  const server = new Y.Doc();
  for (const update of [...log, ...sent]) Y.applyUpdate(server, update);
  assert.equal(server.store.pendingStructs === null, true, 'the server stored updates no client can apply');
  assert.ok(server.getText('t').toString() === doc.getText('t').toString(), 'the server does not hold the device\'s text');
  await flush();
  const device = new Y.Doc();
  for (const update of kept.kept) Y.applyUpdate(device, update);
  assert.equal(device.getText('t').length, doc.getText('t').length, 'the words are not kept on the device until the server holds them');
});

// A drop in the middle of an answer in parts: the next answer sends what is left, in parts too.
test('an answer of 10 parts dropped after the first is answered again in parts under the bound', async (t) => {
  const { doc, live, sockets, reconnect } = await answeredWriter(3);
  t.after(() => live.destroy());
  const log = updatesIn(sockets[0]!.sent);
  sockets[0]!.drop();
  for (let at = 0; at < 10; at += 1) appended(doc, String(at).repeat(300 * 1024));
  await reconnect();
  sockets[1]!.open();
  handOut(sockets[1]!, log);
  const first = updatesIn(sockets[1]!.sent);
  assert.ok(first.length >= 10, `answered in ${first.length} parts`);
  log.push(first[0]!);
  sockets[1]!.drop();
  await reconnect();
  sockets[2]!.open();
  handOut(sockets[2]!, log);
  const sent = updatesIn(sockets[2]!.sent);
  assert.equal(live.status, 'connected');
  assert.ok(sent.every((update) => update.byteLength <= 1 << 20), `the largest part is ${Math.max(...sent.map((u) => u.byteLength))} bytes`);
  const server = new Y.Doc();
  for (const update of [...log, ...sent]) Y.applyUpdate(server, update);
  assert.ok(server.getText('t').toString() === doc.getText('t').toString(), 'the server does not hold the device\'s text');
});

// Keystrokes are recorded in runs: few records, under the bound, whose merge is the whole.
test('5,000 keystrokes typed offline are kept as a few records whose merge is every keystroke', async (t) => {
  const { doc, live, kept, sockets } = await answeredWriter(1);
  t.after(() => live.destroy());
  sockets[0]!.drop();
  for (let at = 0; at < 5_000; at += 1) appended(doc, String(at % 10));
  await flush();
  assert.ok(kept.kept.length <= 10, `kept as ${kept.kept.length} records`);
  assert.ok(kept.kept.every((update) => update.byteLength <= 64 * 1024), 'a record passed its run\'s size');
  const device = new Y.Doc();
  Y.applyUpdate(device, Y.mergeUpdates(kept.kept));
  assert.equal(device.getText('t').toString(), doc.getText('t').toString());
});

// A change nobody made - a saved scene seeded into an empty document, which the server holds
// already - is sent, and a dropped connection neither keeps nor counts it: only the person's wait.
test('a change the application marks unkept is sent, and a dropped connection neither keeps nor counts it', async (t) => {
  const seeded = Symbol('seeded');
  const socket = new FakeSocket();
  const doc = new Y.Doc();
  const kept = keeper();
  const live = new LiveDocument(doc, {
    open: () => socket, writable: true, keep: kept, unkept: (origin) => origin === seeded, schedule: () => () => {},
  });
  t.after(() => live.destroy());
  await flush();
  socket.open();
  socket.push(serverStep1());
  const before = updatesIn(socket.sent).length;
  doc.transact(() => appended(doc, 'the saved scene '), seeded);
  assert.equal(updatesIn(socket.sent).length, before + 1, 'the seed was not sent');
  appended(doc, 'mine');
  socket.drop();
  await flush();
  assert.equal(live.unsent, 1, 'the seed is counted as a change that waits');
  assert.equal(kept.kept.length, 1, 'the seed is kept on the device');
});

/** What the server holds after its log and the device's kept records, as a document opened again. */
function reopened(log: readonly Uint8Array[], kept: readonly Uint8Array[]): string {
  const device = new Y.Doc();
  for (const update of [...log, ...kept]) Y.applyUpdate(device, update);
  return device.getText('t').toString();
}

// a13, the local refusal: nothing the server could apply fits. The writer is still synced once,
// so the page is the live document's, its kept words shown and open to making smaller.
test('the local refusal syncs the writer once, and keeps its words', async (t) => {
  const socket = new FakeSocket();
  const doc = new Y.Doc();
  const kept = keeper();
  let synced = 0;
  const live = new LiveDocument(doc, { open: () => socket, writable: true, keep: kept, onSynced: () => { synced += 1; }, schedule: () => () => {} });
  t.after(() => live.destroy());
  const other = new Y.Doc();
  other.getText('t').insert(0, 'o'.repeat(1_200_000));
  Y.applyUpdate(doc, Y.encodeStateAsUpdate(other), live);
  doc.getText('t').insert(0, 'x');
  await flush();
  socket.open();
  socket.push(new Uint8Array([102, 0]));
  socket.push(serverStep1());
  assert.equal(live.refusedFor, 'too_large');
  assert.equal(synced, 1, 'the refused writer was never synced');
  assert.ok(kept.kept.length > 0);
});

// The paths of a kept change (stages/s5.md), a5: a live change the server refuses stays kept.
test('a live paste past the bound is refused, and stays kept and counted on the device', async (t) => {
  const { doc, live, kept, sockets } = await answeredWriter(1);
  t.after(() => live.destroy());
  appended(doc, 'p'.repeat(2 << 20));
  tooLarge(sockets[0]!);
  await flush();
  assert.equal(live.refusedFor, 'too_large');
  assert.equal(live.unsent, 1);
  assert.equal(reopened([], kept.kept).length, 2 << 20, 'the refused paste is not kept on the device');
});

// a6: a writer whose right ends keeps what the connection carried.
test('a writer whose right ends while connected keeps its live words on the device', async (t) => {
  const { doc, live, kept, sockets } = await answeredWriter(1);
  t.after(() => live.destroy());
  appended(doc, 'last words');
  sockets[0]!.drop(4403, 'realtime.access_ended');
  await flush();
  assert.equal(live.status, 'refused');
  assert.equal(live.unsent, 1);
  assert.equal(reopened([], kept.kept), 'last words');
});

// a7: a deletion carried live beside stored words, lost with the connection, is kept until a
// hand-out shows it; the stored words alone do not cover it.
test('a deletion lost on a dropped connection stays kept until a hand-out shows it', async (t) => {
  const { doc, live, kept, sockets, reconnect } = await answeredWriter(3);
  t.after(() => live.destroy());
  appended(doc, 'keep this. DELETE THIS. ');
  const log = updatesIn(sockets[0]!.sent);
  doc.getText('t').delete(11, 13);
  sockets[0]!.drop();
  await reconnect();
  sockets[1]!.open();
  handOut(sockets[1]!, log);
  const answer = updatesIn(sockets[1]!.sent);
  sockets[1]!.drop();
  await flush();
  assert.equal(reopened(log, kept.kept), 'keep this. ', 'the deletion is no longer kept on the device');
  await reconnect();
  sockets[2]!.open();
  handOut(sockets[2]!, [...log, ...answer]);
  await flush();
  assert.deepEqual(kept.kept, [], 'a deletion the hand-out shows is still kept');
});

// a15 and a10: a deletion made offline, answered and not stored, stays kept and counted.
test('a deletion typed offline stays kept and counted until a hand-out shows it', async (t) => {
  const sockets = [new FakeSocket(), new FakeSocket(), new FakeSocket(), new FakeSocket()];
  const opened = [...sockets];
  const doc = new Y.Doc();
  const kept = keeper();
  let retry: (() => void) | undefined;
  const live = new LiveDocument(doc, { open: () => opened.shift()!, writable: true, keep: kept, schedule: (run) => { retry = run; return () => {}; } });
  t.after(() => live.destroy());
  const reconnect = async () => { retry?.(); await flush(); };
  await flush();
  sockets[0]!.open();
  sockets[0]!.push(serverStep1());
  appended(doc, 'keep this. DELETE THIS PARAGRAPH.');
  const log = updatesIn(sockets[0]!.sent);
  sockets[0]!.drop();
  doc.getText('t').delete(11, 22);
  await reconnect();
  sockets[1]!.open();
  handOut(sockets[1]!, log);
  const answer = updatesIn(sockets[1]!.sent);
  await flush();
  assert.equal(reopened(log, kept.kept), 'keep this. ', 'the deletion was forgotten at the answer');
  sockets[1]!.drop();
  await flush();
  // Counted by the records kept: the deletion shares its record with the stored words before it.
  assert.equal(live.unsent, 2, 'the deletion is not counted as waiting');
  await reconnect();
  sockets[2]!.open();
  handOut(sockets[2]!, log);
  sockets[2]!.drop();
  await reconnect();
  sockets[3]!.open();
  // Handed out as a snapshot, whose deleted words the merge library has collected.
  const server = new Y.Doc();
  for (const update of [...log, ...answer]) Y.applyUpdate(server, update);
  handOut(sockets[3]!, [Y.encodeStateAsUpdate(server)]);
  await flush();
  assert.deepEqual(kept.kept, [], 'a deletion the hand-out shows is still kept');
  assert.equal(live.unsent, 0);
});

// a4 and a10: words the hand-out already holds are forgotten, and no longer counted after a drop.
test('words a hand-out holds are neither kept nor counted after the next drop', async (t) => {
  const { doc, live, kept, sockets, reconnect } = await answeredWriter(2);
  t.after(() => live.destroy());
  sockets[0]!.drop();
  appended(doc, 'offline words');
  await reconnect();
  sockets[1]!.open();
  handOut(sockets[1]!, [Y.encodeStateAsUpdate(doc)]);
  sockets[1]!.drop();
  await flush();
  assert.deepEqual(kept.kept, []);
  assert.equal(live.unsent, 0, 'words the server holds are counted as waiting');
});

// Live keystrokes are carried unmerged and merged in runs once: after a drop they are a few
// records under the bound whose merge is every keystroke, each counted.
test('5,000 live keystrokes lost with the connection are kept as a few records, each keystroke counted', async (t) => {
  const { doc, live, kept, sockets } = await answeredWriter(1);
  t.after(() => live.destroy());
  for (let at = 0; at < 5_000; at += 1) appended(doc, String(at % 10));
  sockets[0]!.drop();
  await flush();
  assert.equal(live.unsent, 5_000);
  assert.ok(kept.kept.length <= 10, `kept as ${kept.kept.length} records`);
  assert.ok(kept.kept.every((update) => update.byteLength <= 64 * 1024), 'a record passed its run\'s size');
  assert.equal(reopened([], kept.kept), doc.getText('t').toString());
});

/** A tab of one person on a document that never connects: its words are offline words. */
function offlineTab(store: ReturnType<typeof keeper>) {
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => new FakeSocket(), writable: true, keep: store, schedule: () => () => {}, deadline: () => () => {} });
  return { doc, live };
}

// Two tabs of one person on one document keep one store: neither replaces the other's words.
test('two tabs on one document keep both tabs\' words, and a third restores them all', async () => {
  const store = keeper();
  const a = offlineTab(store);
  await flush();
  appended(a.doc, 'AAA ');
  await flush();
  const b = offlineTab(store);
  await flush();
  assert.equal(b.doc.getText('t').toString(), 'AAA ', 'the second tab did not restore the first one\'s words');
  appended(b.doc, 'BBB ');
  await flush();
  appended(a.doc, 'more A ');
  await flush();
  a.live.destroy();
  b.live.destroy();
  const c = offlineTab(store);
  await flush();
  const text = c.doc.getText('t').toString();
  for (const words of ['AAA', 'BBB', 'more A']) assert.ok(text.includes(words), `"${words}" is lost: "${text}"`);
  c.live.destroy();
});

// Both tabs answered, both drop: each tab's carried words are kept beside the other's.
test('two answered tabs that drop keep both tabs\' carried words', async () => {
  const store = keeper();
  const tabs = [0, 1].map(() => {
    const socket = new FakeSocket();
    const doc = new Y.Doc();
    const live = new LiveDocument(doc, { open: () => socket, writable: true, keep: store, schedule: () => () => {}, deadline: () => () => {} });
    return { socket, doc, live };
  });
  await flush();
  for (const tab of tabs) {
    tab.socket.open();
    tab.socket.push(serverStep1());
  }
  appended(tabs[0]!.doc, 'XXX live ');
  appended(tabs[1]!.doc, 'YYY live ');
  for (const tab of tabs) tab.socket.drop();
  await flush();
  const text = reopened([], store.kept);
  for (const words of ['XXX live', 'YYY live']) assert.ok(text.includes(words), `"${words}" is lost: "${text}"`);
  for (const tab of tabs) tab.live.destroy();
});

// The count a person reads is the same before and after a reload (offline-sync.md §13).
test('the count of waiting changes is the same after a reload', async () => {
  const store = keeper();
  const first = offlineTab(store);
  await flush();
  for (let at = 0; at < 500; at += 1) appended(first.doc, String(at % 10));
  await flush();
  assert.equal(first.live.unsent, 500);
  first.live.destroy();
  const second = offlineTab(store);
  await flush();
  assert.equal(second.live.unsent, 500, 'the count changed across the reload');
  second.live.destroy();
});

// A person who updates the app while holding unsent words: the record the release before kept
// names no tab and no count. It is restored, sent, and forgotten once a hand-out holds it.
test('a record the release before kept is restored, sent and forgotten once the server holds it', async () => {
  const store = keeper();
  const before = new Y.Doc();
  before.getText('t').insert(0, 'kept before the update');
  store.groups.set(undefined, { updates: [Y.encodeStateAsUpdate(before)] });
  const sockets = [new FakeSocket(), new FakeSocket()];
  const opened = [...sockets];
  let retry: (() => void) | undefined;
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => opened.shift()!, writable: true, keep: store, schedule: (run) => { retry = run; return () => {}; }, deadline: () => () => {} });
  await flush();
  assert.equal(live.unsent, 1);
  sockets[0]!.open();
  sockets[0]!.push(serverStep1());
  const log = updatesIn(sockets[0]!.sent);
  assert.equal(serverAfter(sockets[0]!.sent).getText('t').toString(), 'kept before the update', 'the old record was not sent');
  sockets[0]!.drop();
  retry?.();
  await flush();
  sockets[1]!.open();
  handOut(sockets[1]!, log);
  await flush();
  assert.deepEqual(store.kept, [], 'held by the server, the old record is still kept');
  live.destroy();
});

// A tab closed offline while another stays open: the open tab sends its words at its next answer.
test('words a closed tab left behind are sent by the tab that answers next', async () => {
  const store = keeper();
  const socket = new FakeSocket();
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => socket, writable: true, keep: store, schedule: () => () => {}, deadline: () => () => {} });
  await flush();
  const closed = offlineTab(store);
  await flush();
  appended(closed.doc, 'left behind');
  await flush();
  closed.live.destroy();
  socket.open();
  socket.push(serverStep1());
  await flush();
  await flush();
  assert.equal(serverAfter(socket.sent).getText('t').toString(), 'left behind', 'the closed tab\'s words were not sent');
  live.destroy();
});

/** A tab of one person that the test connects: its sockets, opened in turn, and its reconnect. */
function connectedTab(store: ReturnType<typeof keeper>) {
  const sockets = [new FakeSocket(), new FakeSocket(), new FakeSocket()];
  const opened = [...sockets];
  let retry: (() => void) | undefined;
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => opened.shift()!, writable: true, keep: store, schedule: (run) => { retry = run; return () => {}; }, deadline: () => () => {} });
  return { doc, live, sockets, reconnect: async () => { retry?.(); await flush(); } };
}

const recordsIn = (store: ReturnType<typeof keeper>) => store.kept.length;

// A page opened again offline, again and again (each opening a new tab and a new merge client):
// each opening takes the last one's records in and leaves one key behind, so the count says what
// was typed and the store does not grow with the openings.
test('a page opened offline six times counts each change once, and keeps it in few records under one key', async () => {
  const store = keeper();
  for (let opening = 1; opening <= 6; opening += 1) {
    const tab = offlineTab(store);
    await flush();
    await flush();
    assert.equal(tab.live.unsent, (opening - 1) * 100, `opening ${opening} restored a count other than what was typed`);
    for (let at = 0; at < 100; at += 1) appended(tab.doc, 'x');
    await flush();
    await flush();
    assert.equal(tab.live.unsent, opening * 100);
    tab.live.destroy();
  }
  assert.equal(store.groups.size, 1, `kept under ${store.groups.size} keys`);
  assert.ok(recordsIn(store) <= 2, `kept as ${recordsIn(store)} records`);
  assert.equal(reopened([], store.kept), 'x'.repeat(600));
});

// Two tabs offline at once, each typing; then each answers and drops, and a third opens. Each tab
// counts the words it holds - its own and those it took in - once, however the other merged them.
test('two tabs that take each other\'s words in count each change once, and a third opening counts them all once', async () => {
  const store = keeper();
  const a = connectedTab(store);
  await flush();
  a.sockets[0]!.open();
  a.sockets[0]!.drop();
  for (let at = 0; at < 10; at += 1) appended(a.doc, 'a');
  await flush();
  const b = connectedTab(store);
  await flush();
  await flush();
  assert.equal(b.live.unsent, 10, 'the second tab did not take the first one\'s words in');
  for (let at = 0; at < 5; at += 1) appended(b.doc, 'b');
  for (let at = 0; at < 5; at += 1) appended(a.doc, 'A');
  await flush();
  assert.equal(a.live.unsent, 15);
  assert.equal(b.live.unsent, 15);
  await a.reconnect();
  a.sockets[1]!.open();
  a.sockets[1]!.push(serverStep1());
  await flush();
  await flush();
  a.sockets[1]!.drop();
  await flush();
  assert.equal(a.live.unsent, 20, 'the answering tab counted a record twice');
  // The second tab never connected before: its first socket answers now.
  b.sockets[0]!.open();
  b.sockets[0]!.push(serverStep1());
  await flush();
  await flush();
  b.sockets[0]!.drop();
  await flush();
  assert.equal(b.live.unsent, 20, 'the second answering tab counted a record twice');
  a.live.destroy();
  b.live.destroy();
  const c = offlineTab(store);
  await flush();
  await flush();
  assert.equal(c.live.unsent, 20, 'the third opening counted a record twice');
  const text = c.doc.getText('t').toString();
  assert.equal(text.length, 20);
  for (const words of ['aaaaaaaaaa', 'bbbbb', 'AAAAA']) assert.ok(text.includes(words), `"${words}" is lost: "${text}"`);
  c.live.destroy();
});

// A live tab whose key another tab took in has its words under that tab's key meanwhile; its next
// change keeps them under its own again, and nothing is lost when both close.
test('a tab whose records another tab took in keeps them again at its next change, and both closing lose nothing', async () => {
  const store = keeper();
  const a = offlineTab(store);
  await flush();
  appended(a.doc, 'first ');
  await flush();
  const b = offlineTab(store);
  await flush();
  await flush();
  appended(a.doc, 'second ');
  await flush();
  assert.ok(store.groups.has(a.doc.clientID), 'the first tab did not keep its words again');
  a.live.destroy();
  b.live.destroy();
  const c = offlineTab(store);
  await flush();
  await flush();
  assert.equal(c.doc.getText('t').toString(), 'first second ');
  assert.equal(c.live.unsent, 2);
  c.live.destroy();
});

// A record the release before kept (no tab, no count) is taken in at an opening like any other
// tab's: kept under the opening tab, its old key forgotten, its count one.
test('a record the release before kept is taken under the opening tab, and its old key forgotten', async () => {
  const store = keeper();
  const before = new Y.Doc();
  before.getText('t').insert(0, 'kept before the update');
  store.groups.set(undefined, { updates: [Y.encodeStateAsUpdate(before)] });
  const tab = offlineTab(store);
  await flush();
  await flush();
  assert.equal(tab.live.unsent, 1);
  assert.deepEqual([...store.groups.keys()], [tab.doc.clientID]);
  tab.live.destroy();
});

// Another tab pasted past the bound offline and closed; a live tab answers. The record is that
// tab's: the live tab sends nothing past the bound and is not refused for it, and the record stays
// kept for the tab that opens it, which holds the text and can make it smaller.
test('a live tab answering beside another tab\'s paste past the bound sends nothing past it, and leaves it kept', async () => {
  const store = keeper();
  const live = connectedTab(store);
  await flush();
  const other = offlineTab(store);
  await flush();
  appended(other.doc, 'z'.repeat(2 << 20));
  await flush();
  other.live.destroy();
  live.sockets[0]!.open();
  live.sockets[0]!.push(serverStep1());
  await flush();
  await flush();
  const sizes = updatesIn(live.sockets[0]!.sent).map((update) => update.byteLength);
  assert.ok(sizes.every((size) => size <= UPDATE_MAX_BYTES), `sent ${Math.max(...sizes)} bytes in one message`);
  assert.equal(live.live.status, 'connected');
  assert.equal(reopened([], store.kept).length, 2 << 20, 'the pasted words are no longer kept');
  live.live.destroy();
});

// The device's store refuses the write (full): the words live in this tab only, and that is said
// until a later save lands.
test('a save the store refuses is said, and a later save that lands clears it', async (t) => {
  const store = keeper();
  let refuse = true;
  const saving = { ...store, save: async (owner: number, updates: readonly Uint8Array[], counts: readonly number[]) => {
    if (refuse) throw new Error('the store is full');
    await store.save(owner, updates, counts);
  } };
  const told: boolean[] = [];
  const doc = new Y.Doc();
  const live = new LiveDocument(doc, { open: () => new FakeSocket(), writable: true, keep: saving, onKeepFailed: (failed) => told.push(failed), schedule: () => () => {}, deadline: () => () => {} });
  t.after(() => live.destroy());
  await flush();
  appended(doc, 'kept nowhere ');
  await flush();
  assert.equal(live.keepFailed, true, 'a refused save was not said');
  assert.equal(live.unsent, 1);
  refuse = false;
  appended(doc, 'kept now');
  await flush();
  assert.equal(live.keepFailed, false);
  assert.deepEqual(told, [true, false]);
});

// A reader's tab beside a writer's kept words: it neither applies, counts nor forgets them, so the
// words stay for the writer's next opening.
test('a reader beside a writer\'s kept words neither takes them in nor forgets them', async (t) => {
  const store = keeper();
  const writer = offlineTab(store);
  t.after(() => writer.live.destroy());
  await flush();
  appended(writer.doc, 'kept words ');
  await flush();
  writer.live.destroy();
  const before = store.kept.length;
  const doc = new Y.Doc();
  const reader = new LiveDocument(doc, { open: () => new FakeSocket(), writable: false, keep: store, schedule: () => () => {}, deadline: () => () => {} });
  t.after(() => reader.destroy());
  for (let i = 0; i < 4; i += 1) await flush();
  assert.equal(doc.getText('t').toString(), '', 'a reader applied a writer\'s kept words');
  assert.equal(reader.unsent, 0);
  assert.equal(store.kept.length, before, 'a reader forgot a writer\'s kept words');
  assert.equal(store.groups.size, 1);
});

/** The bytes of a message: its type and fields, a number a varuint, bytes and text length-prefixed. */
function message(...fields: (number | string | Uint8Array)[]): Uint8Array {
  const encoder = encoding.createEncoder();
  for (const field of fields) {
    if (typeof field === 'number') encoding.writeVarUint(encoder, field);
    else if (typeof field === 'string') encoding.writeVarString(encoder, field);
    else encoding.writeVarUint8Array(encoder, field);
  }
  return encoding.toUint8Array(encoder);
}

/**
 * A page's document on a server that keeps generations, answering what presentation/realtime does
 * (`Handler.go`, `Protocol.go`; the domain's `Head.Admits`): `103` first, `4409` to a document of
 * another generation before anything else, the seed asked of a writer, stored once and told `105`.
 * An open connection of a generation that ended closes at the next ring, or at its own next message.
 * Not played: `101`, awareness, the byte budget, a missing row and `import`.
 */
class PageServer {
  generation: number | undefined;
  owed = false;
  text = '';
  cause = '';
  /** The most a seed may hold before it is refused `realtime.update_too_large`. */
  seedMax = Infinity;
  /** A row that never held anything and was never reset. */
  fresh = false;
  log: Uint8Array[] = [];
  readonly stated: string[] = [];
  readonly seeds: Uint8Array[] = [];
  readonly tooLarge: number[] = [];
  readonly appended: Uint8Array[] = [];
  readonly #open = new Map<FakeSocket, { held: number; writable: boolean }>();
  constructor(generation?: number) { this.generation = generation; }

  reset(generation: number, text: string, cause = 'restore'): void {
    Object.assign(this, { generation, text, cause, owed: true, fresh: false, log: [] });
    setImmediate(() => { for (const [socket, { held }] of [...this.#open]) if (held !== this.generation) this.#end(socket); });
  }

  #end(socket: FakeSocket): void {
    this.#close(socket, 4409, `realtime.generation_moved:${this.cause}`);
  }

  #close(socket: FakeSocket, code: number, reason: string): void {
    this.#open.delete(socket);
    socket.drop(code, reason);
  }

  drop(code = 1006, reason = ''): void {
    for (const socket of [...this.#open.keys()]) this.#close(socket, code, reason);
  }

  #admits(stated: string): boolean {
    if (stated === 'none') return true;
    if (stated === 'legacy') return this.generation === 0 || (this.fresh && this.text.trim() === '');
    return Number(stated) === this.generation && !this.owed;
  }

  /** The socket of one opening; the server's side of it runs once the client has it. */
  connect(stated: string, writable = true): FakeSocket {
    this.stated.push(stated);
    const socket = new FakeSocket();
    const send = socket.send.bind(socket);
    socket.send = (data) => { send(data); this.#receive(socket, data); };
    setImmediate(() => {
      socket.open();
      if (this.generation === undefined) {
        this.#open.set(socket, { held: 0, writable });
      } else {
        // Only a writer it goes on with is asked for the seed (`Documents.Open`).
        const asked = this.owed && writable && this.#admits(stated);
        socket.push(message(103, this.generation, (this.owed ? 1 : 0) + (asked ? 2 : 0), ...(asked ? [this.text] : [])));
        if (!this.#admits(stated)) return this.#end(socket);
        this.#open.set(socket, { held: this.generation, writable });
      }
      for (const update of this.log) socket.push(message(0, this.seeds.includes(update) ? 1 : 2, update));
      socket.push(message(102, this.log.length));
      if (writable) socket.push(serverStep1());
      return undefined;
    });
    return socket;
  }

  #receive(from: FakeSocket, data: Uint8Array): void {
    const decoder = decoding.createDecoder(data);
    const type = decoding.readVarUint(decoder);
    const connection = this.#open.get(from);
    if (type === 106) { this.tooLarge.push(decoding.readVarUint(decoder)); return; }
    if (type === 0 && decoding.readVarUint(decoder) === 0) return;
    if (type !== 0 && type !== 104) return;
    assert.ok(connection?.writable, 'an update from no writer of this document');
    if (connection.held !== (this.generation ?? 0)) return this.#end(from);
    if (type === 104) {
      const state = decoding.readVarUint8Array(decoder);
      if (state.byteLength > this.seedMax) return this.#close(from, 1008, 'realtime.update_too_large');
      if (!this.owed) return this.#end(from);
      this.seeds.push(state);
      Object.assign(this, { owed: false, fresh: false });
      this.#store(from, state, 1);
      from.push(message(105));
      return;
    }
    if (this.owed) return this.#end(from);
    const update = decoding.readVarUint8Array(decoder);
    this.appended.push(update);
    this.#store(from, update, 2);
  }

  #store(from: FakeSocket, update: Uint8Array, kind: number): void {
    this.log.push(update);
    for (const socket of this.#open.keys()) if (socket !== from) socket.push(message(0, kind, update));
  }

  get words(): string {
    const doc = new Y.Doc();
    for (const update of this.log) Y.applyUpdate(doc, update);
    return doc.getText('t').toString();
  }
}

/**
 * A tab's page as its host drives it: a document that is over is replaced by a fresh one with
 * `after`, a seed is asked of the text handed over. Timers run at once and are written down.
 */
function tab(server: PageServer, options: Partial<LiveDocumentOptions> = {}) {
  const at = {
    live: undefined as unknown as LiveDocument,
    moved: [] as LiveMoved[],
    lost: [] as number[],
    waits: [] as number[],
    sizes: [] as number[],
    synced: 0,
    type: (words: string) => { const text = at.live.doc.getText('t'); text.insert(text.length, words); },
    get words() { return at.live.doc.getText('t').toString(); },
  };
  const start = (after?: LiveMoved) => {
    const doc = new Y.Doc();
    at.live = new LiveDocument(doc, {
      open: (stated) => server.connect(stated, options.writable ?? true),
      writable: true,
      random: () => 0.5,
      schedule: (run, ms) => { at.waits.push(ms); const timer = setImmediate(run); return () => clearImmediate(timer); },
      onSynced: () => { at.synced += 1; },
      onLost: (changes) => at.lost.push(changes),
      onSeed: (text) => { at.live.seed(() => doc.getText('t').insert(0, text)); },
      onSeedTooLarge: (bytes) => at.sizes.push(bytes),
      onMoved: (moved) => { at.moved.push(moved); at.live.destroy(); start(moved); },
      ...(after ? { after } : {}),
      ...options,
    });
  };
  start();
  return at;
}

const settled = async () => { for (let i = 0; i < 12; i += 1) await flush(); };

/** The records of words typed at `generation` by a tab since closed. */
function keptWords(words: string, generation?: number): KeptRecords {
  const doc = new Y.Doc();
  doc.getText('t').insert(0, words);
  return { owner: doc.clientID, updates: [Y.encodeStateAsUpdate(doc)], counts: [3], ...(generation === undefined ? {} : { generation }) };
}

const keeping = (...groups: KeptRecords[]) => {
  const store = keeper();
  for (const group of groups) store.groups.set(group.owner, group);
  return store;
};

test('a document says with every opening what it holds, and offline words of a standing generation are sent', async () => {
  const server = new PageServer(7);
  const page = tab(server);
  await settled();
  assert.equal(page.live.generation, 7);
  page.type('one ');
  server.drop();
  page.type('two');
  await settled();
  assert.deepEqual(server.stated, ['none', '7']);
  assert.equal(server.words, 'one two');
  page.live.destroy();

  const before = new PageServer();
  const old = tab(before);
  await settled();
  old.type('no generation told');
  before.drop();
  await settled();
  assert.deepEqual(before.stated, ['none', 'legacy']);
  assert.deepEqual(old.moved, []);
  old.live.destroy();
});

test('kept words that follow on what only the server holds state their generation, though nothing of them shows yet', async () => {
  const doc = new Y.Doc();
  doc.getText('t').insert(0, 'one ');
  const first = Y.encodeStateAsUpdate(doc);
  const vector = Y.encodeStateVector(doc);
  doc.getText('t').insert(4, 'two');
  const server = new PageServer(7);
  server.log = [first];
  const page = tab(server, { keep: keeping({ owner: 5, updates: [Y.encodeStateAsUpdate(doc, vector)], counts: [1], generation: 7 }) });
  await settled();
  assert.deepEqual(server.stated, ['7']);
  assert.equal(server.words, 'one two');
  page.live.destroy();
});

test('a moved document keeps and sends nothing more, and a fresh one starts from the seed', async () => {
  const server = new PageServer(7);
  const store = keeper();
  const page = tab(server, { keep: store });
  await settled();
  page.type('typed since the last save');
  const over = page.live;
  server.reset(8, 'the restored text');
  over.doc.getText('t').insert(0, 'typed into the old one');
  assert.deepEqual(store.kept, [], 'words of the generation that ended were kept anew');
  await settled();
  assert.deepEqual(page.moved, [{ cause: 'restore', silent: false, isTold: true, lost: 0, wait: 0, times: 0 }]);
  assert.deepEqual(server.stated, ['none', 'none']);
  assert.deepEqual(page.waits, [200], 'the move was waited out as a failure, or the seed was not waited for');
  assert.equal(page.words, 'the restored text');
  assert.equal(server.words, 'the restored text');
  assert.equal(page.live.generation, 8);
  page.live.destroy();

  // A tab whose device keeps nothing says how many changes went with it.
  const bare = tab(server);
  await settled();
  server.drop();
  bare.type('offline');
  server.reset(9, '');
  await settled();
  assert.deepEqual(bare.moved.map(({ lost }) => lost), [1]);
  bare.live.destroy();
});

test('a document moved again within ten seconds of its start waits, doubling; later it does not', async () => {
  const server = new PageServer(1);
  let now = 0;
  const page = tab(server, { now: () => now });
  await settled();
  for (let generation = 2; generation <= 4; generation += 1) {
    server.reset(generation, 'again');
    await settled();
  }
  now = 60_000;
  server.reset(5, 'later');
  await settled();
  assert.deepEqual(page.moved.map(({ wait }) => wait), [0, 1_000, 2_000, 0]);
  assert.deepEqual(page.waits.filter((wait) => wait >= 1_000), [1_000, 2_000]);
  page.live.destroy();
});

test('a move with no cause is told as one', async () => {
  const server = new PageServer(0);
  const page = tab(server, { writable: false });
  await settled();
  server.log = [Y.encodeStateAsUpdate(new Y.Doc())];
  server.cause = '';
  server.generation = 9;
  server.drop(4409, 'realtime.generation_moved:');
  await settled();
  assert.deepEqual(page.moved.map(({ cause }) => cause), ['']);
  page.live.destroy();
});

test('an owed seed is sent once: nothing before it, writable at 105, and a second writer takes it', async () => {
  const server = new PageServer();
  server.reset(3, 'from the page');
  const first = tab(server);
  const second = tab(server, { random: () => 0.9 });
  await settled();
  assert.equal(server.seeds.length, 1);
  assert.deepEqual(server.appended, [], 'more than the seed was sent');
  assert.deepEqual([first.words, second.words], ['from the page', 'from the page']);
  assert.deepEqual([first.synced, second.synced], [1, 1]);
  assert.deepEqual([first.live.handedEmpty, second.live.handedEmpty], [false, false]);
  assert.deepEqual([first.live.isHandedOut, second.live.isHandedOut], [true, true]);
  first.type(', and on');
  assert.equal(second.words, 'from the page, and on');
  first.live.destroy();
  second.live.destroy();
});

test('a writer waiting for the seed is not synced, and takes the one that arrives', async () => {
  const server = new PageServer();
  server.reset(3, 'from the page');
  const waiting = tab(server, { schedule: () => () => {} });
  await settled();
  assert.equal(waiting.synced, 0);
  assert.equal(waiting.live.isHandedOut, false);
  const reader = tab(server, { writable: false });
  await settled();
  assert.equal(reader.synced, 0, 'a reader was synced with a document that has no text yet');
  const seeder = tab(server);
  await settled();
  assert.equal(server.seeds.length, 1);
  assert.deepEqual([waiting.words, waiting.synced, waiting.live.isHandedOut], ['from the page', 1, true]);
  assert.deepEqual([reader.words, reader.synced, reader.live.isHandedOut], ['from the page', 1, true]);
  for (const each of [waiting, reader, seeder]) each.live.destroy();
});

test('an empty text seeds the empty document, whose state is two bytes', async () => {
  const server = new PageServer();
  server.reset(3, '');
  const page = tab(server);
  await settled();
  assert.deepEqual(server.seeds.map((seed) => [...seed]), [[0, 0]]);
  assert.equal(page.synced, 1);
  page.live.destroy();

  // The application seeds a document handed empty by itself: neither writer of a seed may be one.
  const fresh = new PageServer();
  fresh.reset(4, '');
  const tabs = [tab(fresh), tab(fresh, { random: () => 0.9 })];
  await settled();
  assert.equal(fresh.seeds.length, 1);
  assert.deepEqual(tabs.map(({ synced }) => synced), [1, 1]);
  assert.deepEqual(tabs.map(({ live }) => live.handedEmpty), [false, false]);
  for (const { live } of tabs) live.destroy();
});

test('a seed is never carried across a connection: the document is over, and the next one starts empty', async () => {
  for (const [code, reason, wait] of [[1006, '', 1_000], [4409, 'realtime.generation_moved:restore', 0], [4429, 'realtime.too_fast:45', 45_000]] as const) {
    const server = new PageServer();
    server.reset(3, 'the text');
    const page = tab(server, { keep: keeper() });
    const connect = server.connect.bind(server);
    // The first seed is lost with its connection.
    server.connect = (stated) => {
      const socket = connect(stated);
      const send = socket.send;
      socket.send = (data) => {
        if (data[0] !== 104) return send(data);
        server.connect = connect;
        return server.drop(code, reason);
      };
      return socket;
    };
    await settled();
    assert.deepEqual(page.moved, [{ cause: code === 4409 ? 'restore' : '', silent: true, isTold: false, lost: 0, wait, times: 0 }], String(code));
    assert.deepEqual(server.stated, ['none', 'none']);
    assert.deepEqual([server.seeds.length, server.words, page.words], [1, 'the text', 'the text']);
    page.live.destroy();
  }
});

test('another writer\'s seed reaching a document that holds one of its own ends that document', async () => {
  const server = new PageServer();
  server.reset(3, 'the text');
  let isFirst = true;
  const page = tab(server);
  const connect = server.connect.bind(server);
  server.connect = (stated) => {
    const socket = connect(stated);
    const send = socket.send;
    socket.send = (data) => {
      if (data[0] !== 104 || !isFirst) return send(data);
      isFirst = false;
      const other = new Y.Doc();
      other.getText('t').insert(0, 'the text');
      server.owed = false;
      server.log = [Y.encodeStateAsUpdate(other)];
      return socket.push(message(0, 1, server.log[0]!));
    };
    return socket;
  };
  await settled();
  assert.deepEqual(page.moved.map(({ silent }) => silent), [true]);
  assert.equal(page.words, 'the text', 'the text stands twice');
  assert.deepEqual(server.seeds, []);
  page.live.destroy();
});

test('a seed past the bound is not sent, its size is; one the server refuses to read is not retried', async () => {
  const server = new PageServer();
  server.reset(3, 'x');
  const page = tab(server, { keep: keeper() });
  page.live.doc.getText('t');
  const large = 'y'.repeat(SEED_MAX_BYTES);
  server.text = large;
  await settled();
  assert.equal(server.tooLarge.length, 1);
  assert.ok(server.tooLarge[0]! > SEED_MAX_BYTES);
  assert.deepEqual([page.sizes, page.synced, server.seeds.length], [server.tooLarge, 0, 0]);
  page.live.destroy();

  // Past the domain's bound, and past the most the connection reads.
  for (const refuse of [(strict: PageServer) => { strict.seedMax = 1; }, (strict: PageServer) => atSeed(strict, () => strict.drop(1009))]) {
    const strict = new PageServer();
    strict.reset(3, 'the text');
    refuse(strict);
    const store = keeper();
    const refused = tab(strict, { keep: store });
    await settled();
    assert.deepEqual([refused.live.status, refused.sizes.length, refused.moved.length], ['refused', 1, 0]);
    refused.type('into a document that is over');
    await settled();
    assert.deepEqual(store.kept, [], 'the page\'s own text was kept as the person\'s words');
    assert.equal(strict.stated.length, 1);
    refused.live.destroy();
  }
});

test('a change made before the seed is confirmed is kept, and sent after it', async () => {
  const server = new PageServer();
  server.reset(3, 'the text');
  const page = tab(server, { onSeed: (text) => { page.live.seed(() => page.live.doc.getText('t').insert(0, text)); } });
  const connect = server.connect.bind(server);
  server.connect = (stated) => {
    const socket = connect(stated);
    const send = socket.send;
    socket.send = (data) => { if (data[0] === 104) page.type(' and mine'); send(data); };
    return socket;
  };
  await settled();
  assert.equal(server.seeds.length, 1);
  assert.equal(server.appended.length, 1);
  assert.equal(server.words, 'the text and mine');
  assert.deepEqual([page.live.unsent, page.moved.length], [0, 0]);
  page.live.destroy();
});

test('words kept under a generation that ended are never sent; they are forgotten once the new one is handed out, and told once', async () => {
  for (const generation of [7, undefined]) {
    const server = new PageServer();
    server.reset(8, 'the restored text', 'erasure');
    const store = keeping(keptWords('an address', generation));
    const page = tab(server, { keep: store });
    await settled();
    assert.deepEqual(server.stated, [generation === undefined ? 'legacy' : '7', 'none']);
    assert.deepEqual(page.moved.map(({ cause, silent }) => [cause, silent]), [['erasure', false]]);
    assert.equal(server.words, 'the restored text');
    assert.deepEqual(server.appended, []);
    assert.equal(page.words, 'the restored text');
    assert.deepEqual(page.lost, [3]);
    assert.deepEqual(store.kept, []);
    page.live.destroy();
  }
});

test('words kept without a generation join generation 0, and their record says it from then on', async () => {
  const server = new PageServer(0);
  const store = keeping(keptWords('from before'));
  const page = tab(server, { keep: store });
  await settled();
  assert.deepEqual(server.stated, ['legacy']);
  assert.equal(server.words, 'from before');
  assert.deepEqual([...store.groups.values()].map((group) => group.generation), [0]);
  assert.deepEqual([page.moved, page.lost], [[], []]);
  page.live.destroy();
});

test('kept words of a page nobody wrote are its seed, seeded again after a drop, and what is typed since is sent after a reload', async () => {
  const server = new PageServer();
  server.reset(3, '', '');
  server.fresh = true;
  const store = keeping(keptWords('on the train'));
  const connect = server.connect.bind(server);
  server.connect = (stated) => {
    const socket = connect(stated);
    const send = socket.send;
    socket.send = (data) => {
      if (data[0] !== 104) return send(data);
      server.connect = connect;
      return server.drop();
    };
    return socket;
  };
  const page = tab(server, { keep: store });
  await settled();
  assert.deepEqual(server.stated, ['legacy', 'legacy']);
  assert.deepEqual([server.seeds.length, server.words, page.lost], [1, 'on the train', []]);
  assert.deepEqual(store.kept, [], 'the seed is stored, its words still kept');
  page.type(', and home');
  // Lost on the way: the server never stored it.
  server.log = server.log.slice(0, 1);
  server.drop();
  await flush();
  page.live.destroy();
  assert.deepEqual([...store.groups.values()].map((group) => group.generation), [3]);
  const reloaded = tab(server, { keep: store });
  await settled();
  assert.equal(server.stated.at(-1), '3');
  assert.equal(server.words, 'on the train, and home');
  reloaded.live.destroy();
});

test('a seed stored whose confirmation was lost: its kept words are forgotten from the hand-out, and nobody is told of a loss', async () => {
  const server = new PageServer();
  server.reset(3, '', '');
  server.fresh = true;
  const store = keeping(keptWords('on the train'));
  const connect = server.connect.bind(server);
  server.connect = (stated) => {
    const socket = connect(stated);
    const push = socket.push.bind(socket);
    socket.push = (data) => {
      if (data[0] !== 105) return push(data);
      server.connect = connect;
      return server.drop();
    };
    return socket;
  };
  const page = tab(server, { keep: store });
  await settled();
  assert.deepEqual(server.stated, ['legacy', 'legacy', 'none']);
  assert.deepEqual([server.words, page.words, page.lost, store.kept], ['on the train', 'on the train', [], []]);
  assert.equal(server.seeds.length, 1);
  assert.deepEqual(page.moved.map(({ cause }) => cause), ['', '']);
  page.live.destroy();
});

test('keys of two generations at one opening: the standing one\'s words are sent, the ended one\'s are not', async () => {
  const server = new PageServer(8);
  const store = keeping(keptWords('old', 7), keptWords('new', 8));
  const page = tab(server, { keep: store });
  await settled();
  assert.deepEqual(server.stated, ['none']);
  assert.equal(server.words, 'new');
  assert.deepEqual(page.lost, [3]);
  assert.deepEqual([...store.groups.values()].map((group) => group.generation), [8]);
  page.live.destroy();
});

test('a tab at the new generation answers beside a key of the old one and one without: nothing of either is sent', async () => {
  const server = new PageServer(8);
  const store = keeper();
  const page = tab(server, { keep: store });
  await settled();
  for (const group of [keptWords('old', 7), keptWords('older')]) store.groups.set(group.owner, group);
  server.drop();
  await settled();
  assert.deepEqual([server.words, server.appended, page.lost], ['', [], [6]]);
  assert.deepEqual(store.kept, []);
  page.live.destroy();
});

test('a server that tells no generation leaves a key with one untouched', async () => {
  const server = new PageServer();
  const store = keeper();
  const page = tab(server, { keep: store });
  await settled();
  const kept = keptWords('of generation 8', 8);
  store.groups.set(kept.owner, kept);
  server.drop();
  await settled();
  assert.deepEqual([server.words, page.lost, store.kept.length], ['', [], 1]);
  page.live.destroy();
});

test('a reader moves too, and leaves a writer\'s kept key alone', async () => {
  const server = new PageServer(7);
  server.log = [Y.encodeStateAsUpdate(new Y.Doc())];
  const store = keeping(keptWords('a writer\'s', 7));
  const page = tab(server, { keep: store, writable: false });
  await settled();
  server.reset(8, 'the text');
  await settled();
  assert.deepEqual(page.moved.map(({ cause, lost }) => [cause, lost]), [['restore', 0]]);
  assert.deepEqual([page.lost, store.kept.length], [[], 1]);
  page.live.destroy();
});

test('no answer is sent where nothing differs, after a deletion too', async () => {
  const server = new PageServer(7);
  const page = tab(server);
  await settled();
  assert.deepEqual(server.appended, [], 'an empty document answered');
  page.type('words');
  page.live.doc.getText('t').delete(0, 2);
  const stored = server.appended.length;
  server.drop();
  await settled();
  assert.equal(server.appended.length, stored, 'an answer of deletions the server handed out was sent');
  // A deletion the server lacks is an answer.
  server.log = server.log.slice(0, 1);
  server.drop();
  await settled();
  assert.equal(server.appended.length, stored + 1);
  assert.equal(server.words, 'rds');
  page.live.destroy();
});

/** A store whose load number `at` answers what it read only once `go` is called. */
function slowLoad(store: ReturnType<typeof keeper>, at: number) {
  let go = () => {};
  const until = new Promise<void>((resolve) => { go = resolve; });
  let loads = 0;
  const load = async () => {
    loads += 1;
    const read = await store.load();
    if (loads === at) await until;
    return read;
  };
  return { keep: { ...store, load } as UpdateKeeper, go };
}

test('a store that answers after its connection ended decides nothing: ended words are judged by the next hand-out', async () => {
  const server = new PageServer(8);
  const store = keeper();
  const { keep, go } = slowLoad(store, 2);
  const page = tab(server, { keep });
  // Kept after the opening read the store, so the answer's own load is the first to see it.
  const kept = keptWords('an erased address');
  store.groups.set(kept.owner, kept);
  await settled();
  const connect = server.connect.bind(server);
  const opening = new FakeSocket();
  server.connect = () => { server.connect = connect; return opening; };
  server.drop();
  await settled();
  go();
  await settled();
  assert.deepEqual([page.words, page.lost, store.kept.length], ['', [], 1], 'judged without a connection');
  opening.drop();
  await settled();
  assert.deepEqual([server.words, server.appended, page.words], ['', [], '']);
  assert.deepEqual([page.lost, store.kept], [[3], []]);
  page.live.destroy();
});

test('a loss is told only where a key was deleted: not of one stamped anew meanwhile, nor by a store that refuses', async () => {
  const server = new PageServer(8);
  const store = keeper();
  const kept = keptWords('mine');
  // The tab the key belongs to stamps it with the generation it was just told.
  const stamping = tab(server, { keep: { ...store, forget: async (seen) => {
    store.groups.set(kept.owner, { ...kept, generation: 8 });
    return store.forget(seen);
  } } });
  store.groups.set(kept.owner, kept);
  await settled();
  assert.deepEqual([stamping.lost, store.kept.length], [[], 1]);
  server.drop();
  await settled();
  assert.deepEqual([server.words, stamping.lost], ['mine', []], 'words that were sent were told as lost');
  stamping.live.destroy();

  const standing = new PageServer(8);
  const full = keeper();
  let isRefusing = true;
  const page = tab(standing, { keep: { ...full, forget: async (seen) => {
    if (isRefusing) throw new Error('refused');
    return full.forget(seen);
  } } });
  const old = keptWords('old', 7);
  full.groups.set(old.owner, old);
  await settled();
  standing.drop();
  await settled();
  assert.deepEqual([page.lost, full.kept.length], [[], 1], 'told although the key still stands');
  isRefusing = false;
  standing.drop();
  await settled();
  assert.deepEqual([page.lost, full.kept], [[3], []]);
  page.live.destroy();
});

test('two tabs that judge one ended key tell its loss once', async () => {
  const server = new PageServer(8);
  const store = keeper();
  const slow = { ...store, load: async () => { const read = await store.load(); await flush(); return read; } };
  const tabs = [tab(server, { keep: slow }), tab(server, { keep: slow })];
  await settled();
  const kept = keptWords('old', 7);
  store.groups.set(kept.owner, kept);
  server.drop();
  await settled();
  assert.deepEqual(tabs.flatMap(({ lost }) => lost), [3]);
  assert.deepEqual(store.kept, []);
  for (const { live } of tabs) live.destroy();
});

/** Runs `then` in place of the server's part at the next seeds sent, `times` of them. */
function atSeed(server: PageServer, then: () => void, times = 1): void {
  const connect = server.connect.bind(server);
  let left = times;
  server.connect = (stated, writable) => {
    const socket = connect(stated, writable);
    const send = socket.send;
    socket.send = (data) => {
      if (data[0] !== 104 || left === 0) return send(data);
      left -= 1;
      return then();
    };
    return socket;
  };
}

test('a move is told once, however often the seed after it is lost', async () => {
  const server = new PageServer();
  server.reset(8, 'the restored text');
  atSeed(server, () => server.drop(), 2);
  const store = keeping(keptWords('old', 7));
  const page = tab(server, { keep: store });
  await settled();
  await settled();
  assert.deepEqual(server.stated, ['7', 'none', 'none', 'none'], 'the ended words were taken in again');
  assert.deepEqual(page.moved.map(({ cause, silent }) => [cause, silent]), [['restore', false], ['', true], ['', true]]);
  assert.deepEqual([page.lost, store.kept, page.words, server.words], [[3], [], 'the restored text', 'the restored text']);
  page.live.destroy();
});

test('kept words with a deletion are the seed as they are, without the page\'s text, and forgotten at its confirmation', async () => {
  const doc = new Y.Doc();
  doc.getText('t').insert(0, 'on the late train');
  doc.getText('t').delete(7, 5);
  const server = new PageServer();
  server.reset(3, '', '');
  server.fresh = true;
  const store = keeping({ owner: doc.clientID, updates: [Y.encodeStateAsUpdate(doc)], counts: [2] });
  let asked = 0;
  const page = tab(server, { keep: store, onSeed: () => { asked += 1; } });
  await settled();
  assert.equal(asked, 0, 'the page\'s text was asked for beside the kept words');
  assert.deepEqual([server.words, server.seeds.length], ['on the train', 1]);
  assert.deepEqual([store.kept, page.live.unsent, page.lost], [[], 0, []]);
  page.live.destroy();
});

test('access that ends before the seed is confirmed ends the document, and its text is not kept as words', async () => {
  const server = new PageServer();
  server.reset(3, 'the text');
  atSeed(server, () => server.drop(4403, 'realtime.access_ended'));
  const store = keeper();
  const page = tab(server, { keep: store });
  await settled();
  assert.deepEqual([page.live.status, page.moved.length, server.stated.length], ['refused', 0, 1]);
  assert.deepEqual([store.kept, page.live.unsent], [[], 0]);
  page.live.destroy();
});

test('words a full store refused are told with the move; those it still holds under another key are not, where the move is silent', async () => {
  const refusing = async (_: number, updates: readonly Uint8Array[]) => { if (updates.length > 0) throw new Error('full'); };
  const server = new PageServer(7);
  const page = tab(server, { keep: { ...keeper(), save: refusing } });
  await settled();
  server.drop();
  page.type('offline');
  server.reset(8, 'the text');
  await settled();
  assert.deepEqual(page.moved.map(({ silent, lost }) => [silent, lost]), [[false, 1]]);
  page.live.destroy();

  const unwritten = new PageServer();
  unwritten.reset(3, '', '');
  unwritten.fresh = true;
  atSeed(unwritten, () => unwritten.drop());
  const seeding = tab(unwritten, { keep: { ...keeping(keptWords('on the train')), save: refusing } });
  await settled();
  assert.deepEqual(seeding.moved.map(({ silent, lost }) => [silent, lost]), [[true, 0]]);
  assert.equal(unwritten.words, 'on the train');
  seeding.live.destroy();
});

test('the wait of a document moved again and again ends at thirty seconds', async () => {
  const server = new PageServer(1);
  const page = tab(server, { now: () => 0 });
  await settled();
  for (let generation = 2; generation <= 9; generation += 1) {
    server.reset(generation, 'again');
    await settled();
  }
  assert.deepEqual(page.moved.map(({ wait }) => wait), [0, 1_000, 2_000, 4_000, 8_000, 16_000, 30_000, 30_000]);
  page.live.destroy();
});

test('a document moved under a host that makes no next one is refused, and counts nothing', async () => {
  const server = new PageServer(8);
  const live = new LiveDocument(new Y.Doc(), { open: (stated) => server.connect(stated), writable: true, keep: keeping(keptWords('old', 7)) });
  await flush();
  assert.equal(live.unsent, 3);
  await settled();
  assert.deepEqual([live.status, live.unsent, server.stated], ['refused', 0, ['7']]);
  live.destroy();
});
