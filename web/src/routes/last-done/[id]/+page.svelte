<script lang="ts">
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { X } from '@lucide/svelte';
  import { deleteLastDone, editLastDone, setLastDoneDay } from '../../../lib/api';
  import { ago, longDate } from '../../../lib/dates';
  import { app } from '../../../lib/store.svelte';
  import { splitTitle } from '../../../lib/view';
  import BackBar from '../../../lib/components/BackBar.svelte';
  import ConfirmDelete from '../../../lib/components/ConfirmDelete.svelte';
  import LastCard from '../../../lib/components/LastCard.svelte';

  const item = $derived(app.lastDones.find((l) => l.id === page.params.id));
  const history = $derived(item ? [...item.days].reverse() : []);
  let confirming = $state(false);
  let earlier = $state('');

  // Only what changed is sent, so a second edit cannot put the first one back.
  const save = (fields: Parameters<typeof editLastDone>[1]) => {
    const { id } = item!;
    return app.run(() => editLastDone(id, fields));
  };

  function mark(day: string, done: boolean, text: string) {
    const { id } = item!;
    return app.run(() => setLastDoneDay(id, day, done), {
      text,
      undo: () => setLastDoneDay(id, day, !done),
    });
  }

  async function remove() {
    const { id } = item!;
    confirming = false;
    await goto(resolve('/last-done'));
    await app.run(() => deleteLastDone(id), { text: 'Deleted.' });
  }
</script>

<svelte:head><title>{item?.title ?? 'Last done'} · Logbook</title></svelte:head>

<div class="page narrow">
  <BackBar to="/last-done" label="Last done" />
  {#if item}
    {const head = $derived(splitTitle(item.title))}
    <h1 class="headline">{head[0]} <span>{head[1]}</span></h1>
    <LastCard {item} />
    <div class="card">
      <label class="field">
        Name
        <input
          class="input"
          maxlength="500"
          value={item.title}
          onchange={(event) => save({ title: event.currentTarget.value })}
        />
      </label>
      <label class="field">
        Usually every how many days? 0 for no usual gap
        <input
          class="input"
          type="number"
          min="0"
          max="3650"
          inputmode="numeric"
          value={item.usual_days}
          onchange={(event) => save({ usual_days: event.currentTarget.valueAsNumber || 0 })}
        />
      </label>
    </div>
    <div class="card">
      <div class="cardhead"><h2 class="kicker">History</h2></div>
      <form
        class="inline"
        onsubmit={async (event) => {
          event.preventDefault();
          if (earlier && (await mark(earlier, true, 'Added to the history.'))) earlier = '';
        }}
      >
        <input
          class="input"
          type="date"
          max={app.today}
          aria-label="An earlier day"
          bind:value={earlier}
        />
        <button type="submit" class="ghost" disabled={!earlier}>Add day</button>
      </form>
      <ul class="rows">
        {#each history as day (day)}
          <li class="rowitem">
            <div class="grow">
              <div class="tt">{longDate(day)}</div>
              <div class="meta">{ago(day, app.today)}</div>
            </div>
            <button
              type="button"
              class="textbtn"
              aria-label="Take back {longDate(day)}"
              onclick={() => mark(day, false, 'Taken back.')}
            >
              <X size={16} />
            </button>
          </li>
        {:else}
          <li class="empty">Not done yet.</li>
        {/each}
      </ul>
    </div>
    <div>
      <button type="button" class="textbtn coral" onclick={() => (confirming = true)}>
        Delete this item
      </button>
    </div>
    {#if confirming}
      <ConfirmDelete what={item.title} onkeep={() => (confirming = false)} ondelete={remove} />
    {/if}
  {:else}
    <p class="empty">{app.loaded ? 'That item is gone.' : 'Loading.'}</p>
  {/if}
</div>

<style>
  h2 {
    margin: 0;
  }
  .field + .field {
    margin-top: 8px;
  }
</style>
