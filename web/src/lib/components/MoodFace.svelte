<script lang="ts">
  // Blank until rated, then a smile from 4 up and a frown from 2.5 down (decision 48).
  let { value, size = 24 }: { value?: number; size?: number } = $props();
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="2"
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
>
  <circle cx="12" cy="12" r="10" />
  <path d="M9 9h.01M15 9h.01" />
  {#if value !== undefined && value >= 4}
    <path d="M8 14s1.5 2 4 2 4-2 4-2" />
  {:else if value !== undefined && value <= 2.5}
    <path d="M16 16s-1.5-2-4-2-4 2-4 2" />
  {/if}
</svg>
