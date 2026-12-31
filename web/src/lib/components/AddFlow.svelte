<script lang="ts">
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { ArrowLeft, ArrowRight, X } from '@lucide/svelte';
  import {
    addGoal,
    addHabit,
    addLastDone,
    createTodo,
    editTodo,
    type GoalKind,
    type Todo,
  } from '../api';
  import { draft, readDue, startInterview, suggestWeight, type Interview } from '../assist';
  import { dueLabel } from '../dates';
  import { begin, judge, reply as respond } from '../helper';
  import { app, type Kind } from '../store.svelte';
  import Segmented from './Segmented.svelte';
  import Sheet from './Sheet.svelte';

  const names = ['', 'light', 'medium', 'heavy'];
  const existing = app.detailing;

  let kind = $state<Kind>(app.adding ?? 'todo');
  let words = $state('');
  let talk = $state<Interview | undefined>(
    existing ? startInterview(existing.title, app.today) : undefined,
  );
  let step = $state<'ask' | 'talk' | 'draft' | 'added'>(existing ? 'talk' : 'ask');
  let reply = $state('');
  /** The model's guess at how heavy this is, when there is a model. */
  let judged = $state<number>();
  let fields = $state({ title: '', due_on: '', first_step: '', notes: '' });
  let editing = $state(false);
  let added = $state<Todo>();
  let busy = $state(false);

  let perWeek = $state(7);
  let usual = $state(7);
  let goalKind = $state<GoalKind>('yearly');
  let loop = $state('');
  let steps = $state('');

  if (existing) {
    void think(async () => {
      talk = await begin(app.model, existing.title, app.today);
    });
  }

  function close() {
    app.adding = undefined;
    app.detailing = undefined;
  }

  const lines = (text: string) =>
    text
      .split('\n')
      .map((line) => line.trim())
      .filter(Boolean);

  async function once(write: () => Promise<unknown>, said?: { text: string }) {
    if (busy) return false;
    busy = true;
    const ok = await app.run(write, said);
    busy = false;
    return ok;
  }

  const guess = (title: string, due: string | undefined) =>
    judged ?? suggestWeight(title, due, app.today);

  const weightFor = (title: string, due: string | undefined) =>
    app.settings.suggest_weights ? { weight: guess(title, due), weight_suggested: true } : {};

  /** One thing at a time while the model thinks, so a second enter adds nothing twice. */
  async function think(work: () => Promise<void>) {
    if (busy) return;
    busy = true;
    try {
      await work();
    } finally {
      busy = false;
    }
  }

  // Pressing enter adds it. Vague words open the few questions first (decision 33).
  async function add() {
    if (!words.trim()) return;
    let needs = false;
    await think(async () => {
      ({ needs, weight: judged } = await judge(app.model, words, app.today));
      if (needs) await start();
    });
    if (needs) return;
    const { title, due } = readDue(words, app.today);
    await save({ title, ...(due ? { due_on: due } : {}) });
  }

  async function start() {
    talk = await begin(app.model, words, app.today);
    step = 'talk';
  }

  async function ask() {
    if (!words.trim()) return;
    await think(async () => {
      ({ weight: judged } = await judge(app.model, words, app.today));
      await start();
    });
  }

  async function save(found: {
    title: string;
    due_on?: string;
    first_step?: string;
    notes?: string;
  }) {
    const todo = { ...found, ...weightFor(found.title, found.due_on) };
    await once(async () => (added = await createTodo(todo)));
    if (added) step = 'added';
  }

  async function send() {
    if (!talk || !reply.trim()) return;
    const said = reply;
    await think(async () => {
      reply = '';
      talk = await respond(app.model, talk!, said, app.today);
    });
  }

  async function review() {
    if (!talk || busy) return;
    if (reply.trim()) await send();
    fields = { due_on: '', first_step: '', notes: '', ...draft(talk) };
    if (existing) {
      // Keep what the to-do already says unless the answers said otherwise.
      fields.title = existing.title;
      fields.due_on ||= existing.due_on ?? '';
      fields.first_step ||= existing.first_step ?? '';
      fields.notes = [existing.notes, fields.notes].filter(Boolean).join('\n');
    }
    step = 'draft';
  }

  async function keep() {
    if (existing) {
      if (await once(() => editTodo(existing.id, fields), { text: 'Saved.' })) close();
    } else {
      await save(fields);
    }
  }

  async function addOther(event: SubmitEvent) {
    event.preventDefault();
    const title = words.trim();
    if (!title) return;
    const writes = {
      habit: () => addHabit(title, perWeek),
      last: () => addLastDone(title, usual || 0),
      goal: () =>
        addGoal({
          kind: goalKind,
          title,
          year: Number(app.today.slice(0, 4)),
          loop: goalKind === 'yearly' ? lines(loop) : [],
          steps: lines(steps),
        }),
      todo: async () => {},
    };
    if (await once(writes[kind], { text: 'Added.' })) close();
  }

  function enter(event: KeyboardEvent, then: () => void) {
    if (event.key !== 'Enter' || event.shiftKey || event.isComposing) return;
    event.preventDefault();
    then();
  }

  async function open(id: string) {
    close();
    await goto(resolve('/todos/[id]', { id }));
  }
</script>

<Sheet label="Add" full onclose={close}>
  {#if step === 'ask'}
    <div class="toprow">
      <button type="button" class="iconbtn" aria-label="Close" onclick={close}>
        <X size={20} />
      </button>
      <span class="kicker">Add</span>
      <span style="width: 44px"></span>
    </div>
    <Segmented
      label="Kind"
      value={kind}
      options={[
        { value: 'todo', text: 'To-do' },
        { value: 'habit', text: 'Habit' },
        { value: 'last', text: 'Last done' },
        { value: 'goal', text: 'Goal' },
      ]}
      onchange={(value) => (kind = value)}
    />
    {#if kind === 'todo'}
      <div class="middle">
        <h2 class="headline">What do you want <span>to get done?</span></h2>
        <p class="sub">Say it however it comes out. One line is enough, or ramble a little.</p>
        <textarea
          class="ask input"
          rows="3"
          maxlength="500"
          aria-label="What do you want to get done?"
          bind:value={words}
          onkeydown={(event) => enter(event, add)}></textarea>
        <div class="actions">
          <button type="button" class="primary" onclick={add} disabled={busy || !words.trim()}>
            Add it
          </button>
          <button type="button" class="textbtn" onclick={ask} disabled={!words.trim()}>
            It needs more info
          </button>
        </div>
      </div>
      <p class="tiny">If it needs more, it will ask. You can always add details later.</p>
    {:else}
      <form class="middle" onsubmit={addOther}>
        {#if kind === 'habit'}
          <h2 class="headline">What do you want <span>to keep up?</span></h2>
        {:else if kind === 'last'}
          <h2 class="headline">What did you <span>last do?</span></h2>
        {:else}
          <h2 class="headline">Where are you <span>going?</span></h2>
          <Segmented
            label="Sort of goal"
            value={goalKind}
            options={[
              { value: 'yearly', text: 'This year' },
              { value: 'project', text: 'A project' },
            ]}
            onchange={(value) => (goalKind = value)}
          />
        {/if}
        <label class="field">
          Name
          <input class="input" maxlength="500" autocomplete="off" required bind:value={words} />
        </label>
        {#if kind === 'habit'}
          <div class="field">
            <span>Times a week</span>
            <Segmented
              label="Times a week"
              value={perWeek}
              options={[1, 2, 3, 4, 5, 6, 7].map((n) => ({ value: n, text: String(n) }))}
              onchange={(value) => (perWeek = value)}
            />
          </div>
        {:else if kind === 'last'}
          <label class="field">
            Usually every how many days? 0 for no usual gap
            <input
              class="input"
              type="number"
              min="0"
              max="3650"
              inputmode="numeric"
              bind:value={usual}
            />
          </label>
        {:else}
          {#if goalKind === 'yearly'}
            <label class="field">
              A loop of activities, one per line (optional)
              <textarea class="input" rows="2" bind:value={loop}></textarea>
            </label>
          {/if}
          <label class="field">
            Steps, one per line (optional)
            <textarea class="input" rows="3" bind:value={steps}></textarea>
          </label>
        {/if}
        <div class="actions">
          <button type="submit" class="primary" disabled={busy || !words.trim()}>Add it</button>
        </div>
      </form>
    {/if}
  {:else if step === 'talk' && talk}
    <div class="toprow">
      <button
        type="button"
        class="iconbtn"
        aria-label="Back"
        onclick={() => (existing ? close() : (step = 'ask'))}
      >
        <ArrowLeft size={20} />
      </button>
      <span class="kicker">A few questions</span>
      <button type="button" class="textbtn" onclick={review} disabled={busy}>Skip</button>
    </div>
    <ol class="chat" aria-live="polite">
      {#each talk.bubbles as bubble, i (i)}
        <li class={bubble.who}>
          <span class="sr">{bubble.who === 'you' ? 'You: ' : 'Logbook: '}</span>{bubble.text}
        </li>
      {/each}
    </ol>
    <p class="tiny" role="status">{busy ? 'Thinking.' : ''}</p>
    <form
      class="reply"
      onsubmit={(event) => {
        event.preventDefault();
        send();
      }}
    >
      <input aria-label="Reply" placeholder="Anything else?" maxlength="500" bind:value={reply} />
      <button type="submit" aria-label="Send" disabled={busy}><ArrowRight size={20} /></button>
    </form>
    <div class="actions">
      <button type="button" class="primary" onclick={review} disabled={busy}>Make it a task</button>
      <button type="button" class="textbtn" onclick={close}>Not now</button>
    </div>
  {:else if step === 'draft'}
    <div class="toprow">
      <button type="button" class="iconbtn" aria-label="Back" onclick={() => (step = 'talk')}>
        <ArrowLeft size={20} />
      </button>
      <span class="kicker">Your task</span>
      <span style="width: 44px"></span>
    </div>
    <h2 class="headline">Here is what <span>you told me</span></h2>
    <p class="sub">Change anything before saving. Nothing invented.</p>
    {#if editing}
      <label class="field">
        Name<input class="input" maxlength="500" bind:value={fields.title} />
      </label>
      <label class="field">Due<input class="input" type="date" bind:value={fields.due_on} /></label>
      <label class="field">
        First step<input class="input" maxlength="500" bind:value={fields.first_step} />
      </label>
      <label class="field">
        Notes<textarea class="input" rows="3" bind:value={fields.notes}></textarea>
      </label>
    {:else}
      <div class="card">
        <div class="title">{fields.title}</div>
        <dl>
          <div>
            <dt>Due</dt>
            <dd>{fields.due_on ? dueLabel(fields.due_on, app.today) : 'No date'}</dd>
          </div>
          {#if app.settings.suggest_weights && !existing}
            <div>
              <dt>Weight</dt>
              <dd class="weight">
                {names[guess(fields.title, fields.due_on)]}, suggested
              </dd>
            </div>
          {/if}
          {#if fields.first_step}<div>
              <dt>First step</dt>
              <dd>{fields.first_step}</dd>
            </div>{/if}
          {#if fields.notes}<div>
              <dt>Notes</dt>
              <dd>{fields.notes}</dd>
            </div>{/if}
        </dl>
      </div>
    {/if}
    <div class="spacer"></div>
    <div class="actions">
      <button type="button" class="primary" onclick={keep} disabled={busy || !fields.title.trim()}>
        Save it
      </button>
      <button type="button" class="ghost" onclick={() => (editing = !editing)}>
        {editing ? 'Done editing' : 'Edit'}
      </button>
      <button type="button" class="textbtn" onclick={() => (existing ? close() : (step = 'ask'))}>
        {existing ? 'Cancel' : 'Start over'}
      </button>
    </div>
  {:else if added}
    <div class="toprow">
      <span class="pill green">Added</span>
      <button type="button" class="iconbtn" aria-label="Close" onclick={close}>
        <X size={20} />
      </button>
    </div>
    <div class="middle">
      <div class="card">
        <div class="title">{added.title}</div>
        <div class="meta">{dueLabel(added.due_on, app.today)}</div>
        <div class="actions">
          {#if added.weight}<span class="pill amber">Suggested {names[added.weight]}</span>{/if}
          <button type="button" class="textbtn" onclick={() => open(added!.id)}>Change</button>
          <button
            type="button"
            class="textbtn"
            onclick={() => {
              app.detailing = added;
              app.adding = undefined;
            }}
          >
            Add details
          </button>
        </div>
      </div>
      {#if added.weight}
        <p class="tiny">
          The weight is a suggestion you can change, or switch off in settings. Details are
          optional.
        </p>
      {/if}
    </div>
    <div class="actions">
      <button type="button" class="primary" onclick={close}>Done</button>
      <button
        type="button"
        class="textbtn"
        onclick={() => {
          words = '';
          added = undefined;
          judged = undefined;
          talk = undefined;
          step = 'ask';
        }}
      >
        Add another
      </button>
    </div>
  {/if}
</Sheet>

<style>
  .middle {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 14px;
  }
  .ask {
    min-height: 104px;
    padding: 16px 18px;
    border-radius: 22px;
    font-size: 18px;
  }
  .chat {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 10px;
    list-style: none;
    margin: 0;
    padding: 6px 0;
    min-height: 12rem;
  }
  .chat li {
    max-width: 82%;
    padding: 11px 15px;
    border-radius: 20px;
    font-size: 14.5px;
    overflow-wrap: anywhere;
  }
  .chat .app {
    align-self: flex-start;
    background: var(--chip);
    border-bottom-left-radius: 6px;
  }
  .chat .you {
    align-self: flex-end;
    background: var(--ink);
    color: var(--bg);
    border-bottom-right-radius: 6px;
  }
  .reply {
    display: flex;
    gap: 8px;
    padding-left: 16px;
    border-radius: 999px;
    background: var(--card);
    border: 1px solid var(--edge);
  }
  .reply:focus-within {
    outline: 3px solid var(--indigo);
    outline-offset: 2px;
  }
  .reply input:focus-visible {
    outline: none;
  }
  .reply input {
    flex: 1;
    min-width: 0;
    min-height: 44px;
    border: 0;
    background: transparent;
    font-size: 16px;
  }
  .reply button {
    width: 44px;
    height: 44px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: var(--accent);
    color: var(--on-accent);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
  }
  .title {
    font-weight: 600;
    font-size: 17px;
    overflow-wrap: anywhere;
  }
  dl {
    margin: 4px 0 0;
  }
  dl div {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 0;
    border-bottom: 1px solid var(--line);
    font-size: 14px;
  }
  dl div:last-child {
    border-bottom: 0;
  }
  .weight::first-letter {
    text-transform: uppercase;
  }
  dt {
    color: var(--muted);
    flex: none;
  }
  dd {
    margin: 0;
    text-align: right;
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
</style>
