// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// What the generated targets have to keep being true, whatever changes in tokens.json.
//
// These are not tests of the values - the values are the source, and a test that repeats them is
// a second place they live. They are tests of the properties ADR-0029 rests on: that the Go file
// carries names and never a colour, that the three targets describe the same ten labels, and that
// both theme modes offer the same vocabulary.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const packageRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const repositoryRoot = path.resolve(packageRoot, '..', '..');
const read = (...p) => fs.readFileSync(path.join(...p), 'utf8');

const source = JSON.parse(read(packageRoot, 'tokens', 'tokens.json'));
const goFile = path.join(repositoryRoot, 'core', 'domain', 'model', 'shared', 'LabelTokens.go');

test('the Go artefact carries no colour value', () => {
  const go = read(goFile);
  assert.equal(go.match(/#[0-9a-fA-F]{3,8}\b/g), null, 'a hex value reached the core');
  assert.equal(go.match(/\brgba?\(/g), null, 'an rgb() value reached the core');
});

test('the label hues carry a hue, a chroma and the paper\'s chroma and share per label colour and no colour value', () => {
  const hues = read(repositoryRoot, 'infrastructure', 'boardfile', 'LabelHues.gen.go');
  assert.equal(hues.match(/#[0-9a-fA-F]{3,8}\b/g), null, 'a hex value reached the server');
  assert.match(hues, /^\/\/ Code generated .* DO NOT EDIT\.$/m);
  const named = [...hues.matchAll(/\{"([a-z]+)", ([0-9.]+), ([0-9.]+), ([0-9.]+), ([0-9.]+)\}/g)].map((m) => m[1]);
  assert.deepEqual(named, Object.keys(source.semantic.light.label));
});

test('the Go artefact is marked as generated', () => {
  assert.match(read(goFile), /^\/\/ Code generated .* DO NOT EDIT\.$/m);
});

test('the Go artefact lists exactly the label tokens the source declares', () => {
  const declared = Object.keys(source.semantic.light.label);
  const generated = [...read(goFile).matchAll(/LabelToken\w+\s+LabelToken = "([a-z]+)"/g)].map((m) => m[1]);
  assert.deepEqual(generated, declared);
});

test('both modes declare the same vocabulary', () => {
  const names = (mode) => {
    const out = [];
    const walk = (node, prefix) => {
      for (const [key, value] of Object.entries(node)) {
        if (key.startsWith('$')) continue;
        if (value && typeof value === 'object' && '$value' in value) out.push([...prefix, key].join('.'));
        else walk(value, [...prefix, key]);
      }
    };
    walk(source.semantic[mode], []);
    return out.sort();
  };
  assert.deepEqual(names('light'), names('dark'));
});

test('the CSS declares primitives on :root and each mode on its own selector', () => {
  const css = read(packageRoot, 'dist', 'tokens.css');
  assert.match(css, /^:root \{$/m);
  assert.match(css, /^\[data-theme="light"\] \{$/m);
  assert.match(css, /^\[data-theme="dark"\] \{$/m);
});

test('the TypeScript target hands out custom properties, not colours', () => {
  const ts = read(packageRoot, 'dist', 'tokens.ts');
  const tokensBlock = ts.slice(ts.indexOf('export const tokens'), ts.indexOf('export const primitive'));
  assert.equal(tokensBlock.match(/#[0-9a-fA-F]{6}\b/g), null, 'a literal colour is on offer to components');
  assert.match(tokensBlock, /var\(--accent-primary-hover\)/);
});

test('the see-throughs are one primitive group, declared on :root and handed out resolved for a picture', () => {
  const source = JSON.parse(read(packageRoot, 'tokens', 'tokens.json'));
  const group = source.primitive.opacity ?? {};
  assert.deepEqual(
    Object.fromEntries(Object.entries(group).filter(([name]) => !name.startsWith('$')).map(([name, token]) => [name, [token.$type, token.$value]])),
    { marker: ['number', 0.4], pattern: ['number', 0.6], erasing: ['number', 0.3] },
  );
  const css = read(packageRoot, 'dist', 'tokens.css');
  assert.match(css, /--opacity-marker: 0\.4;/);
  const ts = read(packageRoot, 'dist', 'tokens.ts');
  assert.match(ts, /export const opacityValues = \{\n\s+marker: "0\.4",\n\s+pattern: "0\.6",\n\s+erasing: "0\.3",\n\s+\}/);
});

// The two motion roots. They are mode-independent of the theme, which is exactly the property
// worth testing: a role that quietly acquired a light and a dark value would be a role two themes
// could disagree about, and that is what putting them under `semantic` would have allowed.

test('every density mode declares the same vocabulary', () => {
  const names = (mode) => {
    const out = [];
    const walk = (node, prefix) => {
      for (const [key, value] of Object.entries(node)) {
        if (key.startsWith('$')) continue;
        if (value && typeof value === 'object' && '$value' in value) out.push([...prefix, key].join('.'));
        else walk(value, [...prefix, key]);
      }
    };
    walk(source.density[mode], []);
    return out.sort();
  };
  const modes = Object.keys(source.density).filter((k) => !k.startsWith('$'));
  assert.ok(modes.length >= 3, 'the three density modes are declared');
  for (const mode of modes) assert.deepEqual(names(mode), names('comfortable'), `density.${mode} disagrees with comfortable`);
});

test('every motion role names both a duration and an easing', () => {
  for (const [role, value] of Object.entries(source.motion)) {
    if (role.startsWith('$')) continue;
    assert.ok(value.duration?.$value, `motion.${role} has no duration`);
    assert.ok(value.easing?.$value, `motion.${role} has no easing`);
  }
});

// §7's guardrails as tokens: a duration per tier, each longer than the one before and
// none as long as a breath, and the two limits of the slot as dimensions.
test('the celebration role carries a duration per tier within its guardrails, and the two limits of the slot', () => {
  const role = source.motion.celebration;
  const ms = (value) => Number(String(value).replace(/ms$/, ''));
  const tier1 = ms(source.primitive.duration.celebrate.$value);
  const tier2 = ms(role.tier2.duration.$value);
  const tier3 = ms(role.tier3.duration.$value);
  assert.ok(tier1 < tier2 && tier2 < tier3, `the tiers must lengthen: ${tier1} < ${tier2} < ${tier3}`);
  assert.ok(tier3 <= 1500, `tier 3 is ${tier3}ms; a celebration is short (§7)`);
  assert.equal(role.area.$type, 'dimension');
  assert.equal(role.travel.$type, 'dimension');
  assert.ok(role.tier2.easing?.$value && role.tier3.easing?.$value, 'each tier names its easing');
  const css = read(packageRoot, 'dist', 'tokens.css');
  for (const name of ['tier2-duration', 'tier3-duration', 'area', 'travel']) {
    assert.match(css, new RegExp(`--motion-celebration-${name}:`), `the CSS declares --motion-celebration-${name}`);
  }
});

// SC 2.5.8 asks for 24x24 CSS px, and `compact` sits exactly on it. A step below would be a
// conformance failure rather than a preference, so it fails here rather than in an audit.
test('no density mode puts a control below the minimum target size', () => {
  const space = source.primitive.space;
  const px = (reference) => {
    // The spacious small control is the touch target itself (work-surface concept §7).
    if (reference === '{layout.target}') return Number.parseFloat(source.layout.target.$value);
    const step = /^\{primitive\.space\.([^}]+)\}$/.exec(reference)?.[1];
    assert.ok(step, `a density minimum is not a space reference: ${reference}`);
    return Number.parseFloat(space[step].$value);
  };
  for (const [mode, values] of Object.entries(source.density)) {
    if (mode.startsWith('$')) continue;
    for (const [size, control] of Object.entries(values.control)) {
      assert.ok(px(control.min.$value) >= 24, `density.${mode}.control.${size} is below 24px`);
    }
  }
});

test('the CSS gives density a default on :root and the theme none', () => {
  const css = read(packageRoot, 'dist', 'tokens.css');
  assert.match(css, /^:root,\n\[data-density="comfortable"\] \{$/m);
  assert.match(css, /^\[data-density="compact"\] \{$/m);
  assert.match(css, /^\[data-density="spacious"\] \{$/m);
  // The asymmetry is deliberate (formats.js): no theme is right in the absence of a choice, and
  // `comfortable` is. A `:root` fallback appearing for the theme would be a regression.
  assert.doesNotMatch(css, /^:root,\n\[data-theme=/m);
});

test('no component writes a raw duration or easing where a role exists', () => {
  const componentDir = path.join(packageRoot, 'src');
  const offenders = [];
  for (const file of fs.readdirSync(componentDir).filter((f) => f.endsWith('.svelte'))) {
    const body = read(componentDir, file);
    // `--dur-instant` is rule 6's floor rather than a role: it is the absence of movement, and a
    // role for "no movement" would be a pair whose easing can never apply.
    for (const match of body.matchAll(/var\(--(?:dur|ease)-(?!instant\b)[a-z]+\)/g)) {
      offenders.push(`${file}: ${match[0]}`);
    }
  }
  assert.deepEqual(offenders, []);
});

// The shell's measures (ADR-0061): every leaf under `layout` is a dimension, and the CSS
// declares each on `:root` - a bar is the same height in the dark, which is why the root is not
// under `semantic`.
test('every layout token is a dimension declared on :root', () => {
  const css = read(packageRoot, 'dist', 'tokens.css');
  const root = css.slice(css.indexOf(':root {'), css.indexOf('\n}', css.indexOf(':root {')));
  const walk = (node, prefix) => {
    for (const [key, value] of Object.entries(node)) {
      if (key.startsWith('$')) continue;
      if (value && typeof value === 'object' && '$value' in value) {
        assert.equal(value.$type, 'dimension', `layout.${[...prefix, key].join('.')} is not a dimension`);
        assert.match(root, new RegExp(`--layout-${[...prefix, key].join('-')}:`), `:root declares --layout-${[...prefix, key].join('-')}`);
      } else walk(value, [...prefix, key]);
    }
  };
  walk(source.layout, []);
});

// A sound's lengths (the whiteboard's timer): durations in milliseconds on `:root`, read by the
// caller at run time, so a tone's length lives here and nowhere else (rule 15).
test('every sound token is a duration in milliseconds declared on :root', () => {
  const css = read(packageRoot, 'dist', 'tokens.css');
  const root = css.slice(css.indexOf(':root {'), css.indexOf('\n}', css.indexOf(':root {')));
  for (const [name, value] of Object.entries(source.sound.tone)) {
    if (name.startsWith('$')) continue;
    assert.equal(value.$type, 'duration', `sound.tone.${name} is not a duration`);
    assert.match(root, new RegExp(`--sound-tone-${name}: \\d+ms;`), `:root declares --sound-tone-${name} in milliseconds`);
  }
});

test('the small capitals take their letter spacing from a token declared on :root', () => {
  const css = read(packageRoot, 'dist', 'tokens.css');
  const root = css.slice(css.indexOf(':root {'), css.indexOf('\n}', css.indexOf(':root {')));
  assert.equal(source.primitive.letterSpacing?.caps?.$type, 'dimension', 'primitive.letterSpacing.caps is a dimension');
  assert.match(root, /--ls-caps: [0-9.]+em;/, ':root declares --ls-caps in em, so it follows the font size');
  const src = path.join(packageRoot, 'src');
  for (const file of fs.readdirSync(src).filter((name) => name.endsWith('.svelte'))) {
    assert.doesNotMatch(read(src, file), /letter-spacing: 0\.08em/, `${file} writes the small capitals' spacing by hand`);
  }
});
