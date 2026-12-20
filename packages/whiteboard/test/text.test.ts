// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// UC-CNV-01 checks 19 and 20: a text's size, alignment and formats, and words that are never cut
// (specification-client.md §4, §15.1).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import {
  MAX_TEXT_RUNES, TEXT_SIZES, docOfText, grownHeight, layoutOf, layoutText, nearestStep, runeCount, runsOf, scaledSize, stepped, storedText, textOfDoc,
  type Element, type Measurer, type TextLayout,
} from '../src/index.ts';

/** Every grapheme half the size wide, a bold one a tenth wider: lines that can be counted by hand. */
const fixed: Measurer = {
  epoch: 0,
  width: (text, font) => [...new Intl.Segmenter(undefined, { granularity: 'grapheme' }).segment(text)].length * font.size * (font.bold ? 0.55 : 0.5),
};

const box = (width: number, size = 10, align: 'LEFT' | 'CENTER' | 'RIGHT' = 'LEFT') => ({ width, size, align, padding: 10 });
const words = (layout: TextLayout) => layout.lines.map((line) => line.runs.map((run) => run.text).join(''));

test('wraps by measuring: each line holds what fits, and no word is dropped', () => {
  // 100 wide, padding 10 each side: 80 of room, 16 characters of 5 at size 10.
  const layout = layoutText('Mittwoch ohne Termine ab Sprint 25 ausprobieren', box(100), fixed);
  assert.deepEqual(words(layout), ['Mittwoch ohne ', 'Termine ab ', 'Sprint 25 ', 'ausprobieren']);
  for (const line of layout.lines) assert.ok(line.width <= 80, `${line.width} fits 80`);
  assert.equal(words(layout).join(''), 'Mittwoch ohne Termine ab Sprint 25 ausprobieren', 'every character stands on a line');
  assert.equal(layout.lines[0]?.width, 13 * 5, 'a trailing space is not part of the width the alignment places');
});

test('a word wider than a line is broken between graphemes, never inside one', () => {
  const layout = layoutText('Donaudampfschifffahrtsgesellschaft', box(60), fixed);
  // 40 of room: eight graphemes a line.
  assert.deepEqual(words(layout), ['Donaudam', 'pfschiff', 'fahrtsge', 'sellscha', 'ft']);
  const family = '👩‍👩‍👧‍👦';
  const marked = 'é';
  const mixed = layoutText(`${family.repeat(10)}${marked.repeat(10)}`, box(60), fixed);
  for (const line of mixed.lines) {
    for (const run of line.runs) assert.doesNotMatch(run.text, /^‍|‍$|^́/u, 'no line starts inside a grapheme');
  }
  assert.equal(words(mixed).join(''), `${family.repeat(10)}${marked.repeat(10)}`);
});

test('ideographs break between each other, a hyphen after a letter, a soft hyphen with a hyphen drawn', () => {
  assert.deepEqual(words(layoutText('会議は水曜日に行います', box(60), fixed)), ['会議は水曜日に行', 'います']);
  assert.deepEqual(words(layoutText('Release-Termin', box(70), fixed)), ['Release-', 'Termin']);
  // Unbroken, the soft hyphen draws nothing; broken at it, a hyphen ends the line.
  assert.deepEqual(words(layoutText('Kalen­der', box(100), fixed)), ['Kalender']);
  assert.deepEqual(words(layoutText('Teamkalen­derwoche', box(70), fixed)), ['Teamkalen-', 'derwoche']);
});

test('an explicit line break starts a line, and an empty line is kept', () => {
  const layout = layoutText('Eins\n\nZwei', box(200), fixed);
  assert.deepEqual(words(layout), ['Eins', '', 'Zwei']);
  assert.equal(layout.lines[2]?.baseline, 10 + 10 + 2 * 13);
});

test('each format of the board is read into its run; what the board does not draw is drawn plain, `_` drawn as itself', () => {
  const [line] = runsOf('**fett** *kursiv* ~~durch~~ [Retro](https://example.org/retro) `code` __zwei__ _eins_ [x](ftp://host) a_b');
  assert.deepEqual(line?.runs, [
    { text: 'fett', bold: true },
    { text: ' ' },
    { text: 'kursiv', italic: true },
    { text: ' ' },
    { text: 'durch', strike: true },
    { text: ' ' },
    { text: 'Retro', href: 'https://example.org/retro' },
    { text: ' code __zwei__ _eins_ [x](ftp://host) a_b' },
  ]);
  const [chips] = runsOf('[](hubtask:entry/0b6f6c3c-2a7e-4b8e-9d55-4c1f0f3f1a2b) bucht');
  assert.deepEqual(chips?.runs[0], { text: '', chip: { kind: 'entry', id: '0b6f6c3c-2a7e-4b8e-9d55-4c1f0f3f1a2b', anchor: null } });
  const drawn = layoutText('[](hubtask:entry/0b6f6c3c-2a7e-4b8e-9d55-4c1f0f3f1a2b) bucht', box(400), fixed, () => 'TAMA-31');
  assert.equal(drawn.lines[0]?.runs[0]?.text, 'TAMA-31', 'a chip draws its resolved name');
  assert.equal(drawn.lines[0]?.runs[0]?.width, 7 * 5 + 10 * 0.8, 'a chip is its name and its padding wide');
  const bold = layoutText('**ab** cd', box(400), fixed);
  assert.equal(bold.lines[0]?.runs[1]?.x, 10 + 2 * 5.5, 'a bold run is measured in the bold face');
});

test('list items: one level, the marker before the indent, the number kept', () => {
  const paragraphs = runsOf('Anmelden mit\n- Passkey\n   - QR-Code\n3. Passwort');
  assert.deepEqual(paragraphs.map((p) => p.list), [undefined, { kind: 'bullet', n: 0 }, { kind: 'bullet', n: 0 }, { kind: 'number', n: 3, digits: '3' }]);
  const layout = layoutText('- Passkey\n3. Passwort', box(200), fixed);
  assert.equal(layout.lines[0]?.marker, '•');
  assert.equal(layout.lines[0]?.markerX, 10);
  assert.equal(layout.lines[0]?.x, 10 + 15, 'the words stand 1.5 sizes in');
  assert.equal(layout.lines[1]?.marker, '3.');
  // A wrapped item's next line keeps the indent and has no marker.
  const long = layoutText('- eins zwei drei vier fünf sechs', box(100), fixed);
  assert.ok(long.lines.length > 1);
  assert.equal(long.lines[1]?.marker, undefined);
  assert.equal(long.lines[1]?.x, 25);
});

test('alignment places each line: at the start, in the middle, at the end', () => {
  const at = (align: 'LEFT' | 'CENTER' | 'RIGHT') => layoutText('Aa Retro', box(200, 10, align), fixed).lines[0]?.x;
  assert.equal(at('LEFT'), 10);
  assert.equal(at('CENTER'), (200 - 40) / 2);
  assert.equal(at('RIGHT'), 200 - 10 - 40);
});

test('every size from 12 to 144 lays out its lines 1.3 sizes apart, and the height holds them all', () => {
  for (let size = 12; size <= 144; size++) {
    const layout = layoutText('Was lief gut?\nWas nicht?', { width: 10_000, size, align: 'LEFT', padding: 12 }, fixed);
    assert.equal(layout.lines.length, 2);
    assert.equal(layout.lines[0]?.baseline, 12 + size);
    assert.ok(Math.abs((layout.lines[1]?.baseline ?? 0) - (12 + size + 1.3 * size)) < 1e-9);
    assert.ok(Math.abs(layout.height - (24 + 2 * 1.3 * size)) < 1e-9);
  }
  assert.deepEqual(TEXT_SIZES, [12, 14, 18, 24, 32, 48, 64, 96, 144]);
  assert.equal(stepped(14, 1), 18);
  assert.equal(stepped(14, -1), 12);
  assert.equal(stepped(144, 1), 144);
  assert.equal(stepped(12, -1), 12);
  assert.equal(stepped(26, 1), 32, 'a dragged size steps to the next step');
  assert.equal(nearestStep(26), 24);
});

test('grows, never cuts: a note, a shape and a text are as tall as their lines', () => {
  const long = 'Review-Termin kollidierte mit dem Release. Nächstes Mal den Termin eine Woche vorher abstimmen.';
  for (const kind of ['STICKY', 'SHAPE', 'TEXT'] as const) {
    const e: Element = { id: kind, kind, x: 0, y: 0, width: 160, height: 60, text: long, ...(kind === 'SHAPE' ? { shape: 'ELLIPSE' as const } : {}) };
    const layout = layoutOf(e, fixed);
    const grown = { ...e, height: grownHeight(e, layout, kind === 'STICKY') };
    assert.ok(grown.height > e.height, `${kind} grew`);
    const again = layoutOf(grown, fixed);
    if (kind === 'SHAPE') {
      // The ellipse's inner box holds every line once it has grown.
      const inner = grown.height / Math.SQRT2;
      assert.ok(again.height <= inner + 1, `${again.height} in ${inner}`);
    } else assert.ok(grown.height >= again.height, `${kind}: ${again.height} in ${grown.height}`);
    assert.equal(grownHeight({ ...grown, text: 'kurz' }, layoutOf({ ...grown, text: 'kurz' }, fixed), kind === 'STICKY'), grown.height, 'nothing shrinks by itself');
  }
});

test('a text has its own size: a corner drag of factor 2 doubles the size; the size stays whole within its bounds', () => {
  assert.deepEqual(scaledSize(14, 2), { size: 28, factor: 2 });
  for (let factor = 0.1; factor < 12; factor += 0.037) {
    const { size, factor: held } = scaledSize(14, factor);
    assert.ok(Number.isInteger(size), `${size} is whole`);
    assert.ok(size >= 12 && size <= 144);
    assert.ok(held >= 12 / 14 - 1e-9 && held <= 144 / 14 + 1e-9, 'the box stops where the size stops');
  }
  assert.equal(scaledSize(14, 20).size, 144);
  assert.equal(scaledSize(14, 0.2).size, 12);
});

test('one level of list and the board\'s marks only: the field\'s document and the text round trip', () => {
  const texts = [
    'Mittwoch ohne Termine – **ab Sprint 25** ausprobieren',
    '**Anmelden mit**\n- Passkey\n- QR-Code fürs Handy\n- Passwort, als letzter Weg',
    '1. eins\n2. *zwei*\n3. ~~drei~~',
    'Siehe [die Retro](https://example.org/retro) und [](hubtask:entry/0b6f6c3c-2a7e-4b8e-9d55-4c1f0f3f1a2b)',
    'snake_case und \\`tick\\` und 3 * 4',
    '\\- kein Punkt\n1\\. keine Zahl',
    'Zeile eins\n\nZeile drei',
  ];
  for (const text of texts) assert.equal(textOfDoc(docOfText(text)), text, text);
  // A typed underscore needs no escape; a backtick pair is escaped, so it stays characters.
  const typed = { type: 'doc', content: [{ type: 'paragraph', content: [{ type: 'text', text: 'a_b `c` - d' }] }] };
  assert.equal(textOfDoc(typed), 'a_b \\`c\\` - d');
  assert.deepEqual(runsOf(textOfDoc(typed))[0]?.runs, [{ text: 'a_b `c` - d' }]);
  // A pasted list of three levels becomes one level, every item in its order.
  const nested = {
    type: 'doc', content: [{
      type: 'bulletList', content: [
        { type: 'listItem', content: [{ type: 'paragraph', content: [{ type: 'text', text: 'eins' }] }, {
          type: 'bulletList', content: [{ type: 'listItem', content: [{ type: 'paragraph', content: [{ type: 'text', text: 'zwei' }] }, {
            type: 'orderedList', attrs: { start: 1 }, content: [{ type: 'listItem', content: [{ type: 'paragraph', content: [{ type: 'text', text: 'drei' }] }] }],
          }] }],
        }] },
        { type: 'listItem', content: [{ type: 'paragraph', content: [{ type: 'text', text: 'vier' }] }] },
      ],
    }],
  };
  assert.equal(textOfDoc(nested), '- eins\n- zwei\n1. drei\n- vier');
  // A heading pasted is a line of its words; bold beside italic writes marks the reader reads back.
  const mixed = { type: 'doc', content: [{ type: 'heading', attrs: { level: 1 }, content: [{ type: 'text', text: 'Titel' }] }, {
    type: 'paragraph', content: [{ type: 'text', text: 'a', marks: [{ type: 'bold' }] }, { type: 'text', text: 'b', marks: [{ type: 'bold' }, { type: 'italic' }] }, { type: 'text', text: 'c', marks: [{ type: 'bold' }] }],
  }] };
  assert.equal(textOfDoc(mixed), 'Titel\n**a*b*c**');
  assert.deepEqual(runsOf('**a*b*c**')[0]?.runs, [{ text: 'a', bold: true }, { text: 'b', bold: true, italic: true }, { text: 'c', bold: true }]);
});

const PERSON = 'hubtask:person/7d3f0c2a-5b1e-4c9a-8f6d-2e4b1a9c0d3e';
const ENTRY = 'hubtask:entry/0b6f6c3c-2a7e-4b8e-9d55-4c1f0f3f1a2b';

/** The field's document with one word of its text nodes changed, as a person typing would. */
function edited(doc: ReturnType<typeof docOfText>, from: string, to: string): ReturnType<typeof docOfText> {
  const walk = (node: ReturnType<typeof docOfText>): ReturnType<typeof docOfText> => ({
    ...node,
    ...(node.type === 'text' ? { text: (node.text ?? '').replace(from, to) } : {}),
    ...(node.content ? { content: node.content.map(walk) } : {}),
  });
  return walk(doc);
}

test('editing keeps everything the words held: a mention\'s and a chip\'s label, a link, and what the board does not know', () => {
  const texts = [
    `[@Clara Neumann](${PERSON}) fragt nach`,
    `[TAMA-31](${ENTRY}) und [](${ENTRY}#abschnitt)`,
    'Siehe [die Retro](https://example.org/retro_2026) heute',
    '`code` und __zwei__ und _eins_ und a_b',
    '**fett mit `code` drin** und [*kursiv* verlinkt](https://example.org)',
    ':date[2026-12-01] und :status[In Arbeit]{info}',
    '[x](ftp://host) und ![Bild](https://example.org/b.png) und [y](mailto:a@example.org)',
    '# Titel\n> Zitat\n<b>html</b>',
    `- [@Clara](${PERSON}) prüft\n2. ein ￼ Zeichen`,
  ];
  for (const text of texts) assert.equal(textOfDoc(docOfText(text)), text, text);
  // A character the grammar reads as itself may come back escaped, and draws the same.
  for (const text of ['a_b', '2 * 3 ~ 4']) assert.deepEqual(runsOf(textOfDoc(docOfText(text))), runsOf(text), text);
  // One other word changed: the mention, the link and the code span stand as they were.
  const note = `[@Clara Neumann](${PERSON}) fragt nach [der Retro](https://example.org/retro_2026) und \`code\``;
  assert.equal(textOfDoc(edited(docOfText(note), 'fragt', 'bittet')), note.replace('fragt', 'bittet'));
  // The field shows a chip by the name the board draws, and the words of what it cannot edit.
  const field = docOfText(`[@Clara](${PERSON}) :date[2026-12-01]`, () => '@Clara Neumann');
  assert.deepEqual(field.content?.[0]?.content?.map((node) => node.attrs?.['words']), ['@Clara Neumann', undefined, '2026-12-01']);
  // The drawing: a link's address keeps its underscores; a picture is drawn as its characters (`specification.md` §2.4).
  assert.deepEqual(runsOf('[Retro](https://example.org/retro_2026)')[0]?.runs, [{ text: 'Retro', href: 'https://example.org/retro_2026' }]);
  assert.deepEqual(runsOf('![Bild](https://example.org/b.png)')[0]?.runs, [{ text: '![Bild](https://example.org/b.png)' }]);
});

/** A small seeded generator, so a failing case can be named and walked again. */
function seeded(seed: number): () => number {
  let state = seed >>> 0;
  return () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let x = Math.imul(state ^ (state >>> 15), 1 | state);
    x ^= x + Math.imul(x ^ (x >>> 7), 61 | x);
    return ((x ^ (x >>> 14)) >>> 0) / 4294967296;
  };
}

test('every combination of the formats on overlapping ranges is written so the reader reads it back', () => {
  const alphabet = 'ab cd*_~[]()\\`-1.';
  const hrefs = ['https://example.org/a_b', 'https://example.org/x'];
  const kinds = ['bold', 'italic', 'strike', 'link'] as const;
  for (let seed = 1; seed <= 4000; seed++) {
    const random = seeded(seed);
    const length = 1 + Math.floor(random() * 14);
    const chars = Array.from({ length }, () => alphabet[Math.floor(random() * alphabet.length)] ?? 'a');
    // Each format on up to two ranges anywhere, so ranges overlap, nest and touch.
    const marks = chars.map(() => new Map<string, string>());
    for (const kind of kinds) {
      for (let n = Math.floor(random() * 3); n > 0; n--) {
        const from = Math.floor(random() * length);
        const to = from + 1 + Math.floor(random() * (length - from));
        const href = hrefs[Math.floor(random() * hrefs.length)] ?? '';
        for (let i = from; i < to; i++) marks[i]?.set(kind, kind === 'link' ? href : '');
      }
    }
    const key = (i: number) => kinds.map((kind) => (marks[i]?.has(kind) ? `${kind}=${marks[i]?.get(kind)}` : '')).join('|');
    const groups: { text: string; at: number }[] = [];
    chars.forEach((ch, i) => {
      const last = groups.at(-1);
      if (last && key(last.at) === key(i)) last.text += ch;
      else groups.push({ text: ch, at: i });
    });
    const content = groups.map(({ text, at }) => {
      const own = marks[at] ?? new Map<string, string>();
      const list = kinds.filter((kind) => own.has(kind)).map((kind) => (kind === 'link' ? { type: 'link', attrs: { href: own.get(kind) } } : { type: kind }));
      return { type: 'text', text, ...(list.length > 0 ? { marks: list } : {}) };
    });
    const expected = groups.map(({ text, at }) => {
      const own = marks[at] ?? new Map<string, string>();
      return { text, ...(own.has('bold') ? { bold: true } : {}), ...(own.has('italic') ? { italic: true } : {}), ...(own.has('strike') ? { strike: true } : {}), ...(own.has('link') ? { href: own.get('link') } : {}) };
    });
    const written = textOfDoc({ type: 'doc', content: [{ type: 'paragraph', content }] });
    assert.deepEqual(runsOf(written)[0]?.runs, expected, `seed ${seed}: ${written}`);
  }
});

test('words as the server stores them: normal form, LF, no NUL, counted in characters', () => {
  assert.equal(storedText('Café\r\nzwei\u0000'), 'Café\nzwei');
  assert.equal(runeCount('Café👩‍👩‍👧‍👦'), 4 + 7);
  assert.equal(MAX_TEXT_RUNES, 2000);
  assert.equal(runeCount('é'.repeat(2000)), 2000, 'a combining mark counts after the normal form joins it');
});

test('the export draws the lines the screen draws: the same words on the same lines at the same places', async () => {
  const { toSvg } = await import('../src/index.ts');
  const note: Element = { id: 'n', kind: 'STICKY', x: 40, y: 60, width: 200, height: 160, text: 'Mittwoch ohne Termine – **ab Sprint 25** ausprobieren und nach zwei Wochen prüfen\n- eins\n- zwei', text_size: 18, text_align: 'CENTER' };
  const screen = layoutOf(note, fixed);
  const svg = toSvg([note], { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, title: 't', unavailable: '-', colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', label: () => undefined }, layout: (e) => layoutOf(e, fixed) });
  const exported = [...svg.matchAll(/<text y="([\d.]+)" font-size="18"[^>]*>(.*?)<\/text>/gu)].map((m) => ({ y: Number(m[1]), words: [...(m[2] ?? '').matchAll(/<tspan x="([\d.]+)"[^>]*>(.*?)<\/tspan>/gu)].map((s) => [Number(s[1]), s[2]]) }));
  assert.equal(exported.length, screen.lines.length);
  screen.lines.forEach((line, i) => {
    assert.equal(exported[i]?.y, Math.round((60 + line.baseline) * 10) / 10);
    assert.deepEqual(exported[i]?.words, line.runs.map((run) => [Math.round((40 + run.x) * 10) / 10, run.text]));
  });
  assert.match(svg, /<tspan x="[\d.]+"[^>]* font-weight="600">Sprint 25/u, 'bold is drawn bold');
  // The weights the layout measured at, and a link in the link colour the picture has.
  const linked: Element = { ...note, text: 'Plan [Retro](https://example.org) **fett**' };
  const weighed = toSvg([linked], { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, title: 't', unavailable: '-', colours: { paper: 'p', ink: 'i', line: 'l', surface: 's', link: 'L', label: () => undefined }, layout: (e) => layoutOf(e, fixed), weights: { text: '450', bold: '600' } });
  assert.match(weighed, /<text y="[\d.]+" font-size="18" font-weight="450" fill="i"/u, 'plain words at the measured weight');
  assert.match(weighed, /<tspan x="[\d.]+"[^>]* text-decoration="underline" fill="L">Retro/u, 'a link in the link colour');
});

test('people\'s words are drawn as written: `_` is no mark, and a backslash escapes only what §2.4 lists', () => {
  const drawn = (text: string) => runsOf(text).map((p) => p.runs.map((run) => run.text).join('')).join('\n');
  const cases: [string, string][] = [
    ['snake_case_name', 'snake_case_name'],
    ['user_id and file_name', 'user_id and file_name'],
    ['__init__.py', '__init__.py'],
    ['https://x.y/a_b_c', 'https://x.y/a_b_c'],
    ['C:\\Users\\me', 'C:\\Users\\me'],
    ['a\\nb \\> c \\', 'a\\nb \\> c \\'],
    ['\\*kein\\* \\_ \\\\ \\[x\\]', '*kein* _ \\ [x]'],
    ['_a_ *b*', '_a_ b'],
  ];
  for (const [text, want] of cases) assert.equal(drawn(text), want, text);
  assert.deepEqual(runsOf('_a_ *b*')[0]?.runs, [{ text: '_a_ ' }, { text: 'b', italic: true }], 'italic is written with `*` only');
  // Opened and left, or one other word edited: the backslashes stay as they were written.
  for (const text of ['C:\\Users\\me und mehr', 'snake_case_name', '\\_alt\\_ geschrieben']) {
    assert.equal(textOfDoc(docOfText(text), text), text);
    assert.equal(textOfDoc(edited(docOfText(text), 'e', 'E'), text).replaceAll('E', 'e').length >= text.length - 2, true);
  }
  assert.equal(textOfDoc(edited(docOfText('C:\\Users\\me'), 'me', 'du'), 'C:\\Users\\me'), 'C:\\Users\\du');
  // The writer escapes only what would read as a mark.
  const typed = (text: string) => textOfDoc({ type: 'doc', content: [{ type: 'paragraph', content: [{ type: 'text', text }] }] });
  assert.equal(typed('snake_case 2*3=6 a~b [x]'), 'snake_case 2*3=6 a~b [x]');
  assert.equal(typed('*a* und ~~b~~ und [c](https://d.e)'), '\\*a\\* und \\~\\~b\\~\\~ und [c\\](https://d.e)');
  assert.equal(typed('C:\\Users\\me \\*'), 'C:\\Users\\me \\\\*');
});

test('a numbered list keeps the numbers as written; a new item takes the next', () => {
  for (const text of ['10. zehn\n1. eins', '007. sieben', '0. null\n5. fünf\n6. sechs']) {
    assert.equal(textOfDoc(docOfText(text)), text, text);
    assert.equal(textOfDoc(edited(docOfText(text), 'sieben', 'acht'), text), text.replace('sieben', 'acht'), text);
  }
  assert.equal(layoutText('007. sieben', box(200), fixed).lines[0]?.marker, '007.');
  // An item made in the field carries no number of its own: it is the one after the item before.
  const doc = docOfText('10. zehn');
  const list = doc.content?.[0];
  list?.content?.push({ type: 'listItem', content: [{ type: 'paragraph', content: [{ type: 'text', text: 'elf' }] }] });
  assert.equal(textOfDoc(doc), '10. zehn\n11. elf');
});

test('a link whose address holds parentheses is written so it reads back, and read in every written form', () => {
  const href = 'https://de.wikipedia.org/wiki/Kafka_(Begriffsklärung)';
  const doc = { type: 'doc', content: [{ type: 'paragraph', content: [{ type: 'text', text: 'Ziel', marks: [{ type: 'link', attrs: { href } }] }] }] };
  const written = textOfDoc(doc);
  assert.equal(written, '[Ziel](https://de.wikipedia.org/wiki/Kafka_%28Begriffsklärung%29)');
  for (const text of [written, `[Ziel](${href})`, '[Ziel](https://de.wikipedia.org/wiki/Kafka_\\(Begriffsklärung\\))']) {
    assert.deepEqual(runsOf(text)[0]?.runs, [{ text: 'Ziel', href }], text);
    // Another word edited: the link is written again whole.
    const again = textOfDoc(edited(docOfText(`${text} X`), ' X', ' Y'), `${text} X`);
    assert.deepEqual(runsOf(again)[0]?.runs, [{ text: 'Ziel', href }, { text: ' Y' }], again);
  }
});

test('a link\'s address is read in time however often it holds a part that reads two ways', () => {
  // `(\)` is a pair of parentheses, or an opening one and an escaped closing one: a text from outside
  // that repeats it is read in a time that grows with its length, not with the ways to read it.
  const times = 5000;
  const started = performance.now();
  const open = runsOf(`[](${'(\\)'.repeat(times)}`)[0]?.runs;
  const closed = runsOf(`[Ziel](https://x.y/${'(\\)'.repeat(times)})`)[0]?.runs;
  const took = performance.now() - started;
  assert.deepEqual(open, [{ text: `[](${'()'.repeat(times)}` }], 'an address that never closes is drawn as its characters');
  assert.deepEqual(closed, [{ text: 'Ziel', href: `https://x.y/${'()'.repeat(times)}` }], 'one that closes is a link');
  assert.ok(took < 2000, `reading took ${Math.round(took)} ms`);
});

test('property: any words are drawn whole, opening and leaving the field stores them unchanged, and an edit keeps every other character', () => {
  const pieces = ['a', 'b', 'Z', '_', '__', '\\', '\\\\', '*', '**', '~', '~~', '[', ']', '(', ')', '`', '-', '- ', '1. ', '12. ', '1\\. ', '.', ' ', '  ', '\n', '#', '> ', '!', ':', '漢字', '😀', '👩‍👩‍👧', 'e\u0301', '[a](https://x.y/a_(b))', '[](hubtask:entry/0b6f6c3c-2a7e-4b8e-9d55-4c1f0f3f1a2b)', ':date[2026-01-01]', '%28', '@'];
  const plainPieces = ['a', 'Z', '_', '__', '\\', '-', '(', ')', '.', ' ', '\n', '#', '!', ':', '漢字', '😀', '1. ', '- ', '1\\. ', 'e\u0301'];
  const drawn = (text: string) => runsOf(text).map((p) => p.runs.map((run) => run.text).join('')).join('\n');
  /** What a reader of §2.4 draws for words without marks: list markers off, an escape's backslash off. */
  const model = (text: string) => text.split('\n').map((line) => {
    const rest = /^ *- /u.test(line) ? line.replace(/^ *- /u, '') : /^ *\d{1,9}\. /u.test(line) ? line.replace(/^ *\d{1,9}\. /u, '') : line;
    let out = '';
    for (let i = 0; i < rest.length; i++) {
      const ch = rest[i] ?? '';
      const next = rest[i + 1] ?? '';
      const lineStart = rest === line && next === '.' && /^ *\d+$/u.test(rest.slice(0, i));
      if (ch === '\\' && ('*_~`[]()\\-'.includes(next) && next !== '' || lineStart)) { out += next; i++; } else out += ch;
    }
    return out;
  }).join('\n');
  for (let seed = 1; seed <= 3000; seed++) {
    const random = seeded(seed * 7 + 1);
    const pick = (from: readonly string[]) => from[Math.floor(random() * from.length)] ?? 'a';
    const plain = storedText(Array.from({ length: 1 + Math.floor(random() * 12) }, () => pick(plainPieces)).join(''));
    assert.equal(drawn(plain), model(plain), `seed ${seed} (i): ${JSON.stringify(plain)}`);
    const text = storedText(Array.from({ length: 1 + Math.floor(random() * 12) }, () => pick(pieces)).join(''));
    const doc = docOfText(text);
    assert.equal(textOfDoc(doc, text), text, `seed ${seed} (ii): ${JSON.stringify(text)}`);
    assert.equal(drawn(textOfDoc(doc)), drawn(text), `seed ${seed}: the shortest writing draws the same`);
    // Words that are never part of a mark are all drawn.
    const kept = (s: string) => [...s].filter((ch) => /[\p{L}\p{N}_#!:%@>]/u.test(ch) && !/\d/u.test(ch)).sort().join('');
    if (!text.includes('](') && !text.includes(':date[')) assert.equal(kept(drawn(text)), kept(text.replace(/^ *(- |\d{1,9}\. )/gmu, '')), `seed ${seed} (i): ${JSON.stringify(text)}`);
    // One word added to the first words of the text: the rest of the lines stand as written.
    const lines = text.split('\n');
    let changed = false;
    const once = (node: ReturnType<typeof docOfText>): ReturnType<typeof docOfText> => {
      if (!changed && node.type === 'text') { changed = true; return { ...node, text: `${node.text ?? ''}Q` }; }
      return { ...node, ...(node.content ? { content: node.content.map(once) } : {}) };
    };
    const edit = once(doc);
    const after = textOfDoc(edit, text);
    assert.equal(textOfDoc(docOfText(after)), textOfDoc(edit), `seed ${seed}: the edit reads back as made: ${JSON.stringify(after)}`);
    const afterLines = after.split('\n');
    assert.equal(afterLines.length, lines.length);
    assert.equal(afterLines.filter((line, i) => line !== lines[i]).length <= (changed ? 1 : 0), true, `seed ${seed}: one line changed: ${JSON.stringify([text, after])}`);
  }
});

test('a word wider than a line breaks where the browser breaks it: each line\'s part measured whole; a soft hyphen\'s hyphen stays inside', () => {
  // A face that draws `ff` narrower than two `f`s, as a ligature or kerning does.
  const kerned: Measurer = { epoch: 0, width: (text, font) => text.length * font.size * 0.5 - (text.match(/ff/gu)?.length ?? 0) * font.size * 0.4 };
  const layout = layoutText('ffffffffffffffffffff', { width: 60, size: 10, align: 'LEFT', padding: 0 }, kerned);
  for (const line of layout.lines.slice(0, -1)) {
    const text = line.runs.map((run) => run.text).join('');
    assert.ok(kerned.width(text, { size: 10 }) <= 60, `${text} fits`);
    assert.ok(kerned.width(`${text}f`, { size: 10 }) > 60, `${text} holds as much as fits`);
  }
  // A piece ending in a soft hyphen that fills a line alone is broken further, its hyphen inside the line.
  const soft = layoutText('abcdefgh­ij', { width: 42, size: 10, align: 'LEFT', padding: 0 }, fixed);
  for (const line of soft.lines) assert.ok(line.width <= 42 + 1e-9, `${line.runs.map((run) => run.text).join('')} within the box`);
});

/** Whether a point lies inside a polygon (even-odd). */
function inPolygon(points: readonly { x: number; y: number }[], p: { x: number; y: number }): boolean {
  let inside = false;
  for (let i = 0, j = points.length - 1; i < points.length; j = i++) {
    const a = points[i] as { x: number; y: number };
    const b = points[j] as { x: number; y: number };
    if ((a.y > p.y) !== (b.y > p.y) && p.x < ((b.x - a.x) * (p.y - a.y)) / (b.y - a.y) + a.x) inside = !inside;
  }
  return inside;
}

test('every outline keeps its words inside the line it draws, at two sizes, short and long, grown as it must', async () => {
  const { OUTLINES, edgeOf, wordsBox, wordsTop } = await import('../src/index.ts');
  const sentences = ['Angebot prüfen', 'Das Angebot für den neuen Standort prüfen und bis Freitag mit dem Einkauf abstimmen', 'Die Abteilung Vertrieb prüft jedes eingehende Angebot gründlich, bevor es an den Kunden geht'];
  const out: string[] = [];
  for (const shape of OUTLINES) {
    for (const [width, height] of [[160, 100], [100, 64]] as const) {
      for (const text of sentences) {
        const first: Element = { id: 's', kind: 'SHAPE', shape, x: 0, y: 0, width, height, text };
        const e: Element = { ...first, height: grownHeight(first, (at) => layoutOf(at, fixed), false) };
        const layout = layoutOf(e, fixed);
        const area = wordsBox(e);
        const top = wordsTop(e, layout);
        const edge = edgeOf(e);
        const holds = (p: { x: number; y: number }) => {
          if (shape === 'ELLIPSE') return ((p.x - width / 2) / (width / 2)) ** 2 + ((p.y - e.height / 2) / (e.height / 2)) ** 2 <= 1;
          if (edge) return inPolygon(edge, p);
          return p.x >= 0 && p.x <= width && p.y >= 0 && p.y <= e.height;
        };
        for (const line of layout.lines) {
          const left = area.left + line.x;
          const right = left + line.width;
          // A glyph stands from about a size above its baseline to a quarter below it.
          const above = top + line.baseline - 14;
          const below = top + line.baseline + 0.25 * 14;
          for (const p of [{ x: left, y: above }, { x: right, y: above }, { x: left, y: below }, { x: right, y: below }]) {
            if (!holds(p)) out.push(`${shape} ${width}×${height} "${text.slice(0, 12)}": ${JSON.stringify(p)} of ${e.height}`);
          }
        }
      }
    }
  }
  assert.deepEqual(out, []);
});

test('a label draws at most three lines, the last ended with an ellipsis inside its width; a list is drawn as written (§6.4)', async () => {
  const { labelBox, LABEL_LINES } = await import('../src/index.ts');
  const connector: Element = { id: 'c', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0 };
  const long = 'Dies ist eine sehr lange Beschriftung, die nicht mehr in eine Zeile passt und weiter und weiter geht, bis sie wirklich lang ist und noch länger';
  const cut = layoutOf(labelBox({ ...connector, text: long }), fixed);
  assert.equal(cut.lines.length, LABEL_LINES);
  assert.equal(cut.isCut, true);
  const last = cut.lines.at(-1);
  assert.ok(last?.runs.at(-1)?.text.endsWith('…'), JSON.stringify(last));
  for (const line of cut.lines) assert.ok(line.x >= 0 && line.x + line.width <= 240 + 0.5, `${line.x} + ${line.width}`);
  const short = layoutOf(labelBox({ ...connector, text: 'ja, mit Passkey' }), fixed);
  assert.equal(short.isCut, undefined);
  assert.equal(short.lines.length, 1);
  const listed = layoutOf(labelBox({ ...connector, text: 'fett\n- eins\n1. zwei' }), fixed);
  assert.deepEqual(listed.lines.map((line) => [line.marker, line.runs.map((run) => run.text).join('')]), [[undefined, 'fett'], [undefined, '- eins'], [undefined, '1. zwei']]);
});
