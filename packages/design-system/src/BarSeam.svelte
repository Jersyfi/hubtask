<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The hairline between two groups of a raised strip (`FloatingBar`, `CanvasIsland`, `Dock`): it
  // is drawn, never pressed, so a thumb's target rule leaves it a hairline at every width.
</script>

<span class="bar-seam" aria-hidden="true" data-bar-seam></span>

<style>
  .bar-seam {
    align-self: stretch;
    flex: none;
    inline-size: var(--bw-hairline);
    margin: var(--sp-050);
    background: var(--border-subtle);
  }
</style>
