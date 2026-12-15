// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The one full-screen helper of presenting and Focus (UC-CNV-01/34): whether the browser took full
// screen, leaving it, and the moment it is gone.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { enterFullScreen, leaveFullScreen, onFullScreenGone, type FullScreenDocument } from './fullscreen.ts';

class FakeDocument extends EventTarget implements FullScreenDocument {
  fullscreenElement: Element | null = null;
  exits = 0;
  readonly fullscreenEnabled: boolean;
  constructor(isEnabled = true) {
    super();
    this.fullscreenEnabled = isEnabled;
  }
  exitFullscreen(): Promise<void> {
    this.exits += 1;
    this.fullscreenElement = null;
    return Promise.resolve();
  }
  change(element: Element | null): void {
    this.fullscreenElement = element;
    this.dispatchEvent(new Event('fullscreenchange'));
  }
}

const elementThat = (answer: 'grants' | 'refuses', doc: FakeDocument) => {
  const element = { asked: 0 } as unknown as Element & { asked: number };
  element.requestFullscreen = () => {
    element.asked += 1;
    if (answer === 'refuses') return Promise.reject(new TypeError('refused'));
    doc.fullscreenElement = element;
    return Promise.resolve();
  };
  return element;
};

test('enter answers false where the browser offers no full screen, and asks nothing', async () => {
  const doc = new FakeDocument(false);
  const element = elementThat('grants', doc);
  assert.equal(await enterFullScreen(element, doc), false);
  assert.equal(element.asked, 0);
  assert.equal(await enterFullScreen({} as Element, new FakeDocument()), false, 'an element without the request, as on most phones');
});

test('enter answers whether the browser took full screen: true where it resolves, false where it refuses', async () => {
  const doc = new FakeDocument();
  assert.equal(await enterFullScreen(elementThat('grants', doc), doc), true);
  assert.equal(await enterFullScreen(elementThat('refuses', doc), new FakeDocument()), false);
});

test('a fullscreenchange to none is seen; one to another element is not, nor one after stopping', () => {
  const doc = new FakeDocument();
  let gone = 0;
  const stop = onFullScreenGone(() => (gone += 1), doc);
  doc.change({} as Element);
  assert.equal(gone, 0, 'presenting\'s element over Focus\'s root is still full screen');
  doc.change(null);
  assert.equal(gone, 1);
  stop();
  doc.change(null);
  assert.equal(gone, 1);
});

test('leave exits only while an element is in full screen', () => {
  const doc = new FakeDocument();
  leaveFullScreen(doc);
  assert.equal(doc.exits, 0);
  doc.fullscreenElement = {} as Element;
  leaveFullScreen(doc);
  assert.equal(doc.exits, 1);
});
