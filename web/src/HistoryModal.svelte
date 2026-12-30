<script>
  import { createEventDispatcher } from 'svelte';
  import { X, History, FileText, CheckCircle, AlertCircle, FileWarning } from 'lucide-svelte';
  import { GetSyncLogs } from '../bindings/synchronizer/app.js';

  export let show = false;
  export let catalogId = null;

  const dispatch = createEventDispatcher();
  let logs = [];
  let loading = false;
  let error = null;

  $: if (show && catalogId) {
    loadLogs();
  }

  async function loadLogs() {
    loading = true;
    error = null;
    try {
      logs = await GetSyncLogs(catalogId, 50);
      if (!logs) logs = [];
    } catch (e) {
      error = "Failed to load history: " + e;
    } finally {
      loading = false;
    }
  }

  function handleClose() {
    dispatch('close');
  }

  function handleBackdropClick(e) {
    if (e.target.classList.contains('modal-backdrop')) {
      handleClose();
    }
  }

  function formatDate(isoString) {
    if (!isoString) return '';
    return new Date(isoString).toLocaleString();
  }

  function openLogViewer(logId) {
    dispatch('viewLog', { logId });
  }
</script>

{#if show}
<div class="modal-backdrop" on:click={handleBackdropClick} role="dialog" aria-modal="true" tabindex="-1" on:keydown={(e) => e.key === 'Escape' && handleClose()}>
  <div class="modal-content" style="max-width: 800px; width: 90%; max-height: 85vh; display: flex; flex-direction: column;">
    <div class="modal-header">
      <h2 style="display: flex; align-items: center; gap: 8px;"><History size={20} /> Sync History</h2>
      <button class="btn-icon" on:click={handleClose} aria-label="Close modal"><X size={20} /></button>
    </div>

    <div class="modal-body" style="overflow-y: auto; padding: 0;">
      {#if loading}
        <div style="padding: 32px; text-align: center; color: var(--text-secondary);">Loading history...</div>
      {:else if error}
        <div style="padding: 16px; margin: 16px; background: rgba(232, 17, 35, 0.1); color: #e81123; border-radius: 6px;">{error}</div>
      {:else if logs.length === 0}
        <div style="padding: 48px; text-align: center; color: var(--text-secondary);">
          <History size={48} style="margin-bottom: 16px; opacity: 0.5;" />
          <p>No sync history found for this catalog.</p>
        </div>
      {:else}
        <table class="history-table">
          <thead>
            <tr>
              <th>Started</th>
              <th>Status</th>
              <th style="text-align: right;">Copied</th>
              <th style="text-align: right;">Deleted</th>
              <th style="text-align: right;">Errors</th>
              <th style="text-align: center;">Actions</th>
            </tr>
          </thead>
          <tbody>
            {#each logs as log}
              <tr>
                <td>{formatDate(log.started_at)}</td>
                <td>
                  <div style="display: flex; align-items: center; gap: 6px; font-weight: 500;">
                    {#if log.status === 'success' || log.status === 'completed'}
                      <CheckCircle size={14} color="var(--success-base)" /> <span style="color: var(--success-base);">Completed</span>
                    {:else if log.status === 'completed_with_errors'}
                      <FileWarning size={14} color="var(--warning-base)" /> <span style="color: var(--warning-base);">With Errors</span>
                    {:else if log.status === 'stopped' || log.status === 'cancelled'}
                      <AlertCircle size={14} color="var(--warning-base)" /> <span style="color: var(--warning-base);">Cancelled</span>
                    {:else}
                      <AlertCircle size={14} color="var(--error-base)" /> <span style="color: var(--error-base);">Failed</span>
                    {/if}
                  </div>
                </td>
                <td style="text-align: right;">{log.files_copied}</td>
                <td style="text-align: right;">{log.files_deleted}</td>
                <td style="text-align: right; color: {log.files_errored > 0 ? 'var(--error-base)' : 'inherit'};">{log.files_errored}</td>
                <td style="text-align: center;">
                  <button class="btn btn-secondary" style="padding: 4px 12px; font-size: 12px; height: auto;" on:click={() => openLogViewer(log.id)}>
                    <FileText size={14} style="margin-right: 4px;" /> View Log
                  </button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
    </div>
  </div>
</div>
{/if}

<style>
  .history-table {
    width: 100%;
    border-collapse: collapse;
  }
  
  .history-table th {
    background: var(--bg-tertiary);
    color: var(--text-secondary);
    font-size: 12px;
    font-weight: 500;
    text-transform: uppercase;
    padding: 12px 16px;
    text-align: left;
    border-bottom: 1px solid var(--border-color);
  }
  
  .history-table td {
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    font-size: 13px;
    color: var(--text-primary);
    vertical-align: middle;
  }
  
  .history-table tr:hover td {
    background: var(--bg-tertiary);
  }
</style>
