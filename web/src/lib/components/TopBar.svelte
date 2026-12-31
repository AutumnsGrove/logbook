<script lang="ts">
  import { resolve } from '$app/paths';
  import { Plus, Settings } from '@lucide/svelte';
  import type { Snippet } from 'svelte';
  import { app, type Kind } from '../store.svelte';
  import Brand from './Brand.svelte';

  // The phone's header. On a computer the rail carries the brand and settings.
  let { add, extra }: { add?: Kind; extra?: Snippet } = $props();
</script>

<header class="toprow phone-only">
  <Brand />
  <div class="inline">
    {@render extra?.()}
    <a class="iconbtn" href={resolve('/settings')} aria-label="Settings"><Settings size={20} /></a>
    {#if add}
      <button
        type="button"
        class="iconbtn solid"
        aria-label="Add"
        onclick={() => (app.adding = add)}
      >
        <Plus size={20} />
      </button>
    {/if}
  </div>
</header>
