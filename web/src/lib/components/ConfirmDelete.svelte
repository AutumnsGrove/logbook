<script lang="ts">
  import Sheet from './Sheet.svelte';

  // Deleting anything confirms first (PLAN.md).
  let {
    what,
    with: history = 'its history',
    onkeep,
    ondelete,
  }: { what: string; with?: string | null; onkeep: () => void; ondelete: () => void } = $props();
</script>

<Sheet label="Delete this?" onclose={onkeep}>
  <h2 class="headline">Delete <span>this?</span></h2>
  <p class="sub">
    {what} goes{history ? `, along with ${history}` : ''}. You cannot undo this.
  </p>
  <div class="actions">
    <button type="button" class="primary" onclick={onkeep}>Keep it</button>
    <button type="button" class="ghost coral" onclick={ondelete}>Delete</button>
  </div>
</Sheet>
