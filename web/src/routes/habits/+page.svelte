<script lang="ts">
  import { app } from '../../lib/store.svelte';
  import HabitRow from '../../lib/components/HabitRow.svelte';
  import KindSwitch from '../../lib/components/KindSwitch.svelte';
  import PageHead from '../../lib/components/PageHead.svelte';
  import TopBar from '../../lib/components/TopBar.svelte';
</script>

<svelte:head><title>Habits · Logbook</title></svelte:head>

<div class="page narrow">
  <TopBar add="habit" />
  <PageHead kicker="Habits" lead="This" tail="week">
    {#snippet actions()}
      <button type="button" class="primary" onclick={() => (app.adding = 'habit')}>
        Add a habit
      </button>
    {/snippet}
  </PageHead>
  <KindSwitch />
  <span class="pill green">Times per week, not streaks</span>

  {#if !app.loaded}
    <p class="empty">Loading.</p>
  {:else}
    {#each app.habits as habit (habit.id)}
      <div class="card"><HabitRow {habit} week /></div>
    {:else}
      <p class="empty">No habits yet.</p>
    {/each}
  {/if}
</div>

<style>
  .pill {
    align-self: flex-start;
  }
</style>
