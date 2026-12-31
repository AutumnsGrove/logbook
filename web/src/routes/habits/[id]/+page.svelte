<script lang="ts">
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { deleteHabit, editHabit } from '../../../lib/api';
  import { app } from '../../../lib/store.svelte';
  import { splitTitle } from '../../../lib/view';
  import BackBar from '../../../lib/components/BackBar.svelte';
  import ConfirmDelete from '../../../lib/components/ConfirmDelete.svelte';
  import HabitRow from '../../../lib/components/HabitRow.svelte';
  import Segmented from '../../../lib/components/Segmented.svelte';

  const habit = $derived(app.habits.find((h) => h.id === page.params.id));
  let confirming = $state(false);

  // Only what changed is sent, so a second edit cannot put the first one back.
  const save = (fields: Parameters<typeof editHabit>[1]) => {
    const { id } = habit!;
    return app.run(() => editHabit(id, fields));
  };

  async function remove() {
    const { id } = habit!;
    confirming = false;
    await goto(resolve('/habits'));
    await app.run(() => deleteHabit(id), { text: 'Deleted.' });
  }
</script>

<svelte:head><title>{habit?.title ?? 'Habit'} · Logbook</title></svelte:head>

<div class="page narrow">
  <BackBar to="/habits" label="Habit" />
  {#if habit}
    {const head = $derived(splitTitle(habit.title))}
    <h1 class="headline">{head[0]} <span>{head[1]}</span></h1>
    <p class="sub">
      Done {habit.days.length}
      {habit.days.length === 1 ? 'day' : 'days'} in all. A missed day resets nothing.
    </p>
    <div class="card"><HabitRow {habit} week /></div>
    <div class="card">
      <label class="field">
        Name
        <input
          class="input"
          maxlength="500"
          value={habit.title}
          onchange={(event) => save({ title: event.currentTarget.value })}
        />
      </label>
      <div class="field">
        <span>Times a week</span>
        <Segmented
          label="Times a week"
          value={habit.per_week}
          options={[1, 2, 3, 4, 5, 6, 7].map((n) => ({ value: n, text: String(n) }))}
          onchange={(perWeek) => save({ per_week: perWeek })}
        />
      </div>
    </div>
    <div class="spacer"></div>
    <div>
      <button type="button" class="textbtn coral" onclick={() => (confirming = true)}>
        Delete this habit
      </button>
    </div>
    {#if confirming}
      <ConfirmDelete what={habit.title} onkeep={() => (confirming = false)} ondelete={remove} />
    {/if}
  {:else}
    <p class="empty">{app.loaded ? 'That habit is gone.' : 'Loading.'}</p>
  {/if}
</div>

<style>
  .field + .field {
    margin-top: 8px;
  }
</style>
