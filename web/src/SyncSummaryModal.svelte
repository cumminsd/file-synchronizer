<script>
  import { CheckCircle, AlertCircle, RefreshCw, FileText, Trash2, ArrowRight, Clock } from 'lucide-svelte';
  import { createEventDispatcher } from 'svelte';

  export let show = false;
  export let summary = null;

  const dispatch = createEventDispatcher();

  function handleClose() {
    dispatch('close');
  }

  function formatBytes(bytes) {
    if (!bytes || bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
  }

  function formatDuration(seconds) {
    if (!seconds) return '< 1s';
    seconds = Math.round(seconds);
    if (seconds < 1) return '< 1s';
    if (seconds < 60) return `${seconds}s`;
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    if (m < 60) return `${m}m ${s}s`;
    const h = Math.floor(m / 60);
    return `${h}h ${m % 60}m`;
  }
</script>

{#if show && summary}
  <div class="modal-backdrop" on:click|self={handleClose}>
    <div class="modal-content" style="width: 600px;">
      <div class="modal-header">
        <h2 style="display: flex; align-items: center; gap: 8px; color: {summary.status === 'success' ? 'var(--success-base)' : (summary.status === 'cancelled' ? 'var(--warning-base)' : 'var(--error-base)')}">
          {#if summary.status === 'success'}
            <CheckCircle size={24} />
            {summary.is_dry_run ? "Dry Run Complete" : "Synchronization Complete"}
          {:else if summary.status === 'cancelled'}
            <AlertCircle size={24} />
            Sync Cancelled
          {:else}
            <AlertCircle size={24} />
            Sync Failed
          {/if}
        </h2>
      </div>

      <div class="modal-body" style="padding-top: 24px; padding-bottom: 24px;">
        {#if summary.error_message}
          <div style="background: rgba(232, 17, 35, 0.1); border: 1px solid rgba(232, 17, 35, 0.2); padding: 12px; border-radius: 6px; color: #e81123; font-size: 14px; margin-bottom: 20px;">
            {summary.error_message}
          </div>
        {/if}

        <div style="display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; margin-top: 24px;">
          <!-- Copied Stat -->
          <div style="background: var(--bg-tertiary); padding: 16px; border-radius: 8px; text-align: center;">
            <div style="display: flex; justify-content: center; margin-bottom: 8px; color: var(--accent-base);">
              <FileText size={24} />
            </div>
            <div style="font-size: 24px; font-weight: 600; color: var(--text-primary); margin-bottom: 4px;">
              {summary.files_copied}
            </div>
            <div style="font-size: 13px; color: var(--text-secondary); margin-bottom: 4px;">
              Files Copied
            </div>
            <div style="font-size: 12px; color: var(--text-muted);">
              {formatBytes(summary.bytes_copied)}
            </div>
          </div>

          <!-- Deleted Stat -->
          <div style="background: var(--bg-tertiary); padding: 16px; border-radius: 8px; text-align: center;">
            <div style="display: flex; justify-content: center; margin-bottom: 8px; color: #e81123;">
              <Trash2 size={24} />
            </div>
            <div style="font-size: 24px; font-weight: 600; color: var(--text-primary); margin-bottom: 4px;">
              {summary.files_deleted}
            </div>
            <div style="font-size: 13px; color: var(--text-secondary); margin-bottom: 4px;">
              Files Deleted
            </div>
            <div style="font-size: 12px; color: var(--text-muted);">
              {formatBytes(summary.bytes_deleted)}
            </div>
          </div>

          <!-- Errored Stat -->
          <div 
            style="background: var(--bg-tertiary); padding: 16px; border-radius: 8px; text-align: center; cursor: {summary.files_errored > 0 ? 'pointer' : 'default'}; border: 1px solid {summary.files_errored > 0 ? 'var(--error-base)' : 'transparent'};"
            on:click={() => { if (summary.files_errored > 0) dispatch('viewLog', { logId: summary.sync_log_id }); }}
            role="button"
            tabindex="0"
            on:keydown={(e) => { if (summary.files_errored > 0 && e.key === 'Enter') dispatch('viewLog', { logId: summary.sync_log_id }); }}
          >
            <div style="display: flex; justify-content: center; margin-bottom: 8px; color: {summary.files_errored > 0 ? 'var(--error-base)' : 'var(--text-muted)'};">
              <AlertCircle size={24} />
            </div>
            <div style="font-size: 24px; font-weight: 600; color: var(--text-primary); margin-bottom: 4px;">
              {summary.files_errored || 0}
            </div>
            <div style="font-size: 13px; color: var(--text-secondary); margin-bottom: 4px;">
              Errors
            </div>
            <div style="font-size: 12px; color: {summary.files_errored > 0 ? 'var(--error-base)' : 'var(--text-muted)'};">
              {summary.files_errored > 0 ? 'Click to view log' : 'No errors'}
            </div>
          </div>

          <!-- Duration Stat -->
          <div style="background: var(--bg-tertiary); padding: 16px; border-radius: 8px; text-align: center;">
            <div style="display: flex; justify-content: center; margin-bottom: 8px; color: var(--accent-base);">
              <Clock size={24} />
            </div>
            <div style="font-size: 24px; font-weight: 600; color: var(--text-primary); margin-bottom: 4px;">
              {formatDuration(summary.duration_seconds)}
            </div>
            <div style="font-size: 13px; color: var(--text-secondary); margin-bottom: 4px;">
              Time Taken
            </div>
            <div style="font-size: 12px; color: var(--text-muted);">
              Total Duration
            </div>
          </div>
        </div>

        <div style="margin-top: 24px; display: flex; flex-direction: column; gap: 8px; padding-top: 16px; border-top: 1px solid var(--border-color); font-size: 14px;">
          <div style="display: flex; justify-content: space-between;">
            <span style="color: var(--text-muted);">Total Files Scanned</span>
            <span style="color: var(--text-primary); font-weight: 500;">{summary.files_scanned} items</span>
          </div>
          <div style="display: flex; justify-content: space-between;">
            <span style="color: var(--text-muted);">Actionable Files Processed</span>
            <span style="color: var(--text-primary); font-weight: 500;">{summary.total_items - summary.files_unprocessed} / {summary.total_items} items</span>
          </div>
          {#if summary.status === 'cancelled'}
          <div style="display: flex; justify-content: space-between;">
            <span style="color: var(--warning-base);">Files Unprocessed (Cancelled)</span>
            <span style="color: var(--warning-base); font-weight: 500;">{summary.files_unprocessed} items ({formatBytes(summary.bytes_unprocessed)})</span>
          </div>
          {/if}
        </div>
      </div>

      <div class="modal-footer" style="display: flex; justify-content: flex-end;">
        <button class="btn btn-primary" on:click={handleClose}>Done</button>
      </div>
    </div>
  </div>
{/if}
