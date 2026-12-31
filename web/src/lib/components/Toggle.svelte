<script lang="ts">
  let {
    label,
    detail,
    checked,
    onchange,
  }: { label: string; detail?: string; checked: boolean; onchange: (on: boolean) => void } =
    $props();
</script>

<div class="rowitem">
  <div class="grow">
    <div class="tt">{label}</div>
    {#if detail}<div class="meta">{detail}</div>{/if}
  </div>
  <button
    type="button"
    class={{ on: checked }}
    role="switch"
    aria-checked={checked}
    aria-label={label}
    onclick={() => onchange(!checked)}
  >
    <i></i>
  </button>
</div>

<style>
  button {
    position: relative;
    width: 48px;
    height: 44px;
    padding: 0 4px;
    border: 0;
    background: transparent;
    flex: none;
    display: flex;
    align-items: center;
  }
  button::before {
    content: '';
    position: absolute;
    inset: 9px 0;
    border-radius: 999px;
    background: var(--chip);
    border: 1px solid var(--edge);
  }
  i {
    position: relative;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--edge);
    transition: transform 0.15s;
  }
  .on::before {
    background: var(--accent);
    border-color: var(--accent);
  }
  .on i {
    background: var(--on-accent);
    transform: translateX(22px);
  }
</style>
