<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The two choices of a hub's or a collection's look (UC-WRK-33): one of the ten label colours and
  // one symbol from the set on offer, each with "none" first. The same fields wherever a place is
  // made or changed, so the two never offer different things.
  //
  // Two radio groups of `Swatch`es: what a reader chooses between is the tiles themselves - a
  // colour's round swatch, a symbol's square (the create-hub draft), each named in words (rule 3),
  // the chosen one ringed, "none" dashed.
  // The tiles do not preview the pair: the caller does, with the place's mark - beside the name on
  // the create-hub page and in a place's *General*, at the closed row's end in *Create collection*.

  import { labelTokens, type LabelToken } from '@hubtask/design-system';
  import { Icon, Swatch } from '@hubtask/design-system/components';

  import { t } from '../i18n/i18n.svelte.ts';
  import { SYMBOLS, type PlaceSymbol } from './look.ts';

  interface Props {
    symbol: PlaceSymbol | undefined;
    colour: LabelToken | undefined;
  }

  let { symbol = $bindable(), colour = $bindable() }: Props = $props();

  const id = $props.id();

  // A group cannot hold `undefined` beside strings, so "none" is the empty string in the group and
  // `undefined` outside it. The choice arrives as the radios' change, which bubbles to the row.
  let colourChoice = $derived<string>(colour ?? '');
  let symbolChoice = $derived<string>(symbol ?? '');
</script>

<div class="look">
  <fieldset class="choices">
    <legend>{t('app.workspace.colour')}</legend>
    <div class="options" onchange={(event) => { const token = (event.target as HTMLInputElement).value; colour = token === '' ? undefined : (token as LabelToken); }}>
      {#each ['', ...labelTokens] as token (token)}
        <Swatch
          name="{id}-colour"
          value={token}
          group={colourChoice}
          label={token === '' ? t('app.look.colour_none') : t(`app.colour.${token}`)}
          isNone={token === ''}
          {...(token === '' ? {} : { token: token as LabelToken })}
        >{#if token === ''}<Icon name="ban" size="sm" />{/if}</Swatch>
      {/each}
    </div>
  </fieldset>

  <fieldset class="choices">
    <legend>{t('app.look.symbol')}</legend>
    <div class="options symbols" onchange={(event) => { const each = (event.target as HTMLInputElement).value; symbol = each === '' ? undefined : (each as PlaceSymbol); }}>
      {#each ['', ...SYMBOLS] as each (each)}
        <Swatch
          name="{id}-symbol"
          value={each}
          group={symbolChoice}
          label={each === '' ? t('app.look.symbol_none') : t(`app.symbol.${each}`)}
          shape="square"
          isNone={each === ''}
        ><Icon name={each === '' ? 'ban' : (each as PlaceSymbol)} size="sm" /></Swatch>
      {/each}
    </div>
  </fieldset>
</div>

<style>
  /* The two rows stand apart as two fields of a form do, so a ring never meets the next legend. */
  .look { display: grid; gap: var(--sp-200); min-inline-size: 0; }

  .choices { min-inline-size: 0; margin: 0; padding: 0; border: 0; }

  .choices legend {
    padding: 0;
    color: var(--text-secondary);
    font-size: var(--fs-090);
    font-weight: var(--fw-medium);
  }

  /* Further apart than a focus ring reaches (its width and offset), so no ring touches a neighbour. */
  .options { display: flex; flex-wrap: wrap; gap: var(--sp-100); margin-block-start: var(--sp-050); }

  .symbols :global(svg) { inline-size: var(--fs-200); block-size: var(--fs-200); }
</style>
