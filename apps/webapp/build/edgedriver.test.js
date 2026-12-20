// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The Windows smoke walk's choice of driver (UC-SYN-07 check 9), off the runner: the versions read
// from what WebView2 and msedgedriver say, and the driver kept only when its major is the
// webview's. The three named strings are the ones runners printed (the last green and the first
// red run on `main`).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { versionIn, driverChoice } from '../e2e/webview/edgedriver.mjs';

const WEBVIEW = 'Edg/158.0.4370.61';
const DRIVER_158 = 'Microsoft Edge WebDriver 158.0.4370.61 (933a6f1fcbadb6aa7d2048f66b7228145e38e68d)';
const DRIVER_159 = 'Microsoft Edge WebDriver 159.0.4402.55 (981554cd2b984e60274c04ab7a6cbaaa34d644c7)';

test('reads the version from the webview and from the driver', () => {
  assert.equal(versionIn(WEBVIEW), '158.0.4370.61');
  assert.equal(versionIn(DRIVER_159), '159.0.4402.55');
});

test('names a string without a version', () => {
  assert.throws(() => versionIn('Chrome/158.0.4370.61'), /no Edge version/);
  assert.throws(() => versionIn('Microsoft Edge WebDriver'), /no Edge version/);
});

test("keeps the driver whose major is the webview's", () => {
  assert.deepEqual(driverChoice(WEBVIEW, DRIVER_158), { keep: true, version: '158.0.4370.61' });
  assert.deepEqual(driverChoice(WEBVIEW, 'Microsoft Edge WebDriver 158.0.4370.99 (x)'), { keep: true, version: '158.0.4370.99' });
});

test("fetches the webview's exact version from Microsoft when the majors part", () => {
  assert.deepEqual(driverChoice(WEBVIEW, DRIVER_159), {
    keep: false,
    version: '158.0.4370.61',
    url: 'https://msedgedriver.microsoft.com/158.0.4370.61/edgedriver_win64.zip',
  });
  assert.equal(driverChoice('Edg/160.0.1.2', DRIVER_159).keep, false);
});
