<script lang="ts">
  import type { Snippet } from 'svelte';

  // A native dialog, so focus stays inside and Esc or Android's back closes it.
  let {
    label,
    full = false,
    onclose,
    children,
  }: { label: string; full?: boolean; onclose: () => void; children: Snippet } = $props();

  function open(dialog: HTMLDialogElement) {
    dialog.showModal();
    // Focus the sheet itself, so no control looks chosen before it is.
    dialog.focus();
    return () => dialog.close();
  }
</script>

<dialog
  {@attach open}
  tabindex="-1"
  class={{ full }}
  aria-label={label}
  oncancel={(event) => {
    event.preventDefault();
    onclose();
  }}
  onclick={(event) => {
    if (event.target === event.currentTarget) onclose();
  }}
>
  <div class="inner">
    {#if !full}<span class="handle" aria-hidden="true"></span>{/if}
    {@render children()}
  </div>
</dialog>

<style>
  dialog {
    width: 100%;
    max-width: 34rem;
    max-height: 92dvh;
    margin: auto auto 0;
    padding: 0;
    border: 0;
    border-top: 1px solid var(--line);
    border-radius: 28px 28px 0 0;
    background: var(--card);
    color: var(--ink);
    box-shadow: 0 -18px 50px rgba(0, 0, 0, 0.25);
    overscroll-behavior: contain;
  }
  dialog:focus-visible {
    outline: none;
  }
  dialog::backdrop {
    background: rgba(8, 8, 10, 0.5);
  }
  .inner {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 10px 18px calc(20px + env(safe-area-inset-bottom));
  }
  .handle {
    width: 40px;
    height: 4px;
    border-radius: 99px;
    background: var(--line);
    align-self: center;
  }
  dialog.full {
    height: 100dvh;
    max-height: 100dvh;
    border: 0;
    border-radius: 0;
    background: var(--bg);
  }
  .full .inner {
    min-height: 100%;
    padding-top: max(18px, env(safe-area-inset-top));
  }
  @media (min-width: 900px) {
    dialog,
    dialog.full {
      width: 34rem;
      height: auto;
      max-height: 90dvh;
      margin: auto;
      border: 1px solid var(--line);
      border-radius: 24px;
      background: var(--card);
    }
    .handle {
      display: none;
    }
    .inner,
    .full .inner {
      min-height: 0;
      padding: 20px;
    }
  }
</style>
