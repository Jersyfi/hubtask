// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { TRAIL_MS, broughtTo, firstName, followedView, followedViewport, othersOf, toldState, peersOf, peopleOf, pointsOnTurn, presenterOf, presentingStarts, followEnds, followShown, restoredVersion, restorer, timedOutUnheard, revealer, startedPresenting, summoner, trailOf, trailedOf, viewCentre } from './peers.ts';

const states = new Map<number, unknown>([
  [1, { name: 'Me', cursor: { x: 0, y: 0 } }],
  [2, { name: 'Ada', cursor: { x: 10, y: 20 }, view: { x: 500, y: 300, zoom: 2 }, writes: 2 }],
  [3, { cursor: { x: 5, y: 5 } }],
  [4, null],
]);

test('UC-CNV-05 check 3: the others are listed with their names and cursors, never the reader', () => {
  const peers = peersOf(states, 1, 'Someone');
  assert.deepEqual(peers.map((p) => p.name), ['Ada', 'Someone']);
  assert.deepEqual(peers[0]?.cursor, { x: 10, y: 20 });
  assert.deepEqual(peers.map((p) => p.writes), [true, false], 'who may write is read from `writes` alone');
});

test('a writer of a newer scene version is a writer, so its Reveal and its call reach this release (D-29)', () => {
  const read = (writes: unknown) => peersOf(new Map<number, unknown>([[1, {}], [2, { name: 'Ada', writes }]]), 1, 'Someone')[0]?.writes;
  assert.deepEqual([read(2), read(3), read(1), read('3'), read(undefined)], [true, true, false, false, false]);
});

test('UC-CNV-05 check 3: following centres on the person\'s view', () => {
  const peers = peersOf(states, 1, 'Someone');
  assert.deepEqual(followedViewport(peers, 2, { width: 800, height: 400 }), { zoom: 2, x: 300, y: 200 });
  assert.equal(followedViewport(peers, 3, { width: 800, height: 400 }), undefined, 'no view said yet, nothing moves');
});

test('D-22: one account in two tabs is one person, two accounts of one name stay two, one\'s own other tab is left out, a view without an account is a person', () => {
  const peers = peersOf(new Map<number, unknown>([
    [1, { account: 'me', name: 'Me' }],
    [2, { account: 'amelia', name: 'Amelia Hughes', view: { x: 0, y: 0, zoom: 1 }, writes: 2 }],
    [3, { account: 'amelia', name: 'Amelia Hughes', view: { x: 9, y: 9, zoom: 1 } }],
    [4, { account: 'other-amelia', name: 'Amelia Hughes', writes: 2 }],
    [5, { account: 'me', name: 'Me', writes: 2 }],
    [6, { name: 'Sven Roth' }],
  ]), 1, 'Someone');
  const people = peopleOf(peers, 'me', (id) => (id === 3 ? 2 : 1));
  assert.deepEqual(people.map((p) => [p.key, p.name]), [['amelia', 'Amelia Hughes'], ['other-amelia', 'Amelia Hughes'], ['client:6', 'Sven Roth']]);
  assert.deepEqual(people[0]?.views.map((v) => v.id), [3, 2], 'the view that moved last is not first');
  assert.equal(people[0]?.writes, true, 'a person writes when any of their views writes');
  assert.equal(people.filter((p) => p.writes).length, 2, 'the writers are counted by view, or one\'s own tab counts');
  assert.equal(followedView(people[0]!)?.id, 3, 'a person is not followed to the view that moved last');
  assert.equal(peopleOf(peers, undefined).length, 4, 'before one\'s account is known, one\'s own other tab is a person');
});

test('D-22: an account is read as a string of at most 64 characters, otherwise none', () => {
  const read = (account: unknown) => peersOf(new Map<number, unknown>([[2, { account, name: 'Ada' }]]), 1, 'Someone')[0]?.account;
  assert.equal(read('a'.repeat(64)), 'a'.repeat(64));
  assert.equal(read('a'.repeat(65)), undefined);
  assert.equal(read(7), undefined);
  assert.equal(read(''), undefined);
});

test('UC-CNV-05 check 3: the view told is its middle on the board, which a follower centres on again', () => {
  const view = { x: 100, y: 40, zoom: 2, width: 800, height: 400 };
  const told = viewCentre(view);
  assert.deepEqual(told, { x: 300, y: 140, zoom: 2 });
  const follower = followedViewport([{ id: 9, name: 'Ada', view: told, writes: true }], 9, { width: 800, height: 400 });
  assert.deepEqual(follower, { zoom: 2, x: 100, y: 40 }, 'the follower does not see what the followed person sees');
});

test('UC-CNV-05 check 9: a writer\'s rising call brings this device to them; a first sight, a reader and an unchanged count bring nobody', () => {
  const seen = new Map<number, number>();
  const at = (seq: number | undefined, writes = true) => peersOf(new Map<number, unknown>([[1, {}], [2, { name: 'Ada', writes: writes ? 2 : undefined, summon: seq === undefined ? undefined : { seq } }]]), 1, 'Someone');
  assert.equal(summoner(at(undefined), seen), undefined);
  assert.equal(summoner(at(1), seen)?.name, 'Ada', 'the first call of someone here brought nobody');
  const later = new Map<number, number>();
  assert.equal(summoner(at(3), later), undefined, 'a call made before this device came brought it');
  assert.equal(summoner(at(3), later), undefined);
  assert.equal(summoner(at(4), later)?.name, 'Ada');
  assert.equal(summoner(at(5, false), later), undefined, 'a reader brought someone');
  // A call seen once does not bring again when the caller's state comes back after a gap (a reconnect).
  assert.equal(summoner(at(undefined), later), undefined);
  assert.equal(summoner(at(5), later), undefined, 'a call already seen brought this device again');
  assert.equal(summoner(at(6), later)?.name, 'Ada');
});

test('UC-CNV-05 check 9: a call does not pull a presenting device away, and brings it no more once it stops presenting', () => {
  const seen = new Map<number, number>();
  const at = (seq: number) => peersOf(new Map<number, unknown>([[1, {}], [2, { name: 'Ada', writes: 2, summon: { seq } }]]), 1, 'Someone');
  assert.equal(broughtTo(at(1), seen, false), undefined);
  assert.equal(broughtTo(at(2), seen, true), undefined, 'a call pulled the presenting device away');
  assert.equal(broughtTo(at(2), seen, false), undefined, 'a call made while presenting brought the device once it stopped');
  assert.equal(broughtTo(at(3), seen, false)?.name, 'Ada');
});

test('UC-CNV-05 check 7: a Reveal seen made is said once; one made before this device saw its person, or seen again after a gap, is said by nobody', () => {
  const at = (seq: number | undefined, writes = true) => peersOf(new Map<number, unknown>([[1, {}], [2, { name: 'Ada', writes: writes ? 2 : undefined, reveal: seq === undefined ? undefined : { seq } }]]), 1, 'Someone');
  const here = new Map<number, number>();
  assert.equal(revealer(at(undefined), here), undefined);
  assert.equal(revealer(at(1), here)?.name, 'Ada', 'a Reveal made while this device was here was not said');
  assert.equal(revealer(at(1), here), undefined, 'a Reveal was said twice');
  // A device that opens the board later first sees the count the Reveal left behind.
  const later = new Map<number, number>();
  assert.equal(revealer(at(2), later), undefined, 'a Reveal made before this device came was said');
  assert.equal(revealer(at(2), later), undefined);
  // The person's state goes away and comes back, as after a reconnect.
  assert.equal(revealer(at(undefined), later), undefined);
  assert.equal(revealer(at(2), later), undefined, 'a Reveal already seen was said again after a gap');
  assert.equal(revealer(at(3), later)?.name, 'Ada');
  assert.equal(revealer(at(4, false), later), undefined, 'a reader\'s count was said');
  // A Reveal and a call are counted apart: one never tells the other.
  assert.equal(summoner(at(5), new Map([[2, 0]])), undefined, 'a Reveal brought this device');
});

test('UC-CNV-05 check 8: the trail is the last 600 ms of the pointer, at most 24 positions, oldest first', () => {
  const points = Array.from({ length: 40 }, (_, i) => ({ x: i + 0.4, y: 2 * i, at: 1000 + i * 10 }));
  const now = 1000 + 39 * 10;
  const trail = trailOf(points, now);
  assert.equal(trail.length, 48);
  assert.deepEqual(trail.slice(-2), [39, 78]);
  assert.deepEqual(trailOf(points, now + TRAIL_MS + 400), [], 'a pointer at rest leaves no trail');
});

test('UC-CNV-05 check 8: the trail starts again on another frame and when presenting ends, so no line joins two frames', () => {
  const points = [{ x: 1, y: 2, at: 10 }, { x: 3, y: 4, at: 20 }];
  assert.deepEqual(pointsOnTurn(points, 'f1', 'f1'), points);
  assert.deepEqual(pointsOnTurn(points, 'f1', 'f2'), [], 'the trail ran on into the next frame');
  assert.deepEqual(pointsOnTurn(points, 'f1', undefined), [], 'the trail stayed after presenting');
  assert.deepEqual(pointsOnTurn(points, undefined, 'f1'), []);
});

test('UC-CNV-05 check 8: another client\'s trail and frame are read within their bounds, anything else is dropped', () => {
  const read = (state: unknown) => peersOf(new Map<number, unknown>([[1, {}], [2, state]]), 1, 'Someone')[0];
  assert.deepEqual(read({ presenting: { frame: 'f1' }, trail: [1, 2, 3, 4] })?.trail, [1, 2, 3, 4]);
  assert.equal(read({ presenting: { frame: 'f1' } })?.presenting, 'f1');
  assert.equal(read({ trail: [1, 2, 3] })?.trail, undefined, 'an odd trail was drawn');
  assert.equal(read({ trail: Array.from({ length: 50 }, () => 1) })?.trail, undefined, 'a trail past its bound was drawn');
  assert.equal(read({ trail: [1, 'x'] })?.trail, undefined);
});

test('a person is named by the first word of their name, as the session bar names them', () => {
  assert.equal(firstName('Jérôme  Winkel'), 'Jérôme');
  assert.equal(firstName(' Ada '), 'Ada');
});

test('one telling is one state: the view, the cursor and the trail together, the rest of the state kept', () => {
  const view = { x: 10, y: 20, zoom: 1 };
  assert.deepEqual(toldState({ name: 'Ada', summon: { seq: 2 }, reveal: { seq: 1 } }, view, { x: 1.6, y: 2.2 }, [1, 2, 3, 4]), { name: 'Ada', summon: { seq: 2 }, reveal: { seq: 1 }, view, cursor: { x: 2, y: 2 }, trail: [1, 2, 3, 4] });
  assert.equal(toldState({ trail: [1, 2] }, view, undefined, []).trail, undefined, 'an empty trail stays behind');
  assert.deepEqual(toldState(null, view), { view });
});

test('UC-CNV-05 checks 7 and 9: a writer whose saves failed says it saves no more and is still a writer: its Reveal and its call are said', () => {
  const at = (field: 'reveal' | 'summon', seq: number) => peersOf(new Map<number, unknown>([[1, {}], [2, { name: 'Ada', writes: 2, saves: false, [field]: { seq } }]]), 1, 'Someone');
  assert.equal(at('reveal', 1)[0]?.writes, true, 'a writer that saves no more is not counted a writer');
  const here = new Map<number, number>();
  revealer(at('reveal', 1), here);
  assert.equal(revealer(at('reveal', 2), here)?.name, 'Ada', 'its Reveal was said to nobody');
  const seen = new Map<number, number>();
  summoner(at('summon', 1), seen);
  assert.equal(summoner(at('summon', 2), seen)?.name, 'Ada', 'its call brought nobody');
});

test('D-21: the presenter is read from `presenting`, followed to the view that presents, and a malformed `presenting` makes nobody a presenter', () => {
  const peers = peersOf(new Map<number, unknown>([
    [2, { account: 'ada', name: 'Ada', view: { x: 0, y: 0, zoom: 1 } }],
    [3, { account: 'ada', name: 'Ada', view: { x: 5, y: 5, zoom: 1 }, presenting: { frame: 'f1' } }],
    [4, { account: 'sven', name: 'Sven', presenting: { frame: 7 } }],
    [5, { account: 'mia', name: 'Mia', presenting: 'f1' }],
  ]), 1, 'Someone');
  const people = peopleOf(peers, undefined, (id) => (id === 2 ? 9 : 1));
  assert.equal(presenterOf(people)?.key, 'ada');
  assert.equal(followedView(presenterOf(people)!)?.id, 3, 'a presenter is followed to the view that moved last, not the one that presents');
  assert.equal(presenterOf(peopleOf(peers.filter((p) => p.id !== 3), undefined)), undefined, 'a malformed presenting makes a presenter');
});

test('D-21: each start of presenting is said once, again after it stopped, and not for a frame turned', () => {
  const seen = new Set<number>();
  const at = (presenting?: string) => [{ id: 2, name: 'Ada', writes: true, ...(presenting ? { presenting } : {}) }];
  assert.deepEqual(startedPresenting(at('f1'), seen).map((p) => p.id), [2]);
  assert.deepEqual(startedPresenting(at('f2'), seen), [], 'the next frame is said as a start');
  assert.deepEqual(startedPresenting(at(), seen), []);
  assert.deepEqual(startedPresenting(at('f1'), seen).map((p) => p.id), [2], 'a start after a stop is not said');
  assert.deepEqual(startedPresenting([], seen), []);
  assert.deepEqual(startedPresenting(at('f1'), seen).map((p) => p.id), [2], 'a start after leaving and coming back is not said');
});

test('D-28: a version brought back is told once to whoever saw its person before, never to a later comer, never from a reader', () => {
  const seen = new Map<number, number>();
  const ada = (seq?: number, writes = true) => ({ id: 2, name: 'Ada', writes, ...(seq !== undefined ? { restore: { seq, at: '2026-12-01T10:00:00Z' } } : {}) });
  assert.equal(restorer([ada()], seen), undefined);
  assert.equal(restorer([ada(1)], seen)?.restore?.at, '2026-12-01T10:00:00Z');
  assert.equal(restorer([ada(1)], seen), undefined, 'a repeated state tells again');
  assert.equal(restorer([ada(2)], seen)?.id, 2, 'a second restore is not told');
  const later = new Map<number, number>();
  assert.equal(restorer([ada(2)], later), undefined, 'a later comer is told');
  assert.equal(restorer([ada(3, false)], later), undefined, 'a reader\'s count tells');
  const read = (restore: unknown) => peersOf(new Map<number, unknown>([[2, { name: 'Ada', restore }]]), 1, 'Someone')[0]?.restore;
  assert.equal(read({ seq: 1, at: 'x'.repeat(41) }), undefined, 'a time past 40 characters is read');
  assert.equal(read({ seq: '1', at: 'x' }), undefined);
});

test('D-22: one\'s own other views draw no pointer and no face and are not said to present; their call brings this view, and their trail is drawn while followed', () => {
  const at = (seq: number, presenting?: string) => peersOf(new Map<number, unknown>([
    [1, { account: 'me', name: 'Me' }],
    [2, { account: 'me', name: 'Me', writes: 2, cursor: { x: 1, y: 1 }, view: { x: 0, y: 0, zoom: 1 }, summon: { seq }, trail: [1, 1, 2, 2], ...(presenting ? { presenting: { frame: presenting } } : {}) }],
    [3, { account: 'ada', name: 'Ada', writes: 2, cursor: { x: 2, y: 2 }, presenting: { frame: 'f9' } }],
  ]), 1, 'Someone');
  // The pointers, the faces, the people list and its counts.
  const others = othersOf(at(1, 'f1'), 'me');
  assert.deepEqual(others.map((p) => p.id), [3], 'one\'s own other view is drawn as another person');
  assert.deepEqual(peopleOf(others, 'me').map((p) => p.key), ['ada'], 'one\'s own other view has a face');
  // "{name} presents." is said for another person only.
  const seen = new Set<number>();
  assert.deepEqual(presentingStarts(at(1, 'f1'), 'me', seen), [at(1, 'f1')[1]], 'one\'s own other view is said to present');
  assert.deepEqual(presentingStarts(at(1, 'f2'), 'me', seen), [], 'a frame turned is a new start');
  // A call from one's own other tab brings this one: *Bring everyone to me* moves every tab.
  const calls = new Map<number, number>();
  broughtTo(at(1), calls, false);
  assert.equal(broughtTo(at(2), calls, false)?.id, 2, 'one\'s own call from another tab brings this one nowhere');
  // The trail: the others', and one's own other view's while this view follows it.
  const own = at(1, 'f1')[0];
  assert.deepEqual(trailedOf(others, own, 'me').map((p) => p.id), [3, 2], 'the followed own view draws no trail');
  assert.deepEqual(trailedOf(others, undefined, 'me').map((p) => p.id), [3]);
  assert.deepEqual(trailedOf(others, others[0], 'me').map((p) => p.id), [3], 'a followed person\'s view is drawn twice');
});

test('D-22: while one\'s account is read no start of presenting is said; once known, the others\' are; where the read failed, every view\'s is', () => {
  const views = peersOf(new Map<number, unknown>([
    [1, {}],
    [2, { account: 'me', name: 'Me', presenting: { frame: 'f1' } }],
    [3, { account: 'ada', name: 'Ada', presenting: { frame: 'f1' } }],
  ]), 1, 'Someone');
  assert.deepEqual(othersOf(views, undefined).map((p) => p.id), [2, 3]);
  const seen = new Set<number>();
  assert.deepEqual(presentingStarts(views, undefined, seen), [], '"{own name} presents." is said before the account is known');
  assert.equal(seen.size, 0, 'a start is noted before it can be told apart');
  assert.deepEqual(presentingStarts(views, 'me', seen).map((p) => p.id), [3], 'once the account is known, another person\'s held start is not said, or one\'s own is');
  assert.deepEqual(presentingStarts(views, 'me', seen), [], 'a held start is said twice');
  // The read of the account ended without one (refused or failed): nothing can be told apart, and every start is said.
  assert.deepEqual(presentingStarts(views, null, new Set<number>()).map((p) => p.id), [2, 3], 'another person\'s start is never said where the account is not answered');
});

test('the others read the version brought back by the one the restorer names, and an older restorer\'s by its moment', () => {
  const read = (restore: unknown) => peersOf(new Map<number, unknown>([[2, { name: 'Ada', restore }]]), 1, 'Someone')[0]?.restore;
  assert.deepEqual(read({ seq: 1, at: '2026-12-17T14:32:08Z', version: 3 }), { seq: 1, at: '2026-12-17T14:32:08Z', version: 3 });
  assert.deepEqual(read({ seq: 1, at: '2026-12-17T14:32:08Z', version: 'three' }), { seq: 1, at: '2026-12-17T14:32:08Z' }, 'a version that is no whole number is read');
  const versions = [
    { seq: 4, created_at: '2026-12-17T14:32:08Z' },
    { seq: 3, created_at: '2026-12-17T14:32:08Z' },
  ];
  assert.equal(restoredVersion({ at: '2026-12-17T14:32:08Z', version: 3 }, versions)?.seq, 3, 'two versions of one moment are not told apart by the one named');
  assert.equal(restoredVersion({ at: '2026-12-17T14:32:08Z' }, versions)?.seq, 4, 'an older restorer\'s version is not found by its moment');
  assert.equal(restoredVersion({ at: '2026-12-17T14:32:08Z', version: 9 }, versions), undefined, 'a version no longer listed is guessed');
});

test('a follow ends when its person leaves, and a follow begun while they presented ends with the presentation (UC-CNV-05 check 3)', () => {
  const ana = (presenting?: string) => ({ key: 'ana', name: 'Ana', views: [{ id: 2, name: 'Ana', writes: true, ...(presenting ? { presenting } : {}) }] });
  assert.equal(followEnds(undefined, false), 'left');
  assert.equal(followEnds(ana('f1'), true), undefined, 'a follow ended while the presentation goes on');
  assert.equal(followEnds(ana(), true), 'presenting_ended', 'a follow begun while presenting outlived the presentation');
  assert.equal(followEnds(ana(), false), undefined, 'a follow begun without a presentation ended with none');
});

// This device's own connection drops: the others are gone from its awareness, though they are
// still on the board. The follow is held and nothing is said; once the connection is back and
// everyone present was heard, the person is there and it goes on, or is not and it ends, said once.
test('a follow is held while this device has not heard from the board since its own connection dropped', () => {
  const ana = { key: 'ana', name: 'Ana', views: [{ id: 2, name: 'Ana', writes: true }] };
  assert.equal(followEnds(undefined, false, false), undefined, 'one\'s own drop ended the follow');
  assert.equal(followEnds(undefined, true, false), undefined);
  assert.equal(followEnds(ana, false, false), undefined);
  assert.equal(followEnds(undefined, false, true), 'left', 'heard from everyone, the person is gone');
});

// The awareness library removes a state by the wall clock (origin `timeout`). Waking from sleep, or
// a clock set forward, removes everyone though nobody left: measured on the monotonic clock, this
// device heard nothing for the timeout, or heard the removed person within it.
test('a removal by the timeout is held as unheard where this device slept or its clock jumped', () => {
  const timeout = 30_000;
  // Messages arrived until a moment ago, the person's last renewal 31 s ago: they dropped.
  assert.equal(timedOutUnheard(100_000, 99_000, [69_000], timeout), false);
  // Nothing heard from anyone for 60 s: this device was asleep or cut off.
  assert.equal(timedOutUnheard(100_000, 40_000, [40_000], timeout), true);
  // The person was heard 2 s ago: the wall clock jumped, the monotonic one did not.
  assert.equal(timedOutUnheard(100_000, 98_000, [98_000], timeout), true);
  // A person never heard on this clock is judged by this device's own hearing alone.
  assert.equal(timedOutUnheard(100_000, 99_000, [undefined], timeout), false);
});

// A follow held through one's own drop keeps its bar: the person is gone from this device's
// awareness, not from the board.
test('followShown: the bar names the person followed, the last name heard while the follow is held, nobody once it ended', () => {
  assert.equal(followShown('Ada Lovelace', 'a1', 'Ada Lovelace'), 'Ada Lovelace');
  assert.equal(followShown(undefined, 'a1', 'Ada Lovelace'), 'Ada Lovelace', 'a held follow loses its bar');
  assert.equal(followShown(undefined, undefined, 'Ada Lovelace'), undefined);
});
