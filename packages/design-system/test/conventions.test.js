// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The rules of design-system.md §5 and §6, as a gate rather than as a review comment.
//
// Every component arrives with a test, because a component with no test is one the next refactor
// breaks silently. What that test should assert is the question, and the answer
// this file gives is: the rules that hold for all of them, over the source, in plain Node.
//
// Not a rendering test. Rendering forty components would need a DOM, a compiler and a runner -
// three dependencies for a supply chain that has counted every one it has (ADR-0037), to check
// things the workbench already shows a person better than an assertion can. What a person cannot
// check by looking is whether the rule held in *every* component, every time, which is exactly
// what a reader of source is good at.
//
// The failure each rule guards against is named in its own test, because a gate whose message does
// not say what went wrong is a gate people delete.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { findPhysical, selftest } from '../build/lint-direction.js';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const packageRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const sourceDir = path.join(packageRoot, 'src');

/** Every `.svelte` under src/, parts included: a rule that a part may break is not a rule. */
function components() {
  const out = [];
  const walk = (dir) => {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const joined = path.join(dir, entry.name);
      if (entry.isDirectory()) walk(joined);
      else if (entry.name.endsWith('.svelte')) {
        out.push({ name: entry.name, relative: path.relative(packageRoot, joined), source: fs.readFileSync(joined, 'utf8') });
      }
    }
  };
  walk(sourceDir);
  return out;
}

const ALL = components();
/**
 * The style block with its comments removed. Stripping them is not a convenience: the rules below
 * are about what the browser is told, and the first thing this gate found was its own comment
 * saying "never left/right".
 */
const styleOf = (source) => source.slice(source.indexOf('<style>')).replace(/\/\*[\s\S]*?\*\//g, '');
const scriptOf = (source) => source.slice(0, source.indexOf('</script>'));

/** A component that owns an interactive element, as opposed to a layout primitive or a demo. */
const INTERACTIVE = /<(button|input|select|textarea|a\s)/;

test('src/ is not empty and every file was read', () => {
  assert.ok(ALL.length >= 10, `only ${ALL.length} components found - the walk is broken`);
});

test('the physical-side rule catches every planted violation before it is trusted', () => {
  // Selftest first, per the habit `gate-selftest` established on the Go side: a checker that
  // cannot fail proves nothing by passing.
  assert.equal(selftest(), true);
});

test('no component writes a physical inline side', () => {
  // §3: alignment is start/end only, because RTL is a requirement and not a later port. The
  // failure is invisible in development and total in Arabic, which is why it is a gate. The rule
  // itself lives in build/lint-direction.js, where `pnpm lint` applies it to every client tree;
  // here it reads each component's whole source - the template's inline styles included.
  for (const component of ALL) {
    const hits = findPhysical(component.source);
    assert.deepEqual(
      hits,
      [],
      `${component.relative}:${hits[0]?.line} uses ${hits[0]?.found}. Write ${hits[0]?.instead} ` +
        '(design-system.md §3).',
    );
  }
});

test('every interactive component has a visible focus ring', () => {
  // Rule 5: "the app is fully operable by keyboard or it is not". One control out of eight with no
  // ring is the failure this catches, and it is the one nobody notices with a mouse.
  // A box or a radio is drawn by its picture, CheckMark or RadioMark, which answers the focus of
  // the control that carries `data-check-host`: the ring is the picture's, held to rule 5 here.
  const PICTURES = ['CheckMark.svelte', 'RadioMark.svelte'];
  for (const component of ALL) {
    const isPicture = PICTURES.includes(component.name);
    if (!INTERACTIVE.test(component.source) && !isPicture) continue;
    if (component.name.startsWith('_')) continue; // a part draws no ring of its own
    const markup = component.source.slice(component.source.indexOf('</script>'));
    const controls = markup.match(/<(button|input|select|textarea|a\s)[^>]*>/g) ?? [];
    if (!isPicture && controls.length > 0 && controls.every((tag) => tag.includes('data-check-host'))) {
      // The picture answers its host only where its selectors reach: the element right after a
      // host that holds nothing (an input), or inside a host that holds content (a row).
      for (const { 0: tag, index } of markup.matchAll(/<(button|input|select|textarea|a\s)[^>]*>/g)) {
        const after = markup.slice(index + tag.length);
        const isEmpty = tag.endsWith('/>') || tag.startsWith('<input');
        const reach = isEmpty
          ? after.replace(/^(\s|<!--[\s\S]*?-->)*/, '').slice(0, 12)
          : after.slice(0, after.indexOf(`</${tag.slice(1).match(/^\w+/)[0]}>`));
        assert.match(reach, isEmpty ? /^<(CheckMark|RadioMark)\b/ : /<(CheckMark|RadioMark)\b/, `${component.relative}: a data-check-host whose CheckMark or RadioMark is neither right after it nor inside it draws no focus`);
      }
      continue;
    }
    const style = styleOf(component.source);
    assert.match(
      style,
      /:focus-visible/,
      `${component.relative} renders a control and has no :focus-visible rule (rule 5)`,
    );
    // The ring, or - for a text field, a select, a search field - its own border turned 2 px of
    // the focus colour: the hairline border and an inset hairline of --focus-ring.
    assert.match(
      style,
      /outline:\s*var\(--bw-ring\)\s+solid\s+var\(--focus-ring\)|border-color:\s*var\(--focus-ring\);\s*box-shadow:\s*inset 0 0 0 var\(--bw-hairline\) var\(--focus-ring\)/,
      `${component.relative} draws a focus ring that is not rule 5's: 2 px, --focus-ring`,
    );
    // The offset belongs to the ring; a border turned focus colour has none.
    if (/outline:\s*var\(--bw-ring\)\s+solid\s+var\(--focus-ring\)/.test(style)) {
      assert.match(style, /outline-offset:\s*var\(--sp-025\)/, `${component.relative} misses rule 5's 2 px offset`);
    }
  }
});

test('states are CSS states, never props', () => {
  // §5: a variant matrix that contains states explodes. The moment `hover` is a prop, every other
  // prop has to be crossed with it.
  const forbidden = /^\s*(?:is)?(?:hover|hovered|pressed|active|focused|focus)\??\s*:/im;
  for (const component of ALL) {
    const script = scriptOf(component.source);
    const match = forbidden.exec(script);
    assert.equal(
      match,
      null,
      `${component.relative} declares a prop ${match?.[0]?.trim()} - hover, pressed and focus are ` +
        'CSS states (design-system.md §5)',
    );
  }
});

test('a control that can be switched off carries its reason', () => {
  // The CapabilityGate principle one level down: ErrCapabilityNotSupported must never become
  // silent ignoring. There is no `disabled` boolean anywhere - `disabledReason` is what disables,
  // so the two cannot come apart.
  for (const component of ALL) {
    const script = scriptOf(component.source);
    assert.doesNotMatch(
      script,
      /^\s*disabled\??\s*:\s*boolean/im,
      `${component.relative} takes a bare \`disabled\` boolean. Use \`disabledReason\`: a control ` +
        'the reader cannot use owes them the reason (design-system.md §4, CapabilityGate).',
    );
    // Where a control *is* disabled, the reason has to reach the accessibility tree.
    if (/disabled=\{[^}]*disabledReason/.test(component.source)) {
      assert.match(
        component.source,
        /aria-describedby/,
        `${component.relative} disables a control without pointing at the reason with aria-describedby`,
      );
    }
  }
});

/**
 * Where the native attribute stays: an option of a native list has no focus of its own to show a
 * reason on and says it in its text, and a radio's option - in `Radio` or a card of `ChoiceCards` -
 * says it in its own line (design-system.md
 * §4). Everywhere else an unavailable control keeps its focus.
 */
const NATIVE_DISABLED_ALLOWED = { tags: new Set(['option', 'optgroup']), components: new Set(['Radio.svelte', 'ChoiceCards.svelte']) };

test('an unavailable control stays focusable', () => {
  // design-system.md §4: a control that cannot be used now is `aria-disabled` and keeps its focus,
  // so a keyboard reaches it and hears why; the native attribute takes it out of the tab order. The
  // guard in reason.ts refuses what the attribute used to.
  const native = /<([a-z][\w-]*)\b[^>]*?\sdisabled(?:=|\s|>|\/)/g;
  for (const component of ALL) {
    if (NATIVE_DISABLED_ALLOWED.components.has(component.name)) continue;
    // An arrow function's `=>` would end a tag early for the pattern below.
    const markup = component.source.slice(component.source.indexOf('</script>'), component.source.indexOf('<style>')).replaceAll('=>', '=_');
    for (const match of markup.matchAll(native)) {
      assert.ok(
        NATIVE_DISABLED_ALLOWED.tags.has(match[1]),
        `${component.relative} switches a ${match[1]} off with the native attribute. Use aria-disabled ` +
          'and the guard in reason.ts: an unavailable control keeps its focus (design-system.md §4).',
      );
    }
  }
});

test('motion is confined to opacity and transform', () => {
  // Rule 6. Layout is never animated: a transition on width or padding moves everything beside it,
  // and on a slow machine it moves it visibly.
  const animatable = /transition:\s*([^;]+);/g;
  const allowed = /^(?:opacity|transform|translate|rotate|scale|background-color|color|box-shadow|border-color|outline-color|none)$/;
  for (const component of ALL) {
    for (const match of styleOf(component.source).matchAll(animatable)) {
      for (const part of match[1].split(',')) {
        const property = part.trim().split(/\s+/)[0];
        assert.match(
          property,
          allowed,
          `${component.relative} animates ${property}. Rule 6: opacity and transform only - a ` +
            'colour or a shadow does not move anything, a length does.',
        );
      }
    }
  }
});

test('every component that moves honours a reduced-motion preference', () => {
  // Rule 6 again, and its second half: the attribute *alongside* the media query, because §7 needs
  // a user preference and a preference only the operating system can set is not one (ADR-0037).
  for (const component of ALL) {
    const style = styleOf(component.source);
    if (!/transition:|animation:/.test(style)) continue;
    assert.match(
      style,
      /@media \(prefers-reduced-motion: reduce\)/,
      `${component.relative} animates and does not answer prefers-reduced-motion (rule 6)`,
    );
    assert.match(
      style,
      /\[data-motion='reduced'\]/,
      `${component.relative} answers the media query but not [data-motion="reduced"] (rule 6, ADR-0037)`,
    );
  }
});

/**
 * Names the platform owns. `checked` is a checkbox's *value*, the way `value` is an input's, and
 * renaming it would break `bind:checked` and disagree with the element underneath. §5's rule is
 * about the booleans we invent.
 */
const PLATFORM_BOOLEANS = new Set(['checked', 'indeterminate', 'required', 'readonly', 'multiple', 'open', 'selected']);

test('a boolean prop we invented asks a question', () => {
  // §5: `size`, `tone`, `isDisabled`, `hasIcon`. A boolean called `busy` reads as a noun at the
  // call site and its opposite is unspellable.
  const booleans = /^\s*(\w+)\??\s*:\s*boolean/gim;
  for (const component of ALL) {
    for (const match of scriptOf(component.source).matchAll(booleans)) {
      const name = match[1];
      if (PLATFORM_BOOLEANS.has(name)) continue;
      assert.match(
        name,
        /^(?:is|has|can|should)[A-Z]/,
        `${component.relative} has a boolean prop \`${name}\`. §5: a boolean asks a question - ` +
          `\`is${name[0].toUpperCase()}${name.slice(1)}\`.`,
      );
    }
  }
});

test('the picture of a control never takes the click meant for it', () => {
  // The pattern is the same in Checkbox, Radio and Switch: a transparent native input on top, and
  // a painted part beside it that shows the state. The painting has to be inert, and "the input is
  // positioned so it paints above" is not enough - a painted part that is *translated* creates a
  // stacking context of its own and is painted in the same layer, later. That is exactly what
  // happened to Switch: with the knob moved to the checked position it covered the input, and the
  // switch could only be turned off by clicking the track beside its own knob.
  for (const component of ALL) {
    const style = styleOf(component.source);
    if (!/\.native\s*\{/.test(style)) continue;
    assert.match(
      style,
      /pointer-events:\s*none/,
      `${component.relative} paints a control over a native input without making the painting ` +
        'inert. Add `pointer-events: none` to it: the input is the control, this is a picture of it.',
    );
  }
});

test('no component renders a string as markup', () => {
  // The rule `JumbleInboxItem` made explicit and every other component here already kept: content
  // that arrived from outside is drawn as characters. A jumble intake address is public, a comment
  // is written by whoever can comment, an entry's title is whatever somebody typed — and `{@html}`
  // is the one construct in Svelte that turns any of those into markup the browser executes.
  //
  // Package-wide rather than per component, because the failure is not "this component is wrong":
  // it is that a component nobody was thinking about acquires one, years from now, to make a bold
  // word work. The match needs the space: `{@html}` written inside a comment - which is how
  // Icon.svelte explains why it does not use one - is prose, not a call.
  for (const component of ALL) {
    assert.doesNotMatch(
      component.source,
      /\{@html\s/,
      `${component.relative} renders a string as markup. Content that arrives from outside is ` +
        'drawn as text; there is no case in this package for `{@html}`.',
    );
  }
});

test('no component hides a control from the accessibility tree', () => {
  // The Checkbox, Radio and Switch pattern: the native input is transparent and on top, never
  // `display: none`, which would take the keyboard and the screen reader with it.
  for (const component of ALL) {
    const style = styleOf(component.source);
    for (const match of style.matchAll(/\.native[^{]*\{([^}]*)\}/g)) {
      assert.doesNotMatch(
        match[1],
        /display:\s*none|visibility:\s*hidden/,
        `${component.relative} hides its native input, which removes it from the accessibility tree`,
      );
    }
  }
});

test('a component names its parts by ids that are the same on every render', () => {
  // The website prerenders its API pages through `ParameterTable`, and an id that came from
  // `Math.random()` made every build of those pages differ while the rest of the HTML stayed
  // byte-identical - a diff that hides real changes and a cache that never hits - and a page the
  // server rendered named its parts differently from the one the client hydrated. `$props.id()` is
  // unique per instance and stable between the server's render and the client's. The whole
  // package, scripts included: a rule held for one file was how twenty more kept the old way.
  const scripts = [];
  const walk = (dir) => {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const joined = path.join(dir, entry.name);
      if (entry.isDirectory()) walk(joined);
      else if (/\.(svelte|ts)$/.test(entry.name)) scripts.push(joined);
    }
  };
  walk(sourceDir);
  assert.ok(scripts.length >= ALL.length, 'the walk over src/ found fewer files than components');
  const offenders = scripts.filter((file) => {
    const code = fs
      .readFileSync(file, 'utf8')
      .replace(/\/\*[\s\S]*?\*\//g, '')
      .replace(/^\s*\/\/.*$/gm, '');
    return /Math\.random\(/.test(code);
  });
  assert.deepEqual(
    offenders.map((file) => path.relative(packageRoot, file)),
    [],
    'these take an id from Math.random(), so no two builds agree - use $props.id()',
  );
  const table = ALL.find((component) => component.name === 'Table.svelte');
  assert.ok(table, 'Table.svelte was not read');
  assert.match(scriptOf(table.source), /\$props\.id\(\)/, 'Table.svelte no longer names itself through $props.id()');
});

test('a component keeps its own class beside the one a caller passes', () => {
  // An element that writes its own class and then spreads the caller's attributes after it loses
  // that class to a caller's `class`: the Field's stack drew no gap, and every story that named a
  // stack `form` lost the stack's gap with it. The own class and the caller's go into one list.
  const offenders = ALL.filter((component) => {
    // A component whose props refuse `class` cannot lose its own to one.
    if (/Omit<[^>]*'class'/.test(scriptOf(component.source))) return false;
    const markup = component.source.slice(component.source.indexOf('</script>'));
    return /<[a-z:]+\b[^>]*\sclass="[^"]*"[^>]*\{\.\.\.rest\}/s.test(markup);
  }).map((component) => component.relative);
  assert.deepEqual(offenders, [], 'these spread the caller\'s attributes over their own class - take `class` from the props and write class={[own, extra]}');
});
