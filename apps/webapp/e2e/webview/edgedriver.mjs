// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The msedgedriver for the WebView2 the Windows walk drives. A driver serves one major version of
// the engine, and a runner image can ship one a major ahead of its WebView2 runtime: the driver
// follows the Edge browser, the runtime updates on its own. So the walk keeps the given driver
// when the majors match, and otherwise fetches the webview's exact version from Microsoft's
// download host. Microsoft publishes no checksum for it; the executable's Authenticode signature
// by Microsoft is checked instead, and the version it names must be the one asked for.

import { execFileSync } from 'node:child_process';
import { mkdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const HOST = 'https://msedgedriver.microsoft.com';

/** The version in WebView2's `Browser` (`Edg/158.0.4370.61`) or in msedgedriver's `--version`. */
export function versionIn(text) {
  const found = /(?:\bEdg\/|\bWebDriver )(\d+\.\d+\.\d+\.\d+)\b/u.exec(text);
  if (!found) throw new Error(`no Edge version in "${text}"`);
  return found[1];
}

/** Whether the driver serves the webview; where the webview's own version lives otherwise. */
export function driverChoice(webview, driver) {
  const want = versionIn(webview);
  const have = versionIn(driver);
  if (want.split('.')[0] === have.split('.')[0]) return { keep: true, version: have };
  return { keep: false, version: want, url: `${HOST}/${want}/edgedriver_win64.zip` };
}

const said = (driver) => execFileSync(driver, ['--version'], { encoding: 'utf8', timeout: 30_000 }).trim();

const pwsh = (command, env) =>
  execFileSync('pwsh', ['-NoProfile', '-NonInteractive', '-Command', command], {
    encoding: 'utf8', timeout: 120_000, env: { ...process.env, ...env },
  }).trim();

/** The driver for the webview that says `webview`: `driver`, or the one fetched into `dir`. */
export async function driverFor(webview, driver, dir) {
  const given = said(driver);
  const choice = driverChoice(webview, given);
  if (choice.keep) return { path: driver, version: given };
  console.log(`the driver serves another major than the webview; fetching ${choice.url}`);
  mkdirSync(dir, { recursive: true });
  const zip = join(dir, 'edgedriver_win64.zip');
  const response = await fetch(choice.url, { signal: AbortSignal.timeout(120_000) });
  if (!response.ok) throw new Error(`${choice.url} answered ${response.status}`);
  writeFileSync(zip, Buffer.from(await response.arrayBuffer()));
  // PowerShell's, not the `tar` of Git's shell, which reads no zip.
  pwsh('Expand-Archive -LiteralPath $env:ZIP -DestinationPath $env:DIR -Force', { ZIP: zip, DIR: dir });
  const path = join(dir, 'msedgedriver.exe');
  const signer = pwsh('$s = Get-AuthenticodeSignature -LiteralPath $env:EXE; "$($s.Status) $($s.SignerCertificate.Subject)"', { EXE: path });
  if (!/^Valid .*\bO=Microsoft Corporation\b/u.test(signer)) throw new Error(`the fetched driver is not signed by Microsoft: ${signer}`);
  const version = said(path);
  if (versionIn(version) !== choice.version) throw new Error(`the fetched driver says ${version}, not ${choice.version}`);
  return { path, version };
}
