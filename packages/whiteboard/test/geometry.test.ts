// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { type CardWords, CONNECTOR_REACH, connectorPath, connectorPoints, culled, ends, fit, hit, layoutOf, toSvg, withinFrame, wordsBox, wordsTop, zoomAt, type Element, type Measurer } from '../src/index.ts';

const a: Element = { id: 'a', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100 };
const b: Element = { id: 'b', kind: 'SHAPE', x: 300, y: 0, width: 100, height: 100 };
const link: Element = { id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 };

test('a connector runs between the outlines of its objects and follows one that moves (UC-CNV-01 check 2)', () => {
  const byId = new Map([a, b].map((e) => [e.id, e]));
  assert.deepEqual(ends(link, byId), [{ x: 100, y: 50 }, { x: 300, y: 50 }]);
  assert.equal(connectorPath(link, byId), 'M 100 50 L 300 50');
  const moved = { ...b, y: 200 };
  const [, end] = ends(link, new Map([a, moved].map((e) => [e.id, e])));
  assert.ok(end.y > 200 && end.y < 300 && end.x >= 300, `the end follows the shape: ${JSON.stringify(end)}`);
  // Points in a row on one line are one segment (specification-client.md §6.2).
  assert.equal(connectorPath({ ...link, route: 'ELBOW' }, byId), 'M 100 50 L 300 50');
  assert.match(connectorPath({ ...link, route: 'CURVED' }, byId), /^M 100 50 C /);
  const free: Element = { id: 'f', kind: 'CONNECTOR', x: 10, y: 10, width: -5, height: 20 };
  assert.deepEqual(ends(free, byId), [{ x: 10, y: 10 }, { x: 5, y: 30 }]);
});

test('only what the viewport shows is drawn, a board of thousands included', () => {
  const many: Element[] = Array.from({ length: 5000 }, (_, i) => ({ id: `e${i}`, kind: 'STICKY', x: (i % 100) * 200, y: Math.floor(i / 100) * 200, width: 160, height: 160 }));
  const shown = culled(many, { x: 0, y: 0, zoom: 1, width: 1000, height: 600 });
  assert.ok(shown.length > 0 && shown.length < 50, `${shown.length} drawn`);
});

test('a point hits the top-most object, a frame only where nothing else is', () => {
  const frame: Element = { id: 'f', kind: 'FRAME', x: -50, y: -50, width: 600, height: 300 };
  const all = [frame, a, b];
  assert.equal(hit(all, { x: 50, y: 50 })?.id, 'a');
  assert.equal(hit(all, { x: 200, y: 200 })?.id, 'f');
  assert.equal(hit(all, { x: 900, y: 900 }), undefined);
  assert.deepEqual(withinFrame([frame, a, b, link, { ...a, id: 'out', x: 900 }], frame).map((e) => e.id), ['f', 'a', 'b', 'l']);
});

test('a connector with a free end is within a frame when that end is: an arrow drawn inside it exports with it', () => {
  const frame: Element = { id: 'f', kind: 'FRAME', x: 0, y: 0, width: 500, height: 500 };
  const note: Element = { id: 'in', kind: 'STICKY', x: 10, y: 10, width: 100, height: 100 };
  const all: Element[] = [
    frame, note,
    { id: 'free', kind: 'CONNECTOR', x: 50, y: 300, width: 200, height: -100 },
    { id: 'half', kind: 'CONNECTOR', from: 'in', x: 0, y: 0, width: 400, height: 400 },
    { id: 'away', kind: 'CONNECTOR', x: 50, y: 300, width: 600, height: 0 },
    { id: 'outward', kind: 'CONNECTOR', from: 'in', x: 0, y: 0, width: 900, height: 0 },
  ];
  assert.deepEqual(withinFrame(all, frame).map((e) => e.id), ['f', 'in', 'free', 'half']);
});

test('zooming keeps the point under the pointer, and fitting shows a box whole', () => {
  const view = { x: 0, y: 0, zoom: 1, width: 800, height: 600 };
  const zoomed = zoomAt(view, { x: 400, y: 300 }, 2);
  assert.equal(zoomed.zoom, 2);
  assert.equal(zoomed.x + 400 / zoomed.zoom, 400);
  const fitted = fit(view, { left: 0, top: 0, right: 1600, bottom: 100 });
  assert.ok(fitted.zoom < 1);
});

test('a board, a frame or a selection is drawn as an SVG document with its words escaped (UC-CNV-03 check 2)', () => {
  const svg = toSvg([{ ...a, text: 'Fish & <chips>', color_token: 'amber' }, b, link, { id: 'c', kind: 'CARD', x: 0, y: 300, width: 260, height: 112, target: { kind: 'ENTRY', id: 'e1' } }], { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    title: 'Retro',
    colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', accent: 'accent', inverse: 'inverse', label: (token) => (token === 'amber' ? 'amber-colour' : undefined) },
    card: (id) => (id === 'e1' ? { title: 'Book the train', key: 'trv-12', completed: true } : undefined),
    unavailable: 'Not available',
    tick: { radius: 4, stroke: 1.5 },
  });
  assert.match(svg, /^<svg xmlns="http:\/\/www.w3.org\/2000\/svg"/);
  assert.match(svg, />Fish &amp; <\/tspan><\/text>.*>&lt;chips&gt;</, 'each line is its own text, its runs spans');
  assert.match(svg, /fill="amber-colour"/);
  assert.match(svg, /Book the train/);
  assert.match(svg, />trv-12</, 'the key');
  // A ticked card keeps its tick, drawn as the screen's check box: filled in the accent at the
  // corner it is given, its tick a stroke of the width it is given in the inverse ink (`render/Card.svelte`, CheckMark).
  assert.match(svg, /<rect x="12" y="379" width="20" height="20" rx="4" fill="accent" stroke="accent"\/><path d="M17 389l3.5 3.5 7-7" fill="none" stroke="inverse" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"\/>/u, 'a ticked card does not draw the screen\'s check box');
  assert.doesNotMatch(svg, />✓</u, 'the tick is a character of a font, not the screen\'s stroke');
  // One marker per head kind and colour, the same the board draws (specification-client.md §6.3).
  assert.match(svg, /marker-end="url\(#wb-head-arrow-ink\)"/);
  assert.match(svg, /<marker id="wb-head-arrow-ink" [^>]*orient="auto-start-reverse"/);
  assert.doesNotMatch(svg, /<chips>/);
});

test('a picture is drawn from its upload, a file as its name, and one out of reach as a placeholder (UC-CNV-08 check 1)', () => {
  const picture: Element = { id: 'i', kind: 'IMAGE', x: 0, y: 0, width: 320, height: 200, media_id: 'm1', text: 'The site' };
  const file: Element = { id: 'f', kind: 'FILE', x: 0, y: 300, width: 280, height: 72, media_id: 'm2' };
  const lost: Element = { id: 'l', kind: 'IMAGE', x: 400, y: 0, width: 320, height: 200, media_id: 'm3' };
  const svg = toSvg([picture, file, lost], { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    title: 'Moodboard',
    colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => undefined },
    unavailable: 'Not available',
    media: (id) => (id === 'm1' ? { href: 'data:image/png;base64,AAAA', name: 'site.png' } : id === 'm2' ? { name: 'plan.pdf' } : undefined),
  });
  assert.match(svg, /<image href="data:image\/png;base64,AAAA" data-hubtask-id="i" x="0" y="0" width="320" height="200"/);
  assert.match(svg, /The site/);
  assert.match(svg, /plan\.pdf/);
  assert.match(svg, /Not available/);
});

test('an object of a kind this client does not know is drawn as its filled place with its words centred, never its members (specification-client §3.4)', () => {
  const table = { id: 't', kind: 'HEXGRID', x: 10, y: 20, width: 300, height: 80, color_token: 'amber', text: 'Hidden', cells: [['Risk']] } as unknown as Element;
  const svg = toSvg([table], { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    title: 'Grid', colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => 'amber-colour' }, unavailable: '-', unknown: 'An object from a newer Hubtask', margin: 0,
  });
  // Scene select: a filled surface with a solid edge, its words in the middle.
  assert.match(svg, /<rect x="10" y="20" width="300" height="80" rx="8" fill="surface" stroke="line" stroke-width="1.5"\/>/);
  assert.match(svg, /<text x="160" y="[\d.]+" font-size="12" fill="line" text-anchor="middle">An object from a newer Hubtask<\/text>/);
  assert.doesNotMatch(svg, /stroke-dasharray="4 4"/);
  assert.doesNotMatch(svg, /amber-colour|Hidden|Risk/);
});

test('a frame of a colour draws its edge in that colour\'s ink, as the board does; one without in the line', () => {
  const coloured: Element = { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 200, height: 100, color_token: 'teal', text: 'Ideas' };
  const plain: Element = { id: 'f2', kind: 'FRAME', x: 300, y: 0, width: 200, height: 100, text: 'Rest' };
  const svg = toSvg([coloured, plain], { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    title: 'Frames', unavailable: '-', margin: 0,
    colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => 'teal-fill', labelInk: (token) => (token === 'teal' ? 'teal-ink' : undefined) },
  });
  assert.match(svg, /<path d="M 0 0 H 200 V 100 H 0 Z" fill="none" stroke="teal-ink" stroke-width="1.5"\/>/);
  assert.match(svg, /<path d="M 300 0 H 500 V 100 H 300 Z" fill="none" stroke="line" stroke-width="1.5"\/>/);
  assert.doesNotMatch(svg, /teal-fill/);
});

test('a connector leaves an ellipse or a diamond at its outline, not at its box', () => {
  const diamond: Element = { id: 'd', kind: 'SHAPE', shape: 'DIAMOND', x: 0, y: 0, width: 120, height: 120 };
  const ellipse: Element = { id: 'e', kind: 'SHAPE', shape: 'ELLIPSE', x: 0, y: 0, width: 120, height: 120 };
  const far: Element = { id: 'f', kind: 'STICKY', x: 300, y: 300, width: 120, height: 120 };
  const right: Element = { id: 'r', kind: 'STICKY', x: 300, y: 0, width: 120, height: 120 };
  const diagonal = (from: string, to: string): Element => ({ id: 'c', kind: 'CONNECTOR', from, to, x: 0, y: 0, width: 0, height: 0 });
  const [onDiamond] = ends(diagonal('d', 'f'), new Map([diamond, far].map((e) => [e.id, e])));
  assert.deepEqual(onDiamond, { x: 90, y: 90 }, 'on the diamond\'s edge, not its box\'s empty corner');
  const [corner] = ends(diagonal('d', 'r'), new Map([diamond, right].map((e) => [e.id, e])));
  assert.deepEqual(corner, { x: 120, y: 60 }, 'straight across, from the diamond\'s corner');
  const [onEllipse] = ends(diagonal('e', 'f'), new Map([ellipse, far].map((e) => [e.id, e])));
  assert.ok(Math.abs(onEllipse.x - (60 + 60 / Math.SQRT2)) < 0.01 && Math.abs(onEllipse.y - onEllipse.x) < 0.01, JSON.stringify(onEllipse));
});

test('a shape\'s words stand centred inside its outline, on the screen and in the export alike', () => {
  const counted: Measurer = { epoch: 0, width: (text, font) => [...text].length * font.size * 0.55 };
  const diamond: Element = { id: 'd', kind: 'SHAPE', shape: 'DIAMOND', x: 0, y: 0, width: 220, height: 140, text: 'Passkey vorhanden?' };
  const inner = wordsBox(diamond);
  assert.ok(inner.left >= 55 && inner.left + inner.width <= 165, `inside the diamond's middle: ${inner.left}..${inner.left + inner.width}`);
  const laid = layoutOf(diamond, counted);
  for (const line of laid.lines) {
    assert.ok(line.width <= inner.width, `a line fits ${inner.width}`);
    assert.ok(Math.abs(inner.left + line.x + line.width / 2 - 110) < 0.01, 'centred across');
  }
  const top = wordsTop(diamond, laid);
  assert.ok(top + laid.lines[0]!.baseline > 40 && top + laid.lines.at(-1)!.baseline < 100, 'centred down');
  const ellipse: Element = { id: 'e', kind: 'SHAPE', shape: 'ELLIPSE', x: 0, y: -360, width: 180, height: 90, text: 'Kunde öffnet App' };
  const svg = toSvg([ellipse], { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, title: 't', colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined }, unavailable: '-', margin: 0, layout: (e) => layoutOf(e, counted) });
  const ellipseLaid = layoutOf(ellipse, counted);
  const first = ellipseLaid.lines[0]!;
  assert.match(svg, new RegExp(`<text y="${Math.round((wordsTop(ellipse, ellipseLaid) + first.baseline) * 10) / 10}" font-size="14"[^>]*><tspan x="${Math.round((wordsBox(ellipse).left + first.x) * 10) / 10}"[^>]*>Kunde`), 'the export draws the layout\'s lines where the screen draws them');
});

// A click on a connector inside a frame chose the frame behind it: connectors were never hit.
test('a point on a connector\'s line hits the connector, an object over it and its edges first', () => {
  const frame: Element = { id: 'f', kind: 'FRAME', x: -50, y: -50, width: 600, height: 300 };
  const all = [frame, a, b, link];
  // Half way along the straight line between a and b, inside the frame.
  assert.equal(hit(all, { x: 200, y: 52 })?.id, 'l');
  assert.equal(hit(all, { x: 200, y: 50 + CONNECTOR_REACH + 2 })?.id, 'f', 'beside the line, the frame');
  assert.equal(hit(all, { x: 99, y: 50 })?.id, 'a', 'the object keeps its edge where the line leaves it');
  // An elbow is hit along its corners' segments, a curve along its sampled line.
  const elbow = { ...link, route: 'ELBOW' as const };
  assert.equal(hit([frame, a, b, elbow], { x: 200, y: 51 })?.id, 'l');
  const curved = { ...link, route: 'CURVED' as const };
  const [middle] = connectorPoints(curved, new Map([a, b, curved].map((e) => [e.id, e]))).slice(8, 9);
  assert.equal(hit([frame, a, b, curved], middle!)?.id, 'l');
});

test('the export draws a connector\'s width, style, heads and labelled pill, and a shape\'s line and fill, as the screen does', () => {
  const counted: Measurer = { epoch: 0, width: (text, font) => [...text].length * font.size * 0.55 };
  const a: Element = { id: 'a', kind: 'SHAPE', x: 0, y: 0, width: 100, height: 60, stroke_width: 'THICK', stroke_style: 'DOTTED', stroke_token: 'teal', fill: 'NONE' };
  const b: Element = { id: 'b', kind: 'SHAPE', x: 400, y: 0, width: 100, height: 60 };
  const line: Element = { id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', route: 'ELBOW', start: 'CIRCLE', end: 'TRIANGLE', stroke_width: 'THICK', stroke_style: 'DASHED', color_token: 'red', text: 'yes', x: 0, y: 0, width: 0, height: 0 };
  const svg = toSvg([a, b, line], {
    title: 't', colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => undefined, labelInk: (token) => `${token}-ink` }, unavailable: '-', margin: 0,
    layout: (e) => layoutOf(e, counted), widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
  });
  assert.match(svg, /<path d="M 100 30 L 400 30" fill="none" stroke="red-ink" stroke-width="3" stroke-dasharray="12 9" stroke-linejoin="round" marker-start="url\(#wb-head-circle-red\)" marker-end="url\(#wb-head-triangle-red\)"\/>/u);
  assert.match(svg, /<marker id="wb-head-circle-red" [^>]*><path d="[^"]+" fill="red-ink"\/>/u);
  assert.match(svg, /<rect x="[\d.]+" y="[\d.]+" width="[\d.]+" height="[\d.]+" rx="7" fill="paper"\/><text[^>]*><tspan[^>]*>yes</u, 'the label stands on no pill, or not at its size');
  assert.match(svg, /<path d="[^"]+" fill="none" stroke="teal-ink" stroke-width="3" stroke-dasharray="0 9" stroke-linecap="round"\/>/u, 'the shape\'s line is not drawn');
});

test('the export draws a frame\'s and a stroke\'s width and style, and each kind without them at its default, as the screen does', async () => {
  const { lineLook, strokeWidthOf } = await import('../src/index.ts');
  const plain: Element = { id: 'f', kind: 'FRAME', x: 0, y: 0, width: 300, height: 200, text: 'Plain' };
  const styled: Element = { id: 'g', kind: 'FRAME', x: 400, y: 0, width: 300, height: 200, stroke_width: 'THICK', stroke_style: 'DASHED' };
  const pen: Element = { id: 's', kind: 'STROKE', x: 0, y: 300, width: 100, height: 40, points: [0, 0, 50, 40, 100, 0], stroke_width: 'THIN', stroke_style: 'DOTTED' };
  const marker: Element = { id: 'h', kind: 'STROKE', x: 200, y: 300, width: 100, height: 40, points: [0, 0, 50, 40, 100, 0], pen: 'HIGHLIGHTER' };
  // One default per kind, the table's (MEMBER_DEFAULTS): what the screen, the bar and the export read.
  assert.deepEqual([plain, pen, marker, { ...plain, kind: 'SHAPE' as const }, { ...plain, kind: 'CONNECTOR' as const }].map(lineLook), [
    { width: 'THIN', style: 'SOLID' }, { width: 'THIN', style: 'DOTTED' }, { width: 'MEDIUM', style: 'SOLID' }, { width: 'THIN', style: 'SOLID' }, { width: 'MEDIUM', style: 'SOLID' },
  ]);
  assert.deepEqual([strokeWidthOf(pen), strokeWidthOf(marker)], [1.5, 16], 'a stroke\'s width is its pen\'s, halved or doubled');
  const svg = toSvg([plain, styled, pen, marker], {
    title: 't', colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => undefined }, unavailable: '-', margin: 0,
    widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, markerOpacity: '0.35',
  });
  assert.match(svg, /<path d="[^"]+" fill="none" stroke="line" stroke-width="1.5"\/>/u, 'a frame without a width is not drawn thin and solid');
  assert.match(svg, /<path d="[^"]+" fill="none" stroke="line" stroke-width="3" stroke-dasharray="12 9"\/>/u, 'a frame\'s width and style are not drawn');
  assert.match(svg, /stroke="ink" stroke-width="1.5" stroke-dasharray="0 4.5" stroke-linecap="round" stroke-linejoin="round"\/>/u, 'a stroke\'s width and style are not drawn');
  assert.match(svg, /stroke="ink" stroke-width="16" stroke-linecap="round" stroke-linejoin="round" stroke-opacity="0.35"\/>/u, 'a highlighter is not drawn at its pen\'s width');
  // A marker has no line style: one stored dotted, by an older client or a file, is drawn solid.
  assert.equal(lineLook({ ...marker, stroke_style: 'DOTTED' }).style, 'SOLID', 'a marker reads a line style');
  const dotted = toSvg([{ ...marker, stroke_style: 'DOTTED' }], { title: 't', colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => undefined }, unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 } });
  assert.doesNotMatch(dotted, /stroke-dasharray/u, 'a marker stored dotted is exported dotted');
  assert.doesNotMatch(svg, /stroke-dasharray="8 6"/u, 'a frame is dashed where the screen draws it solid');
  // A thick pen's dashes and dots, scaled to its width: a round cap grows each by half a width at each end.
  const thick: Element = { ...pen, id: 't', stroke_width: 'THICK', stroke_style: 'DASHED' };
  const drawn = toSvg([thick, { ...thick, id: 'u', x: 300, stroke_style: 'DOTTED' }], { title: 't', colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => undefined }, unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 } });
  assert.match(drawn, /stroke-width="6" stroke-dasharray="18 24" stroke-linecap="round"/u, 'a thick pen\'s dashes do not leave a gap');
  assert.match(drawn, /stroke-width="6" stroke-dasharray="0 18" stroke-linecap="round"/u, 'a thick pen\'s dots do not leave a gap');
});

test('the export sizes a connector\'s heads for the medium width it is given, as the screen sizes them for layout.line.medium', () => {
  const line: Element = { id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 };
  const svg = toSvg([a, b, line], {
    title: 't', colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => undefined }, unavailable: '-', margin: 0,
    widths: { THIN: 1, MEDIUM: 2, THICK: 4 },
  });
  assert.match(svg, /<marker id="wb-head-arrow-ink" [^>]*markerWidth="8" markerHeight="8"[^>]*><path d="[^"]+" fill="none" stroke="line" stroke-width="2" /u);
});

test('a connector chosen alone has the box of the route it is drawn along, not its stored place at the origin', async () => {
  const { bounds } = await import('../src/index.ts');
  const a: Element = { id: 'a', kind: 'SHAPE', x: 1000, y: 2000, width: 160, height: 100 };
  const b: Element = { id: 'b', kind: 'SHAPE', x: 1600, y: 2000, width: 160, height: 100 };
  const c: Element = { id: 'c', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 };
  const area = bounds([c], new Map([a, b, c].map((e) => [e.id, e])));
  assert.deepEqual(area, { left: 1160, top: 2050, right: 1600, bottom: 2050 });
});

test('the export holds what the screen draws (L-2): frames filled and solid under what they hold, the marker in the label\'s ink, makers, a PDF\'s first page, pictures by their object (UC-CNV-03 check 7)', () => {
  const note: Element = { id: 'n', kind: 'STICKY', x: 20, y: 20, width: 160, height: 120, text: 'Idee' };
  const frame: Element = { id: 'f', kind: 'FRAME', x: 0, y: 0, width: 400, height: 300, text: 'Retro' };
  const marker: Element = { id: 'h', kind: 'STROKE', x: 200, y: 200, width: 100, height: 40, points: [0, 0, 50, 40, 100, 0], pen: 'HIGHLIGHTER', color_token: 'amber' };
  const file: Element = { id: 'p', kind: 'FILE', x: 500, y: 0, width: 240, height: 184, media_id: 'm2' };
  const picture: Element = { id: 'i', kind: 'IMAGE', x: 500, y: 300, width: 100, height: 100, media_id: 'm1' };
  const svg = toSvg([note, frame, marker, file, picture], {
    title: 't', unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', canvas: 'canvas', edge: 'edge', border: 'border', recess: 'recess', emphasis: 'emphasis', inverse: 'inverse', label: (token) => `${token}-bg`, labelInk: (token) => `${token}-fg` },
    markerOpacity: '0.35',
    maker: (e) => (e.id === 'n' ? 'Jana' : ''),
    media: (id) => (id === 'm1' ? { href: 'data:image/jpeg;base64,/9j/' } : { name: 'plan.pdf', page: 'data:image/png;base64,iVBO', mark: 'PDF', line: '3 pages · 1 MB' }),
    glyphs: { frame: { inner: '<rect x="3" y="3" width="18" height="18"/>', side: 14, air: 4, stroke: 2 } },
  });
  assert.ok(svg.indexOf('fill="canvas"') < svg.indexOf('Idee'), 'a frame listed after what it holds is drawn under it, as on the screen');
  assert.match(svg, /<path d="[^"]+" fill="canvas" fill-opacity="0.6" stroke="edge" stroke-width="1.5"\/>/u, 'a frame filled, its edge solid');
  assert.match(svg, /<svg x="0" y="-19.7" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="line" stroke-width="2"[^>]*><rect/u, 'the frame\'s glyph before its name');
  assert.match(svg, /<text x="18" y="-8" font-size="14" font-weight="600" fill="line" xml:space="preserve">Retro<\/text>/u);
  assert.match(svg, /stroke="amber-fg" stroke-width="16"[^>]* stroke-opacity="0.35"\/>/u, 'the marker in the label\'s ink at its opacity');
  assert.match(svg, /<text x="32" y="128" font-size="10.5" fill="line">Jana<\/text>/u, 'the maker at the note\'s foot');
  assert.match(svg, /<image href="data:image\/png;base64,iVBO" x=/u, 'a PDF\'s card with its first page, not named as a picture an import takes (specification.md §2.9)');
  assert.doesNotMatch(svg, /data-hubtask-id="p"/u);
  assert.match(svg, />PDF<\/text>/u);
  assert.match(svg, />3 pages · 1 MB<\/text>/u);
  assert.match(svg, /<image href="data:image\/jpeg;base64,\/9j\/" data-hubtask-id="i" /u, 'a picture in its own encoding, named by its object');
  assert.doesNotMatch(svg, /href="(?!data:)/u, 'no address outside the file');
});

test('words with characters XML 1.0 does not allow are drawn without them, so the picture stays a document (UC-CNV-03 check 2)', () => {
  const bad = 'a\u0001b\u000Bc\u000Cd\u001Fe\uFFFEf\uFFFFg\uD800h\uDC00i';
  const note: Element = { id: 'n', kind: 'STICKY', x: 0, y: 0, width: 300, height: 100, text: bad };
  const frame: Element = { id: 'f', kind: 'FRAME', x: 0, y: 200, width: 300, height: 100, text: bad };
  const card: Element = { id: 'w', kind: 'LINK', x: 0, y: 400, width: 300, height: 72, url: `https://x.org/${bad}` };
  const svg = toSvg([note, frame, card], { title: bad, unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined } });
  assert.doesNotMatch(svg, /[\u0000-\u0008\u000B\u000C\u000E-\u001F\uFFFE\uFFFF]|[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/u);
  assert.match(svg, /<title>abcdefghi<\/title>/u);
  assert.match(toSvg([{ ...note, text: 'Gr\u00FC\u00DFe \uD83D\uDE00\tTab' }], { title: 't', unavailable: '-', widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined } }), /Grüße 😀/u, 'what XML allows is kept');
});

test('the export carries its board, its faces, its scale and, on request, no paper (specification.md §2.9, UC-CNV-03 check 8)', () => {
  const note: Element = { id: 'n', kind: 'STICKY', x: 0, y: 0, width: 100, height: 50, text: '**fett** dünn' };
  const options = { title: 't', unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => undefined } };
  const svg = toSvg([note], { ...options, board: 'eyJmIjoxfQ==', fonts: '@font-face{font-family:"F";src:url(data:font/woff2;base64,d09GMg)}', scale: 2 });
  assert.match(svg, /^<svg [^>]*width="200" height="100"[^>]*><metadata><hubtask-board xmlns="urn:hubtask:whiteboard" version="2">eyJmIjoxfQ==<\/hubtask-board><\/metadata>/u, 'the board first, the size scaled');
  assert.match(svg, /viewBox="0 0 100 50"/u, 'the drawing itself unscaled');
  assert.match(svg, /<defs><style>@font-face\{font-family:"F";src:url\(data:font\/woff2;base64,d09GMg\)\}<\/style>/u);
  assert.match(svg, /<rect x="0" y="0" width="100" height="50" fill="paper"\/>/u);
  assert.match(svg, /<tspan x="[\d.]+" textLength="[\d.]+" font-weight="600">fett<\/tspan>/u, 'a bold run held to its measured width');
  assert.doesNotMatch(toSvg([note], { ...options, isPaperless: true }), /fill="paper"/u, 'no paper behind a transparent picture');
});

// decisions.md D-35: a card in a picture is drawn as the board draws it, without its controls.
test('a page\'s, a board\'s and an entry\'s card are drawn with their data as on the screen, and no open mark (UC-CNV-03 check 2)', () => {
  const glyph = (name: string) => ({ inner: `<path d="${name}"/>`, side: 14, air: 4, stroke: 2 });
  const cards: Element[] = [
    { id: 'p', kind: 'CARD', x: 0, y: 0, width: 260, height: 52, target: { kind: 'PAGE', id: 'page' } },
    { id: 'q', kind: 'CARD', x: 0, y: 60, width: 260, height: 52, target: { kind: 'PAGE', id: 'emoji' } },
    { id: 'b', kind: 'CARD', x: 0, y: 120, width: 260, height: 76, target: { kind: 'WHITEBOARD', id: 'board' } },
    { id: 'e', kind: 'CARD', x: 0, y: 220, width: 260, height: 112, target: { kind: 'ENTRY', id: 'entry' } },
  ];
  const shown: Record<string, CardWords> = {
    page: { kind: 'PAGE', title: 'Team rituals', icon: null },
    emoji: { kind: 'PAGE', title: 'Handbook', icon: '📘' },
    board: { kind: 'WHITEBOARD', title: 'Roadmap 2027', count: '38 objects' },
    entry: { kind: 'ENTRY', title: 'Offline orders', key: 'TAMA-10', person: 'MN', status: { label: 'In progress', bg: 'info-bg', fg: 'info-fg', border: 'info-border' } },
  };
  const svg = toSvg(cards, {
    title: 't', unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    colours: {
      paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', label: () => undefined, accent: 'accent', subtle: 'subtle',
      person: { surface: 'person-bg', ink: 'person-fg' },
      product: (kind) => (kind === 'PAGE' ? { surface: 'pages-bg', ink: 'pages-ink' } : { surface: 'boards-bg', ink: 'boards-ink' }),
    },
    glyphs: { page: glyph('book-open'), board: glyph('frame'), frame: glyph('frame-name') },
    card: (id) => shown[id],
    corner: 3,
  });
  // A page's card: its band and tile in the pages' colours at the corner it is given, the pages' glyph or its own icon, its title.
  assert.match(svg, /<rect x="0" y="0" width="260" height="3" fill="pages-ink"\/>/u);
  assert.match(svg, /<rect x="12" y="14" width="24" height="24" rx="3" fill="pages-bg"\/>/u);
  assert.match(svg, /stroke="pages-ink"[^>]*><path d="book-open"\/><\/svg>/u);
  assert.match(svg, />📘<\/text>/u);
  assert.match(svg, /font-weight="600" fill="ink">Team rituals</u);
  // A board's card: its glyph in the boards' ink and how many objects it holds.
  assert.match(svg, /stroke="boards-ink"[^>]*><path d="frame"\/><\/svg>/u);
  assert.match(svg, /fill="subtle">38 objects</u);
  // An entry's card: its key, the person's initials and the status as a lozenge in its tone.
  assert.match(svg, /fill="subtle">TAMA-10</u);
  assert.match(svg, /<circle cx="238" cy="239" r="10" fill="person-bg"/u);
  assert.match(svg, /fill="person-fg" text-anchor="middle">MN</u);
  assert.match(svg, /<rect x="42" y="299" width="[\d.]+" height="20" rx="3" fill="info-bg" stroke="info-border"\/>/u);
  assert.match(svg, /fill="info-fg">In progress</u);
  // No control: no link, no open mark's glyph, no empty tick box.
  assert.doesNotMatch(svg, /<a[\s>]|external-link|width="22" height="22"/u);
});

test('a card\'s title is drawn in the lines the screen breaks it into where they are given, a long word broken and the last line cut', () => {
  const cards: Element[] = [
    { id: 'p', kind: 'CARD', x: 0, y: 0, width: 260, height: 52, target: { kind: 'PAGE', id: 'page' } },
    { id: 'e', kind: 'CARD', x: 0, y: 60, width: 260, height: 112, target: { kind: 'ENTRY', id: 'entry' } },
  ];
  const asked: [number, number, boolean][] = [];
  // Twenty characters to a line, as a measurer would break a word wider than the line.
  const titleLines = (title: string, width: number, most: number, isBold: boolean) => {
    asked.push([width, most, isBold]);
    const rows = title.match(/.{1,20}/gu) ?? [];
    return rows.length > most ? [...rows.slice(0, most - 1), `${rows[most - 1]?.slice(0, 19)}…`] : rows;
  };
  const word = 'A'.repeat(200);
  const svg = toSvg(cards, {
    title: 't', unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined },
    card: (id) => (id === 'page' ? { kind: 'PAGE', title: word } : { kind: 'ENTRY', title: word, key: 'TAMA-1' }),
    titleLines,
  });
  assert.deepEqual(asked, [[178, 1, true], [224, 2, false]], 'the widths, the most lines and the weight the board breaks each kind\'s title at');
  const drawn = [...svg.matchAll(/>(A+…?)<\/text>/gu)].map((m) => m[1]);
  assert.deepEqual(drawn, [`${'A'.repeat(19)}…`, 'A'.repeat(20), `${'A'.repeat(19)}…`], 'the page\'s one line and the entry\'s two, each last one cut');
});

test('a page\'s and a board\'s glyph on a card\'s tile is drawn at the side it is given', () => {
  const card: Element = { id: 'b', kind: 'CARD', x: 0, y: 0, width: 260, height: 76, target: { kind: 'WHITEBOARD', id: 'board' } };
  const svg = toSvg([card], {
    title: 't', unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined },
    glyphs: { board: { inner: '<path d="frame"/>', side: 16, air: 4, stroke: 2 } },
    card: () => ({ kind: 'WHITEBOARD', title: 'Roadmap', count: '3 objects' }),
  });
  assert.match(svg, /<svg x="16" y="18" width="16" height="16" viewBox="0 0 24 24"[^>]*><path d="frame"\/><\/svg>/u);
});

test('a ticked card without its tick, as a reader\'s board draws it, keeps its words struck through and draws no tick', () => {
  const card: Element = { id: 'e', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: 'entry' } };
  const options = (tick?: boolean) => ({
    title: 't', unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined },
    card: (): CardWords => ({ kind: 'ENTRY', title: 'Book the room', key: 'TAMA-8', completed: true, ...(tick === undefined ? {} : { tick }) }),
  });
  const reader = toSvg([card], options(false));
  assert.match(reader, /text-decoration="line-through">Book the room</u);
  const tick = /<path d="M17 89l3\.5 3\.5 7-7"/u;
  assert.doesNotMatch(reader, tick);
  assert.match(toSvg([card], options(true)), tick);
  assert.match(toSvg([card], options()), tick, 'drawn where not said');
});

test('a card\'s words in the export stay inside the card, the last line cut with an ellipsis', () => {
  const card: Element = { id: 'c', kind: 'CARD', x: 0, y: 0, width: 240, height: 80, target: { kind: 'ENTRY', id: 'e1' } };
  const svg = toSvg([card], {
    title: 't', unavailable: '-', margin: 0, widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 },
    colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined },
    card: () => ({ title: 'Als Kundin möchte ich mich mit Passkey anmelden, damit ich mir kein Passwort mehr merken muss', key: 'TAMA-1' }),
  });
  const baselines = [...svg.matchAll(/<text x="12" y="([\d.]+)" font-size="14"/gu)].map((m) => Number(m[1]));
  assert.ok(baselines.length >= 1 && baselines.every((y) => y <= 80), `every line inside the card: ${baselines}`);
  assert.match(svg, /…<\/text>/u);
});
