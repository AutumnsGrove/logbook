<script lang="ts">
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { version } from '$app/env';
  import { Settings } from '@lucide/svelte';
  import { app } from '../store.svelte';
  import { groupTodos } from '../view';
  import Brand from './Brand.svelte';
  import MoodFace from './MoodFace.svelte';

  const path = $derived(page.url.pathname);
  const under = (prefix: string) =>
    path === prefix || (prefix !== '/' && path.startsWith(`${prefix}/`));
  const today = $derived(groupTodos(app.todos, app.today).today.length);
  const items = [
    { href: resolve('/'), text: 'Today', at: ['/'] },
    { href: resolve('/todos'), text: 'To-dos', at: ['/todos', '/habits', '/last-done'] },
    { href: resolve('/goals'), text: 'Goals', at: ['/goals'] },
    { href: resolve('/check-in'), text: 'Check-in', at: ['/check-in'] },
  ];
  const counts = $derived<Record<string, number>>({ Today: today, Goals: app.goals.length });
</script>

<aside>
  <Brand />
  <nav aria-label="Main">
    {#each items as item (item.href)}
      {const on = $derived(item.at.some(under))}
      <a href={item.href} class={{ on }} aria-current={on ? 'page' : undefined}>
        <span>{item.text}</span>
        {#if counts[item.text]}<span class="count">{counts[item.text]}</span>{/if}
      </a>
    {/each}
    <a href={resolve('/settings')} class={{ on: under('/settings') }}>
      <span class="inline"><Settings size={16} aria-hidden="true" />Settings</span>
    </a>
    <button type="button" onclick={() => (app.askingMood = true)}>
      <span class="inline"><MoodFace value={app.mood} size={16} />Mood check-in</span>
    </button>
  </nav>
  <div class="spacer"></div>
  {#if app.settings.reminders}
    <p>Quiet hours {app.settings.quiet_from} to {app.settings.quiet_to}</p>
  {/if}
  <p>Logbook · {version}</p>
</aside>

<style>
  aside {
    display: none;
  }
  @media (min-width: 900px) {
    aside {
      display: flex;
      flex-direction: column;
      gap: 16px;
      position: sticky;
      top: 0;
      height: 100dvh;
      width: 212px;
      flex: none;
      padding: 24px 16px 18px;
      background: #131316;
      color: #f2f2f5;
      overflow-y: auto;
    }
  }
  nav {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  a,
  button {
    min-height: 44px;
    padding: 0 14px;
    border: 0;
    border-radius: 999px;
    background: transparent;
    color: #a9aab3;
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 13.5px;
    font-weight: 500;
    text-align: left;
    text-decoration: none;
  }
  a.on {
    background: #f2f2f5;
    color: #141416;
    font-weight: 600;
  }
  .count {
    font-size: 11px;
    padding: 2px 7px;
    border-radius: 999px;
    background: rgba(128, 128, 136, 0.22);
  }
  p {
    font-size: 11px;
    color: #8b8c96;
    overflow-wrap: anywhere;
  }
</style>
