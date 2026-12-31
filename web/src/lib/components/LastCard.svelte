<script lang="ts">
  import { resolve } from '$app/paths';
  import { Repeat2 } from '@lucide/svelte';
  import { setLastDoneDay, type LastDone } from '../api';
  import { ago } from '../dates';
  import { app } from '../store.svelte';
  import { isDue, lastDay } from '../view';

  // Compact on the dashboard, with the big "days ago" on its own page.
  let { item, compact = false }: { item: LastDone; compact?: boolean } = $props();
  const last = $derived(lastDay(item));
  const due = $derived(isDue(item, app.today));
  const today = $derived(last === app.today);
  const usual = $derived(item.usual_days ? `usually every ${item.usual_days} days` : '');
  const when = $derived(last ? ago(last, app.today) : 'Not done yet');

  function did() {
    const { id } = item;
    const day = app.today;
    void app.run(() => setLastDoneDay(id, day, true), {
      text: 'Noted for today.',
      undo: () => setLastDoneDay(id, day, false),
    });
  }
</script>

<div class={['card', { due, compact }]}>
  <div class="rowitem">
    {#if !compact}
      <span class="mark" aria-hidden="true"><Repeat2 size={15} /></span>
    {/if}
    <a class="grow rowlink" href={resolve('/last-done/[id]', { id: item.id })}>
      <div class="tt">{item.title}</div>
      <div class="meta">{compact ? [when, usual].filter(Boolean).join(' · ') : usual}</div>
    </a>
    <button type="button" class="amberbtn" onclick={did} disabled={today}>
      {today ? 'Done today' : 'Did it'}
    </button>
  </div>
  {#if !compact}
    <div class="when">
      <span class="big">{when}</span>
      {#if due}<span class="pill amber">time to do it again</span>{/if}
    </div>
  {/if}
</div>

<style>
  .due {
    border-color: color-mix(in srgb, var(--amber) 45%, var(--line));
  }
  .compact {
    padding-block: 8px;
  }
  .mark {
    width: 32px;
    height: 32px;
    border-radius: 11px;
    background: var(--amber-tint);
    color: var(--amber);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex: none;
  }
  .when {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    padding-left: 42px;
  }
  .big {
    font: 600 15px var(--display);
    color: var(--amber);
  }
</style>
