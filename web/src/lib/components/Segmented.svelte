<script lang="ts" generics="T extends string | number">
  let {
    label,
    options,
    value,
    onchange,
  }: {
    label: string;
    options: { value: T; text: string }[];
    value: T | undefined;
    onchange: (value: T) => void;
  } = $props();
</script>

<div class="seg" role="group" aria-label={label}>
  {#each options as option (option.value)}
    <button
      type="button"
      class={{ on: option.value === value }}
      aria-pressed={option.value === value}
      onclick={() => onchange(option.value)}
    >
      {option.text}
    </button>
  {/each}
</div>

<style>
  .seg {
    display: flex;
    gap: 4px;
    padding: 4px;
    border-radius: 999px;
    background: var(--chip);
  }
  button {
    flex: 1;
    min-width: 0;
    min-height: 44px;
    padding: 0 6px;
    border: 0;
    border-radius: 999px;
    background: transparent;
    color: var(--muted);
    font-size: 13px;
    font-weight: 500;
    white-space: nowrap;
  }
  button.on {
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
  }
</style>
