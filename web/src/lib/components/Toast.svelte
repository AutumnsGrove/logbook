<script lang="ts">
  import { app } from '../store.svelte';

  function undo() {
    const action = app.toast?.undo;
    app.toast = undefined;
    if (action) void app.run(action);
  }
</script>

<div class="slot" role="status">
  {#if app.toast}
    <div class={['toast', { bad: app.toast.bad }]}>
      <span>{app.toast.text}</span>
      {#if app.toast.undo}<button type="button" onclick={undo}>Undo</button>{/if}
    </div>
  {/if}
</div>

<style>
  .slot {
    position: fixed;
    left: 16px;
    right: 16px;
    bottom: calc(84px + env(safe-area-inset-bottom));
    display: flex;
    justify-content: center;
    pointer-events: none;
    z-index: 3;
  }
  .toast {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 44px;
    padding: 4px 6px 4px 18px;
    border-radius: 24px;
    background: var(--ink);
    color: var(--bg);
    font-size: 13px;
    font-weight: 500;
    box-shadow: 0 12px 40px rgba(0, 0, 0, 0.3);
    pointer-events: auto;
  }
  .toast span {
    padding-right: 12px;
  }
  .bad {
    background: var(--coral);
  }
  button {
    min-width: 64px;
    min-height: 36px;
    border: 1px solid currentColor;
    border-radius: 999px;
    background: transparent;
    color: inherit;
    font-weight: 600;
  }
  @media (min-width: 900px) {
    .slot {
      bottom: 24px;
    }
  }
</style>
