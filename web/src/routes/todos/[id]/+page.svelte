<script lang="ts">
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { deleteTodo, editTodo, setDone, type TodoFields } from '../../../lib/api';
  import { addDays, dueLabel } from '../../../lib/dates';
  import { app } from '../../../lib/store.svelte';
  import { splitTitle } from '../../../lib/view';
  import BackBar from '../../../lib/components/BackBar.svelte';
  import ConfirmDelete from '../../../lib/components/ConfirmDelete.svelte';
  import Segmented from '../../../lib/components/Segmented.svelte';
  import Toggle from '../../../lib/components/Toggle.svelte';

  const todo = $derived(app.todos.find((t) => t.id === page.params.id));
  let confirming = $state(false);

  const save = (fields: TodoFields) => {
    const { id } = todo!;
    return app.run(() => editTodo(id, fields));
  };

  function mark() {
    const { id, done_at } = todo!;
    const next = !done_at;
    void app.run(() => setDone(id, next), {
      text: next ? 'Done. Nice.' : 'Back on the list.',
      undo: () => setDone(id, !next),
    });
  }

  function tomorrow() {
    const { id, due_on } = todo!;
    void app.run(() => editTodo(id, { due_on: addDays(app.today, 1) }), {
      text: 'Moved to tomorrow.',
      undo: () => editTodo(id, { due_on: due_on ?? '' }),
    });
  }

  async function remove() {
    const { id } = todo!;
    confirming = false;
    await goto(resolve('/todos'));
    await app.run(() => deleteTodo(id), { text: 'Deleted.' });
  }
</script>

<svelte:head><title>{todo?.title ?? 'To-do'} · Logbook</title></svelte:head>

<div class="page narrow">
  <BackBar to="/todos" label="To-do" />
  {#if todo}
    {const head = $derived(splitTitle(todo.title))}
    <h1 class="headline">{head[0]} <span>{head[1]}</span></h1>
    <p class="sub">
      {todo.done_at
        ? 'Done'
        : todo.due_on && todo.due_on > addDays(app.today, 1)
          ? `Due ${dueLabel(todo.due_on, app.today)}`
          : dueLabel(todo.due_on, app.today)}
    </p>

    <div class="card">
      <label class="field">
        Name
        <input
          class="input"
          maxlength="500"
          value={todo.title}
          onchange={(event) => save({ title: event.currentTarget.value })}
        />
      </label>
      <label class="field">
        Due
        <input
          class="input"
          type="date"
          value={todo.due_on ?? ''}
          onchange={(event) => save({ due_on: event.currentTarget.value })}
        />
      </label>
    </div>

    <div class="card">
      <div class="cardhead">
        <h2 class="kicker">Weight</h2>
        <span class="cardmeta">
          {todo.weight_suggested ? 'suggested, not forced' : 'yours to set'}
        </span>
      </div>
      <Segmented
        label="Weight"
        value={todo.weight ?? 0}
        options={[
          { value: 0, text: 'None' },
          { value: 1, text: 'Light' },
          { value: 2, text: 'Medium' },
          { value: 3, text: 'Heavy' },
        ]}
        onchange={(weight) => save({ weight, weight_suggested: false })}
      />
    </div>

    <div class="card">
      <Toggle
        label="Pin to the top"
        detail="Keep it in front of you"
        checked={!!todo.pinned}
        onchange={(pinned) => save({ pinned })}
      />
    </div>

    <div class="card">
      <div class="cardhead">
        <h2 class="kicker">Details</h2>
        <span class="cardmeta">optional</span>
      </div>
      <label class="field">
        First step
        <input
          class="input"
          maxlength="500"
          value={todo.first_step ?? ''}
          onchange={(event) => save({ first_step: event.currentTarget.value })}
        />
      </label>
      <label class="field">
        Notes
        <textarea
          class="input"
          rows="3"
          maxlength="2000"
          value={todo.notes ?? ''}
          onchange={(event) => save({ notes: event.currentTarget.value })}></textarea>
      </label>
      <button type="button" class="ghost wide" onclick={() => (app.detailing = todo)}>
        Add details with a few questions
      </button>
    </div>

    <div class="spacer"></div>
    <div class="actions">
      <button type="button" class="primary" onclick={mark}>
        {todo.done_at ? 'Not done yet' : 'Mark done'}
      </button>
      {#if !todo.done_at}
        <button type="button" class="ghost" onclick={tomorrow}>Move to tomorrow</button>
      {/if}
      <button type="button" class="textbtn coral" onclick={() => (confirming = true)}>
        Delete this to-do
      </button>
    </div>
    {#if confirming}
      <ConfirmDelete what={todo.title} onkeep={() => (confirming = false)} ondelete={remove} />
    {/if}
  {:else if app.loaded}
    <p class="empty">That to-do is gone.</p>
  {:else}
    <p class="empty">Loading.</p>
  {/if}
</div>

<style>
  h2 {
    margin: 0;
  }
  .card .field + .field {
    margin-top: 8px;
  }
  .wide {
    width: 100%;
    margin-top: 10px;
  }
</style>
