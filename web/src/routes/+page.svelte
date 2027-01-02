<script lang="ts">
  import { resolve } from '$app/paths';
  import {
    ArrowDown,
    ArrowRight,
    ArrowUp,
    Check,
    ChevronRight,
    Clock,
    GripVertical,
    Plus,
    Repeat2,
    Sparkles,
    X,
  } from '@lucide/svelte';
  import { setDone, type WidgetName } from '../lib/api';
  import { addDays, dueLabel, longDate, monthName, monthOf, weekDays } from '../lib/dates';
  import { app } from '../lib/store.svelte';
  import {
    doneCount,
    doneDay,
    groupTodos,
    isDue,
    nextInLoop,
    openForToday,
    pinnedTodo,
    receipt,
    suggestion,
  } from '../lib/view';
  import HabitRow from '../lib/components/HabitRow.svelte';
  import LastCard from '../lib/components/LastCard.svelte';
  import MoodFace from '../lib/components/MoodFace.svelte';
  import PageHead from '../lib/components/PageHead.svelte';
  import TodoRow from '../lib/components/TodoRow.svelte';
  import TopBar from '../lib/components/TopBar.svelte';

  const titles: Record<WidgetName, string> = {
    pinned: 'Pinned item',
    week: 'This week',
    first: 'First things first',
    today: 'Today',
    again: 'Time to do again',
    suggestion: 'Suggestion',
    goal: 'Goal spotlight',
    checkin: 'Monthly check-in',
    mood: 'Mood',
  };
  // On a computer these sit in the narrow column.
  const side: WidgetName[] = ['suggestion', 'goal', 'checkin', 'mood'];
  const everything = Object.keys(titles) as WidgetName[];

  const data = $derived({
    todos: app.recent,
    habits: app.habits,
    lastDones: app.lastDones,
    goals: app.goals,
  });
  const groups = $derived(groupTodos(app.todos, app.today));
  const front = $derived(pinnedTodo(app.todos, app.today));
  const list = $derived(openForToday(app.todos, app.today));
  const daily = $derived(app.habits.filter((h) => h.per_week === 7));
  const dailyDone = $derived(daily.filter((h) => h.days.includes(app.today)).length);
  const due = $derived(
    app.lastDones.filter((l) => isDue(l, app.today) || l.days.at(-1) === app.today),
  );
  const doneToday = $derived(app.recent.filter((t) => doneDay(t) === app.today).length);
  const week = $derived(weekDays(app.today));
  const thisWeek = $derived(doneCount(data, week[0]!, week[6]!));
  const lastWeek = $derived(doneCount(data, addDays(week[0]!, -7), addDays(week[0]!, -1)));
  const spotlight = $derived(app.goals.find((g) => g.kind === 'yearly') ?? app.goals[0]);
  const month = $derived(monthOf(app.today));
  const monthTotal = $derived(receipt(month, data).total);
  const full = $derived(groups.today.length >= 4);

  let dismissed = $state(localStorage.getItem('logbook-not-today'));
  const idea = $derived(
    dismissed === app.today ? undefined : suggestion(app.todos, app.goals, app.mood),
  );
  function notToday() {
    dismissed = app.today;
    localStorage.setItem('logbook-not-today', app.today);
  }

  function diff(now: number, before: number): string {
    const n = now - before;
    if (n === 0) return 'Same as last week';
    return `${n > 0 ? '+' : ''}${n} from last week`;
  }

  let arranging = $state(false);
  let draft = $state<WidgetName[]>([]);
  let dragging = $state<WidgetName>();

  function arrange() {
    draft = [...app.settings.widgets];
    arranging = true;
  }
  async function done() {
    if (await app.change({ widgets: draft })) arranging = false;
  }
  function move(name: WidgetName, to: number) {
    const rest = draft.filter((w) => w !== name);
    rest.splice(Math.max(0, Math.min(to, rest.length)), 0, name);
    draft = rest;
  }
  // Pointer events, so dragging works with a finger as well as a mouse.
  function drag(event: PointerEvent) {
    if (!dragging) return;
    const over = document
      .elementFromPoint(event.clientX, event.clientY)
      ?.closest<HTMLElement>('[data-widget]')?.dataset.widget as WidgetName | undefined;
    if (over && over !== dragging) move(dragging, draft.indexOf(over));
  }

  const main = $derived(app.settings.widgets.filter((w) => !side.includes(w)));
  const aside = $derived(app.settings.widgets.filter((w) => side.includes(w)));
  // The two stat cards share a row when they are next to each other.
  function rows(names: WidgetName[]): WidgetName[][] {
    const stat = (w?: WidgetName) => w === 'pinned' || w === 'week';
    const out: WidgetName[][] = [];
    for (const name of names) {
      const last = out.at(-1);
      if (stat(name) && last?.length === 1 && stat(last[0])) last.push(name);
      else out.push([name]);
    }
    return out;
  }

  let phone = $state(true);
  function watchWidth() {
    const wide = window.matchMedia('(min-width: 900px)');
    const read = () => (phone = !wide.matches);
    read();
    wide.addEventListener('change', read);
    return () => wide.removeEventListener('change', read);
  }
</script>

<svelte:head><title>Today · Logbook</title></svelte:head>

{#snippet ticks(filled: number)}
  <div class="ticks" aria-hidden="true">
    {#each [0, 1, 2, 3, 4, 5, 6, 7] as n (n)}<i class={{ on: n < filled }}></i>{/each}
  </div>
{/snippet}

{#snippet widget(name: WidgetName)}
  {#if name === 'pinned'}
    {#if front}
      {const todo = $derived(front.todo)}
      <div class="grad orange">
        <div class="gradtop">
          <span class="gradlabel">{front.pinned ? 'Pinned' : 'Next up'}</span>
          {#if todo.weight}<span class="gpill">
              {['', 'Light', 'Medium', 'Heavy'][todo.weight]}
            </span>{/if}
        </div>
        <a class="gradbig" href={resolve('/todos/[id]', { id: todo.id })}>{todo.title}</a>
        <div class="gradbottom">
          <span>{dueLabel(todo.due_on, app.today)}</span>
          <button
            type="button"
            class="gradbtn"
            aria-label="Tick off {todo.title}"
            onclick={() =>
              app.run(() => setDone(todo.id, true), {
                text: 'Done. Nice.',
                undo: () => setDone(todo.id, false),
              })}
          >
            <span><Check size={15} aria-hidden="true" /></span>
          </button>
        </div>
        {@render ticks(Math.round(((todo.weight ?? 0) * 8) / 3))}
      </div>
    {:else}
      <div class="grad orange">
        <span class="gradlabel">Pinned</span>
        <div class="gradbig">Nothing pressing</div>
        <div class="gradbottom"><span>Pin a to-do to keep it here</span></div>
      </div>
    {/if}
  {:else if name === 'week'}
    <a class="grad green" href={resolve('/check-in')}>
      <div class="gradtop">
        <span class="gradlabel">This week</span>
        {#if thisWeek > 0}<span class="gpill">Nice</span>{/if}
      </div>
      <div class="gradbig">
        <span class="num">{thisWeek}</span>
        <small>{thisWeek === 1 ? 'thing done' : 'things done'}</small>
      </div>
      <div class="gradbottom"><span>{diff(thisWeek, lastWeek)}</span></div>
      {@render ticks(thisWeek)}
    </a>
  {:else if name === 'first'}
    <section class="card" aria-label={titles.first}>
      <div class="cardhead">
        <h2 class="kicker">{titles.first}</h2>
        <a class="linkbtn" href={resolve('/habits')} aria-label="Open habits">
          {daily.length ? `${dailyDone} of ${daily.length}` : 'Habits'}<ChevronRight size={13} />
        </a>
      </div>
      {#each daily as habit (habit.id)}<HabitRow {habit} />{:else}
        <p class="empty">A habit for every day shows up here.</p>
      {/each}
    </section>
  {:else if name === 'today'}
    <section class="card" aria-label={titles.today}>
      <div class="cardhead">
        <h2 class="kicker">Today</h2>
        <a class="linkbtn" href={resolve('/todos')} aria-label="Open all to-dos">
          {groups.open} open<ChevronRight size={13} />
        </a>
      </div>
      <ul class="rows">
        {#each list as todo (todo.id)}<TodoRow {todo} />{:else}
          <li class="empty">{groups.open ? 'Nothing else for today.' : 'Nothing to do.'}</li>
        {/each}
      </ul>
    </section>
  {:else if name === 'again'}
    {#each due as item (item.id)}<LastCard {item} compact />{/each}
  {:else if name === 'suggestion'}
    {#if idea}
      <div class="card suggest">
        <span class="spark" aria-hidden="true"><Sparkles size={13} /></span>
        <a
          class="grow rowlink"
          href={idea.about === 'todo'
            ? resolve('/todos/[id]', { id: idea.id })
            : resolve('/goals/[id]', { id: idea.id })}
        >
          <div class="tt">{idea.title}</div>
          <div class="meta">{idea.why}</div>
        </a>
        <button type="button" class="textbtn" onclick={notToday}>Not today</button>
      </div>
    {/if}
  {:else if name === 'goal'}
    <section class="card" aria-label={titles.goal}>
      <div class="cardhead">
        <h2 class="kicker">{titles.goal}</h2>
        {#if spotlight}
          <a class="linkbtn" href={resolve('/goals/[id]', { id: spotlight.id })}>
            Open goal<ChevronRight size={13} />
          </a>
        {:else}
          <a class="linkbtn" href={resolve('/goals')}>Goals<ChevronRight size={13} /></a>
        {/if}
      </div>
      {#if spotlight}
        <div class="tt">{spotlight.title}</div>
        {#if nextInLoop(spotlight)}
          <div class="meta">Next in the loop: {nextInLoop(spotlight)}</div>
        {/if}
        {#if spotlight.entries[0]}
          <div class="meta">Last thing: {spotlight.entries[0].title}</div>
        {/if}
      {:else}
        <p class="empty">No goals yet.</p>
      {/if}
    </section>
  {:else if name === 'checkin'}
    <section class="card" aria-label={titles.checkin}>
      <div class="cardhead">
        <h2 class="kicker">{monthName(month)}</h2>
        <a class="linkbtn" href={resolve('/check-in')}>See the receipt<ChevronRight size={13} /></a>
      </div>
      <p><span class="total">{monthTotal}</span> <span class="meta">done this month</span></p>
    </section>
  {:else if name === 'mood'}
    <button type="button" class="card moodcard" onclick={() => (app.askingMood = true)}>
      <MoodFace value={app.mood} size={32} />
      <span class="grow">
        <span class="tt">How are you feeling?</span>
        <span class="meta">{app.mood === undefined ? 'Not rated today' : `${app.mood} today`}</span>
      </span>
    </button>
  {/if}
{/snippet}

{#snippet stack(names: WidgetName[])}
  {#each rows(names) as row (row[0])}
    {#if row.length === 2 || row[0] === 'pinned' || row[0] === 'week'}
      <div class={['gradrow', { single: row.length === 1 }]}>
        {#each row as name (name)}{@render widget(name)}{/each}
      </div>
    {:else}
      {@render widget(row[0]!)}
    {/if}
  {/each}
{/snippet}

<div class="page" {@attach watchWidth}>
  {#if arranging}
    <div class="toprow">
      <button type="button" class="textbtn" onclick={() => (arranging = false)}>Cancel</button>
      <span class="kicker">Arrange</span>
      <button type="button" class="ghost" onclick={done}>Done</button>
    </div>
    <h1 class="headline">Move things <span>around</span></h1>
    <p class="sub">Drag a widget by its handle or use the arrows. Add new ones below.</p>
    <ol class="rows arrange">
      {#each draft as name, i (name)}
        <li class={['widget', { dragging: dragging === name }]} data-widget={name}>
          <span
            class="grip"
            aria-hidden="true"
            onpointerdown={(event) => {
              dragging = name;
              event.currentTarget.setPointerCapture(event.pointerId);
            }}
            onpointermove={drag}
            onpointerup={() => (dragging = undefined)}
            onpointercancel={() => (dragging = undefined)}
          >
            <GripVertical size={18} />
          </span>
          <span class="grow tt">{titles[name]}</span>
          <button
            type="button"
            class="textbtn"
            aria-label="Move {titles[name]} up"
            disabled={i === 0}
            onclick={() => move(name, i - 1)}
          >
            <ArrowUp size={16} />
          </button>
          <button
            type="button"
            class="textbtn"
            aria-label="Move {titles[name]} down"
            disabled={i === draft.length - 1}
            onclick={() => move(name, i + 1)}
          >
            <ArrowDown size={16} />
          </button>
          <button
            type="button"
            class="textbtn"
            aria-label="Remove {titles[name]}"
            onclick={() => (draft = draft.filter((w) => w !== name))}
          >
            <X size={16} />
          </button>
        </li>
      {/each}
    </ol>
    {#if draft.length < everything.length}
      <div class="card">
        <div class="cardhead">
          <h2 class="kicker">Add a widget</h2>
          <span class="cardmeta">tap to add</span>
        </div>
        <div class="options">
          {#each everything.filter((w) => !draft.includes(w)) as name (name)}
            <button type="button" class="option" onclick={() => (draft = [...draft, name])}>
              {titles[name]}
            </button>
          {/each}
        </div>
      </div>
    {/if}
  {:else}
    <TopBar add="todo">
      {#snippet extra()}
        <button
          type="button"
          class="iconbtn"
          aria-label="Arrange widgets"
          disabled={!app.loaded}
          onclick={arrange}
        >
          <GripVertical size={20} />
        </button>
      {/snippet}
    </TopBar>
    <PageHead
      kicker={longDate(app.today)}
      lead={full ? 'A full' : 'Today'}
      tail={full ? 'day' : 'overview'}
    >
      {#snippet actions()}
        <button type="button" class="ghost" disabled={!app.loaded} onclick={arrange}>
          Arrange
        </button>
        <button type="button" class="primary" onclick={() => (app.adding = 'todo')}>
          <Plus size={16} />Add
        </button>
      {/snippet}
    </PageHead>

    <div class="chips">
      <button type="button" class="chip" onclick={() => (app.askingMood = true)}>
        <span class="chipicon"><MoodFace value={app.mood} size={16} /></span>
        <span>
          <span class="chiplabel">Mood</span>
          <span class="chipval">{app.mood ?? 'Not rated'}</span>
        </span>
      </button>
      <a class="chip" href={resolve('/todos')}>
        <span class="chipicon"><Clock size={13} aria-hidden="true" /></span>
        <span>
          <span class="chiplabel">Due</span>
          <span class="chipval">{groups.today.length} <small>today</small></span>
        </span>
      </a>
      <a class="chip" href={resolve('/todos')}>
        <span class="chipicon"><Check size={13} aria-hidden="true" /></span>
        <span>
          <span class="chiplabel">Done</span>
          <span class="chipval">{doneToday} <small>today</small></span>
        </span>
      </a>
      {#if !phone}
        <a class="chip" href={resolve('/check-in')}>
          <span class="chipicon"><Repeat2 size={13} aria-hidden="true" /></span>
          <span>
            <span class="chiplabel">Check-ins</span>
            <span class="chipval">
              {app.moods.filter((m) => m.day.startsWith(month)).length}
              <small>this month</small>
            </span>
          </span>
        </a>
      {/if}
    </div>

    {#if !app.loaded}
      <p class="empty">Loading.</p>
    {:else if phone}
      {@render stack(app.settings.widgets)}
    {:else}
      <div class="columns">
        <div class="column">{@render stack(main)}</div>
        <div class="column">{@render stack(aside)}</div>
      </div>
    {/if}
    {#if app.loaded && app.settings.widgets.length === 0}
      <p class="empty">
        Your dashboard is empty.
        <button type="button" class="textbtn" onclick={arrange}>
          Add a widget<ArrowRight size={14} />
        </button>
      </p>
    {/if}
  {/if}
</div>

<style>
  .chips {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 6px;
  }
  .chip {
    display: flex;
    align-items: center;
    gap: 7px;
    min-width: 0;
    min-height: 52px;
    padding: 7px 8px;
    border-radius: 16px;
    background: var(--card);
    border: 1px solid var(--line);
    text-align: left;
    text-decoration: none;
  }
  .chip > span:last-child {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .chipicon {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background: var(--chip);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
  }
  .chiplabel {
    font: 600 9.5px/1.2 var(--body);
    letter-spacing: 0.1em;
    text-transform: uppercase;
    color: var(--muted);
  }
  .chipval {
    font: 600 14px/1.25 var(--body);
    white-space: nowrap;
  }
  .chipval small {
    font-weight: 400;
    font-size: 11px;
    color: var(--muted);
  }
  .gradrow {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }
  .gradrow.single {
    grid-template-columns: minmax(0, 1fr);
  }
  .grad {
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-height: 134px;
    padding: 12px 12px 10px;
    border-radius: 20px;
    color: #fff;
    text-decoration: none;
  }
  .orange {
    background: linear-gradient(135deg, #cf4a0c 0%, #bd250a 55%, #741100 100%);
  }
  .green {
    background: linear-gradient(135deg, #3f8a2a 0%, #2b7536 55%, #0f4f31 100%);
  }
  .gradtop {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }
  .gradlabel {
    font: 600 10px var(--body);
    letter-spacing: 0.11em;
    text-transform: uppercase;
  }
  .gpill {
    padding: 3px 8px;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.2);
    font: 600 9.5px var(--body);
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }
  .gradbig {
    margin-top: 4px;
    font: 600 19px/1.15 var(--display);
    letter-spacing: -0.2px;
    text-decoration: none;
    overflow-wrap: anywhere;
  }
  .num {
    display: block;
    font-size: 31px;
    line-height: 1;
  }
  .gradbig small {
    display: block;
    font: 500 11px var(--body);
  }
  .gradbottom {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 6px;
    margin-top: auto;
    font-size: 11.5px;
  }
  .gradbtn {
    width: 44px;
    height: 44px;
    margin: -20px -8px -12px 0;
    border: 0;
    background: transparent;
    color: #fff;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    flex: none;
  }
  .gradbtn span {
    width: 28px;
    height: 28px;
    border: 1.5px solid rgba(255, 255, 255, 0.7);
    border-radius: 50%;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
  .ticks {
    display: flex;
    gap: 3px;
    padding-top: 3px;
  }
  .ticks i {
    height: 4px;
    flex: 1;
    border-radius: 2px;
    background: rgba(255, 255, 255, 0.28);
  }
  .ticks i.on {
    background: rgba(255, 255, 255, 0.95);
  }
  h2.kicker {
    margin: 0;
  }
  .suggest {
    display: flex;
    align-items: center;
    gap: 9px;
  }
  .spark {
    width: 26px;
    height: 26px;
    border-radius: 50%;
    background: var(--chip);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
  }
  .total {
    font: 700 34px var(--display);
    letter-spacing: -1px;
  }
  .moodcard {
    display: flex;
    align-items: center;
    gap: 12px;
    text-align: left;
    width: 100%;
  }
  .moodcard .grow {
    display: flex;
    flex-direction: column;
  }
  .arrange {
    display: flex;
    flex-direction: column;
    gap: 9px;
  }
  .widget {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 6px 8px;
    border: 1.5px dashed var(--edge);
    border-radius: 18px;
    background: var(--card);
  }
  .widget.dragging {
    border-color: var(--accent);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.18);
  }
  .grip {
    width: 44px;
    height: 44px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--muted);
    cursor: grab;
    touch-action: none;
  }
  .options {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .option {
    min-height: 44px;
    padding: 8px 12px;
    border: 0;
    border-radius: 999px;
    background: var(--chip);
    font-size: 13px;
  }
  @media (min-width: 900px) {
    .chips {
      grid-template-columns: repeat(4, minmax(0, 1fr));
      gap: 8px;
    }
    .chip {
      min-height: 64px;
      padding: 10px 12px;
      border-radius: 18px;
      gap: 10px;
    }
    .chipval {
      font-size: 18px;
    }
    .grad {
      min-height: 146px;
      padding: 16px 16px 12px;
      border-radius: 22px;
    }
    .gradbig {
      font-size: 23px;
    }
    .num {
      font-size: 36px;
    }
  }
</style>
