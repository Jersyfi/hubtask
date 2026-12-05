<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A state, in one component for every vocabulary (work-surface concept §5): a status and its
  // category, a deadline, a goal, a configuration item's health, an agent, a rule, a release, the
  // device's sync. The word is the caller's; the tone and glyph come from `lozenge.ts`, so a state
  // has one tone wherever it stands. Its form says where it stands (design-system.md §4, wave 7):
  // the edged lozenge with its glyph, the round form of a group's head with a dot in the glyph's
  // place, or the tag of what a setting stands under, in mono capitals. A sibling of `Badge`, which stays the system's own vocabulary about itself; this one is
  // the vocabulary of the work.
  import Icon from './Icon.svelte';
  import type { IconName } from './icons/index.ts';
  import { lozengeLook, type LozengeTone, type LozengeVocabulary } from './lozenge.ts';

  interface Props {
    /** The state's word, resolved: *In progress*, *At risk*. */
    label: string;
    /** The vocabulary and the state in it; together they choose tone and glyph. */
    vocabulary?: LozengeVocabulary;
    state?: string;
    /** A tone of the caller's own, for a status whose category the caller resolved. */
    tone?: LozengeTone;
    /** A glyph that overrides the vocabulary's: an entry type's own mark. */
    icon?: IconName;
    /** `bold` for the one state on a screen that must be seen first. */
    emphasis?: 'subtle' | 'bold';
    /**
     * `sm` in a row or a chip line; `mark` beside a `StateMark`, at the mark's height - the state
     * control's chip in a row and on a card; `md` stands on its own - in an object's head, the
     * status button's shape.
     */
    size?: 'sm' | 'mark' | 'md';
    /** Whether it is the face of a control that opens the choices: a chevron after the word, inside its edge. */
    hasChevron?: boolean;
    /**
     * `round` is a group's head: a pill with a dot of the tone before the word, in place of the
     * glyph, as the scenes draw a parent's status above its children (GroupHead). `tag` is a mark
     * of what a setting or a product stands under - locked, not allowed, the standard set, what it
     * adds: mono capitals on the tone's surface, only the caller's `icon` before them.
     */
    shape?: 'square' | 'round' | 'tag';
  }

  const { label, vocabulary, state, tone, icon, emphasis = 'subtle', size = 'sm', hasChevron = false, shape = 'square' }: Props = $props();

  const look = $derived(vocabulary && state !== undefined ? lozengeLook(vocabulary, state) : undefined);
  const drawnTone = $derived<LozengeTone>(tone ?? look?.tone ?? 'neutral');
  const mark = $derived<IconName | undefined>(shape === 'tag' ? icon : (icon ?? look?.icon));
</script>

<span class="lozenge" data-tone={drawnTone} data-emphasis={emphasis} data-size={size} data-shape={shape}>
  {#if shape === 'round'}<span class="dot" aria-hidden="true"></span>{:else if mark}<Icon name={mark} size="sm" />{/if}
  <span class="word">{label}</span>
  {#if hasChevron}<span class="chevron" aria-hidden="true"><Icon name="chevron-down" size="sm" /></span>{/if}
</span>

<style>
  .lozenge {
    --lozenge-surface: var(--status-neutral-surface);
    --lozenge-border: var(--status-neutral-border);
    --lozenge-text: var(--status-neutral-text);
    --lozenge-accent: var(--status-neutral-accent);
    display: inline-flex;
    align-items: center;
    gap: var(--sp-050);
    max-inline-size: 100%;
    padding: var(--bw-hairline) calc(var(--sp-050) + var(--sp-025));
    border: var(--bw-hairline) solid var(--lozenge-border);
    border-radius: var(--r-sm);
    background: var(--lozenge-surface);
    color: var(--lozenge-text);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
    line-height: var(--lh-snug);
    white-space: nowrap;
    vertical-align: middle;
  }

  .lozenge :global(.icon) {
    inline-size: var(--fs-075);
    block-size: var(--fs-075);
    flex: none;
  }

  .word { overflow: hidden; text-overflow: ellipsis; }

  .chevron { display: inline-flex; flex: none; }

  /* Beside the round mark the chip is the mark's height, so the two read as one control (§4 StateMark). */
  .lozenge[data-size='mark'] {
    box-sizing: border-box;
    min-block-size: calc(var(--sp-250) + var(--sp-025));
    padding: 0 var(--sp-100);
  }

  /* The status button's shape and height (`StatusButton`), read only: a head's status that is not changed there. */
  .lozenge[data-size='md'] {
    /* Measured as the button's border box: content-box drew it a padding taller beside it (H-2). */
    box-sizing: border-box;
    min-block-size: var(--density-control-sm-min);
    padding: var(--sp-050) var(--sp-150);
    border-radius: var(--r-md);
    font-size: var(--fs-090);
  }

  .lozenge[data-size='md'] :global(.icon) {
    inline-size: var(--fs-090);
    block-size: var(--fs-090);
  }

  .lozenge[data-tone='info'] {
    --lozenge-surface: var(--status-info-surface);
    --lozenge-border: var(--status-info-border);
    --lozenge-text: var(--status-info-text);
    --lozenge-accent: var(--status-info-accent);
  }

  .lozenge[data-tone='success'] {
    --lozenge-surface: var(--status-success-surface);
    --lozenge-border: var(--status-success-border);
    --lozenge-text: var(--status-success-text);
    --lozenge-accent: var(--status-success-accent);
  }

  .lozenge[data-tone='warning'] {
    --lozenge-surface: var(--status-warning-surface);
    --lozenge-border: var(--status-warning-border);
    --lozenge-text: var(--status-warning-text);
    --lozenge-accent: var(--status-warning-accent);
  }

  .lozenge[data-tone='danger'] {
    --lozenge-surface: var(--status-danger-surface);
    --lozenge-border: var(--status-danger-border);
    --lozenge-text: var(--status-danger-text);
    --lozenge-accent: var(--status-danger-accent);
  }

  /* The reader's own work (*Mine*): the brand's tint, no status meaning, so no border either. */
  .lozenge[data-tone='brand'] {
    --lozenge-surface: var(--accent-primary-subtle);
    --lozenge-border: var(--accent-primary-subtle);
    --lozenge-text: var(--text-brand);
    --lozenge-accent: var(--accent-primary);
  }

  /* The round form: no edge, the word a step lighter, a dot of the word's colour where the glyph
     stands - the word still says the state, so colour is never alone (rule 3). */
  .lozenge[data-shape='round'] {
    gap: var(--sp-050);
    padding: 0 var(--sp-100);
    border-color: transparent;
    border-radius: var(--r-full);
    font-weight: var(--fw-medium);
    line-height: var(--sp-250);
  }

  /* The tag form (#s4, #s10e, #s10f, #s10h): mono capitals on the tone's surface, no edge, square
     corners; the word keeps its case for a reader, only its drawing is capitals. */
  .lozenge[data-shape='tag'] {
    gap: var(--sp-050);
    padding: 0 calc(var(--sp-050) + var(--sp-025));
    border-color: transparent;
    border-radius: var(--r-xs);
    font-family: var(--font-mono);
    font-size: var(--fs-065);
    font-weight: var(--fw-medium);
    line-height: var(--sp-200);
    /* design-system-lint-ignore: tracking in em follows the type step it spaces, as DataTable's head */
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .lozenge[data-shape='tag'] :global(.icon) {
    inline-size: var(--fs-065);
    block-size: var(--fs-065);
  }

  .dot {
    flex: none;
    inline-size: calc(var(--sp-050) + var(--sp-025));
    block-size: calc(var(--sp-050) + var(--sp-025));
    border-radius: var(--r-full);
    background: currentColor;
  }

  .lozenge[data-emphasis='bold'] {
    background: var(--lozenge-accent);
    border-color: var(--lozenge-accent);
    color: var(--text-inverse);
  }
</style>
