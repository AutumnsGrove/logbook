<script lang="ts">
  import { addMood } from '../api';
  import { app } from '../store.svelte';
  import MoodFace from './MoodFace.svelte';
  import Sheet from './Sheet.svelte';

  const words: Record<string, string> = {
    1: 'Rough',
    1.5: 'Rough, easing',
    2: 'Low',
    2.5: 'Low, lifting',
    3: 'Okay',
    3.5: 'Okay, nearly good',
    4: 'Good',
    4.5: 'Good, nearly great',
    5: 'Great',
  };

  let value = $state<number | undefined>(app.mood);
  const close = () => (app.askingMood = false);

  async function save() {
    if (value === undefined) return;
    const given = value;
    if (
      await app.run(() => addMood(app.today, given), {
        text: `Mood saved: ${given} ${words[given]?.toLowerCase()}.`,
      })
    )
      close();
  }
</script>

<Sheet label="Mood check-in" onclose={close}>
  <div class="kicker">Mood</div>
  <h2 class="headline">How are you <span>feeling?</span></h2>
  <p class="sub">Only if you want to. Skip is fine.</p>
  <div class="face"><MoodFace {value} size={64} /></div>
  <input
    type="range"
    min="1"
    max="5"
    step="0.5"
    value={value ?? 3}
    aria-label="Mood, 1 to 5 in half steps"
    aria-valuetext={value === undefined ? 'Not picked' : `${value}, ${words[value]}`}
    oninput={(event) => (value = event.currentTarget.valueAsNumber)}
    onclick={(event) => (value = event.currentTarget.valueAsNumber)}
  />
  <div class="scale" aria-hidden="true">
    {#each [1, 2, 3, 4, 5] as n (n)}
      <div><b>{n}</b><span>{words[n]}</span></div>
    {/each}
  </div>
  <p class="read">
    {#if value === undefined}
      Slide to pick a mood
    {:else}
      <b>{value}</b> · {words[value]}
    {/if}
  </p>
  <div class="actions">
    <button type="button" class="primary" onclick={save} disabled={value === undefined}>
      Save mood
    </button>
    <button type="button" class="textbtn" onclick={close}>Skip</button>
  </div>
</Sheet>

<style>
  .face {
    display: flex;
    justify-content: center;
  }
  input {
    appearance: none;
    width: 100%;
    height: 44px;
    margin: 0;
    background: transparent;
    cursor: pointer;
  }
  input::-webkit-slider-runnable-track {
    height: 10px;
    border-radius: 999px;
    background: linear-gradient(90deg, #93a0c8, #f2b866, #4da649);
  }
  input::-moz-range-track {
    height: 10px;
    border-radius: 999px;
    background: linear-gradient(90deg, #93a0c8, #f2b866, #4da649);
  }
  input::-webkit-slider-thumb {
    appearance: none;
    width: 34px;
    height: 34px;
    margin-top: -12px;
    border-radius: 50%;
    background: var(--card);
    border: 2px solid var(--ink);
  }
  input::-moz-range-thumb {
    width: 34px;
    height: 34px;
    border-radius: 50%;
    background: var(--card);
    border: 2px solid var(--ink);
  }
  .scale {
    display: grid;
    grid-template-columns: repeat(5, 1fr);
    text-align: center;
    font-size: 10px;
    color: var(--muted);
  }
  .scale b {
    display: block;
    font: 600 13px var(--display);
    color: var(--ink);
  }
  .read {
    font-size: 14px;
    color: var(--muted);
  }
  .read b {
    font: 700 19px var(--display);
    color: var(--ink);
  }
</style>
