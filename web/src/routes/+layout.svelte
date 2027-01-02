<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import '../lib/app.css';
  import { app } from '../lib/store.svelte';
  import { applyLook, rememberedLook } from '../lib/theme';
  import AddFlow from '../lib/components/AddFlow.svelte';
  import Dock from '../lib/components/Dock.svelte';
  import MoodSheet from '../lib/components/MoodSheet.svelte';
  import Rail from '../lib/components/Rail.svelte';
  import SignIn from '../lib/components/SignIn.svelte';
  import Toast from '../lib/components/Toast.svelte';

  let { children }: { children: Snippet } = $props();

  // Before the first paint, so the wrong theme never flashes.
  applyLook(rememberedLook());

  onMount(() => {
    void app.load().then(() => {
      // Opening the app offers the check-in, once; coming back to it does not (decision 36).
      const asked = app.loaded && app.settings.mood_on_open && app.mood === undefined;
      if (asked && !sessionStorage.getItem('logbook-mood-asked')) {
        sessionStorage.setItem('logbook-mood-asked', 'yes');
        app.askingMood = true;
      }
    });
    // An installed app is resumed far more often than it is opened.
    const resume = () => {
      if (document.visibilityState === 'visible') void app.load();
    };
    const theme = window.matchMedia('(prefers-color-scheme: dark)');
    const retheme = () => applyLook(app.loaded ? app.settings : rememberedLook());
    document.addEventListener('visibilitychange', resume);
    theme.addEventListener('change', retheme);
    return () => {
      document.removeEventListener('visibilitychange', resume);
      theme.removeEventListener('change', retheme);
    };
  });
</script>

{#if app.signedOut}
  <SignIn />
{:else}
  <div class="shell">
    <Rail />
    <main>
      {#if app.offline}
        <p class="offline" role="alert">
          Could not reach the server.
          <button type="button" class="textbtn" onclick={() => app.load()}>Try again</button>
        </p>
      {/if}
      {@render children()}
    </main>
  </div>
  <Dock />
  {#if app.adding || app.detailing}
    {#key app.detailing?.id}<AddFlow />{/key}
  {/if}
  {#if app.askingMood}<MoodSheet />{/if}
  <Toast />
{/if}

<style>
  .shell {
    display: flex;
    min-height: 100dvh;
  }
  main {
    flex: 1;
    min-width: 0;
  }
  .offline {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    padding: 8px 16px;
    background: var(--amber-tint);
    color: var(--amber);
    font-size: 13px;
  }
</style>
