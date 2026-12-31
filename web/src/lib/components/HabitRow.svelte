<script lang="ts">
  import { resolve } from '$app/paths';
  import { Check } from '@lucide/svelte';
  import { setHabitDay, type Habit } from '../api';
  import { dayDate, weekDays } from '../dates';
  import { app } from '../store.svelte';
  import { weekCount } from '../view';

  // With week dots on the habits page, without them on the dashboard.
  let { habit, week = false }: { habit: Habit; week?: boolean } = $props();
  const done = $derived(habit.days.includes(app.today));
  const days = $derived(weekDays(app.today));
  const often = $derived(habit.per_week === 7 ? 'daily' : `${habit.per_week} times a week`);
  const name = (day: string) => dayDate(day).toLocaleDateString('en-GB', { weekday: 'long' });

  function tick(day: string, next: boolean) {
    const { id } = habit;
    void app.run(() => setHabitDay(id, day, next), {
      text: next ? 'Counted.' : 'Taken back.',
      undo: () => setHabitDay(id, day, !next),
    });
  }
</script>

<div class="rowitem">
  <button
    type="button"
    class={['box', { done }]}
    role="checkbox"
    aria-checked={done}
    aria-label="{habit.title}, done today"
    onclick={() => tick(app.today, !done)}
  >
    <span><Check size={15} strokeWidth={3} aria-hidden="true" /></span>
  </button>
  <a class="grow rowlink" href={resolve('/habits/[id]', { id: habit.id })}>
    <div class="tt">{habit.title}</div>
    <div class="meta">
      {week ? `${weekCount(habit.days, app.today)} of ${habit.per_week} this week` : often}
    </div>
  </a>
  {#if !week}<span class="cardmeta">{done ? 'done' : 'not yet'}</span>{/if}
</div>

{#if week}
  <div class="week" role="group" aria-label="{habit.title}, this week">
    {#each days as day (day)}
      {const on = $derived(habit.days.includes(day))}
      <button
        type="button"
        class={['day', { on, today: day === app.today }]}
        aria-pressed={on}
        aria-label={name(day)}
        disabled={day > app.today}
        onclick={() => tick(day, !on)}
      >
        <i></i>
        <span aria-hidden="true">{name(day).charAt(0)}</span>
      </button>
    {/each}
  </div>
{/if}

<style>
  .box {
    width: 44px;
    height: 44px;
    margin-left: -10px;
    padding: 0;
    border: 0;
    background: transparent;
    display: flex;
    align-items: center;
    justify-content: center;
    flex: none;
  }
  .box span {
    width: 24px;
    height: 24px;
    border-radius: 8px;
    border: 2px solid var(--green);
    display: flex;
    align-items: center;
    justify-content: center;
    color: transparent;
  }
  .box.done span {
    background: var(--green);
    color: var(--card);
  }
  .week {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
  }
  .day {
    min-height: 44px;
    padding: 4px 0 0;
    border: 0;
    background: transparent;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    font-size: 10px;
    color: var(--muted);
  }
  .day i {
    width: 22px;
    height: 22px;
    border-radius: 50%;
    background: var(--chip);
    border: 1px solid var(--line);
  }
  .day.on i {
    background: var(--green);
  }
  .day.today i {
    box-shadow:
      0 0 0 2px var(--card),
      0 0 0 3.5px var(--green);
  }
</style>
