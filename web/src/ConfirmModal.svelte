<script>
  import { createEventDispatcher } from 'svelte';
  import { AlertTriangle } from 'lucide-svelte';

  export let show = false;
  export let title = "Confirm";
  export let message = "Are you sure you want to proceed?";
  export let confirmText = "Confirm";
  export let cancelText = "Cancel";
  export let isDanger = false;
  export let processing = false;

  const dispatch = createEventDispatcher();

  function handleConfirm() {
    dispatch('confirm');
  }

  function handleCancel() {
    dispatch('cancel');
  }
</script>

{#if show}
  <div class="modal-backdrop" on:click|self={handleCancel}>
    <div class="modal-content">
      <div class="modal-header">
        <h2 style="display: flex; align-items: center; gap: 8px;">
          {#if isDanger}
            <AlertTriangle size={20} color="#e81123" />
          {/if}
          {title}
        </h2>
      </div>

      <div class="modal-body" style="padding-top: 16px; padding-bottom: 24px; font-size: 14px; color: var(--text-secondary); line-height: 1.5;">
        {message}
      </div>

      <div class="modal-footer" style="display: flex; justify-content: flex-end; gap: 8px;">
        <button class="btn" on:click={handleCancel} disabled={processing}>{cancelText}</button>
        <button class="btn {isDanger ? 'btn-danger' : 'btn-primary'}" on:click={handleConfirm} style={isDanger ? 'background: #e81123; color: white; border: none;' : ''} disabled={processing}>
          {processing ? 'Processing...' : confirmText}
        </button>
      </div>
    </div>
  </div>
{/if}
