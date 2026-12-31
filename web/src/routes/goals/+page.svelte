<script lang="ts">
  import { resolve } from '$app/paths';
  import { ChevronRight, FileText, Repeat2 } from '@lucide/svelte';
  import type { Goal } from '../../lib/api';
  import { ago, monthOf } from '../../lib/dates';
  import { app } from '../../lib/store.svelte';
  import PageHead from '../../lib/components/PageHead.svelte';
  import TopBar from '../../lib/components/TopBar.svelte';

  const yearly = $derived(app.goals.filter((g) => g.kind === 'yearly'));
  const projects = $derived(app.goals.filter((g) => g.kind === 'project'));
  const chores = $derived(app.todos.filter((t) => !t.done_at && !t.due_on).slice(0, 3));

  function yearLine(goal: Goal): string {
    const month = goal.entries.filter((e) => e.day.startsWith(monthOf(app.today))).length;
    const lead = goal.loop.length ? 'Loop · ' : '';
    if (month) return `${lead}${month} ${month === 1 ? 'thing' : 'things'} done this month`;
    const last = goal.entries[0];
    return last
      ? `${lead}Last thing: ${ago(last.day, app.today).toLowerCase()}`
      : `${lead}Ready when you are`;
  }

  function projectLine(goal: Goal): string {
    const open = goal.steps.filter((s) => !s.done_at);
    if (!goal.steps.length) return 'No steps yet';
    if (!open.length) return 'Every step is ticked';
    return `${open.length} ${open.length === 1 ? 'step' : 'steps'} · next: ${open[0]!.title}`;
  }
</script>

<svelte:head><title>Goals · Logbook</title></svelte:head>

{#snippet row(goal: Goal, line: string)}
  <li>
    <a class="rowitem" href={resolve('/goals/[id]', { id: goal.id })}>
      <span class={['mark', goal.kind]} aria-hidden="true">
        {#if goal.kind === 'yearly'}<Repeat2 size={15} />{:else}<FileText size={15} />{/if}
      </span>
      <span class="grow">
        <span class="tt">{goal.title}</span>
        <span class="meta">{line}</span>
      </span>
      <ChevronRight size={16} aria-hidden="true" />
    </a>
  </li>
{/snippet}

<div class="page narrow">
  <TopBar add="goal" />
  <PageHead kicker="Goals" lead="Where you are" tail="going">
    {#snippet actions()}
      <button type="button" class="primary" onclick={() => (app.adding = 'goal')}>
        Add a goal
      </button>
    {/snippet}
  </PageHead>

  {#if !app.loaded}
    <p class="empty">Loading.</p>
  {:else}
    {#if !app.goals.length}
      <div class="card">
        <p class="empty">No goals yet. A goal is optional: use it, or do not.</p>
        <button type="button" class="ghost" onclick={() => (app.adding = 'goal')}>
          Add a goal
        </button>
      </div>
    {/if}
    {#if yearly.length}
      <section class="card" aria-label="Yearly goals">
        <div class="cardhead">
          <h2 class="kicker">Yearly · {app.today.slice(0, 4)}</h2>
          <span class="cardmeta">{yearly.length}</span>
        </div>
        <ul class="rows">
          {#each yearly as goal (goal.id)}{@render row(goal, yearLine(goal))}{/each}
        </ul>
      </section>
    {/if}
    {#if projects.length}
      <section class="card" aria-label="Projects">
        <div class="cardhead">
          <h2 class="kicker">Projects</h2>
          <span class="cardmeta">{projects.length}</span>
        </div>
        <ul class="rows">
          {#each projects as goal (goal.id)}{@render row(goal, projectLine(goal))}{/each}
        </ul>
      </section>
    {/if}
    {#if chores.length}
      <section class="card" aria-label="Everyday chores">
        <div class="cardhead"><h2 class="kicker">Everyday chores</h2></div>
        <ul class="rows">
          {#each chores as todo (todo.id)}
            <li>
              <a class="rowitem" href={resolve('/todos/[id]', { id: todo.id })}>
                <span class="dot" aria-hidden="true"></span>
                <span class="grow">
                  <span class="tt">{todo.title}</span>
                  <span class="meta">No date</span>
                </span>
                <span class="pill amber">open</span>
              </a>
            </li>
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
  a {
    text-decoration: none;
  }
  .grow {
    display: flex;
    flex-direction: column;
  }
  .mark {
    width: 30px;
    height: 30px;
    border-radius: 10px;
    background: var(--green-tint);
    color: var(--green);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
  }
  .mark.project {
    border-radius: 50%;
    background: var(--indigo-tint);
    color: var(--indigo);
  }
  .dot {
    width: 9px;
    height: 9px;
    margin: 0 10px;
    border-radius: 50%;
    background: var(--amber);
    flex: none;
  }
</style>
