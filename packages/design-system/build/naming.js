// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The one place that decides what a token is called in each target (design-system.md §5).
//
// The names are short on purpose - `--n-500`, not `--primitive-color-neutral-500`. They are typed
// by hand hundreds of times a day, and the group a token sits in is already visible from its
// prefix. That the mapping is a table rather than a rule is deliberate too: a rule that has to
// cover `fontSize` -> `fs` and `neutral` -> `n` is a rule with exceptions, and a table with
// exceptions is just a table.

/** Prefix per primitive group. A group missing here is a mistake, not a default. */
export const PRIMITIVE_PREFIX = {
  color: null, // the family name carries it: color.blue.500 -> blue-500
  space: 'sp',
  radius: 'r',
  borderWidth: 'bw',
  layer: 'z',
  fontFamily: 'font',
  fontWeight: 'fw',
  fontSize: 'fs',
  letterSpacing: 'ls',
  lineHeight: 'lh',
  duration: 'dur',
  easing: 'ease',
  breakpoint: 'bp',
  opacity: 'opacity',
};

/**
 * The two mode-independent roots, and the prefix each takes. They sit beside `primitive` and
 * `semantic` rather than inside either: a motion role is not a colour and so has no light and dark
 * to declare, and a density step is a mode of its own that is orthogonal to the theme.
 */
export const ROLE_PREFIX = { motion: 'motion', density: 'density', layout: 'layout', sound: 'sound' };

/** Colour families whose token name is shorter than their source name. */
export const FAMILY_ALIAS = { neutral: 'n' };

/** Semantic groups whose token name differs from the group in the source. */
export const SEMANTIC_ALIAS = { elevation: 'shadow' };

/**
 * cssName turns a token path into the custom property name, without the leading `--`.
 * `semantic.light.*` and `semantic.dark.*` produce the same name by design: the two modes
 * declare the same vocabulary and differ only in what it resolves to.
 */
export function cssName(path) {
  const [root, group, ...rest] = path;
  if (root === 'primitive') {
    if (group === 'color') {
      const [family, ...step] = rest;
      return [FAMILY_ALIAS[family] ?? family, ...step].join('-');
    }
    const prefix = PRIMITIVE_PREFIX[group];
    if (prefix === undefined) {
      throw new Error(`no name prefix for the primitive group "${group}" (build/naming.js)`);
    }
    return [prefix, ...rest].join('-');
  }
  if (root === 'semantic') {
    const [, , semanticGroup, ...tail] = path; // path[1] is the mode, which the name drops
    return [SEMANTIC_ALIAS[semanticGroup] ?? semanticGroup, ...tail].join('-');
  }
  if (root === 'motion') {
    // `motion.entrance.duration` -> `--motion-entrance-duration`. No mode: a role means the same
    // thing in both themes, which is the reason it is not under `semantic`.
    return [ROLE_PREFIX.motion, ...path.slice(1)].join('-');
  }
  if (root === 'layout') {
    // `layout.sidenav.width` -> `--layout-sidenav-width`. The shell's measures (ADR-0061): no
    // mode, because a bar is the same height in the dark.
    return [ROLE_PREFIX.layout, ...path.slice(1)].join('-');
  }
  if (root === 'sound') {
    // `sound.tone.duration` -> `--sound-tone-duration`. No mode: a tone is as long in the dark.
    return [ROLE_PREFIX.sound, ...path.slice(1)].join('-');
  }
  if (root === 'density') {
    // `density.compact.control.md.block` -> `--density-control-md-block`. path[1] is the density
    // mode and the name drops it, exactly as the theme mode is dropped above: the two modes
    // declare one vocabulary and differ only in what it resolves to.
    return [ROLE_PREFIX.density, ...path.slice(2)].join('-');
  }
  throw new Error(`unexpected token root "${root}" in ${path.join('.')}`);
}

/** camel turns a kebab segment into the camelCase a TypeScript consumer expects. */
export function camel(segment) {
  return segment.replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase());
}

/** pascal is the Go exported-identifier spelling of a token name. */
export function pascal(segment) {
  const c = camel(segment);
  return c.charAt(0).toUpperCase() + c.slice(1);
}
