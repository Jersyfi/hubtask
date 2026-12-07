// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import german from '../../../../../locales/de.json' with { type: 'json' };

import { withoutMetadata } from '../i18n/catalogue.ts';
import { createMessages } from '../i18n/messages.ts';
import { SOURCE } from '../i18n/source.ts';
import { peopleHref, whoCanSee } from './whocansee.ts';

const english = createMessages({ locale: 'en', catalogues: [SOURCE], onProblem: () => {} });
const deutsch = createMessages({ locale: 'de', catalogues: [withoutMetadata(german), SOURCE], onProblem: () => {} });
const words = (messages: typeof english, hub: string, isUnderPage: boolean) =>
  whoCanSee(hub, isUnderPage).map((said) => messages.t(said.code, said.params)).join(' ');

test('a board at the top of its hub is read by the hub\'s readers and written by its writers, in one sentence', () => {
  assert.equal(words(english, 'Product', false), 'Everyone who may read the hub “Product” reads this whiteboard, and everyone who may write entries there changes it.');
  assert.equal(words(deutsch, 'Produkt', false), 'Alle, die den Hub „Produkt“ lesen dürfen, lesen dieses Whiteboard, und alle, die dort Einträge schreiben dürfen, ändern es.');
});

test('a board under a page says that the page\'s restriction does not reach it (UC-CNV-10, Where it ends)', () => {
  assert.equal(whoCanSee('Product', true).length, 2);
  assert.match(words(english, 'Product', true), /^Everyone who may read the hub “Product” .* A restriction on the page above it does not narrow this\.$/u);
  assert.match(words(deutsch, 'Produkt', true), /Eine Einschränkung der Seite darüber engt das nicht ein\.$/u);
});

test('the hub\'s people are linked only for a reader who may open the hub\'s settings', () => {
  assert.equal(peopleHref('h1', true), '/hubs/h1/settings/people');
  assert.equal(peopleHref('h1', false), undefined);
});
