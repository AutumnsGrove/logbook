<script lang="ts">
  import { app } from '../../lib/store.svelte';
  import KindSwitch from '../../lib/components/KindSwitch.svelte';
  import LastCard from '../../lib/components/LastCard.svelte';
  import PageHead from '../../lib/components/PageHead.svelte';
  import TopBar from '../../lib/components/TopBar.svelte';
</script>

<svelte:head><title>Last done · Logbook</title></svelte:head>

<div class="page narrow">
  <TopBar add="last" />
  <PageHead kicker="Last done" lead="Last" tail="done">
    {#snippet actions()}
      <button type="button" class="primary" onclick={() => (app.adding = 'last')}>Add one</button>
    {/snippet}
  </PageHead>
  <KindSwitch />

  {#if !app.loaded}
    <p class="empty">Loading.</p>
  {:else}
    {#each app.lastDones as item (item.id)}
      <LastCard {item} />
    {:else}
      <p class="empty">Nothing here yet.</p>
    {/each}
  {/if}
</div>
