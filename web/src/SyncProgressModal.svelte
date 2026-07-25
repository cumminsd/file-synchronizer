<script>
  import { HardDriveDownload, FileWarning, CheckCircle, XCircle } from 'lucide-svelte';
  import { createEventDispatcher } from 'svelte';

  const dispatch = createEventDispatcher();

  export let show = false;
  export let data = {
    processed_items: 0,
    total_items: 0,
    processed_bytes: 0,
    total_bytes: 0,
    current_file: '',
    current_file_size: 0,
    current_file_processed_bytes: 0,
    action: '',
    error: ''
  };
  export let isDryRun = false;
  export let isCanceling = false;

  let startTime = null;
  let etaSeconds = null;

  $: if (show && !startTime) {
    startTime = Date.now();
  } else if (!show) {
    startTime = null;
    etaSeconds = null;
  }

  $: if (show && startTime && data.total_bytes > 0 && !isDryRun) {
    const elapsedMs = Date.now() - startTime;
    if (elapsedMs > 1000 && data.processed_bytes > 0) {
      const bytesPerSecond = data.processed_bytes / (elapsedMs / 1000);
      const remainingBytes = Math.max(0, data.total_bytes - data.processed_bytes);
      if (bytesPerSecond > 0) {
        etaSeconds = Math.round(remainingBytes / bytesPerSecond);
      }
    }
  }

  function formatTime(seconds) {
    if (seconds === null) return 'Calculating...';
    if (seconds < 60) return `${seconds}s remaining`;
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    if (m < 60) return `${m}m ${s}s remaining`;
    const h = Math.floor(m / 60);
    return `${h}h ${m % 60}m remaining`;
  }

  function formatBytes(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
  }

  function formatAction(action) {
    if (!action) return '';
    if (action === 'copy_to_dest') return 'Copy to dest';
    if (action === 'copy_to_source') return 'Copy to source';
    if (action === 'delete_dest') return 'Delete from dest';
    if (action === 'delete_source') return 'Delete from source';
    return action.charAt(0).toUpperCase() + action.slice(1).replace(/_/g, ' ');
  }

  $: percentage = (() => {
    if (data.total_bytes > 0) {
      if (data.processed_bytes >= data.total_bytes) return 100;
      return Math.min(99, Math.floor((data.processed_bytes / data.total_bytes) * 100));
    } else if (data.total_items > 0) {
      if (data.processed_items >= data.total_items) return 100;
      return Math.min(99, Math.floor((data.processed_items / data.total_items) * 100));
    }
    return 0;
  })();
  $: filePercentage = data.current_file_size > 0 ? Math.round((data.current_file_processed_bytes / data.current_file_size) * 100) : (data.current_file_size === 0 && data.current_file_processed_bytes === 0 && data.current_file ? 100 : 0);
</script>

{#if show}
  <div class="modal-backdrop">
    <div class="modal-content" style="width: 600px;">
      <div class="modal-header">
        <h2 style="display: flex; align-items: center; gap: 8px;">
          <HardDriveDownload size={20} color="var(--accent-base)" />
          {isDryRun ? "Simulating Synchronization..." : "Synchronizing Files..."}
        </h2>
      </div>

      <div class="modal-body" style="padding-top: 24px; padding-bottom: 32px;">
        <div style="display: flex; justify-content: space-between; align-items: flex-end; margin-bottom: 8px; font-size: 14px; font-weight: 500; color: var(--text-primary);">
          <div>
            <div>{data.processed_items} / {data.total_items} Files</div>
            <div style="font-size: 12px; color: var(--text-muted); font-weight: 400; margin-top: 4px;">{formatBytes(data.processed_bytes)} / {formatBytes(data.total_bytes)}</div>
          </div>
          <div style="text-align: right;">
            <div>{percentage}%</div>
            {#if !isDryRun && percentage < 100}
              <div style="font-size: 12px; color: var(--text-muted); font-weight: 400; margin-top: 4px;">{formatTime(etaSeconds)}</div>
            {/if}
          </div>
        </div>
        
        <!-- Progress Bar -->
        <div style="width: 100%; height: 8px; background: var(--bg-tertiary); border-radius: 4px; overflow: hidden; margin-bottom: 16px;">
          <div style="height: 100%; width: {percentage}%; background: var(--accent-base); transition: width 0.1s ease-out;"></div>
        </div>

        <!-- Current File Display -->
        <div style="font-size: 13px; color: var(--text-secondary); background: var(--bg-tertiary); padding: 12px; border-radius: 6px; font-family: monospace;">
          {#if data.current_file}
            <div style="color: var(--text-muted); margin-bottom: 4px; display: flex; justify-content: space-between; align-items: flex-end;">
              <span>{formatAction(data.action)}:</span>
              <span style="font-size: 11px;">
                {#if filePercentage >= 100 || (data.current_file_size === 0 && data.current_file_processed_bytes === 0)}
                  Complete
                {:else}
                  {formatBytes(data.current_file_processed_bytes)} / {formatBytes(data.current_file_size)} ({filePercentage}%)
                {/if}
              </span>
            </div>
            <div style="white-space: nowrap; overflow: hidden; text-overflow: ellipsis; margin-bottom: 8px;" title={data.current_file}>{data.current_file}</div>
            <div style="width: 100%; height: 4px; background: rgba(0, 0, 0, 0.2); border-radius: 2px; overflow: hidden;">
              <div style="height: 100%; width: {filePercentage}%; background: var(--text-muted); transition: width 0.1s ease-out;"></div>
            </div>
          {:else}
            <div style="color: var(--text-muted);">Preparing...</div>
          {/if}
        </div>

        {#if data.error}
          <div style="margin-top: 12px; padding: 12px; background: rgba(232, 17, 35, 0.1); border: 1px solid rgba(232, 17, 35, 0.2); border-radius: 6px; color: #e81123; font-size: 13px; display: flex; align-items: flex-start; gap: 8px;">
            <FileWarning size={16} style="flex-shrink: 0; margin-top: 2px;" />
            <div style="word-break: break-word;">{data.error}</div>
          </div>
        {/if}
        <div style="margin-top: 24px; display: flex; justify-content: flex-end;">
          <button class="btn btn-secondary" on:click={() => dispatch('cancel')} disabled={isCanceling} style="display: flex; align-items: center; gap: 6px;">
            <XCircle size={16} />
            {isCanceling ? "Canceling..." : "Cancel Sync"}
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}
