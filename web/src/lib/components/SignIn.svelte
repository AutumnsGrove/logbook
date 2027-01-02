<script lang="ts">
  import { login } from '../api';
  import { app } from '../store.svelte';
  import Brand from './Brand.svelte';
  import PageHead from './PageHead.svelte';

  let password = $state('');
  let problem = $state('');
  let busy = $state(false);

  async function signIn(event: SubmitEvent) {
    event.preventDefault();
    busy = true;
    problem = '';
    try {
      await login(password);
      password = '';
      await app.load();
    } catch (error) {
      problem =
        error instanceof TypeError ? 'Could not reach the server.' : (error as Error).message;
    }
    busy = false;
  }
</script>

<svelte:head><title>Sign in · Logbook</title></svelte:head>

<main class="page">
  <Brand />
  <PageHead lead="Welcome" tail="back" />
  <form class="card" onsubmit={signIn}>
    <label class="tt" for="password">Your password</label>
    <input
      id="password"
      type="password"
      autocomplete="current-password"
      required
      bind:value={password}
    />
    <p class="meta problem" role="alert">{problem}</p>
    <button type="submit" class="primary" disabled={busy}>Sign in</button>
  </form>
</main>

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  input {
    min-height: 44px;
    padding: 0 12px;
    border: 1px solid var(--edge);
    border-radius: 12px;
    background: var(--card);
    font-size: 16px;
  }
  .problem:empty {
    display: none;
  }
  .problem {
    color: var(--coral);
  }
</style>
