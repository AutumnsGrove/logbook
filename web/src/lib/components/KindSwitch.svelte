<script lang="ts">
  import { resolve } from '$app/paths';
  import { page } from '$app/state';

  const kinds = [
    { href: resolve('/todos'), text: 'To-dos' },
    { href: resolve('/habits'), text: 'Habits' },
    { href: resolve('/last-done'), text: 'Last done' },
  ];
</script>

<nav aria-label="Kinds">
  {#each kinds as kind (kind.href)}
    <a
      href={kind.href}
      class={{ on: page.url.pathname === kind.href }}
      aria-current={page.url.pathname === kind.href ? 'page' : undefined}
    >
      {kind.text}
    </a>
  {/each}
</nav>

<style>
  nav {
    display: flex;
    gap: 4px;
    padding: 4px;
    border-radius: 999px;
    background: var(--chip);
    border: 1px solid var(--line);
  }
  a {
    flex: 1;
    min-height: 44px;
    border-radius: 999px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--muted);
    font-size: 13px;
    font-weight: 500;
    text-decoration: none;
  }
  a.on {
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
  }
</style>
