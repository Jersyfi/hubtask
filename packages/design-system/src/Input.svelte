<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One line of text, with the label, hint and error a field owes it.

  import type { HTMLInputAttributes } from 'svelte/elements';

  import Field from './_Field.svelte';
  import Icon from './Icon.svelte';
  import IconButton from './IconButton.svelte';
  import type { IconName } from './icons/index.ts';
  import type { ControlSize, Disableable } from './control.ts';

  interface Props extends Omit<HTMLInputAttributes, 'disabled' | 'size'>, Disableable {
    label: string;
    /** Kept for assistive technology and hidden from sight, where a column head already names it. */
    isLabelHidden?: boolean;
    hint?: string;
    /** More about it on demand, behind an ⓘ beside the label (`HelpTip`): the why, not the how. */
    more?: string;
    error?: string;
    isRequired?: boolean;
    size?: ControlSize;
    /** An icon inside the control, at the start. A search field's magnifier, a date's calendar. */
    icon?: IconName;
    value?: string;
    /** Ids of anything else that describes the control, appended to the field's own. */
    describedBy?: string;
    /** Marks it wrong where what says why is rendered by the caller, not by the field. */
    isInvalid?: boolean;
    /**
     * Lets a password be read back, and what the two states of that control are called.
     *
     * WCAG 2.2 SC 3.3.8 asks that authentication does not become a memory test; a password that
     * can be read is also a password that can be typed once instead of twice, which is why this
     * is what replaces a "repeat it" field. An `IconButton`, because the eye is the convention
     * and the name carries the meaning for anybody who does not see it. It changes what is
     * painted and never the value.
     */
    revealLabel?: string;
    hideLabel?: string;
    /**
     * The face the value is drawn in. `code` for a value a machine reads as typed - a host, a
     * short name - in the mono face, as the screens that show it elsewhere draw it.
     */
    face?: 'text' | 'code';
    /**
     * Fixed text after the value, inside the control: what the value becomes part of, such as the
     * host a short name is put in front of. Drawn, never typed, and not part of the value.
     */
    suffix?: string;
  }

  let {
    label,
    isLabelHidden = false,
    hint,
    more,
    error,
    disabledReason,
    isRequired = false,
    size = 'md',
    icon,
    value = $bindable(''),
    type = 'text',
    describedBy,
    isInvalid = false,
    revealLabel,
    hideLabel,
    face = 'text',
    suffix,
    class: extra, ...rest
  }: Props = $props();

  let isRevealed = $state(false);
  // Only where the caller named both states, and only for the one type that has something to
  // reveal. A text field with an eye would be a control that does nothing.
  const mayReveal = $derived(type === 'password' && revealLabel !== undefined && hideLabel !== undefined);
  const shownType = $derived(mayReveal && isRevealed ? 'text' : type);

  // An unavailable field stays focusable by keyboard and readable: `aria-disabled` rather than the
  // native attribute, and the guard refuses the rest (reason.ts) - a press, which shows the reason
  // instead of opening a keyboard, and every edit. Not `readonly`: WebKit draws a read-only field
  // narrower than an editable one, and the field would change its width with its reason. A range,
  // a colour or a file changes on keys of its own, so there every key but leaving is refused.
  const unavailable = $derived(disabledReason !== undefined);
  const hasKeysOfItsOwn = $derived(['range', 'color', 'file'].includes(type ?? 'text'));
  const guardOptions = $derived({ isPressRefused: true, isEditRefused: true, isEveryKeyRefused: hasKeysOfItsOwn });
</script>

<Field {label} {isLabelHidden} {hint} {more} {error} {disabledReason} {guardOptions} {isRequired} {describedBy} {isInvalid}>
  {#snippet children({ id, describedBy, invalid })}
    <div class="shell" data-size={size} data-invalid={invalid ? '' : undefined}>
      {#if icon}
        <Icon name={icon} size="sm" />
      {/if}
      <input
        {id}
        type={shownType}
        class={['input', extra]}
        data-face={face}
        bind:value
        {...rest}
        aria-disabled={unavailable ? 'true' : undefined}
        required={isRequired && !unavailable}
        aria-invalid={invalid ? 'true' : undefined}
        aria-describedby={describedBy}
      />
      {#if suffix}
        <span class="suffix" aria-hidden="true">{suffix}</span>
      {/if}
      {#if mayReveal}
        <span class="reveal">
          <IconButton
            icon={isRevealed ? 'eye-off' : 'eye'}
            label={isRevealed ? (hideLabel ?? '') : (revealLabel ?? '')}
            size="sm"
            aria-pressed={isRevealed ? 'true' : 'false'}
            onclick={() => (isRevealed = !isRevealed)}
          />
        </span>
      {/if}
    </div>
  {/snippet}
</Field>

<style>
  .shell {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    color: var(--text-subtle);
  }

  .shell[data-size='md'] { padding-inline: var(--sp-150); min-height: var(--density-control-md-min); }
  .shell[data-size='sm'] { padding-inline: var(--sp-100); min-height: var(--density-control-sm-min); }

  /* The button sits inside the shell and therefore inside the focus ring; the shell gives back
     the padding it would otherwise add twice at that end. */
  .shell:has(.reveal) { padding-inline-end: var(--sp-025); }
  .reveal { display: flex; }

  /* Focused, the field's own border takes the focus colour and doubles inward (design-system.md
     §10): the edge the person sees is the field's, not a second ring a gap outside it. The
     transparent outline draws nothing - until forced colours paint it, where border and shadow
     no longer tell focus apart. */
  .shell:has(.input:focus-visible) {
    outline: var(--bw-ring) solid transparent;
    outline-offset: calc(-1 * var(--bw-ring));
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  .shell[data-invalid] { border-color: var(--status-danger-border); border-width: var(--bw-thick); background: var(--status-danger-surface); }

  .shell:has(.input[aria-disabled='true']) {
    background: var(--bg-surface-sunken);
    border-color: var(--border-subtle);
    cursor: not-allowed;
  }

  /* The field fills the shell's height, so a press anywhere on the shell lands in it: at the
     spacious density the shell is a thumb's target while the text box alone is not. */
  .input {
    flex: 1;
    align-self: stretch;
    min-width: 0;
    border: 0;
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    text-align: start;
  }

  .input[data-face='code'] { font-family: var(--font-mono); }
  .suffix { font-family: var(--font-mono); font-size: var(--fs-075); color: var(--text-subtle); white-space: nowrap; }

  /* Per size, because the shell's minimum is only true if the field inside it fits within one.
     A flat step here made a small field taller than the minimum it declared. */
  .shell[data-size='md'] .input { padding-block: var(--density-control-md-block); }
  .shell[data-size='sm'] .input { padding-block: var(--density-control-sm-block); font-size: var(--fs-075); }

  .input:focus { outline: none; }
  .input::placeholder { color: var(--text-subtle); }
  .input[aria-disabled='true'] { color: var(--text-subtle); cursor: not-allowed; }
</style>
