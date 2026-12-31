<script lang="ts">
  import { onMount } from 'svelte';
  import { version } from '$app/env';
  import { disablePush, enablePush, pushState, type PushState } from '@autumnsgrove/shell/push';
  import {
    addHabit,
    addLastDone,
    addTodo,
    askUpdate,
    describeUpdate,
    listHabits,
    listLastDone,
    listTodos,
    pushInfo,
    pushSubscribe,
    pushTest,
    pushUnsubscribe,
    setDone,
    setHabitDay,
    setLastDoneDay,
    updateState,
    type Habit,
    type LastDone,
    type PushInfo,
    type Todo,
    type UpdateState,
  } from '../lib/api';

  let updates = $state<UpdateState>();
  let problem = $state('');

  async function load() {
    try {
      updates = await updateState();
      problem = '';
    } catch {
      problem = 'Could not reach the server.';
    }
  }

  async function ask(what: 'check' | 'apply') {
    try {
      await askUpdate(what);
      await load();
    } catch {
      problem = 'Could not send the request.';
    }
  }

  let todos = $state<Todo[]>();
  let title = $state('');
  let trouble = $state('');
  let adding = $state(false);
  const open = $derived(todos?.filter((t) => !t.done_at) ?? []);
  const done = $derived(todos?.filter((t) => t.done_at) ?? []);

  async function refresh() {
    try {
      todos = await listTodos();
      trouble = '';
    } catch {
      trouble = 'Could not reach the server.';
    }
  }

  async function add(event: SubmitEvent) {
    event.preventDefault();
    if (adding || !title.trim()) return;
    adding = true;
    try {
      await addTodo(title);
      title = '';
      await refresh();
    } catch (error) {
      // The words stay in the box so nothing typed is lost.
      trouble = error instanceof Error ? error.message : 'Could not add it.';
    }
    adding = false;
  }

  async function tick(todo: Todo, box: HTMLInputElement) {
    try {
      await setDone(todo.id, box.checked);
      await refresh();
    } catch {
      box.checked = !!todo.done_at;
      trouble = 'Could not save that.';
    }
  }

  let habits = $state<Habit[]>();
  let lastDones = $state<LastDone[]>();
  let kindsTrouble = $state('');
  let habitTitle = $state('');
  let habitPerWeek = $state(7);
  let lastTitle = $state('');
  let lastUsual = $state(5);
  let kindAdding = $state(false);
  let today = $state(dayString(new Date()));

  function dayString(d: Date): string {
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${d.getFullYear()}-${m}-${day}`;
  }

  // The Monday-to-Sunday week around today, in the phone's own calendar.
  function thisWeek(): string[] {
    const now = new Date();
    const monday = new Date(
      now.getFullYear(),
      now.getMonth(),
      now.getDate() - ((now.getDay() + 6) % 7),
    );
    const out: string[] = [];
    for (let i = 0; i < 7; i++) {
      out.push(dayString(new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + i)));
    }
    return out;
  }

  function weekCount(days: string[]): number {
    const week = thisWeek();
    return days.filter((d) => week.includes(d)).length;
  }

  function daysAgo(day: string): number {
    const then = new Date(`${day}T00:00:00`);
    const now = new Date();
    const start = new Date(now.getFullYear(), now.getMonth(), now.getDate());
    return Math.max(0, Math.round((start.getTime() - then.getTime()) / 86400000));
  }

  function describeLast(item: LastDone): string {
    const last = item.days.at(-1);
    if (!last)
      return item.usual_days > 0 ? `usually every ${item.usual_days} days` : 'not done yet';
    const ago = daysAgo(last);
    const when =
      ago === 0 ? 'Did it today' : ago === 1 ? 'Did it 1 day ago' : `Did it ${ago} days ago`;
    if (item.usual_days <= 0) return when;
    const usual = `usually every ${item.usual_days} days`;
    return ago > item.usual_days
      ? `${when} · ${usual} · time to do it again`
      : `${when} · ${usual}`;
  }

  async function refreshKinds() {
    today = dayString(new Date());
    try {
      [habits, lastDones] = await Promise.all([listHabits(), listLastDone()]);
      kindsTrouble = '';
    } catch {
      kindsTrouble = 'Could not reach the server.';
    }
  }

  async function addHabitSubmit(event: SubmitEvent) {
    event.preventDefault();
    if (kindAdding || !habitTitle.trim()) return;
    kindAdding = true;
    try {
      await addHabit(habitTitle, habitPerWeek);
      habitTitle = '';
      await refreshKinds();
    } catch (error) {
      kindsTrouble = error instanceof Error ? error.message : 'Could not add it.';
    }
    kindAdding = false;
  }

  async function tickHabit(habit: Habit, doneToday: boolean) {
    try {
      await setHabitDay(habit.id, today, doneToday);
      await refreshKinds();
    } catch (error) {
      kindsTrouble = error instanceof Error ? error.message : 'Could not save that.';
    }
  }

  async function addLastSubmit(event: SubmitEvent) {
    event.preventDefault();
    if (kindAdding || !lastTitle.trim()) return;
    kindAdding = true;
    try {
      await addLastDone(lastTitle, lastUsual);
      lastTitle = '';
      await refreshKinds();
    } catch (error) {
      kindsTrouble = error instanceof Error ? error.message : 'Could not add it.';
    }
    kindAdding = false;
  }

  async function didLast(item: LastDone, doneToday: boolean) {
    try {
      await setLastDoneDay(item.id, today, doneToday);
      await refreshKinds();
    } catch (error) {
      kindsTrouble = error instanceof Error ? error.message : 'Could not save that.';
    }
  }

  let push = $state<PushInfo>();
  let notifications = $state<PushState>('unsupported');
  let notice = $state('');
  let notifying = $state(false);

  async function loadPush() {
    try {
      push = await pushInfo();
      notifications = await pushState();
    } catch {
      notice = 'Could not reach the server.';
    }
  }

  async function turnOn() {
    if (!push?.public_key) return;
    notifying = true;
    notice = '';
    try {
      const subscription = await enablePush(push.public_key);
      await pushSubscribe(subscription);
      notifications = await pushState();
      notice = 'Notifications are on for this phone.';
    } catch (error) {
      notice = error instanceof Error ? error.message : 'Could not turn notifications on.';
    }
    notifying = false;
  }

  async function turnOff() {
    notifying = true;
    notice = '';
    try {
      const endpoint = await disablePush();
      if (endpoint) await pushUnsubscribe(endpoint);
      notifications = await pushState();
      notice = 'Notifications are off for this phone.';
    } catch {
      notice = 'Could not turn notifications off.';
    }
    notifying = false;
  }

  async function sendTest() {
    notifying = true;
    notice = '';
    try {
      const sent = await pushTest();
      notice =
        sent.sent === 0
          ? 'No phone has notifications on yet.'
          : `Sent to ${sent.sent} ${sent.sent === 1 ? 'phone' : 'phones'}.`;
    } catch (error) {
      notice = error instanceof Error ? error.message : 'Could not send the notification.';
    }
    notifying = false;
  }

  onMount(() => {
    void refresh();
    void refreshKinds();
    void load();
    void loadPush();
    // An installed app is resumed far more often than it is opened.
    const resume = () => {
      if (document.visibilityState !== 'visible') return;
      void refresh();
      void refreshKinds();
      void loadPush();
    };
    document.addEventListener('visibilitychange', resume);
    return () => document.removeEventListener('visibilitychange', resume);
  });
</script>

{#snippet row(todo: Todo)}
  <li>
    <label class={{ done: !!todo.done_at }}>
      <input
        type="checkbox"
        checked={!!todo.done_at}
        onchange={(event) => tick(todo, event.currentTarget)}
      />
      <span>{todo.title}</span>
    </label>
  </li>
{/snippet}

<main>
  <h1>Logbook</h1>

  <form onsubmit={add}>
    <label for="title">New to-do</label>
    <div>
      <input id="title" bind:value={title} maxlength="500" autocomplete="off" />
      <button type="submit" disabled={adding}>Add</button>
    </div>
  </form>
  <p role="alert">{trouble}</p>

  <section aria-labelledby="open">
    <h2 id="open">To-dos</h2>
    {#if !todos}
      <p>Loading.</p>
    {:else if open.length === 0}
      <p>Nothing to do.</p>
    {/if}
    <ul>
      {#each open as todo (todo.id)}{@render row(todo)}{/each}
    </ul>
  </section>

  {#if done.length > 0}
    <section aria-labelledby="done">
      <h2 id="done">Done</h2>
      <ul>
        {#each done as todo (todo.id)}{@render row(todo)}{/each}
      </ul>
    </section>
  {/if}

  <section aria-labelledby="habits">
    <h2 id="habits">Habits</h2>
    <form onsubmit={addHabitSubmit}>
      <label for="habit-title">New habit</label>
      <div>
        <input id="habit-title" bind:value={habitTitle} maxlength="500" autocomplete="off" />
      </div>
      <div class="second">
        <label class="inline" for="habit-per-week">Times a week</label>
        <select id="habit-per-week" bind:value={habitPerWeek}>
          {#each [1, 2, 3, 4, 5, 6, 7] as n (n)}
            <option value={n}>{n}</option>
          {/each}
        </select>
        <button type="submit" disabled={kindAdding}>Add</button>
      </div>
    </form>
    {#if !habits}
      <p>Loading.</p>
    {:else if habits.length === 0}
      <p>No habits yet.</p>
    {/if}
    <ul>
      {#each habits ?? [] as habit (habit.id)}
        <li class="kind">
          <div>
            <span>{habit.title}</span>
            <small>{weekCount(habit.days)} of {habit.per_week} this week</small>
          </div>
          <button type="button" onclick={() => tickHabit(habit, !habit.days.includes(today))}>
            {habit.days.includes(today) ? 'Undo today' : 'Tick today'}
          </button>
        </li>
      {/each}
    </ul>
  </section>

  <section aria-labelledby="last-done">
    <h2 id="last-done">Last done</h2>
    <form onsubmit={addLastSubmit}>
      <label for="last-title">New last done</label>
      <div>
        <input id="last-title" bind:value={lastTitle} maxlength="500" autocomplete="off" />
      </div>
      <div class="second">
        <label class="inline" for="last-usual">Usually every (days)</label>
        <input
          id="last-usual"
          type="number"
          min="0"
          max="3650"
          bind:value={lastUsual}
          inputmode="numeric"
        />
        <button type="submit" disabled={kindAdding}>Add</button>
      </div>
    </form>
    {#if !lastDones}
      <p>Loading.</p>
    {:else if lastDones.length === 0}
      <p>Nothing here yet.</p>
    {/if}
    <ul>
      {#each lastDones ?? [] as item (item.id)}
        <li class="kind">
          <div>
            <span>{item.title}</span>
            <small>{describeLast(item)}</small>
          </div>
          <button type="button" onclick={() => didLast(item, !item.days.includes(today))}>
            {item.days.includes(today) ? 'Undo today' : 'Did it'}
          </button>
        </li>
      {/each}
    </ul>
  </section>
  <p role="alert">{kindsTrouble}</p>

  <section aria-labelledby="notifications">
    <h2 id="notifications">Notifications</h2>
    {#if !push}
      <p>Loading.</p>
    {:else if !push.enabled}
      <p>Notifications are not set up on this install.</p>
    {:else if notifications === 'unsupported'}
      <p>This browser cannot show notifications.</p>
    {:else if notifications === 'install-first'}
      <p>Add Logbook to your Home Screen first, then turn notifications on from there.</p>
    {:else if notifications === 'denied'}
      <p>Allow notifications for Logbook in your browser or phone settings.</p>
    {:else if notifications === 'off'}
      <p>Turn them on to get a test notification on this phone.</p>
      <button type="button" onclick={turnOn} disabled={notifying}>Turn on notifications</button>
    {:else}
      <p>Notifications are on for this phone.</p>
      <button type="button" onclick={sendTest} disabled={notifying}>
        Send a test notification
      </button>
      <button type="button" onclick={turnOff} disabled={notifying}>Turn off</button>
    {/if}
    <p role="status">{notice}</p>
  </section>

  <section aria-labelledby="updates">
    <h2 id="updates">Updates</h2>
    <p role="status">{problem || (updates ? describeUpdate(updates) : 'Loading.')}</p>
    <button type="button" onclick={() => ask('check')} disabled={!updates?.installed}>Check</button>
    <button
      type="button"
      onclick={() => ask('apply')}
      disabled={!updates?.installed || !updates.available?.update_available}
    >
      Update
    </button>
    <p><small>Build {version}</small></p>
  </section>
</main>

<style>
  :global(body) {
    margin: 0;
    background: #101014;
    color: #f2f2f5;
    font-family: system-ui, sans-serif;
  }
  main {
    max-width: 36rem;
    margin: 0 auto;
    padding: max(1rem, env(safe-area-inset-top)) max(1rem, env(safe-area-inset-right))
      max(2rem, env(safe-area-inset-bottom)) max(1rem, env(safe-area-inset-left));
  }
  h2 {
    font-weight: 400;
    font-size: 1.25rem;
  }
  form > div {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    margin-top: 0.25rem;
  }
  form > div.second select {
    flex: 0 0 auto;
  }
  form input,
  form select {
    flex: 1;
    min-width: 0;
    min-height: 44px;
    padding: 0 0.75rem;
    /* 16px or more, or iPhone zooms the page on focus. */
    font: inherit;
    background: #1c1c22;
    color: inherit;
    border: 1px solid #8a8a94;
    border-radius: 4px;
  }
  form .inline {
    flex: none;
    align-self: center;
    font-size: 0.875rem;
  }
  form input[type='number'] {
    flex: none;
    width: 5rem;
  }
  li.kind {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    min-height: 44px;
  }
  li.kind div {
    display: flex;
    flex-direction: column;
    overflow-wrap: anywhere;
  }
  li.kind small {
    color: #a0a0aa;
  }
  ul {
    list-style: none;
    padding: 0;
  }
  li label {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    min-height: 44px;
    overflow-wrap: anywhere;
  }
  li input {
    flex: none;
    width: 1.5rem;
    height: 1.5rem;
    accent-color: #7a5cd6;
  }
  .done {
    color: #a0a0aa;
    text-decoration: line-through;
  }
  [role='alert'] {
    color: #ffb4ab;
  }
  section[aria-labelledby='habits'],
  section[aria-labelledby='last-done'],
  section[aria-labelledby='notifications'],
  section[aria-labelledby='updates'] {
    margin-top: 3rem;
    border-top: 1px solid #34343c;
  }
  input:focus-visible {
    outline: 3px solid #7a5cd6;
    outline-offset: 2px;
  }
  h1 {
    font-weight: 300;
    font-size: 2.5rem;
    border-bottom: 4px solid #7a5cd6;
  }
  button {
    min-height: 44px;
    min-width: 6rem;
    margin-right: 0.5rem;
    font: inherit;
  }
  button:focus-visible {
    outline: 3px solid #7a5cd6;
    outline-offset: 2px;
  }
</style>
