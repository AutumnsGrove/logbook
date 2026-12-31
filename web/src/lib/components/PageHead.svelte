<script lang="ts">
  import type { Snippet } from 'svelte';

  // The kicker and the two-weight headline every page opens with.
  let {
    kicker,
    lead,
    tail,
    sub,
    actions,
  }: { kicker?: string; lead: string; tail?: string; sub?: string; actions?: Snippet } = $props();
</script>

<div class="head">
  <div class="grow">
    {#if kicker}<div class="kicker">{kicker}</div>{/if}
    <h1 class="headline">
      {lead}
      {#if tail}<span>{tail}</span>{/if}
    </h1>
    {#if sub}<p class="sub">{sub}</p>{/if}
  </div>
  {#if actions}<div class="actions desktop-only">{@render actions()}</div>{/if}
</div>

<style>
  .head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 16px;
  }
  h1 {
    margin-top: 3px;
  }
  .sub {
    margin-top: 6px;
  }
</style>
