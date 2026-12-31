<script lang="ts">
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { ArrowRight, Check, Repeat2, X } from '@lucide/svelte';
  import {
    addEntry,
    addStep,
    deleteEntry,
    deleteGoal,
    deleteStep,
    editGoal,
    setStep,
  } from '../../../lib/api';
  import { ago } from '../../../lib/dates';
  import { app } from '../../../lib/store.svelte';
  import { nextInLoop, splitTitle } from '../../../lib/view';
  import BackBar from '../../../lib/components/BackBar.svelte';
  import ConfirmDelete from '../../../lib/components/ConfirmDelete.svelte';
  import Sheet from '../../../lib/components/Sheet.svelte';

  const goal = $derived(app.goals.find((g) => g.id === page.params.id));
  const next = $derived(goal ? nextInLoop(goal) : undefined);
  const year = $derived(String(goal?.year || app.today.slice(0, 4)));
  const months = $derived(
    Array.from({ length: 12 }, (_, i) => {
      const prefix = `${year}-${String(i + 1).padStart(2, '0')}`;
      return {
        letter: 'JFMAMJJASOND'[i],
        name: new Date(2000, i, 1).toLocaleDateString('en-GB', { month: 'long' }),
        count: goal?.entries.filter((e) => e.day.startsWith(prefix)).length ?? 0,
        now: app.today.startsWith(prefix),
      };
    }),
  );

  let confirming = $state(false);
  /** A step or a logged thing waiting on a yes. */
  let removing = $state<{ what: string; write: (id: string) => Promise<unknown>; said: string }>();
  let editing = $state(false);
  let logging = $state(false);
  let thing = $state('');
  let newStep = $state('');
  let all = $state(false);

  function open() {
    thing = next ?? '';
    logging = true;
  }

  async function log(event: SubmitEvent) {
    event.preventDefault();
    const { id } = goal!;
    if (!thing.trim()) return;
    if (await app.run(() => addEntry(id, thing, app.today), { text: 'Logged. You did a thing.' }))
      logging = false;
  }

  const change = (write: (id: string) => Promise<unknown>, text?: string) => {
    const { id } = goal!;
    return app.run(() => write(id), text ? { text } : undefined);
  };

  async function remove() {
    const { id } = goal!;
    confirming = false;
    await goto(resolve('/goals'));
    await app.run(() => deleteGoal(id), { text: 'Deleted.' });
  }
</script>

<svelte:head><title>{goal?.title ?? 'Goal'} · Logbook</title></svelte:head>

<div class="page">
  <BackBar to="/goals" label={goal?.kind === 'project' ? 'Project' : `Yearly goal · ${year}`} />
  {#if goal}
    <div class="head">
      <div class="grow">
        {const head = $derived(splitTitle(goal.title))}
        <h1 class="headline">{head[0]} <span>{head[1]}</span></h1>
        {#if goal.loop.length}<p class="sub">
            A loop of things that count. Pick up wherever you are.
          </p>{/if}
      </div>
      <button type="button" class="primary desktop-only" onclick={open}>I did a thing</button>
    </div>

    <div class="columns">
      <div class="column">
        {#if goal.kind === 'yearly'}
          <section class="card" aria-label="The year">
            <div class="cardhead">
              <h2 class="kicker">The year</h2>
              <span class="cardmeta">Jan to Dec</span>
            </div>
            <ol class="year">
              {#each months as month, i (i)}
                <li class={{ now: month.now }}>
                  <span aria-hidden="true">{month.letter}</span>
                  <span class="sr">{month.name}: {month.count} done</span>
                  <span class="dots" aria-hidden="true">
                    {#each { length: Math.min(month.count, 4) }, n (n)}<i></i>{/each}
                  </span>
                </li>
              {/each}
            </ol>
            <p class="tiny">Small marks are days you did a thing. No progress bar, no grade.</p>
          </section>
        {/if}

        {#if goal.loop.length}
          <section class="card" aria-label="The loop">
            <div class="cardhead">
              <h2 class="kicker">The loop</h2>
              <span class="cardmeta">repeat</span>
            </div>
            <ol class="loop">
              {#each goal.loop as item, i (i)}
                {#if i > 0}<li class="arrow" aria-hidden="true"><ArrowRight size={16} /></li>{/if}
                <li class={['step', { next: item === next }]}>
                  {item}
                  {#if item === next}<span class="sr">, next</span>{/if}
                </li>
              {/each}
            </ol>
            <p class="back"><Repeat2 size={15} aria-hidden="true" /> loops back to the start</p>
          </section>
        {/if}

        <section class="card" aria-label="I did a thing">
          <div class="cardhead">
            <h2 class="kicker">I did a thing</h2>
            {#if goal.entries.length > 3}
              <button type="button" class="linkbtn" onclick={() => (all = !all)}>
                {all ? 'Fewer' : 'All'}
              </button>
            {/if}
          </div>
          <ul class="rows">
            {#each all ? goal.entries : goal.entries.slice(0, 3) as entry (entry.id)}
              <li class="rowitem">
                <span class="dot" aria-hidden="true"></span>
                <div class="grow">
                  <div class="tt">{entry.title}</div>
                  <div class="meta">{ago(entry.day, app.today)}</div>
                </div>
                <button
                  type="button"
                  class="textbtn"
                  aria-label="Take back {entry.title}"
                  onclick={() =>
                    (removing = {
                      what: entry.title,
                      write: (id) => deleteEntry(id, entry.id),
                      said: 'Taken back.',
                    })}
                >
                  <X size={16} />
                </button>
              </li>
            {:else}
              <li class="empty">Nothing logged yet.</li>
            {/each}
          </ul>
        </section>
      </div>

      <div class="column">
        <section class="card" aria-label="Steps">
          <div class="cardhead">
            <h2 class="kicker">Steps</h2>
            <span class="cardmeta">optional</span>
          </div>
          <ol class="rows">
            {#each goal.steps as step (step.id)}
              <li class="rowitem">
                <button
                  type="button"
                  class={['tick', { done: step.done_at }]}
                  role="checkbox"
                  aria-checked={!!step.done_at}
                  aria-label={step.title}
                  onclick={() => change((id) => setStep(id, step.id, !step.done_at))}
                >
                  <span><Check size={14} strokeWidth={3} aria-hidden="true" /></span>
                </button>
                <span class={['grow', 'tt', { struck: step.done_at }]}>{step.title}</span>
                <button
                  type="button"
                  class="textbtn"
                  aria-label="Remove {step.title}"
                  onclick={() =>
                    (removing = {
                      what: step.title,
                      write: (id) => deleteStep(id, step.id),
                      said: 'Step removed.',
                    })}
                >
                  <X size={16} />
                </button>
              </li>
            {/each}
          </ol>
          <form
            class="inline"
            onsubmit={async (event) => {
              event.preventDefault();
              if (newStep.trim() && (await change((id) => addStep(id, newStep)))) newStep = '';
            }}
          >
            <input
              class="input"
              maxlength="500"
              aria-label="New step"
              placeholder="Add a step"
              bind:value={newStep}
            />
            <button type="submit" class="ghost" disabled={!newStep.trim()}>Add</button>
          </form>
        </section>

        <section class="card" aria-label="Why it counts">
          <div class="cardhead">
            <h2 class="kicker">Why it counts</h2>
            <button type="button" class="linkbtn" onclick={() => (editing = true)}>
              Edit goal
            </button>
          </div>
          <p class="sub">
            {goal.note ||
              'No badge, no streak. It is here when you want to pick it up, and the log shows what happened.'}
          </p>
        </section>
      </div>
    </div>

    <div class="spacer"></div>
    <button type="button" class="primary phone-only log" onclick={open}>I did a thing</button>

    {#if removing}
      <ConfirmDelete
        what={removing.what}
        with={null}
        onkeep={() => (removing = undefined)}
        ondelete={() => {
          const { write, said } = removing!;
          removing = undefined;
          void change(write, said);
        }}
      />
    {/if}

    {#if editing}
      <Sheet label="Edit goal" onclose={() => (editing = false)}>
        <h2 class="headline">Edit <span>goal</span></h2>
        <label class="field">
          Name
          <input
            class="input"
            maxlength="500"
            value={goal.title}
            onchange={(event) => {
              const title = event.currentTarget.value;
              void change((id) => editGoal(id, { title }));
            }}
          />
        </label>
        <label class="field">
          Why it counts
          <textarea
            class="input"
            rows="3"
            maxlength="2000"
            value={goal.note ?? ''}
            onchange={(event) => {
              const note = event.currentTarget.value;
              void change((id) => editGoal(id, { note }));
            }}></textarea>
        </label>
        {#if goal.kind === 'yearly'}
          <label class="field">
            The loop, one activity per line
            <textarea
              class="input"
              rows="3"
              value={goal.loop.join('\n')}
              onchange={(event) => {
                const loop = event.currentTarget.value
                  .split('\n')
                  .map((line) => line.trim())
                  .filter(Boolean);
                void change((id) => editGoal(id, { loop }));
              }}></textarea>
          </label>
        {/if}
        <div class="actions">
          <button type="button" class="primary" onclick={() => (editing = false)}>Done</button>
          <button
            type="button"
            class="textbtn coral"
            onclick={() => {
              editing = false;
              confirming = true;
            }}
          >
            Delete this goal
          </button>
        </div>
      </Sheet>
    {/if}
    {#if logging}
      <Sheet label="I did a thing" onclose={() => (logging = false)}>
        <form onsubmit={log}>
          <h2 class="headline">I did <span>a thing</span></h2>
          <label class="field">
            What did you do?
            <input class="input" maxlength="500" required bind:value={thing} />
          </label>
          <div class="actions">
            <button type="submit" class="primary" disabled={!thing.trim()}>Log it</button>
            <button type="button" class="textbtn" onclick={() => (logging = false)}>Not now</button>
          </div>
        </form>
      </Sheet>
    {/if}
    {#if confirming}
      <ConfirmDelete
        what={goal.title}
        with="its steps and log"
        onkeep={() => (confirming = false)}
        ondelete={remove}
      />
    {/if}
  {:else}
    <p class="empty">{app.loaded ? 'That goal is gone.' : 'Loading.'}</p>
  {/if}
</div>

<style>
  h2.kicker {
    margin: 0;
  }
  .head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 16px;
  }
  form {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  form.inline {
    flex-direction: row;
    gap: 8px;
    margin-top: 6px;
  }
  .year {
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    gap: 3px;
    list-style: none;
    margin: 0 0 6px;
    padding: 0;
  }
  .year li {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    padding: 4px 0 5px;
    border-radius: 8px;
    font: 600 10px var(--body);
    color: var(--muted);
  }
  .year .now {
    background: var(--ink);
    color: var(--bg);
  }
  .dots {
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
    gap: 2px;
    min-height: 22px;
  }
  .dots i {
    width: 4px;
    height: 4px;
    border-radius: 50%;
    background: var(--green);
  }
  .now .dots i {
    background: var(--bg);
  }
  .loop {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .step {
    flex: 1;
    min-width: 7rem;
    padding: 11px 12px;
    border-radius: 14px;
    background: var(--chip);
    border: 1px solid var(--line);
    font-weight: 600;
    font-size: 13.5px;
    overflow-wrap: anywhere;
  }
  .step.next {
    border-color: var(--green);
  }
  .arrow {
    color: var(--muted);
    display: flex;
  }
  .back {
    display: flex;
    align-items: center;
    gap: 5px;
    margin-top: 8px;
    color: var(--green);
    font-size: 12px;
    font-weight: 600;
  }
  .dot {
    width: 9px;
    height: 9px;
    margin: 0 6px 0 2px;
    border-radius: 50%;
    background: var(--amber);
    flex: none;
  }
  .tick {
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
  .tick span {
    width: 22px;
    height: 22px;
    border-radius: 7px;
    border: 2px solid var(--green);
    display: flex;
    align-items: center;
    justify-content: center;
    color: transparent;
  }
  .tick.done span {
    background: var(--green);
    color: var(--card);
  }
  .struck {
    text-decoration: line-through;
    color: var(--muted);
  }
  .log {
    align-self: flex-start;
  }
</style>
