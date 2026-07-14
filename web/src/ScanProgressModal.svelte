<script>
  import { Search, XCircle } from 'lucide-svelte';
  import { createEventDispatcher } from 'svelte';
  
  const dispatch = createEventDispatcher();
  
  export let show = false;
  export let data = {
    sourceCount: 0,
    destCount: 0,
    phase: 'scanning', // 'scanning', 'comparing', 'hashing'
    totalComparisons: 0,
    srcCompleted: 0,
    dstCompleted: 0,
    srcHashingPath: '',
    srcHashingProcessed: 0,
    srcHashingTotal: 0,
    dstHashingPath: '',
    dstHashingProcessed: 0,
    dstHashingTotal: 0,
    mappingIndex: 1,
    totalMappings: 1,
    mappingName: ''
  };
  
  export let isCanceling = false;
</script>

<style>
  @keyframes spin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }
  .pulse {
    animation: spin 1.5s linear infinite;
  }
</style>

{#if show}
  <div class="modal-backdrop">
    <div class="modal-content" style="width: 500px; text-align: center;">
      <div style="padding: 40px 24px;">
        <div style="margin-bottom: 24px; color: var(--accent-base); display: flex; justify-content: center;">
          <Search size={48} class="pulse" />
        </div>
        
        <h2 style="margin: 0 0 8px 0; font-size: 1.25rem; color: var(--text-primary);">
          Scanning System...
        </h2>
        
        <div style="display: flex; justify-content: center; gap: 32px; margin-top: 32px; align-items: stretch;">
          
          <!-- Source Card -->
          <div style="background: var(--bg-tertiary); padding: 24px; border-radius: 8px; border: 1px solid var(--border-color); display: flex; flex-direction: column; flex: 1;">
            <div style="font-size: 0.9rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 8px; text-transform: uppercase;">Source</div>
            <div style="font-size: 2.5rem; font-weight: 700; color: var(--text-primary); font-family: monospace;">
              {data.sourceCount}
            </div>
            <div style="font-size: 0.8rem; color: var(--text-muted); margin-top: 4px;">Items Discovered</div>
          </div>

          <!-- Destination Card -->
          <div style="background: var(--bg-tertiary); padding: 24px; border-radius: 8px; border: 1px solid var(--border-color); display: flex; flex-direction: column; flex: 1;">
            <div style="font-size: 0.9rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 8px; text-transform: uppercase;">Destination</div>
            <div style="font-size: 2.5rem; font-weight: 700; color: var(--text-primary); font-family: monospace;">
              {data.destCount}
            </div>
            <div style="font-size: 0.8rem; color: var(--text-muted); margin-top: 4px;">Items Discovered</div>
          </div>

        </div>

        <div style="margin-top: 32px; display: flex; justify-content: center;">
          <button class="btn btn-danger" disabled={isCanceling} on:click={() => dispatch('cancel')}>
            <XCircle size={16} /> {isCanceling ? 'Canceling...' : 'Cancel Scan'}
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}
