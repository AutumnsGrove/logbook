<script lang="ts">
  import { ChevronLeft, ChevronRight } from '@lucide/svelte';
  import {
    doneBetween,
    getCheckin,
    listMoods,
    saveCheckin,
    type Mood,
    type Todo,
  } from '../../lib/api';
  import { addDays, addMonths, dayDate, monthDays, monthName, monthOf } from '../../lib/dates';
  import { app } from '../../lib/store.svelte';
  import { receipt } from '../../lib/view';
  import PageHead from '../../lib/components/PageHead.svelte';
  import TopBar from '../../lib/components/TopBar.svelte';

  let month = $state(monthOf(app.today));
  let done = $state<Todo[]>([]);
  let moods = $state<Mood[]>([]);
  let note = $state('');
  let saved = $state('');
  let ready = $state('');

  const slip = $derived(
    receipt(month, {
      todos: done,
      habits: app.habits,
      lastDones: app.lastDones,
      goals: app.goals,
    }),
  );
  const name = $derived(monthName(month).split(' ')[0]!);
  const current = $derived(month === monthOf(app.today));

  // Days 1 to 7 are week 1, and so on: an average per week that has any check-in.
  const weeks = $derived(
    Array.from({ length: Math.ceil(Number(monthDays(month).to.slice(8)) / 7) }, (_, i) => {
      const values = moods
        .filter((m) => Math.floor((Number(m.day.slice(8)) - 1) / 7) === i)
        .map((m) => m.value);
      return values.length ? values.reduce((a, b) => a + b, 0) / values.length : 0;
    }),
  );

  // Reads again when the month changes, and after anything is written elsewhere.
  $effect(() => {
    const wanted = month;
    void app.recent;
    const { from, to } = monthDays(wanted);
    void Promise.all([
      doneBetween(dayDate(from), dayDate(addDays(to, 1))),
      listMoods(from, to),
      getCheckin(wanted),
    ]).then(
      ([todos, felt, kept]) => {
        if (wanted !== month) return;
        done = todos;
        moods = felt;
        // What is being typed is left alone on a reload.
        if (ready !== wanted || note === saved) note = kept.note;
        saved = kept.note;
        ready = wanted;
      },
      () => app.say({ text: 'Could not reach the server.', bad: true }),
    );
  });

  async function keep() {
    const wanted = month;
    const text = note;
    if (await app.run(() => saveCheckin(wanted, text), { text: `Check-in saved for ${name}.` }))
      saved = text.trim();
  }
</script>

<svelte:head><title>Check-in · Logbook</title></svelte:head>

<div class="page">
  <TopBar />
  <PageHead
    kicker="Check-in · {monthName(month)}"
    lead="What you"
    tail="got done"
    sub="Like a receipt for the month. What happened, not a score."
  />
  {#if ready !== month || !app.loaded}
    <p class="empty">Loading.</p>
  {:else}
    <div class="columns">
      <div class="column">
        <section class="card receipt" aria-label="Receipt">
          <div class="months">
            <span class="kicker grow">Logbook</span>
            <button
              type="button"
              class="textbtn"
              aria-label="The month before"
              onclick={() => (month = addMonths(month, -1))}
            >
              <ChevronLeft size={16} />
            </button>
            <span class="kicker">{monthName(month)}</span>
            <button
              type="button"
              class="textbtn"
              aria-label="The month after"
              disabled={current}
              onclick={() => (month = addMonths(month, 1))}
            >
              <ChevronRight size={16} />
            </button>
          </div>
          <hr />
          <ul class="rows">
            {#each slip.rows as row, i (i)}
              <li class="split"><span>{row.title}</span><span class="value">{row.value}</span></li>
            {:else}
              <li class="empty">Nothing yet. That is fine.</li>
            {/each}
          </ul>
          <hr />
          <p class="split total"><span>Things done</span><span class="value">{slip.total}</span></p>
          <p class="split total">
            <span>Mood check-ins</span><span class="value">{moods.length}</span>
          </p>
          <hr />
          <p class="foot">
            {current ? `This is ${name} so far.` : `That was ${name}.`} Nothing graded.
          </p>
        </section>
      </div>
      <div class="column">
        <section class="card" aria-label="A line to remember">
          <div class="cardhead"><h2 class="kicker">A line to remember</h2></div>
          <textarea
            class="input"
            rows="3"
            maxlength="2000"
            aria-label="A line to remember"
            placeholder="Anything you want to keep about this month?"
            bind:value={note}></textarea>
          <div class="actions">
            <button type="button" class="primary" onclick={keep} disabled={note === saved}>
              {note === saved && saved ? 'Saved' : 'Save the check-in'}
            </button>
          </div>
        </section>
        {#if moods.length}
          <section class="card" aria-label="Mood through {name}">
            <div class="cardhead">
              <h2 class="kicker">Mood through {name}</h2>
              <span class="cardmeta">weekly average</span>
            </div>
            <ol class="bars">
              {#each weeks as value, i (i)}
                <li>
                  <span class="bar" aria-hidden="true"><i style:height="{value * 20}%"></i></span>
                  <span aria-hidden="true">{i + 1}</span>
                  <span class="sr">Week {i + 1}: {value ? value.toFixed(1) : 'no check-in'}</span>
                </li>
              {/each}
            </ol>
            <p class="tiny">A wellbeing data point, not a grade.</p>
          </section>
        {/if}
      </div>
    </div>
  {/if}
</div>

<style>
  h2.kicker {
    margin: 0;
  }
  .months {
    display: flex;
    align-items: center;
    margin: -10px -12px -6px 0;
  }
  .receipt {
    padding: 16px 18px;
  }
  .split {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    padding: 6px 0;
    font-size: 14px;
    overflow-wrap: anywhere;
  }
  .value {
    color: var(--muted);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .total {
    font-weight: 600;
  }
  hr {
    border: 0;
    border-top: 1.5px dashed var(--soft);
    margin: 8px 0;
  }
  .foot {
    text-align: center;
    font-size: 12.5px;
    color: var(--muted);
  }
  textarea + .actions {
    margin-top: 10px;
  }
  .bars {
    display: flex;
    gap: 10px;
    list-style: none;
    margin: 0 0 8px;
    padding: 8px 0 0;
  }
  .bars li {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: stretch;
    text-align: center;
    gap: 6px;
    font-size: 11px;
    color: var(--muted);
  }
  .bar {
    height: 100px;
    border-radius: 8px 8px 4px 4px;
    background: var(--chip);
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
  }
  .bar i {
    border-radius: 8px 8px 4px 4px;
    background: var(--accent);
  }
</style>
