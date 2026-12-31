<script lang="ts">
  let { weight }: { weight: number } = $props();
  const names = ['', 'Light', 'Medium', 'Heavy'];
</script>

<span class="meter" role="img" aria-label="Weight: {names[weight]}">
  {#each [1, 2, 3] as n (n)}
    <i class={{ off: n > weight }} style:height="{n * 5}px"></i>
  {/each}
</span>

<style>
  .meter {
    display: flex;
    align-items: flex-end;
    gap: 3px;
    height: 15px;
    flex: none;
  }
  i {
    width: 4px;
    border-radius: 2px;
    background: var(--ink);
  }
  i.off {
    background: var(--edge);
    opacity: 0.35;
  }
</style>
