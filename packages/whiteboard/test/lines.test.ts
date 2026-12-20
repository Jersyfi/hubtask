// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { dashOf, strokeWidthOf, type Element, type StrokeStyle, type StrokeWidth } from '../src/index.ts';

/** The gap as seen and the dash or dot as seen: a round cap grows a dash by half a width at each end. */
function seen(dash: { dasharray: string; linecap: 'round' | 'butt' }, width: number) {
  const [on = 0, off = 0] = dash.dasharray.split(' ').map(Number);
  const cap = dash.linecap === 'round' ? width : 0;
  return { mark: on + cap, gap: off - cap };
}

const LINE = { THIN: 1.5, MEDIUM: 1.75, THICK: 3 } as const;
const WIDTHS: StrokeWidth[] = ['THIN', 'MEDIUM', 'THICK'];

test('a dashed or dotted line keeps a gap at least its width wide at every width, for a pen stroke, a connector, a shape and a frame', () => {
  for (const style of ['DASHED', 'DOTTED'] as StrokeStyle[]) {
    for (const width of WIDTHS) {
      const pen: Element = { id: 's', kind: 'STROKE', pen: 'PEN', x: 0, y: 0, width: 10, height: 10, points: [0, 0, 10, 10], stroke_width: width, stroke_style: style };
      const drawn = [
        [pen, strokeWidthOf(pen)],
        ...(['CONNECTOR', 'SHAPE', 'FRAME'] as const).map((kind) => [{ id: kind, kind, x: 0, y: 0, width: 10, height: 10, stroke_width: width, stroke_style: style } as Element, LINE[width]] as const),
      ] as const;
      for (const [e, w] of drawn) {
        const dash = dashOf(e, w);
        assert.ok(dash, `${e.kind} ${width} ${style} is drawn solid`);
        const { mark, gap } = seen(dash, w);
        assert.ok(gap >= w - 0.1, `${e.kind} ${width} ${style}: a gap of ${gap} at a width of ${w}`);
        if (style === 'DOTTED') {
          assert.equal(dash.linecap, 'round', `${e.kind} ${width}: a dot is not round`);
          assert.ok(Math.abs(mark - w) < 0.1, `${e.kind} ${width}: a dot is ${mark} long, not a round dot`);
        } else assert.ok(mark >= 2 * w, `${e.kind} ${width}: a dash of ${mark} reads as a dot`);
      }
    }
  }
});

test('a solid line and a marker of any stored style are drawn without dashes', () => {
  const marker: Element = { id: 'h', kind: 'STROKE', pen: 'HIGHLIGHTER', x: 0, y: 0, width: 10, height: 10, points: [0, 0, 10, 10], stroke_style: 'DOTTED' };
  assert.equal(dashOf(marker, strokeWidthOf(marker)), undefined, 'a marker stored dotted is drawn dotted');
  assert.equal(dashOf({ ...marker, stroke_style: 'DASHED' }, 16), undefined, 'a marker stored dashed is drawn dashed');
  assert.equal(dashOf({ ...marker, pen: 'PEN', stroke_style: 'SOLID' }, 3), undefined);
  assert.equal(dashOf({ kind: 'CONNECTOR' }, 1.75), undefined);
});
