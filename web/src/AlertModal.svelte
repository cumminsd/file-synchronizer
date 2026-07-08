<script>
  import { createEventDispatcher } from 'svelte';
  import { Info } from 'lucide-svelte';

  export let show = false;
  export let title = "Information";
  export let message = "";

  const dispatch = createEventDispatcher();

  function handleClose() {
    dispatch('close');
  }
</script>

{#if show}
  <div class="modal-backdrop" on:click|self={handleClose}>
    <div class="modal-content">
      <div class="modal-header">
        <h2 style="display: flex; align-items: center; gap: 8px;">
          <Info size={20} color="var(--accent-base)" />
          {title}
        </h2>
      </div>

      <div class="modal-body" style="padding-top: 16px; padding-bottom: 24px; font-size: 14px; color: var(--text-secondary); line-height: 1.5;">
        {message}
      </div>

      <div class="modal-footer" style="display: flex; justify-content: flex-end;">
        <button class="btn btn-primary" on:click={handleClose}>OK</button>
      </div>
    </div>
  </div>
{/if}
