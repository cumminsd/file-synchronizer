<script>
  import { createEventDispatcher, onMount } from 'svelte';
  import { X } from 'lucide-svelte';
  import { GetSetting, SetSetting } from '../wailsjs/go/main/App.js';

  export let show = false;

  const dispatch = createEventDispatcher();

  let logRetention = 50;

  $: if (show) {
    loadSettings();
  }

  async function loadSettings() {
    try {
      const retention = await GetSetting('app.logRetention');
      if (retention) logRetention = parseInt(retention, 10);
    } catch (err) {
      console.error("Failed to load settings:", err);
    }
  }

  async function handleSave() {
    try {
      await SetSetting('app.logRetention', logRetention.toString());
      
      dispatch('save');
    } catch (err) {
      dispatch('error', "Failed to save settings: " + err);
    }
  }

  function handleClose() {
    dispatch('close');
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
      </div>

      <div class="modal-footer">
        <button class="btn" on:click={handleClose}>Cancel</button>
        <button class="btn btn-primary" on:click={handleSave}>Save Settings</button>
      </div>
    </div>
  </div>
{/if}
