// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The package and the SVG this client writes, as the server's reader reads them
// (`specification.md` §2.9, UC-CNV-03 checks 10 and 11). The files are written by `zipStore` and
// `toSvg` and kept under `infrastructure/boardfile/testdata/client/`, where the server's tests read
// them back; this test fails when what the client writes differs from what is kept. Rewrite them
// with `HUBTASK_WRITE_FIXTURES=1 node --test test/boardfile.test.ts`.

import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

import { toSvg, zipStore, type Element } from '../src/index.ts';

const here = path.dirname(fileURLToPath(import.meta.url));
const kept = path.resolve(here, '..', '..', '..', 'infrastructure', 'boardfile', 'testdata', 'client');
const writing = process.env.HUBTASK_WRITE_FIXTURES === '1';

// A picture of two by one pixels and a PDF of one page, as a board's files.
const png = Uint8Array.from(Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAIAAAABCAIAAAB7QOjdAAAAEElEQVR4nGP4z8DwHwyBDAAz8Af5iw1oQgAAAABJRU5ErkJggg==', 'base64'));
const pdf = new TextEncoder().encode('%PDF-1.4\n1 0 obj<</Type/Catalog>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n');
const pictureId = '0192f000-0000-7000-8000-0000000000a1';
const fileId = '0192f000-0000-7000-8000-0000000000a2';
const modified = new Date(2026, 11, 2, 10, 0, 0);
const exportedAt = '2026-12-02T10:00:00Z';

// The board as the server answers it: every member of each kind with its value (`ElementsOutput`).
const elements: Element[] = [
  { id: 'frame', kind: 'FRAME', x: 0, y: 0, width: 900, height: 500, text: 'Sprint', color_token: null, locked: false, text_size: 14, stroke_width: 'THIN', stroke_style: 'SOLID', slide: 1 },
  { id: 'note', kind: 'STICKY', x: 40, y: 60, width: 160, height: 160, text: '**Ship** it', color_token: 'amber', locked: false, rotation: 0, text_size: 14, text_align: 'LEFT' },
  { id: 'shape', kind: 'SHAPE', x: 260, y: 60, width: 200, height: 100, text: 'Review', color_token: null, locked: false, shape: 'HEXAGON', stroke_token: 'blue', fill: 'NONE', rotation: 15, text_size: 24, text_align: 'CENTER', stroke_width: 'THICK', stroke_style: 'DASHED' },
  { id: 'link', kind: 'CONNECTOR', x: 200, y: 140, width: 60, height: -30, text: '', color_token: null, locked: false, from: 'note', to: 'shape', route: 'CURVED', start: 'NONE', end: 'TRIANGLE', text_size: 14, from_side: 'RIGHT', to_side: 'LEFT', stroke_width: 'MEDIUM', stroke_style: 'SOLID' },
  { id: 'table', kind: 'TABLE', x: 40, y: 260, width: 320, height: 80, text: '', color_token: null, locked: false, rows: 2, cols: 2, cells: [['Who', 'What'], ['Ana', 'Review']], head: true, text_size: 14, text_align: 'LEFT' },
  { id: 'picture', kind: 'IMAGE', x: 500, y: 60, width: 200, height: 100, text: '', color_token: null, locked: false, media_id: pictureId, rotation: 0 },
  { id: 'file', kind: 'FILE', x: 500, y: 260, width: 240, height: 160, text: '', color_token: null, locked: false, media_id: fileId },
];

const hex = (bytes: Uint8Array) => createHash('sha256').update(bytes).digest('hex');

/** The package as the export pane writes it (`apps/webapp/src/lib/whiteboards/export/exports.ts`, `packageOf`). */
function packageOfBoard(): Uint8Array {
  const native = {
    format: 'hubtask.whiteboard', version: 2, title: 'Retro', exported_at: exportedAt, elements,
    files: [
      { media_id: pictureId, name: 'week.png', content_type: 'image/png', byte_size: png.length },
      { media_id: fileId, name: 'plan.pdf', content_type: 'application/pdf', byte_size: pdf.length },
    ],
  };
  const entries: { name: string; bytes: Uint8Array; modified: Date }[] = [];
  const files = [];
  for (const [file, bytes] of [[native.files[0], png], [native.files[1], pdf]] as const) {
    const sha256 = hex(bytes);
    entries.push({ name: `files/${sha256}`, bytes, modified });
    files.push({ ...file, path: `files/${sha256}`, sha256 });
  }
  const document = new TextEncoder().encode(JSON.stringify({ ...native, files }, null, 2));
  return zipStore([{ name: 'hubtask-board.json', bytes: document, modified }, ...entries]);
}

/** The SVG as the export pane writes it, its board in its metadata (`exports.ts`, `svgOf`). */
function svgOfBoard(): string {
  const bytes = new TextEncoder().encode(JSON.stringify({ format: 'hubtask.whiteboard', version: 2, title: 'Retro', exported_at: exportedAt, elements }));
  let binary = '';
  for (const byte of bytes) binary += String.fromCharCode(byte);
  const href = `data:image/png;base64,${Buffer.from(png).toString('base64')}`;
  return toSvg(elements, {
    title: 'Retro', unavailable: '', widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    colours: { paper: 'paper', surface: 'surface', ink: 'ink', line: 'line', label: () => undefined },
    media: (id) => (id === pictureId ? { href } : { name: 'plan.pdf' }),
    board: btoa(binary),
  });
}

for (const [name, made] of [['package.whiteboard.zip', () => packageOfBoard()], ['board.svg', () => new TextEncoder().encode(svgOfBoard())]] as const) {
  test(`the ${name} the client writes is the one the server's reader is tested with`, () => {
    const bytes = made();
    const file = path.join(kept, name);
    if (writing) fs.writeFileSync(file, bytes);
    assert.deepEqual(new Uint8Array(fs.readFileSync(file)), bytes);
  });
}
