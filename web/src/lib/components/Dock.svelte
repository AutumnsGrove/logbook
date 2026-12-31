<script lang="ts">
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { ListChecks, ReceiptText, Sun, Target } from '@lucide/svelte';
  import { app } from '../store.svelte';
  import MoodFace from './MoodFace.svelte';

  // The floating dock (decision 45). To-dos also covers habits and last done.
  const items = [
    { href: resolve('/'), text: 'Today', icon: Sun, at: ['/'] },
    {
      href: resolve('/todos'),
      text: 'To-dos',
      icon: ListChecks,
      at: ['/todos', '/habits', '/last-done'],
    },
    { href: resolve('/goals'), text: 'Goals', icon: Target, at: ['/goals'] },
    { href: resolve('/check-in'), text: 'Check-in', icon: ReceiptText, at: ['/check-in'] },
  ];
  const here = (at: string[]) => at.includes(page.url.pathname);
  // A detail screen and settings have their own way back, as drawn.
  const shown = $derived(
    !/^\/(settings|(todos|habits|last-done|goals)\/.)/.test(page.url.pathname),
  );
</script>

{#if shown}
  <div class="row phone-only">
    <nav aria-label="Main">
      {#each items as item (item.href)}
        <a
          href={item.href}
          class={{ on: here(item.at) }}
          aria-current={here(item.at) ? 'page' : undefined}
        >
          <item.icon size={19} aria-hidden="true" />{item.text}
        </a>
      {/each}
      <button type="button" aria-label="Mood check-in" onclick={() => (app.askingMood = true)}>
        <MoodFace value={app.mood} size={26} />
      </button>
    </nav>
  </div>
{/if}

<style>
  .row {
    position: fixed;
    left: 0;
    right: 0;
    bottom: calc(10px + env(safe-area-inset-bottom));
    display: flex;
    justify-content: center;
    pointer-events: none;
    z-index: 2;
  }
  nav {
    display: flex;
    gap: 2px;
    padding: 5px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--card) 92%, transparent);
    backdrop-filter: blur(10px);
    border: 1px solid var(--line);
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.18);
    pointer-events: auto;
  }
  a {
    min-width: 62px;
    min-height: 48px;
    padding: 2px 6px;
    border-radius: 999px;
    color: var(--muted);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 1px;
    font-size: 10.5px;
    font-weight: 500;
    text-decoration: none;
  }
  a.on {
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
  }
  button {
    width: 48px;
    height: 48px;
    margin-left: 4px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: var(--accent);
    color: var(--on-accent);
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
  @media (max-width: 350px) {
    a {
      min-width: 52px;
    }
  }
</style>
