<script>
  import { createEventDispatcher, onMount } from 'svelte';
  import { X, Download, Upload } from 'lucide-svelte';
  import { GetSetting, SetSetting, ExportData, ImportData } from '../bindings/synchronizer/app.js';

  export let show = false;

  const dispatch = createEventDispatcher();

  let logRetention = 50;
  let deletionThreshold = 25;
  let transferRetries = 3;

  $: if (show) {
    loadSettings();
  }

  async function loadSettings() {
    try {
      const retention = await GetSetting('app.logRetention');
      if (retention) logRetention = parseInt(retention, 10);
      
      const threshold = await GetSetting('app.deletionThreshold');
      if (threshold) deletionThreshold = parseInt(threshold, 10);

      const retries = await GetSetting('app.transferRetries');
      if (retries) transferRetries = parseInt(retries, 10);
    } catch (err) {
      console.error("Failed to load settings:", err);
    }
  }

  async function handleSave() {
    try {
      await SetSetting('app.logRetention', logRetention.toString());
      await SetSetting('app.deletionThreshold', deletionThreshold.toString());
      await SetSetting('app.transferRetries', transferRetries.toString());
      
      dispatch('save');
    } catch (err) {
      dispatch('error', "Failed to save settings: " + err);
    }
  }

  function handleClose() {
    dispatch('close');
  }

  async function handleExport() {
    try {
      const result = await ExportData();
      if (result !== "Cancelled") {
        dispatch('success', result);
      }
    } catch (err) {
      dispatch('error', "Failed to export data: " + err);
    }
  }

  async function handleImport() {
    try {
      const result = await ImportData();
      if (result !== "Cancelled") {
        dispatch('success', result);
        handleClose();
      }
    } catch (err) {
      dispatch('error', "Failed to import data: " + err);
    }
  }
</script>

{#if show}
  <div class="modal-backdrop" on:click|self={handleClose}>
    <div class="modal-content">
      <div class="modal-header">
        <h2>Global Settings</h2>
        <button class="btn-icon" on:click={handleClose}>
          <X size={20} />
        </button>
      </div>
      
      <div class="modal-body">
        <div class="form-group">
          <label for="log-retention">Sync Log Retention</label>
          <div style="display: flex; align-items: center; gap: 8px;">
            <input 
              id="log-retention" 
              type="number" 
              class="text-input" 
              bind:value={logRetention} 
              min="1" 
              max="1000"
              style="width: 100px;"
            />
            <span style="color: var(--text-secondary); font-size: 14px;">runs per catalog</span>
          </div>
        </div>

        <div class="form-group" style="margin-top: 16px;">
          <label for="deletion-threshold">Deletion Safety Threshold</label>
          <div style="display: flex; align-items: center; gap: 8px;">
            <input 
              id="deletion-threshold" 
              type="number" 
              class="text-input" 
              bind:value={deletionThreshold} 
              min="1" 
              max="100"
              style="width: 100px;"
            />
            <span style="color: var(--text-secondary); font-size: 14px;">% of destination files</span>
          </div>
          <div style="font-size: 12px; color: var(--text-muted); margin-top: 4px;">
            Require extra confirmation if a sync run will delete more than this percentage of the destination's files.
          </div>
        </div>

        <div class="form-group" style="margin-top: 16px;">
          <label for="transfer-retries">Network Transfer Retries</label>
          <div style="display: flex; align-items: center; gap: 8px;">
            <input 
              id="transfer-retries" 
              type="number" 
              class="text-input" 
              bind:value={transferRetries} 
              min="0" 
              max="20"
              style="width: 100px;"
            />
            <span style="color: var(--text-secondary); font-size: 14px;">retries on failure</span>
          </div>
          <div style="font-size: 12px; color: var(--text-muted); margin-top: 4px;">
            Number of times to retry a failed file transfer (useful for unreliable network drives).
          </div>
        </div>
      </div>

      <div class="modal-footer" style="display: flex; justify-content: space-between; align-items: center; width: 100%;">
        <div style="display: flex; gap: 8px;">
          <button class="btn" on:click={handleExport} style="display: flex; align-items: center; gap: 8px;">
            <Download size={16} /> Export
          </button>
          <button class="btn" on:click={handleImport} style="display: flex; align-items: center; gap: 8px;">
            <Upload size={16} /> Import
          </button>
        </div>
        <div style="display: flex; gap: 8px;">
          <button class="btn" on:click={handleClose}>Cancel</button>
          <button class="btn btn-primary" on:click={handleSave}>Save Settings</button>
        </div>
      </div>
    </div>
  </div>
{/if}
