<script lang="ts">
  import { resolve } from '$app/paths';
  import { ArrowLeft } from '@lucide/svelte';

  let { to, label }: { to: '/' | '/todos' | '/habits' | '/last-done' | '/goals'; label: string } =
    $props();
</script>

<div class="toprow phone-only">
  <a class="iconbtn" href={resolve(to)} aria-label="Back"><ArrowLeft size={20} /></a>
  <span class="kicker">{label}</span>
  <span style="width: 44px"></span>
</div>
