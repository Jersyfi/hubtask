// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The three targets of ADR-0029, as Style Dictionary formats.
//
// They are hand-written rather than assembled from the built-in formats for one reason: the names
// are short (`--n-500`, not `--primitive-color-neutral-500`) and the CSS is cut into three blocks
// that the built-in `css/variables` cannot produce from one token set. What the library still does
// is the part worth having - parsing DTCG, resolving references, and turning a shadow, a cubic
// bezier and a font stack into the string CSS wants.

import { cssName, camel, pascal } from './naming.js';

const BANNER = (what) => `/**
 * ${what}
 *
 * Generated from packages/design-system/tokens/tokens.json - DO NOT EDIT.
 * Run \`make tokens\` after changing the source. A value written anywhere but in that file is a
 * value that will disagree with itself sooner or later (ADR-0029).
 */`;

/** reference returns the token path a value is a pure alias of, or null. */
function reference(token) {
  const original = token.original?.$value;
  if (typeof original !== 'string') return null;
  const match = /^\{([^}]+)\}$/.exec(original.trim());
  return match ? match[1].split('.') : null;
}

/** cssValue prefers `var(--other)` over the resolved literal, so the cascade stays readable. */
function cssValue(token) {
  const ref = reference(token);
  return ref ? `var(--${cssName(ref)})` : String(token.$value);
}

const isPrimitive = (t) => t.path[0] === 'primitive';
const inMode = (mode) => (t) => t.path[0] === 'semantic' && t.path[1] === mode;
const isMotion = (t) => t.path[0] === 'motion';
const isLayout = (t) => t.path[0] === 'layout';
const isOpacity = (t) => t.path[0] === 'primitive' && t.path[1] === 'opacity';
const isSound = (t) => t.path[0] === 'sound';
const inDensity = (mode) => (t) => t.path[0] === 'density' && t.path[1] === mode;

/** The density modes, in the order the stylesheet declares them. `comfortable` is also the default. */
const DENSITY_MODES = ['comfortable', 'compact', 'spacious'];

function declarations(tokens, indent = '  ') {
  return tokens.map((t) => `${indent}--${cssName(t.path)}: ${cssValue(t)};`).join('\n');
}

/**
 * cssFormat writes the primitives, the motion roles, the sounds' lengths and the layout to `:root`, each semantic mode to its own
 * `[data-theme]` block, and each density mode to its own `[data-density]` block - exactly the
 * structure tokens.json declares.
 *
 * The two mode axes are deliberately treated differently, and the asymmetry is the point. There is
 * no fallback for a document without `data-theme`: a page that forgets it should look broken
 * immediately rather than silently pick a mode nobody chose, because neither light nor dark is
 * right in the absence of a choice. Density does have a right answer in that absence - `comfortable`
 * is the accessible baseline and `compact` is the opt-in - so `:root` carries it, and a page that
 * forgets `data-density` gets more air rather than none.
 */
export const cssFormat = ({ dictionary }) => {
  const all = dictionary.allTokens;
  const [defaultDensity] = DENSITY_MODES;
  const blocks = [
    `:root {\n${declarations([...all.filter(isPrimitive), ...all.filter(isMotion), ...all.filter(isSound), ...all.filter(isLayout)])}\n}`,
    ...['light', 'dark'].map(
      // `color-scheme` too: what the browser draws itself - an overlay scrollbar, a native
      // control's parts - is drawn for the mode, not for a light page (design-system.md §6).
      (mode) => `[data-theme="${mode}"] {\n  color-scheme: ${mode};\n${declarations(all.filter(inMode(mode)))}\n}`,
    ),
    ...DENSITY_MODES.map((mode) => {
      // The default is declared on `:root` as well as on its own attribute, so that setting the
      // attribute explicitly and leaving it off produce the same page rather than two.
      const selector =
        mode === defaultDensity
          ? `:root,\n[data-density="${mode}"]`
          : `[data-density="${mode}"]`;
      return `${selector} {\n${declarations(all.filter(inDensity(mode)))}\n}`;
    }),
  ];
  return `${BANNER('Hubtask design tokens as CSS custom properties.')}\n\n${blocks.join('\n\n')}\n`;
};

/** nest turns a flat token list into the nested camelCase object a TypeScript consumer reads. */
function nest(tokens, value, dropSegments) {
  const root = {};
  for (const token of tokens) {
    const path = token.path.slice(dropSegments).map(camel);
    let node = root;
    for (const segment of path.slice(0, -1)) {
      node[segment] ??= {};
      node = node[segment];
    }
    node[path.at(-1)] = value(token);
  }
  return root;
}

function literal(node, indent = '  ') {
  if (typeof node === 'string') return JSON.stringify(node);
  const inner = Object.entries(node)
    .map(([k, v]) => `${indent}  ${/^[A-Za-z_$][\w$]*$/.test(k) ? k : JSON.stringify(k)}: ${literal(v, `${indent}  `)},`)
    .join('\n');
  return `{\n${inner}\n${indent}}`;
}

/**
 * tsFormat exports the semantic layer as `var(--x)` strings rather than as colours.
 *
 * That is the whole point of the file. A component that writes the light-mode hex is a component
 * that is wrong in dark mode, and no type can catch it. Handing out the custom property instead
 * makes the theme-correct thing the only thing on offer. The resolved literals are still exported,
 * under `values`, for the few places that genuinely cannot use a custom property - a canvas, an
 * OG image, a mail template.
 */
export const tsFormat = ({ dictionary }) => {
  const all = dictionary.allTokens;
  const varOf = (t) => `var(--${cssName(t.path)})`;
  const semantic = all.filter(inMode('light')); // both modes share one vocabulary
  const parts = [
    BANNER('Hubtask design tokens for TypeScript consumers.'),
    '',
    '/** The semantic layer, as custom properties. This is what components use. */',
    `export const tokens = ${literal(nest(semantic, varOf, 2))} as const;`,
    '',
    '/** The primitive layer, as custom properties. Application code binds to `tokens` instead. */',
    `export const primitive = ${literal(nest(all.filter(isPrimitive), varOf, 1))} as const;`,
    '',
    '/** What a movement is for. A component names a role; the duration and easing behind it are decided once. */',
    `export const motion = ${literal(nest(all.filter(isMotion), varOf, 1))} as const;`,
    '',
    '/** The lengths of a sound the product makes: a timer\'s end. */',
    `export const sound = ${literal(nest(all.filter(isSound), varOf, 1))} as const;`,
    '',
    '/** The measures of the shell (ADR-0061): a bar, a navigation, a pane, the content cap. */',
    `export const layout = ${literal(nest(all.filter(isLayout), varOf, 1))} as const;`,
    '',
    '/** How much air a region carries. Every mode declares one vocabulary; `data-density` chooses. */',
    `export const density = ${literal(nest(all.filter(inDensity(DENSITY_MODES[0])), varOf, 2))} as const;`,
    '',
    '/** The see-throughs resolved, for a picture drawn outside the page: an exported board. */',
    `export const opacityValues = ${literal(nest(all.filter(isOpacity), (t) => String(t.$value), 2))} as const;`,
    '',
    '/** Resolved literals per mode, for the few consumers that cannot use a custom property. */',
    `export const values = ${literal({
      light: nest(all.filter(inMode('light')), (t) => String(t.$value), 2),
      dark: nest(all.filter(inMode('dark')), (t) => String(t.$value), 2),
    })} as const;`,
    '',
    "export type ThemeMode = 'light' | 'dark';",
    `export type DensityMode = ${DENSITY_MODES.map((m) => `'${m}'`).join(' | ')};`,
    'export type MotionRole = keyof typeof motion;',
    'export type Tokens = typeof tokens;',
    '',
    '/** The ten label colours a `colorToken` may name. The backend validates against this list. */',
    `export const labelTokens = [${labelNames(all).map((n) => `'${n}'`).join(', ')}] as const;`,
    'export type LabelToken = (typeof labelTokens)[number];',
    '',
  ];
  return parts.join('\n');
};

/** labelNames is the ten label colours, in the order the source declares them. */
function labelNames(allTokens) {
  const names = [];
  for (const token of allTokens) {
    const [root, mode, group, name] = token.path;
    if (root === 'semantic' && mode === 'light' && group === 'label' && !names.includes(name)) {
      names.push(name);
    }
  }
  return names;
}

/**
 * goFormat emits the label token NAMES and nothing else.
 *
 * Never a colour value: `domain-model.md` §4 stores a `colorToken` on `Label` and on `cover`
 * precisely so that the backend does not hold display information, and a hex constant in
 * `core/domain` would undo that. What the core needs is the vocabulary - enough to refuse a token
 * that does not exist - and that is exactly what this is (ADR-0029).
 */
export const goFormat = ({ dictionary }) => {
  const names = labelNames(dictionary.allTokens);
  // gofmt aligns a const block on its widest identifier, and `make gate-quick` fails on a file
  // gofmt would change. Emitting it already aligned keeps the generator free of a Go toolchain -
  // somebody working on the design system need not have one installed.
  const width = Math.max(...names.map((n) => `LabelToken${pascal(n)}`.length));
  const constants = names
    .map((n) => {
      const identifier = `LabelToken${pascal(n)}`;
      return `\t${identifier.padEnd(width)} LabelToken = ${JSON.stringify(n)}`;
    })
    .join('\n');
  const list = names.map((n) => `\tLabelToken${pascal(n)},`).join('\n');
  return `// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Code generated from packages/design-system/tokens/tokens.json. DO NOT EDIT.

package shared

// LabelToken is the name of a label colour. The domain stores the name, never the colour: what a
// token looks like is a question for the theme the client is rendering in, and answering it here
// would put display information in the backend (ADR-0011, ADR-0029).
type LabelToken string

// The ${names.length} label colours the design system defines.
const (
${constants}
)

// LabelTokens lists every label colour, in the order the design system declares them. A client
// that offers a colour picker gets the order from here rather than sorting the names.
var LabelTokens = []LabelToken{
${list}
}

// IsLabelToken reports whether a name is one of the label colours.
//
// The check is a membership test over a generated list rather than a hand-written switch, so that
// an eleventh colour added to tokens.json cannot be accepted by the frontend and refused here.
func IsLabelToken(name string) bool {
\tfor _, token := range LabelTokens {
\t\tif string(token) == name {
\t\t\treturn true
\t\t}
\t}
\treturn false
}
`;
};

/**
 * goHuesFormat emits each label colour's hue in OKLCH degrees and its chroma, from its light `fg`,
 * and its light `bg`'s chroma and share of the most chroma sRGB holds at that lightness and hue,
 * for the server's reading of foreign files (`docs/backlog/whiteboard/specification.md` §6.4.0): a
 * file's colour becomes the label colour of the nearest hue, the chromas telling the muted label
 * colour from the saturated ones and its paper where a grey ends. A hue and a chroma without a
 * lightness are no colour a screen could draw, and the names stay the only colour vocabulary of
 * the core.
 */
export const goHuesFormat = ({ dictionary }) => {
  const names = labelNames(dictionary.allTokens);
  const colourOf = (name, part) => {
    const token = dictionary.allTokens.find((t) => t.path.join('.') === `semantic.light.label.${name}.${part}`);
    const value = String(token?.$value ?? token?.value ?? '');
    if (!/^#[0-9a-fA-F]{6}$/.test(value)) throw new Error(`label ${name}: ${part} is not #rrggbb but ${value}`);
    return oklch(value);
  };
  const rowOf = (name) => {
    const ink = colourOf(name, 'fg');
    const paper = colourOf(name, 'bg');
    const share = paper.chroma / gamutChroma(paper.lightness, paper.hue);
    return `${ink.hue.toFixed(1)}, ${ink.chroma.toFixed(3)}, ${paper.chroma.toFixed(3)}, ${share.toFixed(3)}`;
  };
  const rows = names.map((n) => `\t{${JSON.stringify(n)}, ${rowOf(n)}},`).join('\n');
  return `// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Code generated from packages/design-system/tokens/tokens.json. DO NOT EDIT.

package boardfile

// labelHues is each label colour's hue in OKLCH degrees and its chroma, taken from its light ink,
// and its light paper's chroma and share of the most chroma sRGB holds at its lightness and hue,
// in the order the design system declares them.
var labelHues = []labelHue{
${rows}
}
`;
};

/**
 * The most chroma an sRGB colour of this OKLCH lightness and hue holds, found by halving: the
 * server's reading computes it alike (`infrastructure/boardfile/Colour.go`).
 */
function gamutChroma(lightness, hue) {
  const a = Math.cos((hue * Math.PI) / 180);
  const b = Math.sin((hue * Math.PI) / 180);
  let low = 0;
  let high = 0.5;
  for (let i = 0; i < 40; i += 1) {
    const chroma = (low + high) / 2;
    const l = (lightness + 0.3963377774 * a * chroma + 0.2158037573 * b * chroma) ** 3;
    const m = (lightness - 0.1055613458 * a * chroma - 0.0638541728 * b * chroma) ** 3;
    const s = (lightness - 0.0894841775 * a * chroma - 1.291485548 * b * chroma) ** 3;
    const rgb = [
      4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
      -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
      -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
    ];
    if (rgb.every((c) => c >= -1e-9 && c <= 1 + 1e-9)) low = chroma;
    else high = chroma;
  }
  return low;
}

/** The lightness, the hue in degrees and the chroma of an sRGB colour in OKLCH (Björn Ottosson's OKLab, 2020). */
function oklch(hex) {
  const linear = (at) => {
    const c = parseInt(hex.slice(at, at + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  };
  const [r, g, b] = [linear(1), linear(3), linear(5)];
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  const lightness = 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s;
  const a = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
  const bb = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
  return { lightness, hue: ((Math.atan2(bb, a) * 180) / Math.PI + 360) % 360, chroma: Math.hypot(a, bb) };
}
