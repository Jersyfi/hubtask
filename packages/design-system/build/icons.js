// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Generates src/icons/base.ts from the declared subset of Lucide (ADR-0041).
//
// The list below is the whole mechanism. Lucide ships 1792 icons; this file names the ones the
// product uses, and nothing else is written into the repository - so there is no thousand-glyph
// bundle for a tree-shaker to prune, and the cost of the icon set is the cost of the list. An
// icon nobody declared is not in `src/`, which is a stronger guarantee than an import a bundler
// might or might not drop (ADR-0028: the bundle is carried into the binary byte for byte).
//
// The output is committed, for the reason `LabelTokens.go` is: a checkout that never ran
// `pnpm install` still builds, and drift shows up as a diff rather than as a missing glyph.
//
// Run with `make icons`.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const packageRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

/**
 * The declared subset, grouped by what asks for it. A group is a claim: the components of that
 * wave need these and no others. Adding a name here is the only way an icon enters the product.
 *
 * Each entry is our name, then the source's: code, templates and stored entry types name only
 * ours, so a rename upstream changes the right-hand side here and nothing else (ADR-0114).
 */
export const DECLARED = {
  'Actions — wave 1': {
    'check': 'check',
    'plus': 'plus',
    'minus': 'minus', // the third state of a checkbox: some, not all
    'x': 'x',
    'pencil': 'pencil',
    'trash': 'trash',
    'archive': 'archive',
    'copy': 'copy',
    'link': 'link',
    'search': 'search',
    'settings': 'settings',
    // A tour is a way through rather than a notice. With the outlined `info` the installation
    // carries, two rows of one menu would say the same thing with one mark (ADR-0063 decision 6).
    'compass': 'compass',
    'log-out': 'log-out',
    'ellipsis': 'ellipsis',
    'grip-vertical': 'grip-vertical',
    'funnel': 'funnel', // a filter; lucide renamed `filter` to `funnel`
    'star': 'star', // the saved views, beside the switcher that draws them
  },
  'Navigation — wave 2': {
    'chevron-up': 'chevron-up',
    'chevron-down': 'chevron-down',
    'chevron-left': 'chevron-left',
    'chevron-right': 'chevron-right',
    'chevrons-up-down': 'chevrons-up-down',
    'arrow-left': 'arrow-left',
    'arrow-right': 'arrow-right',
    'external-link': 'external-link',
    'menu': 'menu',
    'panel-left': 'panel-left',
    'panel-right': 'panel-right',
    'maximize-2': 'maximize-2',
    'minimize-2': 'minimize-2', // leave Focus, where maximize-2 entered it
    'scan': 'scan', // fit what the canvas holds in the view
  },
  'State and feedback': {
    'circle-check': 'circle-check',
    'circle-alert': 'circle-exclamation-point',
    'triangle-alert': 'triangle-exclamation-point',
    'info': 'info',
    'circle-help': 'circle-question-mark',
    'loader-circle': 'loader-circle',
    'ban': 'ban',
    'eye': 'eye',
    'eye-off': 'eye-off',
    'sun': 'sun',
    'moon': 'moon',
    // The three faces of the website's colour-mode control, which is one glyph showing the mode it
    // is in. `sun-moon` is the third state rather than a screen: "follow the device" is neither
    // light nor dark, and a control that reused one of the other two would lie in half its states
    // (ADR-0043). It is also the only one of the three that says *why* - a crescent inside a
    // sun's rays is "whichever of these the system asks for".
    //
    // `moon-star` rather than `moon` for the dark face, and `sun` keeps its eight separate rays:
    // both are chosen for their parts. The website animates the rays and the star individually on
    // a change of mode, which a single-path glyph cannot do. `moon` stays declared because
    // `moon-star` is not its replacement anywhere else.
    'sun-moon': 'sun-moon',
    'moon-star': 'moon-star',
  },
  'Domain nouns Lucide already says well': {
    'calendar': 'calendar', // a due date
    'clock': 'clock', // a time, and the history
    'bell': 'bell', // a reminder
    'user': 'user', // an assignee
    'users': 'users', // members
    'user-check': 'user-check', // an assignment
    'paperclip': 'paperclip', // an attachment
    'message-square': 'message-square', // a comment
    'tag': 'tag', // a label
    'image': 'image', // a cover
    'file-text': 'file-text', // a note
    'repeat': 'repeat', // a recurrence rule
    'hub': 'gallery-vertical-end', // a hub: a card with the shelves of what it holds behind it
  },
  'Offline operation': {
    // What SyncStatus says in a shape beside its word (rule 3): the copy is in step with the
    // server, the server cannot be reached, a change waits to be sent, a change was refused.
    'cloud-check': 'cloud-check', // synchronised
    'cloud-off': 'cloud-off', // offline - the server cannot be reached
    'cloud-upload': 'cloud-upload', // changes waiting to be pushed
  },
  'The rule flow': {
    // The cards of the rule editor, each with a shape beside its word (rule 3): what starts a
    // rule, the six ways; and the three flow kinds the engine owns.
    'zap': 'zap', // an event
    'hand': 'hand', // somebody starts it
    'inbox': 'inbox', // an arrival in the jumble
    'mic': 'mic', // a voice assistant: the place it is set up
    'globe': 'globe', // a webhook, an outbound call
    'mail': 'mail', // an e-mail
    'play': 'play', // the probe, and starting a manual rule
    'pause': 'pause', // WAIT
    'git-branch': 'git-branch', // BRANCH
    'square': 'square', // STOP - a terminus
    'shield': 'shield', // the account a rule runs as
    'fold-vertical': 'arrows-to-axis-dashed-horizontal', // a branch folded to one line, and unfolded
  },
  'The rule flow, its building blocks': {
    // A building block carries its icon (design-system.md §12): one per action kind the palette and the
    // + menu know, chosen in apps/webapp's words.ts; the group's icon stands in for the rest.
    'calendar-x': 'calendar-x', // clear the due date
    'rotate-ccw': 'rotate-ccw', // reopen
    'arrow-right-left': 'arrow-right-left', // move
    'user-plus': 'user-plus', // add a member, assign
    'user-minus': 'user-minus', // remove a member, unassign
    'columns-3': 'columns-3', // a bucket
    'folder-plus': 'folder-plus', // a hub or collection
    'folder': 'folder', // a folder in a file store
    'layout-template': 'layout-template', // a template
    'skip-forward': 'skip-forward', // skip an occurrence
    'sliders-horizontal': 'sliders-horizontal', // a custom field
    'circle-x': 'circle-x', // dismiss an inbox entry
    'square-check': 'square-check', // complete
    'send': 'send', // deliver to a webhook
  },
  'The administration section': {
    // Three marks the section's five groups asked for and the set did not have. The
    // rest of its rows took marks that were already here; these three name concepts the product
    // repeats, which is what earns a place in this list.
    'key': 'key', // a credential: a service account, its tokens, a person's own tokens
    'gauge': 'gauge', // a load against a limit: the quotas screen, and what the health report reads
    'file-user': 'file-user', // a person's request about their own data: access, erasure, objection, export
  },
  'The installation section': {
    // One mark the level above the workspaces asked for and the set did not have. The keyring is
    // the concept a lock names, and it is the one screen of that section that reads without
    // turning anything: `shield` was taken by the operator register, and two sections' rows must
    // not share a glyph where they sit in one column.
    'lock': 'lock',
    // A ladder the workspace has not locked (scene #s4) and the locked bar's Unlock (W-10): the lock's own glyph, open.
    'lock-open': 'lock-open',
  },
  'A hub or collection of its own': {
    // The symbols a person chooses for a hub or a collection (UC-WRK-33): areas of a life and of
    // work, each a noun a person would name the place by. A level never takes one of these - the
    // marks of the two container types stay the default for a place nobody chose for.
    'house': 'house',
    'briefcase': 'briefcase',
    'heart': 'heart',
    'book-open': 'book-open',
    'graduation-cap': 'graduation-cap',
    'dumbbell': 'dumbbell',
    'stethoscope': 'stethoscope',
    'plane': 'plane',
    'bike': 'person-cycling', // lucide renamed `bike`; the product's name is a stored look value
    'shopping-cart': 'shopping-cart',
    'wallet': 'wallet',
    'wrench': 'wrench',
    'hammer': 'hammer',
    'code': 'code',
    'lightbulb': 'lightbulb',
    'rocket': 'rocket',
    'flag': 'flag',
    'music': 'eighth-notes',
    'camera': 'camera',
    'palette': 'palette',
    'leaf': 'leaf',
    'paw-print': 'paw-print',
    'utensils': 'utensils',
    'gift': 'gift',
  },
  'Staying current': {
    // The installed apps' offer of a newer release: its download, on Android and for the `.deb`
    // (UC-SYN-07 checks 5 and 6).
    'download': 'download',
  },
  'The AI treatment': {
    // The one mark a proposal carries beside its heading. Rule 3: the surface and the border say
    // "not the reader's own" by colour, and this says it in a shape. Not a logo, not a badge -
    // voice-and-tone.md §7.2 - and it takes the text's colour like every other glyph.
    'sparkles': 'sparkles',
  },
  'The sidebar': {
    // *Change position…*: a place moved up or down among its siblings. The hub quick switch keeps
    // `chevrons-up-down`, and no two actions of the sidebar share a mark (the navigation concept).
    'arrow-up-down': 'arrow-up-down',
  },
  'The work surface': {
    // A priority's glyph beside its word (the queue's mockup): up for high and critical, down for
    // low; the middle takes `minus`.
    'arrow-up': 'arrow-up',
    'arrow-down': 'arrow-down',
    // The composer's formatting bar (ET-5) and its mention.
    'bold': 'letter-b',
    'italic': 'italic',
    'strikethrough': 'strikethrough',
    'quote': 'quote',
    'list-checks': 'list-checks',
    'layout-grid': 'layout-grid',
    'file-spreadsheet': 'file-spreadsheet',
    // A board's export formats (scene export): a picture's file and a document's plain page.
    'file-image': 'file-image',
    'file': 'file',
    'file-archive': 'file-archive',
    'list': 'list',
    'at-sign': 'at-sign',
    // *All deadlines as a table* (ET-6).
    'table': 'table',
    // *Everything as a tree*, a view's Show (scene #s5).
    'tree': 'list-tree',
    // A timeline among the layouts a view is added in (scene #s10c).
    'gantt': 'chart-no-axes-gantt',
  },
  'The products': {
    // A product's one mark (scene #s10g), the same on its catalogue card, its sidebar row and its
    // home: Posts, the Service desk, Assets, the Wiki and Agents. The others take a mark declared above.
    'megaphone': 'megaphone',
    'headset': 'headset',
    'box': 'box',
    'book': 'book',
    'bot': 'bot',
  },
  'The whiteboard': {
    // The dock's tools and the selection bar (work surface W-2, W-4): a tool bar of icon buttons
    // reads only where each tool has a glyph of its own, so no two tools share one.
    'eraser': 'eraser',
    'frame': 'frame',
    'map': 'map',
    'mouse-pointer-2': 'mouse-pointer-2',
    'move-up-right': 'move-up-right',
    'redo-2': 'redo-2',
    'rotate-ccw-clock': 'rotate-ccw-clock',
    'shapes': 'shapes',
    'sticky-note': 'sticky-note',
    'timer': 'timer',
    'type': 'type',
    'undo-2': 'undo-2',
    'vote': 'vote',
    'highlighter': 'highlighter', // the marker
    'message-circle': 'message-circle', // a comment at a place
    'align-start-vertical': 'align-start-vertical', // align the chosen notes
    'group': 'group', // group the chosen
    'layers': 'layers', // bring to the front
    'a-large-small': 'a-large-small', // the bar's text size (scene select)
    'rotate-cw': 'rotate-cw', // HandleSet's turn (scene select)
    'align-center-vertical': 'align-center-vertical', // align the chosen to their centres (scene arrange)
    'align-end-vertical': 'align-end-vertical', // align the chosen to their end
    'align-start-horizontal': 'align-start-horizontal', // align the chosen to their top
    'align-center-horizontal': 'align-center-horizontal', // align the chosen to their middles
    'align-end-horizontal': 'align-end-horizontal', // align the chosen to their bottom
    'align-horizontal-distribute-center': 'align-horizontal-distribute-center', // distribute the chosen across
    'align-vertical-distribute-center': 'align-vertical-distribute-center', // distribute the chosen down
    // A text's alignment, its numbered list and the emoji of its editing field (scene text).
    'text-align-start': 'text-align-start',
    'text-align-center': 'text-align-center',
    'text-align-end': 'text-align-end',
    // A line's look, a connector's route and its label on the selection bar (scenes select, connect).
    'pen-line': 'pen-line',
    'spline': 'spline',
    'corner-down-right': 'corner-down-right', // a connector's angled route in its object's menu
    'captions': 'captions',
    'list-ordered': 'list-ordered',
    smile: 'face-slightly-smiling',
    // Presenting a board and bringing everyone to the caller (scenes board, session, present).
    'presentation': 'presentation',
    'locate-fixed': 'locate-fixed',
    // The timer's sound turned off on this device, beside `bell` while it is on (scene session).
    'bell-off': 'bell-off',
  },
};

/**
 * The icons that point the way the text runs, and so turn round with it (i18n-l10n.md §6
 * line 6). An arrow that means "forward" points the other way in Arabic; a clock, a check and a
 * calendar do not. The mark is here rather than on the call site because the call site does not
 * know the direction and should not have to: `Icon` reads this set and flips the glyph under
 * `:dir(rtl)`. Every name has to be in DECLARED, which `render` checks.
 */
export const MIRRORED = [
  'arrow-left',
  'arrow-right',
  'chevron-left',
  'chevron-right',
  'external-link', // an arrow leaving the box, towards the end of the line
  'log-out', // an arrow leaving the frame, the same way
  'panel-left', // the panel sits at the start of the line, which is the end in Arabic
  'panel-right', // and this one at the end, which is the start in Arabic
];

const SOURCE = path.join(packageRoot, 'node_modules', 'lucide-static', 'icon-nodes.json');
const DESTINATION = path.join(packageRoot, 'src', 'icons', 'base.ts');

/**
 * Only `class`. It is tempting to strip `width` and `height` here too, on the grounds that the
 * wrapper sets them - and it costs the set every `rect`, because on a child element those two are
 * geometry rather than a size. The wrapper's own attributes are on the `<svg>` tag, which
 * icon-nodes.json does not contain, so there is nothing else to remove.
 */
const WRAPPER_ATTRIBUTES = new Set(['class']);

/**
 * No attribute may name a colour. `currentColor` is the whole contract - an icon takes the colour
 * of the text it sits in - and rule 15 says a colour lives in tokens.json and nowhere else. An
 * upstream icon that shipped a literal hex fill would slip past `lint-no-literals`, which does not
 * read generated output, so it is caught at the source instead. `currentColor` is not a colour in
 * this sense - it is the contract.
 */
const COLOUR = /#[0-9a-fA-F]{3,8}\b|\b(?:rgba?|hsla?)\(/;

/**
 * render builds the file and returns it without writing. Split from `generate` so the test can
 * compare the committed output against a fresh render - the check `LabelTokens.go` gets from
 * `make generate` producing no diff, which the icons would otherwise not have.
 */
export function render() {
  if (!fs.existsSync(SOURCE)) {
    throw new Error(
      `${path.relative(packageRoot, SOURCE)} is missing - run \`pnpm install\` in the workspace. ` +
        'The generated src/icons/base.ts is committed, so this is only needed to change the set.',
    );
  }
  const nodes = JSON.parse(fs.readFileSync(SOURCE, 'utf8'));

  const declared = new Set(Object.values(DECLARED).flatMap((names) => Object.keys(names)));
  for (const name of MIRRORED) {
    if (!declared.has(name)) throw new Error(`"${name}" is in MIRRORED but not in DECLARED - build/icons.js`);
  }

  const lines = [];
  let icons = 0;
  let bytes = 0;

  for (const [group, names] of Object.entries(DECLARED)) {
    lines.push(`\n  // ${group}`);
    for (const [name, source] of Object.entries(names).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))) {
      const icon = nodes[source];
      // Loudly, not silently: a name Lucide dropped in an upgrade has to stop the build, or the
      // glyph quietly disappears from a control that had one yesterday.
      if (!icon) throw new Error(`lucide has no icon called "${source}" (ours: "${name}") - check its source name in build/icons.js`);

      const cleaned = icon.map(([tag, attributes]) => {
        const kept = Object.entries(attributes).filter(([key]) => !WRAPPER_ATTRIBUTES.has(key));
        for (const [key, value] of kept) {
          if (COLOUR.test(String(value))) {
            throw new Error(`lucide's "${source}" (ours: "${name}") carries a colour in ${key}="${value}" - see rule 15`);
          }
        }
        return [tag, Object.fromEntries(kept)];
      });
      const serialised = JSON.stringify(cleaned);
      bytes += serialised.length;
      icons += 1;
      lines.push(`  '${name}': ${serialised},`);
    }
  }

  const version = JSON.parse(
    fs.readFileSync(path.join(packageRoot, 'node_modules', 'lucide-static', 'package.json'), 'utf8'),
  ).version;

  const file = `// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The declared subset of Lucide, as icon nodes.
 *
 * Generated from lucide-static@${version} by build/icons.js - DO NOT EDIT.
 * Run \`make icons\` after changing the list there. Lucide is ISC; the notice is in
 * THIRD-PARTY-LICENSES.md (ADR-0041).
 *
 * ${icons} icons, ${bytes} bytes of node data.
 */

import type { IconNode } from './node.ts';

export const BASE_ICONS = {${lines.join('\n')}
} as const satisfies Record<string, readonly IconNode[]>;

/** The base icons that turn round with the writing direction (build/icons.js MIRRORED). */
export const BASE_MIRRORED = [${[...MIRRORED].sort().map((name) => `'${name}'`).join(', ')}] as const satisfies readonly (keyof typeof BASE_ICONS)[];
`;

  return { file, icons, bytes, version };
}

export function generate() {
  const result = render();
  fs.mkdirSync(path.dirname(DESTINATION), { recursive: true });
  fs.writeFileSync(DESTINATION, result.file);
  return result;
}

/** Where the generated file lives, for the test that checks it is in step. */
export const OUTPUT = DESTINATION;

/** Whether the source is installed. It is a devDependency, so a consumer's checkout has no it. */
export const sourceAvailable = () => fs.existsSync(SOURCE);

// Only when run, never when imported: the test reads DECLARED to check the committed output is in
// step, and a test that regenerated the file as a side effect of importing it would always pass.
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const result = generate();
  console.log(
    `icons\n✔︎ src/icons/base.ts (${result.icons} icons from lucide-static@${result.version}, ` +
      `${result.bytes} bytes of node data)`,
  );
}
