<script lang="ts">
  import { Check } from '@lucide/svelte';
  import { app } from '../../lib/store.svelte';
  import { groupTodos } from '../../lib/view';
  import KindSwitch from '../../lib/components/KindSwitch.svelte';
  import PageHead from '../../lib/components/PageHead.svelte';
  import TodoRow from '../../lib/components/TodoRow.svelte';
  import TopBar from '../../lib/components/TopBar.svelte';

  const groups = $derived(groupTodos(app.todos, app.today));
</script>

<svelte:head><title>To-dos · Logbook</title></svelte:head>

<div class="page narrow">
  <TopBar add="todo" />
  <PageHead kicker="To-dos" lead={String(groups.open)} tail="open">
    {#snippet actions()}
      <button type="button" class="primary" onclick={() => (app.adding = 'todo')}>
        Add a to-do
      </button>
    {/snippet}
  </PageHead>
  <KindSwitch />

  {#if !app.loaded}
    <p class="empty">Loading.</p>
  {:else}
    {#if groups.doneToday.length}
      <span class="pill green done"><Check size={12} />{groups.doneToday.length} done today</span>
    {/if}
    {#if groups.open === 0}
      <p class="empty">Nothing to do.</p>
    {/if}
    {#if groups.today.length}
      <section class="card" aria-label="Today">
        <div class="cardhead">
          <h2 class="kicker">Today</h2>
          {#if groups.late}<span class="pill amber">{groups.late} late</span>{/if}
        </div>
        <ul class="rows">
          {#each groups.today as todo (todo.id)}<TodoRow {todo} />{/each}
        </ul>
      </section>
    {/if}
    {#if groups.later.length}
      <section class="card" aria-label="Later">
        <div class="cardhead">
          <h2 class="kicker">Later</h2>
          <span class="cardmeta">{groups.later.length}</span>
        </div>
        <ul class="rows">
          {#each groups.later as todo (todo.id)}<TodoRow {todo} />{/each}
        </ul>
      </section>
    {/if}
    {#if groups.doneToday.length + groups.doneEarlier.length}
      <section class="card finished" aria-label="Finished">
        <div class="cardhead"><h2 class="kicker">Finished</h2></div>
        <ul class="rows">
          {#each [...groups.doneToday, ...groups.doneEarlier.slice(0, 10)] as todo (todo.id)}
            <TodoRow {todo} />
          {/each}
        </ul>
      </section>
    {/if}
  {/if}
</div>

<style>
  h2 {
    margin: 0;
  }
  .done {
    align-self: flex-start;
  }
  .finished {
    background: color-mix(in srgb, var(--card) 70%, var(--bg));
  }
</style>
