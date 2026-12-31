<script lang="ts">
  import { resolve } from '$app/paths';
  import { setDone, type Todo } from '../api';
  import { dueLabel } from '../dates';
  import { app } from '../store.svelte';
  import { doneDay } from '../view';
  import Meter from './Meter.svelte';

  let { todo }: { todo: Todo } = $props();
  const done = $derived(!!todo.done_at);
  const when = $derived(
    done ? (doneDay(todo) === app.today ? 'Done today' : 'Done') : dueLabel(todo.due_on, app.today),
  );

  function tick() {
    const { id } = todo;
    const next = !done;
    void app.run(() => setDone(id, next), {
      text: next ? 'Done. Nice.' : 'Back on the list.',
      undo: () => setDone(id, !next),
    });
  }
</script>

<li class="rowitem">
  <button
    type="button"
    class={['tick', { done }]}
    role="checkbox"
    aria-checked={done}
    aria-label={todo.title}
    onclick={tick}
  >
    <span></span>
  </button>
  <a class="grow rowlink" href={resolve('/todos/[id]', { id: todo.id })}>
    <div class={['tt', { struck: done }]}>{todo.title}</div>
    <div class="meta">{when}</div>
  </a>
  {#if todo.weight}<Meter weight={todo.weight} />{/if}
</li>

<style>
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
  span {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    border: 2px solid var(--indigo);
  }
  .done span {
    background: var(--indigo);
  }
  .struck {
    text-decoration: line-through;
    color: var(--muted);
  }
</style>
