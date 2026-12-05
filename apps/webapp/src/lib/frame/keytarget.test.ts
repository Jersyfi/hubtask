// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

// The DOM's classes as far as the classification reads them; no browser runs here.
class FakeElement {
  readonly attributes: Record<string, string>;
  readonly parent?: FakeElement;
  constructor(attributes: Record<string, string> = {}, parent?: FakeElement) {
    this.attributes = attributes;
    this.parent = parent;
  }
  isContentEditable = false;
  closest(selector: string): FakeElement | null {
    const wanted = selector.split(',').map((part) => [...part.matchAll(/\[([a-z-]+)="([^"]+)"\]/g)].map((match) => [match[1], match[2]]));
    for (let node: FakeElement | undefined = this; node; node = node.parent) {
      if (wanted.some((pairs) => pairs.every(([name, value]) => node?.attributes[name as string] === value))) return node;
    }
    return null;
  }
}
class FakeHTMLElement extends FakeElement {}
class FakeInput extends FakeHTMLElement { type = 'text'; }
class FakeTextArea extends FakeHTMLElement {}
class FakeSelect extends FakeHTMLElement {}
Object.assign(globalThis, { Element: FakeElement, HTMLElement: FakeHTMLElement, HTMLInputElement: FakeInput, HTMLTextAreaElement: FakeTextArea, HTMLSelectElement: FakeSelect });

const classify = await import('./keytarget.ts');
// The fakes stand in for the DOM's elements; the type checker cannot know that.
const isInWidget = (node: unknown) => classify.isInWidget(node as EventTarget | null);
const isTextField = (node: unknown) => classify.isTextField(node as EventTarget | null);

test('a closed select is no widget, so ⌘K reaches the palette from it; open, its list owns the keys', () => {
  const closed = new FakeHTMLElement({ role: 'combobox', 'aria-expanded': 'false' });
  const open = new FakeHTMLElement({ role: 'combobox', 'aria-expanded': 'true' });
  assert.equal(isInWidget(closed), false);
  assert.equal(isTextField(closed), false);
  assert.equal(isInWidget(open), true);
});

test('a query line is a text field whatever its role, and no widget while its list is closed', () => {
  const line = Object.assign(new FakeInput({ role: 'combobox', 'aria-expanded': 'false' }), { type: 'text' });
  assert.equal(isTextField(line), true);
  assert.equal(isInWidget(line), false);
});

test('a menu, a list and a grid own their keys, inside them too; a checkbox is pressed, not typed into', () => {
  for (const role of ['menu', 'listbox', 'grid']) assert.equal(isInWidget(new FakeHTMLElement({}, new FakeHTMLElement({ role }))), true, role);
  assert.equal(isTextField(Object.assign(new FakeInput(), { type: 'checkbox' })), false);
  assert.equal(isTextField(new FakeTextArea()), true);
  assert.equal(isTextField(null), false);
});
