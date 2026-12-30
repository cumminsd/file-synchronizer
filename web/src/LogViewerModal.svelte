<script>
  import { createEventDispatcher } from 'svelte';
  import { X, FileText, AlertCircle, Search, Download } from 'lucide-svelte';
  import { GetSyncLogEntries, ExportSyncLogCSV } from '../bindings/synchronizer/app.js';
  import { createVirtualizer } from '@tanstack/svelte-virtual';

  export let show = false;
  export let logId = null;
  export let mappings = [];

  const dispatch = createEventDispatcher();
  let entries = [];
  let filteredEntries = [];
  let loading = false;
  let error = null;
  let searchQuery = "";

  $: if (show && logId) {
    loadEntries();
  }

  $: {
    if (searchQuery) {
      const lowerQ = searchQuery.toLowerCase();
      filteredEntries = entries.filter(e => 
        e.file_path.toLowerCase().includes(lowerQ) || 
        e.action.toLowerCase().includes(lowerQ)
      );
    } else {
      filteredEntries = entries;
    }
  }

  let scrollContainer;
  $: virtualizer = createVirtualizer({
    count: filteredEntries.length,
    getScrollElement: () => scrollContainer,
    estimateSize: () => 36,
    overscan: 20
  });

  async function loadEntries() {
    loading = true;
    error = null;
    try {
      entries = await GetSyncLogEntries(logId, 0, 10000);
      if (!entries) entries = [];
    } catch (e) {
      error = "Failed to load log entries: " + e;
    } finally {
      loading = false;
    }
  }

  function handleClose() {
    dispatch('close');
  }

  async function exportToCSV() {
    try {
      await ExportSyncLogCSV(logId);
    } catch (e) {
      error = "Failed to export: " + e;
    }
  }

  function handleBackdropClick(e) {
    if (e.target.classList.contains('modal-backdrop')) {
      handleClose();
    }
  }

  function formatTime(isoStr) {
    if (!isoStr) return '';
    const d = new Date(isoStr);
    return d.toLocaleTimeString([], { hour12: false }) + '.' + d.getMilliseconds().toString().padStart(3, '0');
  }

  function getActionColor(action) {
    if (action.includes('error')) return 'var(--error-base)';
    if (action.includes('delete')) return '#e81123'; // delete color
    if (action.includes('copy')) return 'var(--accent-base)';
    return 'var(--text-secondary)';
  }

  function getMappingName(mappingId) {
    if (!mappingId) return '';
    const m = mappings.find(m => m.id === mappingId);
    return m ? m.name : `Mapping ${mappingId}`;
  }
</script>

{#if show}
<div class="modal-backdrop" on:click={handleBackdropClick} role="dialog" aria-modal="true" tabindex="-1" on:keydown={(e) => e.key === 'Escape' && handleClose()}>
  <div class="modal-content" style="max-width: 900px; width: 95%; max-height: 90vh; display: flex; flex-direction: column;">
    <div class="modal-header" style="display: flex; justify-content: space-between; align-items: center; padding: 16px;">
      <h2 style="display: flex; align-items: center; gap: 8px; margin: 0;"><FileText size={20} /> Sync Log</h2>
      
      <div style="display: flex; gap: 12px; align-items: center; flex: 1; justify-content: flex-end; margin: 0 24px;">
        <div style="flex: 1; max-width: 400px; position: relative;">
          <Search size={16} style="position: absolute; left: 10px; top: 10px; color: var(--text-muted);" />
          <input 
            type="text" 
            class="text-input" 
            placeholder="Search path or action..." 
            bind:value={searchQuery}
            style="width: 100%; padding-left: 36px; height: 36px;"
          />
        </div>
        <button class="btn btn-secondary" on:click={exportToCSV} style="display: flex; align-items: center; gap: 6px; padding: 0 16px; height: 36px; cursor: pointer;">
          <Download size={16} /> Export
        </button>
      </div>

      <button class="btn-icon" on:click={handleClose} aria-label="Close modal"><X size={20} /></button>
    </div>

    <div class="modal-body" style="overflow-y: auto; padding: 0; background: var(--bg-primary); flex: 1; display: flex; flex-direction: column;">
      {#if loading}
        <div style="padding: 32px; text-align: center; color: var(--text-secondary);">Loading entries...</div>
      {:else if error}
        <div style="padding: 16px; margin: 16px; background: rgba(232, 17, 35, 0.1); color: #e81123; border-radius: 6px;">{error}</div>
      {:else if entries.length === 0}
        <div style="padding: 48px; text-align: center; color: var(--text-secondary);">
          <FileText size={48} style="margin-bottom: 16px; opacity: 0.5;" />
          <p>No log entries found for this run.</p>
        </div>
      {:else}
        <div style="display: flex; flex-direction: column; height: 100%;">
          <div style="display: flex; padding: 12px 16px; border-bottom: 1px solid var(--border-color); background: rgba(var(--bg-surface-rgb), 0.5); font-size: 0.75rem; font-weight: 600; color: var(--text-secondary); text-transform: uppercase; letter-spacing: 0.05em;">
            <div style="width: 120px;">Time</div>
            <div style="width: 120px;">Action</div>
            <div style="width: 150px;">Mapping</div>
            <div style="flex: 1;">Path</div>
          </div>
          
          <div bind:this={scrollContainer} style="flex: 1; overflow-y: auto; position: relative;">
            <div style="height: {$virtualizer.getTotalSize()}px; width: 100%; position: relative;">
              {#each $virtualizer.getVirtualItems() as virtualRow (virtualRow.index)}
                {@const entry = filteredEntries[virtualRow.index]}
                <div 
                  class:is-error={entry.action.includes('error')} 
                  class:is-conflict={entry.was_conflict}
                  style="position: absolute; top: 0; left: 0; width: 100%; height: {virtualRow.size}px; transform: translateY({virtualRow.start}px); display: flex; align-items: center; padding: 0 16px; border-bottom: 1px solid var(--border-color); box-sizing: border-box;"
                >
                  <div style="width: 120px; color: var(--text-muted); font-family: monospace; font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; padding-right: 8px;">
                    {formatTime(entry.timestamp)}
                  </div>
                  <div style="width: 120px; font-weight: 500; font-size: 12px; color: {getActionColor(entry.action)}; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; padding-right: 8px;">
                    {#if entry.was_conflict}
                      <span style="display: inline-flex; align-items: center; gap: 4px; color: var(--warning-base);">
                        <AlertCircle size={12} /> Conflict
                      </span>
                    {:else}
                      {entry.action.toUpperCase()}
                    {/if}
                  </div>
                  <div style="width: 150px; color: var(--text-muted); font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; padding-right: 8px;" title={getMappingName(entry.mapping_id)}>
                    {getMappingName(entry.mapping_id)}
                  </div>
                  <div style="flex: 1; font-family: monospace; font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
                    {entry.file_path}
                    {#if entry.detail}
                      <span style="color: var(--error-base); font-size: 11px; margin-left: 8px;">- {entry.detail}</span>
                    {/if}
                  </div>
                </div>
              {/each}
              {#if filteredEntries.length === 0}
                <div style="text-align: center; padding: 24px; color: var(--text-muted);">
                  No entries match your search.
                </div>
              {/if}
            </div>
          </div>
        </div>
      {/if}
    </div>
  </div>
</div>
{/if}

<style>
  .log-table {
    width: 100%;
    border-collapse: collapse;
  }
  
  .log-table th {
    background: var(--bg-tertiary);
    color: var(--text-secondary);
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    padding: 8px 12px;
    text-align: left;
    border-bottom: 1px solid var(--border-color);
    position: sticky;
    top: 0;
    z-index: 10;
  }
  
  .log-table td {
    padding: 6px 12px;
    border-bottom: 1px solid var(--border-color);
    vertical-align: top;
  }
  
  .log-table tr:hover td {
    background: var(--bg-tertiary);
  }

  .log-table tr.is-error td {
    background: rgba(232, 17, 35, 0.05);
  }

  .log-table tr.is-conflict td {
    background: rgba(255, 170, 0, 0.05);
  }
</style>
